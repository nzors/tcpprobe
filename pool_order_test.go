package main

import (
	"testing"
	"time"
)

func TestRunPoolKeepsInputOrder(t *testing.T) {
	targets := []string{"127.0.0.1:1", "127.0.0.1:2", "127.0.0.1:3"}
	results := RunPool(targets, Options{Workers: 2, Timeout: 200 * time.Millisecond})
	if len(results) != len(targets) {
		t.Fatalf("got %d results, want %d", len(results), len(targets))
	}
	for i, target := range targets {
		if results[i].Target != target {
			t.Errorf("result %d = %q, want %q", i, results[i].Target, target)
		}
	}
}
