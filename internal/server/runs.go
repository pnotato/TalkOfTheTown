package server

import (
	"context"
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

// WriteRun writes body, the encoded l, to dir and returns the file's path.
// It creates dir if needed, and writes a temp file in dir and renames it into
// place, so a reader never sees half a file.
func WriteRun(dir, mapName string, l sim.RunLog, body []byte) (string, error) {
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
	path := filepath.Join(dir, runFileName(mapName, l))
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
// own moments, prefixed with "<map>_" off the city (the default, so older names
// still mean the city). sim.Run has already checked the ids against the content; they
// are still cut down to [A-Za-z0-9-] so a name can never leave dir.
func runFileName(mapName string, l sim.RunLog) string {
	var b strings.Builder
	if mapName == sim.MapTown || mapName == sim.MapHarbour {
		b.WriteString(mapName + "_")
	}
	fmt.Fprintf(&b, "seed-%d", l.Seed)
	for _, m := range l.Moments {
		b.WriteByte('_')
		b.WriteString(strings.Map(func(r rune) rune {
			if r == '-' || '0' <= r && r <= '9' || 'A' <= r && r <= 'Z' || 'a' <= r && r <= 'z' {
				return r
			}
			return '-'
		}, m.OptionID))
	}
	b.WriteString(".json")
	return b.String()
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
	return WriteRun(dir, sim.MapCity, l, body)
}

// RunSummary describes one saved run, read from its file name.
type RunSummary struct {
	File     string    `json:"file"`
	Map      string    `json:"map"`
	Seed     uint64    `json:"seed"`
	Choices  []string  `json:"choices"`
	Modified time.Time `json:"modified"`
}

// parseRunFileName reverses runFileName; ok is false for any other file.
func parseRunFileName(file string) (s RunSummary, ok bool) {
	stem, found := strings.CutSuffix(file, ".json")
	if !found {
		return s, false
	}
	s.File, s.Map = file, sim.MapCity
	for _, m := range []string{sim.MapTown, sim.MapHarbour} {
		if rest, cut := strings.CutPrefix(stem, m+"_"); cut {
			s.Map, stem = m, rest
		}
	}
	parts := strings.Split(stem, "_")
	seed, found := strings.CutPrefix(parts[0], "seed-")
	if !found {
		return s, false
	}
	n, err := strconv.ParseUint(seed, 10, 64)
	if err != nil {
		return s, false
	}
	s.Seed, s.Choices = n, parts[1:]
	return s, true
}

// ListRuns returns the runs saved in dir, newest first. A missing or unset dir has none.
func ListRuns(dir string) ([]RunSummary, error) {
	out := []RunSummary{}
	if dir == "" {
		return out, nil
	}
	es, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	for _, e := range es {
		s, ok := parseRunFileName(e.Name())
		if !ok || !e.Type().IsRegular() {
			continue
		}
		if info, err := e.Info(); err == nil {
			s.Modified = info.ModTime()
		}
		out = append(out, s)
	}
	slices.SortFunc(out, func(a, b RunSummary) int { return b.Modified.Compare(a.Modified) })
	return out, nil
}

// ReadRun returns the bytes of the saved run named file in dir. Only names
// ListRuns would list are read, and os.ReadFile on a root keeps them inside dir.
func ReadRun(dir, file string) ([]byte, error) {
	if _, ok := parseRunFileName(file); !ok || dir == "" {
		return nil, os.ErrNotExist
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	return root.ReadFile(file)
}
