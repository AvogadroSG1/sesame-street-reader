package preferences

import (
	"math"
	"strconv"
	"strings"
)

// HasTargets reports whether any canonical target leaf is active.
func (p PreferencesPayload) HasTargets() bool {
	for _, metric := range Metrics {
		if _, ok := p.Get(metric.Key); ok {
			return true
		}
	}
	return false
}

// FloatValue extracts a floating-point target.
func (t Target) FloatValue() (float64, bool) {
	v, ok := t.Value.(float64)
	return v, ok
}

// IntValue extracts an integer target.
func (t Target) IntValue() (int64, bool) {
	v, ok := t.Value.(int64)
	return v, ok
}

// FloatDiff subtracts unrounded values and normalizes negative zero.
func FloatDiff(measured, target float64) float64 {
	d := measured - target
	if d == 0 {
		return 0
	}
	return d
}

// IntDiff subtracts integer values.
func IntDiff(measured int, target int64) int64 { return int64(measured) - target }

// FormatFloatTarget formats a float target without rounding or signed zero.
func FormatFloatTarget(target float64) string {
	if target == 0 {
		target = 0
	}
	v := strconv.FormatFloat(target, 'g', -1, 64)
	if !strings.ContainsAny(v, ".eE") {
		v += ".0"
	}
	return v
}

// FormatFloatDiff formats a signed difference, suppressing a rounded zero's sign.
func FormatFloatDiff(diff float64, precision int) string {
	if diff == 0 {
		diff = 0
	}
	if math.Abs(diff) >= 1e9 {
		v := strconv.FormatFloat(diff, 'e', precision, 64)
		if strings.HasPrefix(v, "-") {
			return v
		}
		return "+" + v
	}
	v := strconv.FormatFloat(diff, 'f', precision, 64)
	zero := strconv.FormatFloat(0, 'f', precision, 64)
	if v == "-"+zero {
		return zero
	}
	if v == zero || strings.HasPrefix(v, "-") {
		return v
	}
	return "+" + v
}

// FormatIntTarget formats a whole-number target.
func FormatIntTarget(target int64) string { return strconv.FormatInt(target, 10) }

// FormatIntDiff formats a signed whole-number difference.
func FormatIntDiff(diff int64) string {
	v := strconv.FormatInt(diff, 10)
	if diff > 0 {
		return "+" + v
	}
	return v
}

// SourceLabel renders a layer's display name.
func SourceLabel(source string) string {
	switch source {
	case "user":
		return "user preferences"
	case "project":
		return "project config"
	default:
		return "-"
	}
}

// FormatCompositeTarget combines target halves, marking unset halves.
func FormatCompositeTarget(left, right string) string {
	if left == "" && right == "" {
		return "-"
	}
	if left == "" {
		left = "-"
	}
	if right == "" {
		right = "-"
	}
	return left + " / " + right
}

// FormatCompositeDiff combines differences, collapsing two unavailable halves.
func FormatCompositeDiff(left, right string) string {
	if (left == "" || left == "-") && (right == "" || right == "-") {
		return "-"
	}
	return FormatCompositeTarget(left, right)
}

// FormatCompositeSource collapses a single or common source, splitting mixed layers.
func FormatCompositeSource(leftSrc, rightSrc string) string {
	if leftSrc == "" {
		return SourceLabel(rightSrc)
	}
	if rightSrc == "" || leftSrc == rightSrc {
		return SourceLabel(leftSrc)
	}
	return SourceLabel(leftSrc) + " / " + SourceLabel(rightSrc)
}
