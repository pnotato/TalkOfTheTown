package server

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"talkofthetown/internal/sim"
)

const (
	fullRunBody = `{"seed":7,"choices":["m0-honest","m1-bold","m2-honest","m3-bold","m4-upbeat"]}`
	fullRunStem = "seed-7_m0-honest_m1-bold_m2-honest_m3-bold_m4-upbeat"
	fullRunFile = fullRunStem + "_ai.json" // only runs a model wrote are saved
)

// newWithRuns is a server whose blobs speak with a model (a fake one), saving runs to dir.
func newWithRuns(dir string) http.Handler {
	return New(Config{MaxRounds: DefaultMaxRounds, MaxBlobs: DefaultMaxBlobs, RunsDir: dir}, sim.StubBrain{},
		func() sim.Voice { return &recordVoice{} }, nil)
}

// names lists dir's entries; a missing dir has none.
func names(t *testing.T, dir string) []string {
	t.Helper()
	es, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range es {
		out = append(out, e.Name())
	}
	return out
}

// captureLog sends the standard logger to a buffer for the rest of the test.
func captureLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	return &buf
}

func TestRunWritesFullRun(t *testing.T) {
	logs := captureLog(t)
	dir := filepath.Join(t.TempDir(), "runs", "scratch") // the server creates it
	rec := postRun(newWithRuns(dir), fullRunBody)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body)
	}
	if got := names(t, dir); !slices.Equal(got, []string{fullRunFile}) {
		t.Fatalf("files %v, want [%s]", got, fullRunFile)
	}
	got, err := os.ReadFile(filepath.Join(dir, fullRunFile))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, rec.Body.Bytes()) {
		t.Fatal("file bytes differ from the response body")
	}
	if !strings.Contains(logs.String(), fullRunFile) {
		t.Fatalf("log %q does not name the file", logs)
	}
	// The same run again replaces the file and leaves no temp file behind.
	postRun(newWithRuns(dir), fullRunBody)
	if got := names(t, dir); !slices.Equal(got, []string{fullRunFile}) {
		t.Fatalf("after a second run: files %v, want [%s]", got, fullRunFile)
	}
}

// wroteVoice is a model-backed voice that knows whether its model wrote anything.
type wroteVoice struct {
	recordVoice
	wrote bool
}

func (v *wroteVoice) Wrote() bool { return v.wrote }

// Only runs a model wrote are saved: a precomputed run replays the same from its seed, free.
func TestRunFilePerVoice(t *testing.T) {
	aiFile := fullRunFile
	model := func() sim.Voice { return &recordVoice{} }
	for _, tt := range []struct {
		name     string
		newVoice func() sim.Voice
		voice    string
		want     string
	}{
		{"stub server, absent", nil, ``, ""},
		{"stub server, precomputed", nil, `,"voice":"precomputed"`, ""},
		{"model server, absent", model, ``, aiFile},
		{"model server, ai", model, `,"voice":"ai"`, aiFile},
		{"model server, precomputed", model, `,"voice":"precomputed"`, ""},
		{"model wrote some lines", func() sim.Voice { return &wroteVoice{wrote: true} }, `,"voice":"ai"`, aiFile},
		{"model wrote nothing", func() sim.Voice { return &wroteVoice{} }, `,"voice":"ai"`, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			captureLog(t)
			dir := t.TempDir()
			h := New(Config{MaxRounds: DefaultMaxRounds, MaxBlobs: DefaultMaxBlobs, RunsDir: dir}, sim.StubBrain{}, tt.newVoice, nil)
			rec := postRun(h, strings.TrimSuffix(fullRunBody, "}")+tt.voice+"}")
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d: %s", rec.Code, rec.Body)
			}
			var want []string
			if tt.want != "" {
				want = []string{tt.want}
			}
			if got := names(t, dir); !slices.Equal(got, want) {
				t.Fatalf("files %v, want %v", got, want)
			}
		})
	}
}

func TestRunPartialWritesNothing(t *testing.T) {
	dir := t.TempDir()
	for _, body := range []string{`{"seed":7,"choices":[]}`, `{"seed":7,"choices":["m0-honest","m1-bold"]}`} {
		if rec := postRun(newWithRuns(dir), body); rec.Code != http.StatusOK {
			t.Fatalf("%s: status = %d: %s", body, rec.Code, rec.Body)
		}
	}
	if got := names(t, dir); len(got) != 0 {
		t.Fatalf("partial runs wrote %v", got)
	}
}

func TestRunWithoutRunsDirWritesNothing(t *testing.T) {
	cwd := t.TempDir()
	t.Chdir(cwd)
	if rec := postRun(newTest(), fullRunBody); rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body)
	}
	if got := names(t, cwd); len(got) != 0 {
		t.Fatalf("wrote %v with no RunsDir", got)
	}
}

func TestRunUnwritableDirStillAnswers(t *testing.T) {
	logs := captureLog(t)
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	rec := postRun(newWithRuns(filepath.Join(file, "runs")), fullRunBody) // a dir under a file
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body)
	}
	if want := postRun(newWithRuns(""), fullRunBody); !bytes.Equal(rec.Body.Bytes(), want.Body.Bytes()) {
		t.Fatal("body differs from a server that writes nothing")
	}
	if !strings.Contains(logs.String(), "not written") {
		t.Fatalf("log %q, want the write error", logs)
	}
}

func TestRunFileName(t *testing.T) {
	moments := func(ids ...string) []sim.MomentLog {
		var ms []sim.MomentLog
		for _, id := range ids {
			ms = append(ms, sim.MomentLog{OptionID: id})
		}
		return ms
	}
	tests := []struct {
		name string
		log  sim.RunLog
		ai   bool
		want string
	}{
		{"full run", sim.RunLog{Seed: 7, Moments: moments("m0-honest", "m1-bold")}, false, "seed-7_m0-honest_m1-bold.json"},
		{"full run, AI", sim.RunLog{Seed: 7, Moments: moments("m0-honest", "m1-bold")}, true, "seed-7_m0-honest_m1-bold_ai.json"},
		{"no moments", sim.RunLog{Seed: 3}, false, "seed-3.json"},
		{"path parts", sim.RunLog{Seed: 1, Moments: moments("../../etc/passwd")}, false, "seed-1_------etc-passwd.json"},
		{"separators and spaces", sim.RunLog{Seed: 1, Moments: moments("a b_c.d")}, false, "seed-1_a-b-c-d.json"},
		{"non-ASCII", sim.RunLog{Seed: 1, Moments: moments("café")}, false, "seed-1_caf-.json"},
		{"largest seed", sim.RunLog{Seed: sim.MaxSeed}, false, "seed-9007199254740991.json"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := runFileName(tt.log, "", "", tt.ai); got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRunFileNameMap(t *testing.T) {
	l := sim.RunLog{Seed: 2, Moments: []sim.MomentLog{{OptionID: "m0-bold"}}}
	if got, want := runFileName(l, sim.MapTown, "", true), "seed-2_m0-bold_map-town_ai.json"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if got, want := runFileName(l, sim.MapCity, "", false), "seed-2_m0-bold.json"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

// The preset the player picked (how loud the news is) is kept in the name, after the map.
func TestRunFileNameTone(t *testing.T) {
	l := sim.RunLog{Seed: 2, Moments: []sim.MomentLog{{OptionID: "m0-bold"}}}
	if got, want := runFileName(l, sim.MapTown, "hyped", true), "seed-2_m0-bold_map-town_tone-hyped_ai.json"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if got, want := runFileName(l, sim.MapCity, "honest", false), "seed-2_m0-bold_tone-honest.json"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

// A run posted with a tone is saved, and listed, with it; one posted with a tone the setup
// doesn't offer is refused.
func TestRunTone(t *testing.T) {
	captureLog(t)
	dir := t.TempDir()
	h := newWithRuns(dir)
	if rec := postRun(h, strings.TrimSuffix(fullRunBody, "}")+`,"tone":"upbeat"}`); rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body)
	}
	want := fullRunStem + "_tone-upbeat_ai.json"
	if got := names(t, dir); !slices.Equal(got, []string{want}) {
		t.Fatalf("files %v, want [%s]", got, want)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/runs", nil))
	var list []SavedRun
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil || len(list) != 1 || list[0].Tone != "upbeat" {
		t.Fatalf("list = %s (%v)", rec.Body, err)
	}
	if rec := postRun(h, strings.TrimSuffix(fullRunBody, "}")+`,"tone":"loud"}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("unknown tone: status = %d, want 400", rec.Code)
	}
}

func TestParseRunFileName(t *testing.T) {
	tests := []struct {
		name string
		want SavedRun
		ok   bool
	}{
		{"seed-2_m0-bold_m1-honest.json", SavedRun{Seed: 2, Choices: []string{"m0-bold", "m1-honest"}, Map: "city"}, true},
		{"seed-2_m0-bold_map-town_ai.json", SavedRun{Seed: 2, Choices: []string{"m0-bold"}, Map: "town", AI: true}, true},
		{"seed-2_m0-bold_map-town_tone-hyped_ai.json", SavedRun{Seed: 2, Choices: []string{"m0-bold"}, Map: "town", Tone: "hyped", AI: true}, true},
		{"seed-2_m0-honest_tone-honest.json", SavedRun{Seed: 2, Choices: []string{"m0-honest"}, Map: "city", Tone: "honest"}, true},
		{"seed-3.json", SavedRun{Seed: 3, Choices: []string{}, Map: "city"}, true},
		{".run-123.tmp", SavedRun{}, false},
		{"notes.json", SavedRun{}, false},
		{"seed-x.json", SavedRun{}, false},
		{"../seed-1.json", SavedRun{}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := parseRunFileName(tt.name)
			if ok != tt.ok {
				t.Fatalf("ok = %v, want %v", ok, tt.ok)
			}
			if !ok {
				return
			}
			tt.want.Name = tt.name
			if got.Seed != tt.want.Seed || got.Map != tt.want.Map || got.Tone != tt.want.Tone || got.AI != tt.want.AI || !slices.Equal(got.Choices, tt.want.Choices) {
				t.Fatalf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestSavedRunsRoundTrip(t *testing.T) {
	captureLog(t)
	dir := t.TempDir()
	h := newWithRuns(dir)
	if rec := postRun(h, fullRunBody); rec.Code != http.StatusOK {
		t.Fatalf("run: %d %s", rec.Code, rec.Body)
	}
	os.WriteFile(filepath.Join(dir, "README.txt"), []byte("hi"), 0o644)
	// A precomputed run saved before only AI runs were kept isn't listed.
	os.WriteFile(filepath.Join(dir, fullRunStem+".json"), []byte("{}"), 0o644)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/runs", nil))
	var list []SavedRun
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil || len(list) != 1 || list[0].Name != fullRunFile || list[0].Seed != 7 {
		t.Fatalf("list = %s (%v)", rec.Body, err)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/runs/"+fullRunFile, nil))
	want, _ := os.ReadFile(filepath.Join(dir, fullRunFile))
	if rec.Code != http.StatusOK || !bytes.Equal(rec.Body.Bytes(), want) {
		t.Fatalf("get: %d, %d bytes, want %d", rec.Code, rec.Body.Len(), len(want))
	}

	for _, bad := range []string{"README.txt", "missing.json", "..%2Fx.json"} {
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/runs/"+bad, nil))
		if rec.Code != http.StatusNotFound {
			t.Errorf("%s: status %d, want 404", bad, rec.Code)
		}
	}
}

func TestSavedRunsWithoutDir(t *testing.T) {
	h := newWithRuns("")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/runs", nil))
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != "[]" {
		t.Fatalf("got %d %s", rec.Code, rec.Body)
	}
}
