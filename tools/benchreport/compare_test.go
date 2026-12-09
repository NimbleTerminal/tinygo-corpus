package main

import (
	"math"
	"strings"
	"testing"
)

func TestVerdictWording(t *testing.T) {
	for _, c := range []struct {
		kind        Kind
		ratio       float64
		text, class string
	}{
		{Time, 1.4, "1.4× slower", "worse"},
		{Time, 1 / 3.0, "3.0× faster", "better"},
		{Time, 14.27, "14× slower", "worse"},
		{Time, 1.049, "about the same", "same"},
		{Time, 1.051, "1.1× slower", "worse"},
		{Time, 0.96, "about the same", "same"},
		{Size, 0.174, "5.7× smaller", "better"},
		{Memory, 2.2, "2.2× more", "worse"},
		{Memory, 0.628, "1.6× less", "better"},
		{Count, 1.17, "1.2× more", "worse"},
		{Count, 0.5, "2.0× fewer", "better"},
	} {
		v := verdict(c.kind, c.ratio)
		if v.Text != c.text || v.Class != c.class || v.Ratio != c.ratio {
			t.Errorf("verdict(%v, %v) = %+v, want %q %q", c.kind, c.ratio, v, c.text, c.class)
		}
	}
}

func TestCompareZeroes(t *testing.T) {
	if v := compare(Count, []float64{0, 0, 0}, []float64{0, 0, 0}); v != (Verdict{Ratio: 1, Text: "same", Class: "same"}) {
		t.Errorf("0 vs 0: %+v", v)
	}
	up := compare(Size, []float64{0, 0, 0}, []float64{184, 184, 184})
	if up.Text != "up from 0" || up.Class != "worse" || !math.IsInf(up.Ratio, 1) {
		t.Errorf("0 vs 184: %+v", up)
	}
	down := compare(Size, []float64{64, 64, 64}, []float64{0, 0, 0})
	if down.Text != "down to 0" || down.Class != "better" {
		t.Errorf("64 vs 0: %+v", down)
	}
	for _, v := range []Verdict{up, down} {
		if strings.Contains(v.Text, "Inf") || strings.Contains(v.Text, "NaN") {
			t.Errorf("non-finite text: %+v", v)
		}
	}
	if none := compare(Time, nil, []float64{5}); none.Class != "none" || none.Text != "—" {
		t.Errorf("missing baseline: %+v", none)
	}
}

func TestCompareNoise(t *testing.T) {
	if v := compare(Time, []float64{100, 100, 100}, []float64{150, 150, 150}); v.Uncertain {
		t.Errorf("steady samples marked uncertain: %+v", v)
	}
	if v := compare(Time, []float64{100}, []float64{150}); !v.Uncertain {
		t.Errorf("single sample not uncertain: %+v", v)
	}
	if v := compare(Time, []float64{80, 100, 120}, []float64{105, 110, 115}); !v.Uncertain {
		t.Errorf("noisy baseline not uncertain: %+v", v)
	}
}

func TestFormat(t *testing.T) {
	for _, c := range []struct{ got, want string }{
		{formatTime(500), "500 ns"},
		{formatTime(66625), "66.6 µs"},
		{formatTime(821334), "821 µs"},
		{formatTime(2797208), "2.80 ms"},
		{formatTime(121122833), "121 ms"},
		{formatTime(1.5e9), "1.50 s"},
		{formatBytes(64), "64 B"},
		{formatBytes(5552), "5.6 KB"},
		{formatBytes(433616), "434 KB"},
		{formatBytes(3943616), "3.9 MB"},
		{formatBytes(352783424), "353 MB"},
		{formatCount(2), "2"},
		{formatCount(8780), "8,780"},
		{formatCount(413246), "413,246"},
		{formatCount(2.5), "2.5"},
	} {
		if c.got != c.want {
			t.Errorf("got %q, want %q", c.got, c.want)
		}
	}
	if g := geomean([]float64{2, 0.5}); math.Abs(g-1) > 1e-12 {
		t.Errorf("geomean = %v", g)
	}
	if g := geomean(nil); !math.IsNaN(g) {
		t.Errorf("geomean(nil) = %v", g)
	}
}

func TestFormatCountMedians(t *testing.T) {
	for _, c := range []struct{ got, want string }{
		{formatCount(8783.5), "8,784"},
		{formatCount(413246.5), "413,247"},
		{formatCount(2.5), "2.5"},
	} {
		if c.got != c.want {
			t.Errorf("got %q, want %q", c.got, c.want)
		}
	}
}
