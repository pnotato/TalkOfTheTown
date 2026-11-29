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
	st.blobs[0] = blobState{perception: 60, interest: 40, heard: 90, hasHeard: true, sources: map[int]bool{-1: true}}
	st.blobs[1] = blobState{perception: 50, interest: 20, heard: 88, hasHeard: true, sources: map[int]bool{7: true}}
	h := st.hear(1, 0, 94, 78.5, ChannelTalk, calmOnly)
	for _, c := range []struct {
		name      string
		got, want float64
	}{
		{"trust", h.Trust, TrustSquareSame},
		{"cred", h.Cred, CredGullible},
		{"pers", h.Pers, PersStrong},
		{"channel", h.Channel, ChannelW},
		{"repeat", h.Repeat, 1},
		{"credibility", h.Credibility, 1},
		{"alpha", h.Alpha, 0.36},
		{"tone gap", h.ToneGap, 28.5},
		{"claim gap", h.ClaimGap, 74},
		{"interest", st.blobs[1].interest, 46.64},
		{"perception", st.blobs[1].perception, 60.26},
	} {
		if !near(c.got, c.want) {
			t.Errorf("%s = %v, want %v", c.name, c.got, c.want)
		}
	}
	if h.Capped || h.Dominant != "" {
		t.Errorf("capped = %v, dominant = %q; want false, none", h.Capped, h.Dominant)
	}
}

func TestHearFactorsCapped(t *testing.T) {
	// A gullible elder hearing a charismatic family member is far past AlphaCap.
	kid := Blob{ID: 0, Shape: ShapeCapsule, Age: 40, Traits: []Trait{TraitCharismatic}, FamilyID: 3}
	gran := Blob{ID: 1, Shape: ShapeCapsule, Age: 80, Traits: []Trait{TraitGullible}, FamilyID: 3}
	st := NewState(Town{Blobs: []Blob{kid, gran}}, StubBrain{})
	h := st.hear(1, 0, 80, 70, ChannelTalk, calmOnly)
	if !h.Capped || h.Alpha != AlphaCap {
		t.Fatalf("capped = %v, alpha = %v; want true, %v", h.Capped, h.Alpha, AlphaCap)
	}
	if raw := AlphaPerK * h.Trust * h.Cred * h.Pers * h.Channel * h.Repeat * h.Credibility; raw <= AlphaCap {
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
		case before == after && h.Dominant != "":
			t.Fatalf("dominant stayed %q but hearing reports %q", before, h.Dominant)
		case before != after && h.Dominant != after:
			t.Fatalf("dominant went %q -> %q but hearing reports %q", before, after, h.Dominant)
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
	for r, round := range l.Rounds {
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
			if len(e.Why) != len(e.To) {
				t.Fatalf("%s: %d factor sets for %d listeners", where, len(e.Why), len(e.To))
			}
			score(t, where+" heard", e.Heard)
			for k, h := range e.Why {
				if math.Abs(h.Alpha*h.ToneGap-e.DP[k]) > 0.1+1e-9 || math.Abs(h.Alpha*h.ClaimGap-e.DI[k]) > 0.1+1e-9 {
					t.Errorf("%s listener %d: factors give dp %.2f di %.2f, logged %v %v",
						where, k, h.Alpha*h.ToneGap, h.Alpha*h.ClaimGap, e.DP[k], e.DI[k])
				}
				raw := AlphaPerK * h.Trust * h.Cred * h.Pers * h.Channel * h.Repeat * h.Credibility
				if math.Abs(math.Min(AlphaCap, raw)-h.Alpha) > 0.002 || (h.Capped && h.Alpha != AlphaCap) {
					t.Errorf("%s listener %d: factors give alpha %.4f, logged %v capped=%v", where, k, raw, h.Alpha, h.Capped)
				}
				if wantCh := pick(e.Post || e.Scroll, ChannelPostW, ChannelW); h.Channel != wantCh {
					t.Errorf("%s listener %d: channel %v, want %v", where, k, h.Channel, wantCh)
				}
				if h.Dominant != "" && !valid[h.Dominant] {
					t.Errorf("%s listener %d: dominant %q", where, k, h.Dominant)
				}
			}
			if e.Hop < 1 || e.Src < CompanyID || e.Src >= idx {
				t.Fatalf("%s: hop %d src %d, want hop >= 1 and -1 <= src < %d", where, e.Hop, e.Src, idx)
			}
			if e.Src == CompanyID {
				if e.Scroll || e.Hop != 1 || !slices.Contains(l.Rounds[story].Company, e.From) {
					t.Errorf("%s: from the company but scroll=%v hop=%d, teller %d not in %v",
						where, e.Scroll, e.Hop, e.From, l.Rounds[story].Company)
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
