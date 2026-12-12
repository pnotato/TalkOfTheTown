package sim

import (
	"fmt"
	"math"
	"math/rand/v2"
	"slices"

	"talkofthetown/internal/sim/citymap"
	"talkofthetown/internal/sim/content"
	"talkofthetown/internal/sim/nav"
)

// MODEL.md#round-order
const (
	RunRounds    = 50
	MomentEvery  = 10
	ShipAfter    = 8
	ContentLabel = "SIMULATED" // MODEL.md#announcements
)

// MODEL.md#shipping
const (
	GapPerception   = 0.22
	LossWeight      = 2.0
	KeptPromise     = 0.15 // perception per point of delivered, when the promise was kept
	BrokenThreshold = 15
	CredPerBroken   = 0.90
)

// ship applies MODEL.md#shipping for one story. Some of the blobs who heard of it try the product,
// the interested ones likeliest, and from then on the town talks about what they found. It returns
// the ids of those who tried it, ascending.
func (s *State) ship(claimed, delivered float64, rng *rand.Rand) []int {
	tried := []int{}
	for i := range s.blobs {
		b := &s.blobs[i]
		b.expects, b.expected = b.hasHeard, b.heard
		b.hasHeard, b.sources = false, map[int]bool{}
		if !b.expects || rng.Float64() >= b.interest/100 {
			continue
		}
		tried = append(tried, i)
		p0 := b.perception
		s.verdict(i, delivered, 1)
		s.tally.shipDP += b.perception - p0
		b.heard, b.hasHeard, b.sources[CompanyID] = delivered, true, true
		b.via, b.depth = CompanyID, 0
		s.news(b, ShipSpark)
	}
	s.feed, s.shipped = s.feed[:0], true
	if claimed-delivered > BrokenThreshold {
		s.Broken++
	}
	s.Credibility = math.Pow(CredPerBroken, float64(s.Broken))
	return tried
}

// MomentLog is one announcement the player chose. It is announced at Round
// and ships at Round+ShipAfter (if that round was played).
type MomentLog struct {
	ID           string  `json:"id"`
	Round        int     `json:"round"`
	OptionID     string  `json:"optionId"`
	Headline     string  `json:"headline"`
	Text         string  `json:"text" ts:"optional"` // the announcement's body; missing from older logs
	Claimed      int     `json:"claimed"`
	Delivered    int     `json:"delivered"`
	Shipped      bool    `json:"shipped"`
	ShippedRound int     `json:"shippedRound"` // round index the ship applied before; -1 if not shipped
	Broken       bool    `json:"broken"`       // set when shipped and a broken promise
	Credibility  float64 `json:"credibility"`  // town credibility after this ship (or current, if not shipped)
	Reached      []int   `json:"reached"`      // ids of the blobs the company told itself, ascending
	Tried        []int   `json:"tried"`        // ids of the blobs that tried it when it shipped, ascending
}

// Pending is the next moment the player must choose for.
type Pending struct {
	ID      string           `json:"id"`
	Round   int              `json:"round"`
	Feature string           `json:"feature"`
	Options []content.Option `json:"options"`
}

// Map names a run can walk.
const (
	MapCity    = "city"
	MapTown    = "town"
	MapHarbour = "harbour"
)

// Run plays a run from seed with one option id per moment, in order, with
// the blobs walking the city between rounds. It stops before the first
// moment with no choice yet and reports it in RunLog.Next.
func Run(seed uint64, choices []string, brain Brain) (RunLog, error) {
	return RunMap(MapCity, seed, choices, brain)
}

// RunMap is Run on the named map: the city, the town or the harbour. An empty
// name means the city, so older requests keep working.
func RunMap(mapName string, seed uint64, choices []string, brain Brain) (RunLog, error) {
	a, err := content.LoadAnnouncements()
	if err != nil {
		return RunLog{}, err
	}
	return RunConfig(Config{Map: mapName, Announcements: a, Brain: brain}, seed, choices)
}

// Config is what cmd/simlab can change about a run to see what it does. The game never does.
type Config struct {
	Map           string
	Announcements content.Announcements
	Brain         Brain
	MuteGossip    bool // what blobs tell each other moves no perception
}

// RunConfig is RunMap with the parts of the game swapped out.
func RunConfig(c Config, seed uint64, choices []string) (RunLog, error) {
	g, err := mapGraph(c.Map)
	if err != nil {
		return RunLog{}, err
	}
	return run(c, g, seed, choices)
}

func mapGraph(name string) (*nav.Graph, error) {
	switch name {
	case "", MapCity:
		return citymap.Graph()
	case MapTown:
		return citymap.TownGraph()
	case MapHarbour:
		return citymap.HarbourGraph()
	default:
		return nil, fmt.Errorf("unknown map %q, want %q, %q or %q", name, MapCity, MapTown, MapHarbour)
	}
}

func run(cfg Config, g *nav.Graph, seed uint64, choices []string) (RunLog, error) {
	a := cfg.Announcements
	if n := RunRounds / MomentEvery; len(a.Moments) != n {
		return RunLog{}, fmt.Errorf("content has %d moments, want %d", len(a.Moments), n)
	}
	if a.Label != ContentLabel {
		return RunLog{}, fmt.Errorf("content label is %q, want %q", a.Label, ContentLabel)
	}
	if len(choices) > len(a.Moments) {
		return RunLog{}, fmt.Errorf("%d choices for %d moments", len(choices), len(a.Moments))
	}
	opts := make([]content.Option, len(choices))
	for k, id := range choices {
		m := a.Moments[k]
		if m.Round != k*MomentEvery {
			return RunLog{}, fmt.Errorf("moment %s at round %d, want %d", m.ID, m.Round, k*MomentEvery)
		}
		found := false
		for _, o := range m.Options {
			if o.ID == id {
				opts[k], found = o, true
			}
		}
		if !found {
			return RunLog{}, fmt.Errorf("choice %d: %q is not an option of moment %s", k, id, m.ID)
		}
	}

	rng := NewRNG(seed)
	town := NewTown(rng)
	st := NewState(town, cfg.Brain)
	st.muteGossip = cfg.MuteGossip
	// Movement has its own RNG, so it never shifts the social draws and
	// does not depend on the choices (MODEL.md#movement-rng).
	walk, err := newWalker(g, len(town.Blobs), NewMoveRNG(seed))
	if err != nil {
		return RunLog{}, err
	}
	log := NewRunLog(seed, town)
	log.Label, log.Company, log.Moments = a.Label, a.Company.Name, []MomentLog{}
	// Before the loop, so a run that stops at round 0 still places the blobs.
	log.Map, log.Start = newWalkMap(g), slices.Clone(walk.at)
	var reached []int // blobs the company told this round, if it announced
rounds:
	for r := range RunRounds {
		k := r / MomentEvery
		switch r % MomentEvery {
		case 0:
			if k >= len(choices) {
				m := a.Moments[k]
				log.Next = &Pending{ID: m.ID, Round: m.Round, Feature: m.Feature, Options: m.Options}
				break rounds
			}
			o := opts[k]
			reached = st.announce(float64(o.Claimed), rng)
			log.Moments = append(log.Moments, MomentLog{ID: a.Moments[k].ID, Round: r, OptionID: o.ID,
				Headline: o.Headline, Claimed: o.Claimed, Delivered: o.Delivered, ShippedRound: -1, Credibility: st.Credibility, Reached: reached, Tried: []int{}})
		case ShipAfter:
			o, before := opts[k], st.Broken
			m := &log.Moments[k]
			m.Tried = st.ship(float64(o.Claimed), float64(o.Delivered), rng)
			m.Shipped, m.ShippedRound, m.Broken, m.Credibility = true, r, st.Broken > before, st.Credibility
		}
		paths := walk.round(TicksPerRound) // MODEL.md#round-order: movement, then actions
		round := st.Step(rng)
		round.Paths, round.Company, reached = paths, reached, nil
		log.Rounds = append(log.Rounds, round)
	}
	log.Stats = computeStats(&log, st.tallies)
	return log, nil
}
