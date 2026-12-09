package main

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestSummarizeCountsAndPercentiles(t *testing.T) {
	results := []Result{
		{Target: "a:80", OK: true, Millis: 10},
		{Target: "b:80", OK: true, Millis: 20},
		{Target: "c:80", OK: true, Millis: 30},
		{Target: "d:80", OK: true, Millis: 40},
		{Target: "e:80", OK: false, Error: "timeout"},
	}
	s := Summarize(results)
	if s.Targets != 5 || s.OK != 4 || s.Failed != 1 {
		t.Fatalf("counts = %d/%d/%d, want 5/4/1", s.Targets, s.OK, s.Failed)
	}
	if s.MinMs != 10 || s.MaxMs != 40 {
		t.Fatalf("min/max = %v/%v, want 10/40", s.MinMs, s.MaxMs)
	}
	if s.P50Ms != 20 || s.P95Ms != 40 {
		t.Fatalf("p50/p95 = %v/%v, want 20/40", s.P50Ms, s.P95Ms)
	}
}

func TestPercentileEdges(t *testing.T) {
	if got := percentile([]float64{7}, 95); got != 7 {
		t.Fatalf("single sample = %v, want 7", got)
	}
	if got := percentile(nil, 50); got != 0 {
		t.Fatalf("empty slice = %v, want 0", got)
	}
}

func TestSummarizeEmptyRun(t *testing.T) {
	s := Summarize(nil)
	if s.Targets != 0 || s.OK != 0 || s.P95Ms != 0 {
		t.Fatalf("unexpected summary: %+v", s)
	}
}

func TestWriteJSONRoundTrip(t *testing.T) {
	var buf bytes.Buffer
	err := WriteJSON(&buf, Summarize([]Result{{Target: "a:80", OK: true, Millis: 1.5}}))
	if err != nil {
		t.Fatal(err)
	}
	var decoded Summary
	if err := json.Unmarshal(buf.Bytes(), &decoded); err != nil {
		t.Fatalf("output is not json: %v", err)
	}
	if decoded.OK != 1 || decoded.P50Ms != 1.5 {
		t.Fatalf("decoded = %+v", decoded)
	}
}

func TestWriteTextIncludesTotals(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteText(&buf, Summarize([]Result{{Target: "a:80", OK: true, Millis: 2}})); err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(buf.Bytes(), []byte("1 targets")) {
		t.Fatalf("missing totals line: %s", buf.String())
	}
}
