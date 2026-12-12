package main

import (
	"math"
	"slices"
)

func mean(xs []float64) float64 {
	if len(xs) == 0 {
		return math.NaN()
	}
	t := 0.0
	for _, x := range xs {
		t += x
	}
	return t / float64(len(xs))
}

// sd is the sample standard deviation.
func sd(xs []float64) float64 {
	if len(xs) < 2 {
		return 0
	}
	m, t := mean(xs), 0.0
	for _, x := range xs {
		t += (x - m) * (x - m)
	}
	return math.Sqrt(t / float64(len(xs)-1))
}

func quantile(xs []float64, q float64) float64 {
	if len(xs) == 0 {
		return math.NaN()
	}
	s := slices.Sorted(slices.Values(xs))
	p := q * float64(len(s)-1)
	lo := int(p)
	if lo+1 >= len(s) {
		return s[lo]
	}
	return s[lo] + (p-float64(lo))*(s[lo+1]-s[lo])
}

func sum(xs []float64) float64 {
	t := 0.0
	for _, x := range xs {
		t += x
	}
	return t
}

// topShare is the share of the total held by the top fraction q of xs, in percent.
func topShare(xs []float64, q float64) float64 {
	s := slices.Sorted(slices.Values(xs))
	n := int(math.Round(q * float64(len(s))))
	return pct(sum(s[len(s)-n:]), sum(s))
}

func gini(xs []float64) float64 {
	s := slices.Sorted(slices.Values(xs))
	t := 0.0
	for i, x := range s {
		t += float64(2*(i+1)-len(s)-1) * x
	}
	return t / (float64(len(s)) * sum(s))
}

func corr(xs, ys []float64) float64 {
	mx, my, sxy := mean(xs), mean(ys), 0.0
	for i := range xs {
		sxy += (xs[i] - mx) * (ys[i] - my)
	}
	return sxy / (float64(len(xs)-1) * sd(xs) * sd(ys))
}

func pct(a, b float64) float64 { return 100 * a / b }

// bimodality is Sarle's coefficient; above 0.555 (a uniform spread) hints at two camps.
func bimodality(xs []float64) float64 {
	n, m, s := float64(len(xs)), mean(xs), 0.0
	var m3, m4 float64
	for _, x := range xs {
		s += (x - m) * (x - m) / n
	}
	s = math.Sqrt(s)
	if s == 0 {
		return math.NaN()
	}
	for _, x := range xs {
		z := (x - m) / s
		m3 += z * z * z / n
		m4 += z * z * z * z / n
	}
	return (m3*m3 + 1) / m4
}

// epsilonSq is the share (percent) of the variance of ys explained by the groups, corrected for
// what groups explain by chance (plain eta squared is never 0 in a small town). It can dip below 0.
func epsilonSq(ys []float64, group []string) float64 {
	by := map[string][]float64{}
	for i, g := range group {
		by[g] = append(by[g], ys[i])
	}
	m, total, within := mean(ys), 0.0, 0.0
	for _, y := range ys {
		total += (y - m) * (y - m)
	}
	for _, g := range by {
		gm := mean(g)
		for _, y := range g {
			within += (y - gm) * (y - gm)
		}
	}
	if total == 0 || len(by) < 2 {
		return math.NaN()
	}
	n, k := float64(len(ys)), float64(len(by))
	return 100 * (1 - (within/(n-k))/(total/(n-1)))
}

func cohenD(m1, s1, m2, s2 float64) float64 {
	s := math.Sqrt((s1*s1 + s2*s2) / 2)
	if s == 0 {
		return math.NaN()
	}
	return math.Abs(m1-m2) / s
}
