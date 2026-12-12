package sim

import (
	"cmp"
	_ "embed"
	"math/rand/v2"
	"slices"
	"strings"
)

// Shape is a blob's fictional culture.
type Shape string

const (
	ShapeSquare   Shape = "square"
	ShapeCircle   Shape = "circle"
	ShapeTriangle Shape = "triangle"
	ShapeStar     Shape = "star"
	ShapeTear     Shape = "tear"
	ShapeCapsule  Shape = "capsule"
)

// Trait is a personality or special tag.
type Trait string

const (
	TraitSkeptic        Trait = "skeptic"
	TraitGullible       Trait = "gullible"
	TraitQuiet          Trait = "quiet"
	TraitChatty         Trait = "chatty"
	TraitUnconvincing   Trait = "unconvincing"
	TraitCharismatic    Trait = "charismatic"
	TraitFamilyOriented Trait = "family-oriented"
	TraitRecluse        Trait = "recluse"
	TraitLeader         Trait = "leader"
)

// NoFamily is the FamilyID of a blob (or home) not in a family.
const NoFamily = -1

// MODEL.md#population
const TownSize = 100

// MODEL.md#ages
const (
	ChildCount  = 20
	AdultCount  = 60
	ElderCount  = 20
	ChildMinAge = 5
	AdultMinAge = 18
	ElderMinAge = 65
	ElderMaxAge = 94
)

// ageBands deals count blobs an age from lo to hi each; the counts add up to TownSize, and to
// ChildCount, AdultCount and ElderCount. MODEL.md#ages
var ageBands = [...]struct{ lo, hi, count int }{
	{ChildMinAge, 9, 7}, {10, 14, 8}, {15, 17, 5},
	{AdultMinAge, 24, 8}, {25, 34, 14}, {35, 44, 14}, {45, 54, 12}, {55, 64, 12},
	{ElderMinAge, 69, 6}, {70, 74, 5}, {75, 79, 4}, {80, 84, 3}, {85, ElderMaxAge, 2},
}

// MODEL.md#families
const (
	FamilyCount       = 10
	TwoParentFamilies = 7
	ParentMinAgeGap   = 18 // to the oldest child
	ParentMaxAgeGap   = 45 // to the youngest child
	FamilyBlobCount   = 37
)

// familyChildCounts is shuffled and dealt to families. MODEL.md#families
var familyChildCounts = [FamilyCount]int{1, 1, 1, 2, 2, 2, 2, 3, 3, 3}

// Shapes in fixed order; ShapeCounts gives each one's exact count. MODEL.md#shapes
var (
	Shapes      = [...]Shape{ShapeSquare, ShapeCircle, ShapeTriangle, ShapeStar, ShapeTear, ShapeCapsule}
	ShapeCounts = [...]int{17, 17, 17, 17, 16, 16}
)

// MODEL.md#shapes: families 1–6 get one shape each, 7–10 four distinct shapes.
const singleShapeFamilies = 6

// MODEL.md#recluses
const RecluseCount = 5

// Tag-count odds in percent. MODEL.md#tag-count
const (
	OneTagPct   = 25
	TwoTagPct   = 60
	ThreeTagPct = 15
)

// Category is a personality category with a low and high tag.
type Category struct {
	Name   string
	Low    Trait
	High   Trait
	LowPct int // chance of Low when chosen, percent. MODEL.md#tag-choice
}

// Categories in fixed order. MODEL.md#tag-choice
var Categories = [...]Category{
	{"credulity", TraitSkeptic, TraitGullible, 50},
	{"socialness", TraitQuiet, TraitChatty, 80},
	{"persuasiveness", TraitUnconvincing, TraitCharismatic, 50},
}

const persuasiveness = 2 // index into Categories

// MODEL.md#homes
const (
	TwoPersonHomes = 24
	OnePersonHomes = 15
	HomeCount      = FamilyCount + TwoPersonHomes + OnePersonHomes
)

// MODEL.md#neighbourhoods
const NeighbourhoodCount = 5

// Starting scores are survey answers, dealt by age band: each answer has a score and the percent
// of each band that gave it. MODEL.md#starting-scores
const (
	startBand2Age         = 35 // bands are under 35, 35–54 and 55 and over
	startBand3Age         = 55
	startPerceptionJitter = 6
	startInterestJitter   = 3
)

var (
	startPerceptionCentre = []int{80, 62, 50, 38, 20}
	startPerceptionPct    = [3][]int{{19, 33, 9, 21, 18}, {7, 32, 15, 28, 18}, {4, 26, 18, 30, 22}}
	startInterestCentre   = []int{45, 23, 12, 3}
	startInterestPct      = [3][]int{{21, 45, 24, 10}, {16, 40, 32, 12}, {5, 42, 38, 15}}
)

// Blob is one townsperson. FamilyID is NoFamily (-1) when not in a family.
type Blob struct {
	ID              int      `json:"id"`
	Name            string   `json:"name"`
	Shape           Shape    `json:"shape"`
	Age             int      `json:"age"`
	Traits          []Trait  `json:"traits"`
	Perception      int      `json:"perception"`
	Interest        int      `json:"interest"`
	Emotions        Emotions `json:"emotions"`
	FamilyID        int      `json:"familyId"`
	HomeID          int      `json:"homeId"`
	NeighbourhoodID int      `json:"neighbourhoodId"`
}

// Family is parents and children sharing a shape and home.
type Family struct {
	ID       int   `json:"id"`
	Parents  []int `json:"parents"`
	Children []int `json:"children"`
	HomeID   int   `json:"homeId"`
}

// Home is where blobs live. FamilyID is NoFamily for non-family homes.
type Home struct {
	ID              int   `json:"id"`
	NeighbourhoodID int   `json:"neighbourhoodId"`
	FamilyID        int   `json:"familyId"`
	Residents       []int `json:"residents"`
}

// Town is the full generated population.
type Town struct {
	Blobs    []Blob   `json:"blobs"`
	Families []Family `json:"families"`
	Homes    []Home   `json:"homes"`
}

//go:embed names.txt
var namesFile string

var names = strings.Split(strings.TrimSpace(namesFile), "\n")

// NewTown builds a town following MODEL.md#generation-order.
// All randomness comes from rng.
func NewTown(rng *rand.Rand) Town {
	blobs := make([]Blob, TownSize)
	for i := range blobs {
		blobs[i] = Blob{ID: i, FamilyID: NoFamily}
	}
	special := make([]map[Trait]bool, TownSize)
	for i := range special {
		special[i] = map[Trait]bool{}
	}

	// 1. Ages.
	ages := make([]int, 0, TownSize)
	for _, b := range ageBands {
		for range b.count {
			ages = append(ages, uniform(rng, b.lo, b.hi))
		}
	}
	shuffleInts(rng, ages)
	var children, adults []int
	for i, age := range ages {
		blobs[i].Age = age
		switch {
		case age < AdultMinAge:
			children = append(children, i)
		case age < ElderMinAge:
			adults = append(adults, i)
		}
	}

	// 2. Families.
	childCounts := familyChildCounts
	rng.Shuffle(FamilyCount, func(i, j int) { childCounts[i], childCounts[j] = childCounts[j], childCounts[i] })
	parentCounts := make([]int, FamilyCount)
	for i := range parentCounts {
		parentCounts[i] = 1
		if i < TwoParentFamilies {
			parentCounts[i] = 2
		}
	}
	rng.Shuffle(FamilyCount, func(i, j int) { parentCounts[i], parentCounts[j] = parentCounts[j], parentCounts[i] })
	shuffleInts(rng, children)
	shuffleInts(rng, adults)
	families := make([]Family, FamilyCount)
	nc := 0
	for f := range families {
		fam := Family{ID: f, Children: children[nc : nc+childCounts[f]]}
		nc += childCounts[f]
		for range parentCounts[f] {
			k := pickParent(blobs, adults, fam)
			p := adults[k]
			adults = slices.Delete(adults, k, k+1)
			if lo, hi := parentAges(blobs, fam); blobs[p].Age < lo || blobs[p].Age > hi {
				blobs[p].Age = uniform(rng, lo, hi) // no free adult fits: redraw this one's age
			}
			fam.Parents = append(fam.Parents, p)
		}
		for _, m := range members(fam) {
			blobs[m].FamilyID = f
			special[m][TraitFamilyOriented] = true
		}
		families[f] = fam
	}

	// 3. Shapes.
	slots := ShapeCounts
	first := rng.Perm(len(Shapes))
	second := rng.Perm(len(Shapes))
	for f, fam := range families {
		s := first[f%len(Shapes)]
		if f >= singleShapeFamilies {
			s = second[f-singleShapeFamilies]
		}
		for _, m := range members(fam) {
			blobs[m].Shape = Shapes[s]
		}
		slots[s] -= len(members(fam))
	}
	var loose []int
	for i := range blobs {
		if blobs[i].FamilyID == NoFamily {
			loose = append(loose, i)
		}
	}
	shuffleInts(rng, loose)
	k := 0
	for s := range Shapes {
		for range slots[s] {
			blobs[loose[k]].Shape = Shapes[s]
			k++
		}
	}

	// 4. Leaders.
	for _, s := range Shapes {
		var cands []int
		for i, b := range blobs {
			if b.Shape == s && b.Age >= AdultMinAge {
				cands = append(cands, i)
			}
		}
		special[cands[rng.IntN(len(cands))]][TraitLeader] = true
	}

	// 5. Recluses.
	var cands []int
	for i, b := range blobs {
		if b.FamilyID == NoFamily && b.Age >= AdultMinAge && !special[i][TraitLeader] {
			cands = append(cands, i)
		}
	}
	shuffleInts(rng, cands)
	for _, i := range cands[:RecluseCount] {
		special[i][TraitRecluse] = true
	}

	// 6. Traits.
	for i := range blobs {
		n := rollTagCount(rng)
		var chosen []int
		if special[i][TraitLeader] {
			others := []int{0, 1}
			shuffleInts(rng, others)
			chosen = append([]int{persuasiveness}, others[:n-1]...)
		} else {
			chosen = rng.Perm(len(Categories))[:n]
		}
		var tags [len(Categories)]Trait
		for _, c := range chosen {
			cat := Categories[c]
			if c == persuasiveness && special[i][TraitLeader] {
				tags[c] = cat.High
			} else if rng.IntN(100) < cat.LowPct {
				tags[c] = cat.Low
			} else {
				tags[c] = cat.High
			}
		}
		traits := []Trait{}
		for _, t := range tags {
			if t != "" {
				traits = append(traits, t)
			}
		}
		for _, t := range []Trait{TraitFamilyOriented, TraitRecluse, TraitLeader} {
			if special[i][t] {
				traits = append(traits, t)
			}
		}
		blobs[i].Traits = traits
	}

	// 7. Homes and neighbourhoods. Ids: family homes, two-person, one-person.
	homes := make([]Home, 0, HomeCount)
	for f := range families {
		families[f].HomeID = len(homes)
		homes = append(homes, Home{ID: len(homes), FamilyID: f, Residents: members(families[f])})
	}
	var recluses, rest []int
	for _, i := range loose {
		if special[i][TraitRecluse] {
			recluses = append(recluses, i)
		} else {
			rest = append(rest, i)
		}
	}
	shuffleInts(rng, rest)
	// Couples are near each other in age: sort those who live in pairs and pair neighbours.
	paired := rest[:2*TwoPersonHomes]
	slices.SortStableFunc(paired, func(i, j int) int { return cmp.Compare(blobs[i].Age, blobs[j].Age) })
	for h := range TwoPersonHomes {
		homes = append(homes, Home{ID: len(homes), FamilyID: NoFamily, Residents: []int{paired[2*h], paired[2*h+1]}})
	}
	for _, i := range append(recluses, rest[2*TwoPersonHomes:]...) {
		homes = append(homes, Home{ID: len(homes), FamilyID: NoFamily, Residents: []int{i}})
	}
	for k, h := range rng.Perm(HomeCount) {
		homes[h].NeighbourhoodID = k % NeighbourhoodCount
	}
	for _, h := range homes {
		for _, r := range h.Residents {
			blobs[r].HomeID = h.ID
			blobs[r].NeighbourhoodID = h.NeighbourhoodID
		}
	}

	// 8. Starting scores and emotions, then names (MODEL.md#names; not in the order list, so last).
	perception := dealScores(rng, blobs, startPerceptionCentre, startPerceptionPct, startPerceptionJitter)
	interest := dealScores(rng, blobs, startInterestCentre, startInterestPct, startInterestJitter)
	nameOrder := rng.Perm(len(names))
	for i := range blobs {
		blobs[i].Perception = perception[i]
		blobs[i].Interest = interest[i]
		blobs[i].Emotions = Emotions{Calm: StartCalm}
		blobs[i].Name = names[nameOrder[i]]
	}

	return Town{Blobs: blobs, Families: families, Homes: homes}
}

// parentAges is the range of ages a parent of fam's children can have. MODEL.md#families
func parentAges(blobs []Blob, fam Family) (lo, hi int) {
	oldest, youngest := 0, AdultMinAge
	for _, c := range fam.Children {
		oldest, youngest = max(oldest, blobs[c].Age), min(youngest, blobs[c].Age)
	}
	return oldest + ParentMinAgeGap, min(ElderMinAge-1, youngest+ParentMaxAgeGap)
}

// pickParent is the index in free (shuffled adults) of fam's next parent: the first of the right
// age, or for a second parent the one of the right age closest in age to the first. With nobody of
// the right age it is the first one free. MODEL.md#families
func pickParent(blobs []Blob, free []int, fam Family) int {
	lo, hi := parentAges(blobs, fam)
	best, bestGap := 0, -1
	for k, i := range free {
		age := blobs[i].Age
		if age < lo || age > hi {
			continue
		}
		if len(fam.Parents) == 0 {
			return k
		}
		gap := age - blobs[fam.Parents[0]].Age
		if gap = max(gap, -gap); bestGap < 0 || gap < bestGap {
			best, bestGap = k, gap
		}
	}
	return best
}

// dealScores deals every blob one answer's score from its age band's deck, so each band holds
// exactly the surveyed mix: card j of n is the answer at percentile (2j+1)×50/n. Then each score
// gets a uniform jitter. MODEL.md#starting-scores
func dealScores(rng *rand.Rand, blobs []Blob, centre []int, pct [3][]int, jitter int) []int {
	var bands [3][]int
	for i, b := range blobs {
		switch {
		case b.Age < startBand2Age:
			bands[0] = append(bands[0], i)
		case b.Age < startBand3Age:
			bands[1] = append(bands[1], i)
		default:
			bands[2] = append(bands[2], i)
		}
	}
	out := make([]int, len(blobs))
	for k, band := range bands {
		shuffleInts(rng, band)
		for j, i := range band {
			answer, upTo := 0, pct[k][0]
			for (2*j+1)*50 >= upTo*len(band) && answer < len(centre)-1 {
				answer++
				upTo += pct[k][answer]
			}
			out[i] = int(clampScore(float64(centre[answer] + uniform(rng, -jitter, jitter))))
		}
	}
	return out
}

func members(f Family) []int {
	return append(append([]int{}, f.Parents...), f.Children...)
}

func uniform(rng *rand.Rand, lo, hi int) int { return lo + rng.IntN(hi-lo+1) }

func shuffleInts(rng *rand.Rand, s []int) {
	rng.Shuffle(len(s), func(i, j int) { s[i], s[j] = s[j], s[i] })
}

func rollTagCount(rng *rand.Rand) int {
	r := rng.IntN(OneTagPct + TwoTagPct + ThreeTagPct)
	switch {
	case r < OneTagPct:
		return 1
	case r < OneTagPct+TwoTagPct:
		return 2
	default:
		return 3
	}
}
