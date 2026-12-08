package sim

import (
	"hash/fnv"
	"strconv"
	"strings"
)

// Profile is a blob's flavour: what it does, what it enjoys, a quirk and its temperament.
// It colours the voice only and never changes a score. Occupation, hobby and quirk are
// seeded from the blob's id and name; personality is computed from its traits.
type Profile struct {
	Occupation  string `json:"occupation"`
	Hobby       string `json:"hobby"`
	Quirk       string `json:"quirk"`
	Personality string `json:"personality"`
}

var adultJobs = []string{
	"nurse", "teacher", "electrician", "line cook", "bus driver", "accountant", "carpenter",
	"pharmacist", "farmer", "software tester", "hairdresser", "paramedic", "librarian",
	"mechanic", "real estate agent", "barista", "plumber", "graphic designer", "cashier",
	"daycare worker", "fisher", "truck driver", "dental hygienist", "store manager",
	"social worker", "welder", "translator", "landscaper", "call centre agent", "baker",
}

var childHobbies = []string{
	"drawing dinosaurs", "building forts", "video games", "soccer", "hockey", "skipping rope",
	"collecting rocks", "making slime", "watching cartoons", "Lego", "swimming", "magic tricks",
}

var hobbies = []string{
	"gardening", "curling", "hockey pools", "baking bread", "birdwatching", "knitting",
	"fishing", "board games", "trivia nights", "canoeing", "jigsaw puzzles", "photography",
	"choir", "camping", "woodworking", "true-crime podcasts", "cross-country skiing",
	"thrifting", "pickleball", "cooking curries", "model trains", "reading mysteries",
}

var quirks = []string{
	"always has a story about a cousin", "quotes the weather forecast", "says 'eh' a lot",
	"double-checks everything", "gets excited easily", "remembers every birthday",
	"is always running late", "loves a good pun", "never finishes a sentence",
	"brings snacks everywhere", "asks lots of questions", "talks with their hands",
	"keeps a tidy calendar", "hums while thinking", "has an opinion on everything",
	"compares everything to the old days", "laughs at their own jokes", "loves a bargain",
}

// traitPhrases says each tag in a few words; personality joins the blob's tags in this order.
var traitPhrases = []struct {
	t      Trait
	phrase string
}{
	{TraitSkeptic, "wants proof before believing anything"},
	{TraitGullible, "takes people at their word"},
	{TraitQuiet, "keeps to themselves"},
	{TraitChatty, "loves to talk"},
	{TraitUnconvincing, "struggles to be taken seriously"},
	{TraitCharismatic, "wins people over easily"},
	{TraitFamilyOriented, "puts family first"},
	{TraitRecluse, "lives mostly online"},
	{TraitLeader, "is someone others look to"},
}

// personality is a short temperament line computed from traits alone.
func personality(traits []Trait) string {
	has := map[Trait]bool{}
	for _, t := range traits {
		has[t] = true
	}
	var parts []string
	for _, p := range traitPhrases {
		if has[p.t] {
			parts = append(parts, p.phrase)
		}
	}
	if len(parts) == 0 {
		return "even-tempered and middle of the road"
	}
	return strings.Join(parts, "; ")
}

// newProfile builds blob b's profile. It hashes the id and name instead of drawing from the
// town rng, so adding profiles leaves every other draw (and so every run) unchanged.
func newProfile(b Blob) Profile {
	h := fnv.New64a()
	h.Write([]byte(strconv.Itoa(b.ID) + "|" + b.Name))
	x := h.Sum64()
	pick := func(list []string) string {
		s := list[x%uint64(len(list))]
		x = x*6364136223846793005 + 1442695040888963407
		x ^= x >> 29
		return s
	}
	var p Profile
	switch {
	case b.Age < 5:
		p.Occupation = "preschooler"
	case b.Age < 12:
		p.Occupation = "elementary student"
	case b.Age < 18:
		p.Occupation = "high school student"
	case b.Age >= 65:
		p.Occupation = "retired " + pick(adultJobs)
	default:
		p.Occupation = pick(adultJobs)
	}
	if b.Age < 13 {
		p.Hobby = pick(childHobbies)
	} else {
		p.Hobby = pick(hobbies)
	}
	p.Quirk = pick(quirks)
	p.Personality = personality(b.Traits)
	return p
}
