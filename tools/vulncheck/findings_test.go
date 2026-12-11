package main

import (
	"strings"
	"testing"
)

// -- Input the check cannot trust (AC-3) --------------------------------------

func TestReadFindingsRefuses(t *testing.T) {
	tests := []struct {
		name    string
		output  string
		wantErr string
	}{
		{"empty output", "", errNoConfig.Error()},
		{"config only, as after a failed load", configRecord, errNoSBOM.Error()},
		{"not JSON", "govulncheck: loading packages failed", "invalid character"},
		{"cut off", configRecord + "\n" + sbomRecord + "\n" + `{"finding":{"osv":`, "unexpected EOF"},
		{"package scan level", strings.Replace(configRecord, `"symbol"`, `"package"`, 1) + sbomRecord, `scan level "package", want "symbol"`},
		{"finding without a trace", scanOutput(`{"finding":{"osv":"GO-2026-6810"}}`), `finding "GO-2026-6810" without an advisory, a trace or a module`},
		{"finding without an advisory", scanOutput(findingRecord("", "", `{"module":"x"}`)), `finding "" without an advisory, a trace or a module`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := readFindings(strings.NewReader(tt.output))
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("err = %v, want one saying %q", err, tt.wantErr)
			}
		})
	}
}
