package bench

import (
	"math"
	"sort"
)

// RateCI holds a binomial proportion and its Wilson 95% confidence interval.
type RateCI struct {
	Hits  int     `json:"hits"`
	Total int     `json:"total"`
	Rate  float64 `json:"rate"`
	CILo  float64 `json:"ci_lo"`
	CIHi  float64 `json:"ci_hi"`
}

// WilsonCI computes the proportion and 95% Wilson score interval (z = 1.96).
func WilsonCI(hits, total int) RateCI {
	if total <= 0 {
		return RateCI{}
	}
	const z = 1.96
	n := float64(total)
	p := float64(hits) / n
	z2 := z * z
	denom := 1.0 + z2/n
	center := (p + z2/(2.0*n)) / denom
	half := (z * math.Sqrt((p*(1.0-p)+z2/(4.0*n))/n)) / denom
	lo := math.Max(0.0, center-half)
	hi := math.Min(1.0, center+half)
	return RateCI{
		Hits:  hits,
		Total: total,
		Rate:  p,
		CILo:  lo,
		CIHi:  hi,
	}
}

// LatencyStats summarizes measured durations in milliseconds.
type LatencyStats struct {
	Calls int     `json:"calls"`
	P50Ms float64 `json:"p50_ms"`
	P95Ms float64 `json:"p95_ms"`
	P99Ms float64 `json:"p99_ms"`
}

// SummarizeMs computes p50, p95, and p99 in milliseconds from sorted or unsorted samples.
func SummarizeMs(samples []float64) LatencyStats {
	if len(samples) == 0 {
		return LatencyStats{}
	}
	cp := make([]float64, len(samples))
	copy(cp, samples)
	sort.Float64s(cp)
	return LatencyStats{
		Calls: len(cp),
		P50Ms: percentile(cp, 0.50),
		P95Ms: percentile(cp, 0.95),
		P99Ms: percentile(cp, 0.99),
	}
}

func percentile(sorted []float64, q float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	idx := int(math.Ceil(q*float64(len(sorted)))) - 1
	if idx < 0 {
		idx = 0
	}
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}
	return sorted[idx]
}
