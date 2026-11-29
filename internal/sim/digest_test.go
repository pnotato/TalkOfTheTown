package sim

import (
	"math"
	"slices"
	"testing"
)

func TestDigestOfFullRun(t *testing.T) {
	l, err := Run(7, []string{"m0-honest", "m1-bold", "m2-honest", "m3-bold", "m4-upbeat"}, StubBrain{})
	if err != nil {
		t.Fatal(err)
	}
	d := DigestOf(l)
	if d.Company != l.Company || d.Seed != 7 {
		t.Fatalf("company %q seed %d, want %q 7", d.Company, d.Seed, l.Company)
	}
	if n := len(l.Rounds) + 1; len(d.Perception) != n || len(d.Interest) != n {
		t.Fatalf("series lengths %d, %d, want %d", len(d.Perception), len(d.Interest), n)
	}
	if d.Perception[0] != StartPerception || d.Interest[0] != StartInterest {
		t.Fatalf("start (%v, %v), want (%v, %v)", d.Perception[0], d.Interest[0], StartPerception, StartInterest)
	}
	for k, r := range l.Rounds {
		if d.Perception[k+1] != r.AvgPerception || d.Interest[k+1] != r.AvgInterest {
			t.Fatalf("round %d: (%v, %v), want (%v, %v)", k, d.Perception[k+1], d.Interest[k+1], r.AvgPerception, r.AvgInterest)
		}
	}
	if !slices.Equal(d.Moments, l.Moments) {
		t.Fatal("moments differ from the log's")
	}
	m := d.Mood
	if sum := m.Calm + m.Joy + m.Trust + m.Surprise + m.Fear + m.Sadness + m.Anger; math.Abs(sum-100) > 1 {
		t.Fatalf("mood shares add to %v, want 100", sum)
	}
	if m.Calm == 100 {
		t.Fatal("a full run left the whole town calm")
	}
}

func TestDigestOfNoRounds(t *testing.T) {
	l := NewRunLog(3, Town{Blobs: []Blob{{Perception: 40, Interest: 10}, {Perception: 61, Interest: 20}}})
	d := DigestOf(l)
	if !slices.Equal(d.Perception, []float64{50.5}) || !slices.Equal(d.Interest, []float64{15}) {
		t.Fatalf("series (%v, %v), want ([50.5], [15])", d.Perception, d.Interest)
	}
	if d.Mood != (Emotions{Calm: 100}) {
		t.Fatalf("mood %+v, want all calm", d.Mood)
	}
	if d.Moments == nil {
		t.Fatal("moments is nil; it must encode as []")
	}
}
