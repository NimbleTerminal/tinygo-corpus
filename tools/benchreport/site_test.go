package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeRun archives r as runs/<stamp>/bench.json under dir.
func writeRun(t *testing.T, dir, stamp string, r Run) {
	t.Helper()
	r.Timestamp = stamp
	b, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	putFile(t, filepath.Join(dir, "runs", stamp), "bench.json", string(b))
}

func putFile(t *testing.T, dir, name, data string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0644); err != nil {
		t.Fatal(err)
	}
}

func readSite(t *testing.T, dir, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func incompleteRun() Run {
	return Run{Toolchains: []Toolchain{
		goTC(pkg("mods/a", nil, samples("BenchmarkX", 3, ns(100)))),
		{Name: "/opt/tinygo-dev/bin/tinygo", Failure: "Unavailable toolchain: /opt/tinygo-dev/bin/tinygo"},
	}}
}

func TestStampTime(t *testing.T) {
	if got := stampTime("20261209T174704Z"); got != "2026-12-09 17:47 UTC" {
		t.Errorf("got %q", got)
	}
	if got := stampTime("odd"); got != "odd" {
		t.Errorf("got %q", got)
	}
}

func TestIsGood(t *testing.T) {
	if !isGood(scorecardRun()) {
		t.Error("complete run not good")
	}
	if isGood(Run{Toolchains: []Toolchain{goTC(pkg("mods/a", nil, samples("BenchmarkX", 3, ns(1))))}}) {
		t.Error("single toolchain counted as good")
	}
	if isGood(Run{Toolchains: []Toolchain{goTC(pkg("mods/a", nil, samples("BenchmarkX", 3, ns(1)))), tinyTC(pkg("mods/a", nil))}}) {
		t.Error("toolchain without samples counted as good")
	}
}

func TestSiteOrderAndIndex(t *testing.T) {
	dir := t.TempDir()
	for _, s := range []string{"20261202T081700Z", "20261209T081700Z", "20261209T150000Z"} {
		writeRun(t, dir, s, scorecardRun())
	}
	if _, err := buildSite(dir, ""); err != nil {
		t.Fatal(err)
	}
	list := readSite(t, dir, "runs.html")
	a, b, c := strings.Index(list, "20261209T150000Z"), strings.Index(list, "20261209T081700Z"), strings.Index(list, "20261202T081700Z")
	if !(a >= 0 && a < b && b < c) {
		t.Errorf("run order: %d %d %d", a, b, c)
	}
	index := readSite(t, dir, "index.html")
	if !strings.Contains(index, "20261209T150000Z") || !strings.Contains(index, `href="runs.html"`) {
		t.Error("index is not the newest run with a link to the list")
	}
	if !strings.Contains(readSite(t, dir, "runs/20261202T081700Z/bench.html"), `href="../../runs.html"`) {
		t.Error("archived report lacks the run-list link")
	}
	if _, err := os.Stat(filepath.Join(dir, ".nojekyll")); err != nil {
		t.Error(".nojekyll missing")
	}
}

func TestSiteIncompleteLatest(t *testing.T) {
	dir := t.TempDir()
	writeRun(t, dir, "20261202T081700Z", scorecardRun())
	writeRun(t, dir, "20261209T081700Z", incompleteRun())
	if _, err := buildSite(dir, ""); err != nil {
		t.Fatal(err)
	}
	index := readSite(t, dir, "index.html")
	for _, want := range []string{"20261202T081700Z", "The latest run, 2026-12-09 08:17 UTC, was incomplete.", `href="runs/20261209T081700Z/bench.html"`} {
		if !strings.Contains(index, want) {
			t.Errorf("index missing %q", want)
		}
	}
	if n := strings.Count(readSite(t, dir, "runs.html"), ">incomplete<"); n != 1 {
		t.Errorf("incomplete labels: %d", n)
	}
}

func TestSiteNoGoodRun(t *testing.T) {
	dir := t.TempDir()
	writeRun(t, dir, "20261209T081700Z", incompleteRun())
	if _, err := buildSite(dir, ""); err != nil {
		t.Fatal(err)
	}
	index := readSite(t, dir, "index.html")
	if !strings.Contains(index, "No complete run yet.") || !strings.Contains(index, "20261209T081700Z") {
		t.Error("index for an all-incomplete site")
	}
}

func TestSiteSkipsCorrupt(t *testing.T) {
	dir := t.TempDir()
	writeRun(t, dir, "20261202T081700Z", scorecardRun())
	putFile(t, filepath.Join(dir, "runs", "20261209T081700Z"), "bench.json", "{")
	if err := os.MkdirAll(filepath.Join(dir, "runs", "20261210T000000Z"), 0755); err != nil {
		t.Fatal(err)
	}
	warnings, err := buildSite(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(warnings) != 2 || !strings.HasPrefix(warnings[0], "skipping runs/") || !strings.HasPrefix(warnings[1], "skipping runs/") {
		t.Errorf("warnings %q", warnings)
	}
	if !strings.Contains(readSite(t, dir, "index.html"), "20261202T081700Z") {
		t.Error("index does not show the good run")
	}
}

func TestSiteEmpty(t *testing.T) {
	if _, err := buildSite(t.TempDir(), ""); err == nil || !strings.Contains(err.Error(), "no runs under") {
		t.Errorf("err = %v", err)
	}
}

func TestSiteVerdicts(t *testing.T) {
	r, err := parse("testdata/fixture.txt")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	writeRun(t, dir, "20261209T120000Z", r)
	if _, err := buildSite(dir, ""); err != nil {
		t.Fatal(err)
	}
	list := readSite(t, dir, "runs.html")
	for _, want := range []string{"TinyGo 0.44.0:", "binary", "4.0× smaller"} {
		if !strings.Contains(list, want) {
			t.Errorf("runs.html missing %q", want)
		}
	}
}

func TestSiteOneToolchainMissing(t *testing.T) {
	r := scorecardRun()
	r.Toolchains = append(r.Toolchains, Toolchain{Name: "/opt/tinygo-dev/bin/tinygo", Failure: "Unavailable toolchain: /opt/tinygo-dev/bin/tinygo"})
	dir := t.TempDir()
	writeRun(t, dir, "20261202T081700Z", scorecardRun())
	writeRun(t, dir, "20261209T081700Z", r)
	if _, err := buildSite(dir, ""); err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(readSite(t, dir, "runs.html"), ">incomplete<"); n != 1 {
		t.Errorf("incomplete labels: %d", n)
	}
	index := readSite(t, dir, "index.html")
	if !strings.Contains(index, "20261209T081700Z") || strings.Contains(index, "was incomplete") {
		t.Error("a run with Go and one TinyGo should still be the front page, without a notice")
	}
}

func TestSiteRunDate(t *testing.T) {
	dir := t.TempDir()
	writeRun(t, dir, "20261202T081700Z", scorecardRun())
	writeRun(t, dir, "20261209T081700Z", incompleteRun())
	if _, err := buildSite(dir, ""); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(readSite(t, dir, "index.html"), "Run of 2026-12-02 08:17 UTC") {
		t.Error("front page does not name the date of the run it shows")
	}
	if !strings.Contains(readSite(t, dir, "runs/20261209T081700Z/bench.html"), "Run of 2026-12-09 08:17 UTC") {
		t.Error("archived page does not name its run date")
	}
}

func TestSiteHomeLink(t *testing.T) {
	dir := t.TempDir()
	writeRun(t, dir, "20261209T081700Z", scorecardRun())
	const home = "https://github.com/example/corpus"
	if _, err := buildSite(dir, home); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"index.html", "runs.html", "runs/20261209T081700Z/bench.html"} {
		if !strings.Contains(readSite(t, dir, name), `href="`+home+`"`) {
			t.Errorf("%s lacks the project home link", name)
		}
	}
}

func TestSiteNoHomeLink(t *testing.T) {
	dir := t.TempDir()
	writeRun(t, dir, "20261209T081700Z", scorecardRun())
	if _, err := buildSite(dir, ""); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"index.html", "runs.html"} {
		if strings.Contains(readSite(t, dir, name), "Project home") {
			t.Errorf("%s has a home link with no URL", name)
		}
	}
}

func TestSiteCIBadge(t *testing.T) {
	dir := t.TempDir()
	writeRun(t, dir, "20261209T081700Z", scorecardRun())
	const home = "https://github.com/example/corpus"
	if _, err := buildSite(dir, home); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"index.html", "runs.html", "runs/20261209T081700Z/bench.html"} {
		page := readSite(t, dir, name)
		for _, want := range []string{
			`src="https://github.com/example/corpus/actions/workflows/ci.yml/badge.svg?branch=main"`,
			`href="https://github.com/example/corpus/actions/workflows/ci.yml?query=branch%3Amain"`,
			`alt="Corpus tests on main"`,
		} {
			if !strings.Contains(page, want) {
				t.Errorf("%s lacks %s", name, want)
			}
		}
	}
}

func TestSiteNoBadgeOffGitHub(t *testing.T) {
	dir := t.TempDir()
	writeRun(t, dir, "20261209T081700Z", scorecardRun())
	if _, err := buildSite(dir, "https://example.com/corpus"); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(readSite(t, dir, "index.html"), "badge.svg") {
		t.Error("badge shown for a home that is not on GitHub")
	}
}
