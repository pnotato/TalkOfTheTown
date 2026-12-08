package sim

import (
	"fmt"
	"math"
	"math/rand/v2"
	"slices"

	"talkofthetown/internal/sim/nav"
)

// MODEL.md#habits
const (
	PlaceHops      = 3  // a blob at a place stands within this many hops of it
	StayNeighbours = 3  // a blob only settles where others can walk round it
	StayMinTicks   = 20 // shortest and longest stay at home or a regular spot
	StayMaxTicks   = 60
	HangoutCount   = 8  // most gathering spots on a map
	HangoutRoom    = 19 // stay nodes a gathering spot needs within PlaceHops
	NearHangouts   = 3  // a household's regular spot is one of this many nearest its home
	FollowAge      = 13 // under this age a blob stays with a parent
)

// Where a blob goes next, in percent: home, a regular spot, or else it
// wanders. MODEL.md#habits
const (
	HomePct        = 40
	SpotPct        = 45
	ElderHomePct   = 60
	ElderSpotPct   = 35
	RecluseHomePct = 90
	RecluseSpotPct = 0
)

// habit is where one blob likes to be, as walk graph nodes.
type habit struct {
	home             int
	spots            [2]int // its household's regular spot, and one of its own
	parent           int    // the parent it stays with, or -1
	homePct, spotPct int
}

// stayNodes are the goals a blob may settle on: those with room to pass it.
func stayNodes(g *nav.Graph, goals []int) []int {
	var out []int
	for _, v := range goals {
		if len(g.Neighbors(v)) >= StayNeighbours {
			out = append(out, v)
		}
	}
	return out
}

// spread picks up to n of nodes, spread out: first nodes[0], then again and
// again the node furthest from those picked, while that is more than gap
// hops. It draws nothing.
func spread(g *nav.Graph, nodes []int, n, gap int) []int {
	if len(nodes) == 0 || n <= 0 {
		return nil
	}
	out := []int{nodes[0]}
	for len(out) < n {
		next, far := -1, gap
		for _, v := range nodes {
			d := math.MaxInt
			for _, u := range out {
				d = min(d, g.Hops(u, v))
			}
			if d > far {
				next, far = v, d
			}
		}
		if next < 0 {
			break
		}
		out = append(out, next)
	}
	return out
}

// hangouts are a map's gathering spots: roomy stay nodes whose places do not
// overlap, the first in the map's main gathering place.
func hangouts(g *nav.Graph, stays []int) []int {
	var roomy []int
	for _, v := range stays {
		room := 0
		for _, u := range stays {
			if g.Hops(u, v) <= PlaceHops {
				room++
			}
		}
		if room >= HangoutRoom {
			roomy = append(roomy, v)
		}
	}
	return spread(g, roomy, HangoutCount, 2*PlaceHops)
}

// neighbourhoods splits goals into n patches of the same size, give or take
// one, from the map's edges in: each patch is the free node furthest from
// goals[0] (the middle of the main gathering place) and the free nodes
// nearest it. It draws nothing.
func neighbourhoods(g *nav.Graph, goals []int, n int) [][]int {
	out := make([][]int, n)
	free := slices.Clone(goals)
	for k := range out {
		if len(free) == 0 {
			break
		}
		edge := free[0]
		for _, v := range free {
			if g.Hops(goals[0], v) > g.Hops(goals[0], edge) {
				edge = v
			}
		}
		slices.SortStableFunc(free, func(a, b int) int { return g.Hops(edge, a) - g.Hops(edge, b) })
		size := len(free) / (n - k)
		out[k], free = free[:size:size], free[size:]
	}
	return out
}

// newHabits places the town's homes on g and draws every blob's regular
// spots. Each home takes a random stay node of its own in its neighbourhood's
// patch.
func newHabits(g *nav.Graph, goals, stays []int, t Town, rng *rand.Rand) ([]habit, error) {
	spots := hangouts(g, stays)
	if len(spots) == 0 {
		return nil, fmt.Errorf("habits: no gathering spot in %d stay nodes", len(stays))
	}
	patches := neighbourhoods(g, goals, NeighbourhoodCount)
	for k, p := range patches {
		patches[k] = stayNodes(g, p)
		shuffleInts(rng, patches[k])
	}
	hs := make([]habit, len(t.Blobs))
	for _, hm := range t.Homes {
		patch := patches[hm.NeighbourhoodID]
		if len(patch) == 0 {
			return nil, fmt.Errorf("habits: no room for home %d in neighbourhood %d", hm.ID, hm.NeighbourhoodID)
		}
		home := patch[0]
		patches[hm.NeighbourhoodID] = patch[1:]
		near := slices.Clone(spots)
		slices.SortStableFunc(near, func(a, b int) int { return g.Hops(home, a) - g.Hops(home, b) })
		regular := near[rng.IntN(min(NearHangouts, len(near)))]
		for _, b := range hm.Residents {
			h := habit{home: home, spots: [2]int{regular, spots[rng.IntN(len(spots))]}, parent: -1}
			switch B := t.Blobs[b]; {
			case hasTrait(B, TraitRecluse):
				h.homePct, h.spotPct = RecluseHomePct, RecluseSpotPct
			case B.Age >= ElderMinAge:
				h.homePct, h.spotPct = ElderHomePct, ElderSpotPct
			default:
				h.homePct, h.spotPct = HomePct, SpotPct
			}
			hs[b] = h
		}
	}
	for _, f := range t.Families {
		for k, c := range f.Children {
			if t.Blobs[c].Age < FollowAge && len(f.Parents) > 0 {
				hs[c].parent = f.Parents[k%len(f.Parents)]
			}
		}
	}
	return hs, nil
}

// newTownWalker is newWalker for a town's blobs, with their habits: everyone
// starts round home. MODEL.md#spawn
func newTownWalker(g *nav.Graph, t Town, rng *rand.Rand) (*walker, error) {
	w, err := allocWalker(g, len(t.Blobs), rng)
	if err != nil {
		return nil, err
	}
	w.stays = stayNodes(g, w.goals)
	if w.habits, err = newHabits(g, w.goals, w.stays, t, rng); err != nil {
		return nil, err
	}
	for i := range w.goal {
		w.goal[i] = -1 // nobody's yet
	}
	for i, h := range w.habits {
		// A big household may not all fit at home, so look further and further
		// out. There is a goal for every blob (allocWalker checked).
		for far := PlaceHops; !w.pickGoal(i, w.goals, h.home, 0, far); far += PlaceHops {
			if far > g.Len() {
				return nil, fmt.Errorf("walker: no room for blob %d", i)
			}
		}
	}
	copy(w.at, w.goal)
	copy(w.began, w.goal)
	w.shuffleTies()
	return w, nil
}

// habitGoal gives blob i its next goal by its habits. It returns false if
// blob i wanders this time, or the place it chose is full. MODEL.md#habits
func (w *walker) habitGoal(i int) bool {
	h := &w.habits[i]
	if h.parent >= 0 {
		return w.pickGoal(i, w.goals, w.goal[h.parent], 0, PlaceHops)
	}
	place := h.home
	switch r := w.rng.IntN(100); {
	case r < h.homePct:
	case r < h.homePct+h.spotPct:
		place = h.spots[w.rng.IntN(len(h.spots))]
	default:
		return false
	}
	w.long[i] = w.pickGoal(i, w.stays, place, 0, PlaceHops)
	return w.long[i]
}

// nearness is near(a, b) of MODEL.md#partner-choice: it halves with each hop
// between a and b, averaged over where the round's walk began and ended.
func (w *walker) nearness(a, b int) float64 {
	return w.halves[w.g.Hops(w.began[a], w.began[b])+w.g.Hops(w.at[a], w.at[b])]
}
