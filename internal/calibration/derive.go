// Package calibration derives proposed Target Values from Calibration Evidence
// and builds set-only User Preferences patches.
package calibration

import (
	"fmt"
	"math"
	"math/big"
	"slices"

	"github.com/AvogadroSG1/sesame-street-reader/internal/cogload"
	"github.com/AvogadroSG1/sesame-street-reader/internal/preferences"
)

// Rating is a reader's stated fit for one observed Document or Curated Sample.
type Rating string

const (
	RatingHardToRead  Rating = "hard_to_read"
	RatingLikeReading Rating = "like_reading"
	RatingTooEasy     Rating = "too_easy"
	RatingSkip        Rating = "skip"
)

// Valid reports whether r is one of the defined calibration ratings.
func (r Rating) Valid() bool {
	switch r {
	case RatingHardToRead, RatingLikeReading, RatingTooEasy, RatingSkip:
		return true
	default:
		return false
	}
}

// LeafState is the derivation outcome state for one canonical Target Value leaf.
type LeafState string

const (
	StateProposed             LeafState = "proposed"
	StateUnavailable          LeafState = "unavailable"
	StateInsufficientEvidence LeafState = "insufficient_evidence"
	StateContradictory        LeafState = "contradictory"
)

// EvidenceKind describes how a proposed Target Value was supported by buckets.
type EvidenceKind string

const (
	EvidenceSingleAnchor EvidenceKind = "single_anchor"
	EvidenceAnchored     EvidenceKind = "anchored"
	EvidenceBracketed    EvidenceKind = "bracketed"
)

// ContradictionSubreason explains why a leaf was withheld as contradictory.
type ContradictionSubreason string

const (
	SubreasonTie                     ContradictionSubreason = "tie"
	SubreasonConflict                ContradictionSubreason = "conflict"
	SubreasonUnrepresentableMidpoint ContradictionSubreason = "unrepresentable_midpoint"
)

// BucketCounts records usable observation counts per non-skip rating bucket.
type BucketCounts struct {
	Like int `json:"like"`
	Hard int `json:"hard"`
	Easy int `json:"easy"`
}

// Observation pairs one measured cogload.Report with a reader's Rating and an
// optional set of canonical leaf keys to scope its contribution.
// A nil FocusLeaves contributes to all 15 canonical leaves; an explicitly empty
// non-nil slice contributes zero evidence.
type Observation struct {
	Report      cogload.Report
	Rating      Rating
	FocusLeaves []string
}

// LeafOutcome is the deterministic derivation result for one canonical leaf.
type LeafOutcome struct {
	Leaf      string                 `json:"leaf"`
	State     LeafState              `json:"state"`
	Value     any                    `json:"value,omitempty"`
	Display   string                 `json:"display,omitempty"`
	Evidence  EvidenceKind           `json:"evidence,omitempty"`
	Counts    BucketCounts           `json:"counts"`
	Subreason ContradictionSubreason `json:"subreason,omitempty"`
	Reason    string                 `json:"reason,omitempty"`
}

// Result holds derivation outcomes for all 15 canonical leaves in schema order.
type Result struct {
	Leaves []LeafOutcome `json:"leaves"`
}

// Leaf returns the outcome for canonical leaf key, if present.
func (r Result) Leaf(key string) (LeafOutcome, bool) {
	for _, leaf := range r.Leaves {
		if leaf.Leaf == key {
			return leaf, true
		}
	}
	return LeafOutcome{}, false
}

// Proposed returns all leaves in StateProposed, preserving canonical order.
func (r Result) Proposed() []LeafOutcome {
	var out []LeafOutcome
	for _, leaf := range r.Leaves {
		if leaf.State == StateProposed {
			out = append(out, leaf)
		}
	}
	return out
}

// Omitted returns all leaves not in StateProposed, preserving canonical order.
func (r Result) Omitted() []LeafOutcome {
	var out []LeafOutcome
	for _, leaf := range r.Leaves {
		if leaf.State != StateProposed {
			out = append(out, leaf)
		}
	}
	return out
}

const (
	mtldLeafKey   = "mtld"
	mtldMinWords  = 100
	maxInt64Float = 1 << 63 // math.Ldexp(1, 63), exact float64 boundary above math.MaxInt64
)

var (
	bigOne  = big.NewInt(1)
	bigTwo  = big.NewInt(2)
	bigHalf = big.NewRat(1, 2)
)

type leafAccumulator struct {
	easy          []float64
	like          []float64
	hard          []float64
	easyInt       []int64
	likeInt       []int64
	hardInt       []int64
	unavailCount  int
	unavailReason string
}

// Derive deterministically computes outcomes for all 15 canonical Target Value
// leaves from Calibration Evidence observations.
func Derive(observations []Observation) (Result, error) {
	accByKey := make(map[string]*leafAccumulator, len(preferences.Metrics))
	allKeys := make([]string, len(preferences.Metrics))
	for i, metric := range preferences.Metrics {
		accByKey[metric.Key] = &leafAccumulator{}
		allKeys[i] = metric.Key
	}

	// Validate every observation up front before extracting evidence.
	obsTargets := make([][]string, len(observations))
	for i, obs := range observations {
		if !obs.Rating.Valid() {
			return Result{}, fmt.Errorf("observation %d: invalid rating %q", i, obs.Rating)
		}
		if obs.FocusLeaves == nil {
			obsTargets[i] = allKeys
			continue
		}
		if len(obs.FocusLeaves) == 0 {
			// Explicitly empty focus list contributes zero evidence.
			continue
		}
		capHint := min(len(obs.FocusLeaves), len(preferences.Metrics))
		seen := make(map[string]struct{}, capHint)
		targets := make([]string, 0, capHint)
		for _, key := range obs.FocusLeaves {
			if _, ok := preferences.Lookup(key); !ok {
				return Result{}, fmt.Errorf("observation %d: unknown focus leaf %q", i, key)
			}
			if _, dup := seen[key]; dup {
				continue
			}
			seen[key] = struct{}{}
			targets = append(targets, key)
		}
		obsTargets[i] = targets
	}

	for i, obs := range observations {
		if obs.Rating == RatingSkip {
			continue
		}
		for _, key := range obsTargets[i] {
			// MTLD is asymmetric and ignores too_easy completely before extraction/validation.
			if key == mtldLeafKey && obs.Rating == RatingTooEasy {
				continue
			}
			metric, _ := preferences.Lookup(key)
			acc := accByKey[key]
			if metric.Integer {
				val, usable := extractIntLeaf(obs.Report, key)
				if !usable {
					continue
				}
				if err := validateSchemaInt64(metric, val); err != nil {
					return Result{}, fmt.Errorf("observation %d: %w", i, err)
				}
				switch obs.Rating {
				case RatingTooEasy:
					acc.easyInt = append(acc.easyInt, val)
				case RatingLikeReading:
					acc.likeInt = append(acc.likeInt, val)
				case RatingHardToRead:
					acc.hardInt = append(acc.hardInt, val)
				}
				continue
			}

			val, usable, unavail, unavailReason := extractFloatLeaf(obs.Report, key)
			if unavail {
				acc.unavailCount++
				if acc.unavailReason == "" && unavailReason != "" {
					acc.unavailReason = unavailReason
				}
				continue
			}
			if !usable {
				continue
			}
			if err := validateSchemaFloat(metric, val); err != nil {
				return Result{}, fmt.Errorf("observation %d: %w", i, err)
			}
			switch obs.Rating {
			case RatingTooEasy:
				acc.easy = append(acc.easy, val)
			case RatingLikeReading:
				acc.like = append(acc.like, val)
			case RatingHardToRead:
				acc.hard = append(acc.hard, val)
			}
		}
	}

	leaves := make([]LeafOutcome, len(preferences.Metrics))
	for i, metric := range preferences.Metrics {
		var outcome LeafOutcome
		var err error
		if metric.Integer {
			outcome, err = deriveIntLeaf(metric, accByKey[metric.Key])
		} else {
			outcome, err = deriveFloatLeaf(metric, accByKey[metric.Key])
		}
		if err != nil {
			return Result{}, err
		}
		leaves[i] = outcome
	}
	return Result{Leaves: leaves}, nil
}

// NormalizeInt64Target rounds a non-negative finite float64 to the nearest
// int64 with half-way ties rounded upward, rejecting negative, non-finite, or
// overflowing values before int64 conversion.
func NormalizeInt64Target(v float64) (int64, error) {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, fmt.Errorf("integer target must be finite, got %v", v)
	}
	if v < 0 {
		return 0, fmt.Errorf("integer target must be non-negative, got %v", v)
	}
	if v >= maxInt64Float {
		return 0, fmt.Errorf("integer target %v overflows int64", v)
	}
	whole, frac := math.Modf(v)
	if frac >= 0.5 {
		whole++
		if whole >= maxInt64Float {
			return 0, fmt.Errorf("integer target %v overflows int64", v)
		}
	}
	return int64(whole), nil
}

func extractIntLeaf(r cogload.Report, key string) (value int64, usable bool) {
	switch key {
	case "max_sentence_length":
		if r.Sentences > 0 {
			return int64(r.LongestSentence().Words), true
		}
		return 0, false
	case "paragraph_length.max":
		if len(r.Blocks) > 0 {
			return int64(r.ParagraphLength().Max.Words), true
		}
		return 0, false
	default:
		return 0, false
	}
}

func extractFloatLeaf(r cogload.Report, key string) (value float64, usable bool, unavailable bool, unavailReason string) {
	switch key {
	case "mean_sentence_length":
		if r.Sentences > 0 {
			return r.MeanSentenceLength(), true, false, ""
		}
		return 0, false, false, ""
	case "flesch_kincaid_grade":
		if r.HasFleschKincaidGrade() {
			return r.FleschKincaidGrade(), true, false, ""
		}
		return 0, false, false, ""
	case "paragraph_length.mean":
		if len(r.Blocks) > 0 {
			return r.ParagraphLength().Mean, true, false, ""
		}
		return 0, false, false, ""
	case "mtld":
		if r.MTLD.Status == cogload.MTLDOK && r.MTLD.EligibleWords >= mtldMinWords {
			return r.MTLD.Value, true, false, ""
		}
		return 0, false, false, ""
	case "nominalization_density":
		if r.Words > 0 {
			return r.NominalizationDensity.Value, true, false, ""
		}
		return 0, false, false, ""
	case "prose_comparison":
		if r.Words > 0 {
			return r.ProseComparison.Value, true, false, ""
		}
		return 0, false, false, ""
	case "mean_t_unit_length":
		if !r.MeanTUnitLength.Available {
			return 0, false, true, r.MeanTUnitLength.Reason
		}
		if r.MeanTUnitLength.TUnits > 0 {
			return r.MeanTUnitLength.Value, true, false, ""
		}
		return 0, false, false, ""
	case "clauses_per_t_unit":
		if !r.ClausesPerTUnit.Available {
			return 0, false, true, r.ClausesPerTUnit.Reason
		}
		if r.ClausesPerTUnit.TUnits > 0 {
			return r.ClausesPerTUnit.Value, true, false, ""
		}
		return 0, false, false, ""
	case "requirement_action_density":
		if !r.RequirementActionDensity.Available {
			return 0, false, true, r.RequirementActionDensity.Reason
		}
		if r.Sentences > 0 {
			return r.RequirementActionDensity.Value, true, false, ""
		}
		return 0, false, false, ""
	case "list_as_prose":
		if !r.ListAsProse.Available {
			return 0, false, true, r.ListAsProse.Reason
		}
		if r.Sentences > 0 {
			return r.ListAsProse.Value, true, false, ""
		}
		return 0, false, false, ""
	case "entity_layer_churn.mean_distinct_entities":
		if !r.EntityLayerChurn.Available {
			return 0, false, true, r.EntityLayerChurn.Reason
		}
		if len(r.Blocks) > 0 {
			return r.EntityLayerChurn.MeanDistinctEntities, true, false, ""
		}
		return 0, false, false, ""
	case "entity_layer_churn.transition_rate":
		if !r.EntityLayerChurn.Available {
			return 0, false, true, r.EntityLayerChurn.Reason
		}
		if r.EntityLayerChurn.TransitionStatus == cogload.ChurnOK {
			return r.EntityLayerChurn.TransitionRate, true, false, ""
		}
		return 0, false, false, ""
	case "diagrammable_prose":
		if !r.DiagrammableProse.Available {
			return 0, false, true, r.DiagrammableProse.Reason
		}
		if r.Words > 0 {
			return r.DiagrammableProse.Value, true, false, ""
		}
		return 0, false, false, ""
	default:
		return 0, false, false, ""
	}
}

func validateSchemaFloat(metric preferences.Metric, v float64) error {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return fmt.Errorf("%s: value %v is not finite", metric.Key, v)
	}
	if v < metric.Min || v > metric.Max {
		return fmt.Errorf("%s: value %v is outside valid range [%v, %v]", metric.Key, v, metric.Min, metric.Max)
	}
	return nil
}

func validateSchemaInt64(metric preferences.Metric, v int64) error {
	if metric.Min == 0 && math.IsInf(metric.Max, 1) {
		if v < 0 {
			return fmt.Errorf("%s: value %d is outside valid range [%v, %v]", metric.Key, v, metric.Min, metric.Max)
		}
		return nil
	}
	if !math.IsInf(metric.Min, -1) {
		minRat := new(big.Rat).SetFloat64(metric.Min)
		if minRat == nil || new(big.Rat).SetInt64(v).Cmp(minRat) < 0 {
			return fmt.Errorf("%s: value %d is outside valid range [%v, %v]", metric.Key, v, metric.Min, metric.Max)
		}
	}
	if !math.IsInf(metric.Max, 1) {
		maxRat := new(big.Rat).SetFloat64(metric.Max)
		if maxRat == nil || new(big.Rat).SetInt64(v).Cmp(maxRat) > 0 {
			return fmt.Errorf("%s: value %d is outside valid range [%v, %v]", metric.Key, v, metric.Min, metric.Max)
		}
	}
	return nil
}

func unavailableOrInsufficient(metric preferences.Metric, counts BucketCounts, acc *leafAccumulator) LeafOutcome {
	if acc.unavailCount > 0 {
		reason := acc.unavailReason
		if reason == "" {
			reason = "required model unavailable"
		}
		return LeafOutcome{
			Leaf:   metric.Key,
			State:  StateUnavailable,
			Counts: counts,
			Reason: reason,
		}
	}
	return LeafOutcome{
		Leaf:   metric.Key,
		State:  StateInsufficientEvidence,
		Counts: counts,
		Reason: "no usable calibration observations",
	}
}

func deriveIntLeaf(metric preferences.Metric, acc *leafAccumulator) (LeafOutcome, error) {
	counts := BucketCounts{
		Like: len(acc.likeInt),
		Hard: len(acc.hardInt),
		Easy: len(acc.easyInt),
	}
	if counts.Like+counts.Hard+counts.Easy == 0 {
		return unavailableOrInsufficient(metric, counts, acc), nil
	}

	var medE, medL, medH *big.Rat
	if len(acc.easyInt) > 0 {
		medE = medianInt64(acc.easyInt)
	}
	if len(acc.likeInt) > 0 {
		medL = medianInt64(acc.likeInt)
	}
	if len(acc.hardInt) > 0 {
		medH = medianInt64(acc.hardInt)
	}

	candidate, evidence, withheld := selectCandidateRat(metric, counts, medE, medL, medH)
	if withheld != nil {
		return *withheld, nil
	}

	n, err := roundRatToInt64(candidate)
	if err != nil {
		return LeafOutcome{}, fmt.Errorf("%s: %w", metric.Key, err)
	}
	if err := validateSchemaInt64(metric, n); err != nil {
		return LeafOutcome{}, err
	}

	storedRat := new(big.Rat).SetInt64(n)
	if boundWithheld := checkPostNormalizationBounds(metric, counts, storedRat, medE, medH); boundWithheld != nil {
		return *boundWithheld, nil
	}

	return LeafOutcome{
		Leaf:     metric.Key,
		State:    StateProposed,
		Value:    n,
		Display:  preferences.FormatIntTarget(n),
		Evidence: evidence,
		Counts:   counts,
	}, nil
}

func deriveFloatLeaf(metric preferences.Metric, acc *leafAccumulator) (LeafOutcome, error) {
	counts := BucketCounts{
		Like: len(acc.like),
		Hard: len(acc.hard),
		Easy: len(acc.easy),
	}
	if counts.Like+counts.Hard+counts.Easy == 0 {
		return unavailableOrInsufficient(metric, counts, acc), nil
	}

	var medE, medL, medH *big.Rat
	if len(acc.easy) > 0 {
		medE = medianFloatRat(acc.easy)
	}
	if len(acc.like) > 0 {
		medL = medianFloatRat(acc.like)
	}
	if len(acc.hard) > 0 {
		medH = medianFloatRat(acc.hard)
	}

	candidate, evidence, withheld := selectCandidateRat(metric, counts, medE, medL, medH)
	if withheld != nil {
		return *withheld, nil
	}

	storedFloat, _ := candidate.Float64()
	if storedFloat == 0 {
		storedFloat = 0 // normalize -0.0 to +0.0
	}
	if err := validateSchemaFloat(metric, storedFloat); err != nil {
		return LeafOutcome{}, err
	}

	storedRat := new(big.Rat).SetFloat64(storedFloat)
	if boundWithheld := checkPostNormalizationBounds(metric, counts, storedRat, medE, medH); boundWithheld != nil {
		return *boundWithheld, nil
	}

	return LeafOutcome{
		Leaf:     metric.Key,
		State:    StateProposed,
		Value:    storedFloat,
		Display:  preferences.FormatFloatTarget(storedFloat),
		Evidence: evidence,
		Counts:   counts,
	}, nil
}

func selectCandidateRat(metric preferences.Metric, counts BucketCounts, medE, medL, medH *big.Rat) (*big.Rat, EvidenceKind, *LeafOutcome) {
	if metric.Key == mtldLeafKey {
		// MTLD is asymmetric: too_easy never participates in ordering or bracketing.
		if medL == nil {
			return nil, "", &LeafOutcome{
				Leaf:   metric.Key,
				State:  StateInsufficientEvidence,
				Counts: counts,
				Reason: "mtld requires at least one like_reading observation",
			}
		}
		if medH != nil {
			switch cmp := medH.Cmp(medL); {
			case cmp < 0:
				return nil, "", &LeafOutcome{
					Leaf:      metric.Key,
					State:     StateContradictory,
					Subreason: SubreasonConflict,
					Counts:    counts,
					Reason:    "hard_to_read median is below like_reading median",
				}
			case cmp == 0:
				return nil, "", &LeafOutcome{
					Leaf:      metric.Key,
					State:     StateContradictory,
					Subreason: SubreasonTie,
					Counts:    counts,
					Reason:    "hard_to_read median equals like_reading median",
				}
			}
		}
		if counts.Like == 1 {
			return medL, EvidenceSingleAnchor, nil
		}
		return medL, EvidenceAnchored, nil
	}

	// Lower-is-lighter leaves require strict ordering across every pair of non-empty buckets.
	hasConflict := false
	hasTie := false
	checkPair := func(left, right *big.Rat) {
		switch cmp := left.Cmp(right); {
		case cmp > 0:
			hasConflict = true
		case cmp == 0:
			hasTie = true
		}
	}
	if medE != nil && medL != nil {
		checkPair(medE, medL)
	}
	if medL != nil && medH != nil {
		checkPair(medL, medH)
	}
	if medE != nil && medH != nil {
		checkPair(medE, medH)
	}
	if hasConflict {
		return nil, "", &LeafOutcome{
			Leaf:      metric.Key,
			State:     StateContradictory,
			Subreason: SubreasonConflict,
			Counts:    counts,
			Reason:    "rating buckets are ordered contrary to metric direction",
		}
	}
	if hasTie {
		return nil, "", &LeafOutcome{
			Leaf:      metric.Key,
			State:     StateContradictory,
			Subreason: SubreasonTie,
			Counts:    counts,
			Reason:    "adjacent rating buckets have identical medians",
		}
	}

	switch {
	case medL != nil:
		if counts.Like == 1 {
			return medL, EvidenceSingleAnchor, nil
		}
		return medL, EvidenceAnchored, nil
	case medE != nil && medH != nil:
		return midpointRat(medE, medH), EvidenceBracketed, nil
	default:
		return nil, "", &LeafOutcome{
			Leaf:   metric.Key,
			State:  StateInsufficientEvidence,
			Counts: counts,
			Reason: "requires at least one like_reading observation or both too_easy and hard_to_read observations",
		}
	}
}

func checkPostNormalizationBounds(metric preferences.Metric, counts BucketCounts, storedRat, medE, medH *big.Rat) *LeafOutcome {
	if metric.Key != mtldLeafKey && medE != nil && storedRat.Cmp(medE) <= 0 {
		return &LeafOutcome{
			Leaf:      metric.Key,
			State:     StateContradictory,
			Subreason: SubreasonUnrepresentableMidpoint,
			Counts:    counts,
			Reason:    "normalized target is not strictly above too_easy median",
		}
	}
	if medH != nil && storedRat.Cmp(medH) >= 0 {
		return &LeafOutcome{
			Leaf:      metric.Key,
			State:     StateContradictory,
			Subreason: SubreasonUnrepresentableMidpoint,
			Counts:    counts,
			Reason:    "normalized target is not strictly below hard_to_read median",
		}
	}
	return nil
}

func medianInt64(vals []int64) *big.Rat {
	sorted := slices.Clone(vals)
	slices.Sort(sorted)
	n := len(sorted)
	mid := n / 2
	if n%2 == 1 {
		return new(big.Rat).SetInt64(sorted[mid])
	}
	sum := new(big.Int).Add(big.NewInt(sorted[mid-1]), big.NewInt(sorted[mid]))
	return new(big.Rat).SetFrac(sum, bigTwo)
}

func medianFloatRat(vals []float64) *big.Rat {
	sorted := slices.Clone(vals)
	slices.Sort(sorted)
	n := len(sorted)
	mid := n / 2
	if n%2 == 1 {
		return new(big.Rat).SetFloat64(sorted[mid])
	}
	a := new(big.Rat).SetFloat64(sorted[mid-1])
	b := new(big.Rat).SetFloat64(sorted[mid])
	return midpointRat(a, b)
}

func midpointRat(a, b *big.Rat) *big.Rat {
	sum := new(big.Rat).Add(a, b)
	return sum.Mul(sum, bigHalf)
}

func roundRatToInt64(r *big.Rat) (int64, error) {
	if r.Sign() < 0 {
		return 0, fmt.Errorf("integer target must be non-negative, got %s", r.RatString())
	}
	q, rem := new(big.Int).QuoRem(r.Num(), r.Denom(), new(big.Int))
	twiceRem := new(big.Int).Lsh(rem, 1)
	if twiceRem.Cmp(r.Denom()) >= 0 {
		q.Add(q, bigOne)
	}
	if !q.IsInt64() {
		return 0, fmt.Errorf("integer target %s overflows int64", r.RatString())
	}
	return q.Int64(), nil
}
