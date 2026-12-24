package calibration_test

import (
	"bytes"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/AvogadroSG1/sesame-street-reader/internal/calibration"
	"github.com/AvogadroSG1/sesame-street-reader/internal/cogload"
	"github.com/AvogadroSG1/sesame-street-reader/internal/preferences"
)

func makeWords(n int) []cogload.Word {
	words := make([]cogload.Word, n)
	for i := range words {
		words[i] = cogload.Word{Text: "word", Kind: cogload.WordKindWord}
	}
	return words
}

// buildReport constructs a deterministic cogload.Report with controlled metrics
// and structural denominators so every derivation invariant can be verified
// directly against real cogload.Report fields.
func buildReport(
	sentenceLengths []int,
	blockWords []int,
	syllables int,
	mtld cogload.MTLD,
	nomDensity float64,
	proseComp float64,
	meanTUnit cogload.MeanTUnitLength,
	clauses cogload.ClausesPerTUnit,
	reqAction cogload.RequirementActionDensity,
	listAsProse cogload.ListAsProse,
	entityChurn cogload.EntityLayerChurn,
	diagrammable cogload.DiagrammableProseDensity,
) cogload.Report {
	totalWords := 0
	sentences := make([]cogload.Sentence, len(sentenceLengths))
	for i, n := range sentenceLengths {
		totalWords += n
		sentences[i] = cogload.Sentence{
			Line:  i + 1,
			Words: makeWords(n),
		}
	}
	blocks := make([]cogload.Block, len(blockWords))
	for i, bw := range blockWords {
		blocks[i] = cogload.Block{
			Line:  i + 1,
			Kind:  cogload.KindParagraph,
			Words: bw,
		}
	}
	if len(blocks) > 0 && len(sentences) > 0 {
		blocks[0].Sentences = sentences
	} else if len(sentences) > 0 {
		blocks = []cogload.Block{{Line: 1, Kind: cogload.KindParagraph, Words: totalWords, Sentences: sentences}}
	}

	return cogload.Report{
		Words:                    totalWords,
		Sentences:                len(sentences),
		ProseWords:               totalWords,
		Syllables:                syllables,
		Blocks:                   blocks,
		MTLD:                     mtld,
		NominalizationDensity:    cogload.NominalizationDensity{Value: nomDensity},
		ProseComparison:          cogload.ProseComparisonDensity{Value: proseComp},
		MeanTUnitLength:          meanTUnit,
		ClausesPerTUnit:          clauses,
		RequirementActionDensity: reqAction,
		ListAsProse:              listAsProse,
		EntityLayerChurn:         entityChurn,
		DiagrammableProse:        diagrammable,
	}
}

func basicReport(mslWords int, proseComp float64) cogload.Report {
	return buildReport(
		[]int{mslWords},
		[]int{mslWords},
		mslWords,
		cogload.MTLD{Status: cogload.MTLDOK, Value: 50, EligibleWords: 120},
		2.0,
		proseComp,
		cogload.MeanTUnitLength{Available: true, Value: float64(mslWords), TUnits: 1},
		cogload.ClausesPerTUnit{Available: true, Value: 1.5, TUnits: 1},
		cogload.RequirementActionDensity{Available: true, Value: 1.0},
		cogload.ListAsProse{Available: true, Value: 10.0},
		cogload.EntityLayerChurn{Available: true, MeanDistinctEntities: 2.0, TransitionStatus: cogload.ChurnOK, TransitionRate: 0.25},
		cogload.DiagrammableProseDensity{Available: true, Value: 1.5},
	)
}

func TestDeriveGlossaryDefinitionsMatchApprovedSpec(t *testing.T) {
	paths := []string{
		filepath.Join("..", "..", "CONTEXT.md"),
		filepath.Join("..", "..", "skills", "cognitive-load-writer", "references", "glossary.md"),
		filepath.Join("..", "..", ".agents", "skills", "cognitive-load-writer", "references", "glossary.md"),
	}
	wantTerms := map[string]string{
		"### Calibration Session":  "A bounded, interactive onboarding or tuning flow that accepts either user-provided Documents or Curated Samples, previews proposed Target Values derived from the resulting Calibration Evidence, and offers an explicit save to User Preferences.",
		"### Calibration Evidence": "Available Cognitive Load Reading and Writing Metric measurements paired with a reader's stated fit for the current Reading Load Posture. Calibration Evidence informs proposed Target Values and is not persisted as universal quality bands.",
		"### Curated Sample":       "A compact, bundled Markdown excerpt crafted to highlight specific Cognitive Load Reading and Writing Metric characteristics so a reader can calibrate Target Values without supplying their own Documents or relying on prescribed Target Values.",
	}

	var canon []byte
	for i, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatalf("read %s: %v", p, err)
		}
		if i == 0 {
			canon = data
		} else if !bytes.Equal(canon, data) {
			t.Errorf("%s differs from CONTEXT.md", p)
		}
		text := string(data)
		for heading, def := range wantTerms {
			if !strings.Contains(text, heading) {
				t.Errorf("%s missing heading %q", p, heading)
			}
			if !strings.Contains(text, def) {
				t.Errorf("%s missing approved definition for %s", p, heading)
			}
		}
	}
}

func TestDeriveTieAndConflictWithheld(t *testing.T) {
	// Leaf A (mean_sentence_length): med(L) == 15, med(H) == 15 -> tie.
	// Leaf B (nominalization_density): med(L) == 6.0, med(H) == 3.0 -> conflict.
	rL := basicReport(15, 1.0)
	rL.NominalizationDensity.Value = 6.0

	rH := basicReport(15, 2.0)
	rH.NominalizationDensity.Value = 3.0

	res, err := calibration.Derive([]calibration.Observation{
		{Report: rL, Rating: calibration.RatingLikeReading},
		{Report: rH, Rating: calibration.RatingHardToRead},
	})
	if err != nil {
		t.Fatalf("Derive: %v", err)
	}
	if len(res.Leaves) != len(preferences.Metrics) {
		t.Fatalf("got %d leaves, want %d", len(res.Leaves), len(preferences.Metrics))
	}

	leafA, ok := res.Leaf("mean_sentence_length")
	if !ok {
		t.Fatal("missing mean_sentence_length")
	}
	if leafA.State != calibration.StateContradictory || leafA.Subreason != calibration.SubreasonTie {
		t.Errorf("mean_sentence_length = (%q, %q), want (%q, %q)", leafA.State, leafA.Subreason, calibration.StateContradictory, calibration.SubreasonTie)
	}

	leafB, ok := res.Leaf("nominalization_density")
	if !ok {
		t.Fatal("missing nominalization_density")
	}
	if leafB.State != calibration.StateContradictory || leafB.Subreason != calibration.SubreasonConflict {
		t.Errorf("nominalization_density = (%q, %q), want (%q, %q)", leafB.State, leafB.Subreason, calibration.StateContradictory, calibration.SubreasonConflict)
	}

	// Also verify E vs L tie/conflict and E vs H tie/conflict.
	rE := basicReport(20, 5.0)
	rE.NominalizationDensity.Value = 6.0
	resEL, err := calibration.Derive([]calibration.Observation{
		{Report: rE, Rating: calibration.RatingTooEasy},
		{Report: rL, Rating: calibration.RatingLikeReading},
	})
	if err != nil {
		t.Fatalf("Derive E/L: %v", err)
	}
	if got, _ := resEL.Leaf("mean_sentence_length"); got.State != calibration.StateContradictory || got.Subreason != calibration.SubreasonConflict {
		t.Errorf("E=20 > L=15 mean_sentence_length = (%q, %q), want conflict", got.State, got.Subreason)
	}
	if got, _ := resEL.Leaf("nominalization_density"); got.State != calibration.StateContradictory || got.Subreason != calibration.SubreasonTie {
		t.Errorf("E=6 == L=6 nominalization_density = (%q, %q), want tie", got.State, got.Subreason)
	}
}

func TestDeriveUnrepresentableMidpoints(t *testing.T) {
	// No like_reading observations:
	// max_sentence_length: E = 10, H = 11 -> 10.5 rounds to 11 == H -> unrepresentable_midpoint.
	// prose_comparison: E = 1.0, H = math.Nextafter(1.0, 2.0) -> midpoint equals endpoint -> unrepresentable_midpoint.
	rE := basicReport(10, 1.0)
	rH := basicReport(11, math.Nextafter(1.0, 2.0))

	res, err := calibration.Derive([]calibration.Observation{
		{Report: rE, Rating: calibration.RatingTooEasy},
		{Report: rH, Rating: calibration.RatingHardToRead},
	})
	if err != nil {
		t.Fatalf("Derive: %v", err)
	}

	maxSent, _ := res.Leaf("max_sentence_length")
	if maxSent.State != calibration.StateContradictory || maxSent.Subreason != calibration.SubreasonUnrepresentableMidpoint {
		t.Errorf("max_sentence_length = (%q, %q), want (contradictory, unrepresentable_midpoint)", maxSent.State, maxSent.Subreason)
	}

	proseComp, _ := res.Leaf("prose_comparison")
	if proseComp.State != calibration.StateContradictory || proseComp.Subreason != calibration.SubreasonUnrepresentableMidpoint {
		t.Errorf("prose_comparison = (%q, %q), want (contradictory, unrepresentable_midpoint)", proseComp.State, proseComp.Subreason)
	}
}

func TestDeriveAsymmetricMTLD(t *testing.T) {
	rE := basicReport(10, 1.0)
	rE.MTLD = cogload.MTLD{Status: cogload.MTLDOK, Value: 75.0, EligibleWords: 120}

	rH := basicReport(25, 3.0)
	rH.MTLD = cogload.MTLD{Status: cogload.MTLDOK, Value: 90.0, EligibleWords: 120}

	// E + H with zero L -> insufficient_evidence (E never forms a bracket for mtld).
	res1, err := calibration.Derive([]calibration.Observation{
		{Report: rE, Rating: calibration.RatingTooEasy},
		{Report: rH, Rating: calibration.RatingHardToRead},
	})
	if err != nil {
		t.Fatalf("Derive without L: %v", err)
	}
	mtld1, _ := res1.Leaf("mtld")
	if mtld1.State != calibration.StateInsufficientEvidence {
		t.Errorf("mtld without L = %q, want %q", mtld1.State, calibration.StateInsufficientEvidence)
	}

	// Add L with mtld = 60.0 < med(H)=90.0, even though med(E)=75.0 > med(L)=60.0 -> proposed 60.0 single_anchor!
	rL := basicReport(16, 2.0)
	rL.MTLD = cogload.MTLD{Status: cogload.MTLDOK, Value: 60.0, EligibleWords: 120}

	res2, err := calibration.Derive([]calibration.Observation{
		{Report: rE, Rating: calibration.RatingTooEasy},
		{Report: rL, Rating: calibration.RatingLikeReading},
		{Report: rH, Rating: calibration.RatingHardToRead},
	})
	if err != nil {
		t.Fatalf("Derive with L: %v", err)
	}
	mtld2, _ := res2.Leaf("mtld")
	if mtld2.State != calibration.StateProposed || mtld2.Evidence != calibration.EvidenceSingleAnchor {
		t.Fatalf("mtld with L = (%q, %q), want (proposed, single_anchor)", mtld2.State, mtld2.Evidence)
	}
	if got, ok := mtld2.Value.(float64); !ok || got != 60.0 {
		t.Errorf("mtld value = %#v, want 60.0", mtld2.Value)
	}

	// If med(H) <= med(L), mtld is withheld as tie/conflict.
	rHTie := basicReport(25, 3.0)
	rHTie.MTLD = cogload.MTLD{Status: cogload.MTLDOK, Value: 60.0, EligibleWords: 120}
	resTie, err := calibration.Derive([]calibration.Observation{
		{Report: rL, Rating: calibration.RatingLikeReading},
		{Report: rHTie, Rating: calibration.RatingHardToRead},
	})
	if err != nil {
		t.Fatalf("Derive mtld tie: %v", err)
	}
	if got, _ := resTie.Leaf("mtld"); got.State != calibration.StateContradictory || got.Subreason != calibration.SubreasonTie {
		t.Errorf("mtld tie = (%q, %q), want (contradictory, tie)", got.State, got.Subreason)
	}

	// Unusable mtld (too_short / undefined / <100 eligible words) excluded.
	rShort := basicReport(16, 2.0)
	rShort.MTLD = cogload.MTLD{Status: cogload.MTLDTooShort, Value: 42.0, EligibleWords: 80}
	resShort, err := calibration.Derive([]calibration.Observation{
		{Report: rShort, Rating: calibration.RatingLikeReading},
	})
	if err != nil {
		t.Fatalf("Derive mtld short: %v", err)
	}
	if got, _ := resShort.Leaf("mtld"); got.State != calibration.StateInsufficientEvidence {
		t.Errorf("mtld short = %q, want insufficient_evidence", got.State)
	}
}

func TestDeriveGenuineZeroMissingModelsAndFocusLeaves(t *testing.T) {
	// Genuine -0.0 on prose_comparison with Words > 0 rated like_reading -> proposed 0.0 (not negative zero).
	rZero := basicReport(14, math.Copysign(0, -1))
	rZero.DiagrammableProse = cogload.DiagrammableProseDensity{Available: false, Reason: "gliner model not installed"}

	// Second observation has mean_t_unit_length unavailable, while rZero had it available -> NOT marked unavailable.
	rUnavail := basicReport(20, 2.5)
	rUnavail.MeanTUnitLength = cogload.MeanTUnitLength{Available: false, Reason: "spacy model not installed"}
	rUnavail.DiagrammableProse = cogload.DiagrammableProseDensity{Available: false, Reason: "gliner model not installed"}

	// Curated sample scoped strictly to prose_comparison rated hard_to_read,
	// with low incidental mean_sentence_length=5 that would otherwise invert mean_sentence_length!
	rCurated := basicReport(5, 4.0)

	// Skipped observation must contribute zero evidence.
	rSkipped := basicReport(14, 0.0)

	res, err := calibration.Derive([]calibration.Observation{
		{Report: rZero, Rating: calibration.RatingLikeReading},
		{Report: rUnavail, Rating: calibration.RatingHardToRead},
		{Report: rCurated, Rating: calibration.RatingHardToRead, FocusLeaves: []string{"prose_comparison"}},
		{Report: rSkipped, Rating: calibration.RatingSkip},
	})
	if err != nil {
		t.Fatalf("Derive: %v", err)
	}

	pc, _ := res.Leaf("prose_comparison")
	if pc.State != calibration.StateProposed {
		t.Fatalf("prose_comparison state = %q, want proposed (reason=%q)", pc.State, pc.Reason)
	}
	if v, ok := pc.Value.(float64); !ok || v != 0.0 || math.Signbit(v) {
		t.Errorf("prose_comparison value = %#v (signbit=%v), want +0.0", pc.Value, math.Signbit(v))
	}
	if pc.Display != "0.0" {
		t.Errorf("prose_comparison display = %q, want %q", pc.Display, "0.0")
	}
	// prose_comparison had 1 L (rZero) + 2 H (rUnavail + rCurated) = {Like: 1, Hard: 2, Easy: 0}.
	if pc.Counts != (calibration.BucketCounts{Like: 1, Hard: 2, Easy: 0}) {
		t.Errorf("prose_comparison counts = %+v, want {Like:1 Hard:2 Easy:0}", pc.Counts)
	}

	// mean_sentence_length must NOT be contaminated by rCurated (which had focus_leaves=["prose_comparison"] and msl=5).
	msl, _ := res.Leaf("mean_sentence_length")
	if msl.State != calibration.StateProposed {
		t.Fatalf("mean_sentence_length state = %q, want proposed (curated sample contaminated unrelated leaf?)", msl.State)
	}
	if msl.Counts != (calibration.BucketCounts{Like: 1, Hard: 1, Easy: 0}) {
		t.Errorf("mean_sentence_length counts = %+v, want {Like:1 Hard:1 Easy:0}", msl.Counts)
	}

	// mean_t_unit_length had 1 usable observation (rZero) and 1 unavailable observation (rUnavail) -> proposed, NOT unavailable.
	tunit, _ := res.Leaf("mean_t_unit_length")
	if tunit.State != calibration.StateProposed {
		t.Errorf("mean_t_unit_length state = %q, want proposed", tunit.State)
	}

	// diagrammable_prose had 0 usable observations and >= 1 unavailable -> unavailable with reason, never 0.
	diag, _ := res.Leaf("diagrammable_prose")
	if diag.State != calibration.StateUnavailable {
		t.Errorf("diagrammable_prose state = %q, want unavailable", diag.State)
	}
	if diag.Value != nil {
		t.Errorf("diagrammable_prose value = %#v, want nil (never 0)", diag.Value)
	}
	if !strings.Contains(diag.Reason, "gliner") {
		t.Errorf("diagrammable_prose reason = %q, want gliner reason", diag.Reason)
	}
}

func TestDeriveEligibilityFormattingValidationAndSetOnlyMerge(t *testing.T) {
	// 1. One-sided H-only -> insufficient_evidence (never invents offsets).
	rOnlyH := basicReport(30, 5.0)
	resOnlyH, err := calibration.Derive([]calibration.Observation{
		{Report: rOnlyH, Rating: calibration.RatingHardToRead},
	})
	if err != nil {
		t.Fatalf("Derive H-only: %v", err)
	}
	for _, leaf := range resOnlyH.Leaves {
		if leaf.State != calibration.StateInsufficientEvidence {
			t.Errorf("H-only %s = %q, want insufficient_evidence", leaf.Leaf, leaf.State)
		}
	}

	// 2. Bracketed integer midpoint 17.5 -> 18, small nonzero float 0.00125 unrounded,
	//    single_anchor vs anchored, exact counts, never "confirmed".
	rE := basicReport(15, 0.001)
	rH := basicReport(20, 0.0015)
	resBracket, err := calibration.Derive([]calibration.Observation{
		{Report: rE, Rating: calibration.RatingTooEasy, FocusLeaves: []string{"max_sentence_length", "prose_comparison"}},
		{Report: rH, Rating: calibration.RatingHardToRead, FocusLeaves: []string{"max_sentence_length", "prose_comparison"}},
		{Report: basicReport(14, 1.0), Rating: calibration.RatingLikeReading, FocusLeaves: []string{"mean_sentence_length"}},
		{Report: basicReport(12, 1.0), Rating: calibration.RatingLikeReading, FocusLeaves: []string{"paragraph_length.mean"}},
		{Report: basicReport(16, 1.0), Rating: calibration.RatingLikeReading, FocusLeaves: []string{"paragraph_length.mean"}},
	})
	if err != nil {
		t.Fatalf("Derive bracket/anchor: %v", err)
	}

	maxSent, _ := resBracket.Leaf("max_sentence_length")
	if maxSent.State != calibration.StateProposed || maxSent.Evidence != calibration.EvidenceBracketed {
		t.Fatalf("max_sentence_length = (%q, %q), want (proposed, bracketed)", maxSent.State, maxSent.Evidence)
	}
	if v, ok := maxSent.Value.(int64); !ok || v != 18 {
		t.Errorf("max_sentence_length value = %#v (%T), want int64(18)", maxSent.Value, maxSent.Value)
	}
	if maxSent.Display != "18" {
		t.Errorf("max_sentence_length display = %q, want %q", maxSent.Display, "18")
	}
	if maxSent.Counts != (calibration.BucketCounts{Like: 0, Hard: 1, Easy: 1}) {
		t.Errorf("max_sentence_length counts = %+v, want {0 1 1}", maxSent.Counts)
	}

	pc, _ := resBracket.Leaf("prose_comparison")
	if pc.State != calibration.StateProposed || pc.Evidence != calibration.EvidenceBracketed {
		t.Fatalf("prose_comparison = (%q, %q), want (proposed, bracketed)", pc.State, pc.Evidence)
	}
	if v, ok := pc.Value.(float64); !ok || v != 0.00125 {
		t.Errorf("prose_comparison value = %#v, want 0.00125", pc.Value)
	}
	if pc.Display != "0.00125" {
		t.Errorf("prose_comparison display = %q, want %q", pc.Display, "0.00125")
	}

	msl, _ := resBracket.Leaf("mean_sentence_length")
	if msl.Evidence != calibration.EvidenceSingleAnchor {
		t.Errorf("mean_sentence_length evidence = %q, want single_anchor", msl.Evidence)
	}

	pmean, _ := resBracket.Leaf("paragraph_length.mean")
	if pmean.Evidence != calibration.EvidenceAnchored {
		t.Errorf("paragraph_length.mean evidence = %q, want anchored", pmean.Evidence)
	}
	if v, ok := pmean.Value.(float64); !ok || v != 14.0 {
		t.Errorf("paragraph_length.mean value = %#v, want 14.0", pmean.Value)
	}
	for _, leaf := range resBracket.Leaves {
		if string(leaf.Evidence) == "confirmed" {
			t.Errorf("leaf %s emitted forbidden 'confirmed' label", leaf.Leaf)
		}
	}

	// 3. Nearest-int64 ties upward and overflow rejection.
	for _, tc := range []struct {
		in   float64
		want int64
	}{
		{0.0, 0},
		{math.Nextafter(0.5, 0), 0},
		{0.5, 1},
		{10.5, 11},
		{17.5, 18},
	} {
		got, err := calibration.NormalizeInt64Target(tc.in)
		if err != nil || got != tc.want {
			t.Errorf("NormalizeInt64Target(%v) = (%d, %v), want (%d, nil)", tc.in, got, err, tc.want)
		}
	}
	for _, bad := range []float64{-0.1, math.NaN(), math.Inf(1), math.Ldexp(1, 63), 1e20} {
		if got, err := calibration.NormalizeInt64Target(bad); err == nil {
			t.Errorf("NormalizeInt64Target(%v) = %d, want error", bad, got)
		}
	}

	// 4. Out-of-schema values are rejected rather than clamped.
	rOutOfSchema := basicReport(14, 1.0)
	rOutOfSchema.NominalizationDensity.Value = 105.0 // schema max is 100
	if _, err := calibration.Derive([]calibration.Observation{
		{Report: rOutOfSchema, Rating: calibration.RatingLikeReading, FocusLeaves: []string{"nominalization_density"}},
	}); err == nil {
		t.Error("expected out-of-schema nominalization_density=105.0 to be rejected, not clamped")
	}

	rNegComp := basicReport(14, -0.5) // schema min is 0
	if _, err := calibration.Derive([]calibration.Observation{
		{Report: rNegComp, Rating: calibration.RatingLikeReading, FocusLeaves: []string{"prose_comparison"}},
	}); err == nil {
		t.Error("expected out-of-schema prose_comparison=-0.5 to be rejected, not clamped")
	}

	// 5. Set-only merge patch preserves untouched, omitted, and deselected leaves.
	existing := map[string]any{
		"nominalization_density": 4.5,
		"mtld":                   42.0,
		"mean_sentence_length":   18.0, // deselected in this patch, must be preserved
	}
	patch, merged, err := calibration.BuildUserPreferencesPatch(
		resBracket,
		[]string{"prose_comparison", "max_sentence_length"},
		existing,
	)
	if err != nil {
		t.Fatalf("BuildUserPreferencesPatch: %v", err)
	}
	if len(patch) != 2 || patch["prose_comparison"] != 0.00125 || patch["max_sentence_length"] != int64(18) {
		t.Errorf("patch = %#v, want prose_comparison=0.00125 and max_sentence_length=int64(18)", patch)
	}
	if merged["nominalization_density"] != 4.5 || merged["mtld"] != 42.0 || merged["mean_sentence_length"] != 18.0 {
		t.Errorf("merged lost untouched/deselected leaves: %#v", merged)
	}
	if merged["prose_comparison"] != 0.00125 || merged["max_sentence_length"] != int64(18) {
		t.Errorf("merged missing applied leaves: %#v", merged)
	}
	if _, err := preferences.NewEdit(patch, nil); err != nil {
		t.Errorf("patch failed preferences.NewEdit: %v", err)
	}
	// Selecting an omitted leaf must fail.
	if _, _, err := calibration.BuildUserPreferencesPatch(resBracket, []string{"mtld"}, existing); err == nil {
		t.Error("expected selecting omitted leaf mtld to fail")
	}
}
