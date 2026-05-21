package main

import (
	"bytes"
	"encoding/json"
	"net"
	"strings"
	"testing"
	"time"
)

func TestLoadTargetsSkipsBlanksAndComments(t *testing.T) {
	input := "# archive mirrors\n\ndb-archive-1.internal:5432\n  cache.internal:6379  \n"
	targets, err := LoadTargets(strings.NewReader(input))
	if err != nil {
		t.Fatalf("LoadTargets: %v", err)
	}
	if len(targets) != 2 {
		t.Fatalf("got %d targets, want 2", len(targets))
	}
	if targets[0] != "db-archive-1.internal:5432" || targets[1] != "cache.internal:6379" {
		t.Fatalf("unexpected targets: %v", targets)
	}
}

func TestValidateTarget(t *testing.T) {
	for _, target := range []string{"db.local:5432", "127.0.0.1:80", "[::1]:443"} {
		if err := ValidateTarget(target); err != nil {
			t.Errorf("ValidateTarget(%q) = %v, want nil", target, err)
		}
	}
	for _, target := range []string{"db.local", ":5432", "db.local:"} {
		if err := ValidateTarget(target); err == nil {
			t.Errorf("ValidateTarget(%q) = nil, want error", target)
		}
	}
}

func TestProbeAgainstLocalListener(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			conn.Close()
		}
	}()

	res := Probe(ln.Addr().String(), time.Second)
	if !res.OK {
		t.Fatalf("probe failed: %s", res.Error)
	}
	if res.LatencyMS < 0 {
		t.Fatalf("negative latency: %f", res.LatencyMS)
	}
}

func TestSummarize(t *testing.T) {
	results := []Result{
		{Target: "a:1", OK: true, LatencyMS: 1},
		{Target: "b:2", OK: true, LatencyMS: 3},
		{Target: "c:3", OK: false, Error: "connection refused"},
	}
	sum := Summarize(results)
	if sum.Total != 3 || sum.OK != 2 || sum.Failed != 1 {
		t.Fatalf("unexpected counts: %+v", sum)
	}
	if sum.MinMS != 1 || sum.MaxMS != 3 || sum.MeanMS != 2 || sum.P95MS != 3 {
		t.Fatalf("unexpected latency stats: %+v", sum)
	}
}

func TestWriteJSONRoundTrip(t *testing.T) {
	rep := Report{
		Generated: time.Unix(0, 0).UTC(),
		Workers:   4,
		TimeoutMS: 2000,
		Summary:   Summarize([]Result{{Target: "a:1", OK: true, LatencyMS: 1.5}}),
		Results:   []Result{{Target: "a:1", OK: true, LatencyMS: 1.5}},
	}
	var buf bytes.Buffer
	if err := WriteJSON(&buf, rep); err != nil {
		t.Fatalf("WriteJSON: %v", err)
	}
	if !strings.HasSuffix(buf.String(), "\n") {
		t.Fatal("json output is missing a trailing newline")
	}
	var decoded Report
	if err := json.Unmarshal(buf.Bytes(), &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(decoded.Results) != 1 || decoded.Results[0].Target != "a:1" {
		t.Fatalf("unexpected results: %+v", decoded.Results)
	}
}

func TestWriteTextIncludesSummary(t *testing.T) {
	var buf bytes.Buffer
	WriteText(&buf, Report{
		Summary: Summary{Total: 1, OK: 1, MinMS: 1, MaxMS: 1, MeanMS: 1, P95MS: 1},
		Results: []Result{{Target: "a:1", OK: true, LatencyMS: 1}},
	})
	out := buf.String()
	if !strings.Contains(out, "a:1") || !strings.Contains(out, "1 ok") {
		t.Fatalf("unexpected text output: %q", out)
	}
}
