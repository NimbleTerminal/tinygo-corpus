package main

import (
	"slices"
	"strings"
	"testing"
)

const (
	goCmd     = `/usr/local/go/bin/go test -c -o /tmp/x/bench.test -tags=noasm && /tmp/x/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem -test.cpu=1 `
	tinyCmdA  = `/opt/tinygo/bin/tinygo test -c -o /tmp/x/bench.test -tags=noasm -gc=boehm -opt=2 && /tmp/x/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem `
	tinyCmdB  = `/opt/tinygo/bin/tinygo test -c -o /tmp/x/bench.test -tags=noasm -gc=boehm -opt=2 -stack-size=256KB && /tmp/x/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=5 -test.benchmem `
	tinyCmdOz = `/opt/tinygo/bin/tinygo test -c -o /tmp/x/bench.test -gc=precise && /tmp/x/bench.test -test.run=\^\$ -test.bench=. -test.benchtime=100x -test.count=3 -test.benchmem `
)

func withCmd(p Package, cmd string) Package { p.Command = cmd; return p }

func settingsRun(tinyA, tinyB string) Run {
	return Run{Toolchains: []Toolchain{
		goTC(withCmd(pkg("mods/a", nil), goCmd), withCmd(pkg("mods/b", nil), goCmd)),
		tinyTC(withCmd(pkg("mods/a", nil), tinyA), withCmd(pkg("mods/b", nil), tinyB)),
	}}
}

func TestSettingsSharedFlags(t *testing.T) {
	s := buildSummary(settingsRun(tinyCmdA, tinyCmdB))
	if len(s.Settings) != 2 {
		t.Fatalf("settings: %+v", s.Settings)
	}
	g, tg := s.Settings[0], s.Settings[1]
	if g.Name != "Go 1.27.4" || !slices.Equal(g.Build, []string{"-tags=noasm"}) {
		t.Errorf("go build settings: %+v", g)
	}
	if !slices.Equal(g.Run, []string{"-test.benchtime=100x", "-test.count=5", "-test.cpu=1"}) {
		t.Errorf("go run settings: %v", g.Run)
	}
	// -stack-size is set for one package only, so it is not a toolchain-wide setting.
	if !slices.Equal(tg.Build, []string{"-tags=noasm", "-gc=boehm", "-opt=2"}) {
		t.Errorf("tinygo build settings: %v", tg.Build)
	}
	if !slices.Equal(tg.Run, []string{"-test.benchtime=100x", "-test.count=5"}) {
		t.Errorf("tinygo run settings: %v", tg.Run)
	}
	if !s.SpeedOpt {
		t.Error("-opt=2 not flagged")
	}
}

func TestSettingsDefaultOpt(t *testing.T) {
	s := buildSummary(settingsRun(tinyCmdOz, tinyCmdOz))
	if s.SpeedOpt {
		t.Error("a TinyGo build without -opt flagged as speed-optimized")
	}
	if !slices.Equal(s.Settings[1].Build, []string{"-gc=precise"}) {
		t.Errorf("tinygo build settings: %v", s.Settings[1].Build)
	}
}

func TestSettingsShown(t *testing.T) {
	s := buildSummary(settingsRun(tinyCmdA, tinyCmdB))
	h, err := renderHTML(s)
	if err != nil {
		t.Fatal(err)
	}
	m, err := renderMarkdown(s)
	if err != nil {
		t.Fatal(err)
	}
	for name, out := range map[string]string{"html": string(h), "markdown": string(m)} {
		for _, want := range []string{"Settings", "-tags=noasm -gc=boehm -opt=2", "-test.benchtime=100x -test.count=5", "TinyGo's default is -opt=z", "-stack-size"} {
			if !strings.Contains(out, want) {
				t.Errorf("%s lacks %q", name, want)
			}
		}
	}
	nodefault, err := renderMarkdown(buildSummary(settingsRun(tinyCmdOz, tinyCmdOz)))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(nodefault), "TinyGo's default is -opt=z") {
		t.Error("speed note shown for a default-opt run")
	}
}

func TestSiteListsSettings(t *testing.T) {
	dir := t.TempDir()
	writeRun(t, dir, "20261209T081700Z", settingsRun(tinyCmdA, tinyCmdB))
	if _, err := buildSite(dir, ""); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(readSite(t, dir, "runs.html"), "-gc=boehm -opt=2") {
		t.Error("run list lacks the TinyGo build settings")
	}
}
