package textstat

import (
	"slices"
	"testing"
)

// TestReadingEaseGradesMatchTextstatBands pins text_standard's Flesch Reading
// Ease bands (textstat 0.7.13): each lower bound is inclusive, each upper bound
// exclusive, and 100 or more falls through to 13 like a score below 30.
func TestReadingEaseGradesMatchTextstatBands(t *testing.T) {
	cases := []struct {
		score float64
		want  []int
	}{
		{120, []int{13}},
		{100, []int{13}},
		{99.99, []int{5}},
		{95, []int{5}},
		{90, []int{5}},
		{89.99, []int{6}},
		{85, []int{6}},
		{80, []int{6}},
		{79.99, []int{7}},
		{75, []int{7}},
		{70, []int{7}},
		{69.99, []int{8, 9}},
		{65, []int{8, 9}},
		{60, []int{8, 9}},
		{59.99, []int{10}},
		{55, []int{10}},
		{50, []int{10}},
		{49.99, []int{11}},
		{45, []int{11}},
		{40, []int{11}},
		{39.99, []int{12}},
		{35, []int{12}},
		{30, []int{12}},
		{29.99, []int{13}},
		{-20, []int{13}},
	}
	for _, tc := range cases {
		if got := appendReadingEaseGrades(nil, tc.score); !slices.Equal(got, tc.want) {
			t.Errorf("appendReadingEaseGrades(nil, %v) = %v, want %v", tc.score, got, tc.want)
		}
	}
	if got := appendReadingEaseGrades([]int{1, 2}, 65); !slices.Equal(got, []int{1, 2, 8, 9}) {
		t.Errorf("appendReadingEaseGrades kept %v, want the earlier grades then 8, 9", got)
	}
}

func TestGradeSuffix(t *testing.T) {
	cases := map[int]string{
		1: "st", 2: "nd", 3: "rd", 4: "th", 10: "th",
		11: "th", 12: "th", 13: "th", 14: "th",
		21: "st", 22: "nd", 23: "rd",
		111: "th", 113: "th", 121: "st",
	}
	for grade, want := range cases {
		if got := gradeSuffix(grade); got != want {
			t.Errorf("gradeSuffix(%d) = %q, want %q", grade, got, want)
		}
	}
}
