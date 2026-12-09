package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

type Run struct {
	Timestamp  string      `json:"timestamp"`
	Host       string      `json:"host"`
	CPU        string      `json:"cpu,omitempty"`
	Target     string      `json:"target"`
	Commit     string      `json:"commit"`
	Dirty      bool        `json:"dirty"`
	Toolchains []Toolchain `json:"toolchains"`
}
type Toolchain struct {
	Procs      int       `json:"gomaxprocs,omitempty"`
	Name       string    `json:"name"`
	Version    string    `json:"version,omitempty"`
	Executable string    `json:"executable,omitempty"`
	Failure    string    `json:"failure,omitempty"`
	Packages   []Package `json:"packages,omitempty"`
}
type Package struct {
	Metrics map[string]float64 `json:"metrics,omitempty"`
	Name    string             `json:"name"`
	Command string             `json:"command"`
	Failure string             `json:"failure,omitempty"`
	Samples []Sample           `json:"samples,omitempty"`
}
type Sample struct {
	Name       string             `json:"benchmark"`
	CPUs       int                `json:"gomaxprocs,omitempty"`
	Iterations int64              `json:"iterations"`
	Metrics    map[string]float64 `json:"metrics"`
}

var suffix = regexp.MustCompile(`-([0-9]+)$`)

func parse(path string) (Run, error) {
	var r Run
	f, err := os.Open(path)
	if err != nil {
		return r, err
	}
	defer f.Close()
	scan := bufio.NewScanner(f)
	scan.Buffer(make([]byte, 4096), 16<<20)
	var t *Toolchain
	var p *Package
	for scan.Scan() {
		line := scan.Text()
		key, value, _ := strings.Cut(line, ": ")
		switch key {
		case "timestamp":
			r.Timestamp = value
		case "host":
			r.Host = value
		case "cpu":
			if t == nil {
				r.CPU = value
			}
		case "target":
			r.Target = value
		case "commit":
			r.Commit = value
		case "dirty":
			r.Dirty = value == "true"
		case "requested toolchain":
			r.Toolchains = append(r.Toolchains, Toolchain{Name: value})
			t = &r.Toolchains[len(r.Toolchains)-1]
			p = nil
		case "Unavailable toolchain":
			if t != nil {
				t.Failure = line
			}
		case "toolchain":
			if t != nil {
				t.Version = value
			}
		case "benchmark procs":
			if t != nil {
				t.Procs, err = strconv.Atoi(value)
				if err != nil {
					return r, err
				}
			}
		case "executable":
			if t != nil {
				t.Executable = value
			}
		case "package":
			if t != nil {
				t.Packages = append(t.Packages, Package{Name: value})
				p = &t.Packages[len(t.Packages)-1]
			}
		case "command":
			if p != nil {
				p.Command = strings.TrimSpace(value)
			}
		case "package metrics":
			if p != nil {
				if err := json.Unmarshal([]byte(value), &p.Metrics); err != nil {
					return r, err
				}
			}
		case "FAILED":
			if p != nil {
				p.Failure = line
			}
		default:
			fields := strings.Fields(line)
			if p == nil || len(fields) < 4 || !strings.HasPrefix(fields[0], "Benchmark") {
				continue
			}
			n, err := strconv.ParseInt(fields[1], 10, 64)
			if err != nil {
				continue
			}
			if len(fields)%2 != 0 {
				return r, fmt.Errorf("malformed benchmark result: %s", line)
			}
			s := Sample{Name: fields[0], Iterations: n, Metrics: map[string]float64{}}
			// Go appends GOMAXPROCS to benchmark names. TinyGo prints the bare name.
			if strings.HasPrefix(t.Version, "go version ") {
				s.CPUs = t.Procs
				if m := suffix.FindStringSubmatch(s.Name); m != nil && t.Procs != 1 && (t.Procs == 0 || strconv.Itoa(t.Procs) == m[1]) {
					s.CPUs, _ = strconv.Atoi(m[1])
					s.Name = strings.TrimSuffix(s.Name, m[0])
				}
			}
			for i := 2; i < len(fields); i += 2 {
				v, err := strconv.ParseFloat(fields[i], 64)
				if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
					return r, fmt.Errorf("invalid benchmark metric: %s", line)
				}
				s.Metrics[fields[i+1]] = v
			}
			p.Samples = append(p.Samples, s)
		}
	}
	return r, scan.Err()
}

type cell struct {
	Median, Ratio, Percent string
	Count                  int
}
type row struct {
	Package, Name string
	Cells         []cell
}
type page struct {
	Run
	Rows     []row
	Failures []string
}

func summarize(r Run) page {
	out := page{Run: r}
	type key struct{ pkg, name string }
	values := map[key][][]float64{}
	add := func(i int, k key, v float64) {
		if values[k] == nil {
			values[k] = make([][]float64, len(r.Toolchains))
		}
		values[k][i] = append(values[k][i], v)
	}
	for i, t := range r.Toolchains {
		if t.Failure != "" {
			out.Failures = append(out.Failures, t.Failure)
		}
		for _, p := range t.Packages {
			if p.Failure != "" {
				out.Failures = append(out.Failures, p.Failure)
			}
			for unit, v := range p.Metrics {
				if p.Failure != "" {
					continue
				}
				add(i, key{p.Name, "Package · " + unit}, v)
			}
			for _, s := range p.Samples {
				for unit, v := range s.Metrics {
					add(i, key{p.Name, s.Name + " · " + unit}, v)
				}
			}
		}
	}
	for k, groups := range values {
		item := row{Package: k.pkg, Name: k.name}
		var base float64
		for i, vs := range groups {
			c := cell{Count: len(vs)}
			if len(vs) > 0 {
				slices.Sort(vs)
				m := (vs[(len(vs)-1)/2] + vs[len(vs)/2]) / 2
				c.Median = strconv.FormatFloat(m, 'f', -1, 64)
				if i == 0 {
					base = m
				}
				if base > 0 {
					c.Percent = fmt.Sprintf("%+.1f%%", 100*(m/base-1))
					c.Ratio = fmt.Sprintf("%.2f×", m/base)
				}
			}
			item.Cells = append(item.Cells, c)
		}
		out.Rows = append(out.Rows, item)
	}
	slices.SortFunc(out.Rows, func(a, b row) int {
		if a.Package != b.Package {
			return strings.Compare(a.Package, b.Package)
		}
		return strings.Compare(a.Name, b.Name)
	})
	return out
}

var report = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Corpus benchmarks</title>
<style>body{font:16px system-ui,sans-serif;color:#1b2932;margin:3vw}table{border-collapse:collapse;font-variant-numeric:tabular-nums}td,th{padding:.65em;text-align:left;border-bottom:1px solid #ccd4da}small{display:block;font-weight:normal;color:#425461}main{overflow-x:auto}</style>
<h1>Corpus benchmarks</h1><p>{{.Timestamp}} · {{.Host}} · {{.CPU}} · {{.Target}} · <code>{{.Commit}}</code>{{if .Dirty}} (modified checkout){{end}}</p>
<p>Benchmark rows show median values per operation. Package rows measure the complete test executable. Percent differences use the first toolchain as baseline.</p>
<p>Compare package elapsed time and peak RSS using equal fixed iteration counts. Executable and gzip sizes include default debug information.</p>
<main><table><thead><tr><th>Package and benchmark</th>{{range $i,$t := .Toolchains}}<th>{{.Name}}<small>{{.Version}}</small></th>{{if $i}}<th>Δ %</th>{{end}}{{end}}</tr></thead><tbody>
{{range .Rows}}<tr><th><small>{{.Package}}</small>{{.Name}}</th>{{range $i,$c := .Cells}}<td>{{if .Count}}{{.Median}}<small>{{.Ratio}} · {{.Count}} {{if eq .Count 1}}sample{{else}}samples{{end}}</small>{{else}}—{{end}}</td>{{if $i}}<td>{{if .Percent}}{{.Percent}}{{else}}—{{end}}</td>{{end}}{{end}}</tr>{{else}}<tr><td>No timing samples.</td></tr>{{end}}</tbody></table></main>
{{if .Failures}}<h2>Failures</h2><ul>{{range .Failures}}<li>{{.}}</li>{{end}}</ul>{{end}}</html>`))

func generate(path string) error {
	ext := filepath.Ext(path)
	base := strings.TrimSuffix(path, ext)
	var r Run
	switch ext {
	case ".txt":
		var err error
		r, err = parse(path)
		if err != nil {
			return err
		}
		if len(r.Toolchains) == 0 {
			return errors.New("raw report lacks toolchain records")
		}
		b, err := json.MarshalIndent(r, "", "  ")
		if err != nil {
			return err
		}
		if err = os.WriteFile(base+".json", append(b, '\n'), 0644); err != nil {
			return err
		}
	case ".json":
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if err = json.Unmarshal(b, &r); err != nil {
			return err
		}
	default:
		return errors.New("expected a .txt or .json report")
	}
	if len(r.Toolchains) == 0 {
		return errors.New("report has no toolchains")
	}
	var html strings.Builder
	if err := report.Execute(&html, summarize(r)); err != nil {
		return err
	}
	return os.WriteFile(base+".html", []byte(html.String()), 0644)
}
func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: benchreport <report.txt|report.json>")
		os.Exit(2)
	}
	if err := generate(os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
