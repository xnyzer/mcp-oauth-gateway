package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

// -- govulncheck output -------------------------------------------------------

// level is how deep govulncheck found a vulnerability in the build.
type level int

const (
	levelModule  level = iota // a required module; no vulnerable package imported
	levelPackage              // a vulnerable package imported; no vulnerable symbol called
	levelSymbol               // a vulnerable symbol reachable from the code
)

const scanLevelSymbol = "symbol"

// key identifies a finding: one advisory in one module.
type key struct {
	id     string
	module string
}

// finding is the deepest level govulncheck reported for a key, and the
// version that fixes it ("" when no fix exists).
type finding struct {
	level level
	fixed string
}

// message is the part of govulncheck's JSON stream this check reads; the
// stream's other records (progress, osv) are skipped.
type message struct {
	Config  *scanConfig     `json:"config"`
	SBOM    json.RawMessage `json:"SBOM"`
	Finding *rawFinding     `json:"finding"`
}

type scanConfig struct {
	ScanLevel string `json:"scan_level"`
}

type rawFinding struct {
	OSV          string  `json:"osv"`
	FixedVersion string  `json:"fixed_version"`
	Trace        []frame `json:"trace"`
}

// frame is one step of a finding's trace; the first frame is the vulnerable
// symbol, package or module itself.
type frame struct {
	Module   string `json:"module"`
	Package  string `json:"package"`
	Function string `json:"function"`
}

var (
	errNoConfig = errors.New("no config record: govulncheck did not run")
	errNoSBOM   = errors.New("no SBOM record: govulncheck stopped before it had loaded the packages")
)

// scan collects the findings of one govulncheck stream and remembers which of
// its required records it has seen.
type scan struct {
	findings  map[key]finding
	hasConfig bool
	hasSBOM   bool
}

// readFindings reads govulncheck's JSON stream. It refuses a stream without
// the config or the SBOM record — govulncheck writes the config record even
// when it fails to load the packages, the SBOM record only once it has loaded
// them — and a scan below symbol level, which cannot tell a reachable finding
// from an imported one.
func readFindings(r io.Reader) (map[key]finding, error) {
	s := scan{findings: map[key]finding{}}
	dec := json.NewDecoder(r)
	for {
		var m message
		err := dec.Decode(&m)
		if errors.Is(err, io.EOF) {
			return s.result()
		}
		if err != nil {
			return nil, err
		}
		if err := s.add(m); err != nil {
			return nil, err
		}
	}
}

func (s *scan) add(m message) error {
	if m.Config != nil {
		if m.Config.ScanLevel != scanLevelSymbol {
			return fmt.Errorf("scan level %q, want %q: reachability is unknown", m.Config.ScanLevel, scanLevelSymbol)
		}
		s.hasConfig = true
	}
	if m.SBOM != nil {
		s.hasSBOM = true
	}
	if m.Finding == nil {
		return nil
	}
	return s.addFinding(*m.Finding)
}

// addFinding merges a finding into the one already seen for its advisory and
// module: govulncheck reports a key once per level and per vulnerable symbol.
func (s *scan) addFinding(f rawFinding) error {
	if f.OSV == "" || len(f.Trace) == 0 || f.Trace[0].Module == "" {
		return fmt.Errorf("finding %q without an advisory, a trace or a module", f.OSV)
	}
	k := key{id: f.OSV, module: f.Trace[0].Module}
	merged := s.findings[k]
	merged.level = max(merged.level, levelOf(f.Trace[0]))
	if f.FixedVersion != "" {
		merged.fixed = f.FixedVersion
	}
	s.findings[k] = merged
	return nil
}

func levelOf(f frame) level {
	switch {
	case f.Function != "":
		return levelSymbol
	case f.Package != "":
		return levelPackage
	default:
		return levelModule
	}
}

func (s *scan) result() (map[key]finding, error) {
	if !s.hasConfig {
		return nil, errNoConfig
	}
	if !s.hasSBOM {
		return nil, errNoSBOM
	}
	return s.findings, nil
}
