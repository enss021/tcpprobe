package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"sort"
	"text/tabwriter"
)

// Summary aggregates one probe run.
type Summary struct {
	Targets int      `json:"targets"`
	OK      int      `json:"ok"`
	Failed  int      `json:"failed"`
	P50Ms   float64  `json:"p50_ms"`
	P95Ms   float64  `json:"p95_ms"`
	MinMs   float64  `json:"min_ms"`
	MaxMs   float64  `json:"max_ms"`
	Results []Result `json:"results"`
}

// Summarize folds results into counts and latency percentiles.
func Summarize(results []Result) Summary {
	s := Summary{Targets: len(results), Results: results}
	latencies := make([]float64, 0, len(results))
	for _, r := range results {
		if r.OK {
			s.OK++
			latencies = append(latencies, r.Millis)
		} else {
			s.Failed++
		}
	}
	if len(latencies) == 0 {
		return s
	}
	sort.Float64s(latencies)
	s.MinMs = round(latencies[0])
	s.MaxMs = round(latencies[len(latencies)-1])
	s.P50Ms = round(percentile(latencies, 50))
	s.P95Ms = round(percentile(latencies, 95))
	return s
}

// percentile uses nearest-rank on a sorted slice.
func percentile(sorted []float64, p int) float64 {
	if len(sorted) == 0 {
		return 0
	}
	rank := (p*len(sorted) + 99) / 100
	if rank < 1 {
		rank = 1
	}
	if rank > len(sorted) {
		rank = len(sorted)
	}
	return sorted[rank-1]
}

func round(v float64) float64 {
	return math.Round(v*1000) / 1000
}

// WriteJSON emits the summary as indented JSON.
func WriteJSON(w io.Writer, s Summary) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(s)
}

// WriteText emits a table of results plus a totals line.
func WriteText(w io.Writer, s Summary) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "TARGET\tSTATUS\tMS\tDETAIL")
	for _, r := range s.Results {
		status := "ok"
		detail := r.Address
		if !r.OK {
			status = "fail"
			detail = r.Error
		}
		fmt.Fprintf(tw, "%s\t%s\t%.3f\t%s\n", r.Target, status, r.Millis, detail)
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	fmt.Fprintf(w, "\n%d targets, %d ok, %d failed, p50 %.3f ms, p95 %.3f ms\n",
		s.Targets, s.OK, s.Failed, s.P50Ms, s.P95Ms)
	return nil
}
