package sim

import (
	"bytes"
	"fmt"
	"math"
	"slices"
	"testing"

	"talkofthetown/internal/sim/nav"
)

var mapNames = []string{MapCity, MapTown, MapHarbour}

func mustMapGraph(t testing.TB, name string) *nav.Graph {
	t.Helper()
	g, err := mapGraph(name)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func mustRunMap(t testing.TB, name string, seed uint64, choices []string) RunLog {
	t.Helper()
	l, err := RunMap(name, seed, choices, StubBrain{})
	if err != nil {
		t.Fatal(err)
	}
	return l
}

// mustTownWalker is the walker a run with this seed uses.
func mustTownWalker(t testing.TB, g *nav.Graph, seed uint64) *walker {
	t.Helper()
	w, err := newTownWalker(g, NewTown(NewRNG(seed)), NewMoveRNG(seed))
	if err != nil {
		t.Fatal(err)
	}
	return w
}

func TestSpread(t *testing.T) {
	g := ring(t, 12)
	all := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}
	for _, tt := range []struct {
		name   string
		nodes  []int
		n, gap int
		want   []int
	}{
		{"furthest first", all, 4, 0, []int{0, 6, 3, 9}},
		{"stops at the gap", all, 4, 3, []int{0, 6}},
		{"more than there are", []int{5, 6}, 4, 0, []int{5, 6}},
		{"none", nil, 4, 0, nil},
	} {
		if got := spread(g, tt.nodes, tt.n, tt.gap); !slices.Equal(got, tt.want) {
			t.Errorf("%s: %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestNeighbourhoods(t *testing.T) {
	g := ring(t, 12)
	goals := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	got := neighbourhoods(g, goals, 3)
	// Node 6 is furthest from 0, so the first patch forms round it; the last
	// is what is left, round the middle.
	want := [][]int{{6, 5, 7}, {3, 2, 4, 1}, {8, 9, 10, 0}}
	for k := range want {
		slices.Sort(want[k])
		slices.Sort(got[k])
	}
	if !slices.EqualFunc(got, want, slices.Equal) {
		t.Errorf("patches %v, want %v", got, want)
	}
	if !slices.IsSorted(goals) {
		t.Errorf("goals were reordered: %v", goals)
	}
}

// TestMapPlaces: every map has gathering spots whose places do not overlap,
// and room for far more homes than a town has in every neighbourhood.
func TestMapPlaces(t *testing.T) {
	const wantHangouts, wantRoom = 3, 25
	for _, name := range mapNames {
		w := mustTownWalker(t, mustMapGraph(t, name), 1)
		spots := hangouts(w.g, w.stays)
		if len(spots) < wantHangouts || len(spots) > HangoutCount {
			t.Errorf("%s: %d gathering spots, want %d..%d", name, len(spots), wantHangouts, HangoutCount)
		}
		for i, a := range spots {
			for _, b := range spots[i+1:] {
				if h := w.g.Hops(a, b); h <= 2*PlaceHops {
					t.Errorf("%s: gathering spots %d and %d are %d hops apart", name, a, b, h)
				}
			}
		}
		for k, p := range neighbourhoods(w.g, w.goals, NeighbourhoodCount) {
			if n := len(stayNodes(w.g, p)); n < wantRoom {
				t.Errorf("%s: neighbourhood %d has room for %d homes, want >= %d", name, k, n, wantRoom)
			}
		}
	}
}

func TestHabits(t *testing.T) {
	for _, name := range mapNames {
		g := mustMapGraph(t, name)
		for seed := uint64(1); seed <= 5; seed++ {
			t.Run(fmt.Sprintf("%s/%d", name, seed), func(t *testing.T) {
				town := NewTown(NewRNG(seed))
				w := mustTownWalker(t, g, seed)
				homes := map[int]int{} // node -> home
				var same, other, nSame, nOther float64
				for i, B := range town.Blobs {
					h := w.habits[i]
					if o, ok := homes[h.home]; ok && o != B.HomeID {
						t.Errorf("homes %d and %d share node %d", o, B.HomeID, h.home)
					}
					homes[h.home] = B.HomeID
					if !slices.Contains(w.stays, h.home) {
						t.Errorf("home %d is on node %d, where others can't walk round it", B.HomeID, h.home)
					}
					if d := g.Hops(w.at[i], h.home); d > 3*PlaceHops {
						t.Errorf("blob %d starts %d hops from home", i, d)
					}
					wantHome, wantSpot := HomePct, SpotPct
					switch {
					case hasTrait(B, TraitRecluse):
						wantHome, wantSpot = RecluseHomePct, RecluseSpotPct
					case B.Age >= ElderMinAge:
						wantHome, wantSpot = ElderHomePct, ElderSpotPct
					}
					if h.homePct != wantHome || h.spotPct != wantSpot {
						t.Errorf("blob %d (age %d, %v): %d%% home %d%% spots, want %d%% %d%%", i, B.Age, B.Traits, h.homePct, h.spotPct, wantHome, wantSpot)
					}
					follows := B.Age < FollowAge && B.FamilyID != NoFamily
					if follows != (h.parent >= 0) {
						t.Errorf("blob %d (age %d) follows %d", i, B.Age, h.parent)
					} else if follows && !slices.Contains(town.Families[B.FamilyID].Parents, h.parent) {
						t.Errorf("blob %d follows %d, who is not its parent", i, h.parent)
					}
					for j, C := range town.Blobs[:i] {
						d := float64(g.Hops(h.home, w.habits[j].home))
						switch {
						case B.HomeID == C.HomeID:
							if h.home != w.habits[j].home || h.spots[0] != w.habits[j].spots[0] {
								t.Errorf("housemates %d and %d differ: %+v, %+v", i, j, h, w.habits[j])
							}
						case B.NeighbourhoodID == C.NeighbourhoodID:
							same += d
							nSame++
						default:
							other += d
							nOther++
						}
					}
				}
				if same, other := same/nSame, other/nOther; same > 0.8*other {
					t.Errorf("neighbours' homes are %.1f hops apart, other homes %.1f", same, other)
				}
			})
		}
	}
}

// TestHabitGoal checks where a blob goes next, one habit at a time.
func TestHabitGoal(t *testing.T) {
	g := hexPlaza(t)
	base := func(seed uint64) *walker {
		w := mustWalker(t, g, 2, seed)
		w.stays = stayNodes(g, w.goals)
		w.habits = []habit{{home: w.stays[0], spots: [2]int{w.stays[60], w.stays[100]}, parent: -1},
			{home: w.stays[0], parent: -1}}
		return w
	}
	near := func(w *walker, v int) bool { return g.Hops(v, w.goal[0]) <= PlaceHops }
	for _, tt := range []struct {
		name string
		set  func(w *walker)
		ok   func(w *walker) bool
		long bool
	}{
		{"home", func(w *walker) { w.habits[0].homePct = 100 },
			func(w *walker) bool { return near(w, w.habits[0].home) && slices.Contains(w.stays, w.goal[0]) }, true},
		{"a regular spot", func(w *walker) { w.habits[0].spotPct = 100 },
			func(w *walker) bool { return near(w, w.habits[0].spots[0]) || near(w, w.habits[0].spots[1]) }, true},
		{"wanders", func(w *walker) {},
			func(w *walker) bool {
				h := g.Hops(w.at[0], w.goal[0])
				return h >= WanderMinHops && h <= WanderMaxHops
			}, false},
		{"wanders when home is full", func(w *walker) { w.habits[0].homePct, w.stays = 100, nil },
			func(w *walker) bool {
				h := g.Hops(w.at[0], w.goal[0])
				return h >= WanderMinHops && h <= WanderMaxHops
			}, false},
		{"a child follows its parent", func(w *walker) { w.habits[0].homePct, w.habits[0].parent = 100, 1 },
			func(w *walker) bool { return near(w, w.goal[1]) }, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			for seed := range uint64(30) {
				w := base(seed)
				tt.set(w)
				w.long[0] = !tt.long
				if !w.newGoal(0) || !tt.ok(w) || w.goal[0] == w.goal[1] || w.long[0] != tt.long {
					t.Fatalf("seed %d: at %d goal %d (other's goal %d) long %v, want long %v", seed, w.at[0], w.goal[0], w.goal[1], w.long[0], tt.long)
				}
			}
		})
	}
}

// TestStayLength: a blob stays longer at home or a regular spot.
func TestStayLength(t *testing.T) {
	for seed := range uint64(30) {
		w := mustWalker(t, hexPlaza(t), 2, seed)
		w.long[0] = true
		w.update() // both stand on their goals, so both arrive
		if d := w.dwell[0]; d < StayMinTicks || d > StayMaxTicks {
			t.Fatalf("settles for %d ticks, want %d..%d", d, StayMinTicks, StayMaxTicks)
		}
		if d := w.dwell[1]; d < DwellMinTicks || d > DwellMaxTicks {
			t.Fatalf("dwells for %d ticks, want %d..%d", d, DwellMinTicks, DwellMaxTicks)
		}
	}
}

func TestNearness(t *testing.T) {
	w := mustWalker(t, ring(t, 12), 2, 1)
	for _, tt := range []struct {
		began, at [2]int
		want      float64
	}{
		{[2]int{0, 1}, [2]int{0, 1}, 0.5},
		{[2]int{0, 2}, [2]int{0, 2}, 0.25},
		{[2]int{0, 1}, [2]int{0, 3}, 0.25}, // 1 and 3 hops average 2
		{[2]int{0, 11}, [2]int{5, 4}, 0.5}, // round the ring
		{[2]int{0, 6}, [2]int{0, 6}, 1. / 64},
	} {
		copy(w.began, tt.began[:])
		copy(w.at, tt.at[:])
		if a, b := w.nearness(0, 1), w.nearness(1, 0); math.Abs(a-tt.want) > 1e-12 || a != b {
			t.Errorf("began %v at %v: near %v, %v, want %v", tt.began, tt.at, a, b, tt.want)
		}
	}
}

// TestNearnessSpansTheRound: near looks at the round's start and end.
func TestNearnessSpansTheRound(t *testing.T) {
	w := mustTownWalker(t, mustMapGraph(t, MapTown), 1)
	for range 5 {
		start := slices.Clone(w.at)
		w.round(TicksPerRound)
		if !slices.Equal(w.began, start) {
			t.Fatal("began is not where the round began")
		}
	}
}

func TestPartnerPrefersNear(t *testing.T) {
	town := Town{}
	for i := range 4 {
		// One home each, so only nearness and a recluse tell them apart.
		town.Blobs = append(town.Blobs, Blob{ID: i, HomeID: i, NeighbourhoodID: i, FamilyID: NoFamily, Shape: Shapes[i]})
	}
	town.Blobs[3].Traits = []Trait{TraitRecluse}
	s := NewState(town, StubBrain{})
	counts := func() (n [4]int) {
		rng := NewRNG(1)
		for range 9000 {
			n[s.partner(0, rng)]++
		}
		return n
	}
	if n := counts(); n[1] < 4200 || n[2] < 4200 {
		t.Errorf("with no positions, partners %v, want 1 and 2 about equally often", n)
	}
	s.near = func(a, b int) float64 { return []float64{1, 0.5, 0.25, 1}[b] }
	if n := counts(); n[0] > 0 || n[3] > 0 || n[1] < 5700 || n[1] > 6300 {
		t.Errorf("partners %v, want blob 1 twice as often as blob 2, never self or a recluse", n)
	}
	// Far is unlikely, never impossible: with one other blob, it is chosen.
	s.near = func(a, b int) float64 { return pick(b == 2, 1e-40, 0) }
	if p := s.partner(0, NewRNG(1)); p != 2 {
		t.Errorf("partner %d, want the only one, 2", p)
	}
}

// TestTalkersStandTogether: on every map, a talker's partner is usually close
// by, housemates spend time together, and paths still do not depend on the
// player's choices.
func TestTalkersStandTogether(t *testing.T) {
	const seeds, reach = 5, 5.0
	for _, name := range mapNames {
		t.Run(name, func(t *testing.T) {
			g := mustMapGraph(t, name)
			var talks, close, together, homePairs, crowd, pairs float64
			for seed := uint64(1); seed <= seeds; seed++ {
				l := mustRunMap(t, name, seed, allHonest)
				if !bytes.Equal(movesJSON(l), movesJSON(mustRunMap(t, name, seed, allBold))) {
					t.Fatalf("seed %d: paths depend on the choices", seed)
				}
				for _, rd := range l.Rounds {
					apart := func(a, b int) float64 {
						p, q := g.Nodes[rd.Paths[a][TicksPerRound]], g.Nodes[rd.Paths[b][TicksPerRound]]
						return math.Hypot(p.X-q.X, p.Z-q.Z)
					}
					for _, e := range rd.Events {
						if !e.Post && !e.Scroll {
							talks++
							close += pick(apart(e.From, e.To[0]) <= 2*reach, 1, 0)
						}
					}
					for i, B := range l.Town.Blobs {
						for j, C := range l.Town.Blobs[:i] {
							near := pick(apart(i, j) <= reach, 1, 0)
							if B.HomeID == C.HomeID {
								together += near
								homePairs++
							} else {
								crowd += near
								pairs++
							}
						}
					}
				}
			}
			t.Logf("talks within %v units: %.2f; within %v of a housemate %.2f, of anyone else %.3f", 2*reach, close/talks, reach, together/homePairs, crowd/pairs)
			if close/talks < 0.75 {
				t.Errorf("only %.2f of talks are within %v units", close/talks, 2*reach)
			}
			if together/homePairs < 3*crowd/pairs {
				t.Errorf("housemates are within %v units %.3f of the time, others %.3f", reach, together/homePairs, crowd/pairs)
			}
		})
	}
}
