package sim

// RunDigest is a run at a glance, for a list of saved runs: the town's average scores round by
// round, the announcements as chosen, and how the town feels at the end. It is a few hundred
// numbers where the RunLog is every blob's path and every word said.
type RunDigest struct {
	Company string `json:"company"`
	Seed    uint64 `json:"seed"`
	// The town's average scores: index 0 before any round, index k once k rounds are done.
	Perception []float64   `json:"perception"`
	Interest   []float64   `json:"interest"`
	Moments    []MomentLog `json:"moments"`
	// The town's mean emotion mix after the last round (all calm before any round).
	Mood Emotions `json:"mood"`
}

// DigestOf sums up l. It reads only what l already records.
func DigestOf(l RunLog) RunDigest {
	d := RunDigest{Company: l.Company, Seed: l.Seed, Moments: append([]MomentLog{}, l.Moments...),
		Mood: Emotions{Calm: StartCalm}}
	var p, i float64
	for _, b := range l.Town.Blobs {
		p, i = p+float64(b.Perception), i+float64(b.Interest)
	}
	if n := float64(len(l.Town.Blobs)); n > 0 {
		p, i = p/n, i/n
	}
	d.Perception, d.Interest = []float64{round1(p)}, []float64{round1(i)}
	for _, r := range l.Rounds {
		d.Perception = append(d.Perception, r.AvgPerception)
		d.Interest = append(d.Interest, r.AvgInterest)
	}
	if len(l.Rounds) > 0 {
		last := l.Rounds[len(l.Rounds)-1].Emotions
		mood, shares := d.Mood.fields(), last.fields()
		for k := range mood {
			*mood[k] = round1(mean(*shares[k]))
		}
	}
	return d
}

func mean(xs []float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	var s float64
	for _, x := range xs {
		s += x
	}
	return s / float64(len(xs))
}
