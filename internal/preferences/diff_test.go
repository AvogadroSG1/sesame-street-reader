package preferences

import (
	"math"
	"testing"
)

func TestHasTargets(t *testing.T) {
	for _, tc := range []struct {
		name    string
		targets map[string]any
		want    bool
	}{
		{"missing", nil, false},
		{"empty composite", map[string]any{"paragraph_length": map[string]any{}}, false},
		{"unknown", map[string]any{"unknown": Target{}}, false},
		{"scalar zero", map[string]any{"mtld": Target{Value: 0.0}}, true},
		{"composite zero", map[string]any{"paragraph_length": map[string]any{"max": Target{Value: int64(0)}}}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := (PreferencesPayload{Targets: tc.targets}).HasTargets(); got != tc.want {
				t.Fatalf("HasTargets = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestDiff(t *testing.T) {
	if got := FloatDiff(10.0/3, 1.666); math.Abs(got-1.6673333333333333) > 1e-14 {
		t.Fatalf("unrounded diff = %.17g", got)
	}
	if got := FloatDiff(1, 2); got != -1 {
		t.Fatalf("float diff = %v", got)
	}
	if got := FloatDiff(math.Copysign(0, -1), 0); got != 0 || math.Signbit(got) {
		t.Fatalf("signed zero: %v", got)
	}
	for _, tc := range []struct {
		measured     int
		target, want int64
	}{{5, 3, 2}, {2, 5, -3}, {0, 0, 0}} {
		if got := IntDiff(tc.measured, tc.target); got != tc.want {
			t.Fatalf("IntDiff(%d,%d) = %d", tc.measured, tc.target, got)
		}
	}
	for _, tc := range []struct {
		value          any
		floatOK, intOK bool
	}{{1.25, true, false}, {int64(2), false, true}, {nil, false, false}, {2, false, false}} {
		target := Target{Value: tc.value}
		f, fok := target.FloatValue()
		i, iok := target.IntValue()
		if fok != tc.floatOK || iok != tc.intOK || (fok && f != 1.25) || (iok && i != 2) {
			t.Fatalf("extract %v: %v %v %v %v", tc.value, f, fok, i, iok)
		}
	}
}

func TestFormatFloat(t *testing.T) {
	for _, tc := range []struct {
		value float64
		want  string
	}{
		{1.666, "1.666"},
		{1.6673, "1.6673"},
		{20.0, "20.0"},
		{-3.0, "-3.0"},
		{0, "0.0"},
		{math.Copysign(0, -1), "0.0"},
		{1e-5, "1e-05"},
		{1e21, "1e+21"},
	} {
		if got := FormatFloatTarget(tc.value); got != tc.want {
			t.Errorf("FormatFloatTarget(%v) = %q, want %q", tc.value, got, tc.want)
		}
	}
	for _, tc := range []struct {
		value     float64
		precision int
		want      string
	}{
		{1.6673, 0, "+2"},
		{1.6673, 1, "+1.7"},
		{1.6673, 2, "+1.67"},
		{1.6673, 3, "+1.667"},
		{-1.25, 2, "-1.25"},
		{-0.001, 2, "0.00"},
		{0.001, 2, "0.00"},
		{math.Copysign(0, -1), 0, "0"},
		{0, 3, "0.000"},
		{999999999.5, 2, "+999999999.50"},
		{1e9, 2, "+1.00e+09"},
		{-1e9, 2, "-1.00e+09"},
		{-1e21 + 3, 2, "-1.00e+21"},
		{1e21, 0, "+1e+21"},
	} {
		if got := FormatFloatDiff(tc.value, tc.precision); got != tc.want {
			t.Errorf("FormatFloatDiff(%v, %d) = %q, want %q", tc.value, tc.precision, got, tc.want)
		}
	}
}

func TestFormatIntAndSource(t *testing.T) {
	for _, tc := range []struct {
		value        int64
		target, diff string
	}{{3, "3", "+3"}, {-3, "-3", "-3"}, {0, "0", "0"}} {
		if got := FormatIntTarget(tc.value); got != tc.target {
			t.Errorf("target = %q", got)
		}
		if got := FormatIntDiff(tc.value); got != tc.diff {
			t.Errorf("diff = %q", got)
		}
	}
	for source, want := range map[string]string{"user": "user preferences", "project": "project config", "": "-", "other": "-"} {
		if got := SourceLabel(source); got != want {
			t.Errorf("source %q = %q", source, got)
		}
	}
}

func TestComposite(t *testing.T) {
	for _, tc := range []struct{ left, right, target, diff string }{
		{"", "", "-", "-"}, {"1", "", "1 / -", "1 / -"}, {"", "2", "- / 2", "- / 2"},
		{"1", "2", "1 / 2", "1 / 2"}, {"-", "-", "- / -", "-"}, {"", "-", "- / -", "-"}, {"-", "+2", "- / +2", "- / +2"},
	} {
		if got := FormatCompositeTarget(tc.left, tc.right); got != tc.target {
			t.Errorf("target %q/%q = %q", tc.left, tc.right, got)
		}
		if got := FormatCompositeDiff(tc.left, tc.right); got != tc.diff {
			t.Errorf("diff %q/%q = %q", tc.left, tc.right, got)
		}
	}
	for _, tc := range []struct{ left, right, want string }{
		{"", "", "-"}, {"user", "", "user preferences"}, {"", "project", "project config"},
		{"user", "user", "user preferences"}, {"project", "project", "project config"},
		{"user", "project", "user preferences / project config"}, {"project", "user", "project config / user preferences"},
	} {
		if got := FormatCompositeSource(tc.left, tc.right); got != tc.want {
			t.Errorf("source %q/%q = %q, want %q", tc.left, tc.right, got, tc.want)
		}
	}
}
