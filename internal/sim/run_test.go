package sim

import (
	"bytes"
	"encoding/json"
	"math"
	"slices"
	"testing"

	"talkofthetown/internal/sim/content"
)

var (
	allHonest = []string{"m0-honest", "m1-honest", "m2-honest", "m3-honest", "m4-honest"}
	allBold   = []string{"m0-bold", "m1-bold", "m2-bold", "m3-bold", "m4-bold"}
)

func mustRun(t *testing.T, seed uint64, choices []string) RunLog {
	t.Helper()
	l, err := Run(seed, choices, StubBrain{})
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func TestRunDeterministic(t *testing.T) {
	for _, seed := range []uint64{1, 7, MaxSeed} {
		a, _ := json.Marshal(mustRun(t, seed, allBold))
		b, _ := json.Marshal(mustRun(t, seed, allBold))
		if !bytes.Equal(a, b) {
			t.Fatalf("seed %d: RunLog JSON differs", seed)
		}
	}
}

func TestRunInvalidChoices(t *testing.T) {
	for name, c := range map[string][]string{
		"unknown":      {"nope"},
		"wrong moment": {"m1-honest"},
		"too many":     append(append([]string{}, allHonest...), "m4-honest"),
	} {
		if _, err := Run(1, c, StubBrain{}); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func TestRunPartial(t *testing.T) {
	for n := 0; n <= 5; n++ {
		l := mustRun(t, 3, allHonest[:n])
		if len(l.Rounds) != n*10 || len(l.Moments) != n {
			t.Fatalf("n=%d: %d rounds, %d moments", n, len(l.Rounds), len(l.Moments))
		}
		if n == 5 {
			if l.Next != nil {
				t.Fatal("finished run has Next")
			}
		} else if l.Next == nil || l.Next.Round != n*10 || len(l.Next.Options) == 0 {
			t.Fatalf("n=%d: Next = %+v", n, l.Next)
		}
		if l.Label != "SIMULATED" || l.Company == "" {
			t.Fatalf("label %q company %q", l.Label, l.Company)
		}
	}
	// A partial run is a prefix of the full one.
	a, _ := json.Marshal(mustRun(t, 3, allHonest[:2]).Rounds)
	b, _ := json.Marshal(mustRun(t, 3, allHonest).Rounds[:20])
	if !bytes.Equal(a, b) {
		t.Fatal("partial run is not a prefix of the full run")
	}
	a, _ = json.Marshal(mustRun(t, 3, allHonest[:2]).Moments)
	b, _ = json.Marshal(mustRun(t, 3, allHonest).Moments[:2])
	if !bytes.Equal(a, b) {
		t.Fatal("partial moments are not a prefix of the full run")
	}
}

func TestRunMomentsShipAndBreak(t *testing.T) {
	l := mustRun(t, 1, allBold)
	for k, m := range l.Moments {
		if !m.Shipped || !m.Broken {
			t.Fatalf("moment %d: %+v", k, m)
		}
	}
	if c := l.Moments[4].Credibility; !near(c, 0.32768) {
		t.Fatalf("credibility after 5 broken = %v", c)
	}
	if mustRun(t, 1, allHonest).Moments[4].Credibility != 1 {
		t.Fatal("honest run lost credibility")
	}
}

// Bold beats honest on interest before the ship, then loses on perception after it.
func TestBoldVersusHonest(t *testing.T) {
	var bi, hi, bp, hp float64
	for seed := uint64(1); seed <= 10; seed++ {
		b, h := mustRun(t, seed, allBold[:1]), mustRun(t, seed, allHonest[:1])
		bi += b.Rounds[7].AvgInterest
		hi += h.Rounds[7].AvgInterest
		bp += b.Rounds[9].AvgPerception
		hp += h.Rounds[9].AvgPerception
	}
	if bi <= hi {
		t.Errorf("round 7 interest: bold %v <= honest %v", bi/10, hi/10)
	}
	if bp >= hp {
		t.Errorf("round 9 perception: bold %v >= honest %v", bp/10, hp/10)
	}
}

// MODEL.md#worked-example steps 7–8.
func TestShipWorkedExample(t *testing.T) {
	st := NewState(Town{Blobs: []Blob{{ID: 0, FamilyID: NoFamily}}}, StubBrain{})
	st.Town.Blobs[0].Traits = []Trait{TraitGullible}
	st.blobs[0] = blobState{perception: 58.9, interest: 57.75, heard: 89.5, hasHeard: true, sources: map[int]bool{}}
	st.ship(90, 50)
	b := st.blobs[0]
	if !near(b.perception, 58.9-0.13*2*0.6*39.5) || b.interest != 57.75 {
		t.Fatalf("p=%v i=%v, want 52.7, 57.75", b.perception, b.interest)
	}
	if st.Broken != 1 || !near(st.Credibility, 0.80) {
		t.Fatalf("broken=%d cred=%v", st.Broken, st.Credibility)
	}
}

func TestShipTable(t *testing.T) {
	for _, c := range []struct {
		name               string
		heard              float64
		hasHeard           bool
		claimed, delivered float64
		wantP              float64
		wantBroken         int
	}{
		{"gain, heard", 40, true, 50, 60, 50 + 0.13*20 + 0.05*60, 0},
		{"unheard, half weight", 0, false, 70, 50, 50 - 0.5*0.13*2*20, 1},
		{"exactly 15 not broken", 0, false, 65, 50, 50 - 0.5*0.13*2*15 + 0.5*0.05*50, 0},
		{"big let-down", 100, true, 100, 0, 50 - 0.13*2*100, 1},
	} {
		st := NewState(Town{Blobs: []Blob{{ID: 0, FamilyID: NoFamily}}}, StubBrain{})
		st.blobs[0] = blobState{perception: 50, interest: 20, heard: c.heard, hasHeard: c.hasHeard, sources: map[int]bool{}}
		st.ship(c.claimed, c.delivered)
		if b := st.blobs[0]; !near(b.perception, c.wantP) || b.interest != 20 || st.Broken != c.wantBroken {
			t.Errorf("%s: p=%v i=%v broken=%d", c.name, b.perception, b.interest, st.Broken)
		}
	}
}

func TestShipClampsAtZero(t *testing.T) {
	st := NewState(Town{Blobs: []Blob{calmBlob(0)}}, StubBrain{})
	st.blobs[0].perception, st.blobs[0].heard, st.blobs[0].hasHeard = 10, 100, true
	st.ship(100, 0)
	if p := st.blobs[0].perception; p != 0 {
		t.Errorf("perception %v, want 0", p)
	}
}

// MODEL.md#shipping: skeptics take a let-down harder than gullible blobs.
func TestShipLossFollowsIre(t *testing.T) {
	loss := func(tr ...Trait) float64 {
		b := calmBlob(0)
		b.Perception, b.Traits = 60, tr
		st := NewState(Town{Blobs: []Blob{b}}, StubBrain{})
		st.ship(90, 50)
		return 60 - st.blobs[0].perception
	}
	if !near(loss(TraitSkeptic), IreSkeptic*loss()) || !near(loss(TraitGullible), IreGullible*loss()) {
		t.Errorf("skeptic loses %v, average %v, gullible %v", loss(TraitSkeptic), loss(), loss(TraitGullible))
	}
}

// MODEL.md#shipping: from the ship on, the town talks about the product, not the claim.
func TestShipReplacesTheStory(t *testing.T) {
	st := NewState(Town{Blobs: []Blob{calmBlob(0), calmBlob(1)}}, StubBrain{})
	st.Round = 8
	st.blobs[0].heard, st.blobs[0].hasHeard = 95, true
	st.blobs[0].sources = map[int]bool{1: true, 7: true}
	st.feed = []feedPost{{from: 0, claim: 95}}
	st.ship(90, 40)
	if len(st.feed) != 0 || !st.shipped {
		t.Errorf("after the ship: %d old posts in the feed, shipped %v", len(st.feed), st.shipped)
	}
	for i, b := range st.blobs {
		if b.heard != 40 || !b.hasHeard || b.newsAt != 8 || len(b.sources) != 1 || !b.sources[CompanyID] {
			t.Errorf("blob %d after the ship: %+v", i, b)
		}
	}
	// The blob that had heard more than the claim is more surprised than the one that heard nothing.
	if st.blobs[0].spark <= st.blobs[1].spark || st.blobs[0].spark > 1 {
		t.Errorf("sparks %v and %v", st.blobs[0].spark, st.blobs[1].spark)
	}
	st.announce(50, NewRNG(1))
	if st.shipped {
		t.Error("a new story starts unshipped")
	}
}

// The shape of a run that MODEL.md#targets asks for, with room to spare. cmd/simlab -targets has
// the full list.
func TestRunsBehaveLikeTowns(t *testing.T) {
	const seeds = 10
	var bold, honest [MomentEvery]float64 // talks and posts per cycle round
	var before, after float64             // talks and posts in the round before and of each new story
	var boldInterest, honestInterest, start float64
	var boldEnd, honestEnd, boldDown, honestDown, boldHear, honestHear float64
	measure := func(l RunLog, acts *[MomentEvery]float64, end, interest, down, hear *float64) {
		for r, rd := range l.Rounds {
			n := 0.0
			for _, e := range rd.Events {
				if !e.Scroll {
					n++
				}
				for _, dp := range e.DP {
					*hear++
					if dp < 0 {
						*down++
					}
				}
			}
			acts[r%MomentEvery] += n
			switch {
			case r > 0 && r%MomentEvery == 0:
				after += n
			case r < RunRounds-1 && r%MomentEvery == MomentEvery-1:
				before += n
			}
		}
		*end += l.Rounds[RunRounds-1].AvgPerception / seeds
		*interest += l.Rounds[RunRounds-1].AvgInterest / seeds
		for _, b := range l.Town.Blobs {
			start += float64(b.Interest) / float64(len(l.Town.Blobs)) / (2 * seeds)
		}
	}
	for seed := uint64(1); seed <= seeds; seed++ {
		measure(mustRun(t, seed, allBold), &bold, &boldEnd, &boldInterest, &boldDown, &boldHear)
		measure(mustRun(t, seed, allHonest), &honest, &honestEnd, &honestInterest, &honestDown, &honestHear)
	}
	if after < 1.15*before {
		t.Errorf("a new story should spike talk: %v acts in the round before, %v in its first", before, after)
	}
	for name, c := range map[string][MomentEvery]float64{"honest": honest, "bold": bold} {
		peak := slices.Max(c[:ShipAfter])
		if slices.Index(c[:], peak) > 2 {
			t.Errorf("%s: talk peaks at cycle round %d: %v", name, slices.Index(c[:], peak), c)
		}
		if c[ShipAfter-1] > 0.5*peak || c[ShipAfter-1] < 0.05*peak {
			t.Errorf("%s: talk should fade before the ship: %v", name, c)
		}
		if c[ShipAfter] < 1.2*c[ShipAfter-1] {
			t.Errorf("%s: a ship should be news too: %v", name, c)
		}
	}
	if b, h := bold[0]+bold[1]+bold[2], honest[0]+honest[1]+honest[2]; b <= h {
		t.Errorf("bold news should get more talk: %v acts in its first rounds, honest %v", b, h)
	}
	for name, share := range map[string]float64{"honest": honestDown / honestHear, "bold": boldDown / boldHear} {
		if share < 0.15 || share > 0.70 {
			t.Errorf("%s: %.0f%% of hearings lower perception, want some of each", name, 100*share)
		}
	}
	if honestEnd < boldEnd+8 {
		t.Errorf("final perception: honest %.1f, bold %.1f; honesty should pay", honestEnd, boldEnd)
	}
	if honestInterest < start+5 || boldInterest < honestInterest+1 {
		t.Errorf("interest: start %.1f, honest end %.1f, bold end %.1f; news should build interest, and bold news more", start, honestInterest, boldInterest)
	}
}

func TestCredibilityFloor(t *testing.T) {
	st := NewState(Town{}, StubBrain{})
	for range 10 {
		st.ship(100, 0)
	}
	if st.Credibility != CredFloor {
		t.Fatalf("cred = %v", st.Credibility)
	}
}

func TestShipRounds(t *testing.T) {
	for k, m := range mustRun(t, 2, allBold).Moments {
		if m.ShippedRound != k*10+8 {
			t.Fatalf("moment %d shipped at %d", k, m.ShippedRound)
		}
	}
	if m := mustRun(t, 2, allBold[:1]).Moments[0]; !m.Shipped || m.ShippedRound != 8 {
		t.Fatalf("%+v", m)
	}
}

// The bold ship lands at round 8: perception drops between Rounds[7] and Rounds[8].
func TestBoldShipDropsAtRound8(t *testing.T) {
	var drop7, drop8 float64
	for seed := uint64(1); seed <= 5; seed++ {
		r := mustRun(t, seed, allBold[:1]).Rounds
		drop7 += r[6].AvgPerception - r[7].AvgPerception
		drop8 += r[7].AvgPerception - r[8].AvgPerception
	}
	if drop8 < 5*5 || drop8 <= drop7 {
		t.Fatalf("mean drop r7->r8 = %v, r6->r7 = %v", drop8/5, drop7/5)
	}
}

func TestRunRejectsBadContent(t *testing.T) {
	good, err := content.LoadAnnouncements()
	if err != nil {
		t.Fatal(err)
	}
	noLabel, short := good, good
	noLabel.Label = "REAL"
	short.Moments = good.Moments[:2]
	for name, a := range map[string]content.Announcements{"label": noLabel, "few moments": short} {
		if _, err := run(a, cityGraph(t), 1, allHonest[:2], StubBrain{}); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

// TestMovementFieldsNeverNull: the client reads map, start and paths as
// arrays, even before a round is played.
func TestMovementFieldsNeverNull(t *testing.T) {
	town := NewTown(NewRNG(1))
	for name, v := range map[string]any{
		"NewRunLog":    NewRunLog(1, town),
		"Step":         NewState(town, StubBrain{}).Step(NewRNG(1)),
		"0-choice run": mustRun(t, 1, nil),
	} {
		j, _ := json.Marshal(v)
		for _, key := range []string{`"map":null`, `"nodes":null`, `"start":null`, `"paths":null`} {
			if bytes.Contains(j, []byte(key)) {
				t.Errorf("%s has %s", name, key)
			}
		}
	}
	// A 0-choice run plays no round but still places the blobs.
	if l := mustRun(t, 1, nil); len(l.Start) != len(l.Town.Blobs) || len(l.Map.Nodes) == 0 {
		t.Fatalf("0-choice run: %d starts, %d map nodes", len(l.Start), len(l.Map.Nodes))
	}
}

// TestCityWalkLiveness runs the run's walker on the real city for a whole
// run and counts goals reached. It also ends where Run's paths end, so it
// is the same walk.
func TestCityWalkLiveness(t *testing.T) {
	g := cityGraph(t)
	const ticks = RunRounds * TicksPerRound
	lo, sum, n, regoals := math.MaxInt, 0, 0, 0
	for seed := uint64(1); seed <= 10; seed++ {
		w := mustWalker(t, g, TownSize, seed)
		st := watch(t, w, ticks)
		regoals += st.regoals
		last := mustRun(t, seed, allHonest).Rounds[RunRounds-1].Paths
		for b, p := range last {
			if p[TicksPerRound] != w.at[b] {
				t.Fatalf("seed %d blob %d: walker ends on %d, Run on %d", seed, b, w.at[b], p[TicksPerRound])
			}
		}
		for _, a := range st.arrivals {
			sum += a
			n++
		}
		lo = min(lo, slices.Min(st.arrivals))
	}
	t.Logf("goals per blob over a %d-tick run, seeds 1-10: min %d, mean %.1f; %.1f stuck walkers re-goaled per run",
		ticks, lo, float64(sum)/float64(n), float64(regoals)/10)
	if lo < cityMinGoals {
		t.Fatalf("a blob reached only %d goals in a run, want >= %d", lo, cityMinGoals)
	}
}

// cityMinGoals: every blob should finish a couple of walks per run. A walk
// takes at most WanderMaxHops plus DwellMaxTicks unhindered, so 500 ticks
// fit 15.
const cityMinGoals = 2

// BenchmarkRun is a full run; the city graph is built once, before timing.
func BenchmarkRun(b *testing.B) {
	cityGraph(b)
	for b.Loop() {
		if _, err := Run(1, allBold, StubBrain{}); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkCityWalk is the movement alone for a full run.
func BenchmarkCityWalk(b *testing.B) {
	g := cityGraph(b)
	for b.Loop() {
		w := mustWalker(b, g, TownSize, 1)
		for range RunRounds {
			w.round(TicksPerRound)
		}
	}
}
