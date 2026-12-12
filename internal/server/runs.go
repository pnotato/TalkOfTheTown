package server

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"talkofthetown/internal/sim"
	"talkofthetown/internal/sim/content"
)

// SampleSeed is the seed of the run cmd/server writes at startup.
const SampleSeed = 1

// WriteRun writes body, the encoded l, to dir and returns the file's path. mapName is the map l
// walked ("" or "city" for the city), and ai says whether a model wrote l's lines.
// It creates dir if needed, and writes a temp file in dir and renames it into
// place, so a reader never sees half a file.
func WriteRun(dir string, l sim.RunLog, mapName string, ai bool, body []byte) (string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	f, err := os.CreateTemp(dir, ".run-*.tmp")
	if err != nil {
		return "", err
	}
	_, err = f.Write(body)
	if err == nil {
		err = f.Chmod(0o644) // CreateTemp makes it owner-only
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	path := filepath.Join(dir, runFileName(l, mapName, ai))
	if err == nil {
		err = os.Rename(f.Name(), path)
	}
	if err != nil {
		os.Remove(f.Name())
		return "", err
	}
	return path, nil
}

// runFileName is seed-<seed>_<optionId>_..._<optionId>.json, from the log's
// own moments, then _map-<name> for any map but the city. sim.Run has already checked the ids against the content; they
// are still cut down to [A-Za-z0-9-] so a name can never leave dir. A run whose
// lines a model wrote ends in _ai, so a free run never replaces a paid one.
func runFileName(l sim.RunLog, mapName string, ai bool) string {
	var b strings.Builder
	fmt.Fprintf(&b, "seed-%d", l.Seed)
	for _, m := range l.Moments {
		b.WriteByte('_')
		b.WriteString(fileSafe(m.OptionID))
	}
	if mapName != "" && mapName != sim.MapCity {
		b.WriteString("_map-" + fileSafe(mapName))
	}
	if ai {
		b.WriteString("_ai")
	}
	b.WriteString(".json")
	return b.String()
}

// fileSafe cuts s down to [A-Za-z0-9-].
func fileSafe(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '-' || '0' <= r && r <= '9' || 'A' <= r && r <= 'Z' || 'a' <= r && r <= 'z' {
			return r
		}
		return '-'
	}, s)
}

// SavedRun describes one run log in the runs directory, as GET /api/runs lists it.
type SavedRun struct {
	Name    string   `json:"name"`    // file name; GET /api/runs/{name} serves it
	Seed    uint64   `json:"seed"`    // from the name
	Choices []string `json:"choices"` // option ids, in order
	Map     string   `json:"map"`     // "city", "town" or "harbour"
	AI      bool     `json:"ai"`      // a model wrote the lines
	Saved   string   `json:"saved"`   // file modification time, RFC 3339
	Claims  []Claim  `json:"claims"`  // what the company announced, in order, as the log recorded it
}

// Claim is one announcement in a saved run: what the company said, how much it promised, and how
// much the feature delivered (docs/MODEL.md#claim-scale).
type Claim struct {
	OptionID  string `json:"optionId"`
	Tone      string `json:"tone"` // the option id's last part: modest, honest, upbeat or bold
	Headline  string `json:"headline"`
	Claimed   int    `json:"claimed"`
	Delivered int    `json:"delivered"`
}

// readClaims reads the announcements from the run log at path. The log is the record, so a run
// keeps the headlines it was played with even after the content changes.
func readClaims(path string) ([]Claim, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var l struct {
		Moments []sim.MomentLog `json:"moments"`
	}
	if err := json.NewDecoder(f).Decode(&l); err != nil {
		return nil, err
	}
	claims := make([]Claim, len(l.Moments))
	for k, m := range l.Moments {
		tone := m.OptionID
		if i := strings.LastIndexByte(tone, '-'); i >= 0 {
			tone = tone[i+1:]
		}
		claims[k] = Claim{OptionID: m.OptionID, Tone: tone, Headline: m.Headline, Claimed: m.Claimed, Delivered: m.Delivered}
	}
	return claims, nil
}

// ListRuns lists the run logs in dir, newest first. A missing dir has none.
// Files whose names runFileName could not have written are skipped.
func ListRuns(dir string) ([]SavedRun, error) {
	es, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return []SavedRun{}, nil
	}
	if err != nil {
		return nil, err
	}
	type entry struct {
		run SavedRun
		mod time.Time
	}
	var found []entry
	for _, e := range es {
		r, ok := parseRunFileName(e.Name())
		if !ok || !e.Type().IsRegular() {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		if r.Claims, err = readClaims(filepath.Join(dir, e.Name())); err != nil {
			continue // not a run log after all
		}
		r.Saved = info.ModTime().UTC().Format(time.RFC3339)
		found = append(found, entry{r, info.ModTime()})
	}
	slices.SortStableFunc(found, func(a, b entry) int { return b.mod.Compare(a.mod) })
	out := make([]SavedRun, len(found))
	for k, f := range found {
		out[k] = f.run
	}
	return out, nil
}

// parseRunFileName reads back what runFileName wrote.
func parseRunFileName(name string) (SavedRun, bool) {
	base, ok := strings.CutSuffix(name, ".json")
	if !ok || !validRunName(name) {
		return SavedRun{}, false
	}
	parts := strings.Split(base, "_")
	seedText, ok := strings.CutPrefix(parts[0], "seed-")
	if !ok {
		return SavedRun{}, false
	}
	seed, err := strconv.ParseUint(seedText, 10, 64)
	if err != nil {
		return SavedRun{}, false
	}
	r := SavedRun{Name: name, Seed: seed, Choices: []string{}, Map: sim.MapCity}
	rest := parts[1:]
	if n := len(rest); n > 0 && rest[n-1] == "ai" {
		r.AI, rest = true, rest[:n-1]
	}
	if n := len(rest); n > 0 && strings.HasPrefix(rest[n-1], "map-") {
		r.Map, rest = strings.TrimPrefix(rest[n-1], "map-"), rest[:n-1]
	}
	r.Choices = append(r.Choices, rest...)
	return r, true
}

// validRunName is a plain file name of [A-Za-z0-9_-] ending in .json, so it can never leave dir.
func validRunName(name string) bool {
	base, ok := strings.CutSuffix(name, ".json")
	if !ok || base == "" {
		return false
	}
	for _, r := range base {
		if !(r == '-' || r == '_' || '0' <= r && r <= '9' || 'A' <= r && r <= 'Z' || 'a' <= r && r <= 'z') {
			return false
		}
	}
	return true
}

// WriteSampleRun plays SampleSeed with the first option of every moment, narrates
// it with the stub voice, and writes it to dir with WriteRun, so a dev server always
// has a log to open. The bytes are what POST /api/run returns for the same request
// with the stub voice.
func WriteSampleRun(dir string, brain sim.Brain) (string, error) {
	a, err := content.LoadAnnouncements()
	if err != nil {
		return "", err
	}
	choices := make([]string, len(a.Moments))
	for k, m := range a.Moments {
		if len(m.Options) == 0 {
			return "", fmt.Errorf("moment %s has no options", m.ID)
		}
		choices[k] = m.Options[0].ID
	}
	l, err := sim.Run(SampleSeed, choices, brain)
	if err != nil {
		return "", err
	}
	if err := sim.Narrate(context.Background(), &l, sim.StubVoice{}); err != nil {
		return "", err
	}
	body, err := encodeJSON(l)
	if err != nil {
		return "", err
	}
	return WriteRun(dir, l, sim.MapCity, false, body)
}
