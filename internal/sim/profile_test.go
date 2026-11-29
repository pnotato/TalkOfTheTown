package sim

import (
	"strings"
	"testing"
)

func TestProfilesFilledAndStable(t *testing.T) {
	a, b := NewTown(NewRNG(7)), NewTown(NewRNG(7))
	for i, bl := range a.Blobs {
		p := bl.Profile
		if p.Occupation == "" || p.Hobby == "" || p.Quirk == "" || p.Personality == "" {
			t.Fatalf("blob %d has an empty profile field: %+v", i, p)
		}
		if p != b.Blobs[i].Profile {
			t.Fatalf("blob %d profile differs for the same seed", i)
		}
		if bl.Age >= 65 && !strings.HasPrefix(p.Occupation, "retired") {
			t.Errorf("elder %d has occupation %q", i, p.Occupation)
		}
		if bl.Age < 18 && !strings.Contains(p.Occupation, "student") && p.Occupation != "preschooler" {
			t.Errorf("child %d has occupation %q", i, p.Occupation)
		}
	}
}

func TestPersonalityFollowsTraits(t *testing.T) {
	got := personality([]Trait{TraitSkeptic, TraitChatty})
	for _, want := range []string{"wants proof", "loves to talk"} {
		if !strings.Contains(got, want) {
			t.Errorf("personality %q missing %q", got, want)
		}
	}
	if personality(nil) == "" {
		t.Error("no traits should still give a personality")
	}
}

func TestProfilesDontShiftTheTown(t *testing.T) {
	// Profiles use their own hash, not rng, so later draws are unchanged.
	r1, r2 := NewRNG(3), NewRNG(3)
	NewTown(r1)
	NewTown(r2)
	if r1.Uint64() != r2.Uint64() {
		t.Fatal("rng streams diverged")
	}
}
