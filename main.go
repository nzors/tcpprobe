// Command tcpprobe measures TCP connect latency across a list of targets.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"time"
)

const (
	exitOK      = 0
	exitFailure = 1
	exitUsage   = 2
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run parses flags, probes the target file and returns a process exit code.
func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("tcpprobe", flag.ContinueOnError)
	fs.SetOutput(stderr)
	workers := fs.Int("workers", 16, "concurrent dial workers")
	timeout := fs.Duration("timeout", 2*time.Second, "per-dial timeout")
	asJSON := fs.Bool("json", false, "write a JSON report to stdout")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: tcpprobe [flags] targets.txt")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return exitUsage
	}
	if fs.NArg() != 1 {
		fs.Usage()
		return exitUsage
	}
	if *workers < 1 {
		fmt.Fprintln(stderr, "tcpprobe: workers must be at least 1")
		return exitUsage
	}

	targets, err := readTargets(fs.Arg(0))
	if err != nil {
		fmt.Fprintf(stderr, "tcpprobe: %v\n", err)
		return exitFailure
	}
	if len(targets) == 0 {
		fmt.Fprintln(stderr, "tcpprobe: no targets found")
		return exitFailure
	}

	results := RunPool(targets, Options{Workers: *workers, Timeout: *timeout})
	rep := Report{
		Generated: time.Now().UTC(),
		Workers:   *workers,
		TimeoutMS: float64(timeout.Milliseconds()),
		Summary:   Summarize(results),
		Results:   results,
	}
	if *asJSON {
		if err := WriteJSON(stdout, rep); err != nil {
			fmt.Fprintf(stderr, "tcpprobe: %v\n", err)
			return exitFailure
		}
	} else {
		WriteText(stdout, rep)
	}
	if rep.Summary.Failed > 0 {
		return exitFailure
	}
	return exitOK
}

// readTargets loads and validates one host:port endpoint per line.
func readTargets(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	targets, err := LoadTargets(f)
	if err != nil {
		return nil, err
	}
	for _, target := range targets {
		if err := ValidateTarget(target); err != nil {
			return nil, fmt.Errorf("%s: %w", target, err)
		}
	}
	return targets, nil
}
