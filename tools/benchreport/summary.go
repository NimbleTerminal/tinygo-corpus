package main

import (
	"cmp"
	"math"
	"regexp"
	"slices"
	"strings"
)

// Summary is everything a report shows, computed once for both renderers.
type Summary struct {
	Run               Run
	Names             []string // display name per toolchain; Names[0] is the baseline
	Scores            []Score  // one per non-baseline toolchain
	Packages          []PackageSummary
	MostlyUncertain   bool                // more than half of the time comparisons are uncertain
	DurationBenchtime bool                // benchtime was a duration, not a fixed iteration count
	Settings          []ToolchainSettings // one per toolchain
	SpeedOpt          bool                // a TinyGo build used -opt other than its default z
	Failures          []string
	Nav               Nav // set only for published pages
}

// Nav links a published report to the run list, optionally with a notice.
type Nav struct {
	AllRuns   string // URL of the run list; no navigation when empty
	Home      string // URL of the corpus repository; omitted when empty
	CIBadge   string // status badge of the corpus tests on main; omitted when empty
	CILink    string // where the badge leads
	RunDate   string // e.g. "2026-12-09 08:17 UTC"
	Notice    string
	NoticeURL string
}

// Score is the scorecard for one toolchain against the baseline.
type Score struct {
	Name                 string
	Speed                Verdict
	Faster, Slower, Same int
	Binary, Gzip, Memory Verdict
}

type PackageSummary struct {
	Name  string        // without the mods/ prefix
	Lines []PackageLine // one per non-baseline toolchain
	// Measures are whole-test-executable figures: test binary, gzipped, peak RSS, elapsed.
	Measures []ExtraMetric
	Rows     []BenchRow
}

type PackageLine struct {
	Name                  string
	Speed, Binary, Memory Verdict
	Count                 int    // benchmarks compared
	Worst, Best           string // e.g. "LargeMixedTree10k 1.7× slower"
}

// BenchRow holds one benchmark. Value slices are indexed by toolchain,
// verdict slices by non-baseline toolchain.
type BenchRow struct {
	Name                      string
	Time, Bytes, Allocs       []string
	TimeVs, BytesVs, AllocsVs []Verdict
	Extra                     []ExtraMetric
}

// ExtraMetric is a custom benchmark unit whose medians differ between toolchains.
type ExtraMetric struct {
	Unit   string
	Values []string
	Vs     []Verdict
}

var versionPattern = regexp.MustCompile(`^(go|tinygo) version (?:go)?(\S+)`)

// displayName turns a version line into "Go 1.27.4" or "TinyGo 0.44.0".
func displayName(t Toolchain) string {
	m := versionPattern.FindStringSubmatch(t.Version)
	if m == nil {
		return t.Name
	}
	if m[1] == "go" {
		return "Go " + m[2]
	}
	return "TinyGo " + m[2]
}

func displayNames(ts []Toolchain) []string {
	names := make([]string, len(ts))
	count := map[string]int{}
	for i, t := range ts {
		names[i] = displayName(t)
		count[names[i]]++
	}
	for i, t := range ts {
		if count[names[i]] > 1 && names[i] != t.Name {
			names[i] += " (" + t.Name + ")"
		}
	}
	return names
}

var benchtimePattern = regexp.MustCompile(`-(?:test\.)?benchtime=(\S+)`)

// benchData is one package's raw values: benchmark -> unit -> toolchain -> samples.
type benchData struct {
	order   []string
	values  map[string]map[string][][]float64
	metrics []map[string]float64 // package metrics per toolchain
}

const (
	unitTime   = "ns/op"
	unitBytes  = "B/op"
	unitAllocs = "allocs/op"
)

func buildSummary(r Run) Summary {
	n := len(r.Toolchains)
	s := Summary{Run: r, Names: displayNames(r.Toolchains)}
	s.Settings, s.SpeedOpt = toolchainSettings(r, s.Names)
	var pkgOrder []string
	data := map[string]*benchData{}
	for i, t := range r.Toolchains {
		if t.Failure != "" {
			s.Failures = append(s.Failures, t.Failure)
		}
		for _, p := range t.Packages {
			if p.Failure != "" {
				s.Failures = append(s.Failures, p.Failure)
			}
			if m := benchtimePattern.FindStringSubmatch(p.Command); m != nil && !strings.HasSuffix(m[1], "x") {
				s.DurationBenchtime = true
			}
			d := data[p.Name]
			if d == nil {
				d = &benchData{values: map[string]map[string][][]float64{}, metrics: make([]map[string]float64, n)}
				data[p.Name] = d
				pkgOrder = append(pkgOrder, p.Name)
			}
			if p.Failure == "" {
				d.metrics[i] = p.Metrics
			}
			for _, smp := range p.Samples {
				units := d.values[smp.Name]
				if units == nil {
					units = map[string][][]float64{}
					d.values[smp.Name] = units
					d.order = append(d.order, smp.Name)
				}
				for unit, v := range smp.Metrics {
					if units[unit] == nil {
						units[unit] = make([][]float64, n)
					}
					units[unit][i] = append(units[unit][i], v)
				}
			}
		}
	}

	// Per non-baseline toolchain: every comparable time verdict, and per-package metric ratios.
	speeds := make([][]Verdict, n)
	binary, gzip, memory := make([][]float64, n), make([][]float64, n), make([][]float64, n)
	for _, name := range pkgOrder {
		d := data[name]
		ps := PackageSummary{Name: strings.TrimPrefix(name, "mods/")}
		for _, bench := range d.order {
			ps.Rows = append(ps.Rows, benchRow(bench, d.values[bench], n))
		}
		for j := 1; j < n; j++ {
			line := PackageLine{Name: s.Names[j]}
			var ratios []float64
			uncertain := 0
			worst, best := Verdict{}, Verdict{}
			for _, row := range ps.Rows {
				v := row.TimeVs[j-1]
				if v.Class == "none" {
					continue
				}
				speeds[j] = append(speeds[j], v)
				ratios = append(ratios, v.Ratio)
				line.Count++
				if v.Uncertain {
					uncertain++
				}
				text := row.Name + " " + v.Text
				if v.Uncertain {
					text = row.Name + " ~" + v.Text
				}
				if v.Class == "worse" && (worst.Text == "" || v.Ratio > worst.Ratio) {
					worst, line.Worst = v, text
				}
				if v.Class == "better" && (best.Text == "" || v.Ratio < best.Ratio) {
					best, line.Best = v, text
				}
			}
			line.Speed = verdict(Time, geomean(ratios))
			line.Speed.Uncertain = uncertain*2 > line.Count
			line.Binary = metricVerdict(Size, d.metrics, j, "executable (bytes)", binary)
			metricVerdict(Size, d.metrics, j, "gzip -9 (bytes)", gzip)
			line.Memory = metricVerdict(Memory, d.metrics, j, "peak RSS (bytes)", memory)
			ps.Lines = append(ps.Lines, line)
		}
		ps.Measures = packageMeasures(d.metrics)
		s.Packages = append(s.Packages, ps)
	}

	total, uncertain := 0, 0
	for j := 1; j < n; j++ {
		sc := Score{Name: s.Names[j]}
		var ratios []float64
		for _, v := range speeds[j] {
			ratios = append(ratios, v.Ratio)
			switch v.Class {
			case "better":
				sc.Faster++
			case "worse":
				sc.Slower++
			default:
				sc.Same++
			}
			total++
			if v.Uncertain {
				uncertain++
			}
		}
		sc.Speed = verdict(Time, geomean(ratios))
		sc.Binary = verdict(Size, geomean(binary[j]))
		sc.Gzip = verdict(Size, geomean(gzip[j]))
		sc.Memory = verdict(Memory, geomean(memory[j]))
		s.Scores = append(s.Scores, sc)
	}
	s.MostlyUncertain = uncertain*2 > total
	for i := range s.Scores {
		s.Scores[i].Speed.Uncertain = s.MostlyUncertain
	}

	// Largest speed difference first; packages with nothing to compare last.
	distance := func(p PackageSummary) float64 {
		d := -1.0
		for _, l := range p.Lines {
			if l.Speed.Class != "none" {
				d = max(d, math.Abs(math.Log(l.Speed.Ratio)))
			}
		}
		return d
	}
	slices.SortStableFunc(s.Packages, func(a, b PackageSummary) int {
		if c := cmp.Compare(distance(b), distance(a)); c != 0 {
			return c
		}
		return strings.Compare(a.Name, b.Name)
	})
	return s
}

// metricVerdict compares one package metric of toolchain j with the
// baseline and records the ratio for the scorecard.
func metricVerdict(k Kind, metrics []map[string]float64, j int, unit string, acc [][]float64) Verdict {
	b, okb := metrics[0][unit]
	o, oko := metrics[j][unit]
	if !okb || !oko || b <= 0 || o <= 0 {
		return noVerdict
	}
	acc[j] = append(acc[j], o/b)
	return verdict(k, o/b)
}

// packageMeasures lists the whole-test-executable figures any toolchain recorded.
func packageMeasures(metrics []map[string]float64) []ExtraMetric {
	var out []ExtraMetric
	for _, m := range []struct {
		key, label string
		kind       Kind
	}{
		{"executable (bytes)", "test binary", Size},
		{"gzip -9 (bytes)", "gzipped", Size},
		{"peak RSS (bytes)", "peak RSS", Memory},
		{"elapsed (ms)", "elapsed", Time},
	} {
		e := ExtraMetric{Unit: m.label, Values: make([]string, len(metrics)), Vs: []Verdict{}}
		found := false
		for i, pm := range metrics {
			e.Values[i] = "—"
			if v, ok := pm[m.key]; ok {
				e.Values[i], found = formatValue(m.key, v), true
			}
		}
		if !found {
			continue
		}
		for j := 1; j < len(metrics); j++ {
			b, o := metrics[0][m.key], metrics[j][m.key]
			if b > 0 && o > 0 {
				e.Vs = append(e.Vs, verdict(m.kind, o/b))
			} else {
				e.Vs = append(e.Vs, noVerdict)
			}
		}
		out = append(out, e)
	}
	return out
}

func benchRow(name string, units map[string][][]float64, n int) BenchRow {
	row := BenchRow{Name: strings.TrimPrefix(name, "Benchmark")}
	values := func(unit string) []string {
		out := make([]string, n)
		for i := range out {
			out[i] = "—"
			if vs := units[unit]; vs != nil && len(vs[i]) > 0 {
				out[i] = formatValue(unit, median(vs[i]))
			}
		}
		return out
	}
	verdicts := func(k Kind, unit string) []Verdict {
		out := []Verdict{}
		for j := 1; j < n; j++ {
			vs := units[unit]
			if vs == nil {
				out = append(out, noVerdict)
				continue
			}
			out = append(out, compare(k, vs[0], vs[j]))
		}
		return out
	}
	row.Time, row.TimeVs = values(unitTime), verdicts(Time, unitTime)
	row.Bytes, row.BytesVs = values(unitBytes), verdicts(Memory, unitBytes)
	row.Allocs, row.AllocsVs = values(unitAllocs), verdicts(Count, unitAllocs)

	var extras []string
	for unit, vs := range units {
		if unit == unitTime || unit == unitBytes || unit == unitAllocs {
			continue
		}
		for j := 1; j < n; j++ {
			if len(vs[0]) == 0 || len(vs[j]) == 0 || median(vs[0]) != median(vs[j]) {
				extras = append(extras, unit)
				break
			}
		}
	}
	slices.Sort(extras)
	for _, unit := range extras {
		// A custom counter that differs means the toolchains did different
		// work, not that one did better: keep the words, drop the colour.
		vs := verdicts(Count, unit)
		for i := range vs {
			if vs[i].Class == "better" || vs[i].Class == "worse" {
				vs[i].Class = "neutral"
			}
		}
		row.Extra = append(row.Extra, ExtraMetric{Unit: unit, Values: values(unit), Vs: vs})
	}
	return row
}
