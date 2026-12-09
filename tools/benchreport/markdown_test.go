package main

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite golden files")

func TestMarkdownGolden(t *testing.T) {
	r, err := parse("testdata/fixture.txt")
	if err != nil {
		t.Fatal(err)
	}
	got, err := renderMarkdown(buildSummary(r))
	if err != nil {
		t.Fatal(err)
	}
	if *update {
		if err := os.WriteFile("testdata/fixture.md", got, 0644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile("testdata/fixture.md")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Errorf("markdown differs from testdata/fixture.md (rerun with -update):\n%s", got)
	}
}

// copyFixture copies a testdata file into a temporary directory.
func copyFixture(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, b, 0644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestGenerateWritesAll(t *testing.T) {
	p := copyFixture(t, "fixture.txt")
	if err := generate(p); err != nil {
		t.Fatal(err)
	}
	base := strings.TrimSuffix(p, ".txt")
	for _, ext := range []string{".json", ".html", ".md"} {
		if _, err := os.Stat(base + ext); err != nil {
			t.Errorf("missing %s: %v", ext, err)
		}
	}
}

func TestOldJSON(t *testing.T) {
	p := copyFixture(t, "old.json")
	if err := generate(p); err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(strings.TrimSuffix(p, ".json") + ".md")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(md), "| — | — |") {
		t.Errorf("binary and memory not shown as —:\n%s", md)
	}
}

func TestMarkdownRunDetails(t *testing.T) {
	r, err := parse("testdata/fixture.txt")
	if err != nil {
		t.Fatal(err)
	}
	md, err := renderMarkdown(buildSummary(r))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"<details><summary>Run details</summary>", "LLVM version 22.1.4", "-gc=precise", "0123456789abcdef", "4.0 MB → 1.0 MB"} {
		if !strings.Contains(string(md), want) {
			t.Errorf("markdown missing %q", want)
		}
	}
}
