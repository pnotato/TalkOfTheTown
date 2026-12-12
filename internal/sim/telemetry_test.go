package sim

import (
	"fmt"
	"math"
	"slices"
	"testing"
)

// TestHearFactors pins the factors hear reports on the worked example of MODEL.md#influence
// (the same hearing as TestWorkedExample), and that reporting them changes no arithmetic.
func TestHearFactors(t *testing.T) {
	ada := Blob{ID: 0, Shape: ShapeSquare, Age: 40, Traits: []Trait{TraitCharismatic}, FamilyID: NoFamily, HomeID: 0, NeighbourhoodID: 0}
	bo := Blob{ID: 1, Shape: ShapeSquare, Age: 30, Traits: []Trait{TraitGullible}, FamilyID: NoFamily, HomeID: 1, NeighbourhoodID: 1}
	st := NewState(Town{Blobs: []Blob{ada, bo}}, StubBrain{})
	st.Round = 3
	st.blobs[0] = blobState{perception: 60, interest: 40, heard: 90, hasHeard: true, newsAt: 1, spark: 1, sources: map[int]bool{-1: true}}
	st.blobs[1] = blobState{perception: 50, interest: 20, heard: 88, hasHeard: true, newsAt: 2, spark: 1, sources: map[int]bool{7: true}}
	h := st.hear(1, 0, 90, 64, ChannelTalk, calmOnly)
	for _, c := range []struct {
		name      string
		got, want float64
	}{
		{"trust", h.trust, TrustSquareSame},
		{"cred", h.cred, CredGullible},
		{"pers", h.pers, PersStrong},
		{"channel", h.channel, 1},
		{"repeat", h.repeat, 1},
		{"k", h.k(), 4.05},
		{"alpha", h.alpha, AlphaCap},
		{"rate", h.rate, AlphaCap},
		{"tone gap", h.toneGap, 14},
		{"claim gap", h.claimGap, 75},
		{"interest", st.blobs[1].interest, 57.5},
		{"perception", st.blobs[1].perception, 57},
	} {
		if !near(c.got, c.want) {
			t.Errorf("%s = %v, want %v", c.name, c.got, c.want)
		}
	}
	if !h.capped || h.judged || h.dominant != "" {
		t.Errorf("capped = %v, judged = %v, dominant = %q; want true, false, none", h.capped, h.judged, h.dominant)
	}
}

func TestHearFactorsCapped(t *testing.T) {
	// A gullible elder hearing a charismatic family member is far past AlphaCap.
	kid := Blob{ID: 0, Shape: ShapeCapsule, Age: 40, Traits: []Trait{TraitCharismatic}, FamilyID: 3}
	gran := Blob{ID: 1, Shape: ShapeCapsule, Age: 80, Traits: []Trait{TraitGullible}, FamilyID: 3}
	st := NewState(Town{Blobs: []Blob{kid, gran}}, StubBrain{})
	h := st.hear(1, 0, 80, 70, ChannelTalk, calmOnly)
	if !h.capped || h.alpha != AlphaCap {
		t.Fatalf("capped = %v, alpha = %v; want true, %v", h.capped, h.alpha, AlphaCap)
	}
	if raw := AlphaPerK * h.k(); raw <= AlphaCap {
		t.Fatalf("raw alpha %v not above the cap", raw)
	}
}

func TestDominantEmotion(t *testing.T) {
	for _, c := range []struct {
		f    feelings
		want Emotion
	}{
		{calmOnly, EmotionCalm},
		{feelings{emoCalm: 30, emoAnger: 70}, EmotionAnger},
		{feelings{emoJoy: 40, emoTrust: 40, emoFear: 20}, EmotionJoy}, // a tie goes to the first
		{feelings{emoCalm: 49, emoSadness: 51}, EmotionSadness},
	} {
		if got := dominant(c.f); got != c.want {
			t.Errorf("dominant(%v) = %q, want %q", c.f, got, c.want)
		}
	}
}

// A hearing names the listener's strongest feeling only when it changes.
func TestHearReportsDominantChange(t *testing.T) {
	angry := feelings{emoCalm: 10, emoAnger: 90}
	st := NewState(Town{Blobs: []Blob{calmBlob(0), calmBlob(1)}}, StubBrain{})
	changed := 0
	for range 10 {
		before := dominant(st.blobs[1].feel)
		h := st.hear(1, 0, 50, 50, ChannelTalk, angry)
		after := dominant(st.blobs[1].feel)
		switch {
		case before == after && h.dominant != "":
			t.Fatalf("dominant stayed %q but hearing reports %q", before, h.dominant)
		case before != after && h.dominant != after:
			t.Fatalf("dominant went %q -> %q but hearing reports %q", before, after, h.dominant)
		case before != after:
			changed++
		}
	}
	if changed != 1 {
		t.Fatalf("dominant changed %d times, want once (calm -> anger)", changed)
	}
}

// checkTelemetry checks the thought telemetry of a whole run: every factor list matches its
// listeners and rebuilds dp and di, and every event's src and hop trace back to the company.
func checkTelemetry(t *testing.T, l RunLog) {
	t.Helper()
	if l.Version != RunLogVersion {
		t.Errorf("version %d, want %d", l.Version, RunLogVersion)
	}
	type at struct{ round, j int }
	var flat []at
	ev := func(k int) RunEvent { return l.Rounds[flat[k].round].Events[flat[k].j] }
	valid := map[Emotion]bool{}
	for _, e := range EmotionNames {
		valid[e] = true
	}
	cred := StartCredibility // credibility after the last ship so far
	for r, round := range l.Rounds {
		for _, m := range l.Moments {
			if m.Shipped && m.ShippedRound == r {
				cred = m.Credibility
			}
		}
		if math.Abs(round.Credibility-cred) > 0.0005 {
			t.Errorf("round %d: credibility %v, want %v (after the last ship)", r, round.Credibility, cred)
		}
		story := r / MomentEvery * MomentEvery
		if r == story {
			if len(round.Company) == 0 || !slices.IsSorted(round.Company) {
				t.Errorf("round %d: company reached %v, want a sorted non-empty list", r, round.Company)
			}
			for i, b := range l.Town.Blobs {
				if hasTrait(b, TraitLeader) && !slices.Contains(round.Company, i) {
					t.Errorf("round %d: leader %d not reached by the company", r, i)
				}
			}
		} else if round.Company != nil {
			t.Errorf("round %d: company reached %v off an announcement round", r, round.Company)
		}
		for j, e := range round.Events {
			idx := len(flat)
			flat = append(flat, at{r, j})
			where := fmt.Sprintf("round %d event %d (#%d)", r, j, idx)
			n := len(e.To)
			for name, got := range map[string]int{"tr": len(e.Trust), "cr": len(e.Cred), "pe": len(e.Pers),
				"ch": len(e.Channel), "re": len(e.Repeat), "a": len(e.Alpha), "ir": len(e.Rate), "gp": len(e.ToneGap), "gi": len(e.ClaimGap)} {
				if got != n {
					t.Fatalf("%s: %d %s for %d listeners", where, got, name, n)
				}
			}
			if (len(e.Capped) != 0 && len(e.Capped) != n) || (len(e.Dominant) != 0 && len(e.Dominant) != n) {
				t.Fatalf("%s: %d x and %d de for %d listeners, want 0 or %d", where, len(e.Capped), len(e.Dominant), n, n)
			}
			if len(e.Judged) != 0 && len(e.Judged) != n {
				t.Fatalf("%s: %d v for %d listeners, want 0 or %d", where, len(e.Judged), n, n)
			}
			if e.Judged != nil && !slices.Contains(e.Judged, true) {
				t.Errorf("%s: v present with no listener judged", where)
			}
			if e.Capped != nil && !slices.Contains(e.Capped, true) {
				t.Errorf("%s: x present with no listener capped", where)
			}
			if e.Dominant != nil && !slices.ContainsFunc(e.Dominant, func(d Emotion) bool { return d != EmotionNone }) {
				t.Errorf("%s: de present with no change", where)
			}
			score(t, where+" heard", e.Heard)
			for k := range e.To {
				a := e.Alpha[k]
				judged := len(e.Judged) > 0 && e.Judged[k]
				if (!judged && math.Abs(a*e.ToneGap[k]-e.DP[k]) > 0.1+1e-9) || math.Abs(e.Rate[k]*e.ClaimGap[k]-e.DI[k]) > 0.1+1e-9 {
					t.Errorf("%s listener %d: factors give dp %.2f di %.2f, logged %v %v (judged %v)",
						where, k, a*e.ToneGap[k], e.Rate[k]*e.ClaimGap[k], e.DP[k], e.DI[k], judged)
				}
				if e.Rate[k] < 0 || e.Rate[k] > AlphaCap {
					t.Errorf("%s listener %d: rate %v outside 0–%v", where, k, e.Rate[k], AlphaCap)
				}
				raw := AlphaPerK * e.Trust[k] * e.Cred[k] * e.Pers[k] * e.Channel[k] * e.Repeat[k]
				capped := len(e.Capped) > 0 && e.Capped[k]
				if math.Abs(math.Min(AlphaCap, raw)-a) > 0.002 || (capped && a != AlphaCap) {
					t.Errorf("%s listener %d: factors give alpha %.4f, logged %v capped=%v", where, k, raw, a, capped)
				}
				if wantCh := pick(e.Post || e.Scroll, ChannelPostW, 1.0); e.Channel[k] != wantCh {
					t.Errorf("%s listener %d: channel %v, want %v", where, k, e.Channel[k], wantCh)
				}
				if len(e.Dominant) > 0 && e.Dominant[k] != EmotionNone && !valid[e.Dominant[k]] {
					t.Errorf("%s listener %d: dominant %q", where, k, e.Dominant[k])
				}
			}
			if e.Hop < 1 || e.Src < CompanyID || e.Src >= idx {
				t.Fatalf("%s: hop %d src %d, want hop >= 1 and -1 <= src < %d", where, e.Hop, e.Src, idx)
			}
			if e.Src == CompanyID {
				// The company told the teller: its announcement, or the product it shipped.
				told := slices.Contains(l.Rounds[story].Company, e.From)
				for _, m := range l.Moments {
					if m.Shipped && m.ShippedRound >= story && m.ShippedRound <= r && slices.Contains(m.Tried, e.From) {
						told = true
					}
				}
				if e.Scroll || e.Hop != 1 || !told {
					t.Errorf("%s: from the company but scroll=%v hop=%d, teller %d neither reached nor tried it",
						where, e.Scroll, e.Hop, e.From)
				}
				continue
			}
			p := ev(e.Src)
			if flat[e.Src].round < story {
				t.Errorf("%s: src #%d is from an older story (round %d)", where, e.Src, flat[e.Src].round)
			}
			if e.Scroll {
				// A scroll reads post src: it carries that post's claim, at that post's hop.
				if !p.Post || p.From != e.To[0] || p.Claim != e.Claim || p.Heard != e.Heard || p.Hop != e.Hop {
					t.Errorf("%s: scroll of %+v does not match its post #%d %+v", where, e, e.Src, p)
				}
				continue
			}
			// A talk or post retells the telling the teller first heard the story in.
			hearers := p.To
			if p.Scroll {
				hearers = []int{p.From}
			}
			if !slices.Contains(hearers, e.From) || e.Hop != p.Hop+1 {
				t.Errorf("%s: teller %d at hop %d, src #%d heard by %v at hop %d", where, e.From, e.Hop, e.Src, hearers, p.Hop)
			}
		}
	}
}
