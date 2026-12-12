package sim

import "slices"

// Channel is how a hearing reaches a blob. MODEL.md#influence
type Channel string

const (
	ChannelTalk    Channel = "talk"
	ChannelPost    Channel = "post"
	ChannelCompany Channel = "company"
)

// Channels in fixed order, for the TS enum.
var Channels = [...]Channel{ChannelTalk, ChannelPost, ChannelCompany}

// Retelling is the input to one retelling by a blob.
type Retelling struct {
	Teller       int     // blob id
	Listener     int     // blob id, or NoListener for a post
	TellerTraits []Trait // teller's tags
	Heard        float64 // claim strength the teller believes, 0–100
	Channel      Channel // ChannelTalk or ChannelPost
}

// NoListener marks a Retelling that is a post with many readers.
const NoListener = -1

// Told is a brain's output: the claim strength passed on.
type Told struct {
	Strength float64
}

// Brain retells the current story. Implementations must return Strength from
// MODEL.md#drift. Brains must be deterministic and must not touch the sim's
// rng. What blobs think and say is written afterwards by a Voice (voice.go).
type Brain interface {
	Retell(Retelling) Told
}

// MODEL.md#drift
const (
	DriftLean = 17.0 // points a gullible teller adds, and a skeptic takes off
)

// StubBrain applies MODEL.md#drift with no model calls.
type StubBrain struct{}

func (StubBrain) Retell(r Retelling) Told {
	drift := 0.0
	switch {
	case slices.Contains(r.TellerTraits, TraitGullible):
		drift += DriftLean
	case slices.Contains(r.TellerTraits, TraitSkeptic):
		drift -= DriftLean
	}
	return Told{Strength: clampScore(r.Heard + drift)}
}
