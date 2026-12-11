package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"time"
)

// -- Accepted list ------------------------------------------------------------

// entry is one reviewed finding in the accepted list.
type entry struct {
	ID      string `json:"id"`
	Module  string `json:"module"`
	Feature string `json:"feature"`
	Reason  string `json:"reason"`
	Recheck string `json:"recheck"`
}

// acceptance is an entry whose fields have been checked, with its re-check
// date parsed.
type acceptance struct {
	entry
	recheck time.Time
}

// featureNumber matches the F-number of the feature that reviewed a finding.
var featureNumber = regexp.MustCompile(`^F-[0-9]{3}[a-z]?$`)

// readAccepted reads the accepted list: a JSON array of entries, each field
// required, no unknown field, no key twice.
func readAccepted(r io.Reader) (map[key]acceptance, error) {
	entries, err := decodeEntries(r)
	if err != nil {
		return nil, err
	}
	accepted := make(map[key]acceptance, len(entries))
	for i, e := range entries {
		a, err := validate(e)
		if err != nil {
			return nil, fmt.Errorf("entry %d: %w", i+1, err)
		}
		k := key{id: e.ID, module: e.Module}
		if _, ok := accepted[k]; ok {
			return nil, fmt.Errorf("entry %d: %s in %s is listed twice", i+1, e.ID, e.Module)
		}
		accepted[k] = a
	}
	return accepted, nil
}

func decodeEntries(r io.Reader) ([]entry, error) {
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	var entries []entry
	if err := dec.Decode(&entries); err != nil {
		return nil, err
	}
	if entries == nil {
		return nil, errors.New("not a JSON array")
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return nil, errors.New("data after the JSON array")
	}
	return entries, nil
}

func validate(e entry) (acceptance, error) {
	switch {
	case e.ID == "":
		return acceptance{}, errors.New("no id")
	case e.Module == "":
		return acceptance{}, errors.New("no module")
	case e.Reason == "":
		return acceptance{}, errors.New("no reason")
	case !featureNumber.MatchString(e.Feature):
		return acceptance{}, fmt.Errorf("feature %q is not an F-number", e.Feature)
	}
	recheck, err := time.Parse(time.DateOnly, e.Recheck)
	if err != nil {
		return acceptance{}, fmt.Errorf("recheck %q is not a date (YYYY-MM-DD)", e.Recheck)
	}
	return acceptance{entry: e, recheck: recheck}, nil
}
