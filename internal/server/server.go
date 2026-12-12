// Package server holds the HTTP routes. Keep it thin; logic lives in sim.
package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"

	"talkofthetown/internal/sim"
)

// Config holds the spend caps (CLAUDE.md hard rule 4), which refuse runs past
// them, and where finished runs are written. A model-backed voice has its own caps
// (internal/provider).
type Config struct {
	MaxRounds int    // rounds one request may simulate
	MaxBlobs  int    // blobs one run may contain
	RunsDir   string // write each finished run's log here; empty writes nothing
}

// Default caps: a full run of the standard town.
const (
	DefaultMaxRounds = 50
	DefaultMaxBlobs  = 100
	maxBodyBytes     = 4 << 10 // {seed, 5 choices} is well under 1 KiB
)

// ConfigFromEnv reads MAX_ROUNDS and MAX_BLOBS, falling back to the defaults,
// and RUNS_DIR, which is empty (write nothing) unless set.
func ConfigFromEnv() (Config, error) {
	c := Config{MaxRounds: DefaultMaxRounds, MaxBlobs: DefaultMaxBlobs, RunsDir: os.Getenv("RUNS_DIR")}
	for name, dst := range map[string]*int{"MAX_ROUNDS": &c.MaxRounds, "MAX_BLOBS": &c.MaxBlobs} {
		if v := os.Getenv(name); v != "" {
			n, err := strconv.Atoi(v)
			if err != nil || n < 0 {
				return c, fmt.Errorf("%s must be a non-negative integer, got %q", name, v)
			}
			*dst = n
		}
	}
	return c, nil
}

// The voices a run can ask for. The client only picks between them: a server without a model has
// no AI voice, whatever it is sent (CLAUDE.md hard rule 2).
const (
	voicePrecomputed = "precomputed" // sim.StubVoice: template lines, free
	voiceAI          = "ai"          // the server's model-backed voice
)

// New returns the API handler. brain retells stories in /api/run. newVoice gives a run its
// model-backed voice, which writes what blobs think and say unless the run asks for the
// precomputed lines; nil means the server has none, and every run uses sim.StubVoice. If static
// is non-nil it serves the built client at /. JSON responses are gzipped for clients that ask.
func New(cfg Config, brain sim.Brain, newVoice func() sim.Voice, static http.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /api/town", handleTown)
	mux.HandleFunc("GET /api/voices", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]bool{"ai": newVoice != nil})
	})
	mux.HandleFunc("POST /api/run", func(w http.ResponseWriter, r *http.Request) { handleRun(w, r, cfg, brain, newVoice) })
	mux.HandleFunc("GET /api/runs", func(w http.ResponseWriter, r *http.Request) { handleListRuns(w, cfg) })
	mux.HandleFunc("GET /api/runs/{name}", func(w http.ResponseWriter, r *http.Request) { handleSavedRun(w, r, cfg) })
	if static != nil {
		mux.Handle("/", static)
	}
	return gzipJSON(mux)
}

// handleTown serves GET /api/town?seed=N, with N a base-10 integer in 0..sim.MaxSeed.
func handleTown(w http.ResponseWriter, r *http.Request) {
	seed, err := strconv.ParseUint(r.URL.Query().Get("seed"), 10, 64)
	if err != nil || seed > sim.MaxSeed {
		writeError(w, http.StatusBadRequest, "seed must be an integer from 0 to 2^53-1")
		return
	}
	writeJSON(w, http.StatusOK, sim.NewTown(sim.NewRNG(seed)))
}

// handleListRuns serves GET /api/runs: the saved runs in cfg.RunsDir, newest first. A server
// that saves nothing lists nothing.
func handleListRuns(w http.ResponseWriter, cfg Config) {
	if cfg.RunsDir == "" {
		writeJSON(w, http.StatusOK, []SavedRun{})
		return
	}
	runs, err := ListRuns(cfg.RunsDir)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not list saved runs")
		return
	}
	writeJSON(w, http.StatusOK, runs)
}

// handleSavedRun serves GET /api/runs/{name}: one saved run log, as it was written. Replaying it
// simulates nothing and calls no model.
func handleSavedRun(w http.ResponseWriter, r *http.Request, cfg Config) {
	name := r.PathValue("name")
	if cfg.RunsDir == "" || !validRunName(name) {
		writeError(w, http.StatusNotFound, "no such saved run")
		return
	}
	body, err := os.ReadFile(filepath.Join(cfg.RunsDir, name))
	if err != nil {
		writeError(w, http.StatusNotFound, "no such saved run")
		return
	}
	writeBody(w, http.StatusOK, body)
}

type runRequest struct {
	Seed    *uint64  `json:"seed"`
	Choices []string `json:"choices"`
	Map     string   `json:"map"`   // "city", "town" or "harbour"; empty means city
	Voice   string   `json:"voice"` // "precomputed" or "ai"; empty means ai if the server has it
	Tone    string   `json:"tone"`  // the preset that picks the announcements; kept with the saved run
}

// tones are the presets the setup offers for how loud the company's announcements are.
var tones = []string{"honest", "upbeat", "hyped"}

// handleRun serves POST /api/run. Stateless: the run is replayed from the seed, then a voice writes
// what the blobs think and say (a model-backed voice remembers what it already wrote, so the
// replayed rounds cost nothing). A finished run a model wrote is also written to cfg.RunsDir, as the
// same bytes.
func handleRun(w http.ResponseWriter, r *http.Request, cfg Config, brain sim.Brain, newVoice func() sim.Voice) {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	dec.DisallowUnknownFields()
	var req runRequest
	if err := dec.Decode(&req); err != nil || dec.Decode(&struct{}{}) != io.EOF {
		writeError(w, http.StatusBadRequest, "body must be {\"seed\": n, \"choices\": [option ids]}")
		return
	}
	if req.Seed == nil || *req.Seed > sim.MaxSeed {
		writeError(w, http.StatusBadRequest, "seed must be an integer from 0 to 2^53-1")
		return
	}
	if req.Voice != "" && req.Voice != voicePrecomputed && req.Voice != voiceAI {
		writeError(w, http.StatusBadRequest, `voice must be "precomputed" or "ai"`)
		return
	}
	if req.Tone != "" && !slices.Contains(tones, req.Tone) {
		writeError(w, http.StatusBadRequest, `tone must be "honest", "upbeat" or "hyped"`)
		return
	}
	ai := newVoice != nil && req.Voice != voicePrecomputed
	if req.Voice == voiceAI && !ai {
		writeError(w, http.StatusBadRequest, "AI-generated lines aren't available on this server. Choose the precomputed lines instead.")
		return
	}
	// n choices simulate n*MomentEvery rounds (sim.Run checks n against the content).
	if rounds := min(len(req.Choices)*sim.MomentEvery, sim.RunRounds); rounds > cfg.MaxRounds || sim.TownSize > cfg.MaxBlobs {
		writeError(w, http.StatusUnprocessableEntity, fmt.Sprintf("run exceeds server caps (%d rounds, %d blobs)", cfg.MaxRounds, cfg.MaxBlobs))
		return
	}
	run, err := sim.RunMap(req.Map, *req.Seed, req.Choices, brain)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	var voice sim.Voice = sim.StubVoice{}
	if ai {
		voice = newVoice()
	}
	if err := sim.Narrate(r.Context(), &run, voice); err != nil {
		writeError(w, http.StatusInternalServerError, "could not narrate the run")
		return
	}
	if s, ok := voice.(interface{ Summary() string }); ok && len(run.Rounds) > 0 {
		log.Printf("voice: %s", s.Summary())
	}
	body, err := encodeJSON(run)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not encode the run")
		return
	}
	writeBody(w, http.StatusOK, body)
	if run.Next != nil || cfg.RunsDir == "" {
		return
	}
	if v, ok := voice.(interface{ Wrote() bool }); ok && !v.Wrote() {
		ai = false // every line fell back to the stub's, so it's a precomputed run after all
	}
	// Only a run a model wrote is kept: a precomputed one replays the same from its seed, free.
	if !ai {
		return
	}
	// The client already has its answer; a failed write only costs the file.
	if path, err := WriteRun(cfg.RunsDir, run, req.Map, req.Tone, ai, body); err != nil {
		log.Printf("run log not written: %v", err)
	} else {
		log.Printf("wrote run log %s", path)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	body, err := encodeJSON(v)
	if err != nil {
		http.Error(w, "could not encode the response", http.StatusInternalServerError)
		return
	}
	writeBody(w, status, body)
}

// encodeJSON is v as JSON plus a newline, as json.Encoder writes it.
func encodeJSON(v any) ([]byte, error) {
	var b bytes.Buffer
	err := json.NewEncoder(&b).Encode(v)
	return b.Bytes(), err
}

// writeBody sets Content-Length so gzipJSON can leave small bodies alone.
func writeBody(w http.ResponseWriter, status int, body []byte) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	w.WriteHeader(status)
	_, _ = w.Write(body)
}
