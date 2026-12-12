package sim

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"slices"
	"testing"

	"talkofthetown/internal/sim/content"
)

func TestSpreadOf(t *testing.T) {
	for _, c := range []struct {
		name string
		xs   []float64
		want Spread
	}{
		{"empty", nil, Spread{}},
		{"one", []float64{42}, Spread{N: 1, P10: 42, P50: 42, P90: 42}},
		{"ten", []float64{10, 9, 8, 7, 6, 5, 4, 3, 2, 1}, Spread{N: 10, P10: 1, P50: 5, P90: 9}},
		{"four", []float64{100, 70, 90, 80}, Spread{N: 4, P10: 70, P50: 80, P90: 100}},
		{"ties", []float64{3, 7, 3, 3}, Spread{N: 4, P10: 3, P50: 3, P90: 7}},
		{"negative", []float64{-30, -40, -50, -20}, Spread{N: 4, P10: -50, P50: -40, P90: -20}},
		{"rounded", []float64{1.26, 1.24}, Spread{N: 2, P10: 1.2, P50: 1.2, P90: 1.3}},
	} {
		t.Run(c.name, func(t *testing.T) {
			in := slices.Clone(c.xs)
			if got := spreadOf(c.xs); got != c.want {
				t.Errorf("spreadOf(%v) = %+v, want %+v", in, got, c.want)
			}
			if !slices.Equal(in, c.xs) {
				t.Errorf("spreadOf reordered its input: %v", c.xs)
			}
		})
	}
}

func TestAngerOf(t *testing.T) {
	for _, c := range []struct {
		name              string
		fs                []feelings
		dominant, meanPct float64
	}{
		{"nobody", nil, 0, 0},
		{"all calm", []feelings{calmOnly, calmOnly}, 0, 0},
		{"one of two", []feelings{{emoCalm: 30, emoAnger: 70}, calmOnly}, 50, 35},
		{"tie goes to calm", []feelings{{emoCalm: 50, emoAnger: 50}}, 0, 50},
		{"sadness beats anger", []feelings{{emoSadness: 60, emoAnger: 40}}, 0, 40},
		{"single angry blob", []feelings{{emoCalm: 40, emoAnger: 60}}, 100, 60},
	} {
		t.Run(c.name, func(t *testing.T) {
			var tl roundTally
			for _, f := range c.fs {
				tl.addFeel(f)
			}
			l := statsLog(len(c.fs), 1)
			got := computeStats(&l, []roundTally{tl}).Rounds[0]
			if got.AngerDominant != c.dominant || got.AngerMean != c.meanPct {
				t.Errorf("anger dominant %v mean %v, want %v %v", got.AngerDominant, got.AngerMean, c.dominant, c.meanPct)
			}
		})
	}
}

// statsLog is a town of blobs blobs and rounds empty rounds, with no moments.
func statsLog(blobs, rounds int) RunLog {
	l := RunLog{Town: Town{Blobs: make([]Blob, blobs)}, Moments: []MomentLog{}}
	for i := range rounds {
		l.Rounds = append(l.Rounds, Round{Index: i})
	}
	return l
}

func TestStatsHeardAndGap(t *testing.T) {
	l := statsLog(4, 3)
	l.Moments = []MomentLog{{Round: 0, Claimed: 80, Delivered: 50, Shipped: false, ShippedRound: -1}}
	tallies := []roundTally{
		{heard: []float64{80}},
		{heard: []float64{90, 80}},
		{heard: []float64{80, 90, 100, 70}},
	}
	m := computeStats(&l, tallies).Moments[0]
	wantHeard := []Spread{{1, 80, 80, 80}, {2, 80, 80, 90}, {4, 70, 80, 100}}
	wantGap := []Spread{{1, -30, -30, -30}, {2, -40, -40, -30}, {4, -50, -40, -20}}
	if !slices.Equal(m.Heard, wantHeard) {
		t.Errorf("heard = %+v, want %+v", m.Heard, wantHeard)
	}
	if !slices.Equal(m.Gap, wantGap) {
		t.Errorf("gap = %+v, want %+v", m.Gap, wantGap)
	}
}

func TestStatsNobodyHeard(t *testing.T) {
	l := statsLog(3, 2)
	l.Moments = []MomentLog{{Round: 0, Claimed: 60, Delivered: 60, ShippedRound: -1}}
	s := computeStats(&l, make([]roundTally, 2))
	m := s.Moments[0]
	if !slices.Equal(m.Heard, []Spread{{}, {}}) || !slices.Equal(m.Gap, []Spread{{}, {}}) {
		t.Errorf("heard %+v gap %+v, want two empty spreads each", m.Heard, m.Gap)
	}
	if m.RoundsTo50 != -1 || m.Drift == nil || len(m.Drift) != 0 || m.ShipShock != 0 {
		t.Errorf("got %+v, want roundsTo50 -1, empty drift, no ship shock", m)
	}
	// Empty lists, not null, so the client never sees a missing array.
	j, _ := json.Marshal(s)
	if bytes.Contains(j, []byte("null")) {
		t.Errorf("stats JSON has a null: %s", j)
	}
}

func TestStatsRoundsTo50(t *testing.T) {
	for _, c := range []struct {
		name   string
		blobs  int
		counts []int // blobs that have heard, per round of the story
		want   int
	}{
		{"never", 4, []int{1, 1, 1}, -1},
		{"first round", 4, []int{2, 3, 4}, 1},
		{"exactly half", 4, []int{1, 2, 4}, 2},
		{"odd town rounds up", 3, []int{1, 1, 2}, 3},
		{"single blob", 1, []int{0, 1}, 2},
		{"no rounds yet", 4, nil, -1},
	} {
		t.Run(c.name, func(t *testing.T) {
			l := statsLog(c.blobs, len(c.counts))
			l.Moments = []MomentLog{{Round: 0, Claimed: 50, Delivered: 50, ShippedRound: -1}}
			tallies := make([]roundTally, len(c.counts))
			for r, n := range c.counts {
				tallies[r].heard = make([]float64, n)
			}
			if got := computeStats(&l, tallies).Moments[0].RoundsTo50; got != c.want {
				t.Errorf("roundsTo50 = %d, want %d", got, c.want)
			}
		})
	}
}

func TestStatsMomentsSplitRounds(t *testing.T) {
	// Two stories two rounds apart; the second has one round played so far.
	l := statsLog(2, 3)
	l.Moments = []MomentLog{
		{Round: 0, Claimed: 50, Delivered: 40, ShippedRound: -1},
		{Round: 2, Claimed: 90, Delivered: 30, ShippedRound: -1},
	}
	l.Rounds[1].Events = []RunEvent{{From: 0, To: []int{1}, Claim: 60, Hop: 1}}
	l.Rounds[2].Events = []RunEvent{{From: 1, To: []int{0}, Claim: 99, Hop: 1}}
	tallies := []roundTally{{heard: []float64{50}}, {heard: []float64{50, 60}}, {heard: []float64{90}}}
	s := computeStats(&l, tallies)
	if len(s.Moments) != 2 || len(s.Moments[0].Heard) != 2 || len(s.Moments[1].Heard) != 1 {
		t.Fatalf("moment rounds: %+v", s.Moments)
	}
	if s.Moments[1].Gap[0] != (Spread{1, -60, -60, -60}) {
		t.Errorf("second story gap %+v, want -60 (30 delivered - 90 heard)", s.Moments[1].Gap[0])
	}
	if want := []HopDrift{{Hop: 1, N: 1, Mean: 10}}; !slices.Equal(s.Moments[0].Drift, want) {
		t.Errorf("first story drift %+v, want %+v", s.Moments[0].Drift, want)
	}
	if want := []HopDrift{{Hop: 1, N: 1, Mean: 9}}; !slices.Equal(s.Moments[1].Drift, want) {
		t.Errorf("second story drift %+v, want %+v", s.Moments[1].Drift, want)
	}
}

func TestStatsDriftPerHop(t *testing.T) {
	l := statsLog(4, 2)
	l.Moments = []MomentLog{{Round: 0, Claimed: 80, Delivered: 80, ShippedRound: -1}}
	l.Rounds[0].Events = []RunEvent{
		{From: 0, To: []int{1}, Claim: 90, Hop: 1},
		{From: 1, To: []int{2, 3}, Post: true, Claim: 70, Hop: 1},
		{From: 2, To: []int{1}, Scroll: true, Claim: 70, Hop: 1}, // a scroll is not a new telling
	}
	l.Rounds[1].Events = []RunEvent{
		{From: 2, To: []int{3}, Claim: 95, Hop: 2},
		{From: 3, To: []int{0}, Claim: 100, Hop: 4},
		{From: 3, To: []int{1}, Claim: 85.4, Hop: 4},
	}
	got := computeStats(&l, make([]roundTally, 2)).Moments[0].Drift
	want := []HopDrift{{Hop: 1, N: 2, Mean: 0}, {Hop: 2, N: 1, Mean: 15}, {Hop: 4, N: 2, Mean: 12.7}}
	if !slices.Equal(got, want) {
		t.Errorf("drift = %+v, want %+v", got, want)
	}
}

func TestStatsShipShock(t *testing.T) {
	l := statsLog(4, 3)
	l.Moments = []MomentLog{{Round: 0, Claimed: 90, Delivered: 30, Shipped: true, ShippedRound: 2}}
	tallies := []roundTally{{shipDP: 99}, {}, {shipDP: -41}} // only the ship round counts
	if got := computeStats(&l, tallies).Moments[0].ShipShock; got != -10.3 {
		t.Errorf("ship shock = %v, want -10.3 (-41 over 4 blobs, rounded)", got)
	}
	l.Moments[0].Shipped, l.Moments[0].ShippedRound = false, -1
	if got := computeStats(&l, tallies).Moments[0].ShipShock; got != 0 {
		t.Errorf("unshipped ship shock = %v, want 0", got)
	}
}

func TestStatsInterestParts(t *testing.T) {
	for _, c := range []struct {
		name                       string
		gain, company, decay       float64 // town totals
		wantG, wantC, wantD, share float64
	}{
		// Two blobs: hearings add 10, decay takes 0.6, so decay is 0.3 of 5.3 per blob.
		{"hearings win", 10, 0, -0.6, 5, 0, -0.3, 5.7},
		{"hearings only lower interest", -2, 0, -1, -1, 0, -0.5, 100},
		{"still town", 0, 0, 0, 0, 0, 0, 0},
		{"decay lifts a bored town", 3, 0, 1, 1.5, 0, 0.5, 0},
		{"announcement", 1, 20, -2, 0.5, 10, -1, 66.7},
	} {
		t.Run(c.name, func(t *testing.T) {
			l := statsLog(2, 1)
			got := computeStats(&l, []roundTally{{gain: c.gain, company: c.company, decay: c.decay}}).Rounds[0]
			if got.Gain != c.wantG || got.Company != c.wantC || got.Decay != c.wantD || got.DecayShare != c.share {
				t.Errorf("got %+v, want gain %v company %v decay %v share %v", got, c.wantG, c.wantC, c.wantD, c.share)
			}
		})
	}
}

// TestTalliesReconcile plays run's social loop by hand and checks the tallies against the true
// state: the interest parts add up to the change in mean interest, the ship part is the ship's
// own perception change, and heard is every blob that has heard the story.
func TestTalliesReconcile(t *testing.T) {
	a, err := content.LoadAnnouncements()
	if err != nil {
		t.Fatal(err)
	}
	for _, choices := range [][]string{allBold, allHonest} {
		for seed := uint64(1); seed <= 3; seed++ {
			t.Run(fmt.Sprintf("%s/seed%d", choices[0], seed), func(t *testing.T) {
				rng := NewRNG(seed)
				st := NewState(NewTown(rng), StubBrain{})
				n := float64(len(st.blobs))
				mean := func(f func(blobState) float64) float64 {
					x := 0.0
					for _, b := range st.blobs {
						x += f(b)
					}
					return x
				}
				interest := func(b blobState) float64 { return b.interest }
				perception := func(b blobState) float64 { return b.perception }
				for r := range RunRounds {
					k := r / MomentEvery
					var o content.Option
					for _, x := range a.Moments[k].Options {
						if x.ID == choices[k] {
							o = x
						}
					}
					i0 := mean(interest)
					shipDP := 0.0
					switch r % MomentEvery {
					case 0:
						st.announce(float64(o.Claimed), rng)
					case ShipAfter:
						p0 := mean(perception)
						st.ship(float64(o.Claimed), float64(o.Delivered), rng)
						shipDP = mean(perception) - p0
					}
					st.Step(rng)
					tl := st.tallies[r]
					if d := mean(interest) - i0; math.Abs(tl.gain+tl.company+tl.decay-d) > 1e-9 {
						t.Fatalf("round %d: parts %v+%v+%v, interest changed %v", r, tl.gain, tl.company, tl.decay, d)
					}
					if math.Abs(tl.shipDP-shipDP) > 1e-9 {
						t.Fatalf("round %d: ship tally %v, ship moved perception %v", r, tl.shipDP, shipDP)
					}
					var heard []float64
					for _, b := range st.blobs {
						if b.hasHeard {
							heard = append(heard, b.heard)
						}
					}
					if !slices.Equal(tl.heard, heard) {
						t.Fatalf("round %d: heard tally %v, state %v", r, tl.heard, heard)
					}
				}
				if len(st.tallies) != RunRounds || n == 0 {
					t.Fatalf("%d tallies", len(st.tallies))
				}
			})
		}
	}
}

// checkStats checks a whole run's Stats: aligned with the log, in range, and the interest parts
// add up to the logged change in average interest.
func checkStats(t *testing.T, l RunLog) {
	t.Helper()
	s := l.Stats
	if len(s.Moments) != len(l.Moments) || len(s.Rounds) != len(l.Rounds) {
		t.Fatalf("stats for %d moments, %d rounds; log has %d, %d", len(s.Moments), len(s.Rounds), len(l.Moments), len(l.Rounds))
	}
	for k, m := range s.Moments {
		if len(m.Heard) != MomentEvery || len(m.Gap) != MomentEvery {
			t.Errorf("moment %d: %d heard, %d gap entries, want %d", k, len(m.Heard), len(m.Gap), MomentEvery)
		}
		for j := range m.Heard {
			h, g := m.Heard[j], m.Gap[j]
			if h.N != g.N || h.N < 0 || h.N > len(l.Town.Blobs) || !(h.P10 <= h.P50 && h.P50 <= h.P90) || !(g.P10 <= g.P50 && g.P50 <= g.P90) {
				t.Errorf("moment %d round %d: heard %+v gap %+v", k, j, h, g)
			}
			score(t, "heard", h.P10)
			score(t, "heard", h.P90)
			if g.P10 < -100 || g.P90 > 100 {
				t.Errorf("moment %d round %d: gap %+v out of range", k, j, g)
			}
		}
		if m.RoundsTo50 != -1 && (m.RoundsTo50 < 1 || m.RoundsTo50 > MomentEvery) {
			t.Errorf("moment %d: roundsTo50 %d", k, m.RoundsTo50)
		}
		for i, d := range m.Drift {
			if d.Hop < 1 || d.N < 1 || (i > 0 && d.Hop <= m.Drift[i-1].Hop) {
				t.Errorf("moment %d: drift %+v", k, m.Drift)
			}
		}
	}
	prev := 0.0
	for _, b := range l.Town.Blobs {
		prev += float64(b.Interest) / float64(len(l.Town.Blobs))
	}
	for r, rs := range s.Rounds {
		score(t, "decay share", rs.DecayShare)
		score(t, "anger mean", rs.AngerMean)
		score(t, "anger dominant", rs.AngerDominant)
		// Average interest and each part are rounded to 0.1.
		d := l.Rounds[r].AvgInterest - prev
		if diff := math.Abs(rs.Gain + rs.Company + rs.Decay - d); diff > 0.25+1e-9 {
			t.Errorf("round %d: parts %+v add to %v, average interest moved %v", r, rs, rs.Gain+rs.Company+rs.Decay, d)
		}
		// Only an announcement or a ship is the company's doing.
		if r%MomentEvery != 0 && r%MomentEvery != ShipAfter && rs.Company != 0 {
			t.Errorf("round %d: company part %v off an announcement or ship", r, rs.Company)
		}
		prev = l.Rounds[r].AvgInterest
	}
}

func TestStatsDeterministic(t *testing.T) {
	for _, seed := range []uint64{1, 7, MaxSeed} {
		a, _ := json.Marshal(mustRun(t, seed, goldenChoices).Stats)
		b, _ := json.Marshal(mustRun(t, seed, goldenChoices).Stats)
		if !bytes.Equal(a, b) {
			t.Fatalf("seed %d: Stats bytes differ between runs", seed)
		}
	}
}

// A run's stats are computed from the log and the tallies alone: recomputing gives the same.
func TestStatsMatchLog(t *testing.T) {
	rng := NewRNG(5)
	st := NewState(NewTown(rng), StubBrain{})
	l := NewRunLog(5, st.Town)
	l.Moments = []MomentLog{{Round: 0, Claimed: 95, Delivered: 40, ShippedRound: -1}}
	st.announce(95, rng)
	for range MomentEvery {
		l.Rounds = append(l.Rounds, st.Step(rng))
	}
	a := computeStats(&l, st.tallies)
	b := computeStats(&l, st.tallies)
	if !reflect.DeepEqual(a, b) {
		t.Fatal("computeStats is not repeatable")
	}
	if a.Moments[0].RoundsTo50 == -1 || a.Moments[0].Heard[MomentEvery-1].P50 <= 50 {
		t.Errorf("a bold story should reach half the town and be heard as bold: %+v", a.Moments[0])
	}
}
