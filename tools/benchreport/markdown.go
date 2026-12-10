package main

import (
	"fmt"
	"strings"
)

// mdVerdict renders a verdict as plain text: the words carry it, ~ marks uncertainty.
func mdVerdict(v Verdict) string {
	if v.Uncertain {
		return "~" + v.Text
	}
	return v.Text
}

// mdCell escapes text for a Markdown table cell.
func mdCell(s string) string {
	return strings.ReplaceAll(s, "|", `\|`)
}

func mdValues(values []string, vs []Verdict) string {
	s := strings.Join(values, " → ")
	var notes []string
	for _, v := range vs {
		if v.Class != "none" {
			notes = append(notes, mdVerdict(v))
		}
	}
	if len(notes) > 0 {
		s += " (" + strings.Join(notes, ", ") + ")"
	}
	return mdCell(s)
}

func renderMarkdown(s Summary) ([]byte, error) {
	var b strings.Builder
	p := func(format string, args ...any) { fmt.Fprintf(&b, format, args...) }

	p("# Corpus benchmarks\n\n%s · %s · %s", s.Run.Timestamp, strings.Join(s.Names, " vs "), s.Run.Host)
	if s.Run.Dirty {
		p(" · modified checkout")
	}
	p("\n\n")
	if len(s.Settings) > 0 {
		p("**Settings** (flags shared by every package):\n\n")
		for _, st := range s.Settings {
			build := "defaults"
			if len(st.Build) > 0 {
				build = "`" + strings.Join(st.Build, " ") + "`"
			}
			p("- %s: build %s · run `%s`\n", mdCell(st.Name), build, strings.Join(st.Run, " "))
		}
		p("\n")
		if s.SpeedOpt {
			p("TinyGo is built with the -opt level shown above for speed; TinyGo's default is -opt=z, which optimizes for size, so these test binaries are larger and usually faster than a default build. ")
		}
		p("Per-package flags such as -stack-size come from corpus.yaml; the full commands are under Run details.\n\n")
	}
	if s.MostlyUncertain {
		p("> ⚠ Most results have fewer than 3 samples or more noise than difference. Treat small differences as unreliable (marked ~).\n\n")
	}

	if len(s.Scores) == 0 {
		p("Only one toolchain (%s): nothing to compare.\n\n", s.Names[0])
	} else {
		p("| | Speed | Test binary | Peak memory |\n|---|---|---|---|\n")
		for _, sc := range s.Scores {
			binary := mdVerdict(sc.Binary)
			if sc.Gzip.Class != "none" {
				binary += " (" + mdVerdict(sc.Gzip) + " gzipped)"
			}
			p("| %s vs %s | %s (%d faster · %d slower · %d about the same) | %s | %s |\n",
				mdCell(sc.Name), mdCell(s.Names[0]), mdVerdict(sc.Speed), sc.Faster, sc.Slower, sc.Same, binary, mdVerdict(sc.Memory))
		}
		p("\n")
	}

	p("## Packages\n\nLargest speed difference first; median values per operation.\n\n")
	if s.DurationBenchtime {
		p("Benchmarks ran for a fixed duration, so elapsed time and peak RSS compare different amounts of work. Use a fixed count such as BENCHTIME=100x for those.\n\n")
	}
	line := func(l PackageLine) string {
		speed := mdVerdict(l.Speed)
		if l.Speed.Class == "none" {
			speed = "no comparable benchmarks"
		}
		out := fmt.Sprintf("%s · binary %s · peak memory %s", speed, mdVerdict(l.Binary), mdVerdict(l.Memory))
		var ends []string
		if l.Worst != "" {
			ends = append(ends, "worst "+l.Worst)
		}
		if l.Best != "" {
			ends = append(ends, "best "+l.Best)
		}
		if len(ends) > 0 {
			out += " · " + strings.Join(ends, " · ")
		}
		return out
	}
	for _, pkg := range s.Packages {
		switch len(pkg.Lines) {
		case 0:
			p("- **%s**: %s\n", pkg.Name, benchmarkCount(len(pkg.Rows)))
		case 1:
			p("- **%s**: %s\n", pkg.Name, line(pkg.Lines[0]))
		default:
			p("- **%s**\n", pkg.Name)
			for _, l := range pkg.Lines {
				p("  - %s: %s\n", l.Name, line(l))
			}
		}
	}
	p("\n")

	others := s.Names[1:]
	for _, pkg := range s.Packages {
		p("<details><summary>%s: %s</summary>\n\n", pkg.Name, benchmarkCount(len(pkg.Rows)))
		if len(pkg.Measures) > 0 {
			var parts []string
			for _, m := range pkg.Measures {
				parts = append(parts, m.Unit+" "+mdValues(m.Values, m.Vs))
			}
			p("%s\n\n", strings.Join(parts, " · "))
		}
		p("| Benchmark |")
		for _, n := range s.Names {
			p(" %s |", mdCell(n))
		}
		for _, n := range others {
			p(" vs %s |", mdCell(n))
		}
		p(" Memory/op | Allocs/op |\n|---|%s%s---|---|\n", strings.Repeat("---:|", len(s.Names)), strings.Repeat("---|", len(others)))
		for _, row := range pkg.Rows {
			p("| %s |", mdCell(row.Name))
			for _, v := range row.Time {
				p(" %s |", v)
			}
			for _, v := range row.TimeVs {
				p(" %s |", mdVerdict(v))
			}
			p(" %s | %s |\n", mdValues(row.Bytes, row.BytesVs), mdValues(row.Allocs, row.AllocsVs))
			for _, e := range row.Extra {
				p("| ↳ %s |", mdCell(e.Unit))
				for _, v := range e.Values {
					p(" %s |", v)
				}
				for _, v := range e.Vs {
					p(" %s |", mdVerdict(v))
				}
				p(" | |\n")
			}
		}
		p("\n</details>\n\n")
	}

	if len(s.Failures) > 0 {
		p("## Failures\n\n")
		for _, f := range s.Failures {
			p("- %s\n", f)
		}
		p("\n")
	}
	p("<details><summary>Run details</summary>\n\n")
	p("- %s · %s · CPU %s · target %s\n- commit `%s`", s.Run.Timestamp, s.Run.Host, s.Run.CPU, s.Run.Target, s.Run.Commit)
	if s.Run.Dirty {
		p(" (modified checkout)")
	}
	p("\n\n| Toolchain | Version | Executable | GOMAXPROCS |\n|---|---|---|---|\n")
	for i, t := range s.Run.Toolchains {
		procs := "—"
		if t.Procs > 0 {
			procs = fmt.Sprint(t.Procs)
		}
		p("| %s | %s | %s | %s |\n", mdCell(s.Names[i]), mdCell(t.Version), mdCell(t.Executable), procs)
	}
	p("\n```\n")
	for i, t := range s.Run.Toolchains {
		for _, pk := range t.Packages {
			p("%s · %s: %s\n", s.Names[i], pk.Name, pk.Command)
		}
	}
	p("```\n\n</details>\n")
	return []byte(strings.TrimRight(b.String(), "\n") + "\n"), nil
}
