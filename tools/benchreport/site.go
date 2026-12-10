package main

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// SiteRun is one archived run under runs/<stamp>/.
type SiteRun struct {
	Stamp    string
	Summary  Summary
	Good     bool // may be the front page: Go and at least one TinyGo have timings
	Complete bool // every toolchain installed and produced timings
}

// isComplete reports whether every toolchain was available and produced
// timing results; runs.html marks the others "incomplete".
func isComplete(r Run) bool {
	if len(r.Toolchains) < 2 {
		return false
	}
	for _, t := range r.Toolchains {
		if t.Failure != "" || !hasTimings(t) {
			return false
		}
	}
	return true
}

func hasTimings(t Toolchain) bool {
	for _, p := range t.Packages {
		for _, s := range p.Samples {
			if _, ok := s.Metrics[unitTime]; ok {
				return true
			}
		}
	}
	return false
}

// isGood reports whether the baseline and at least one other toolchain
// produced timing results.
func isGood(r Run) bool {
	if len(r.Toolchains) < 2 || !hasTimings(r.Toolchains[0]) {
		return false
	}
	return slices.ContainsFunc(r.Toolchains[1:], hasTimings)
}

// stampTime turns bench.sh's stamp into "2026-12-09 17:47 UTC".
func stampTime(stamp string) string {
	t, err := time.Parse("20060102T150405Z", stamp)
	if err != nil {
		return stamp
	}
	return t.Format("2006-01-02 15:04 UTC")
}

// loadRuns reads dir/runs/*/bench.json, newest stamp first.
func loadRuns(dir string) (runs []SiteRun, warnings []string) {
	ents, err := os.ReadDir(filepath.Join(dir, "runs"))
	if err != nil {
		return nil, nil
	}
	for _, e := range ents {
		if !e.IsDir() {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, "runs", e.Name(), "bench.json"))
		var r Run
		if err == nil {
			err = json.Unmarshal(b, &r)
		}
		if err == nil && len(r.Toolchains) == 0 {
			err = errors.New("no toolchains")
		}
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("skipping runs/%s: %v", e.Name(), err))
			continue
		}
		runs = append(runs, SiteRun{Stamp: e.Name(), Summary: buildSummary(r), Good: isGood(r), Complete: isComplete(r)})
	}
	slices.SortFunc(runs, func(a, b SiteRun) int { return cmp.Compare(b.Stamp, a.Stamp) })
	return runs, warnings
}

var runList = template.Must(template.Must(htmlReport.Clone()).Funcs(template.FuncMap{"stampTime": stampTime}).New("runs").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Corpus benchmarks: all runs</title>
<style>
{{template "css"}}
.incomplete{background:#fff6d6;color:#6b4e00;border-radius:4px;padding:0 .4em;font-size:.85em}
td .line{display:block}
</style>
<h1>Corpus benchmarks: all runs</h1>
<p class="meta">This corpus is benchmarked weekly with Go, the latest TinyGo release and the TinyGo dev build, on GitHub's shared Linux machines. Newest first; each TinyGo is compared with Go.{{if .Home}} <a href="{{.Home}}">Project home</a>.{{end}}{{if .CIBadge}} <a href="{{.CILink}}"><img class="badge" src="{{.CIBadge}}" alt="Corpus tests on main"></a>{{end}}</p>
<main><table><thead><tr><th>Run</th><th>Toolchains</th><th>Compared with the first toolchain</th><th>Files</th></tr></thead><tbody>
{{range .Runs}}<tr><td><a href="runs/{{.Stamp}}/bench.html">{{stampTime .Stamp}}</a>{{if not .Complete}} <span class="incomplete">incomplete</span>{{end}}<small>{{.Stamp}}</small></td>
<td>{{range .Summary.Settings}}<span class="line">{{.Name}}{{if .Build}} <small><code>{{join .Build " "}}</code></small>{{end}}</span>{{end}}</td>
<td>{{range .Summary.Scores}}<span class="line">{{.Name}}: {{template "v" .Speed}} · binary {{template "v" .Binary}} · peak memory {{template "v" .Memory}}</span>{{else}}—{{end}}</td>
<td><a href="runs/{{.Stamp}}/bench.html">HTML</a> · <a href="runs/{{.Stamp}}/bench.md">Markdown</a> · <a href="runs/{{.Stamp}}/bench.json">JSON</a></td></tr>
{{end}}</tbody></table></main></html>
`))

// buildSite rewrites index.html, runs.html, .nojekyll and every archived
// runs/<stamp>/bench.html from the archived bench.json files.
// ciBadge returns the status badge of the corpus tests (ci.yml) on main and
// the page it links to, for a home on GitHub; otherwise both are empty.
func ciBadge(home string) (badge, link string) {
	home = strings.TrimSuffix(home, "/")
	if !strings.HasPrefix(home, "https://github.com/") {
		return "", ""
	}
	wf := home + "/actions/workflows/ci.yml"
	return wf + "/badge.svg?branch=main", wf + "?query=branch%3Amain"
}

func buildSite(dir, home string) (warnings []string, err error) {
	badge, badgeLink := ciBadge(home)
	nav := func(n Nav) Nav {
		n.Home, n.CIBadge, n.CILink = home, badge, badgeLink
		return n
	}
	runs, warnings := loadRuns(dir)
	if len(runs) == 0 {
		return warnings, fmt.Errorf("no runs under %s", filepath.Join(dir, "runs"))
	}
	write := func(name string, s Summary) error {
		b, err := renderHTML(s)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dir, name), b, 0644)
	}
	for _, r := range runs {
		s := r.Summary
		s.Nav = nav(Nav{AllRuns: "../../runs.html", RunDate: stampTime(r.Stamp)})
		if err := write(filepath.Join("runs", r.Stamp, "bench.html"), s); err != nil {
			return warnings, err
		}
	}

	newest := runs[0]
	front := newest.Summary
	front.Nav = Nav{AllRuns: "runs.html", RunDate: stampTime(newest.Stamp), NoticeURL: "runs/" + newest.Stamp + "/bench.html"}
	if i := slices.IndexFunc(runs, func(r SiteRun) bool { return r.Good }); i < 0 {
		front.Nav.Notice = "No complete run yet."
	} else if i > 0 {
		front = runs[i].Summary
		front.Nav = Nav{AllRuns: "runs.html", RunDate: stampTime(runs[i].Stamp), NoticeURL: "runs/" + newest.Stamp + "/bench.html",
			Notice: fmt.Sprintf("The latest run, %s, was incomplete.", stampTime(newest.Stamp))}
	} else {
		front.Nav.NoticeURL = ""
	}
	front.Nav = nav(front.Nav)
	if err := write("index.html", front); err != nil {
		return warnings, err
	}

	var b bytes.Buffer
	if err := runList.ExecuteTemplate(&b, "runs", struct {
		Home, CIBadge, CILink string
		Runs                  []SiteRun
	}{home, badge, badgeLink, runs}); err != nil {
		return warnings, err
	}
	if err := os.WriteFile(filepath.Join(dir, "runs.html"), b.Bytes(), 0644); err != nil {
		return warnings, err
	}
	return warnings, os.WriteFile(filepath.Join(dir, ".nojekyll"), nil, 0644)
}
