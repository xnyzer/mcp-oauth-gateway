package main

import (
	"cmp"
	"fmt"
	"io"
	"slices"
	"time"
)

// -- Decision -----------------------------------------------------------------

// verdict is the check's answer: what passes, with why, and what fails, with
// what to do about it.
type verdict struct {
	notes    []string
	problems []string
}

// checker judges findings against the accepted list on a given day.
type checker struct {
	accepted map[key]acceptance
	today    time.Time
	verdict
}

// evaluate judges every finding, then every entry that no reachable finding
// stands behind. An entry is valid through its re-check date, in UTC.
func evaluate(findings map[key]finding, accepted map[key]acceptance, now time.Time) verdict {
	year, month, day := now.UTC().Date()
	c := checker{accepted: accepted, today: time.Date(year, month, day, 0, 0, 0, 0, time.UTC)}
	for _, k := range sortedKeys(findings) {
		c.judge(k, findings[k])
	}
	for _, k := range sortedKeys(accepted) {
		if findings[k].level != levelSymbol {
			c.fail("%s in %s is on the accepted list but not reachable: remove its entry", k.id, k.module)
		}
	}
	return c.verdict
}

func (c *checker) judge(k key, f finding) {
	switch f.level {
	case levelSymbol:
		c.judgeReachable(k, f)
	case levelPackage:
		if f.fixed != "" {
			c.fail("%s in %s is in an imported package and fixed in %s: upgrade the module", k.id, k.module, f.fixed)
			return
		}
		c.note("imported, not called, no fix yet: %s in %s", k.id, k.module)
	case levelModule:
		// A required module whose vulnerable packages the build does not
		// import: nothing that ships contains the code.
	}
}

func (c *checker) judgeReachable(k key, f finding) {
	a, isListed := c.accepted[k]
	switch {
	case f.fixed != "" && isListed:
		c.fail("%s in %s is reachable and fixed in %s: upgrade the module and remove its entry", k.id, k.module, f.fixed)
	case f.fixed != "":
		c.fail("%s in %s is reachable and fixed in %s: upgrade the module", k.id, k.module, f.fixed)
	case !isListed:
		c.fail("%s in %s is reachable and has no fix: review it, and accept it only with a reason checked against the code", k.id, k.module)
	case c.today.After(a.recheck):
		c.fail("%s in %s was due for re-check on %s: review it again and renew the date, or fix it", k.id, k.module, a.Recheck)
	default:
		c.note("accepted: %s in %s (%s, re-check by %s): %s", k.id, k.module, a.Feature, a.Recheck, a.Reason)
	}
}

func (c *checker) fail(format string, args ...any) {
	c.problems = append(c.problems, fmt.Sprintf(format, args...))
}

func (c *checker) note(format string, args ...any) {
	c.notes = append(c.notes, fmt.Sprintf(format, args...))
}

// write prints the notes, then the problems, then a summary line.
func (v verdict) write(w io.Writer) error {
	for _, n := range v.notes {
		if _, err := fmt.Fprintln(w, n); err != nil {
			return err
		}
	}
	for _, p := range v.problems {
		if _, err := fmt.Fprintln(w, "FAIL:", p); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintf(w, "vulncheck: %d problem(s)\n", len(v.problems))
	return err
}

// sortedKeys returns the keys of m in a stable order, so the report is the
// same on every run.
func sortedKeys[V any](m map[key]V) []key {
	keys := make([]key, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, func(a, b key) int {
		return cmp.Or(cmp.Compare(a.id, b.id), cmp.Compare(a.module, b.module))
	})
	return keys
}
