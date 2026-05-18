package main

import (
	"bufio"
	"errors"
	"io"
	"net"
	"strings"
	"sync"
	"time"
)

// Result records a single dial attempt against one target.
type Result struct {
	Target    string  `json:"target"`
	OK        bool    `json:"ok"`
	LatencyMS float64 `json:"latency_ms"`
	Error     string  `json:"error,omitempty"`
}

// Options controls the worker pool used by RunPool.
type Options struct {
	Workers int
	Timeout time.Duration
}

// LoadTargets reads one host:port entry per line, skipping blanks and comments.
func LoadTargets(r io.Reader) ([]string, error) {
	scanner := bufio.NewScanner(r)
	targets := make([]string, 0, 16)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		targets = append(targets, line)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return targets, nil
}

// ValidateTarget rejects entries that are not in host:port form.
func ValidateTarget(target string) error {
	host, port, err := net.SplitHostPort(target)
	if err != nil {
		return errors.New("expected host:port")
	}
	if host == "" {
		return errors.New("missing host")
	}
	if port == "" {
		return errors.New("missing port")
	}
	return nil
}

// Probe dials a single target once and times the TCP handshake.
func Probe(target string, timeout time.Duration) Result {
	start := time.Now()
	conn, err := net.DialTimeout("tcp", target, timeout)
	elapsed := time.Since(start)
	res := Result{Target: target, LatencyMS: float64(elapsed.Microseconds()) / 1000}
	if err != nil {
		res.Error = err.Error()
		return res
	}
	conn.Close()
	res.OK = true
	return res
}

// RunPool probes every target with a fixed number of workers and returns the
// results in input order.
func RunPool(targets []string, opts Options) []Result {
	workers := opts.Workers
	if workers < 1 {
		workers = 1
	}
	results := make([]Result, len(targets))
	jobs := make(chan int)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for idx := range jobs {
				results[idx] = Probe(targets[idx], opts.Timeout)
			}
		}()
	}
	for i := range targets {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	return results
}
