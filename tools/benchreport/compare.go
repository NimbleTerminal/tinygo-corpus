package main

import (
	"math"
	"slices"
	"strconv"
	"strings"
)

// Kind selects the words used to describe a ratio. Lower is better for
// every kind.
type Kind int

const (
	Time   Kind = iota // slower / faster
	Size               // larger / smaller
	Memory             // more / less
	Count              // more / fewer
)

var words = map[Kind][2]string{
	Time:   {"slower", "faster"},
	Size:   {"larger", "smaller"},
	Memory: {"more", "less"},
	Count:  {"more", "fewer"},
}

// sameBand is the largest factor still reported as "about the same".
const sameBand = 1.05

// Verdict describes one toolchain against the baseline.
type Verdict struct {
	Ratio     float64 // other / baseline
	Text      string  // "1.4× slower", "about the same", "—"
	Class     string  // better, worse, same or none
	Uncertain bool    // too few samples, or noise larger than the difference
}

var noVerdict = Verdict{Text: "—", Class: "none"}

// verdict words a ratio, without judging noise.
func verdict(k Kind, ratio float64) Verdict {
	if !(ratio > 0) || math.IsInf(ratio, 0) {
		return noVerdict
	}
	mag, word, class := ratio, words[k][0], "worse"
	if ratio < 1 {
		mag, word, class = 1/ratio, words[k][1], "better"
	}
	if mag < sameBand {
		return Verdict{Ratio: ratio, Text: "about the same", Class: "same"}
	}
	return Verdict{Ratio: ratio, Text: sigFigs(mag, 2) + "× " + word, Class: class}
}

// compare judges two sets of samples by their medians.
func compare(k Kind, base, other []float64) Verdict {
	if len(base) == 0 || len(other) == 0 {
		return noVerdict
	}
	mb, mo := median(base), median(other)
	few := len(base) < 3 || len(other) < 3
	switch {
	case mb == 0 && mo == 0:
		return Verdict{Ratio: 1, Text: "same", Class: "same"}
	case mb == 0:
		return Verdict{Ratio: math.Inf(1), Text: "up from 0", Class: "worse", Uncertain: few}
	case mo == 0:
		return Verdict{Ratio: 0, Text: "down to 0", Class: "better", Uncertain: few}
	}
	v := verdict(k, mo/mb)
	diff := math.Abs(v.Ratio - 1)
	v.Uncertain = few || spread(base) > diff || spread(other) > diff
	return v
}

func median(vs []float64) float64 {
	if len(vs) == 0 {
		return math.NaN()
	}
	s := slices.Clone(vs)
	slices.Sort(s)
	return (s[(len(s)-1)/2] + s[len(s)/2]) / 2
}

// spread is (max − min) / median: 0 for fewer than two values or a zero median.
func spread(vs []float64) float64 {
	m := median(vs)
	if len(vs) < 2 || m == 0 {
		return 0
	}
	return (slices.Max(vs) - slices.Min(vs)) / m
}

// geomean is the geometric mean of positive finite ratios; NaN when there are none.
func geomean(ratios []float64) float64 {
	sum, n := 0.0, 0
	for _, r := range ratios {
		if r > 0 && !math.IsInf(r, 0) {
			sum += math.Log(r)
			n++
		}
	}
	if n == 0 {
		return math.NaN()
	}
	return math.Exp(sum / float64(n))
}

// roundSig rounds x to n significant figures.
func roundSig(x float64, n int) float64 {
	if x == 0 || math.IsNaN(x) || math.IsInf(x, 0) {
		return x
	}
	p := math.Pow(10, float64(n-1)-math.Floor(math.Log10(math.Abs(x))))
	return math.Round(x*p) / p
}

// sigFigs formats x with exactly n significant figures ("3.0", "14", "2.80").
func sigFigs(x float64, n int) string {
	r := roundSig(x, n)
	decimals := 0
	if r != 0 {
		decimals = max(0, n-1-int(math.Floor(math.Log10(math.Abs(r)))))
	}
	return strconv.FormatFloat(r, 'f', decimals, 64)
}

// scaled finds the largest unit in which v is at least 1, moving up a unit
// when rounding would print 1000 or more.
func scaled(v float64, units []string, round func(float64) float64) (float64, string) {
	i := 0
	for i < len(units)-1 && math.Abs(v) >= 1000 {
		v /= 1000
		i++
	}
	if i < len(units)-1 && math.Abs(round(v)) >= 1000 {
		v /= 1000
		i++
	}
	return v, units[i]
}

func formatTime(ns float64) string {
	v, unit := scaled(ns, []string{"ns", "µs", "ms", "s"}, func(x float64) float64 { return roundSig(x, 3) })
	return sigFigs(v, 3) + " " + unit
}

func formatBytes(b float64) string {
	oneDecimal := func(x float64) bool { return math.Abs(math.Round(x*10)/10) < 10 }
	v, unit := scaled(b, []string{"B", "KB", "MB", "GB", "TB"}, math.Round)
	if unit != "B" && oneDecimal(v) {
		return strconv.FormatFloat(math.Round(v*10)/10, 'f', 1, 64) + " " + unit
	}
	return strconv.FormatFloat(math.Round(v), 'f', 0, 64) + " " + unit
}

func formatCount(n float64) string {
	if math.Abs(n) >= 100 {
		n = math.Round(n) // medians of even sample counts end in .5
	}
	if n != math.Trunc(n) || math.Abs(n) >= 1e15 {
		return strconv.FormatFloat(roundSig(n, 3), 'f', -1, 64)
	}
	s := strconv.FormatInt(int64(math.Abs(n)), 10)
	var b strings.Builder
	if n < 0 {
		b.WriteByte('-')
	}
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(c)
	}
	return b.String()
}

// formatValue formats a metric by its unit: Go's ns/op, byte metrics,
// the package elapsed time, or anything else as a count.
func formatValue(unit string, v float64) string {
	switch {
	case unit == "ns/op":
		return formatTime(v)
	case unit == "elapsed (ms)":
		return formatTime(v * 1e6)
	case unit == "B/op" || strings.Contains(unit, "bytes"):
		return formatBytes(v)
	}
	return formatCount(v)
}
