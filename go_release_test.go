package main

// Go release guard (F-038). go.mod's toolchain line names the Go release, and
// mise takes it from there. Three more places must name the same release: the
// builder image's tag in the Dockerfile (Dependabot tracks the tag), the Go
// entry of mise.lock (what CI installs) and the Go running these tests (what
// `just check` and CI really test with — F-029 found a newer one there). The
// image build only compares what the builder carries, and only where Docker
// runs; this test compares all of them on every `go test`. A place it cannot
// read fails it: a pin nobody compared never passes.

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// goReleasePin is one place that names a Go release, such as "1.27.5".
type goReleasePin struct {
	place   string
	release string
}

// goReleaseSource is a file that names the Go release and the pattern that
// finds it; the pattern's one group captures the release.
type goReleaseSource struct {
	file    string
	what    string
	form    string
	pattern *regexp.Regexp
}

var (
	goModToolchain = goReleaseSource{
		file:    "go.mod",
		what:    "toolchain line",
		form:    "toolchain go1.2.3",
		pattern: regexp.MustCompile(`(?m)^toolchain go(\d+\.\d+\.\d+)\s*$`),
	}
	// The sources that must name the release of goModToolchain.
	goReleaseFollowers = []goReleaseSource{
		{
			file:    "Dockerfile",
			what:    "golang builder tag",
			form:    "FROM golang:1.2.3-…",
			pattern: regexp.MustCompile(`(?mi)^FROM\s.*\bgolang:(\d+\.\d+\.\d+)\b`),
		},
		{
			file:    "mise.lock",
			what:    "Go entry",
			form:    `[[tools.go]] followed by version = "1.2.3"`,
			pattern: regexp.MustCompile(`(?m)^\[\[tools\.go\]\]\r?\nversion = "(\d+\.\d+\.\d+)"`),
		},
	}
)

// readGoReleasePin reads the release that source names in its file under dir.
func readGoReleasePin(dir string, source goReleaseSource) (goReleasePin, error) {
	content, err := os.ReadFile(filepath.Join(dir, source.file))
	if err != nil {
		return goReleasePin{}, fmt.Errorf("reading %s: %w", source.file, err)
	}
	match := source.pattern.FindSubmatch(content)
	if match == nil {
		return goReleasePin{}, fmt.Errorf("%s: found no %s of the form %s", source.file, source.what, source.form)
	}
	place := fmt.Sprintf("%s (%s)", source.file, source.what)
	return goReleasePin{place: place, release: string(match[1])}, nil
}

// readGoReleasePins reads go.mod's release and every pin that must follow it;
// the error names each place it could not read.
func readGoReleasePins(dir string) (goReleasePin, []goReleasePin, error) {
	goMod, err := readGoReleasePin(dir, goModToolchain)
	errs := []error{err}
	pins := make([]goReleasePin, 0, len(goReleaseFollowers))
	for _, source := range goReleaseFollowers {
		pin, err := readGoReleasePin(dir, source)
		errs = append(errs, err)
		pins = append(pins, pin)
	}
	return goMod, pins, errors.Join(errs...)
}

// runningGoRelease is the release of the Go running the tests. runtime.Version
// reads "go1.27.5", followed by " X:…" when an experiment is on.
func runningGoRelease() goReleasePin {
	version := strings.Fields(runtime.Version())[0]
	return goReleasePin{place: "the Go running the tests", release: strings.TrimPrefix(version, "go")}
}

// goReleaseMismatches describes every pin that names another release than goMod.
func goReleaseMismatches(goMod goReleasePin, pins []goReleasePin) []string {
	var mismatches []string
	for _, pin := range pins {
		if pin.release != goMod.release {
			mismatches = append(mismatches, fmt.Sprintf("%s names %s, %s names %s",
				pin.place, pin.release, goMod.place, goMod.release))
		}
	}
	return mismatches
}

func TestGoReleasePinsMatchGoMod(t *testing.T) {
	goMod, pins, err := readGoReleasePins(".")
	require.NoError(t, err, "a Go release pin this guard cannot read never passes")
	mismatches := goReleaseMismatches(goMod, append(pins, runningGoRelease()))
	require.Emptyf(t, mismatches, "the Go release pins disagree — move the builder's tag and digest "+
		"with go.mod's toolchain line, then run mise lock go and mise install (CODING-STANDARDS §11):\n%s",
		strings.Join(mismatches, "\n"))
}

func TestGoReleaseMismatches(t *testing.T) {
	goMod := goReleasePin{place: "go.mod (toolchain line)", release: "1.27.5"}
	tag := func(release string) goReleasePin {
		return goReleasePin{place: "Dockerfile (golang builder tag)", release: release}
	}
	lock := func(release string) goReleasePin {
		return goReleasePin{place: "mise.lock (Go entry)", release: release}
	}
	running := func(release string) goReleasePin {
		return goReleasePin{place: "the Go running the tests", release: release}
	}
	const tagDiffers = "Dockerfile (golang builder tag) names 1.27.6, go.mod (toolchain line) names 1.27.5"
	const lockDiffers = "mise.lock (Go entry) names 1.27.4, go.mod (toolchain line) names 1.27.5"
	const runningDiffers = "the Go running the tests names 1.28.0, go.mod (toolchain line) names 1.27.5"

	cases := []struct {
		name string
		pins []goReleasePin
		want []string
	}{
		{"all agree", []goReleasePin{tag("1.27.5"), lock("1.27.5"), running("1.27.5")}, nil},
		{"builder tag differs", []goReleasePin{tag("1.27.6"), lock("1.27.5"), running("1.27.5")}, []string{tagDiffers}},
		{"mise.lock differs", []goReleasePin{tag("1.27.5"), lock("1.27.4"), running("1.27.5")}, []string{lockDiffers}},
		{"running Go differs", []goReleasePin{tag("1.27.5"), lock("1.27.5"), running("1.28.0")}, []string{runningDiffers}},
		{"all differ", []goReleasePin{tag("1.27.6"), lock("1.27.4"), running("1.28.0")},
			[]string{tagDiffers, lockDiffers, runningDiffers}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, goReleaseMismatches(goMod, tc.pins))
		})
	}
}

func TestReadGoReleasePins(t *testing.T) {
	const (
		goMod      = "module example\n\ngo 1.27.0\n\ntoolchain go1.27.5\n"
		dockerfile = "FROM --platform=$BUILDPLATFORM golang:1.27.5-bookworm@sha256:0 AS builder\n" +
			"FROM gcr.io/distroless/static-debian12:nonroot\n"
		miseLock = "[[tools.go]]\nversion = \"1.27.5\"\nbackend = \"core:go\"\n\n" +
			"[[tools.just]]\nversion = \"1.59.0\"\n"
	)
	cases := []struct {
		name                        string
		goMod, dockerfile, miseLock string
		wantErr                     string
	}{
		{"all readable", goMod, dockerfile, miseLock, ""},
		{"go.mod without toolchain line", "module example\n\ngo 1.27.5\n", dockerfile, miseLock,
			"go.mod: found no toolchain line of the form toolchain go1.2.3"},
		{"Dockerfile without golang builder", goMod, "FROM alpine:3.22\n", miseLock,
			"Dockerfile: found no golang builder tag of the form FROM golang:1.2.3-…"},
		{"mise.lock without Go entry", goMod, dockerfile, "[[tools.just]]\nversion = \"1.59.0\"\n",
			`mise.lock: found no Go entry of the form [[tools.go]] followed by version = "1.2.3"`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := writeGoReleaseFixture(t, tc.goMod, tc.dockerfile, tc.miseLock)
			goModPin, pins, err := readGoReleasePins(dir)
			if tc.wantErr != "" {
				require.EqualError(t, err, tc.wantErr)
				return
			}
			require.NoError(t, err)
			require.Equal(t, "1.27.5", goModPin.release)
			require.Equal(t, []string{"1.27.5", "1.27.5"}, []string{pins[0].release, pins[1].release})
		})
	}
}

func TestReadGoReleasePinsNamesEveryMissingFile(t *testing.T) {
	_, _, err := readGoReleasePins(t.TempDir())
	require.Error(t, err)
	for _, file := range []string{"go.mod", "Dockerfile", "mise.lock"} {
		require.ErrorContains(t, err, "reading "+file+":")
	}
}

// writeGoReleaseFixture writes the three files that name the Go release into a
// fresh directory.
func writeGoReleaseFixture(t *testing.T, goMod, dockerfile, miseLock string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range map[string]string{"go.mod": goMod, "Dockerfile": dockerfile, "mise.lock": miseLock} {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600))
	}
	return dir
}
