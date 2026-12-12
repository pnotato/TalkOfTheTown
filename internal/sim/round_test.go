package sim

import (
	"bytes"
	"encoding/json"
	"math"
	"slices"
	"testing"
)

// runFor plays rounds with one story of strength claimed seeded before round 0.
func runFor(seed uint64, rounds int, claimed float64) RunLog {
	rng := NewRNG(seed)
	town := NewTown(rng)
	st := NewState(town, StubBrain{})
	log := NewRunLog(seed, town)
	st.announce(claimed, rng)
	for range rounds {
		log.Rounds = append(log.Rounds, st.Step(rng))
	}
	return log
}

func TestRunLogDeterministic(t *testing.T) {
	for _, seed := range []uint64{1, 2, 42} {
		a, _ := json.Marshal(runFor(seed, 50, 50))
		b, _ := json.Marshal(runFor(seed, 50, 50))
		if !bytes.Equal(a, b) {
			t.Fatalf("seed %d: RunLog JSON differs", seed)
		}
	}
}

func TestScoresInRange(t *testing.T) {
	for seed := uint64(0); seed < 30; seed++ {
		for _, claimed := range []float64{0, 50, 100} {
			st := NewState(NewTown(NewRNG(seed)), StubBrain{})
			rng := NewRNG(seed + 1000)
			for r := range 50 {
				if r%10 == 0 {
					st.announce(claimed, rng)
				}
				round := st.Step(rng)
				for i := range round.Perception {
					p, in := round.Perception[i], round.Interest[i]
					if p < 0 || p > 100 || in < 0 || in > 100 {
						t.Fatalf("seed %d round %d blob %d: p=%v i=%v", seed, r, i, p, in)
					}
				}
				for _, e := range round.Events {
					if e.Claim < 0 || e.Claim > 100 {
						t.Fatalf("claim out of range: %v", e.Claim)
					}
				}
			}
		}
	}
}

func TestActionRules(t *testing.T) {
	talks, posts := map[Trait]int{}, map[Trait]int{}
	counts := map[Trait]int{}
	for seed := uint64(1); seed <= 20; seed++ {
		log := runFor(seed, 50, 60)
		// re-seed a story every 10 rounds via a fresh run for richer data
		st := NewState(log.Town, StubBrain{})
		rng := NewRNG(seed + 500)
		for _, b := range log.Town.Blobs {
			for _, tag := range []Trait{TraitQuiet, TraitChatty} {
				if hasTag(b, tag) {
					counts[tag]++
				}
			}
		}
		for r := range 50 {
			if r%10 == 0 {
				st.announce(60, rng)
			}
			for _, e := range st.Step(rng).Events {
				b := log.Town.Blobs[e.From]
				if e.Scroll {
					if e.Post || len(e.To) != 1 || e.To[0] == e.From {
						t.Fatalf("bad scroll event %+v", e)
					}
					continue
				}
				if !e.Post && hasTag(b, TraitRecluse) {
					t.Fatalf("recluse %d talked in person", b.ID)
				}
				if e.Post && b.Age < 13 {
					t.Fatalf("under-13 %d posted", b.ID)
				}
				if !e.Post {
					if len(e.To) != 1 || hasTag(log.Town.Blobs[e.To[0]], TraitRecluse) || e.To[0] == e.From {
						t.Fatalf("bad talk partner %v", e)
					}
				} else if len(e.To) < 1 || len(e.To) > ReadersMax {
					t.Fatalf("post reached %d", len(e.To))
				}
				for _, tag := range []Trait{TraitQuiet, TraitChatty} {
					if hasTag(b, tag) {
						if e.Post {
							posts[tag]++
						} else {
							talks[tag]++
						}
					}
				}
			}
		}
	}
	rate := func(tag Trait) float64 { return float64(talks[tag]+posts[tag]) / float64(counts[tag]) }
	if rate(TraitChatty) < 1.5*rate(TraitQuiet) {
		t.Fatalf("chatty rate %.2f not well above quiet %.2f", rate(TraitChatty), rate(TraitQuiet))
	}
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestScrollEventsAreWellFormed(t *testing.T) {
	for seed := uint64(1); seed <= 5; seed++ {
		log := runFor(seed, 50, 60)
		for r, round := range log.Rounds {
			acted := map[int]bool{}
			for _, e := range round.Events {
				if !e.Scroll {
					acted[e.From] = true
				}
			}
			for _, e := range round.Events {
				if !e.Scroll {
					continue
				}
				if e.Post || len(e.To) != 1 || len(e.DP) != 1 || len(e.DI) != 1 {
					t.Fatalf("seed %d round %d: malformed scroll %+v", seed, r, e)
				}
				if e.From == e.To[0] {
					t.Fatalf("seed %d round %d: blob %d scrolled its own post", seed, r, e.From)
				}
				if acted[e.From] {
					t.Fatalf("seed %d round %d: blob %d both acted and scrolled", seed, r, e.From)
				}
			}
		}
	}
}

func TestScrollRate(t *testing.T) {
	scrolls, opportunities := 0, 0
	for seed := uint64(1); seed <= 10; seed++ {
		log := runFor(seed, 50, 60)
		for _, round := range log.Rounds {
			// Recluses also scroll instead of talking, so they are left out.
			acted := RecluseCount
			for _, e := range round.Events {
				switch {
				case hasTag(log.Town.Blobs[e.From], TraitRecluse):
				case e.Scroll:
					scrolls++
				default:
					acted++
				}
			}
			opportunities += 100 - acted
		}
	}
	rate := float64(scrolls) / float64(opportunities)
	if rate < 0.75*ScrollChance || rate > 1.25*ScrollChance {
		t.Fatalf("scroll rate %.4f (%d/%d), want about %.2f", rate, scrolls, opportunities, ScrollChance)
	}
}

func TestScrollFeedResetsAtAnnouncement(t *testing.T) {
	st := NewState(NewTown(NewRNG(1)), StubBrain{})
	rng := NewRNG(2)
	st.announce(60, rng)
	st.Step(rng)
	if len(st.feed) == 0 {
		t.Fatal("no posts entered the feed")
	}
	st.announce(60, rng)
	if len(st.feed) != 0 {
		t.Fatalf("%d old posts left in the feed", len(st.feed))
	}
}

func TestScrollReadsAnotherBlobsPost(t *testing.T) {
	st := NewState(Town{Blobs: []Blob{{ID: 0}, {ID: 1}}}, StubBrain{})
	st.feed = []feedPost{{from: 0, claim: 70, tone: 80}}
	rng := NewRNG(3)
	var r Round
	st.scroll(0, &r, rng)
	if len(r.Events) != 0 {
		t.Fatalf("blob scrolled its own post: %+v", r.Events)
	}
	st.scroll(1, &r, rng)
	if len(r.Events) != 1 {
		t.Fatalf("got %d events, want one scroll", len(r.Events))
	}
	e := r.Events[0]
	if !e.Scroll || e.From != 1 || len(e.To) != 1 || e.To[0] != 0 {
		t.Fatalf("scroll = %+v, want blob 1 reading blob 0", e)
	}
	if !near(st.blobs[1].heard, 70) {
		t.Fatalf("reader heard %v, want the post's 70", st.blobs[1].heard)
	}
}

func TestScrollNeedsAFeed(t *testing.T) {
	st := NewState(Town{Blobs: []Blob{{ID: 0}, {ID: 1}}}, StubBrain{})
	var r Round
	st.scroll(1, &r, NewRNG(4))
	if len(r.Events) != 0 {
		t.Fatalf("scrolled an empty feed: %+v", r.Events)
	}
}

// MODEL.md#worked-example, steps 1–6. Steps 7–8 (shipping) belong to #15.
func TestWorkedExample(t *testing.T) {
	ada := Blob{ID: 0, Shape: ShapeSquare, Age: 40, Traits: []Trait{TraitCharismatic}, FamilyID: NoFamily, HomeID: 0, NeighbourhoodID: 0}
	bo := Blob{ID: 1, Shape: ShapeSquare, Age: 30, Traits: []Trait{TraitGullible}, FamilyID: NoFamily, HomeID: 1, NeighbourhoodID: 1}
	st := NewState(Town{Blobs: []Blob{ada, bo}}, StubBrain{})
	st.Round = 3
	st.blobs[0] = blobState{perception: 60, interest: 40, heard: 90, hasHeard: true, newsAt: 1, spark: 1, sources: map[int]bool{-1: true}}
	st.blobs[1] = blobState{perception: 50, interest: 20, heard: 88, hasHeard: true, newsAt: 2, spark: 1, sources: map[int]bool{7: true}}

	if p := st.pActive(0); math.Abs(p-0.224) > 0.001 {
		t.Fatalf("pActive = %v, want 0.224", p)
	}
	if p := pPost(ada); !near(p, 0.056) {
		t.Fatalf("pPost = %v, want 0.056", p)
	}
	told := StubBrain{}.Retell(Retelling{Teller: 0, Listener: 1, TellerTraits: ada.Traits, Heard: 90, Channel: ChannelTalk})
	if !near(told.Strength, 90) {
		t.Fatalf("c_told = %v, want 90", told.Strength)
	}
	cases := []struct {
		name      string
		got, want float64
	}{
		{"tone", retellTone(60), 64},
		{"k", st.sway(1, 0, ChannelTalk), 4.05},
	}
	for _, c := range cases {
		if !near(c.got, c.want) {
			t.Errorf("%s = %v, want %v", c.name, c.got, c.want)
		}
	}
	st.hear(1, 0, 90, 64, ChannelTalk, calmOnly)
	b := st.blobs[1]
	for _, c := range []struct {
		name      string
		got, want float64
	}{{"interest", b.interest, 57.5}, {"perception", b.perception, 57}, {"heard", b.heard, 89}} {
		if !near(c.got, c.want) {
			t.Errorf("%s = %v, want %v", c.name, c.got, c.want)
		}
	}
}

func TestTrust(t *testing.T) {
	// parent 0 (adult star leader), child 1 (star), elder 2 (triangle, age 70), tear 3, capsule 4
	town := Town{
		Blobs: []Blob{
			{ID: 0, Shape: ShapeStar, Age: 40, Traits: []Trait{TraitLeader}, FamilyID: 0, NeighbourhoodID: 0},
			{ID: 1, Shape: ShapeStar, Age: 10, FamilyID: 0, NeighbourhoodID: 0},
			{ID: 2, Shape: ShapeTriangle, Age: 70, FamilyID: NoFamily, NeighbourhoodID: 1},
			{ID: 3, Shape: ShapeTear, Age: 35, FamilyID: NoFamily, NeighbourhoodID: 1},
			{ID: 4, Shape: ShapeCapsule, Age: 35, FamilyID: NoFamily, NeighbourhoodID: 2},
			{ID: 5, Shape: ShapeStar, Age: 30, FamilyID: NoFamily, NeighbourhoodID: 2},
		},
		Families: []Family{{ID: 0, Parents: []int{0}, Children: []int{1}}},
	}
	st := NewState(town, StubBrain{})
	cases := []struct {
		l, s int
		want float64
	}{
		{1, 0, 3.0},  // star child hearing own leader parent: 3×2 clamped to 3
		{5, 0, 3.0},  // star hearing own leader
		{5, 1, 1.0},  // star hearing own shape
		{0, 3, 0.95}, // star hearing other shape
		{2, 3, 0.75 * 1.2},
		{2, 4, 0.75 * 1.2},
		{3, 2, 1.75}, // tear same hood
		{3, 4, 0.75}, // tear other hood
		{4, 3, 0.92}, // capsule not family
		{1, -1, 1.0},
	}
	for _, c := range cases {
		if got := st.trust(c.l, c.s); !near(got, c.want) {
			t.Errorf("trust(%d,%d) = %v, want %v", c.l, c.s, got, c.want)
		}
	}
}

// MODEL.md#trust: shape sets who a blob trusts, not how much.
func TestTrustIsEvenAcrossShapes(t *testing.T) {
	sum, n := map[Shape]float64{}, map[Shape]float64{}
	for seed := uint64(1); seed <= 20; seed++ {
		st := NewState(NewTown(NewRNG(seed)), StubBrain{})
		for l, b := range st.Town.Blobs {
			for s := range st.Town.Blobs {
				if s != l {
					sum[b.Shape] += st.trust(l, s)
					n[b.Shape]++
				}
			}
		}
	}
	for _, s := range Shapes {
		if m := sum[s] / n[s]; m < 0.9 || m > 1.1 {
			t.Errorf("%s: mean trust %.3f, want 0.9–1.1", s, m)
		}
	}
}

func TestRepeat(t *testing.T) {
	cases := []struct {
		sources map[int]bool
		s       int
		want    float64
	}{
		{map[int]bool{}, 3, 1.0},
		{map[int]bool{3: true}, 3, 0.5},
		{map[int]bool{1: true}, 3, 1.0},
		{map[int]bool{1: true, 2: true}, 3, 1.25},
		{map[int]bool{1: true, 2: true, 4: true, 5: true, 6: true, 7: true, 8: true}, 3, 2.0},
	}
	for i, c := range cases {
		if got := repeat(c.sources, c.s); !near(got, c.want) {
			t.Errorf("case %d: %v, want %v", i, got, c.want)
		}
	}
}

func TestStubDrift(t *testing.T) {
	for _, c := range []struct {
		heard  float64
		traits []Trait
		want   float64
	}{
		{90, nil, 90},
		{50, []Trait{TraitGullible}, 67},
		{50, []Trait{TraitChatty, TraitSkeptic}, 33},
		{99, []Trait{TraitGullible}, 100},
		{1, []Trait{TraitSkeptic}, 0},
	} {
		for _, ch := range []Channel{ChannelTalk, ChannelPost} {
			got := StubBrain{}.Retell(Retelling{Heard: c.heard, TellerTraits: c.traits, Channel: ch}).Strength
			if !near(got, c.want) {
				t.Errorf("%+v: %v", c, got)
			}
		}
	}
}

func TestNoEligiblePartnerIdles(t *testing.T) {
	town := Town{Blobs: []Blob{
		{ID: 0, Age: 8, Shape: ShapeCircle, FamilyID: NoFamily, HomeID: 0},
		{ID: 1, Age: 40, Shape: ShapeCircle, Traits: []Trait{TraitRecluse}, FamilyID: NoFamily, HomeID: 1},
	}}
	st := NewState(town, StubBrain{})
	st.blobs[0] = blobState{perception: 100, interest: 100, heard: 50, hasHeard: true, spark: 1, sources: map[int]bool{-1: true}}
	rng := NewRNG(1)
	for range 50 {
		for _, e := range st.Step(rng).Events {
			if e.From == 0 {
				t.Fatalf("blob with no partner acted: %+v", e)
			}
		}
	}
}

func TestDecay(t *testing.T) {
	town := Town{Blobs: []Blob{{ID: 0, Shape: ShapeCircle, Age: 30, FamilyID: NoFamily, Interest: 20, Perception: 70}}}
	st := NewState(town, StubBrain{})
	st.blobs[0].interest, st.blobs[0].perception = 50, 40
	r := st.Step(NewRNG(1))
	if r.Interest[0] != 46.7 || r.Perception[0] != 41 { // MODEL.md#decay: 50 + 0.11×(20−50), 40 + 0.034×(70−40)
		t.Fatalf("got interest %v perception %v", r.Interest[0], r.Perception[0])
	}
	for range 300 {
		r = st.Step(NewRNG(1))
	}
	if r.Interest[0] != 20 || r.Perception[0] != 70 {
		t.Fatalf("settled at interest %v perception %v, want where it started", r.Interest[0], r.Perception[0])
	}
}

// MODEL.md#novelty: a blob talks less as its news gets old, and a ship is fresh news.
func TestNoveltyFades(t *testing.T) {
	if n := novelty(1, 0); !near(n, 1) {
		t.Errorf("fresh news: novelty %v, want 1", n)
	}
	if n := novelty(1, 1000); !near(n, NoveltyFloor) {
		t.Errorf("old news: novelty %v, want the floor", n)
	}
	for k := range 9 {
		if novelty(1, k) <= novelty(1, k+1) || novelty(0.5, k) >= novelty(1, k) {
			t.Errorf("round %d: novelty should fall with age and rise with spark", k)
		}
	}
	st := NewState(Town{Blobs: []Blob{calmBlob(0), calmBlob(1)}}, StubBrain{})
	st.Round = 2
	st.hear(0, 1, 60, 50, ChannelTalk, calmOnly)
	fresh := st.pActive(0)
	st.Round = 4
	st.hear(0, 1, 60, 50, ChannelTalk, calmOnly) // hearing it again is not news
	old := st.pActive(0)
	st.Round = 8
	shipToAll(st, 60, 20)
	if shipped := st.pActive(0); old >= fresh || shipped <= old {
		t.Errorf("pActive fresh %.3f, old %.3f, shipped %.3f", fresh, old, shipped)
	}
}

// Old news stirs less interest than fresh news.
func TestOldNewsStirsLittleInterest(t *testing.T) {
	gain := func(round int) float64 {
		st := NewState(Town{Blobs: []Blob{calmBlob(0), calmBlob(1)}}, StubBrain{})
		st.blobs[0].hasHeard, st.blobs[0].heard, st.blobs[0].spark = true, 80, 1
		st.Round = round
		st.hear(0, 1, 80, 50, ChannelTalk, calmOnly)
		return st.blobs[0].interest
	}
	if fresh, old := gain(0), gain(6); old >= fresh/2 || old <= 0 {
		t.Errorf("interest from fresh news %.1f, from old news %.1f", fresh, old)
	}
}

// MODEL.md#influence: a company that lost its credibility is believed less and stirs less interest,
// but what people think of each other's word does not change.
func TestCredibility(t *testing.T) {
	hear := func(credibility float64, from int, ch Channel) blobState {
		st := NewState(Town{Blobs: []Blob{calmBlob(0), calmBlob(1)}}, StubBrain{})
		st.Credibility = credibility
		st.hear(0, from, 80, 100, ch, calmOnly)
		return st.blobs[0]
	}
	was, now := hear(1, CompanyID, ChannelCompany), hear(0.5, CompanyID, ChannelCompany)
	if was.interest <= now.interest || was.perception <= now.perception || was.spark <= now.spark {
		t.Errorf("the company's word: %+v, then %+v", was, now)
	}
	was, now = hear(1, 1, ChannelTalk), hear(0.5, 1, ChannelTalk)
	if was.interest <= now.interest || was.perception != now.perception {
		t.Errorf("a neighbour's word: %+v, then %+v", was, now)
	}
}

// A ship, or word of it, never makes a blob that has fresher news less likely to talk.
func TestNewsKeepsTheFresher(t *testing.T) {
	for _, age := range []int{0, 6} {
		st := NewState(Town{Blobs: []Blob{calmBlob(0)}}, StubBrain{})
		st.Round = 8
		b := &st.blobs[0]
		b.newsAt, b.spark, b.hasHeard, b.heard = 8-age, 1, true, 50
		before := novelty(b.spark, age)
		shipToAll(st, 50, 50)
		if after := novelty(b.spark, st.Round-b.newsAt); after < before || (age > 0) != (after > before) {
			t.Errorf("news %d rounds old: novelty %.3f, then %.3f after the ship", age, before, after)
		}
	}
}

// MODEL.md#influence: gossip carries the teller's opinion, up or down, more strongly than it is held.
func TestRetellTone(t *testing.T) {
	for _, c := range []struct{ perception, want float64 }{{50, 50}, {80, 92}, {20, 8}, {0, 0}, {100, 100}} {
		if got := retellTone(c.perception); !near(got, c.want) {
			t.Errorf("perception %v: tone %v, want %v", c.perception, got, c.want)
		}
	}
}

func TestPPost(t *testing.T) {
	for _, c := range []struct {
		age    int
		traits []Trait
		want   float64
	}{
		{12, []Trait{TraitChatty}, 0},
		{13, nil, PostTeen * PostAverage},
		{20, []Trait{TraitChatty}, PostYoung * PostChatty},
		{40, []Trait{TraitQuiet}, PostMiddle * PostQuiet},
		{70, nil, PostElder * PostAverage},
		{15, []Trait{TraitChatty}, PostTeen * PostChatty},
	} {
		got := pPost(Blob{Age: c.age, Traits: c.traits})
		if !near(got, c.want) || got > 1 {
			t.Errorf("age %d %v: pPost %v, want %v", c.age, c.traits, got, c.want)
		}
	}
}

// MODEL.md#social-media: most posts reach a handful, a few a crowd, and leaders reach more.
func TestAudience(t *testing.T) {
	sizes := func(traits ...Trait) []float64 {
		st := NewState(Town{Blobs: []Blob{{ID: 0, Age: 40, Traits: traits}}}, StubBrain{})
		rng := NewRNG(1)
		out := make([]float64, 5000)
		for i := range out {
			out[i] = float64(st.audience(0, rng))
		}
		slices.Sort(out)
		return out
	}
	plain := sizes()
	if lo, hi := plain[0], plain[len(plain)-1]; lo < 1 || hi > ReadersMax {
		t.Errorf("audiences run from %v to %v", lo, hi)
	}
	if med, p95 := plain[2500], plain[4750]; med < 2 || med > 4 || p95 < 4*med {
		t.Errorf("median %v, 95th percentile %v", med, p95)
	}
	if avg(sizes(TraitCharismatic, TraitLeader)) < 1.5*avg(plain) || avg(sizes(TraitUnconvincing)) > avg(plain) {
		t.Error("leaders should reach more readers, unconvincing blobs fewer")
	}
}

// Turns are shuffled, so a low id is no head start.
func TestTurnOrderIsShuffled(t *testing.T) {
	first := 0
	for seed := uint64(1); seed <= 20; seed++ {
		ids := []int{}
		for _, e := range runFor(seed, 1, 60).Rounds[0].Events {
			ids = append(ids, e.From)
		}
		if slices.IsSorted(ids) {
			first++
		}
	}
	if first > 2 {
		t.Errorf("%d of 20 runs acted in id order", first)
	}
}

func TestAnnounceReachesLeaders(t *testing.T) {
	for seed := uint64(1); seed <= 20; seed++ {
		rng := NewRNG(seed)
		st := NewState(NewTown(rng), StubBrain{})
		reached := st.announce(50, rng)
		for i, b := range st.Town.Blobs {
			if slices.Contains(reached, i) != st.blobs[i].sources[CompanyID] {
				t.Fatalf("seed %d: blob %d reached, but the list is %v", seed, i, reached)
			}
			if hasTag(b, TraitLeader) && (!st.blobs[i].hasHeard || !st.blobs[i].sources[CompanyID]) {
				t.Fatalf("seed %d: leader %d not reached", seed, i)
			}
		}
	}
}

func TestEventSlicesNeverNull(t *testing.T) {
	// A post in a 1-blob town has 0 readers.
	town := Town{Blobs: []Blob{{ID: 0, Age: 40, Shape: ShapeCircle, Traits: []Trait{TraitRecluse}, FamilyID: NoFamily}}}
	st := NewState(town, StubBrain{})
	st.blobs[0] = blobState{perception: 100, interest: 100, heard: 50, hasHeard: true, sources: map[int]bool{}}
	rng := NewRNG(1)
	for range 20 {
		for _, e := range st.Step(rng).Events {
			j, _ := json.Marshal(e)
			if bytes.Contains(j, []byte("null")) {
				t.Fatalf("null in %s", j)
			}
		}
	}
}

func TestMaxSeed(t *testing.T) {
	if MaxSeed != 1<<53-1 || float64(MaxSeed) != 9007199254740991 {
		t.Fatalf("MaxSeed = %d", uint64(MaxSeed))
	}
}
