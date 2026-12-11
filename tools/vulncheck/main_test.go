package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const (
	joseV3 = "github.com/go-jose/go-jose/v3"
	joseV4 = "github.com/go-jose/go-jose/v4"
	xnet   = "golang.org/x/net"
	reason = "untrusted input does not reach it"
)

// now is the day every test judges on; an entry is valid through its date.
var now = time.Date(2026, 12, 11, 15, 30, 0, 0, time.UTC)

// The records govulncheck writes before any finding, shaped as in its JSON
// protocol v1.0.0.
const (
	configRecord = `{"config":{"protocol_version":"v1.0.0","scanner_name":"govulncheck","scan_level":"symbol","scan_mode":"source"}}`
	sbomRecord   = `{"SBOM":{"go_version":"go1.27.5","modules":[{"path":"example.com/gateway"}]}}`
)

// -- Fixtures -----------------------------------------------------------------

// symbolFinding, packageFinding and moduleFinding render a finding the way
// govulncheck reports each level: the trace's first frame names a function,
// only a package, or only a module.
func symbolFinding(id, module, fixed string) string {
	trace := fmt.Sprintf(`{"module":%q,"version":"v1.0.0","package":%q,"function":"Parse","position":{"line":1}},`+
		`{"module":"example.com/gateway","package":"example.com/gateway","function":"main"}`, module, module)
	return findingRecord(id, fixed, trace)
}

func packageFinding(id, module, fixed string) string {
	return findingRecord(id, fixed, fmt.Sprintf(`{"module":%q,"version":"v1.0.0","package":%q}`, module, module))
}

func moduleFinding(id, module, fixed string) string {
	return findingRecord(id, fixed, fmt.Sprintf(`{"module":%q,"version":"v1.0.0"}`, module))
}

func findingRecord(id, fixed, trace string) string {
	fixedField := ""
	if fixed != "" {
		fixedField = fmt.Sprintf(`,"fixed_version":%q`, fixed)
	}
	return fmt.Sprintf(`{"finding":{"osv":%q%s,"trace":[%s]}}`, id, fixedField, trace)
}

// scanOutput renders a complete govulncheck stream holding the given findings.
func scanOutput(findings ...string) string {
	return strings.Join(append([]string{configRecord, sbomRecord}, findings...), "\n")
}

func acceptedEntry(id, module, recheck string) string {
	return fmt.Sprintf(`{"id":%q,"module":%q,"feature":"F-037","reason":%q,"recheck":%q}`, id, module, reason, recheck)
}

func acceptedList(entries ...string) string {
	return "[" + strings.Join(entries, ",") + "]"
}

// judge reads both inputs and evaluates them on the test day.
func judge(t *testing.T, output, accepted string) verdict {
	t.Helper()
	findings, err := readFindings(strings.NewReader(output))
	if err != nil {
		t.Fatalf("readFindings: %v", err)
	}
	list, err := readAccepted(strings.NewReader(accepted))
	if err != nil {
		t.Fatalf("readAccepted: %v", err)
	}
	return evaluate(findings, list, now)
}

// -- The program --------------------------------------------------------------

func TestRunExitCodes(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	reachable := write("reachable.json", scanOutput(symbolFinding("GO-2026-6810", joseV3, "")))
	listed := write("listed.json", acceptedList(acceptedEntry("GO-2026-6810", joseV3, "2027-03-11")))
	empty := write("empty.json", acceptedList())
	tests := []struct {
		name     string
		args     []string
		wantCode int
		wantErr  bool
	}{
		{"everything passes", []string{reachable, listed}, exitPassed, false},
		{"a finding fails", []string{reachable, empty}, exitFindings, false},
		{"missing output file", []string{filepath.Join(dir, "missing.json"), listed}, exitError, true},
		{"unreadable list", []string{reachable, write("broken.json", "[")}, exitError, true},
		{"wrong arguments", []string{reachable}, exitError, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			code, err := run(tt.args, now, &out)
			if code != tt.wantCode || (err != nil) != tt.wantErr {
				t.Fatalf("run = %d, %v; want %d, error %v", code, err, tt.wantCode, tt.wantErr)
			}
		})
	}
}

func TestRunReportsAFailure(t *testing.T) {
	dir := t.TempDir()
	output := filepath.Join(dir, "output.json")
	accepted := filepath.Join(dir, "accepted.json")
	if err := errors.Join(
		os.WriteFile(output, []byte(scanOutput(symbolFinding("GO-2026-6810", joseV3, ""))), 0o600),
		os.WriteFile(accepted, []byte(acceptedList()), 0o600),
	); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if _, err := run([]string{output, accepted}, now, &out); err != nil {
		t.Fatal(err)
	}
	want := "FAIL: GO-2026-6810 in " + joseV3 + " is reachable and has no fix: review it, and accept it only with a reason checked against the code\n" +
		"vulncheck: 1 problem(s)\n"
	if out.String() != want {
		t.Errorf("report:\n got %q\nwant %q", out.String(), want)
	}
}

// -- The list in the repository -----------------------------------------------

// TestAcceptedListIsValid reads the list the workflow uses, so a broken entry
// fails `just check` before it reaches CI.
func TestAcceptedListIsValid(t *testing.T) {
	if _, err := readFile(filepath.Join("..", "..", ".github", "vulncheck-accepted.json"), readAccepted); err != nil {
		t.Fatalf("the accepted list: %v", err)
	}
}
