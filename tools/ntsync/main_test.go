package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"go.yaml.in/yaml/v3"
)

func put(t *testing.T, dir, name, data string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(data), 0644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestManifestPaths(t *testing.T) {
	for _, entry := range []string{"name: ..", "name: a/b", "packages: [{pkg: ../outside}]", "extra: [/outside]"} {
		m := put(t, t.TempDir(), "corpus.yaml", "modules:\n- repo: org/repo\n  ref: main\n  "+entry+"\n")
		if _, err := load(m); err == nil {
			t.Errorf("accepted %q", entry)
		}
	}
}

func TestLocalReplaces(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, "sub/go.mod", "module m\nreplace (\n example.org/x => \"../with space\"\n)\n")
	got, err := localReplaces(dir, "sub")
	if err != nil || got["example.org/x"] != "with space" {
		t.Fatalf("got %v, %v", got, err)
	}
	put(t, dir, "go.mod", "module m\nreplace example.org/x => ../outside\n")
	if _, err := localReplaces(dir, "."); err == nil {
		t.Fatal("accepted external replacement")
	}
}

func TestSnapshotRefresh(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src")
	dst := filepath.Join(dir, "mods")
	put(t, src, "m/go.mod", "module example.org/m\n")
	put(t, src, "m/m.go", "package m\nimport _ \"embed\"\n//go:embed all:data/*.txt\nvar data string\n")
	put(t, src, "m/data/file.txt", "fixture")
	put(t, dst, "removed/CORPUS_SOURCE.txt", "repo: org/removed\n")
	m := Manifest{Modules: []Module{{Repo: "org/m", Ref: "main", Packages: []Package{{Pkg: "."}}}}}
	put(t, dst, ".sync-orphan/new/file", "partial")
	if err := os.Symlink("m.go", filepath.Join(src, "m", "CLAUDE.md")); err != nil {
		t.Fatal(err)
	}
	if err := runSync(&m, "", src, dst); err != nil {
		t.Fatal(err)
	}
	if !fileExists(filepath.Join(dst, "m/data/file.txt")) || fileExists(filepath.Join(dst, "removed")) {
		t.Fatal("snapshot tree mismatch")
	}
	if fileExists(filepath.Join(dst, ".sync-orphan")) || fileExists(filepath.Join(dst, "m/CLAUDE.md")) {
		t.Fatal("unexpected staged or symlinked file")
	}
	if err := os.Symlink("file.txt", filepath.Join(src, "m/data/link.txt")); err != nil {
		t.Fatal(err)
	}
	if err := runSync(&m, "", src, dst); err == nil {
		t.Fatal("accepted embedded symlink")
	}
	if err := os.Remove(filepath.Join(src, "m/data/link.txt")); err != nil {
		t.Fatal(err)
	}
	m.Modules[0].Extra = []string{"absent"}
	if err := runSync(&m, "", src, dst); err == nil || !fileExists(filepath.Join(dst, "m/data/file.txt")) {
		t.Fatal("failed refresh did not retain previous snapshot")
	}
	info, err := scanDir(filepath.Join(src, "m"))
	if err != nil || !slices.Contains(info.embeds, "data/*.txt") {
		t.Fatalf("embeds %v: %v", info.embeds, err)
	}
}

func TestSnippetYAML(t *testing.T) {
	p := Package{Pkg: ".", Skip: "Test: value # hi", SkipWASI: "true", StacksizeWASI: "256kb"}
	b, err := snippet(&Manifest{Modules: []Module{{Repo: "org/r", Packages: []Package{p}}}})
	if err != nil {
		t.Fatal(err)
	}
	var entries []struct{ Subdirs []Package }
	if err := yaml.Unmarshal(b, &entries); err != nil {
		t.Fatal(err)
	}
	p.Pkg = "mods/r"
	if got := entries[0].Subdirs[0]; got != p {
		t.Fatalf("got %#v", got)
	}
}
