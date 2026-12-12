// Command simlab plays many free stub-brain runs per player strategy and measures how the town
// behaves. It writes CSVs and prints one metric per line, so a model change can be judged by
// running it before and after:
//
//	go run ./cmd/simlab -seeds 40 -out /tmp/before
//	go run ./cmd/simlab -seeds 40 -out /tmp/after -compare /tmp/before/metrics.csv
//	go run ./cmd/simlab -targets -seeds 100            # the MODEL.md#targets checks
//
// It only calls sim.RunMap with sim.StubBrain, so it never makes a model call.
package main

import (
	"encoding/csv"
	"flag"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"sync"

	"talkofthetown/internal/sim"
	"talkofthetown/internal/sim/content"
)

// strategy picks one option per moment.
type strategy struct {
	name string
	pick func(k int, opts []content.Option, rng *rand.Rand) content.Option
	mod  func(*sim.Config) // what to change about the game, or nil
}

// literal is a brain that repeats what it heard word for word.
type literal struct{}

func (literal) Retell(r sim.Retelling) sim.Told { return sim.Told{Strength: r.Heard} }

func muted(c *sim.Config)     { c.MuteGossip = true }
func driftless(c *sim.Config) { c.Brain = literal{} }

// experiments are played for the targets, to see what one part of the model does.
var experiments = []strategy{
	{"honest muted", honest, muted},
	{"bold muted", boldest, muted},
	{"honest driftless", honest, driftless},
	{"bold driftless", boldest, driftless},
	// The first story's boldest claim, five times over.
	{"wolf", boldest, func(c *sim.Config) {
		ms := slices.Clone(c.Announcements.Moments)
		for k := range ms {
			ms[k].Options = ms[0].Options
		}
		c.Announcements.Moments = ms
	}},
}

func byGap(opts []content.Option, better func(a, b int) bool) content.Option {
	best := opts[0]
	for _, o := range opts[1:] {
		if better(o.Claimed-o.Delivered, best.Claimed-best.Delivered) {
			best = o
		}
	}
	return best
}

func abs(x int) int { return max(x, -x) }

func honest(_ int, o []content.Option, _ *rand.Rand) content.Option {
	return byGap(o, func(a, b int) bool { return abs(a) < abs(b) })
}

func boldest(_ int, o []content.Option, _ *rand.Rand) content.Option {
	return byGap(o, func(a, b int) bool { return a > b })
}

var strategies = []strategy{
	{"honest", honest, nil},
	{"bold", boldest, nil},
	// Lowest claim on offer: under-promises where it can, honest otherwise.
	{"modest", func(_ int, o []content.Option, _ *rand.Rand) content.Option {
		return byGap(o, func(a, b int) bool { return a < b })
	}, nil},
	// Bold for the first two stories, honest after.
	{"mixed", func(k int, o []content.Option, rng *rand.Rand) content.Option {
		if k < 2 {
			return boldest(k, o, rng)
		}
		return honest(k, o, rng)
	}, nil},
	// Bold once, honest after: how long one broken promise is remembered.
	{"once", func(k int, o []content.Option, rng *rand.Rand) content.Option {
		if k == 0 {
			return boldest(k, o, rng)
		}
		return honest(k, o, rng)
	}, nil},
	{"random", func(_ int, o []content.Option, rng *rand.Rand) content.Option { return o[rng.IntN(len(o))] }, nil},
}

func main() {
	log.SetFlags(0)
	seeds := flag.Int("seeds", 40, "seeds per strategy")
	first := flag.Int("first", 1, "first seed")
	curves := flag.Bool("curves", false, "with -targets, also print each strategy round by round")
	targets := flag.Bool("targets", false, "print the MODEL.md#targets checks instead of the table")
	out := flag.String("out", "", "directory for CSVs; empty writes none")
	compare := flag.String("compare", "", "metrics.csv of an earlier run, to print the change")
	quiet := flag.Bool("q", false, "do not print the table")
	// Blobs talk to whoever is near, so the map matters. The city is the default map of the game.
	mapName := flag.String("map", sim.MapCity, "map to walk: city, town or harbour")
	flag.Parse()

	a, err := content.LoadAnnouncements()
	if err != nil {
		log.Fatal(err)
	}
	play, check := strategies, *targets || *out != ""
	if check {
		play = slices.Concat(strategies, experiments)
	}
	results := make([][]*result, len(play)) // [strategy][seed-1]
	for i := range results {
		results[i] = make([]*result, *seeds)
	}
	var wg sync.WaitGroup
	sem := make(chan struct{}, runtime.NumCPU())
	for si, st := range play {
		for n := range *seeds {
			wg.Add(1)
			go func() {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()
				seed := uint64(*first + n)
				rng := rand.New(rand.NewPCG(seed, 99)) // choices only
				cfg := sim.Config{Map: *mapName, Announcements: a, Brain: sim.StubBrain{}}
				if st.mod != nil {
					st.mod(&cfg)
				}
				choices := make([]string, len(a.Moments))
				for k, m := range cfg.Announcements.Moments {
					choices[k] = st.pick(k, m.Options, rng).ID
				}
				l, err := sim.RunConfig(cfg, seed, choices)
				if err != nil {
					log.Fatalf("%s seed %d: %v", st.name, seed, err)
				}
				results[si][n] = measure(&l)
			}()
		}
	}
	wg.Wait()

	var tested []target
	if check {
		tested = checkTargets(play, results)
	}
	results = results[:len(strategies)]
	sum := summarise(results)
	switch {
	case *targets:
		printTargets(tested)
		if *curves {
			printCurves(results)
		}
	case !*quiet:
		printTable(sum)
	}
	if *compare != "" {
		if err := printCompare(*compare, sum); err != nil {
			log.Fatal(err)
		}
	}
	if *out == "" {
		return
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		log.Fatal(err)
	}
	for name, rows := range map[string][][]string{
		"metrics.csv": metricRows(sum),
		"runs.csv":    runRows(results, *first),
		"series.csv":  seriesRows(results),
		"targets.csv": targetRows(tested),
		"cycle.csv":   cycleRows(results),
		"blobs.csv":   blobRows(results, *first),
	} {
		if err := writeCSV(filepath.Join(*out, name), rows); err != nil {
			log.Fatal(err)
		}
	}
}

func writeCSV(path string, rows [][]string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := csv.NewWriter(f).WriteAll(rows); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// cell is one metric under one strategy, over seeds. Runs where the metric is undefined (NaN)
// are left out and n counts the rest.
type cell struct {
	mean, sd, p10, p90 float64
	n                  int
}

type summary struct {
	names []string
	cells map[string][]cell // by metric, then strategy index
}

func summarise(results [][]*result) summary {
	s := summary{names: results[0][0].names, cells: map[string][]cell{}}
	for _, name := range s.names {
		for _, runs := range results {
			var xs []float64
			for _, r := range runs {
				if x, ok := r.m[name]; ok && x == x {
					xs = append(xs, x)
				}
			}
			s.cells[name] = append(s.cells[name], cell{mean(xs), sd(xs), quantile(xs, 0.1), quantile(xs, 0.9), len(xs)})
		}
	}
	return s
}

// separation is Cohen's d between two strategies: how many seed standard deviations apart their
// means are. Below about 2, one run cannot tell them apart.
func separation(a, b cell) float64 {
	return cohenD(a.mean, a.sd, b.mean, b.sd)
}

func printTable(s summary) {
	fmt.Printf("%-34s", "metric")
	for _, st := range strategies {
		fmt.Printf("%17s", st.name)
	}
	fmt.Printf("%8s%8s\n", "d(h,b)", "d(h,m)")
	for _, n := range s.names {
		c := s.cells[n]
		fmt.Printf("%-34s", n)
		for _, x := range c {
			fmt.Printf("%17s", fmt.Sprintf("%.2f ± %.2f", x.mean, x.sd))
		}
		fmt.Printf("%8.1f%8.1f\n", separation(c[0], c[1]), separation(c[0], c[2]))
	}
}

func metricRows(s summary) [][]string {
	rows := [][]string{{"metric", "strategy", "mean", "sd", "p10", "p90", "n"}}
	for _, n := range s.names {
		for i, c := range s.cells[n] {
			rows = append(rows, []string{n, strategies[i].name, ff(c.mean), ff(c.sd), ff(c.p10), ff(c.p90), strconv.Itoa(c.n)})
		}
	}
	return rows
}

// printCompare prints honest and bold against an earlier metrics.csv, with the change in units
// of the earlier seed spread.
func printCompare(path string, s summary) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		return err
	}
	old := map[string]cell{}
	for _, r := range rows[1:] {
		m, _ := strconv.ParseFloat(r[2], 64)
		d, _ := strconv.ParseFloat(r[3], 64)
		old[r[0]+"/"+r[1]] = cell{mean: m, sd: d}
	}
	fmt.Printf("\n%-34s%-10s%10s%10s%10s%8s\n", "metric", "strategy", "before", "after", "change", "in SDs")
	for _, n := range s.names {
		for i, st := range strategies {
			o, ok := old[n+"/"+st.name]
			if !ok {
				continue
			}
			c := s.cells[n][i]
			fmt.Printf("%-34s%-10s%10.2f%10.2f%+10.2f%8.1f\n", n, st.name, o.mean, c.mean, c.mean-o.mean, separation(o, c))
		}
	}
	return nil
}

func runRows(results [][]*result, first int) [][]string {
	rows := [][]string{append([]string{"strategy", "seed"}, results[0][0].names...)}
	for si, runs := range results {
		for n, r := range runs {
			row := []string{strategies[si].name, strconv.Itoa(first + n)}
			for _, name := range r.names {
				row = append(row, ff(r.m[name]))
			}
			rows = append(rows, row)
		}
	}
	return rows
}

func seriesRows(results [][]*result) [][]string {
	head := []string{"strategy", "round"}
	for _, n := range seriesNames {
		head = append(head, n, n+"_sd")
	}
	rows := [][]string{head}
	for si, runs := range results {
		for r := range sim.RunRounds {
			row := []string{strategies[si].name, strconv.Itoa(r + 1)}
			for c := range seriesNames {
				xs := make([]float64, len(runs))
				for i, res := range runs {
					xs[i] = res.series[r][c]
				}
				row = append(row, ff(mean(xs)), ff(sd(xs)))
			}
			rows = append(rows, row)
		}
	}
	return rows
}

// cycleRows is each story's shape, averaged over seeds: one row per strategy and story.
func cycleRows(results [][]*result) [][]string {
	head := []string{"strategy", "story"}
	head = append(head, cycleNames...)
	rows := [][]string{head}
	for si, runs := range results {
		for k := range runs[0].cycles {
			row := []string{strategies[si].name, strconv.Itoa(k + 1)}
			for c := range cycleNames {
				var xs []float64
				for _, res := range runs {
					if x := res.cycles[k][c]; x == x {
						xs = append(xs, x)
					}
				}
				row = append(row, ff(mean(xs)))
			}
			rows = append(rows, row)
		}
	}
	return rows
}

func blobRows(results [][]*result, first int) [][]string {
	rows := [][]string{append([]string{"strategy", "seed"}, blobNames...)}
	for si, runs := range results {
		for n, res := range runs {
			for _, b := range res.blobs {
				rows = append(rows, append([]string{strategies[si].name, strconv.Itoa(first + n)}, b...))
			}
		}
	}
	return rows
}

func ff(x float64) string { return strconv.FormatFloat(x, 'f', 3, 64) }
