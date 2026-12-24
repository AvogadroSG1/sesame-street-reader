package calibration_test

import (
	"math"
	"strconv"
	"testing"

	"github.com/AvogadroSG1/sesame-street-reader/internal/calibration"
	"github.com/AvogadroSG1/sesame-street-reader/internal/cogload"
	"github.com/AvogadroSG1/sesame-street-reader/internal/preferences"
)

func TestRatingValid(t *testing.T) {
	for _, r := range []calibration.Rating{
		calibration.RatingHardToRead,
		calibration.RatingLikeReading,
		calibration.RatingTooEasy,
		calibration.RatingSkip,
	} {
		if !r.Valid() {
			t.Errorf("Rating(%q).Valid() = false, want true", r)
		}
	}
	for _, bad := range []calibration.Rating{"", "ok", "confirmed", "LIKE_READING"} {
		if bad.Valid() {
			t.Errorf("Rating(%q).Valid() = true, want false", bad)
		}
	}
}

func TestDeriveValidationErrors(t *testing.T) {
	r := basicReport(12, 1.0)

	if _, err := calibration.Derive([]calibration.Observation{
		{Report: r, Rating: calibration.Rating("bogus")},
	}); err == nil {
		t.Error("expected invalid rating to fail")
	}

	if _, err := calibration.Derive([]calibration.Observation{
		{Report: r, Rating: calibration.RatingLikeReading, FocusLeaves: []string{"not_a_leaf"}},
	}); err == nil {
		t.Error("expected unknown focus leaf to fail")
	}

	// Validation runs even on RatingSkip observations.
	if _, err := calibration.Derive([]calibration.Observation{
		{Report: r, Rating: calibration.RatingSkip, FocusLeaves: []string{"paragraph_length"}},
	}); err == nil {
		t.Error("expected composite key in FocusLeaves on skip observation to fail")
	}

	// NaN, +Inf, -Inf, and out-of-range values are rejected rather than clamped.
	rNaN := basicReport(12, math.NaN())
	if _, err := calibration.Derive([]calibration.Observation{
		{Report: rNaN, Rating: calibration.RatingLikeReading, FocusLeaves: []string{"prose_comparison"}},
	}); err == nil {
		t.Error("expected NaN prose_comparison to fail")
	}

	rInf := basicReport(12, math.Inf(1))
	if _, err := calibration.Derive([]calibration.Observation{
		{Report: rInf, Rating: calibration.RatingLikeReading, FocusLeaves: []string{"prose_comparison"}},
	}); err == nil {
		t.Error("expected +Inf prose_comparison to fail")
	}

	rBadRate := basicReport(12, 1.0)
	rBadRate.EntityLayerChurn.TransitionRate = 1.01
	if _, err := calibration.Derive([]calibration.Observation{
		{Report: rBadRate, Rating: calibration.RatingLikeReading, FocusLeaves: []string{"entity_layer_churn.transition_rate"}},
	}); err == nil {
		t.Error("expected transition_rate > 1 to fail")
	}

	rBadList := basicReport(12, 1.0)
	rBadList.ListAsProse.Value = 100.1
	if _, err := calibration.Derive([]calibration.Observation{
		{Report: rBadList, Rating: calibration.RatingLikeReading, FocusLeaves: []string{"list_as_prose"}},
	}); err == nil {
		t.Error("expected list_as_prose > 100 to fail")
	}

	// Negative integer count leaf is rejected rather than clamped.
	rNegBlock := cogload.Report{
		Blocks: []cogload.Block{{Line: 1, Kind: cogload.KindParagraph, Words: -5}},
	}
	if _, err := calibration.Derive([]calibration.Observation{
		{Report: rNegBlock, Rating: calibration.RatingLikeReading, FocusLeaves: []string{"paragraph_length.max"}},
	}); err == nil {
		t.Error("expected negative paragraph_length.max to fail")
	}
}

func TestDeriveEmptyAndSkipOnlyObservations(t *testing.T) {
	for _, name := range []string{"nil", "empty", "skip-only", "explicit-empty-focus"} {
		var obs []calibration.Observation
		switch name {
		case "empty":
			obs = []calibration.Observation{}
		case "skip-only":
			r := basicReport(12, 1.0)
			r.DiagrammableProse = cogload.DiagrammableProseDensity{Available: false, Reason: "gliner missing"}
			obs = []calibration.Observation{{Report: r, Rating: calibration.RatingSkip}}
		case "explicit-empty-focus":
			r := basicReport(12, 1.0)
			r.DiagrammableProse = cogload.DiagrammableProseDensity{Available: false, Reason: "gliner missing"}
			obs = []calibration.Observation{{Report: r, Rating: calibration.RatingLikeReading, FocusLeaves: []string{}}}
		}
		res, err := calibration.Derive(obs)
		if err != nil {
			t.Fatalf("%s: Derive: %v", name, err)
		}
		if len(res.Leaves) != len(preferences.Metrics) {
			t.Fatalf("%s: got %d leaves, want %d", name, len(res.Leaves), len(preferences.Metrics))
		}
		if len(res.Proposed()) != 0 {
			t.Errorf("%s: Proposed() = %d, want 0", name, len(res.Proposed()))
		}
		if len(res.Omitted()) != len(preferences.Metrics) {
			t.Errorf("%s: Omitted() = %d, want %d", name, len(res.Omitted()), len(preferences.Metrics))
		}
		for i, leaf := range res.Leaves {
			if leaf.Leaf != preferences.Metrics[i].Key {
				t.Errorf("%s: leaf[%d] = %q, want %q", name, i, leaf.Leaf, preferences.Metrics[i].Key)
			}
			if leaf.State != calibration.StateInsufficientEvidence {
				t.Errorf("%s: leaf %s state = %q, want insufficient_evidence", name, leaf.Leaf, leaf.State)
			}
			if leaf.Value != nil || leaf.Display != "" {
				t.Errorf("%s: leaf %s has value=%#v display=%q, want nil/empty", name, leaf.Leaf, leaf.Value, leaf.Display)
			}
		}
	}
}

func TestDerivePerLeafDenominatorsAndGenuineZeros(t *testing.T) {
	// Zero-denominator report where all sidecar models ARE available,
	// so every leaf must be insufficient_evidence (never unavailable, never 0).
	zeroDenom := cogload.Report{
		Words:                    0,
		Sentences:                0,
		ProseWords:               0,
		Syllables:                0,
		Blocks:                   nil,
		MTLD:                     cogload.MTLD{Status: cogload.MTLDUndefined, Value: 50, EligibleWords: 120},
		NominalizationDensity:    cogload.NominalizationDensity{Value: 0},
		ProseComparison:          cogload.ProseComparisonDensity{Value: 0},
		MeanTUnitLength:          cogload.MeanTUnitLength{Available: true, TUnits: 0, Value: 0},
		ClausesPerTUnit:          cogload.ClausesPerTUnit{Available: true, TUnits: 0, Value: 0},
		RequirementActionDensity: cogload.RequirementActionDensity{Available: true, Value: 0},
		ListAsProse:              cogload.ListAsProse{Available: true, Value: 0},
		EntityLayerChurn:         cogload.EntityLayerChurn{Available: true, TransitionStatus: cogload.ChurnTooShort, TransitionRate: 0},
		DiagrammableProse:        cogload.DiagrammableProseDensity{Available: true, Value: 0},
	}

	resZeroDenom, err := calibration.Derive([]calibration.Observation{
		{Report: zeroDenom, Rating: calibration.RatingLikeReading},
	})
	if err != nil {
		t.Fatalf("Derive zero-denom: %v", err)
	}
	for _, leaf := range resZeroDenom.Leaves {
		if leaf.State != calibration.StateInsufficientEvidence {
			t.Errorf("zero-denom %s state = %q, want insufficient_evidence", leaf.Leaf, leaf.State)
		}
	}

	// MTLD with MTLDOK but EligibleWords == 99 must be excluded; 100 must be included.
	r99 := basicReport(12, 1.0)
	r99.MTLD = cogload.MTLD{Status: cogload.MTLDOK, Value: 55.0, EligibleWords: 99}
	res99, err := calibration.Derive([]calibration.Observation{
		{Report: r99, Rating: calibration.RatingLikeReading, FocusLeaves: []string{"mtld"}},
	})
	if err != nil {
		t.Fatalf("Derive mtld 99: %v", err)
	}
	if leaf, _ := res99.Leaf("mtld"); leaf.State != calibration.StateInsufficientEvidence {
		t.Errorf("mtld with 99 words = %q, want insufficient_evidence", leaf.State)
	}

	r100 := basicReport(12, 1.0)
	r100.MTLD = cogload.MTLD{Status: cogload.MTLDOK, Value: 55.0, EligibleWords: 100}
	res100, err := calibration.Derive([]calibration.Observation{
		{Report: r100, Rating: calibration.RatingLikeReading, FocusLeaves: []string{"mtld"}},
	})
	if err != nil {
		t.Fatalf("Derive mtld 100: %v", err)
	}
	if leaf, _ := res100.Leaf("mtld"); leaf.State != calibration.StateProposed || leaf.Value != 55.0 {
		t.Errorf("mtld with 100 words = (%q, %#v), want (proposed, 55.0)", leaf.State, leaf.Value)
	}

	// Genuine 0.0 values on every metric whose denominator is positive.
	rZeros := buildReport(
		[]int{1},
		[]int{1},
		1,
		cogload.MTLD{Status: cogload.MTLDOK, Value: 0.0, EligibleWords: 100},
		0.0,
		0.0,
		cogload.MeanTUnitLength{Available: true, TUnits: 1, Value: 0.0},
		cogload.ClausesPerTUnit{Available: true, TUnits: 1, Value: 0.0},
		cogload.RequirementActionDensity{Available: true, Value: 0.0},
		cogload.ListAsProse{Available: true, Value: 0.0},
		cogload.EntityLayerChurn{Available: true, MeanDistinctEntities: 0.0, TransitionStatus: cogload.ChurnOK, TransitionRate: 0.0},
		cogload.DiagrammableProseDensity{Available: true, Value: 0.0},
	)
	resZeros, err := calibration.Derive([]calibration.Observation{
		{Report: rZeros, Rating: calibration.RatingLikeReading},
	})
	if err != nil {
		t.Fatalf("Derive genuine zeros: %v", err)
	}
	if len(resZeros.Proposed()) != len(preferences.Metrics) {
		t.Fatalf("genuine zeros proposed %d leaves, want %d", len(resZeros.Proposed()), len(preferences.Metrics))
	}
	// Negative Flesch-Kincaid grade (0.39*1 + 11.8*1 - 15.59 = -3.4) must be proposed without clamping!
	fk, _ := resZeros.Leaf("flesch_kincaid_grade")
	if v, ok := fk.Value.(float64); !ok || v >= 0 {
		t.Errorf("flesch_kincaid_grade = %#v, want negative finite float64", fk.Value)
	}
	for _, key := range []string{
		"mtld",
		"nominalization_density",
		"mean_t_unit_length",
		"clauses_per_t_unit",
		"requirement_action_density",
		"list_as_prose",
		"entity_layer_churn.mean_distinct_entities",
		"entity_layer_churn.transition_rate",
		"prose_comparison",
		"diagrammable_prose",
	} {
		leaf, _ := resZeros.Leaf(key)
		if v, ok := leaf.Value.(float64); !ok || v != 0.0 || math.Signbit(v) {
			t.Errorf("%s value = %#v, want +0.0", key, leaf.Value)
		}
		if leaf.Display != "0.0" {
			t.Errorf("%s display = %q, want %q", key, leaf.Display, "0.0")
		}
	}
}

func TestDeriveConflictPrecedenceAndAnchoredIntegerUnrepresentableMidpoint(t *testing.T) {
	// Conflict takes precedence over tie when E == L and L > H.
	rE := basicReport(15, 1.0)
	rL := basicReport(15, 2.0)
	rH := basicReport(10, 3.0)
	res, err := calibration.Derive([]calibration.Observation{
		{Report: rE, Rating: calibration.RatingTooEasy, FocusLeaves: []string{"mean_sentence_length", "mean_sentence_length"}},
		{Report: rL, Rating: calibration.RatingLikeReading, FocusLeaves: []string{"mean_sentence_length"}},
		{Report: rH, Rating: calibration.RatingHardToRead, FocusLeaves: []string{"mean_sentence_length"}},
	})
	if err != nil {
		t.Fatalf("Derive: %v", err)
	}
	msl, _ := res.Leaf("mean_sentence_length")
	if msl.State != calibration.StateContradictory || msl.Subreason != calibration.SubreasonConflict {
		t.Errorf("mean_sentence_length = (%q, %q), want (contradictory, conflict)", msl.State, msl.Subreason)
	}
	// Duplicate FocusLeaves in a single observation must not double-count.
	if msl.Counts != (calibration.BucketCounts{Like: 1, Hard: 1, Easy: 1}) {
		t.Errorf("mean_sentence_length counts = %+v, want {1 1 1}", msl.Counts)
	}

	// Anchored integer leaf where med(L)=10.5 rounds to 11 == med(H)=11 -> unrepresentable_midpoint.
	resInt, err := calibration.Derive([]calibration.Observation{
		{Report: basicReport(10, 1.0), Rating: calibration.RatingLikeReading, FocusLeaves: []string{"max_sentence_length"}},
		{Report: basicReport(11, 1.0), Rating: calibration.RatingLikeReading, FocusLeaves: []string{"max_sentence_length"}},
		{Report: basicReport(11, 1.0), Rating: calibration.RatingHardToRead, FocusLeaves: []string{"max_sentence_length"}},
	})
	if err != nil {
		t.Fatalf("Derive anchored integer midpoint: %v", err)
	}
	maxSent, _ := resInt.Leaf("max_sentence_length")
	if maxSent.State != calibration.StateContradictory || maxSent.Subreason != calibration.SubreasonUnrepresentableMidpoint {
		t.Errorf("max_sentence_length = (%q, %q), want (contradictory, unrepresentable_midpoint)", maxSent.State, maxSent.Subreason)
	}

	// MTLD conflict (med(H) < med(L)) is withheld with conflict subreason.
	rML := basicReport(14, 1.0)
	rML.MTLD = cogload.MTLD{Status: cogload.MTLDOK, Value: 70.0, EligibleWords: 120}
	rMH := basicReport(20, 2.0)
	rMH.MTLD = cogload.MTLD{Status: cogload.MTLDOK, Value: 50.0, EligibleWords: 120}
	resMTLD, err := calibration.Derive([]calibration.Observation{
		{Report: rML, Rating: calibration.RatingLikeReading, FocusLeaves: []string{"mtld"}},
		{Report: rMH, Rating: calibration.RatingHardToRead, FocusLeaves: []string{"mtld"}},
	})
	if err != nil {
		t.Fatalf("Derive mtld conflict: %v", err)
	}
	mtld, _ := resMTLD.Leaf("mtld")
	if mtld.State != calibration.StateContradictory || mtld.Subreason != calibration.SubreasonConflict {
		t.Errorf("mtld = (%q, %q), want (contradictory, conflict)", mtld.State, mtld.Subreason)
	}
}

func TestDeriveExactInt64PrecisionAboveFloat53(t *testing.T) {
	// 2^53 and 2^53 + 2 must bracket cleanly to exact int64(2^53 + 1),
	// whereas converting to float64 would lose precision and collapse to 2^53.
	if strconv.IntSize < 64 {
		t.Skip("requires 64-bit int")
	}
	base64 := int64(1) << 53
	base := int(base64)
	rE := cogload.Report{Blocks: []cogload.Block{{Line: 1, Kind: cogload.KindParagraph, Words: base}}}
	rH := cogload.Report{Blocks: []cogload.Block{{Line: 1, Kind: cogload.KindParagraph, Words: base + 2}}}

	res, err := calibration.Derive([]calibration.Observation{
		{Report: rE, Rating: calibration.RatingTooEasy, FocusLeaves: []string{"paragraph_length.max"}},
		{Report: rH, Rating: calibration.RatingHardToRead, FocusLeaves: []string{"paragraph_length.max"}},
	})
	if err != nil {
		t.Fatalf("Derive 2^53 bracket: %v", err)
	}
	pmax, _ := res.Leaf("paragraph_length.max")
	want := int64(base + 1)
	if pmax.State != calibration.StateProposed || pmax.Evidence != calibration.EvidenceBracketed {
		t.Fatalf("paragraph_length.max = (%q, %q, subreason=%q), want (proposed, bracketed)", pmax.State, pmax.Evidence, pmax.Subreason)
	}
	if got, ok := pmax.Value.(int64); !ok || got != want {
		t.Errorf("paragraph_length.max value = %#v, want int64(%d)", pmax.Value, want)
	}
	if pmax.Display != "9007199254740993" {
		t.Errorf("paragraph_length.max display = %q, want %q", pmax.Display, "9007199254740993")
	}

	// Adjacent large integers 2^53 and 2^53 + 1 round half-up to 2^53 + 1 == med(H) -> unrepresentable_midpoint.
	rHAdj := cogload.Report{Blocks: []cogload.Block{{Line: 1, Kind: cogload.KindParagraph, Words: base + 1}}}
	resAdj, err := calibration.Derive([]calibration.Observation{
		{Report: rE, Rating: calibration.RatingTooEasy, FocusLeaves: []string{"paragraph_length.max"}},
		{Report: rHAdj, Rating: calibration.RatingHardToRead, FocusLeaves: []string{"paragraph_length.max"}},
	})
	if err != nil {
		t.Fatalf("Derive 2^53 adjacent: %v", err)
	}
	if pmaxAdj, _ := resAdj.Leaf("paragraph_length.max"); pmaxAdj.State != calibration.StateContradictory || pmaxAdj.Subreason != calibration.SubreasonUnrepresentableMidpoint {
		t.Errorf("adjacent 2^53 paragraph_length.max = (%q, %q), want (contradictory, unrepresentable_midpoint)", pmaxAdj.State, pmaxAdj.Subreason)
	}
}

func TestDeriveMTLDTooEasyIgnoredBeforeValidation(t *testing.T) {
	// An ignored too_easy MTLD observation with NaN or negative value must not abort Derive.
	rEasyNaN := basicReport(10, 1.0)
	rEasyNaN.MTLD = cogload.MTLD{Status: cogload.MTLDOK, Value: math.NaN(), EligibleWords: 120}

	rEasyNeg := basicReport(11, 1.2)
	rEasyNeg.MTLD = cogload.MTLD{Status: cogload.MTLDOK, Value: -5.0, EligibleWords: 120}

	rLike := basicReport(16, 2.0)
	rLike.MTLD = cogload.MTLD{Status: cogload.MTLDOK, Value: 65.0, EligibleWords: 120}

	res, err := calibration.Derive([]calibration.Observation{
		{Report: rEasyNaN, Rating: calibration.RatingTooEasy, FocusLeaves: []string{"mtld"}},
		{Report: rEasyNeg, Rating: calibration.RatingTooEasy, FocusLeaves: []string{"mtld"}},
		{Report: rLike, Rating: calibration.RatingLikeReading, FocusLeaves: []string{"mtld"}},
	})
	if err != nil {
		t.Fatalf("Derive with too_easy NaN/negative MTLD: %v", err)
	}
	mtld, _ := res.Leaf("mtld")
	if mtld.State != calibration.StateProposed || mtld.Value != 65.0 || mtld.Evidence != calibration.EvidenceSingleAnchor {
		t.Errorf("mtld = (%q, %#v, %q), want (proposed, 65.0, single_anchor)", mtld.State, mtld.Value, mtld.Evidence)
	}
	if mtld.Counts != (calibration.BucketCounts{Like: 1, Hard: 0, Easy: 0}) {
		t.Errorf("mtld counts = %+v, want {Like:1 Hard:0 Easy:0}", mtld.Counts)
	}
}

func TestDeriveSubnormalMidpointSingleRounding(t *testing.T) {
	// For subnormals u = SmallestNonzeroFloat64, midpoint(u, 4*u) = (5*u)/2 = 2*u (nearest-even),
	// NOT 3*u (which a + (b-a)/2 double-rounds to and falsely ties against L = 3*u).
	u := math.SmallestNonzeroFloat64
	rE1 := basicReport(12, u)
	rE2 := basicReport(12, 4*u)
	rL := basicReport(14, 3*u)

	res, err := calibration.Derive([]calibration.Observation{
		{Report: rE1, Rating: calibration.RatingTooEasy, FocusLeaves: []string{"prose_comparison"}},
		{Report: rE2, Rating: calibration.RatingTooEasy, FocusLeaves: []string{"prose_comparison"}},
		{Report: rL, Rating: calibration.RatingLikeReading, FocusLeaves: []string{"prose_comparison"}},
	})
	if err != nil {
		t.Fatalf("Derive subnormal midpoint: %v", err)
	}
	pc, _ := res.Leaf("prose_comparison")
	if pc.State != calibration.StateProposed || pc.Value != 3*u {
		t.Errorf("subnormal prose_comparison = (%q, %#v, subreason=%q), want (proposed, %g)", pc.State, pc.Value, pc.Subreason, 3*u)
	}
}

func TestDeriveExactFloatMedianOrderingBelowOneULP(t *testing.T) {
	// like = [1.0] vs hard = [1.0, Nextafter(1.0, 2.0)]:
	// exact med(H) = 1.0 + 0.5 ULP > med(L) = 1.0, so 1.0 must be proposed rather than
	// spuriously tying after float64 rounding of med(H).
	rL := basicReport(14, 1.0)
	rH1 := basicReport(16, 1.0)
	rH2 := basicReport(16, math.Nextafter(1.0, 2.0))

	res, err := calibration.Derive([]calibration.Observation{
		{Report: rL, Rating: calibration.RatingLikeReading, FocusLeaves: []string{"prose_comparison"}},
		{Report: rH1, Rating: calibration.RatingHardToRead, FocusLeaves: []string{"prose_comparison"}},
		{Report: rH2, Rating: calibration.RatingHardToRead, FocusLeaves: []string{"prose_comparison"}},
	})
	if err != nil {
		t.Fatalf("Derive exact float median: %v", err)
	}
	pc, _ := res.Leaf("prose_comparison")
	if pc.State != calibration.StateProposed || pc.Evidence != calibration.EvidenceSingleAnchor {
		t.Fatalf("prose_comparison = (%q, %q, subreason=%q), want (proposed, single_anchor)", pc.State, pc.Evidence, pc.Subreason)
	}
	if got, ok := pc.Value.(float64); !ok || got != 1.0 {
		t.Errorf("prose_comparison value = %#v, want 1.0", pc.Value)
	}
}

func TestBuildUserPreferencesPatchEdgeCases(t *testing.T) {
	res, err := calibration.Derive([]calibration.Observation{
		{Report: basicReport(14, 1.5), Rating: calibration.RatingLikeReading, FocusLeaves: []string{"mean_sentence_length", "max_sentence_length"}},
	})
	if err != nil {
		t.Fatalf("Derive: %v", err)
	}

	// Nil existing and empty selection produces empty non-nil maps and no error.
	patch, merged, err := calibration.BuildUserPreferencesPatch(res, nil, nil)
	if err != nil {
		t.Fatalf("empty patch: %v", err)
	}
	if patch == nil || len(patch) != 0 || merged == nil || len(merged) != 0 {
		t.Errorf("empty patch = (%#v, %#v), want empty non-nil maps", patch, merged)
	}

	// Existing map is not mutated.
	existing := map[string]any{"mtld": 50.0}
	patch, merged, err = calibration.BuildUserPreferencesPatch(res, []string{"mean_sentence_length", "max_sentence_length"}, existing)
	if err != nil {
		t.Fatalf("patch: %v", err)
	}
	if len(existing) != 1 {
		t.Errorf("existing map mutated: %#v", existing)
	}
	if patch["max_sentence_length"] != int64(14) || merged["mtld"] != 50.0 || merged["mean_sentence_length"] != 14.0 {
		t.Errorf("unexpected patch=%#v merged=%#v", patch, merged)
	}

	// Unknown and duplicate selected keys fail.
	if _, _, err := calibration.BuildUserPreferencesPatch(res, []string{"bogus"}, existing); err == nil {
		t.Error("expected unknown key to fail")
	}
	if _, _, err := calibration.BuildUserPreferencesPatch(res, []string{"mean_sentence_length", "mean_sentence_length"}, existing); err == nil {
		t.Error("expected duplicate key to fail")
	}
}
