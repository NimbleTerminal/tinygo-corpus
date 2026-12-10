package main

import (
	"bytes"
	"fmt"
	"html/template"
	"strings"
)

var htmlFuncs = template.FuncMap{
	"join":   strings.Join,
	"others": func(names []string) []string { return names[1:] },
	"plus":   func(a, b int) int { return a + b },
	"count":  benchmarkCount,
}

var htmlReport = template.Must(template.New("report").Funcs(htmlFuncs).Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Corpus benchmarks</title>
<style>
{{template "css"}}</style>
{{define "css"}}body{font:16px system-ui,sans-serif;color:#1b2932;margin:3vw;max-width:72rem}
h1{margin-bottom:.2em}h2{font-size:1.15em;margin:1.4em 0 .5em}
.meta,small,.note{color:#5b6b76}small{display:block;font-size:.85em}
.banner{background:#fff6d6;color:#6b4e00;border-radius:6px;padding:.5em .8em;margin:.5em 0}
.tiles{display:flex;flex-wrap:wrap;gap:.8em}
.tile{border:1px solid #ccd4da;border-radius:8px;padding:.6em 1em;min-width:11em}
.tile b{display:block;font-size:1.35em;margin:.1em 0}
details.pkg{border-bottom:1px solid #e3e8ec;padding:.5em 0}
details.pkg>summary{cursor:pointer;list-style-position:outside}
details.pkg>summary .line{display:block}
table{border-collapse:collapse;font-variant-numeric:tabular-nums;margin:.6em 0;font-size:.92em}
td,th{padding:.35em .7em;text-align:right;border-bottom:1px solid #e3e8ec;white-space:nowrap}
td:first-child,th:first-child{text-align:left}th{color:#425461;font-weight:600}
tr.extra td{border-bottom:none;padding-top:0;font-size:.85em;color:#5b6b76;text-align:left}
.better{color:#0b6aa8;font-weight:600}.worse{color:#b4530a;font-weight:600}.same,.none,.neutral{color:#5b6b76}
.measures{margin:.6em 0 0;font-size:.92em}
.settings{margin:.3em 0;padding-left:1.2em;font-size:.92em}.settings code{font-size:.95em}
.nav{margin:0 0 .4em}.badge{vertical-align:middle;height:20px}.nav a{color:#0b6aa8}
main{overflow-x:auto}pre{white-space:pre-wrap;font-size:.8em}
{{end}}
{{define "v"}}<span class="{{.Class}}"{{if .Uncertain}} title="fewer than 3 samples, or noisy"{{end}}>{{if .Uncertain}}~{{end}}{{.Text}}</span>{{end}}
{{define "inl"}}{{join .Values " → "}}{{range .Vs}}{{if ne .Class "none"}} ({{template "v" .}}){{end}}{{end}}{{end}}
{{define "vals"}}{{join .Values " → "}}{{range .Vs}}<small>{{template "v" .}}</small>{{end}}{{end}}
{{if .Nav.AllRuns}}<p class="nav">{{if .Nav.Home}}<a href="{{.Nav.Home}}">Project home</a> · {{end}}{{if .Nav.CIBadge}}<a href="{{.Nav.CILink}}"><img class="badge" src="{{.Nav.CIBadge}}" alt="Corpus tests on main"></a> · {{end}}<a href="{{.Nav.AllRuns}}">← All runs</a>{{if .Nav.RunDate}} · <b>Run of {{.Nav.RunDate}}</b>{{end}}{{if .Nav.Notice}} · <a href="{{.Nav.NoticeURL}}">{{.Nav.Notice}}</a>{{end}}</p>{{end}}
<h1>Corpus benchmarks</h1>
<p class="meta">{{.Run.Timestamp}} · {{join .Names " vs "}} · {{.Run.Host}}{{if .Run.Dirty}} · modified checkout{{end}}</p>
{{if .Settings}}<p class="note"><b>Settings</b> (flags shared by every package):</p><ul class="settings">{{range .Settings}}<li><b>{{.Name}}</b>: build {{if .Build}}<code>{{join .Build " "}}</code>{{else}}defaults{{end}} · run <code>{{join .Run " "}}</code></li>{{end}}</ul>
<p class="note">{{if .SpeedOpt}}TinyGo is built with the -opt level shown above for speed; TinyGo's default is -opt=z, which optimizes for size, so these test binaries are larger and usually faster than a default build. {{end}}Per-package flags such as -stack-size come from corpus.yaml; the full commands are under Run details.</p>{{end}}
{{if .MostlyUncertain}}<p class="banner">⚠ Most results have fewer than 3 samples or more noise than difference. Treat small differences as unreliable (marked ~).</p>{{end}}
{{$names := .Names}}
{{if not .Scores}}<p>Only one toolchain ({{index .Names 0}}): nothing to compare.</p>{{end}}
{{range .Scores}}<h2>{{.Name}} compared with {{index $names 0}}</h2>
<div class="tiles">
<div class="tile"><small>Speed</small><b>{{template "v" .Speed}}</b><small>{{.Faster}} faster · {{.Slower}} slower · {{.Same}} about the same</small></div>
<div class="tile"><small>Test binary</small><b>{{template "v" .Binary}}</b><small>gzipped: {{template "v" .Gzip}}</small></div>
<div class="tile"><small>Peak memory</small><b>{{template "v" .Memory}}</b><small>per test executable</small></div>
</div>{{end}}
<h2>Packages</h2>
<p class="note">Largest speed difference first. Open a package for its benchmarks (median values per operation).</p>
{{if .DurationBenchtime}}<p class="note">Benchmarks ran for a fixed duration, so elapsed time and peak RSS compare different amounts of work. Use a fixed count such as BENCHTIME=100x for those.</p>{{end}}
{{range .Packages}}{{$multi := gt (len .Lines) 1}}<details class="pkg"><summary><b>{{.Name}}</b>
{{range .Lines}}<span class="line">{{if $multi}}{{.Name}}: {{end}}{{if eq .Speed.Class "none"}}<span class="none">no comparable benchmarks</span>{{else}}{{template "v" .Speed}}{{end}} · binary {{template "v" .Binary}} · peak memory {{template "v" .Memory}}</span>
<small>▸ {{count .Count}}{{if .Worst}} · worst {{.Worst}}{{end}}{{if .Best}} · best {{.Best}}{{end}}</small>{{else}}<small>▸ {{count (len .Rows)}}</small>{{end}}</summary>
{{if .Measures}}<p class="measures">{{range $k, $m := .Measures}}{{if $k}} · {{end}}{{.Unit}} {{template "inl" .}}{{end}}</p>{{end}}
<main><table><thead><tr><th>Benchmark</th>{{range $names}}<th>{{.}}</th>{{end}}{{range others $names}}<th>vs {{.}}</th>{{end}}<th>Memory/op</th><th>Allocs/op</th></tr></thead><tbody>
{{range .Rows}}<tr><td>{{.Name}}</td>{{range .Time}}<td>{{.}}</td>{{end}}{{range .TimeVs}}<td>{{template "v" .}}</td>{{end}}<td>{{join .Bytes " → "}}{{range .BytesVs}}<small>{{template "v" .}}</small>{{end}}</td><td>{{join .Allocs " → "}}{{range .AllocsVs}}<small>{{template "v" .}}</small>{{end}}</td></tr>
{{range .Extra}}<tr class="extra"><td colspan="{{plus (len $names) (plus (len $names) 1)}}">{{.Unit}}: {{template "vals" .}}</td></tr>{{end}}{{end}}</tbody></table></main></details>
{{end}}
{{if .Failures}}<h2>Failures</h2><ul>{{range .Failures}}<li>{{.}}</li>{{end}}</ul>{{end}}
<details><summary><h2 style="display:inline">Run details</h2></summary>
<p>{{.Run.Timestamp}} · {{.Run.Host}} · {{.Run.CPU}} · target {{.Run.Target}} · commit <code>{{.Run.Commit}}</code>{{if .Run.Dirty}} (modified checkout){{end}}</p>
<main><table><thead><tr><th>Toolchain</th><th>Version</th><th>Executable</th><th>GOMAXPROCS</th></tr></thead><tbody>
{{range $i, $t := .Run.Toolchains}}<tr><td>{{index $names $i}}</td><td>{{$t.Version}}</td><td>{{$t.Executable}}</td><td>{{if $t.Procs}}{{$t.Procs}}{{else}}—{{end}}</td></tr>{{end}}</tbody></table></main>
{{range $i, $t := .Run.Toolchains}}{{range $t.Packages}}<pre>{{index $names $i}} · {{.Name}}: {{.Command}}</pre>{{end}}{{end}}
</details></html>
`))

// benchmarkCount reads "1 benchmark" or "N benchmarks".
func benchmarkCount(n int) string {
	if n == 1 {
		return "1 benchmark"
	}
	return fmt.Sprintf("%d benchmarks", n)
}

func renderHTML(s Summary) ([]byte, error) {
	var b bytes.Buffer
	err := htmlReport.Execute(&b, s)
	return b.Bytes(), err
}
