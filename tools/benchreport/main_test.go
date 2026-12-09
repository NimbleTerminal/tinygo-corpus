package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPartialPackage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "run.txt")
	data := "cpu: host\nrequested toolchain: go\ntoolchain: go version go1.26\nbenchmark procs: 1\npackage: pkg\ncpu: guest\nBenchmarkCase/input-8 3 123 ns/op\nFAILED: pkg (go)\n"
	if err := os.WriteFile(path, []byte(data), 0644); err != nil {
		t.Fatal(err)
	}
	r, err := parse(path)
	if err != nil {
		t.Fatal(err)
	}
	sample := r.Toolchains[0].Packages[0].Samples[0]
	if r.CPU != "host" || sample.Name != "BenchmarkCase/input-8" || sample.CPUs != 1 {
		t.Fatalf("cpu %q sample %+v", r.CPU, sample)
	}
	s := buildSummary(r)
	if len(s.Packages) != 1 || len(s.Packages[0].Rows) != 1 || len(s.Failures) != 1 {
		t.Fatalf("packages %d failures %d", len(s.Packages), len(s.Failures))
	}
}
