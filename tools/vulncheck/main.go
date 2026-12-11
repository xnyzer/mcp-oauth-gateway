// Command vulncheck decides which of govulncheck's findings may pass (F-043).
//
// govulncheck has no list of accepted findings, and in its JSON format it
// reports every finding without failing. This check reads that output together
// with a reviewed list of accepted findings and fails on:
//
//   - a reachable finding that is not on the list,
//   - a listed finding that now has a fix or is no longer reachable,
//   - a listed finding past its re-check date,
//   - a finding with a fix in a package the build imports.
//
// A finding in a module the build requires but does not import passes, as does
// an imported one without a fix: nothing that ships calls it, and there is
// nothing to upgrade to.
//
// Usage:
//
//	go run ./tools/vulncheck GOVULNCHECK_JSON ACCEPTED_JSON
//
// Exit 0 when everything passes, 1 on a finding, 2 when an input cannot be
// read or the report cannot be written: an input the check cannot trust never
// passes.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"time"
)

// -- Exit codes ---------------------------------------------------------------

const (
	exitPassed   = 0
	exitFindings = 1
	exitError    = 2
)

func main() {
	code, err := run(os.Args[1:], time.Now(), os.Stdout)
	if err != nil {
		fmt.Fprintln(os.Stderr, "vulncheck:", err)
	}
	os.Exit(code)
}

// run reads govulncheck's output and the accepted list named in args, writes
// the report to out and returns the exit code.
func run(args []string, now time.Time, out io.Writer) (int, error) {
	if len(args) != 2 {
		return exitError, errors.New("usage: go run ./tools/vulncheck GOVULNCHECK_JSON ACCEPTED_JSON")
	}
	findings, err := readFile(args[0], readFindings)
	if err != nil {
		return exitError, fmt.Errorf("govulncheck output %s: %w", args[0], err)
	}
	accepted, err := readFile(args[1], readAccepted)
	if err != nil {
		return exitError, fmt.Errorf("accepted list %s: %w", args[1], err)
	}
	v := evaluate(findings, accepted, now)
	if err := v.write(out); err != nil {
		return exitError, fmt.Errorf("write report: %w", err)
	}
	if len(v.problems) > 0 {
		return exitFindings, nil
	}
	return exitPassed, nil
}

// readFile opens path and hands it to read.
func readFile[T any](path string, read func(io.Reader) (T, error)) (T, error) {
	f, err := os.Open(path) //nolint:gosec // the paths are this program's own arguments, set by the workflow and the just recipe
	if err != nil {
		var zero T
		return zero, err
	}
	defer func() { _ = f.Close() }()
	return read(f)
}
