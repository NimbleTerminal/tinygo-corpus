// Command ntsync maintains the NimbleTerminal TinyGo corpus.
//
// The corpus holds trimmed snapshots of NimbleTerminal modules, pinned to a
// ref, under mods/<name>/. Each snapshot keeps the module's own go.mod and
// go.sum, the packages listed in corpus.yaml, every package they import from
// the same module (transitively, test imports included), testdata and
// go:embed targets. Import paths are unchanged, so `tinygo test` runs the
// real tests, internal ones included.
//
// Usage:
//
//	ntsync sync    [-only REGEX] [-local DIR]   refresh mods/ from corpus.yaml
//	ntsync verify                               check mods/ matches corpus.yaml
//	ntsync list                                 package dirs + skips, tab-separated
//	ntsync snippet                              the entry for tinygo-test-corpus repos.yaml
//
// -local DIR takes each module from DIR/<name> as it is on disk, uncommitted
// edits included, so you can try changes before you tag them.
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/gofrs/flock"
	"go.yaml.in/yaml/v3"
	"golang.org/x/mod/modfile"
)

// CorpusRepo is this repository as the TinyGo corpus runner names it.
const CorpusRepo = "NimbleTerminal/tinygo-corpus"

// ModsDir holds the snapshots, relative to the repository root.
const ModsDir = "mods"

type Manifest struct {
	Tags    string   `yaml:"tags,omitempty"`
	Modules []Module `yaml:"modules"`
}

type Module struct {
	Repo     string    `yaml:"repo"`            // GitHub owner/name, e.g. NimbleTerminal/ntpdf
	Ref      string    `yaml:"ref"`             // tag, branch or commit to snapshot
	Name     string    `yaml:"name,omitempty"`  // directory under mods/; default: repo name
	Extra    []string  `yaml:"extra,omitempty"` // more paths (relative to repository root) to copy
	Packages []Package `yaml:"packages"`
}

// Package mirrors a subdir entry of tinygo-test-corpus repos.yaml.
type Package struct {
	Pkg           string `yaml:"pkg"`                // relative to repository root; "." for the root
	Skip          string `yaml:"skip,omitempty"`     // -skip regexp for every target
	SkipWASI      string `yaml:"skipwasi,omitempty"` // "true" skips the package on wasip1/2, else a -skip regexp
	StacksizeWASI string `yaml:"stacksizewasi,omitempty"`
	Stacksize     string `yaml:"stacksize,omitempty"` // e.g. 64kb
}

func (m Module) name() string {
	if m.Name != "" {
		return m.Name
	}
	return path.Base(m.Repo)
}

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	cmd, args := os.Args[1], os.Args[2:]
	fl := flag.NewFlagSet(cmd, flag.ExitOnError)
	manifest := fl.String("m", "corpus.yaml", "manifest file")
	only := fl.String("only", "", "only modules whose name matches this regexp")
	local := fl.String("local", "", "take modules from DIR/<name> on disk instead of cloning")
	fl.Parse(args)

	man, err := load(*manifest)
	if err != nil {
		fatal(err)
	}
	switch cmd {
	case "sync":
		err = runSync(man, *only, *local, ModsDir)
	case "verify":
		err = runVerify(man)
	case "list":
		runList(man)
	case "snippet":
		var b []byte
		b, err = snippet(man)
		if err == nil {
			_, err = os.Stdout.Write(b)
		}
	default:
		usage()
	}
	if err != nil {
		fatal(err)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: ntsync sync|verify|list|snippet [-m corpus.yaml] [-only REGEX] [-local DIR]")
	os.Exit(2)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "ntsync:", err)
	os.Exit(1)
}

func load(file string) (*Manifest, error) {
	b, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	var m Manifest
	if err := yaml.Unmarshal(b, &m); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	seen := map[string]bool{}
	for _, mod := range m.Modules {
		if mod.Repo == "" || mod.Ref == "" {
			return nil, fmt.Errorf("%s: every module needs repo and ref", file)
		}
		name := mod.name()
		if strings.HasPrefix(name, ".sync-") || !validPath(name) || name == "." || strings.Contains(name, "/") {
			return nil, fmt.Errorf("invalid snapshot name %q", name)
		}
		for _, p := range mod.Packages {
			if !validPath(p.Pkg) {
				return nil, fmt.Errorf("invalid package path %q", p.Pkg)
			}
		}
		for _, e := range mod.Extra {
			if !validPath(e) || e == "." {
				return nil, fmt.Errorf("invalid extra path %q", e)
			}
		}
		if seen[mod.name()] {
			return nil, fmt.Errorf("%s: two modules named %q; set name:", file, mod.name())
		}
		seen[mod.name()] = true
	}
	return &m, nil
}

func validPath(s string) bool {
	return fs.ValidPath(s) && !strings.ContainsAny(s, "\\:\t\n\r") && !strings.Contains("/"+s+"/", "/.git/")
}

// ---- sync -----------------------------------------------------------------

func runSync(man *Manifest, only, local, outRoot string) error {
	var re *regexp.Regexp
	if only != "" {
		var err error
		re, err = regexp.Compile(only)
		if err != nil {
			return err
		}
	}
	tmp, err := os.MkdirTemp("", "ntsync-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)

	if err := os.MkdirAll(outRoot, 0755); err != nil {
		return err
	}
	if st, err := os.Lstat(outRoot); err != nil || !st.IsDir() {
		return fmt.Errorf("invalid snapshot directory %q", outRoot)
	}
	lock := flock.New(filepath.Join(outRoot, ".ntsync.lock"))
	if err := lock.Lock(); err != nil {
		return err
	}
	defer lock.Unlock()
	stale, err := filepath.Glob(filepath.Join(outRoot, ".sync-*"))
	if err != nil {
		return err
	}
	for _, dir := range stale {
		st, err := os.Lstat(dir)
		if err != nil {
			return err
		}
		if st.IsDir() {
			if err := os.RemoveAll(dir); err != nil {
				return err
			}
		}
	}
	stage, err := os.MkdirTemp(outRoot, ".sync-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	names := map[string]bool{}
	for _, mod := range man.Modules {
		names[mod.name()] = true
		if re != nil && !re.MatchString(mod.name()) {
			continue
		}
		var src, commit string
		if local != "" {
			src = filepath.Join(local, mod.name())
			commit = gitOut(src, "rev-parse", "HEAD") + " (local working tree)"
		} else {
			src = filepath.Join(tmp, mod.name())
			if err := clone(mod.Repo, mod.Ref, src); err != nil {
				return fmt.Errorf("%s: %w", mod.Repo, err)
			}
			commit = gitOut(src, "rev-parse", "HEAD")
		}
		dst := filepath.Join(outRoot, mod.name())
		n, warns, err := snapshot(mod, src, filepath.Join(stage, "new"), commit)
		if err != nil {
			return fmt.Errorf("%s: %w", mod.Repo, err)
		}
		old := filepath.Join(stage, "old")
		renameErr := os.Rename(dst, old)
		if renameErr != nil && !os.IsNotExist(renameErr) {
			return renameErr
		}
		if err := os.Rename(filepath.Join(stage, "new"), dst); err != nil {
			if renameErr == nil {
				if restoreErr := os.Rename(old, dst); restoreErr != nil {
					return errors.Join(err, restoreErr)
				}
			}
			return err
		}
		if err := os.RemoveAll(old); err != nil {
			return err
		}
		fmt.Printf("%-14s %-10s %3d packages kept\n", mod.name(), mod.Ref, n)
		for _, w := range warns {
			fmt.Printf("  warning: %s\n", w)
		}
	}
	if only == "" {
		entries, err := os.ReadDir(outRoot)
		if err != nil {
			return err
		}
		for _, e := range entries {
			if !e.IsDir() || names[e.Name()] {
				continue
			}
			dir := filepath.Join(outRoot, e.Name())
			if st, err := os.Lstat(filepath.Join(dir, "CORPUS_SOURCE.txt")); err == nil && st.Mode().IsRegular() {
				if err := os.RemoveAll(dir); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func clone(repo, ref, dst string) error {
	url := "https://github.com/" + repo
	// Tags and branches: a shallow clone at the ref.
	if err := run("", "git", "clone", "-q", "--depth", "1", "--branch", ref, url, dst); err == nil {
		return nil
	}
	// Commits: fetch that one commit.
	os.RemoveAll(dst)
	for _, args := range [][]string{
		{"init", "-q", dst},
		{"-C", dst, "remote", "add", "origin", url},
		{"-C", dst, "fetch", "-q", "--depth", "1", "origin", ref},
		{"-C", dst, "checkout", "-q", "FETCH_HEAD"},
	} {
		if err := run("", "git", args...); err != nil {
			return fmt.Errorf("cannot fetch ref %q: %w", ref, err)
		}
	}
	return nil
}

func run(dir, name string, args ...string) error {
	c := exec.Command(name, args...)
	c.Dir = dir
	var stderr bytes.Buffer
	c.Stderr = &stderr
	if err := c.Run(); err != nil {
		return fmt.Errorf("%s %s: %v: %s", name, strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return nil
}

func gitOut(dir string, args ...string) string {
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).Output()
	if err != nil {
		return "unknown"
	}
	return strings.TrimSpace(string(out))
}

// snapshot copies the trimmed repository from src to dst and returns how
// many package directories it kept.
//
// A repository can hold several modules (nested go.mod files). Each package
// belongs to the module of its nearest go.mod. An import is followed into
// the snapshot when it belongs to the same module, or to another module of
// the repository that the importer's go.mod replaces with a local path;
// anything else is an ordinary dependency that Go downloads.
func snapshot(mod Module, src, dst, commit string) (int, []string, error) {
	var warns []string
	required := map[string]bool{}
	onLink := func(rel string) error {
		name := path.Base(rel)
		if name == "go.mod" || name == "go.sum" || strings.HasSuffix(name, ".go") || legalFile(name) {
			return fmt.Errorf("required source is a symlink: %s", rel)
		}
		for parent := rel; parent != "."; parent = path.Dir(parent) {
			if required[parent] {
				return fmt.Errorf("embedded path is a symlink: %s", rel)
			}
		}
		if st, err := os.Stat(filepath.Join(src, rel)); err == nil && st.IsDir() {
			return nil
		}
		warns = append(warns, "skipping symlink "+rel)
		return nil
	}
	roots, err := findModules(src) // module root dir (relative, "." for top) -> module path
	if err != nil {
		return 0, nil, err
	}
	if len(roots) == 0 {
		return 0, nil, errors.New("no go.mod found")
	}
	modOf := func(dir string) string { // longest module root containing dir
		best, bestLen := "", -1
		for r := range roots {
			n := len(r)
			if r == "." {
				n = 0
			} else if dir != r && !strings.HasPrefix(dir, r+"/") {
				continue
			}
			if n > bestLen {
				best, bestLen = r, n
			}
		}
		return best
	}
	// For an import path, the repository module that would provide it.
	ownerOf := func(im string) (root string, ok bool) {
		bestLen := -1
		for r, mp := range roots {
			if (im == mp || strings.HasPrefix(im, mp+"/")) && len(mp) > bestLen {
				root, bestLen = r, len(mp)
			}
		}
		return root, bestLen >= 0
	}
	replaces := map[string]map[string]string{} // module root -> module path -> replacement root
	for r := range roots {
		replaces[r], err = localReplaces(src, r)
		if err != nil {
			return 0, nil, err
		}
	}

	keep := map[string]bool{}    // package dirs, relative to src
	trees := map[string]bool{}   // whole subtrees: testdata, embeds, extras
	modules := map[string]bool{} // module roots whose go.mod/go.sum are copied
	listed := map[string]bool{}
	queue := []string{}
	for _, p := range mod.Packages {
		rel := path.Clean(p.Pkg)
		if err := checkSource(src, rel); err != nil {
			return 0, nil, err
		}
		if !hasGo(filepath.Join(src, rel)) {
			return 0, nil, fmt.Errorf("package %q has no Go files at %s", p.Pkg, mod.Ref)
		}
		listed[rel] = true
		queue = append(queue, rel)
	}
	for len(queue) > 0 {
		dir := queue[0]
		queue = queue[1:]
		if err := checkSource(src, dir); err != nil {
			return 0, nil, err
		}
		if keep[dir] {
			continue
		}
		keep[dir] = true
		home := modOf(dir)
		modules[home] = true
		for _, target := range replaces[home] {
			if err := checkSource(src, target); err != nil {
				return 0, nil, err
			}
			modules[target] = true // go needs a replacement's go.mod even if unused
		}
		info, err := scanDir(filepath.Join(src, dir))
		if err != nil {
			return 0, nil, err
		}
		for _, im := range info.imports {
			owner, ok := ownerOf(im)
			if !ok {
				continue
			}
			if owner != home {
				if _, replaced := replaces[home][roots[owner]]; !replaced {
					continue // downloaded as a normal dependency
				}
			}
			rel := path.Join(owner, strings.TrimPrefix(strings.TrimPrefix(im, roots[owner]), "/"))
			if !validPath(rel) {
				return 0, nil, fmt.Errorf("invalid import path %q", im)
			}
			if hasGo(filepath.Join(src, rel)) {
				queue = append(queue, rel)
			}
		}
		for _, e := range info.embeds {
			if !validPath(e) {
				return 0, nil, fmt.Errorf("invalid embed pattern %q", e)
			}
			matches, err := fs.Glob(os.DirFS(filepath.Join(src, dir)), e)
			if err != nil {
				return 0, nil, err
			}
			if len(matches) == 0 {
				warns = append(warns, fmt.Sprintf("embed pattern %q in %s has no matches", e, dir))
				continue
			}
			for _, match := range matches {
				rel := path.Join(dir, match)
				required[rel] = true
				trees[rel] = true
			}
		}
		if fileExists(filepath.Join(src, dir, "testdata")) {
			trees[path.Join(dir, "testdata")] = true
		}
		for _, lit := range info.parentRefs {
			if listed[dir] { // only listed packages have their tests run
				warns = append(warns, fmt.Sprintf("%s: a test refers to %q outside its package; add it under extra: or skip that test", dir, lit))
			}
		}
	}
	for _, e := range mod.Extra {
		trees[path.Clean(e)] = true
	}

	if err := os.RemoveAll(dst); err != nil {
		return 0, nil, err
	}
	// Repository-level legal files, and each module's go.mod/go.sum.
	if err := copyMatching(src, dst, onLink, ".", func(n string) bool {
		return legalFile(n)
	}); err != nil {
		return 0, nil, err
	}
	for r := range modules {
		if err := copyMatching(src, dst, onLink, r, func(n string) bool {
			return n == "go.mod" || n == "go.sum" || strings.HasPrefix(n, "LICENSE")
		}); err != nil {
			return 0, nil, err
		}
	}
	// Package directories: their own files, not subdirectories.
	for dir := range keep {
		if err := copyMatching(src, dst, onLink, dir, func(string) bool { return true }); err != nil {
			return 0, nil, err
		}
	}
	for t := range trees {
		if err := checkSource(src, path.Dir(t)); err != nil {
			return 0, nil, err
		}
		if err := copyTree(filepath.Join(src, t), filepath.Join(dst, t), func(rel string) error { return onLink(path.Join(t, rel)) }); err != nil {
			return 0, nil, err
		}
	}

	var mods []string
	for r := range modules {
		mods = append(mods, roots[r])
	}
	sort.Strings(mods)
	stamp := fmt.Sprintf("repo: %s\nref: %s\ncommit: %s\nmodules: %s\n", mod.Repo, mod.Ref, commit, strings.Join(mods, ", "))
	if err := os.WriteFile(filepath.Join(dst, "CORPUS_SOURCE.txt"), []byte(stamp), 0o644); err != nil {
		return 0, nil, err
	}
	return len(keep), warns, nil
}

// findModules returns every go.mod in the repository outside testdata.
func findModules(src string) (map[string]string, error) {
	roots := map[string]string{}
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && p != src && (d.Name() == "testdata" || d.Name() == "node_modules" || strings.HasPrefix(d.Name(), ".")) {
			return filepath.SkipDir
		}
		if !d.IsDir() && d.Name() == "go.mod" {
			if d.Type()&fs.ModeSymlink != 0 {
				return fmt.Errorf("unsupported snapshot symlink %s", p)
			}
			mp, err := modulePath(p)
			if err != nil {
				return fmt.Errorf("%s: %w", p, err)
			}
			rel, _ := filepath.Rel(src, filepath.Dir(p))
			roots[filepath.ToSlash(rel)] = mp
		}
		return nil
	})
	return roots, err
}

// localReplaces reads `replace X => ./dir` or `../dir` lines from a module's
// go.mod and returns module path -> replacement root, relative to the repo.
func localReplaces(src, root string) (map[string]string, error) {
	out := map[string]string{}
	b, err := os.ReadFile(filepath.Join(src, root, "go.mod"))
	if err != nil {
		return nil, err
	}
	mf, err := modfile.Parse("go.mod", b, nil)
	if err != nil {
		return nil, err
	}
	for _, rep := range mf.Replace {
		if rep.New.Version != "" {
			continue
		}
		target := rep.New.Path
		rel := path.Join(root, target)
		if filepath.IsAbs(target) || !validPath(rel) {
			return nil, fmt.Errorf("%s/go.mod: replacement %q leaves the repository", root, target)
		}
		out[rep.Old.Path] = rel
	}
	return out, nil
}

func legalFile(name string) bool {
	return strings.HasPrefix(name, "LICENSE") || strings.HasPrefix(name, "NOTICE") || strings.HasPrefix(name, "THIRD_PARTY")
}

func copyMatching(src, dst string, onLink func(string) error, dir string, want func(name string) bool) error {
	ents, err := os.ReadDir(filepath.Join(src, dir))
	if err != nil {
		return err
	}
	for _, e := range ents {
		if e.Name() == ".DS_Store" {
			continue
		}
		if e.Type()&fs.ModeSymlink != 0 && want(e.Name()) {
			if err := onLink(path.Join(dir, e.Name())); err != nil {
				return err
			}
			continue
		}
		if e.Type().IsRegular() && want(e.Name()) {
			if err := copyFile(filepath.Join(src, dir, e.Name()), filepath.Join(dst, dir, e.Name())); err != nil {
				return err
			}
		}
	}
	return nil
}

type dirInfo struct {
	imports    []string
	embeds     []string // first path element of each go:embed pattern
	parentRefs []string // string literals in tests that start with ../
}

// scanDir parses every .go file in dir, ignoring build constraints, so that
// what any target or test needs is kept.
func scanDir(dir string) (dirInfo, error) {
	var info dirInfo
	ents, err := os.ReadDir(dir)
	if err != nil {
		return info, err
	}
	fset := token.NewFileSet()
	seen := map[string]bool{}
	for _, e := range ents {
		if !e.Type().IsRegular() || !strings.HasSuffix(e.Name(), ".go") {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(dir, e.Name()), nil, parser.ParseComments)
		if err != nil {
			continue // a broken file is the compiler's to report
		}
		for _, im := range f.Imports {
			p := strings.Trim(im.Path.Value, `"`)
			if !seen[p] {
				seen[p] = true
				info.imports = append(info.imports, p)
			}
		}
		for _, cg := range f.Comments {
			for _, c := range cg.List {
				if pats, ok := strings.CutPrefix(c.Text, "//go:embed "); ok {
					for pats = strings.TrimSpace(pats); pats != ""; pats = strings.TrimSpace(pats) {
						var pat string
						if pats[0] == '"' || pats[0] == '`' {
							q, err := strconv.QuotedPrefix(pats)
							if err != nil {
								return info, err
							}
							pat, err = strconv.Unquote(q)
							if err != nil {
								return info, err
							}
							pats = pats[len(q):]
						} else {
							pat = strings.Fields(pats)[0]
							pats = pats[len(pat):]
						}
						info.embeds = append(info.embeds, strings.TrimPrefix(pat, "all:"))
					}
				}
			}
		}
		if strings.HasSuffix(e.Name(), "_test.go") {
			ast.Inspect(f, func(n ast.Node) bool {
				if lit, ok := n.(*ast.BasicLit); ok && lit.Kind == token.STRING {
					s := strings.Trim(lit.Value, "`\"")
					if strings.HasPrefix(s, "../") {
						info.parentRefs = append(info.parentRefs, s)
					}
				}
				return true
			})
		}
	}
	return info, nil
}

func modulePath(gomod string) (string, error) {
	b, err := os.ReadFile(gomod)
	if err != nil {
		return "", err
	}
	for _, l := range strings.Split(string(b), "\n") {
		if m, ok := strings.CutPrefix(strings.TrimSpace(l), "module "); ok {
			return strings.Trim(strings.TrimSpace(m), `"`), nil
		}
	}
	return "", errors.New("go.mod has no module line")
}

func hasGo(dir string) bool {
	ents, _ := os.ReadDir(dir)
	for _, e := range ents {
		if strings.HasSuffix(e.Name(), ".go") {
			return true
		}
	}
	return false
}

func fileExists(p string) bool { _, err := os.Stat(p); return err == nil }

func copyFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	st, err := in.Stat()
	if err != nil {
		return err
	}
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, st.Mode().Perm())
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

func checkSource(root, rel string) error {
	if !validPath(rel) {
		return fmt.Errorf("invalid source path %q", rel)
	}
	current := root
	for _, part := range strings.Split(rel, "/") {
		current = filepath.Join(current, part)
		st, err := os.Lstat(current)
		if err != nil {
			return err
		}
		if st.Mode()&fs.ModeSymlink != 0 {
			return fmt.Errorf("unsupported snapshot symlink %s", current)
		}
	}
	return nil
}

func copyTree(src, dst string, onLink func(string) error) error {
	st, err := os.Lstat(src)
	if err != nil {
		return fmt.Errorf("missing %s", src)
	}
	if st.Mode()&fs.ModeSymlink != 0 {
		return onLink(".")
	}
	if !st.IsDir() {
		return copyFile(src, dst)
	}
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		if d.IsDir() {
			if d.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Type()&fs.ModeSymlink != 0 {
			return onLink(filepath.ToSlash(rel))
		}
		if d.Name() == ".DS_Store" {
			return nil
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("unsupported snapshot file %s", p)
		}
		return copyFile(p, filepath.Join(dst, rel))
	})
}

// ---- verify ---------------------------------------------------------------

// runVerify re-syncs into a temporary directory and compares it with mods/.
func runVerify(man *Manifest) error {
	tmp, err := os.MkdirTemp("", "ntsync-verify-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	if err := runSync(man, "", "", tmp); err != nil {
		return err
	}
	want, err := treeSums(tmp)
	if err != nil {
		return err
	}
	got, err := treeSums(ModsDir)
	if err != nil {
		return err
	}
	var diffs []string
	for p, w := range want {
		if g, ok := got[p]; !ok {
			diffs = append(diffs, "missing  "+p)
		} else if g != w {
			diffs = append(diffs, "differs  "+p)
		}
	}
	for p := range got {
		if _, ok := want[p]; !ok {
			diffs = append(diffs, "extra    "+p)
		}
	}
	if len(diffs) > 0 {
		sort.Strings(diffs)
		return fmt.Errorf("mods/ does not match corpus.yaml; run `ntsync sync`:\n  %s", strings.Join(diffs, "\n  "))
	}
	expected, err := snippet(man)
	if err != nil {
		return err
	}
	actual, err := os.ReadFile("repos.snippet.yaml")
	if err != nil {
		return err
	}
	if !bytes.Equal(expected, actual) {
		return errors.New("repos.snippet.yaml differs; regenerate it with go run ./tools/ntsync snippet")
	}
	fmt.Println("mods/ and repos.snippet.yaml match corpus.yaml")
	return nil
}

func treeSums(root string) (map[string]string, error) {
	sums := map[string]string{}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || d.Name() == ".DS_Store" || p == filepath.Join(root, ".ntsync.lock") {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		sums[filepath.ToSlash(rel)] = string(b)
		return nil
	})
	return sums, err
}

// ---- list / snippet -------------------------------------------------------

func pkgDir(mod Module, p Package) string {
	return path.Join(ModsDir, mod.name(), path.Clean(p.Pkg))
}

func runList(man *Manifest) {
	for _, mod := range man.Modules {
		for _, p := range mod.Packages {
			fmt.Printf("%s\t%s\t%s\t%s\t%s\t%s\n", pkgDir(mod, p), dash(p.Skip), dash(p.SkipWASI), dash(p.Stacksize), dash(p.StacksizeWASI), dash(man.Tags))
		}
	}
}

func dash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

func snippet(man *Manifest) ([]byte, error) {
	entry := struct {
		Repo    string    `yaml:"repo"`
		Tags    string    `yaml:"tags,omitempty"`
		Skip    bool      `yaml:"skip"`
		Subdirs []Package `yaml:"subdirs"`
	}{Repo: CorpusRepo, Skip: true, Tags: man.Tags}
	comments := map[int]string{}
	for _, mod := range man.Modules {
		comments[len(entry.Subdirs)] = mod.Repo + "@" + mod.Ref
		for _, p := range mod.Packages {
			p.Pkg = pkgDir(mod, p)
			entry.Subdirs = append(entry.Subdirs, p)
		}
	}
	var b bytes.Buffer
	enc := yaml.NewEncoder(&b)
	enc.SetIndent(2)
	enc.CompactSeqIndent()
	var doc yaml.Node
	if err := doc.Encode([]any{entry}); err != nil {
		return nil, err
	}
	mapping := doc.Content[0].Content
	for i := 0; i < len(mapping); i += 2 {
		if mapping[i].Value == "subdirs" {
			for n, node := range mapping[i+1].Content {
				node.HeadComment = comments[n]
			}
		}
	}
	if err := enc.Encode(&doc); err != nil {
		return nil, err
	}
	return b.Bytes(), enc.Close()
}
