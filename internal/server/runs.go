package server

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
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
// it with the stub voice, and writes it to dir with WriteRun (unless the same bytes
// are already there), so a dev server always has a log to open. The bytes are what
// POST /api/run returns for the same request with the stub voice.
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
	// Leave an identical sample alone, so a restart doesn't make it the newest saved run.
	path := filepath.Join(dir, runFileName(sim.MapCity, l))
	if old, err := os.ReadFile(path); err == nil && bytes.Equal(old, body) {
		return path, nil
	}
	return WriteRun(dir, sim.MapCity, l, body)
}

// SavedRun is one run in the runs dir: its file, its map and when it was saved, and a digest of
// what happened in it.
type SavedRun struct {
	File     string        `json:"file"`
	Map      string        `json:"map"`
	Modified time.Time     `json:"modified"`
	Digest   sim.RunDigest `json:"digest"`
}

// parseRunFileName reverses runFileName as far as the map and seed; ok is false for any other
// file.
func parseRunFileName(file string) (mapName string, seed uint64, ok bool) {
	stem, found := strings.CutSuffix(file, ".json")
	if !found {
		return "", 0, false
	}
	mapName = sim.MapCity
	for _, m := range []string{sim.MapTown, sim.MapHarbour} {
		if rest, cut := strings.CutPrefix(stem, m+"_"); cut {
			mapName, stem = m, rest
		}
	}
	first, _, _ := strings.Cut(stem, "_")
	digits, found := strings.CutPrefix(first, "seed-")
	if !found {
		return "", 0, false
	}
	seed, err := strconv.ParseUint(digits, 10, 64)
	return mapName, seed, err == nil
}

// runIndex lists the runs saved in dir. Reading a log for its digest is the slow part (a log is
// about half a megabyte), so each digest is kept until its file changes or goes.
type runIndex struct {
	dir     string
	mu      sync.Mutex
	digests map[string]cachedDigest // by file name
}

type cachedDigest struct {
	modified time.Time
	size     int64
	digest   sim.RunDigest
}

// List returns the saved runs, newest first. A missing or unset dir has none; a file that
// doesn't decode as a run is left out.
func (x *runIndex) List() ([]SavedRun, error) {
	out := []SavedRun{}
	if x.dir == "" {
		return out, nil
	}
	es, err := os.ReadDir(x.dir)
	if os.IsNotExist(err) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	kept := map[string]cachedDigest{}
	for _, e := range es {
		mapName, _, ok := parseRunFileName(e.Name())
		if !ok || !e.Type().IsRegular() {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		c, hit := x.digests[e.Name()]
		if !hit || !c.modified.Equal(info.ModTime()) || c.size != info.Size() {
			d, err := x.digest(e.Name())
			if err != nil {
				log.Printf("run log %s skipped: %v", e.Name(), err)
				continue
			}
			c = cachedDigest{info.ModTime(), info.Size(), d}
		}
		kept[e.Name()] = c
		out = append(out, SavedRun{File: e.Name(), Map: mapName, Modified: c.modified, Digest: c.digest})
	}
	x.digests = kept
	slices.SortFunc(out, func(a, b SavedRun) int { return b.Modified.Compare(a.Modified) })
	return out, nil
}

func (x *runIndex) digest(file string) (sim.RunDigest, error) {
	body, err := ReadRun(x.dir, file)
	if err != nil {
		return sim.RunDigest{}, err
	}
	var l sim.RunLog
	if err := json.Unmarshal(body, &l); err != nil {
		return sim.RunDigest{}, err
	}
	return sim.DigestOf(l), nil
}

// ReadRun returns the bytes of the saved run named file in dir. Only names
// runIndex would list are read, and os.ReadFile on a root keeps them inside dir.
func ReadRun(dir, file string) ([]byte, error) {
	if _, _, ok := parseRunFileName(file); !ok || dir == "" {
		return nil, os.ErrNotExist
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	return root.ReadFile(file)
}
