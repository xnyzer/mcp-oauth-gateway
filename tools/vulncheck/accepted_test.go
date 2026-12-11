package main

import (
	"strings"
	"testing"
)

// -- The accepted list (AC-3) ---------------------------------------------------

func TestReadAcceptedRefuses(t *testing.T) {
	valid := acceptedEntry("GO-2026-6810", joseV3, "2027-03-11")
	// listWith is a list holding the valid entry with from replaced by to.
	listWith := func(from, to string) string {
		return acceptedList(strings.Replace(valid, from, to, 1))
	}
	tests := []struct {
		name     string
		accepted string
		wantErr  string
	}{
		{"not JSON", "nope", "invalid character"},
		{"null", "null", "not a JSON array"},
		{"an object", "{}", "cannot unmarshal object"},
		{"data after the array", acceptedList(valid) + " []", "data after the JSON array"},
		{"unknown field", listWith(`"id"`, `"note":"x","id"`), `unknown field "note"`},
		{"no id", listWith(`"GO-2026-6810"`, `""`), "entry 1: no id"},
		{"no module", listWith(`"`+joseV3+`"`, `""`), "entry 1: no module"},
		{"no reason", listWith(`"`+reason+`"`, `""`), "entry 1: no reason"},
		{"no feature", listWith(`"F-037"`, `""`), `entry 1: feature "" is not an F-number`},
		{"feature not an F-number", listWith(`"F-037"`, `"F-37"`), `entry 1: feature "F-37" is not an F-number`},
		{"no recheck date", listWith(`"2027-03-11"`, `""`), `entry 1: recheck "" is not a date`},
		{"recheck not a date", listWith(`"2027-03-11"`, `"2027-13-01"`), `entry 1: recheck "2027-13-01" is not a date`},
		{"listed twice", acceptedList(valid, valid), "entry 2: GO-2026-6810 in " + joseV3 + " is listed twice"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := readAccepted(strings.NewReader(tt.accepted))
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("err = %v, want one saying %q", err, tt.wantErr)
			}
		})
	}
}

func TestReadAcceptedTakesAnEmptyList(t *testing.T) {
	list, err := readAccepted(strings.NewReader("[]"))
	if err != nil || len(list) != 0 {
		t.Fatalf("readAccepted([]) = %v, %v; want an empty list", list, err)
	}
}
