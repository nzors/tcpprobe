package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"sort"
	"time"
)

// Summary aggregates latency statistics over the successful probes.
type Summary struct {
	Total  int     `json:"total"`
	OK     int     `json:"ok"`
	Failed int     `json:"failed"`
	MinMS  float64 `json:"min_ms"`
	MaxMS  float64 `json:"max_ms"`
	MeanMS float64 `json:"mean_ms"`
	P95MS  float64 `json:"p95_ms"`
}

// Report is the document emitted by --json and consumed by WriteText.
type Report struct {
	Generated time.Time `json:"generated"`
	Workers   int       `json:"workers"`
	TimeoutMS float64   `json:"timeout_ms"`
	Summary   Summary   `json:"summary"`
	Results   []Result  `json:"results"`
}

// Summarize counts failures and computes min, mean, p95 and max latency over
// the targets that connected.
func Summarize(results []Result) Summary {
	sum := Summary{Total: len(results)}
	latencies := make([]float64, 0, len(results))
	for _, res := range results {
		if !res.OK {
			sum.Failed++
			continue
		}
		sum.OK++
		latencies = append(latencies, res.LatencyMS)
	}
	if len(latencies) == 0 {
		return sum
	}
	sort.Float64s(latencies)
	sum.MinMS = latencies[0]
	sum.MaxMS = latencies[len(latencies)-1]
	total := 0.0
	for _, v := range latencies {
		total += v
	}
	sum.MeanMS = total / float64(len(latencies))
	sum.P95MS = latencies[nearestRank(len(latencies), 0.95)]
	return sum
}

// nearestRank returns the zero-based index of the p-th percentile.
func nearestRank(n int, p float64) int {
	idx := int(math.Ceil(p*float64(n))) - 1
	if idx < 0 {
		return 0
	}
	if idx >= n {
		return n - 1
	}
	return idx
}

// WriteJSON encodes the report as indented JSON with a trailing newline.
func WriteJSON(w io.Writer, rep Report) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(rep)
}

// WriteText prints one line per target followed by a summary footer.
func WriteText(w io.Writer, rep Report) {
	for _, res := range rep.Results {
		if res.OK {
			fmt.Fprintf(w, "%-32s %8.2f ms\n", res.Target, res.LatencyMS)
			continue
		}
		fmt.Fprintf(w, "%-32s %8s  %s\n", res.Target, "fail", res.Error)
	}
	sum := rep.Summary
	fmt.Fprintf(w, "\n%d targets, %d ok, %d failed\n", sum.Total, sum.OK, sum.Failed)
	if sum.OK > 0 {
		fmt.Fprintf(w, "min %.2f ms  mean %.2f ms  p95 %.2f ms  max %.2f ms\n",
			sum.MinMS, sum.MeanMS, sum.P95MS, sum.MaxMS)
	}
}
