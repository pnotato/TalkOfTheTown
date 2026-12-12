package sim

import (
	"math"
	"slices"
)

// Stats summarises a run for the analytics views: how far what the town heard drifted from what
// the company claimed and what it shipped, and where each round's interest came from. It is
// computed once at the end of a run, from the log and from exact per-round tallies the sim keeps
// (so nothing here is rebuilt from the log's rounded scores or emotions). Every value is rounded
// to 0.1. Like the rest of the log, it describes the stub brain unless BRAIN=anthropic.
//
// Moments is aligned with RunLog.Moments and Rounds with RunLog.Rounds.
type Stats struct {
	Moments []MomentStats `json:"moments"`
	Rounds  []RoundStats  `json:"rounds"`
}

// Spread summarises a set of values by nearest-rank percentiles: sorted ascending, the p-th
// percentile is the value at 1-based rank ceil(p × N / 100), and at least rank 1. P50 is the
// median, which for an even N is the lower of the two middle values. Every percentile is one of
// the values. N is 0, and the percentiles 0, when there were no values.
type Spread struct {
	N   int     `json:"n"`
	P10 float64 `json:"p10"`
	P50 float64 `json:"p50"`
	P90 float64 `json:"p90"`
}

// HopDrift is how the claim told at one hop differed from what the company claimed.
type HopDrift struct {
	Hop  int     `json:"hop"`  // RunEvent.Hop: 1 for a blob the company told directly
	N    int     `json:"n"`    // tellings at this hop
	Mean float64 `json:"mean"` // mean of RunEvent.Claim − MomentLog.Claimed over them
}

// MomentStats is one story's spread through the town, over its story cycle: the rounds from its
// announcement up to the next one (or the end of the log). Index j of Heard and Gap is round
// MomentLog.Round + j.
type MomentStats struct {
	// Heard is what the blobs who have heard this story heard (their running mean of the claims
	// told them, 0–100) at the end of each round. Blobs who haven't heard it are left out.
	Heard []Spread `json:"heard"`
	// Gap is MomentLog.Delivered − heard over the same blobs and rounds: negative where the town
	// expects more than will ship. It is defined on every round of the cycle, before the ship as
	// well, so the UI can show the gap building up; the ship at ShippedRound applied the gap of
	// the round before it (the ship comes before that round's talk).
	Gap []Spread `json:"gap"`
	// Drift is the mean claim told minus the claim announced, per hop, over the talks and posts
	// of the cycle (a scroll repeats a post's claim, so it is not counted again). Only hops with
	// a telling are listed, in hop order.
	Drift []HopDrift `json:"drift"`
	// RoundsTo50 is how many rounds of the cycle had been played, counting the announcement's
	// round as 1, when at least half the town had heard the story; -1 if it never got there.
	RoundsTo50 int `json:"roundsTo50"`
	// ShipShock is the town's mean perception change from the ship alone (MODEL.md#shipping),
	// leaving out the talk in the rest of the ship round; 0 if the story has not shipped.
	ShipShock float64 `json:"shipShock"`
}

// RoundStats is one round's interest budget and mood. Gain, Company and Decay are town-mean
// interest changes that add up to the round's exact change in mean interest (each is rounded, so
// the rounded parts add up within 0.2 of the change in AvgInterest).
type RoundStats struct {
	Gain    float64 `json:"gain"`    // from hearing other blobs: talks, posts, scrolls
	Company float64 `json:"company"` // from the company: its announcement's hearings, or the ship
	Decay   float64 `json:"decay"`   // from decay toward each blob's starting interest (MODEL.md#decay); positive below it
	// DecayShare is interest lost to decay as a percent of that loss plus the interest gained
	// from blobs' hearings: 100 × L / (L + G), where L = max(0, −Decay) and G = max(0, Gain). It
	// is 0 when both are 0. The company's part is left out: it is the player's move, not the
	// town's.
	DecayShare float64 `json:"decayShare"`
	// AngerDominant is the percent of blobs whose strongest feeling is anger (MODEL.md#emotions,
	// ties to the earlier emotion, so a blob even between calm and anger counts as calm). It
	// flips sharply, because the town turns at a ship together.
	AngerDominant float64 `json:"angerDominant"`
	// AngerMean is the town's mean anger share of feelings, 0–100.
	AngerMean float64 `json:"angerMean"`
}

// roundTally is what Step and the company's moves record about one round, from the unrounded
// state, for Stats. No rule reads it. Sums are over the whole town.
type roundTally struct {
	heard                []float64 // heard of every blob that has heard the story, by id, after the round
	gain, company, decay float64   // interest changes; see RoundStats
	shipDP               float64   // perception change from the ship
	angerSum             float64   // sum of anger shares
	angerTop             int       // blobs whose dominant feeling is anger
}

// addFeel counts one blob's feelings after the round.
func (t *roundTally) addFeel(f feelings) {
	t.angerSum += f[emoAnger]
	if dominant(f) == EmotionAnger {
		t.angerTop++
	}
}

// computeStats summarises l, given the tally of each of its rounds.
func computeStats(l *RunLog, tallies []roundTally) Stats {
	n := float64(len(l.Town.Blobs))
	per := func(x float64) float64 { // town total to a town mean, rounded
		if n == 0 {
			return 0
		}
		return round1(x / n)
	}
	s := Stats{Moments: []MomentStats{}, Rounds: []RoundStats{}}
	for k, m := range l.Moments {
		end := len(l.Rounds)
		if k+1 < len(l.Moments) {
			end = min(end, l.Moments[k+1].Round)
		}
		ms := MomentStats{Heard: []Spread{}, Gap: []Spread{}, RoundsTo50: -1}
		var drift []HopDrift // indexed by hop - 1; Mean holds the sum until the end
		for r := m.Round; r < end; r++ {
			heard := tallies[r].heard
			gap := make([]float64, len(heard))
			for i, h := range heard {
				gap[i] = float64(m.Delivered) - h
			}
			ms.Heard, ms.Gap = append(ms.Heard, spreadOf(heard)), append(ms.Gap, spreadOf(gap))
			if ms.RoundsTo50 == -1 && n > 0 && 2*float64(len(heard)) >= n {
				ms.RoundsTo50 = r - m.Round + 1
			}
			for _, e := range l.Rounds[r].Events {
				if e.Scroll || e.Hop < 1 {
					continue
				}
				for len(drift) < e.Hop {
					drift = append(drift, HopDrift{Hop: len(drift) + 1})
				}
				d := &drift[e.Hop-1]
				d.N++
				d.Mean += e.Claim - float64(m.Claimed)
			}
		}
		ms.Drift = []HopDrift{}
		for _, d := range drift {
			if d.N > 0 {
				d.Mean = round1(d.Mean / float64(d.N))
				ms.Drift = append(ms.Drift, d)
			}
		}
		if m.Shipped && m.ShippedRound >= 0 && m.ShippedRound < len(tallies) {
			ms.ShipShock = per(tallies[m.ShippedRound].shipDP)
		}
		s.Moments = append(s.Moments, ms)
	}
	for r := range l.Rounds {
		t := tallies[r]
		loss, gain := math.Max(0, -t.decay), math.Max(0, t.gain)
		share := 0.0
		if loss+gain > 0 {
			share = round1(100 * loss / (loss + gain))
		}
		rs := RoundStats{Gain: per(t.gain), Company: per(t.company), Decay: per(t.decay), DecayShare: share,
			AngerDominant: per(100 * float64(t.angerTop)), AngerMean: per(t.angerSum)}
		s.Rounds = append(s.Rounds, rs)
	}
	return s
}

// spreadOf is the Spread of xs, which it leaves as it was.
func spreadOf(xs []float64) Spread {
	if len(xs) == 0 {
		return Spread{}
	}
	s := slices.Clone(xs)
	slices.Sort(s)
	at := func(p int) float64 {
		rank := max(1, (p*len(s)+99)/100) // ceil(p × N / 100)
		return round1(s[rank-1])
	}
	return Spread{N: len(s), P10: at(10), P50: at(50), P90: at(90)}
}
