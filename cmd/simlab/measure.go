package main

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"talkofthetown/internal/sim"
)

// result is everything measured on one run. names keeps m's metrics in print order.
type result struct {
	names  []string
	m      map[string]float64
	series [][]float64 // [round][column of seriesNames]
	cycles [][]float64 // [story][column of cycleNames]
	blobs  [][]string  // [blob][column of blobNames]
	raw    *raw        // what the targets are measured from
}

func (r *result) set(name string, x float64) {
	r.names = append(r.names, name)
	r.m[name] = x
}

var (
	seriesNames = []string{"avg_interest", "avg_perception", "talks", "posts", "scrolls", "hearings", "reach_pct",
		"buzz_index", "sd_perception", "sd_interest", "calm", "joy", "trust", "surprise", "fear", "sadness", "anger"}
	cycleNames = []string{"claimed", "delivered", "base_interest", "peak_interest", "peak_round", "end_interest",
		"rise_r1", "ship_interest_jump", "base_perception", "preship_perception", "ship_perception_jump",
		"end_perception", "voices_r1_3", "voices_r4_10", "reach_r1", "reach_end", "heard_preship", "gap"}
	blobNames = []string{"id", "age", "shape", "hood", "traits", "voices", "posts", "exposures", "hearings",
		"p10", "p25", "p50", "i10", "i25", "i50"}
)

const n100 = 100.0

// hearing is one blob hearing the story once from another blob.
type hearing struct {
	round, listener, speaker int
	channel                  string // talk, post or scroll
	claim, dp                float64
}

// hearings lists every blob-to-blob hearing in a round. A scroll is logged backwards (From read
// To[0]'s post), so it is turned round here.
func hearings(rd sim.Round) []hearing {
	var hs []hearing
	for _, e := range rd.Events {
		if e.Scroll {
			hs = append(hs, hearing{rd.Index, e.From, e.To[0], "scroll", e.Claim, e.DP[0]})
			continue
		}
		ch := "talk"
		if e.Post {
			ch = "post"
		}
		for j, l := range e.To {
			hs = append(hs, hearing{rd.Index, l, e.From, ch, e.Claim, e.DP[j]})
		}
	}
	return hs
}

func startPerception(l *sim.RunLog) float64 {
	t := 0.0
	for _, b := range l.Town.Blobs {
		t += float64(b.Perception) / float64(len(l.Town.Blobs))
	}
	return t
}

func startInterest(l *sim.RunLog) float64 {
	t := 0.0
	for _, b := range l.Town.Blobs {
		t += float64(b.Interest) / float64(len(l.Town.Blobs))
	}
	return t
}

func tagOf(b sim.Blob, low, high sim.Trait) string {
	switch {
	case slices.Contains(b.Traits, low):
		return string(low)
	case slices.Contains(b.Traits, high):
		return string(high)
	}
	return "average"
}

func ageGroup(age int) string {
	switch {
	case age < sim.NoPostAge:
		return "0-12"
	case age < sim.AdultMinAge:
		return "13-17"
	case age < sim.ElderMinAge:
		return "18-64"
	}
	return "65+"
}

// argmax is the index of the biggest value, the first on ties.
func argmax(xs []float64) int {
	best := 0
	for i, x := range xs {
		if x > xs[best] {
			best = i
		}
	}
	return best
}

func measure(l *sim.RunLog) *result {
	r := &result{m: map[string]float64{}, raw: rawOf(l)}
	blobs := l.Town.Blobs
	N := len(blobs)
	nf := float64(N)

	voices, posts, exposures, heardN := make([]float64, N), make([]float64, N), make([]float64, N), make([]float64, N)
	voices1 := make([]float64, N) // voices in the announcement rounds, for the id check
	firstHeard := make([]float64, N)
	byChannel := map[string]float64{}
	var volume []float64 // talks + posts per round
	var told, shrunk, capped, above float64
	var talks, sameHome, sameHood, sameShape, tinyTalks float64
	var sourN, sourUp, sourDP, sourBoldN float64
	var reach1, reachEnd, t50, t90, heardGap, heardOver, heardAbove, heardP90, shocks []float64

	perceptionBefore := func(round, b int) float64 {
		if round == 0 {
			return float64(blobs[b].Perception)
		}
		return l.Rounds[round-1].Perception[b]
	}

	for _, m := range l.Moments {
		heard, sources := make([]float64, N), make([]map[int]bool, N)
		reached, knows := 0, make([]bool, N) // who has heard of the story at all
		for i := range blobs {
			sources[i] = map[int]bool{}
		}
		for _, i := range m.Reached {
			heard[i], sources[i][sim.CompanyID] = float64(m.Claimed), true
			reached++
			knows[i] = true
		}
		byChannel["company"] += float64(reached)
		cyc := make([]float64, len(cycleNames))
		c50, c90 := math.NaN(), math.NaN()
		var ship []float64 // what each blob that heard believes just before the ship
		var interest []float64
		for r10 := range sim.MomentEvery {
			rd := l.Rounds[m.Round+r10]
			if r10 == sim.ShipAfter {
				for i := range blobs {
					if len(sources[i]) > 0 {
						ship = append(ship, heard[i])
					}
					heard[i], sources[i] = 0, map[int]bool{}
				}
				for _, i := range m.Tried {
					heard[i], sources[i][sim.CompanyID] = float64(m.Delivered), true
				}
			}
			var nt, np, ns float64
			for _, e := range rd.Events {
				switch {
				case e.Scroll:
					ns++
					continue
				case e.Post:
					np++
					posts[e.From]++
				default:
					nt++
					talks++
					a, b := blobs[e.From], blobs[e.To[0]]
					sameHome += b2f(a.HomeID == b.HomeID)
					sameHood += b2f(a.NeighbourhoodID == b.NeighbourhoodID)
					sameShape += b2f(a.Shape == b.Shape)
					tinyTalks += b2f(a.Age < 5 || b.Age < 5)
				}
				voices[e.From]++
				if r10 == 0 {
					voices1[e.From]++
				}
				told++
				shrunk += b2f(e.Claim < float64(m.Claimed))
				above += b2f(e.Claim > float64(m.Claimed))
				capped += b2f(e.Claim >= 99.95)
			}
			hs := hearings(rd)
			for _, h := range hs {
				byChannel[h.channel]++
				exposures[h.speaker]++
				heardN[h.listener]++
				if !knows[h.listener] {
					reached++
					knows[h.listener] = true
					firstHeard[h.listener] += float64(r10) / float64(len(l.Moments))
				}
				n := float64(len(sources[h.listener]))
				heard[h.listener] = (heard[h.listener]*n + h.claim) / (n + 1)
				sources[h.listener][h.speaker] = true
				// A teller who dislikes the company, talking to someone who likes it more.
				if h.channel == "talk" {
					ps, pl := perceptionBefore(h.round, h.speaker), perceptionBefore(h.round, h.listener)
					if ps < 40 {
						sourN++
						sourDP += h.dp
						sourUp += b2f(h.dp > 0)
						sourBoldN += b2f(ps < pl && h.dp > 0)
					}
				}
			}
			pctReached := pct(float64(reached), nf)
			if math.IsNaN(c50) && pctReached >= 50 {
				c50 = float64(r10 + 1)
			}
			if math.IsNaN(c90) && pctReached >= 90 {
				c90 = float64(r10 + 1)
			}
			if r10 == 0 {
				reach1 = append(reach1, pctReached)
				cyc[14] = pctReached
			}
			cyc[15] = pctReached
			if r10 < 3 {
				cyc[12] += (nt + np) / 3
			} else {
				cyc[13] += (nt + np) / 7
			}
			volume = append(volume, nt+np)
			interest = append(interest, rd.AvgInterest)
			row := []float64{rd.AvgInterest, rd.AvgPerception, nt, np, ns, float64(len(hs)), pctReached, 0,
				sd(rd.Perception), sd(rd.Interest)}
			r.series = append(r.series, append(row, dominant(rd.Emotions)...))
		}
		reachEnd = append(reachEnd, cyc[15])
		t50, t90 = append(t50, c50), append(t90, c90)

		base, baseP := startInterest(l), startPerception(l)
		if m.Round > 0 {
			base, baseP = l.Rounds[m.Round-1].AvgInterest, l.Rounds[m.Round-1].AvgPerception
		}
		pk := argmax(interest)
		before, at := l.Rounds[m.Round+sim.ShipAfter-1], l.Rounds[m.Round+sim.ShipAfter]
		cyc[0], cyc[1] = float64(m.Claimed), float64(m.Delivered)
		cyc[2], cyc[3], cyc[4], cyc[5], cyc[6] = base, interest[pk], float64(pk+1), interest[9], interest[0]-base
		cyc[7] = at.AvgInterest - before.AvgInterest
		cyc[8], cyc[9], cyc[10], cyc[11] = baseP, before.AvgPerception, at.AvgPerception-before.AvgPerception, l.Rounds[m.Round+9].AvgPerception
		cyc[16], cyc[17] = mean(ship), float64(m.Delivered)-mean(ship)
		r.cycles = append(r.cycles, cyc)
		shocks = append(shocks, cyc[10])
		heardGap = append(heardGap, cyc[17])
		over := make([]float64, len(ship))
		hit := 0.0
		for i, h := range ship {
			over[i] = h - float64(m.Claimed)
			hit += b2f(over[i] > 0.5)
		}
		heardOver, heardAbove = append(heardOver, mean(over)), append(heardAbove, pct(hit, float64(len(ship))))
		heardP90 = append(heardP90, quantile(over, 0.9))
	}

	top := slices.Max(volume)
	for i := range r.series {
		r.series[i][7] = pct(volume[i], top)
	}
	r.interestMetrics(l)
	r.perceptionMetrics(l, shocks)

	// Activity.
	r.set("talks_per_round", talks/sim.RunRounds)
	r.set("posts_per_round", sum(posts)/sim.RunRounds)
	r.set("active_share_pct", pct(mean(volume), nf))
	var early, peakAt, flat, newsJump []float64
	halved := 0.0
	for k := range l.Moments {
		v := volume[k*10 : k*10+10]
		if k > 0 {
			prev := volume[k*10-1]
			newsJump = append(newsJump, pct(v[0]-prev, prev))
		}
		halved += b2f(v[9] <= slices.Max(v)/2)
		early = append(early, pct(sum(v[:3]), sum(v)))
		peakAt = append(peakAt, float64(argmax(v)+1))
		flat = append(flat, v[9]/math.Max(1, v[0]))
	}
	r.set("voices_rounds1_3_pct", mean(early)) // 30 if talk were flat over the story
	r.set("voices_peak_round", mean(peakAt))
	r.set("voices_round10_over_round1", mean(flat))
	// Change in talk from the round before an announcement to the announcement round.
	r.set("voices_jump_on_news_pct", mean(newsJump))
	r.set("voices_halved_by_next_story_pct", pct(halved, float64(len(l.Moments))))
	r.set("buzz_index_mean", mean(volume)/top*100)
	r.set("buzz_index_min_after_peak", pct(slices.Min(volume[argmax(volume):]), top))
	total := byChannel["talk"] + byChannel["post"] + byChannel["scroll"] + byChannel["company"]
	r.set("hearings_per_blob_per_story", total/nf/float64(len(l.Moments)))
	r.set("hearings_talk_pct", pct(byChannel["talk"], total))
	r.set("hearings_post_pct", pct(byChannel["post"], total))
	r.set("hearings_scroll_pct", pct(byChannel["scroll"], total))
	r.set("hearings_company_pct", pct(byChannel["company"], total))

	// Reach.
	r.set("reach_round1_pct", mean(reach1))
	r.set("rounds_to_50", meanOK(t50))
	r.set("rounds_to_90", meanOK(t90))
	r.set("reach_end_pct", mean(reachEnd))

	// Concentration.
	r.set("voices_top10_pct", topShare(voices, 0.10))
	r.set("voices_top25_pct", topShare(voices, 0.25))
	r.set("voices_gini", gini(voices))
	r.set("posts_top10_pct", topShare(posts, 0.10))
	r.set("posts_top25_pct", topShare(posts, 0.25))
	r.set("posts_gini", gini(posts))
	r.set("exposures_top10_pct", topShare(exposures, 0.10))
	silent := 0.0
	for _, v := range voices {
		silent += b2f(v == 0)
	}
	r.set("never_spoke_pct", pct(silent, nf))

	// Who talks to whom.
	r.set("talks_same_home_pct", pct(sameHome, talks))
	r.set("talks_same_hood_pct", pct(sameHood, talks))
	r.set("talks_same_shape_pct", pct(sameShape, talks))
	r.set("talks_with_under5_pct", pct(tinyTalks, talks))

	// Distortion.
	r.set("told_above_claim_pct", pct(above, told))
	r.set("told_below_claim_pct", pct(shrunk, told))
	r.set("told_at_100_pct", pct(capped, told))
	r.set("heard_minus_claim", mean(heardOver))
	r.set("heard_minus_claim_p90", mean(heardP90))
	r.set("heard_above_claim_pct", mean(heardAbove))
	r.set("gap_delivered_minus_heard", mean(heardGap))
	r.set("sour_teller_talks", sourN)
	r.set("sour_teller_lifts_pct", pct(sourUp, sourN))
	r.set("sour_teller_mean_dp", sourDP/sourN)
	r.set("sour_lifts_happier_pct", pct(sourBoldN, sourN))

	// Spread across blobs.
	for _, at := range []int{10, 25, 50} {
		rd := l.Rounds[at-1]
		r.set(fmt.Sprintf("sd_perception_r%d", at), sd(rd.Perception))
		r.set(fmt.Sprintf("sd_interest_r%d", at), sd(rd.Interest))
	}
	last := l.Rounds[len(l.Rounds)-1]
	r.set("bimodality_perception_r50", bimodality(last.Perception))
	near := 0.0
	for _, p := range last.Perception {
		near += b2f(math.Abs(p-last.AvgPerception) <= 10)
	}
	r.set("within10_of_mean_perception_pct", pct(near, nf))

	groups := map[string][]string{}
	for _, b := range blobs {
		for g, v := range map[string]string{
			"age": ageGroup(b.Age), "shape": string(b.Shape), "hood": strconv.Itoa(b.NeighbourhoodID),
			"credulity":  tagOf(b, sim.TraitSkeptic, sim.TraitGullible),
			"social":     tagOf(b, sim.TraitQuiet, sim.TraitChatty),
			"persuasive": tagOf(b, sim.TraitUnconvincing, sim.TraitCharismatic),
			"family":     strconv.FormatBool(b.FamilyID != sim.NoFamily),
			"leader":     strconv.FormatBool(slices.Contains(b.Traits, sim.TraitLeader)),
			"recluse":    strconv.FormatBool(slices.Contains(b.Traits, sim.TraitRecluse)),
		} {
			groups[g] = append(groups[g], v)
		}
	}
	for _, g := range []string{"age", "shape", "hood", "credulity", "social", "persuasive", "family", "leader", "recluse"} {
		r.set("explains_perception_"+g, epsilonSq(last.Perception, groups[g]))
		r.set("explains_interest_"+g, epsilonSq(last.Interest, groups[g]))
		r.set("explains_voices_"+g, epsilonSq(voices, groups[g]))
	}

	// Id order.
	ids := make([]float64, N)
	for i := range ids {
		ids[i] = float64(i)
	}
	r.set("id_corr_perception", corr(ids, last.Perception))
	r.set("id_corr_interest", corr(ids, last.Interest))
	r.set("id_corr_voices", corr(ids, voices))
	r.set("id_corr_round1_voices", corr(ids, voices1))
	r.set("id_corr_hearings", corr(ids, heardN))

	// Emotions.
	var anger []float64
	for _, rd := range l.Rounds {
		anger = append(anger, mean(rd.Emotions.Anger))
	}
	r.set("anger_mean_share_pct", mean(anger))
	ec := len(seriesNames) - 7
	for j, e := range seriesNames[ec:] {
		var xs []float64
		for _, row := range r.series {
			xs = append(xs, row[ec+j])
		}
		r.set("showing_"+e+"_mean_pct", mean(xs))
	}

	for i, b := range blobs {
		tr := make([]string, len(b.Traits))
		for j, t := range b.Traits {
			tr[j] = string(t)
		}
		row := []string{strconv.Itoa(i), strconv.Itoa(b.Age), string(b.Shape), strconv.Itoa(b.NeighbourhoodID),
			strings.Join(tr, " "), ff(voices[i]), ff(posts[i]), ff(exposures[i]), ff(heardN[i])}
		for _, at := range []int{10, 25, 50} {
			row = append(row, ff(l.Rounds[at-1].Perception[i]))
		}
		for _, at := range []int{10, 25, 50} {
			row = append(row, ff(l.Rounds[at-1].Interest[i]))
		}
		r.blobs = append(r.blobs, row)
	}
	return r
}

func (r *result) interestMetrics(l *sim.RunLog) {
	in := func(i int) float64 { return l.Rounds[i].AvgInterest }
	end := len(l.Rounds) - 1
	r.set("interest_r10", in(9))
	r.set("interest_r25", in(24))
	r.set("interest_r50", in(end))
	fell, fellPre := 0.0, 0.0
	for i := 1; i <= end; i++ {
		fell += b2f(in(i) < in(i-1))
		fellPre += b2f(in(i) < in(i-1) && i%10 > 0 && i%10 < sim.ShipAfter)
	}
	r.set("interest_falling_rounds_pct", pct(fell, float64(end)))
	r.set("interest_falling_preship_pct", pct(fellPre, 35))
	var height, at, left, rise1, jump []float64
	var halved, back float64
	for _, c := range r.cycles {
		base, peak, pk, e := c[2], c[3], c[4], c[5]
		height, at, rise1, jump = append(height, peak-base), append(at, pk), append(rise1, c[6]), append(jump, c[7])
		if peak > base {
			left = append(left, pct(e-base, peak-base))
			halved += b2f(e-base <= (peak-base)/2)
		}
		back += b2f(e <= base)
	}
	r.set("interest_peak_height", mean(height))
	r.set("interest_peak_round", mean(at)) // 1-10 within the story
	r.set("interest_rise_round1", mean(rise1))
	r.set("interest_ship_jump", mean(jump))
	r.set("interest_kept_at_next_story_pct", mean(left)) // 0 = back to baseline, 100 = full ratchet
	r.set("stories_halved_pct", pct(halved, float64(len(r.cycles))))
	r.set("stories_back_to_base_pct", pct(back, float64(len(r.cycles))))
}

func (r *result) perceptionMetrics(l *sim.RunLog, shocks []float64) {
	p := func(i int) float64 { return l.Rounds[i].AvgPerception }
	end := len(l.Rounds) - 1
	r.set("perception_r10", p(9))
	r.set("perception_r25", p(24))
	r.set("perception_r50", p(end))
	r.set("ship_shock_first", shocks[0])
	r.set("ship_shock_mean", mean(shocks))
	// Between ships, how much perception moves by talk alone, per round.
	var drift []float64
	recovered, drops := 0.0, 0.0
	for i := 1; i <= end; i++ {
		if i%10 != sim.ShipAfter {
			drift = append(drift, p(i)-p(i-1))
		}
	}
	for k, m := range l.Moments {
		if k+1 == len(l.Moments) || shocks[k] > -1 {
			continue
		}
		drops++
		pre := p(m.Round + sim.ShipAfter - 1)
		for i := m.Round + sim.ShipAfter; i < l.Moments[k+1].Round+sim.ShipAfter; i++ {
			if p(i) >= pre {
				recovered++
				break
			}
		}
	}
	r.set("perception_talk_drift_per_round", mean(drift))
	r.set("drops_recovered_pct", pct(recovered, drops)) // undefined with no drops
}

// dominant is the percent of blobs showing each emotion, calm winning ties as in the client.
func dominant(e sim.EmotionLog) []float64 {
	cols := [][]float64{e.Calm, e.Joy, e.Trust, e.Surprise, e.Fear, e.Sadness, e.Anger}
	out := make([]float64, len(cols))
	for b := range e.Calm {
		mix := make([]float64, len(cols))
		for j := range cols {
			mix[j] = cols[j][b]
		}
		out[argmax(mix)] += n100 / float64(len(e.Calm))
	}
	return out
}

func meanOK(xs []float64) float64 {
	return mean(slices.DeleteFunc(slices.Clone(xs), math.IsNaN))
}

func b2f(b bool) float64 {
	if b {
		return 1
	}
	return 0
}
