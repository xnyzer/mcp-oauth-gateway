package main

import (
	"slices"
	"testing"
)

// -- Rules (AC-2) -------------------------------------------------------------

func TestEvaluate(t *testing.T) {
	tests := []struct {
		name         string
		output       string
		accepted     string
		wantProblems []string
		wantNotes    []string
	}{
		{
			name:         "reachable, not listed, no fix",
			output:       scanOutput(symbolFinding("GO-2026-6810", joseV3, "")),
			accepted:     acceptedList(),
			wantProblems: []string{"GO-2026-6810 in " + joseV3 + " is reachable and has no fix: review it, and accept it only with a reason checked against the code"},
		},
		{
			name:         "reachable, not listed, fixed",
			output:       scanOutput(symbolFinding("GO-2026-7051", xnet, "v0.64.0")),
			accepted:     acceptedList(),
			wantProblems: []string{"GO-2026-7051 in " + xnet + " is reachable and fixed in v0.64.0: upgrade the module"},
		},
		{
			name:         "reachable, listed, now fixed",
			output:       scanOutput(symbolFinding("GO-2026-6810", joseV3, "v3.0.6")),
			accepted:     acceptedList(acceptedEntry("GO-2026-6810", joseV3, "2027-03-11")),
			wantProblems: []string{"GO-2026-6810 in " + joseV3 + " is reachable and fixed in v3.0.6: upgrade the module and remove its entry"},
		},
		{
			name:         "listed, no finding",
			output:       scanOutput(),
			accepted:     acceptedList(acceptedEntry("GO-2026-6810", joseV3, "2027-03-11")),
			wantProblems: []string{"GO-2026-6810 in " + joseV3 + " is on the accepted list but not reachable: remove its entry"},
		},
		{
			name:         "listed, only imported",
			output:       scanOutput(packageFinding("GO-2026-6810", joseV3, "")),
			accepted:     acceptedList(acceptedEntry("GO-2026-6810", joseV3, "2027-03-11")),
			wantProblems: []string{"GO-2026-6810 in " + joseV3 + " is on the accepted list but not reachable: remove its entry"},
			wantNotes:    []string{"imported, not called, no fix yet: GO-2026-6810 in " + joseV3},
		},
		{
			name:         "listed, past its re-check date",
			output:       scanOutput(symbolFinding("GO-2026-6810", joseV3, "")),
			accepted:     acceptedList(acceptedEntry("GO-2026-6810", joseV3, "2026-12-10")),
			wantProblems: []string{"GO-2026-6810 in " + joseV3 + " was due for re-check on 2026-12-10: review it again and renew the date, or fix it"},
		},
		{
			name:      "listed, on its re-check date",
			output:    scanOutput(symbolFinding("GO-2026-6810", joseV3, "")),
			accepted:  acceptedList(acceptedEntry("GO-2026-6810", joseV3, "2026-12-11")),
			wantNotes: []string{"accepted: GO-2026-6810 in " + joseV3 + " (F-037, re-check by 2026-12-11): " + reason},
		},
		{
			name:         "imported, fixed",
			output:       scanOutput(packageFinding("GO-2026-7052", xnet, "v0.64.0")),
			accepted:     acceptedList(),
			wantProblems: []string{"GO-2026-7052 in " + xnet + " is in an imported package and fixed in v0.64.0: upgrade the module"},
		},
		{
			name:      "reachable, listed, no fix, within its date",
			output:    scanOutput(symbolFinding("GO-2026-6810", joseV3, "")),
			accepted:  acceptedList(acceptedEntry("GO-2026-6810", joseV3, "2027-03-11")),
			wantNotes: []string{"accepted: GO-2026-6810 in " + joseV3 + " (F-037, re-check by 2027-03-11): " + reason},
		},
		{
			name:      "imported, no fix",
			output:    scanOutput(packageFinding("GO-2026-6811", joseV3, "")),
			accepted:  acceptedList(),
			wantNotes: []string{"imported, not called, no fix yet: GO-2026-6811 in " + joseV3},
		},
		{
			name:     "required module only, fixed",
			output:   scanOutput(moduleFinding("GO-2026-5932", "golang.org/x/crypto", "v0.60.0")),
			accepted: acceptedList(),
		},
		{
			name:     "listed for another module",
			output:   scanOutput(symbolFinding("GO-2026-6810", joseV4, "")),
			accepted: acceptedList(acceptedEntry("GO-2026-6810", joseV3, "2027-03-11")),
			wantProblems: []string{
				"GO-2026-6810 in " + joseV4 + " is reachable and has no fix: review it, and accept it only with a reason checked against the code",
				"GO-2026-6810 in " + joseV3 + " is on the accepted list but not reachable: remove its entry",
			},
		},
		{
			// govulncheck writes the levels shallow to deep; the merge must not
			// depend on that order, so the deepest comes first here.
			name: "one advisory at every level, deepest first",
			output: scanOutput(
				symbolFinding("GO-2026-6810", joseV3, ""),
				packageFinding("GO-2026-6810", joseV3, ""),
				moduleFinding("GO-2026-6810", joseV3, ""),
			),
			accepted:  acceptedList(acceptedEntry("GO-2026-6810", joseV3, "2027-03-11")),
			wantNotes: []string{"accepted: GO-2026-6810 in " + joseV3 + " (F-037, re-check by 2027-03-11): " + reason},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := judge(t, tt.output, tt.accepted)
			if !slices.Equal(v.problems, tt.wantProblems) {
				t.Errorf("problems:\n got %q\nwant %q", v.problems, tt.wantProblems)
			}
			if !slices.Equal(v.notes, tt.wantNotes) {
				t.Errorf("notes:\n got %q\nwant %q", v.notes, tt.wantNotes)
			}
		})
	}
}
