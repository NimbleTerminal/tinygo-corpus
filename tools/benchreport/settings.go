package main

import (
	"slices"
	"strings"
)

// ToolchainSettings are the flags every package of one toolchain was built
// and run with. Flags set for only some packages (such as -stack-size from
// corpus.yaml) are left out; the full commands are in the run details.
type ToolchainSettings struct {
	Name  string
	Build []string // e.g. -tags=noasm -gc=boehm -opt=2
	Run   []string // e.g. -test.benchtime=100x -test.count=5
}

// runFlags are the test-binary flags that change what is measured.
var runFlags = []string{"-test.benchtime=", "-test.count=", "-test.cpu="}

// commandFlags splits a recorded command into its build flags (without
// -c and -o) and the run flags listed in runFlags.
func commandFlags(cmd string) (build, run []string) {
	buildPart, runPart, _ := strings.Cut(cmd, " && ")
	fields := strings.Fields(buildPart)
	if i := slices.Index(fields, "test"); i >= 0 {
		fields = fields[i+1:]
	}
	for i := 0; i < len(fields); i++ {
		switch f := fields[i]; {
		case f == "-c":
		case f == "-o":
			i++
		case strings.HasPrefix(f, "-"):
			build = append(build, f)
		}
	}
	for _, f := range strings.Fields(runPart) {
		if slices.ContainsFunc(runFlags, func(p string) bool { return strings.HasPrefix(f, p) }) {
			run = append(run, f)
		}
	}
	return build, run
}

// shared keeps the flags of first that every other list also has.
func shared(first []string, rest [][]string) []string {
	var out []string
	for _, f := range first {
		if !slices.ContainsFunc(rest, func(l []string) bool { return !slices.Contains(l, f) }) {
			out = append(out, f)
		}
	}
	return out
}

// toolchainSettings returns each toolchain's shared flags, and whether any
// TinyGo build was optimized with something other than its default -opt=z.
func toolchainSettings(r Run, names []string) (settings []ToolchainSettings, speedOpt bool) {
	for i, t := range r.Toolchains {
		var builds, runs [][]string
		for _, p := range t.Packages {
			if p.Command == "" {
				continue
			}
			b, rn := commandFlags(p.Command)
			builds, runs = append(builds, b), append(runs, rn)
		}
		ts := ToolchainSettings{Name: names[i]}
		if len(builds) > 0 {
			ts.Build = shared(builds[0], builds[1:])
			ts.Run = shared(runs[0], runs[1:])
		}
		if strings.HasPrefix(t.Version, "tinygo ") {
			for _, f := range ts.Build {
				if strings.HasPrefix(f, "-opt=") && f != "-opt=z" {
					speedOpt = true
				}
			}
		}
		settings = append(settings, ts)
	}
	return settings, speedOpt
}
