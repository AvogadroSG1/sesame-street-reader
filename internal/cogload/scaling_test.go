package cogload

import (
	"math"
	"runtime"
	"testing"
	"time"
)

// Scaling checks replace fixed time limits. Each one runs the same work at size n
// and at size 4n, and compares the two times. Only the ratio is compared, so the
// check does not depend on how fast the machine is. Work that grows in proportion
// to its size takes about 4 times as long at 4n. Work that grows with the square of
// its size takes about 16 times as long. Work whose cost does not depend on its size
// takes about as long as at n.
const (
	// maxGrowth is the largest ratio that passes for work that should grow with its
	// size. It sits between linear growth (4) and quadratic growth (16).
	maxGrowth = 8
	// maxFlatGrowth is the largest ratio that passes for work that should not depend
	// on its size. Linear growth in that size (4) fails it.
	maxFlatGrowth = 2
	// scalingFloor is the shortest time a size is compared at. A time below it is
	// noise. The time at n is raised to it before the ratio is taken, and a time at
	// 4n below it passes.
	scalingFloor = 20 * time.Millisecond
	// scalingRuns is how many times each size is run. The fastest run counts, which
	// keeps load from other tests out of the comparison.
	scalingRuns = 3
)

// assertNoQuadraticGrowth fails when work at size 4n takes more than maxGrowth
// times as long as work at size n. See assertGrowthAtMost.
func assertNoQuadraticGrowth(t *testing.T, n int, work func(size int) error) {
	t.Helper()
	assertGrowthAtMost(t, n, maxGrowth, work)
}

// assertGrowthAtMost runs work at size n and at size 4n, each scalingRuns times, and
// fails when the fastest run at 4n is more than maxRatio times the fastest run at n.
// work returns an error when its run fails.
//
// The caller must not call t.Parallel. Another test allocating at the same time
// slows the collector, and the slowdown falls on the larger runs, which is the
// noise this check is meant to avoid.
func assertGrowthAtMost(t *testing.T, n int, maxRatio float64, work func(size int) error) {
	t.Helper()
	small, err := fastestRun(n, work)
	if err != nil {
		t.Fatalf("work at size %d: %v", n, err)
	}
	large, err := fastestRun(4*n, work)
	if err != nil {
		t.Fatalf("work at size %d: %v", 4*n, err)
	}
	if ratio, steep := growthRatio(small, large, maxRatio); steep {
		t.Fatalf("work at size %d took %v and at size %d took %v: %.1f times as long, want at most %g times",
			n, small, 4*n, large, ratio, maxRatio)
	}
}

// growthRatio returns the ratio of the time at 4n to the time at n, and whether it
// exceeds maxRatio. A time at 4n below scalingFloor is too short to tell growth from
// noise, so it is never too steep.
func growthRatio(small, large time.Duration, maxRatio float64) (float64, bool) {
	if large < scalingFloor {
		return 0, false
	}
	ratio := float64(large) / float64(max(small, scalingFloor))
	return ratio, ratio > maxRatio
}

// fastestRun returns the fastest of scalingRuns runs of work at size, or the error
// of the first run that fails.
func fastestRun(size int, work func(size int) error) (time.Duration, error) {
	fastest := time.Duration(math.MaxInt64)
	for range scalingRuns {
		// Collect now, so the garbage of the previous run is not collected in this one.
		runtime.GC()
		start := time.Now()
		if err := work(size); err != nil {
			return 0, err
		}
		fastest = min(fastest, time.Since(start))
	}
	return fastest, nil
}

// TestGrowthRatioSeparatesLinearFromQuadratic checks the decision on fixed times, so
// it does not depend on how fast the machine runs.
func TestGrowthRatioSeparatesLinearFromQuadratic(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name        string
		small, long time.Duration
		maxRatio    float64
		steep       bool
	}{
		{name: "linear growth passes", small: 100 * time.Millisecond, long: 400 * time.Millisecond, maxRatio: maxGrowth, steep: false},
		{name: "quadratic growth fails", small: 100 * time.Millisecond, long: 1600 * time.Millisecond, maxRatio: maxGrowth, steep: true},
		{name: "a fast machine with linear growth passes", small: 25 * time.Millisecond, long: 100 * time.Millisecond, maxRatio: maxGrowth, steep: false},
		{name: "a tiny time at n is raised to the floor", small: time.Microsecond, long: 100 * time.Millisecond, maxRatio: maxGrowth, steep: false},
		{name: "a tiny time at n still fails when the growth is large", small: time.Microsecond, long: 400 * time.Millisecond, maxRatio: maxGrowth, steep: true},
		{name: "a time at 4n below the floor passes", small: time.Microsecond, long: 15 * time.Millisecond, maxRatio: maxGrowth, steep: false},
		{name: "flat work passes the flat bound", small: 100 * time.Millisecond, long: 110 * time.Millisecond, maxRatio: maxFlatGrowth, steep: false},
		{name: "linear growth in a flat check fails", small: 100 * time.Millisecond, long: 400 * time.Millisecond, maxRatio: maxFlatGrowth, steep: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if _, steep := growthRatio(tt.small, tt.long, tt.maxRatio); steep != tt.steep {
				t.Fatalf("growthRatio(%v, %v, %g) steep = %v, want %v", tt.small, tt.long, tt.maxRatio, steep, tt.steep)
			}
		})
	}
}
