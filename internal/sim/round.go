package sim

import (
	"math"
	"math/rand/v2"
)

// MODEL.md#run-state
const (
	CompanyID        = -1
	StartCredibility = 1.0
)

// MODEL.md#actions
const (
	SocQuiet          = 0.15
	SocAverage        = 0.35
	SocChatty         = 0.70
	ActiveInterestW   = 0.42
	ActivePerceptionW = 0.20
	ActiveCap         = 0.90
)

// MODEL.md#novelty
const (
	NoveltyFloor = 0.08 // share of its talk a blob keeps when the news is old
	NoveltyTau   = 1.9  // rounds for the rest to fade to 1/e
	ShipSpark    = 0.58 // how fresh a ship is, next to an announcement's 1
)

// MODEL.md#posting
const (
	NoPostAge    = 13 // under this age never posts
	PostTeen     = 0.50
	PostYoung    = 0.36 // 18 to PostYoungAge-1
	PostMiddle   = 0.28 // PostYoungAge to 64
	PostElder    = 0.15
	PostYoungAge = 35
	PostQuiet    = 0.10 // × the age's chance, by socialness tag
	PostAverage  = 0.20
	PostChatty   = 1.80
)

// MODEL.md#partner-choice
const (
	WeightSameHome  = 4.0
	WeightSameHood  = 2.0
	WeightSameShape = 1.5
	WeightNearAge   = 3.0
	NearAge         = 10 // years
)

// MODEL.md#trust
const (
	TrustMin          = 0.75
	TrustMax          = 3.0
	TrustSquareSame   = 1.8
	TrustSquareOther  = 0.80
	TrustTriangleNear = 1.6
	TrustTriangleFar  = 0.75
	TrustStarLeader   = 3.0
	TrustStarSame     = 1.0
	TrustStarOther    = 0.95
	TrustTearSame     = 1.75
	TrustTearOther    = 0.75
	TrustCapsuleFam   = 3.0
	TrustCapsuleOther = 0.92
	TrustChildParent  = 2.0
	TrustElder        = 1.2
)

// MODEL.md#influence
const (
	AlphaPerK    = 0.125
	AlphaCap     = 0.50
	CredSkeptic  = 0.6
	CredGullible = 1.5
	PersWeak     = 0.6
	PersStrong   = 1.5
	ChannelPostW = 0.5
	InterestRate = 5.0  // a hearing moves interest this many times as far as perception
	ToneBend     = 0.40 // how much stronger a blob puts its opinion than it holds it
)

// MODEL.md#repeat
const (
	RepeatSame   = 0.5
	RepeatPerNew = 0.25
	RepeatMaxNew = 4
)

// MODEL.md#social-media
const (
	// A post reaches ReadersMin × fame × u^(-1/ReadersTail) readers, u uniform in (0, 1]: most posts
	// reach a handful, a few reach a crowd.
	ReadersMin    = 1.4
	ReadersTail   = 1.15
	ReadersMax    = 30
	ReadersLeader = 2.0 // × a leader's fame
	// ScrollChance is each blob's chance per round to scroll social media when it does not talk
	// or post. MODEL.md#scrolling
	ScrollChance = 0.01
)

// MODEL.md#decay
const (
	DecayRate        = 0.11  // interest, toward where the blob started
	PerceptionReturn = 0.034 // perception, toward where the blob started: half-life 20 rounds
)

// MODEL.md#announcements
const DirectReach = 0.30

// clampScore is the one place scores (and claim strengths) are kept in 0–100.
func clampScore(x float64) float64 { return math.Max(0, math.Min(100, x)) }

type blobState struct {
	perception, interest float64
	startP, startI       float64 // scores before the run
	heard                float64
	hasHeard             bool
	expects              bool     // it heard of the product before the ship, and has not yet learned how it turned out
	expected             float64  // what it heard
	newsAt               int      // round of this blob's latest news: first hearing of the story, or its ship
	spark                float64  // how fresh that news was, 0–1
	feel                 feelings // MODEL.md#emotions
	// sources is only looked up and counted, never iterated, so map order can't leak.
	sources map[int]bool
	// via is the event (RunEvent.Src numbering) this story first reached the blob in, or
	// CompanyID for the announcement, and depth is that event's hop (0 for the company).
	// Telemetry only: no rule reads them.
	via, depth int
}

// feedPost is one post in the feed: who posted it, the claim their readers get, and the tone and
// feelings that claim carries. ev, hop and heard are the post's event index, hop and Heard, for
// the telemetry of a scroll that reads it.
type feedPost struct {
	from  int
	claim float64
	tone  float64
	feel  feelings
	ev    int
	hop   int
	heard float64
}

// State is a run in progress. Scores are float64 per MODEL.md#interactions.
type State struct {
	Town        Town
	Round       int     // index of the next round Step will play
	Broken      int     // MODEL.md#run-state; owned by shipping (#15)
	Credibility float64 // MODEL.md#run-state; owned by shipping (#15)
	brain       Brain
	blobs       []blobState
	parentOf    map[[2]int]bool // {parent, child}; lookups only
	feed        []feedPost      // posts since the latest announcement or ship, oldest first; MODEL.md#scrolling
	shipped     bool            // the current story has shipped
	muteGossip  bool            // Config.MuteGossip
	events      int             // events logged so far this run: the index of the next one
	tally       roundTally      // the round in progress, from the announcement or ship before it
	tallies     []roundTally    // one per round played, for Stats; no rule reads them
}

// NewState starts a run on town. The town is not modified.
func NewState(t Town, brain Brain) *State {
	s := &State{Town: t, Credibility: StartCredibility, brain: brain, parentOf: map[[2]int]bool{}}
	s.blobs = make([]blobState, len(t.Blobs))
	for i, b := range t.Blobs {
		p, in := float64(b.Perception), float64(b.Interest)
		s.blobs[i] = blobState{perception: p, interest: in, startP: p, startI: in,
			feel: feelingsOf(b.Emotions), sources: map[int]bool{}}
	}
	for _, f := range t.Families {
		for _, p := range f.Parents {
			for _, c := range f.Children {
				s.parentOf[[2]int{p, c}] = true
			}
		}
	}
	return s
}

// announce resets heard/sources and makes the company's direct hearings,
// per MODEL.md#announcements. Unexported: #15 owns the announcement API.
// Leaders are reached without an rng draw; others draw once each, by id. It
// returns the ids of the blobs it reached, ascending.
func (s *State) announce(claimed float64, rng *rand.Rand) []int {
	s.shipped = false
	for i := range s.blobs {
		s.blobs[i].hasHeard, s.blobs[i].heard, s.blobs[i].expects = false, 0, false
		s.blobs[i].sources = map[int]bool{}
	}
	// Old stories live on only in perception, interest and credibility, so their posts leave the
	// feed at the same moment their claims leave the blobs' heads.
	s.feed = s.feed[:0]
	tone, feel := claimTone(claimed), newsFeelings(claimed)
	reached := []int{}
	for i, b := range s.Town.Blobs {
		if hasTrait(b, TraitLeader) || rng.Float64() < DirectReach {
			i0 := s.blobs[i].interest
			s.hear(i, CompanyID, claimed, tone, ChannelCompany, feel)
			s.tally.company += s.blobs[i].interest - i0
			s.blobs[i].via, s.blobs[i].depth = CompanyID, 0
			reached = append(reached, i)
		}
	}
	return reached
}

func hasTrait(b Blob, t Trait) bool {
	for _, x := range b.Traits {
		if x == t {
			return true
		}
	}
	return false
}

func soc(b Blob) float64 {
	switch {
	case hasTrait(b, TraitQuiet):
		return SocQuiet
	case hasTrait(b, TraitChatty):
		return SocChatty
	}
	return SocAverage
}

func (s *State) pActive(i int) float64 {
	b := s.blobs[i]
	keen := math.Min(ActiveCap, soc(s.Town.Blobs[i])+ActiveInterestW*b.interest/100+ActivePerceptionW*math.Abs(b.perception-50)/50+
		AngerActBoost*b.feel[emoAnger]/100)
	return keen * novelty(b.spark, s.Round-b.newsAt)
}

// novelty is how much of its talk a blob still has in it, rounds after news of freshness spark.
// MODEL.md#novelty
func novelty(spark float64, rounds int) float64 {
	return NoveltyFloor + (1-NoveltyFloor)*spark*math.Exp(-float64(rounds)/NoveltyTau)
}

// pPost is the chance that blob b, when it acts, posts. MODEL.md#posting
func pPost(b Blob) float64 {
	p := PostElder
	switch {
	case b.Age < NoPostAge:
		return 0
	case b.Age < AdultMinAge:
		p = PostTeen
	case b.Age < PostYoungAge:
		p = PostYoung
	case b.Age < ElderMinAge:
		p = PostMiddle
	}
	switch {
	case hasTrait(b, TraitQuiet):
		return p * PostQuiet
	case hasTrait(b, TraitChatty):
		return p * PostChatty
	}
	return p * PostAverage
}

func nearAge(a, b Blob) bool {
	d := a.Age - b.Age
	return d <= NearAge && d >= -NearAge
}

func (s *State) trust(l, sp int) float64 {
	if sp == CompanyID {
		return 1.0
	}
	L, S := s.Town.Blobs[l], s.Town.Blobs[sp]
	var t float64
	switch L.Shape {
	case ShapeSquare:
		t = pick(S.Shape == L.Shape, TrustSquareSame, TrustSquareOther)
	case ShapeCircle:
		t = 1.0
	case ShapeTriangle:
		t = pick(nearAge(L, S), TrustTriangleNear, TrustTriangleFar)
	case ShapeStar:
		switch {
		case S.Shape == L.Shape && hasTrait(S, TraitLeader):
			t = TrustStarLeader
		case S.Shape == L.Shape:
			t = TrustStarSame
		default:
			t = TrustStarOther
		}
	case ShapeTear:
		t = pick(S.NeighbourhoodID == L.NeighbourhoodID, TrustTearSame, TrustTearOther)
	case ShapeCapsule:
		t = pick(L.FamilyID != NoFamily && S.FamilyID == L.FamilyID, TrustCapsuleFam, TrustCapsuleOther)
	}
	if L.Age < AdultMinAge && s.parentOf[[2]int{sp, l}] {
		t *= TrustChildParent
	}
	if L.Age >= ElderMinAge {
		t *= TrustElder
	}
	return math.Max(TrustMin, math.Min(TrustMax, t))
}

func pick(c bool, a, b float64) float64 {
	if c {
		return a
	}
	return b
}

func cred(b Blob) float64 {
	switch {
	case hasTrait(b, TraitSkeptic):
		return CredSkeptic
	case hasTrait(b, TraitGullible):
		return CredGullible
	}
	return 1.0
}

func (s *State) pers(sp int) float64 {
	if sp == CompanyID {
		return 1.0
	}
	b := s.Town.Blobs[sp]
	switch {
	case hasTrait(b, TraitUnconvincing):
		return PersWeak
	case hasTrait(b, TraitCharismatic):
		return PersStrong
	}
	return 1.0
}

// repeat is MODEL.md#repeat, using the count before sp is added.
func repeat(sources map[int]bool, sp int) float64 {
	switch {
	case sources[sp]:
		return RepeatSame
	case len(sources) >= 1:
		return 1.0 + RepeatPerNew*float64(min(len(sources)-1, RepeatMaxNew))
	}
	return 1.0
}

// sway is k from MODEL.md#influence: how hard blob l takes a hearing. Only the company's own words
// land softer once it has lost credibility.
func (s *State) sway(l, sp int, ch Channel) float64 { return s.factors(l, sp, ch).k() }

// factors fills the multipliers of k (MODEL.md#influence) for listener l hearing sp; hear fills
// the rest.
func (s *State) factors(l, sp int, ch Channel) hearFactors {
	w := 1.0
	switch {
	case ch == ChannelPost:
		w = ChannelPostW
	case sp == CompanyID:
		w = s.Credibility
	}
	return hearFactors{trust: s.trust(l, sp), cred: cred(s.Town.Blobs[l]), pers: s.pers(sp), channel: w,
		repeat: repeat(s.blobs[l].sources, sp)}
}

// hearFactors is why one listener's scores moved in one hearing: the factors of MODEL.md#influence as
// hear used them. RunEvent logs them per listener; see its doc for how they rebuild a change.
type hearFactors struct {
	trust, cred, pers, channel, repeat float64
	alpha                              float64 // perception's step
	rate                               float64 // interest's step
	toneGap, claimGap                  float64 // tone − perception before, claimTone(claim) − interest before
	capped                             bool    // AlphaPerK × k was above AlphaCap
	judged                             bool    // the hearing also gave a verdict (MODEL.md#shipping)
	dominant                           Emotion // the listener's strongest feeling after, if this hearing changed it
}

// k multiplies the factors in the order the model has always used, so the result is bit-for-bit
// what it was before they were recorded.
func (h hearFactors) k() float64 { return h.cred * h.pers * h.trust * h.repeat * h.channel }

// round3 rounds a multiplier for the log. Alpha and Rate get 4 places and gaps 1 (round1), which
// rebuilds the logged dp and di within 0.1.
func round3(x float64) float64 { return math.Round(x*1000) / 1000 }

// round4 rounds a step for the log.
func round4(x float64) float64 { return math.Round(x*10000) / 10000 }

// addHearing logs h for e's listener at index k of e.To, after those before it.
func (e *RunEvent) addHearing(k int, h hearFactors) {
	e.Trust = append(e.Trust, round3(h.trust))
	e.Cred = append(e.Cred, round3(h.cred))
	e.Pers = append(e.Pers, round3(h.pers))
	e.Channel = append(e.Channel, round3(h.channel))
	e.Repeat = append(e.Repeat, round3(h.repeat))
	e.Alpha = append(e.Alpha, round4(h.alpha))
	e.Rate = append(e.Rate, round4(h.rate))
	e.ToneGap = append(e.ToneGap, round1(h.toneGap))
	e.ClaimGap = append(e.ClaimGap, round1(h.claimGap))
	// Capped, Judged and Dominant stay nil until some listener needs them, then fill in up to k.
	if h.capped && e.Capped == nil {
		e.Capped = make([]bool, k)
	}
	if e.Capped != nil {
		e.Capped = append(e.Capped, h.capped)
	}
	if h.judged && e.Judged == nil {
		e.Judged = make([]bool, k)
	}
	if e.Judged != nil {
		e.Judged = append(e.Judged, h.judged)
	}
	if h.dominant != EmotionNone && e.Dominant == nil {
		e.Dominant = make([]Emotion, k)
	}
	if e.Dominant != nil {
		e.Dominant = append(e.Dominant, h.dominant)
	}
}

// claimTone is how good a claim of strength c sounds on its own. MODEL.md#influence
func claimTone(c float64) float64 { return 50 + c/2 }

// retellTone is T from MODEL.md#influence: the teller's own opinion, put more strongly than it is
// held.
func retellTone(perception float64) float64 {
	return clampScore(perception + ToneBend*(perception-50))
}

// hear applies one hearing (MODEL.md#influence) to listener l, and spreads the feelings it
// carries (MODEL.md#emotions). Feelings never change a score. It reports why the scores moved.
func (s *State) hear(l, sp int, c, tone float64, ch Channel, feel feelings) hearFactors {
	h := s.factors(l, sp, ch)
	k := h.k()
	b := &s.blobs[l]
	before, was := b.perception, dominant(b.feel)
	raw := AlphaPerK * k
	h.alpha, h.capped, h.toneGap = math.Min(AlphaCap, raw), raw > AlphaCap, tone-b.perception
	b.perception = clampScore(b.perception + h.alpha*(tone-b.perception))
	if b.expects {
		h.judged = true
		s.verdict(l, c, math.Min(1, k))
	}
	if s.muteGossip && sp != CompanyID {
		b.perception = before
	}
	stir(&b.feel, feel, math.Min(FeelCap, FeelRate*k*arousal(feel)*math.Pow(ire(s.Town.Blobs[l]), feel[emoAnger]/100)))
	if now := dominant(b.feel); now != was {
		h.dominant = now
	}
	if !b.hasHeard {
		b.heard, b.hasHeard = c, true
		// A company that cries wolf gets less attention.
		s.news(b, pick(s.shipped, ShipSpark, (1+s.Credibility)/2))
	} else {
		n := float64(len(b.sources))
		b.heard = (b.heard*n + c) / (n + 1)
	}
	// Interest follows how exciting it sounds, but old news, and news of a company nobody believes,
	// stirs less.
	rate := InterestRate * AlphaPerK * k * novelty(b.spark, s.Round-b.newsAt)
	if sp != CompanyID {
		rate *= s.Credibility // already in the company's k
	}
	h.rate, h.claimGap = math.Min(AlphaCap, rate), claimTone(c)-b.interest
	b.interest = clampScore(b.interest + h.rate*h.claimGap)
	b.sources[sp] = true
	return h
}

// news gives blob b news of freshness spark, unless what it already has is fresher.
func (s *State) news(b *blobState, spark float64) {
	if novelty(b.spark, s.Round-b.newsAt) < novelty(spark, 0) {
		b.newsAt, b.spark = s.Round, spark
	}
}

// verdict is blob i learning that the product is worth got, judged against what it expected. It
// moves the blob by weight: 1 for trying the product itself. MODEL.md#shipping
func (s *State) verdict(i int, got, weight float64) {
	b := &s.blobs[i]
	b.expects = false
	gap, hard := got-b.expected, ire(s.Town.Blobs[i])
	dp := GapPerception * gap
	if gap < 0 {
		dp *= LossWeight * hard
	}
	if kept(gap) {
		dp += KeptPromise * got
	}
	b.perception = clampScore(b.perception + weight*dp)
	m, rate := shipFeelings(gap, got, hard)
	blend(&b.feel, m, weight*rate)
}

// kept reports whether a blob counts a promise as kept, where gap is what shipped minus what it
// expected.
func kept(gap float64) bool { return gap >= -BrokenThreshold }

func (s *State) partner(a int, rng *rand.Rand) int {
	A := s.Town.Blobs[a]
	w := make([]float64, len(s.Town.Blobs))
	total := 0.0
	for i, B := range s.Town.Blobs {
		if i == a || hasTrait(B, TraitRecluse) {
			continue
		}
		w[i] = pick(A.HomeID == B.HomeID, WeightSameHome, 1) *
			pick(A.NeighbourhoodID == B.NeighbourhoodID, WeightSameHood, 1) *
			pick(A.Shape == B.Shape, WeightSameShape, 1) *
			pick(nearAge(A, B), WeightNearAge, 1)
		total += w[i]
	}
	if total == 0 {
		return -1 // no eligible partner; no rng draw
	}
	x := rng.Float64() * total
	last := -1
	for i, wi := range w {
		if wi == 0 {
			continue
		}
		last = i
		if x < wi {
			return i
		}
		x -= wi
	}
	return last // float round-off guard
}

// audience draws how many readers a post by sp gets. MODEL.md#social-media
func (s *State) audience(sp int, rng *rand.Rand) int {
	fame := s.pers(sp) * pick(hasTrait(s.Town.Blobs[sp], TraitLeader), ReadersLeader, 1)
	n := ReadersMin * fame * math.Pow(1-rng.Float64(), -1/ReadersTail)
	return max(1, int(math.Min(ReadersMax, n)))
}

// readers draws a post's audience: distinct blobs other than sp, uniformly (partial Fisher–Yates).
func (s *State) readers(sp int, rng *rand.Rand) []int {
	pool := make([]int, 0, len(s.Town.Blobs)-1)
	for i := range s.Town.Blobs {
		if i != sp {
			pool = append(pool, i)
		}
	}
	n := min(s.audience(sp, rng), len(pool))
	for i := range n {
		j := i + rng.IntN(len(pool)-i)
		pool[i], pool[j] = pool[j], pool[i]
	}
	return pool[:n]
}

// RunEvent is one talk (one listener), one post (several readers) or one scroll (one reader of
// an older post). JSON keys are short because the whole log goes to the browser.
//
// Words, Thought and Replies are written after the run by a Voice (Narrate in voice.go). They
// never change a number; Step leaves them empty.
//
// Event index: the run's events numbered from 0 in log order, round by round, so event j of
// round r has index len(rounds[0].events) + … + len(rounds[r-1].events) + j. Src uses it.
//
// Src and Hop trace the story back to the company. The speaker of a talk or post retells the
// story it first heard this story cycle, so Src is the event it first heard it in (a scroll, a
// talk or a post it was a listener of), or -1 when the company told it directly (Round.Company)
// or it tried the shipped product (MomentLog.Tried), and Hop is 1 more than that event's hop (the company counts as 0). A scroll's Src is the post
// it read, and it has that post's Hop, Claim and Heard: the reader is one more listener of it.
// Src is always earlier than the event itself and in the same story cycle; Hop is at least 1.
//
// Trust through Dominant say why each listener's scores moved (for a scroll, the reader, From):
// the factors of MODEL.md#influence, one entry per To, same order, like DP and DI.
// k = Trust × Cred × Pers × Channel × Repeat and Alpha = min(AlphaCap, AlphaPerK × k); then
// DP = Alpha × ToneGap, except where Judged (the hearing also gave a verdict on a shipped
// product, MODEL.md#shipping) or under Config.MuteGossip. Rate is interest's step, which also
// weighs how fresh the news is and the company's credibility, and DI = Rate × ClaimGap (never
// clamped: tone and claim lie in 0–100). It is a capped product, so no split of a change into
// additive parts is exact. Multipliers are rounded to 0.001, Alpha and Rate to 0.0001 and the
// gaps to 0.1, which rebuilds the logged DP and DI within 0.1.
//
// Heard, Src, Hop and the factors are missing from logs before RunLog.Version 1.
type RunEvent struct {
	From     int       `json:"f"`
	To       []int     `json:"to"`
	Post     bool      `json:"p"`
	Scroll   bool      `json:"s,omitempty"`       // true for a scroll: From read To[0]'s post
	Claim    float64   `json:"c"`                 // strength told, 0–100
	Heard    float64   `json:"h" ts:"optional"`   // what the speaker had heard before it spoke (for a scroll, the poster), 0–100
	Src      int       `json:"src" ts:"optional"` // event index this telling came from, -1 = the company
	Hop      int       `json:"hop" ts:"optional"` // tellings between the company and these listeners, from 1
	DP       []float64 `json:"dp"`                // perception change per To, same order
	DI       []float64 `json:"di"`                // interest change per To, same order
	Trust    []float64 `json:"tr,omitempty"`      // MODEL.md#trust, listener in speaker
	Cred     []float64 `json:"cr,omitempty"`      // listener credulity
	Pers     []float64 `json:"pe,omitempty"`      // speaker persuasiveness
	Channel  []float64 `json:"ch,omitempty"`      // 1 in person, ChannelPostW on social media
	Repeat   []float64 `json:"re,omitempty"`      // MODEL.md#repeat
	Alpha    []float64 `json:"a,omitempty"`       // fraction of the way perception moved
	Rate     []float64 `json:"ir,omitempty"`      // fraction of the way interest moved
	ToneGap  []float64 `json:"gp,omitempty"`      // tone − the listener's perception before
	ClaimGap []float64 `json:"gi,omitempty"`      // claimTone(claim) − the listener's interest before
	// Capped is true where AlphaPerK × k was above AlphaCap; absent when no listener was capped.
	Capped []bool `json:"x,omitempty"`
	// Judged is true where the hearing also gave the listener's verdict on a shipped product;
	// absent when no listener's did.
	Judged []bool `json:"v,omitempty"`
	// Dominant is the listener's strongest feeling after, where this hearing changed it, and ""
	// where it did not; absent when no listener's changed.
	Dominant []Emotion `json:"de,omitempty"`
	Words    string    `json:"w"` // what From said or posted; for a scroll, the post From read
	Thought  string    `json:"t"` // what From thought
	Replies  []string  `json:"r"` // what each To thought on hearing it, same order; empty for a scroll
}

// Round is one played round. Perception/Interest/Emotions are indexed by blob id,
// after decay. Score values are rounded to 0.1 for the log only, emotions to whole percent.
type Round struct {
	Index         int        `json:"i"`
	Events        []RunEvent `json:"events"`
	Perception    []float64  `json:"perception"`
	Interest      []float64  `json:"interest"`
	Emotions      EmotionLog `json:"emotions"` // MODEL.md#emotions
	AvgPerception float64    `json:"avgPerception"`
	AvgInterest   float64    `json:"avgInterest"`
	Paths         [][]int    `json:"paths"` // paths[b][k] = blob b's node after k ticks; k = 0 is where the round starts
	// Credibility is the company's credibility (MODEL.md#run-state) in every hearing this round,
	// rounded to 0.001: only a ship changes it, and a ship comes before the round's hearings. It
	// is part of the company's own k and of every hearing's interest Rate; see RunEvent.
	Credibility float64 `json:"cy" ts:"optional"`
	// Company is the blobs the company told directly, by id, on a round that opens with an
	// announcement (MODEL.md#announcements); absent otherwise.
	Company []int `json:"co,omitempty"`
}

// RunLogVersion is RunLog.Version. Bump it when the log gains or changes data the client reads.
// 1 adds the thought telemetry: RunEvent's Heard, Src, Hop and listener factors, and Round's
// Credibility and Company, and RunLog.Stats.
const RunLogVersion = 1

// RunLog is the replay contract with the client.
type RunLog struct {
	Version int         `json:"version,omitempty"` // RunLogVersion; absent in logs from before versioning
	Label   string      `json:"label"`             // always "SIMULATED"; the UI must show it
	Company string      `json:"company"`           // fictional company name
	Seed    uint64      `json:"seed"`
	Town    Town        `json:"town"`  // initial town
	Map     WalkMap     `json:"map"`   // the walk graph paths index into
	Start   []int       `json:"start"` // node per blob before round 0
	Rounds  []Round     `json:"rounds"`
	Moments []MomentLog `json:"moments"` // chosen announcements, in order
	Next    *Pending    `json:"next"`    // next moment to choose, or null when the run is over
	// Stats summarises the rounds played so far; missing from logs before Version 1.
	Stats Stats `json:"stats" ts:"optional"`
}

// NewRunLog starts an empty log for town.
func NewRunLog(seed uint64, t Town) RunLog {
	return RunLog{Version: RunLogVersion, Label: ContentLabel, Seed: seed, Town: t, Map: WalkMap{Nodes: [][2]float64{}}, Start: []int{},
		Rounds: []Round{}, Moments: []MomentLog{}}
}

func round1(x float64) float64 { return math.Round(x*10) / 10 }

// Step plays one round: actions in a shuffled order, then decay, then records scores.
// Announce, ship and movement run before Step, per MODEL.md#round-order;
// Step is social only and leaves Paths empty for the caller to fill.
func (s *State) Step(rng *rand.Rand) Round {
	r := Round{Index: s.Round, Events: []RunEvent{}, Emotions: newEmotionLog(len(s.blobs)), Paths: [][]int{},
		Credibility: round3(s.Credibility)}
	for _, i := range rng.Perm(len(s.Town.Blobs)) {
		acted := s.act(i, s.Town.Blobs[i], &r, rng)
		// A blob that did nothing this round may scroll social media instead. MODEL.md#scrolling.
		if !acted && rng.Float64() < ScrollChance {
			s.scroll(i, &r, rng)
		}
	}
	n := float64(len(s.blobs))
	for i := range s.blobs {
		b := &s.blobs[i]
		i0 := b.interest
		b.interest = clampScore(b.interest + DecayRate*(b.startI-b.interest))
		b.perception = clampScore(b.perception + PerceptionReturn*(b.startP-b.perception))
		calmDown(&b.feel)
		s.tally.decay += b.interest - i0
		s.tally.addFeel(b.feel)
		if b.hasHeard {
			s.tally.heard = append(s.tally.heard, b.heard)
		}
		r.Perception = append(r.Perception, round1(b.perception))
		r.Interest = append(r.Interest, round1(b.interest))
		r.Emotions.add(b.feel)
		r.AvgPerception += b.perception / n
		r.AvgInterest += b.interest / n
	}
	r.AvgPerception, r.AvgInterest = round1(r.AvgPerception), round1(r.AvgInterest)
	s.tallies, s.tally = append(s.tallies, s.tally), roundTally{}
	s.Round++
	return r
}

// act gives blob i its turn and reports whether it took it. A blob that has heard nothing, or that
// draws idle, or that finds nobody to talk to, does not act and may scroll.
func (s *State) act(i int, B Blob, r *Round, rng *rand.Rand) bool {
	b := s.blobs[i]
	if !b.hasHeard || rng.Float64() >= s.pActive(i) {
		return false
	}
	posting := rng.Float64() < pPost(B)
	if !posting && hasTrait(B, TraitRecluse) {
		s.scroll(i, r, rng) // never talks in person: reads instead
		return true
	}
	ch, to := ChannelTalk, []int{}
	if posting {
		ch, to = ChannelPost, s.readers(i, rng)
	} else {
		p := s.partner(i, rng)
		if p < 0 {
			// Nobody to talk to (only self and recluses): idle. Draws already made stay made.
			return false
		}
		to = []int{p}
	}
	listener := NoListener
	if !posting {
		listener = to[0]
	}
	c := s.brain.Retell(Retelling{Teller: i, Listener: listener, TellerTraits: B.Traits, Heard: b.heard, Channel: ch}).Strength
	tone, feel := retellTone(b.perception), toldFeelings(b.feel, c)
	e := RunEvent{From: i, To: to, Post: posting, Claim: round1(c), Heard: round1(b.heard), Src: b.via,
		Hop: b.depth + 1, DP: []float64{}, DI: []float64{}, Replies: []string{}}
	for k, l := range to {
		p0, i0, first := s.blobs[l].perception, s.blobs[l].interest, !s.blobs[l].hasHeard
		h := s.hear(l, i, c, tone, ch, feel)
		if first {
			s.blobs[l].via, s.blobs[l].depth = s.events, e.Hop
		}
		e.DP = append(e.DP, round1(s.blobs[l].perception-p0))
		e.DI = append(e.DI, round1(s.blobs[l].interest-i0))
		e.addHearing(k, h)
		s.tally.gain += s.blobs[l].interest - i0
	}
	if posting {
		s.feed = append(s.feed, feedPost{from: i, claim: c, tone: tone, feel: feel, ev: s.events, hop: e.Hop, heard: e.Heard})
	}
	s.log(r, e)
	return true
}

// log appends e to round r and counts it toward the run's event index.
func (s *State) log(r *Round, e RunEvent) {
	r.Events = append(r.Events, e)
	s.events++
}

// scroll has blob i read one post from this story's feed, drawn uniformly among those by other
// blobs. It does nothing when the feed has no such post. MODEL.md#scrolling.
func (s *State) scroll(i int, r *Round, rng *rand.Rand) {
	eligible := 0
	for _, p := range s.feed {
		if p.from != i {
			eligible++
		}
	}
	if eligible == 0 {
		return
	}
	k := rng.IntN(eligible)
	var chosen feedPost
	for _, p := range s.feed {
		if p.from == i {
			continue
		}
		if k == 0 {
			chosen = p
			break
		}
		k--
	}
	p0, i0, first := s.blobs[i].perception, s.blobs[i].interest, !s.blobs[i].hasHeard
	h := s.hear(i, chosen.from, chosen.claim, chosen.tone, ChannelPost, chosen.feel)
	if first {
		s.blobs[i].via, s.blobs[i].depth = s.events, chosen.hop
	}
	e := RunEvent{
		From:    i,
		To:      []int{chosen.from},
		Scroll:  true,
		Claim:   round1(chosen.claim),
		Heard:   chosen.heard,
		Src:     chosen.ev,
		Hop:     chosen.hop,
		DP:      []float64{round1(s.blobs[i].perception - p0)},
		DI:      []float64{round1(s.blobs[i].interest - i0)},
		Replies: []string{},
	}
	e.addHearing(0, h)
	s.tally.gain += s.blobs[i].interest - i0
	s.log(r, e)
}
