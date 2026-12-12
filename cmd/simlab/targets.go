package main

import (
	"fmt"
	"math"
	"slices"

	"talkofthetown/internal/sim"
)

// The targets check a run against how real towns react to news. MODEL.md#targets says where each
// range comes from. A "cycle" is one story's 10 rounds, counted from 0; "acts" are talks and posts.

// raw is what the targets need from one run.
type raw struct {
	acts, interest, perception [sim.RunRounds]float64
	startInterest              float64
	faces                      [sim.RunRounds][]float64 // percent showing each emotion, as dominant
	talks, posts               float64
	postsBy                    []float64 // per blob
	audiences                  []float64 // readers per post
	readersPct                 []float64 // per cycle, percent of blobs that read a post
	drifts                     []float64 // per retelling, claim told minus claim the teller held
	hearingsDown, hearings     float64
	sourDP                     []float64 // what each hearing from a teller below 40 did to perception
	nearAgeTalks, homeTalks    float64
	end                        []float64 // final perception per blob
	versionSD, letDown         []float64 // per story, at the ship
}

func rawOf(l *sim.RunLog) *raw {
	blobs := l.Town.Blobs
	n := len(blobs)
	t := &raw{postsBy: make([]float64, n), startInterest: startInterest(l), end: l.Rounds[len(l.Rounds)-1].Perception}
	for _, m := range l.Moments {
		heard, sources, read := make([]float64, n), make([]map[int]bool, n), make([]bool, n)
		for i := range sources {
			sources[i] = map[int]bool{}
		}
		for _, i := range m.Reached {
			heard[i], sources[i][sim.CompanyID] = float64(m.Claimed), true
		}
		for r := m.Round; r < m.Round+sim.MomentEvery; r++ {
			rd := l.Rounds[r]
			t.interest[r], t.perception[r], t.faces[r] = rd.AvgInterest, rd.AvgPerception, dominant(rd.Emotions)
			if r == m.ShippedRound {
				var versions []float64
				down := 0.0
				for i := range sources {
					if len(sources[i]) > 0 {
						versions = append(versions, heard[i]-float64(m.Claimed))
						down += b2f(heard[i] > float64(m.Delivered)+sim.BrokenThreshold)
					}
					heard[i], sources[i] = 0, map[int]bool{}
				}
				t.versionSD, t.letDown = append(t.versionSD, sd(versions)), append(t.letDown, pct(down, float64(n)))
				for _, i := range m.Tried {
					heard[i], sources[i][sim.CompanyID] = float64(m.Delivered), true
				}
			}
			for _, e := range rd.Events {
				listeners, teller := e.To, e.From
				if e.Scroll {
					listeners, teller = []int{e.From}, e.To[0]
				} else {
					t.acts[r]++
					t.drifts = append(t.drifts, e.Claim-heard[teller])
				}
				switch {
				case e.Post:
					t.posts++
					t.postsBy[e.From]++
					t.audiences = append(t.audiences, float64(len(e.To)))
				case !e.Scroll:
					t.talks++
					gap := blobs[e.From].Age - blobs[e.To[0]].Age
					t.nearAgeTalks += b2f(abs(gap) <= sim.NearAge)
					t.homeTalks += b2f(blobs[e.From].HomeID == blobs[e.To[0]].HomeID)
				}
				opinion := float64(blobs[teller].Perception)
				if r > 0 {
					opinion = l.Rounds[r-1].Perception[teller]
				}
				for j, b := range listeners {
					read[b] = read[b] || e.Post || e.Scroll
					t.hearings++
					t.hearingsDown += b2f(e.DP[j] < 0)
					if opinion < 40 {
						t.sourDP = append(t.sourDP, e.DP[j])
					}
					// MODEL.md#influence: what the listener now believes was claimed.
					k := float64(len(sources[b]))
					heard[b] = (heard[b]*k + e.Claim) / (k + 1)
					sources[b][teller] = true
				}
			}
		}
		c := 0.0
		for _, x := range read {
			c += b2f(x)
		}
		t.readersPct = append(t.readersPct, pct(c, float64(n)))
	}
	return t
}

// target is one check: value must be in lo..hi.
type target struct {
	id, what      string
	value, lo, hi float64
}

func (t target) ok() bool { return t.value >= t.lo && t.value <= t.hi }

func printTargets(ts []target) {
	missed := 0
	design := false
	for _, t := range ts {
		if !design && t.id == "T6b" {
			design = true
			fmt.Println("design goals (no data behind these):")
		}
		verdict := "PASS"
		if !t.ok() {
			verdict, missed = "MISS", missed+1
		}
		fmt.Printf("%-4s %-62s %8.2f   %-16s %s\n", t.id, t.what, t.value, rangeText(t.lo, t.hi), verdict)
	}
	fmt.Printf("%d missed\n", missed)
}

func rangeText(lo, hi float64) string {
	switch {
	case math.IsInf(hi, 1) && math.IsInf(lo, -1):
		return "any"
	case math.IsInf(hi, 1):
		return fmt.Sprintf(">= %g", lo)
	case math.IsInf(lo, -1):
		return fmt.Sprintf("<= %g", hi)
	}
	return fmt.Sprintf("%g to %g", lo, hi)
}

func targetRows(ts []target) [][]string {
	rows := [][]string{{"target", "what", "value", "low", "high", "pass"}}
	for _, t := range ts {
		rows = append(rows, []string{t.id, t.what, ff(t.value), ff(t.lo), ff(t.hi), fmt.Sprint(t.ok())})
	}
	return rows
}

// over is f averaged over runs.
func over(runs []*result, f func(*raw) float64) float64 {
	xs := make([]float64, len(runs))
	for i, r := range runs {
		xs[i] = f(r.raw)
	}
	return mean(xs)
}

// byRound is a per-round series averaged over runs.
func byRound(runs []*result, f func(*raw) [sim.RunRounds]float64) []float64 {
	out := make([]float64, sim.RunRounds)
	for _, r := range runs {
		for i, x := range f(r.raw) {
			out[i] += x / float64(len(runs))
		}
	}
	return out
}

// cycleMean is a 50-round series averaged over its five cycles.
func cycleMean(xs []float64) []float64 {
	out := make([]float64, sim.MomentEvery)
	for i, x := range xs {
		out[i%sim.MomentEvery] += x * sim.MomentEvery / sim.RunRounds
	}
	return out
}

// halfLife is how many rounds after its peak c first falls to half of it, between rounds by
// straight line, looking only before the ship; +Inf if it never does.
func halfLife(c []float64) float64 {
	pk := argmax(c[:sim.ShipAfter])
	for i := pk + 1; i < sim.ShipAfter; i++ {
		if half := c[pk] / 2; c[i] <= half {
			return float64(i-1-pk) + (c[i-1]-half)/(c[i-1]-c[i])
		}
	}
	return math.Inf(1)
}

// earlyShare is the percent of a cycle's acts in rounds 0–4 had it not shipped: the last two
// rounds carry on fading at the rate of rounds 4–7.
func earlyShare(c []float64) float64 {
	fade := math.Cbrt(c[7] / c[4])
	total := sum(c[:sim.ShipAfter]) + c[7]*fade + c[7]*fade*fade
	return pct(sum(c[:5]), total)
}

// fadeHalfLife fits xs[i] = a × 2^(-i/h) and returns h.
func fadeHalfLife(xs []float64) float64 {
	var is, ys []float64
	for i, x := range xs {
		if x > 0 {
			is, ys = append(is, float64(i)), append(ys, math.Log2(x))
		}
	}
	return -1 / (corr(is, ys) * sd(ys) / sd(is))
}

// longestAbove is the longest run of rounds in which some feeling other than calm shows on more
// than limit percent of faces.
func longestAbove(faces [][]float64, limit float64) float64 {
	best, cur, last := 0, 0, 0
	for _, f := range faces {
		j := argmax(f[1:]) + 1
		if f[j] <= limit {
			cur = 0
			continue
		}
		if j != last {
			cur = 0
		}
		cur, last = cur+1, j
		best = max(best, cur)
	}
	return float64(best)
}

func checkTargets(play []strategy, results [][]*result) []target {
	inf := math.Inf(1)
	runs := map[string][]*result{}
	for i, st := range play {
		runs[st.name] = results[i]
	}
	acts, interest, perception, faces := map[string][]float64{}, map[string][]float64{}, map[string][]float64{}, map[string][][]float64{}
	for name, rs := range runs {
		acts[name] = byRound(rs, func(t *raw) [sim.RunRounds]float64 { return t.acts })
		interest[name] = byRound(rs, func(t *raw) [sim.RunRounds]float64 { return t.interest })
		perception[name] = byRound(rs, func(t *raw) [sim.RunRounds]float64 { return t.perception })
		for r := range sim.RunRounds {
			f := make([]float64, len(rs[0].raw.faces[r]))
			for _, run := range rs {
				for j, x := range run.raw.faces[r] {
					f[j] += x / float64(len(rs))
				}
			}
			faces[name] = append(faces[name], f)
		}
	}
	end := func(name string) float64 { return perception[name][sim.RunRounds-1] }
	const anger = 6 // column of dominant

	var ts []target
	add := func(id, what string, value, lo, hi float64) { ts = append(ts, target{id, what, value, lo, hi}) }
	both := func(id, what string, lo, hi float64, f func(name string) float64) {
		for _, name := range []string{"honest", "bold"} {
			add(id, what+" ("+name+")", f(name), lo, hi)
		}
	}

	both("T1", "cycle round when talk peaks", 0, 2, func(s string) float64 { return float64(argmax(cycleMean(acts[s])[:sim.ShipAfter])) })
	both("T2", "rounds for talk to halve after its peak", 2, 4, func(s string) float64 { return halfLife(cycleMean(acts[s])) })
	both("T3", "talk just before the ship, % of the peak", 12, 40, func(s string) float64 {
		c := cycleMean(acts[s])
		return pct(c[7], slices.Max(c[:sim.ShipAfter]))
	})
	both("T4", "% of a story's talk in its first five rounds, ship left out", 60, 75, func(s string) float64 { return earlyShare(cycleMean(acts[s])) })
	both("T5", "ship peak / announcement peak", 0.3, 1.6, func(s string) float64 {
		c := cycleMean(acts[s])
		return slices.Max(c[sim.ShipAfter:]) / slices.Max(c[:sim.ShipAfter])
	})
	// Each story is judged on its own, and the worst of the five is what counts.
	worst := func(xs []float64, f func(c []float64) float64) float64 {
		w := math.Inf(-1)
		for c := range slices.Chunk(xs, sim.MomentEvery) {
			w = max(w, f(c))
		}
		return w
	}
	both("T6a", "talk just before the next story, % of the peak, worst story", -inf, 60, func(s string) float64 {
		return worst(acts[s], func(c []float64) float64 { return pct(c[sim.MomentEvery-1], slices.Max(c[:sim.ShipAfter])) })
	})
	both("T6a", "talk in the busiest story over the first, % more", -inf, 25, func(s string) float64 {
		return pct(worst(acts[s], sum), sum(acts[s][:sim.MomentEvery])) - 100
	})
	bh := func(m map[string][]float64, from, to int) float64 {
		b, h := cycleMean(m["bold"]), cycleMean(m["honest"])
		return sum(b[from:to]) / sum(h[from:to])
	}
	add("T7", "bold / honest acts, cycle rounds 0-3", bh(acts, 0, 4), 1.02, inf)
	add("T7", "bold / honest interest, cycle rounds 0-3", bh(interest, 0, 4), 1.02, inf)
	add("T7", "bold / honest acts, cycle rounds 6-7", bh(acts, 6, 8), 0.8, 1.2)
	both("T8", "% of posts by the top 25 blobs", 75, 97, func(s string) float64 {
		return over(runs[s], func(t *raw) float64 { return topShare(t.postsBy, 0.25) })
	})
	both("T8", "posts in a run by the median blob", 0, 2, func(s string) float64 {
		return over(runs[s], func(t *raw) float64 { return quantile(t.postsBy, 0.5) })
	})
	var aud []float64
	for _, name := range []string{"honest", "bold"} {
		for _, r := range runs[name] {
			aud = append(aud, r.raw.audiences...)
		}
	}
	add("T9", "readers of the median post", quantile(aud, 0.5), 2, 4)
	add("T9", "readers of the 95th percentile post", quantile(aud, 0.95), 20, 40)
	both("T10", "talks, % of talks and posts", 70, 90, func(s string) float64 {
		return over(runs[s], func(t *raw) float64 { return pct(t.talks, t.talks+t.posts) })
	})
	both("T10", "% of blobs that read a post in a story", 35, 65, func(s string) float64 {
		return over(runs[s], func(t *raw) float64 { return mean(t.readersPct) })
	})
	both("T11", "mean change to the claim per retelling, points", -2, 2, func(s string) float64 {
		return over(runs[s], func(t *raw) float64 { return mean(t.drifts) })
	})
	share := func(xs []float64, f func(float64) bool) float64 {
		c := 0.0
		for _, x := range xs {
			c += b2f(f(x))
		}
		return pct(c, float64(len(xs)))
	}
	both("T11", "% of retellings that shrink the claim", 25, 75, func(s string) float64 {
		return over(runs[s], func(t *raw) float64 { return share(t.drifts, func(x float64) bool { return x < 0 }) })
	})
	add("T12", "first broken promise, perception rounds 7 to 9", perception["bold"][9]-perception["bold"][7], -15, -5)
	gap := make([]float64, 0, sim.RunRounds)
	for r := 9; r < sim.RunRounds; r++ {
		gap = append(gap, perception["honest"][r]-perception["once"][r])
	}
	add("T12", "half-life of one broken promise, rounds", fadeHalfLife(gap), 25, 40)
	both("T13", "spread (SD) of final perception", 10, inf, func(s string) float64 { return over(runs[s], func(t *raw) float64 { return sd(t.end) }) })
	// 62 and 38 ± 6 are the milder favourable and unfavourable answers in MODEL.md#starting-scores.
	both("T13", "blobs ending favourable (56 or more)", 1, inf, func(s string) float64 {
		return over(runs[s], func(t *raw) float64 { return share(t.end, func(x float64) bool { return x >= 56 }) })
	})
	both("T13", "blobs ending unfavourable (44 or less)", 1, inf, func(s string) float64 {
		return over(runs[s], func(t *raw) float64 { return share(t.end, func(x float64) bool { return x <= 44 }) })
	})
	both("T14", "mean perception change when the teller is below 40", -inf, -0.01, func(s string) float64 {
		return over(runs[s], func(t *raw) float64 { return mean(t.sourDP) })
	})
	both("T14", "% of hearings that lower perception", 20, 60, func(s string) float64 {
		return over(runs[s], func(t *raw) float64 { return pct(t.hearingsDown, t.hearings) })
	})
	red := func(name string, lo, hi int) []float64 {
		var xs []float64
		for r := lo; r <= hi; r++ {
			xs = append(xs, faces[name][r][anger])
		}
		return xs
	}
	add("T15", "bold: % showing red, mean of rounds 9-14", mean(red("bold", 9, 14)), 15, 30)
	add("T15", "honest: most % showing red in any round", slices.Max(red("honest", 0, 49)), 0, 5)
	both("T15", "longest streak of one feeling on over 70% of faces, rounds", 0, 2, func(s string) float64 { return longestAbove(faces[s], 70) })
	both("T15", "% showing calm just before the ship", 40, 85, func(s string) float64 {
		var xs []float64
		for k := sim.ShipAfter - 1; k < sim.RunRounds; k += sim.MomentEvery {
			xs = append(xs, faces[s][k][0])
		}
		return mean(xs)
	})
	wins := 0.0
	for i, h := range runs["honest"] {
		wins += b2f(h.raw.perception[sim.RunRounds-1] > runs["bold"][i].raw.perception[sim.RunRounds-1])
	}
	add("T16", "final perception, honest minus bold", end("honest")-end("bold"), 10, inf)
	add("T16", "final perception, modest minus bold", end("modest")-end("bold"), 10, inf)
	add("T16", "% of seeds where honest ends above bold", pct(wins, float64(len(runs["honest"]))), 95, inf)
	add("X1", "% of talks between blobs within 10 years (honest)", over(runs["honest"], func(t *raw) float64 { return pct(t.nearAgeTalks, t.talks) }), 40, 60)
	add("X2", "% of talks between housemates (honest)", over(runs["honest"], func(t *raw) float64 { return pct(t.homeTalks, t.talks) }), 12, 32)

	// Design goals: what makes a good game. No data sets these. MODEL.md#design-goals
	start := over(runs["honest"], func(t *raw) float64 { return t.startInterest })
	endI := func(name string) float64 { return interest[name][sim.RunRounds-1] }
	both("T6b", "extra interest left at a story's end, % of its peak, worst story", -inf, 85, func(s string) float64 {
		return worst(interest[s], func(c []float64) float64 { return pct(c[sim.MomentEvery-1]-start, slices.Max(c)-start) })
	})
	both("T6b", "highest town interest in any round", -inf, 75, func(s string) float64 { return slices.Max(interest[s]) })
	both("T6b", "interest, end of the last story minus end of the first", 0.01, inf, func(s string) float64 {
		return endI(s) - interest[s][sim.MomentEvery-1]
	})
	add("G1", "interest, honest end minus start", endI("honest")-start, 10, inf)
	add("G2", "interest over the first two stories, bold minus honest", mean(interest["bold"][:2*sim.MomentEvery])-mean(interest["honest"][:2*sim.MomentEvery]), 2, inf)
	add("G2", "run-mean interest, bold minus honest", mean(interest["bold"])-mean(interest["honest"]), 2, inf)
	add("G2", "final interest, bold minus honest", endI("bold")-endI("honest"), -6, 6)
	add("G3", "final perception, honest", end("honest"), 56, 65)
	add("G3", "final perception, modest minus honest", end("modest")-end("honest"), 0, inf)
	add("G3", "final perception, honest minus bold", end("honest")-end("bold"), 15, inf)
	// Word of mouth. MODEL.md#design-goals
	gossip := func(s string) float64 { return end(s) - end(s+" muted") }
	add("F1a", "most that gossip does to final perception, points", max(-gossip("bold"), gossip("honest")), 8, inf)
	add("F1a", "what gossip does to final perception (bold)", gossip("bold"), -inf, 0)
	add("F1a", "what gossip does to final perception (honest)", gossip("honest"), 0, inf)
	both("F1b", "spread (SD) of what blobs heard, minus the claim, at the ship", 8, inf, func(s string) float64 {
		return over(runs[s], func(t *raw) float64 { return mean(t.versionSD) })
	})
	talk := func(k int) float64 { return sum(acts["wolf"][k*sim.MomentEvery : (k+1)*sim.MomentEvery]) }
	add("F2", "the same bold claim five times: talk in story 5, % of story 1", pct(talk(4), talk(0)), -inf, 100)
	add("F3", "fans (56 or more) at the end (bold)", over(runs["bold"], func(t *raw) float64 { return share(t.end, func(x float64) bool { return x >= 56 }) }), 5, inf)
	boldRed := red("bold", 0, sim.RunRounds-1)
	drop, later := 0.0, 0.0
	for k := sim.MomentEvery; k < sim.RunRounds; k += sim.MomentEvery {
		drop = max(drop, 100-pct(boldRed[k], boldRed[k-1]))
		later = max(later, slices.Max(boldRed[k:k+sim.MomentEvery]))
	}
	rise := 0.0 // after the peak, up to the second ship
	second := sim.MomentEvery + sim.ShipAfter
	for r := argmax(boldRed[:second]) + 1; r < second; r++ {
		rise = max(rise, boldRed[r]-boldRed[r-1])
	}
	add("F4", "red lost as the next story breaks, %, worst story (bold)", drop, -inf, 35)
	add("F4", "most % showing red, first story (bold)", slices.Max(boldRed[:sim.MomentEvery]), 20, 45)
	add("F4", "most % showing red, any later round (bold)", later, -inf, 60)
	add("F4", "biggest rise in red after the first peak, points (bold)", rise, -inf, 1)
	coloured := make([]float64, sim.RunRounds)
	for r := range coloured {
		coloured[r] = 100 - faces["honest"][r][0]
	}
	fewest, most, late := inf, -inf, inf
	for c := range slices.Chunk(coloured, sim.MomentEvery) {
		fewest, most, late = min(fewest, slices.Min(c[:3])), max(most, slices.Max(c[:3])), min(late, c[sim.ShipAfter-1])
	}
	add("F5", "fewest blobs not calm, story rounds 0-2, worst story (honest)", fewest, 25, inf)
	add("F5", "most blobs not calm, story rounds 0-2, worst story (honest)", most, -inf, 60)
	add("F5", "blobs not calm at story round 7, worst story (honest)", late, 15, inf)
	happy := 0.0
	for k := sim.ShipAfter; k < sim.RunRounds; k += sim.MomentEvery {
		f := faces["honest"][k]
		happy += b2f(argmax(f[1:]) <= 1) // joy or trust
	}
	add("F5", "ships after which joy or trust is the top feeling, of 5 (honest)", happy, 5, 5)
	// Who is let down, with and without drift: blobs that expected over 15 more than shipped.
	for _, name := range []string{"honest", "honest driftless", "bold", "bold driftless"} {
		add("X3", "blobs expecting over 15 more than ships, % ("+name+")", over(runs[name], func(t *raw) float64 { return mean(t.letDown) }), -inf, inf)
		add("X3", "final perception ("+name+")", end(name), -inf, inf)
		add("X3", "spread (SD) of final perception ("+name+")", over(runs[name], func(t *raw) float64 { return sd(t.end) }), -inf, inf)
	}
	for _, name := range []string{"once", "mixed"} {
		add("G3", "final perception, honest minus "+name, end("honest")-end(name), 0.01, inf)
		add("G3", "final perception, "+name+" minus bold", end(name)-end("bold"), 0.01, inf)
	}
	return ts
}

// printCurves prints the series a person tuning the model looks at.
func printCurves(results [][]*result) {
	line := func(what string, xs []float64) {
		fmt.Printf("%-18s", what)
		for _, x := range xs {
			fmt.Printf(" %.1f", x)
		}
		fmt.Println()
	}
	for i, st := range strategies {
		line(st.name+" acts", byRound(results[i], func(t *raw) [sim.RunRounds]float64 { return t.acts }))
		line(st.name+" interest", byRound(results[i], func(t *raw) [sim.RunRounds]float64 { return t.interest }))
		line(st.name+" perception", byRound(results[i], func(t *raw) [sim.RunRounds]float64 { return t.perception }))
		for j, e := range seriesNames[len(seriesNames)-7:] {
			line(st.name+" "+e, byRound(results[i], func(t *raw) (out [sim.RunRounds]float64) {
				for r := range out {
					out[r] = t.faces[r][j]
				}
				return out
			}))
		}
	}
}
