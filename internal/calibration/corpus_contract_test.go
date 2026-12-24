package calibration_test

import (
	"context"
	"errors"
	"go.yaml.in/yaml/v3"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/AvogadroSG1/sesame-street-reader/internal/calibration"
	"github.com/AvogadroSG1/sesame-street-reader/internal/cogload"
	"github.com/AvogadroSG1/sesame-street-reader/internal/hostenv"
	"github.com/AvogadroSG1/sesame-street-reader/internal/measure"
	"github.com/AvogadroSG1/sesame-street-reader/internal/preferences"
	"github.com/AvogadroSG1/sesame-street-reader/internal/sidecar"
	"github.com/AvogadroSG1/sesame-street-reader/internal/syntaxsidecar"
)

func isolatedMeasureEnv(t *testing.T, extra map[string]string) hostenv.Env {
	t.Helper()
	root := t.TempDir()
	vars := map[string]string{
		"HOME":            root,
		"USERPROFILE":     root,
		"XDG_CONFIG_HOME": filepath.Join(root, "config"),
		"XDG_DATA_HOME":   filepath.Join(root, "data"),
		"XDG_CACHE_HOME":  filepath.Join(root, "cache"),
		"AppData":         filepath.Join(root, "appdata"),
		"LocalAppData":    filepath.Join(root, "localappdata"),
	}
	for k, v := range extra {
		vars[k] = v
	}
	return hostenv.New(root, vars)
}

func pureGoMeasureOpts(t *testing.T) measure.Options {
	t.Helper()
	return measure.Options{
		Env: isolatedMeasureEnv(t, map[string]string{"SESAME_SIDECAR_PYTHON": ""}),
		Connect: func(context.Context, sidecar.Config) (syntaxsidecar.Client, error) {
			return nil, errors.New("sidecar disabled for pure-Go contract test")
		},
	}
}

func TestCuratedCorpusManifestSizingNeutralityAndQueue(t *testing.T) {
	samples := calibration.CuratedSamples()
	if len(samples) != 8 {
		t.Fatalf("CuratedSamples() len = %d, want 8", len(samples))
	}

	wantOrder := []string{"S1", "S2", "S3", "S4", "S5", "S6", "S7", "S8"}
	allLeaves := make([]string, len(preferences.Metrics))
	for i, m := range preferences.Metrics {
		allLeaves[i] = m.Key
	}
	wantFocus := map[string][]string{
		"S1": {
			"mean_sentence_length", "flesch_kincaid_grade", "max_sentence_length",
			"paragraph_length.mean", "paragraph_length.max",
			"mean_t_unit_length", "clauses_per_t_unit",
			"nominalization_density", "mtld", "requirement_action_density",
		},
		"S2": allLeaves,
		"S3": {
			"mean_sentence_length", "flesch_kincaid_grade", "max_sentence_length",
			"paragraph_length.mean", "paragraph_length.max",
			"mean_t_unit_length", "clauses_per_t_unit",
		},
		"S4": {"nominalization_density", "mtld"},
		"S5": {"prose_comparison"},
		"S6": {"requirement_action_density", "list_as_prose"},
		"S7": {"entity_layer_churn.mean_distinct_entities", "entity_layer_churn.transition_rate"},
		"S8": {"diagrammable_prose"},
	}

	forbiddenJargon := []string{
		"microsoft", "stack internal", "sesame-street-reader", "avogadrosg1",
	}

	for i, s := range samples {
		if s.ID != wantOrder[i] {
			t.Errorf("sample[%d].ID = %q, want %q", i, s.ID, wantOrder[i])
		}
		if strings.TrimSpace(s.Title) == "" || strings.TrimSpace(s.Genre) == "" {
			t.Errorf("%s missing neutral title or genre: %+v", s.ID, s)
		}
		if len(s.Markdown) == 0 || len(s.Markdown) > 1200 {
			t.Errorf("%s raw markdown size = %d bytes, want 1..1200", s.ID, len(s.Markdown))
		}
		if !sameKeySet(s.FocusLeaves, wantFocus[s.ID]) {
			t.Errorf("%s FocusLeaves = %v, want set %v", s.ID, s.FocusLeaves, wantFocus[s.ID])
		}
		for _, leaf := range s.FocusLeaves {
			if _, ok := preferences.Lookup(leaf); !ok {
				t.Errorf("%s declares non-canonical focus leaf %q", s.ID, leaf)
			}
		}

		if err := calibration.ValidateMetadataNeutrality(s.Title, s.Genre); err != nil {
			t.Errorf("%s metadata (%q / %q) failed neutrality check: %v", s.ID, s.Title, s.Genre, err)
		}
		bodyLower := strings.ToLower(s.Markdown)
		for _, jargon := range forbiddenJargon {
			if strings.Contains(bodyLower, jargon) {
				t.Errorf("%s markdown contains repo-internal jargon %q", s.ID, jargon)
			}
		}
		if got, ok := calibration.CuratedSampleByID(s.ID); !ok || got.Markdown != s.Markdown {
			t.Errorf("CuratedSampleByID(%q) mismatch", s.ID)
		}
	}

	// Tier-filtered progressive queue ordering and coverable leaf counts.
	for _, tc := range []struct {
		tier       calibration.RuntimeTier
		wantIDs    []string
		wantLeaves int
	}{
		{calibration.TierPureGo, []string{"S1", "S2", "S3", "S4", "S5"}, 8},
		{calibration.TierSpacy, []string{"S1", "S2", "S3", "S4", "S5", "S6"}, 12},
		{calibration.TierSpacyGliner, []string{"S1", "S2", "S3", "S4", "S5", "S6", "S7", "S8"}, 15},
	} {
		queue, err := calibration.QueueForTier(tc.tier)
		if err != nil {
			t.Fatalf("QueueForTier(%q): %v", tc.tier, err)
		}
		gotIDs := make([]string, len(queue))
		for i, s := range queue {
			gotIDs[i] = s.ID
		}
		if !reflect.DeepEqual(gotIDs, tc.wantIDs) {
			t.Errorf("QueueForTier(%q) = %v, want %v", tc.tier, gotIDs, tc.wantIDs)
		}
		leaves, err := calibration.CoverableLeavesForTier(tc.tier)
		if err != nil {
			t.Fatalf("CoverableLeavesForTier(%q): %v", tc.tier, err)
		}
		if len(leaves) != tc.wantLeaves {
			t.Errorf("CoverableLeavesForTier(%q) len = %d, want %d", tc.tier, len(leaves), tc.wantLeaves)
		}
	}
	if _, err := calibration.QueueForTier("unknown_tier"); err == nil {
		t.Error("QueueForTier(unknown) should fail")
	}
}

func TestCuratedCorpusMetadataNeutralityContextualFraming(t *testing.T) {
	// Neutral technical titles containing words like "limits", "target", "threshold", or "baseline"
	// MUST be accepted (no context-free word blacklist).
	for _, tc := range []struct {
		title string
		genre string
	}{
		{"API Rate Limits", "Platform engineering note"},
		{"Build Target Selection", "CI pipeline specification"},
		{"Alert Threshold Configuration", "Observability runbook"},
		{"Performance Baseline Capture", "Load testing procedure"},
		{"Deployment Target Routing", "Release engineering guide"},
	} {
		if err := calibration.ValidateMetadataNeutrality(tc.title, tc.genre); err != nil {
			t.Errorf("neutral technical metadata (%q / %q) rejected: %v", tc.title, tc.genre, err)
		}
	}

	// Evaluative or prescriptive reading/calibration framing MUST be rejected.
	for _, tc := range []struct {
		title string
		genre string
	}{
		{"Ideal Reading Target Guide", "Technical guide"},
		{"Recommended Prose Threshold", "Engineering memo"},
		{"High Reading Difficulty Specification", "Architecture note"},
		{"Easy to Read Gateway Rollout", "Platform note"},
		{"Good API Documentation", "Reference guide"},
		{"Bad Wall of Text Example", "Technical spec"},
		{"Grade Level 8 Rollout Guide", "Engineering note"},
		{"Calibration Hotspot: Service Comparison", "Technical note"},
		{"Gateway Rollout (MSL 14.2)", "Platform note"},
	} {
		if err := calibration.ValidateMetadataNeutrality(tc.title, tc.genre); err == nil {
			t.Errorf("evaluative/prescriptive metadata (%q / %q) unexpectedly accepted", tc.title, tc.genre)
		}
	}
}

func TestCuratedCorpusPureGoLiveContrasts(t *testing.T) {
	ctx := context.Background()
	opts := pureGoMeasureOpts(t)

	reports := make(map[string]cogload.Report, 8)
	samples := make(map[string]calibration.CuratedSample, 8)
	for _, s := range calibration.CuratedSamples() {
		r, err := calibration.MeasureLive(ctx, opts, s.Markdown)
		if err != nil {
			t.Fatalf("MeasureLive(%s): %v", s.ID, err)
		}
		if r.Words < 120 || r.Words > 160 {
			t.Errorf("%s measured Words = %d, want 120..160", s.ID, r.Words)
		}
		if tier := calibration.DetectRuntimeTier(r); tier != calibration.TierPureGo {
			t.Errorf("%s DetectRuntimeTier = %q, want pure_go", s.ID, tier)
		}
		reports[s.ID] = r
		samples[s.ID] = s
	}

	// Required Pure-Go usability checks.
	for _, id := range []string{"S1", "S2", "S4"} {
		r := reports[id]
		if r.MTLD.Status != cogload.MTLDOK || r.MTLD.EligibleWords < 100 {
			t.Errorf("%s MTLD = (%q, eligible=%d), want (ok, >=100)", id, r.MTLD.Status, r.MTLD.EligibleWords)
		}
	}
	if !reports["S1"].HasFleschKincaidGrade() || reports["S1"].FleschKincaidGrade() >= 9.45 {
		t.Errorf("S1 FleschKincaidGrade = %.3f (has=%v), want < 9.45", reports["S1"].FleschKincaidGrade(), reports["S1"].HasFleschKincaidGrade())
	}

	// Strict Pure-Go 3-level contrasts: S1 < S2 < S3 on the 5 Pure-Go core weight leaves.
	assertThreeLevel(t, "mean_sentence_length", reports["S1"].MeanSentenceLength(), reports["S2"].MeanSentenceLength(), reports["S3"].MeanSentenceLength())
	assertThreeLevel(t, "flesch_kincaid_grade", reports["S1"].FleschKincaidGrade(), reports["S2"].FleschKincaidGrade(), reports["S3"].FleschKincaidGrade())
	assertThreeLevel(t, "max_sentence_length", float64(reports["S1"].LongestSentence().Words), float64(reports["S2"].LongestSentence().Words), float64(reports["S3"].LongestSentence().Words))
	assertThreeLevel(t, "paragraph_length.mean", reports["S1"].ParagraphLength().Mean, reports["S2"].ParagraphLength().Mean, reports["S3"].ParagraphLength().Mean)
	assertThreeLevel(t, "paragraph_length.max", float64(reports["S1"].ParagraphLength().Max.Words), float64(reports["S2"].ParagraphLength().Max.Words), float64(reports["S3"].ParagraphLength().Max.Words))

	// S1 < S2 < S4 on nominalization_density and mtld.
	assertThreeLevel(t, "nominalization_density", reports["S1"].NominalizationDensity.Value, reports["S2"].NominalizationDensity.Value, reports["S4"].NominalizationDensity.Value)
	assertThreeLevel(t, "mtld", reports["S1"].MTLD.Value, reports["S2"].MTLD.Value, reports["S4"].MTLD.Value)

	// S2 < S5 on prose_comparison.
	assertTwoLevel(t, "prose_comparison", reports["S2"].ProseComparison.Value, reports["S5"].ProseComparison.Value)

	// Feeding Pure-Go queue ratings into Slice 1 derivation engine proposes all 8 Pure-Go leaves
	// and marks all 7 Sidecar leaves unavailable (never 0).
	obs := []calibration.Observation{
		{Report: reports["S1"], Rating: calibration.RatingTooEasy, FocusLeaves: samples["S1"].FocusLeaves},
		{Report: reports["S2"], Rating: calibration.RatingLikeReading, FocusLeaves: samples["S2"].FocusLeaves},
		{Report: reports["S3"], Rating: calibration.RatingHardToRead, FocusLeaves: samples["S3"].FocusLeaves},
		{Report: reports["S4"], Rating: calibration.RatingHardToRead, FocusLeaves: samples["S4"].FocusLeaves},
		{Report: reports["S5"], Rating: calibration.RatingHardToRead, FocusLeaves: samples["S5"].FocusLeaves},
	}
	res, err := calibration.Derive(obs)
	if err != nil {
		t.Fatalf("Derive(pure_go): %v", err)
	}
	if len(res.Proposed()) != 8 {
		t.Errorf("Pure-Go proposed count = %d, want 8 (leaves=%+v)", len(res.Proposed()), res.Leaves)
	}
	unavail := 0
	for _, leaf := range res.Omitted() {
		if leaf.State != calibration.StateUnavailable || leaf.Value != nil {
			t.Errorf("omitted Sidecar leaf %s = (%q, val=%v), want (unavailable, nil)", leaf.Leaf, leaf.State, leaf.Value)
		}
		unavail++
	}
	if unavail != 7 {
		t.Errorf("unavailable count = %d, want 7", unavail)
	}
}

func TestFirstWinPairSizingAndPureGoDeltas(t *testing.T) {
	pair := calibration.FirstWin()
	if strings.TrimSpace(pair.Title) == "" {
		t.Error("FirstWin missing neutral title")
	}
	if len(pair.Before) == 0 || len(pair.Before) > 600 {
		t.Errorf("FirstWin.Before = %d bytes, want 1..600", len(pair.Before))
	}
	if len(pair.After) == 0 || len(pair.After) > 600 {
		t.Errorf("FirstWin.After = %d bytes, want 1..600", len(pair.After))
	}
	if len(pair.EditsSummary) < 1 || len(pair.EditsSummary) > 2 {
		t.Errorf("FirstWin.EditsSummary len = %d, want 1..2", len(pair.EditsSummary))
	}

	// Strictly excluded from CuratedSamples queue.
	for _, s := range calibration.CuratedSamples() {
		if s.Markdown == pair.Before || s.Markdown == pair.After {
			t.Errorf("FirstWin excerpt duplicated inside Curated Sample %s", s.ID)
		}
	}

	ctx := context.Background()
	opts := pureGoMeasureOpts(t)
	before, err := calibration.MeasureLive(ctx, opts, pair.Before)
	if err != nil {
		t.Fatalf("MeasureLive(FirstWin.Before): %v", err)
	}
	after, err := calibration.MeasureLive(ctx, opts, pair.After)
	if err != nil {
		t.Fatalf("MeasureLive(FirstWin.After): %v", err)
	}
	if before.Words < 65 || before.Words > 85 {
		t.Errorf("FirstWin.Before Words = %d, want 65..85", before.Words)
	}
	if after.Words < 65 || after.Words > 85 {
		t.Errorf("FirstWin.After Words = %d, want 65..85", after.Words)
	}
	if !(after.MeanSentenceLength() < before.MeanSentenceLength()) {
		t.Errorf("FirstWin MeanSentenceLength did not decrease: before=%.2f after=%.2f", before.MeanSentenceLength(), after.MeanSentenceLength())
	}
	if after.LongestSentence().Words >= before.LongestSentence().Words {
		t.Errorf("FirstWin MaxSentenceLength did not decrease: before=%d after=%d", before.LongestSentence().Words, after.LongestSentence().Words)
	}
	if !(after.FleschKincaidGrade() < before.FleschKincaidGrade()) {
		t.Errorf("FirstWin FleschKincaidGrade did not decrease: before=%.2f after=%.2f", before.FleschKincaidGrade(), after.FleschKincaidGrade())
	}
	if before.MeanTUnitLength.Available || after.MeanTUnitLength.Available {
		t.Error("FirstWin unexpectedly started Sidecar models in Pure-Go test")
	}
}

const (
	pinnedSpacyModel     = "en_core_web_trf"
	pinnedGlinerModel    = "urchade/gliner_medium-v2.1"
	pinnedGlinerRevision = "40ec419335d09393f298636f471328b722c6da9e"
)

func TestCuratedCorpusCIWorkflowWired(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatalf("read ci.yml: %v", err)
	}
	var wf struct {
		On   map[string]any `yaml:"on"`
		Jobs map[string]struct {
			Steps []struct {
				Name string            `yaml:"name"`
				Env  map[string]string `yaml:"env"`
				Run  string            `yaml:"run"`
			} `yaml:"steps"`
		} `yaml:"jobs"`
	}
	if err := yaml.Unmarshal(raw, &wf); err != nil {
		t.Fatalf("parse ci.yml: %v", err)
	}
	if _, hasDispatch := wf.On["workflow_dispatch"]; !hasDispatch {
		t.Error("ci.yml must enable workflow_dispatch so Ubuntu and Windows CI can run on feature branches without opening a PR")
	}

	for _, tc := range []struct {
		job        string
		setupMatch string
		pythonPath string
	}{
		{"ci", "mise run setup", "sidecar/.venv/bin/python"},
		{"windows", "prefetch_gliner.py", `sidecar\.venv\Scripts\python.exe`},
	} {
		job, ok := wf.Jobs[tc.job]
		if !ok {
			t.Fatalf("ci.yml missing job %q", tc.job)
		}
		setupIdx := -1
		pinnedIdx := -1
		for i, step := range job.Steps {
			if setupIdx < 0 && strings.Contains(step.Run, tc.setupMatch) {
				setupIdx = i
			}
			if strings.Contains(step.Run, "-run '^TestCuratedCorpusPinnedModels$'") &&
				strings.Contains(step.Run, "./internal/calibration/...") &&
				!strings.Contains(step.Run, "-skip") {
				pinnedIdx = i
				if py := step.Env["SESAME_SIDECAR_PYTHON"]; !strings.Contains(py, tc.pythonPath) {
					t.Errorf("job %q pinned-model step SESAME_SIDECAR_PYTHON = %q, want substring %q", tc.job, py, tc.pythonPath)
				}
			}
		}
		if setupIdx < 0 {
			t.Errorf("job %q missing model setup step containing %q", tc.job, tc.setupMatch)
		}
		if pinnedIdx < 0 {
			t.Errorf("job %q missing positive dedicated TestCuratedCorpusPinnedModels step", tc.job)
		} else if setupIdx >= 0 && pinnedIdx <= setupIdx {
			t.Errorf("job %q pinned-model step (index %d) must run after setup step (index %d)", tc.job, pinnedIdx, setupIdx)
		}
	}

	// Verify prefetcher and Sidecar runtime agree with the fixture's active top-level model and revision pins.
	for _, rel := range []string{
		filepath.Join("..", "..", "sidecar", "prefetch_gliner.py"),
		filepath.Join("..", "..", "internal", "sidecar", "tunits.py"),
	} {
		src, err := os.ReadFile(rel)
		if err != nil {
			t.Fatalf("read %s: %v", rel, err)
		}
		var gotModel, gotRevision string
		var modelCount, revCount int
		for _, line := range strings.Split(string(src), "\n") {
			line = strings.TrimRight(line, "\r")
			if strings.HasPrefix(line, "GLINER_MODEL = ") {
				gotModel = strings.TrimSpace(strings.TrimPrefix(line, "GLINER_MODEL = "))
				modelCount++
			}
			if strings.HasPrefix(line, "GLINER_REVISION = ") {
				gotRevision = strings.TrimSpace(strings.TrimPrefix(line, "GLINER_REVISION = "))
				revCount++
			}
		}
		if modelCount != 1 || gotModel != `"`+pinnedGlinerModel+`"` {
			t.Errorf("%s active top-level GLINER_MODEL = (%d, %q), want (1, %q)", rel, modelCount, gotModel, `"`+pinnedGlinerModel+`"`)
		}
		if revCount != 1 || gotRevision != `"`+pinnedGlinerRevision+`"` {
			t.Errorf("%s active top-level GLINER_REVISION = (%d, %q), want (1, %q)", rel, revCount, gotRevision, `"`+pinnedGlinerRevision+`"`)
		}
	}
}

func TestCuratedCorpusPinnedModels(t *testing.T) {
	inCI := os.Getenv("CI") != ""
	py := strings.TrimSpace(os.Getenv("SESAME_SIDECAR_PYTHON"))
	if py == "" {
		if inCI {
			t.Fatal("CI requires SESAME_SIDECAR_PYTHON to point at the pinned Sidecar environment")
		}
		t.Skip("skipping pinned-model corpus test locally: SESAME_SIDECAR_PYTHON is unset")
	}
	if _, err := os.Stat(py); err != nil {
		if inCI {
			t.Fatalf("CI SESAME_SIDECAR_PYTHON %q is unusable: %v", py, err)
		}
		t.Skipf("skipping pinned-model corpus test locally: SESAME_SIDECAR_PYTHON %q unusable: %v", py, err)
	}

	extra := map[string]string{
		"SESAME_SIDECAR_PYTHON":    py,
		"SESAME_SIDECAR_NO_DAEMON": "1",
	}
	if cache := os.Getenv("SESAME_MODEL_CACHE"); cache != "" {
		extra["SESAME_MODEL_CACHE"] = cache
	} else {
		if hf := os.Getenv("HF_HOME"); hf != "" {
			extra["HF_HOME"] = hf
		} else if xdgCache := os.Getenv("XDG_CACHE_HOME"); xdgCache != "" {
			extra["HF_HOME"] = filepath.Join(xdgCache, "huggingface")
		} else if realHome, err := os.UserHomeDir(); err == nil && realHome != "" {
			extra["HF_HOME"] = filepath.Join(realHome, ".cache", "huggingface")
		}
		if hub := os.Getenv("HF_HUB_CACHE"); hub != "" {
			extra["HF_HUB_CACHE"] = hub
		}
		if hub := os.Getenv("HUGGINGFACE_HUB_CACHE"); hub != "" {
			extra["HUGGINGFACE_HUB_CACHE"] = hub
		}
	}

	reuse := syntaxsidecar.NewReuse(syntaxsidecar.ReuseOptions{})
	t.Cleanup(reuse.Close)
	opts := measure.Options{Env: isolatedMeasureEnv(t, extra), Reuse: reuse}
	ctx := context.Background()

	reports := make(map[string]cogload.Report, 8)
	samples := make(map[string]calibration.CuratedSample, 8)
	for _, s := range calibration.CuratedSamples() {
		r, err := calibration.MeasureLive(ctx, opts, s.Markdown)
		if err != nil {
			t.Fatalf("MeasureLive(%s): %v", s.ID, err)
		}
		if !r.SyntaxCapabilities.Spacy.Available || r.SyntaxCapabilities.Spacy.Model != pinnedSpacyModel {
			t.Fatalf("%s missing required pinned spaCy model %s: spacy=(avail=%v, model=%q, reason=%q)",
				s.ID, pinnedSpacyModel, r.SyntaxCapabilities.Spacy.Available, r.SyntaxCapabilities.Spacy.Model, r.SyntaxCapabilities.Spacy.Reason)
		}
		if !r.SyntaxCapabilities.Gliner.Available ||
			r.SyntaxCapabilities.Gliner.Model != pinnedGlinerModel ||
			r.SyntaxCapabilities.Gliner.Revision != pinnedGlinerRevision {
			t.Fatalf("%s missing required pinned GLiNER model %s@%s: gliner=(avail=%v, model=%q, rev=%q, reason=%q)",
				s.ID, pinnedGlinerModel, pinnedGlinerRevision,
				r.SyntaxCapabilities.Gliner.Available, r.SyntaxCapabilities.Gliner.Model, r.SyntaxCapabilities.Gliner.Revision, r.SyntaxCapabilities.Gliner.Reason)
		}
		reports[s.ID] = r
		samples[s.ID] = s
	}

	// Model-backed usability checks.
	for _, id := range []string{"S1", "S2", "S3", "S6"} {
		if reports[id].MeanTUnitLength.TUnits <= 0 || reports[id].ClausesPerTUnit.TUnits <= 0 {
			t.Errorf("%s TUnits = (%d, %d), want > 0", id, reports[id].MeanTUnitLength.TUnits, reports[id].ClausesPerTUnit.TUnits)
		}
	}
	for _, id := range []string{"S2", "S7"} {
		if reports[id].EntityLayerChurn.TransitionStatus != cogload.ChurnOK {
			t.Errorf("%s EntityLayerChurn.TransitionStatus = %q, want ok", id, reports[id].EntityLayerChurn.TransitionStatus)
		}
	}
	s8Diag := reports["S8"].DiagrammableProse
	if s8Diag.ControlFlowUnits <= 0 || s8Diag.StateTransitionUnits <= 0 || s8Diag.EntityInteractionUnits <= 0 {
		t.Errorf("S8 DiagrammableProse axes = (CF=%d, ST=%d, EI=%d), want all 3 axes > 0",
			s8Diag.ControlFlowUnits, s8Diag.StateTransitionUnits, s8Diag.EntityInteractionUnits)
	}

	// All 10 three-level strict contrasts.
	assertThreeLevel(t, "mean_sentence_length", reports["S1"].MeanSentenceLength(), reports["S2"].MeanSentenceLength(), reports["S3"].MeanSentenceLength())
	assertThreeLevel(t, "flesch_kincaid_grade", reports["S1"].FleschKincaidGrade(), reports["S2"].FleschKincaidGrade(), reports["S3"].FleschKincaidGrade())
	assertThreeLevel(t, "max_sentence_length", float64(reports["S1"].LongestSentence().Words), float64(reports["S2"].LongestSentence().Words), float64(reports["S3"].LongestSentence().Words))
	assertThreeLevel(t, "paragraph_length.mean", reports["S1"].ParagraphLength().Mean, reports["S2"].ParagraphLength().Mean, reports["S3"].ParagraphLength().Mean)
	assertThreeLevel(t, "paragraph_length.max", float64(reports["S1"].ParagraphLength().Max.Words), float64(reports["S2"].ParagraphLength().Max.Words), float64(reports["S3"].ParagraphLength().Max.Words))
	assertThreeLevel(t, "mean_t_unit_length", reports["S1"].MeanTUnitLength.Value, reports["S2"].MeanTUnitLength.Value, reports["S3"].MeanTUnitLength.Value)
	assertThreeLevel(t, "clauses_per_t_unit", reports["S1"].ClausesPerTUnit.Value, reports["S2"].ClausesPerTUnit.Value, reports["S3"].ClausesPerTUnit.Value)
	assertThreeLevel(t, "nominalization_density", reports["S1"].NominalizationDensity.Value, reports["S2"].NominalizationDensity.Value, reports["S4"].NominalizationDensity.Value)
	assertThreeLevel(t, "mtld", reports["S1"].MTLD.Value, reports["S2"].MTLD.Value, reports["S4"].MTLD.Value)
	assertThreeLevel(t, "requirement_action_density", reports["S1"].RequirementActionDensity.Value, reports["S2"].RequirementActionDensity.Value, reports["S6"].RequirementActionDensity.Value)

	// All 5 S2-anchored two-level strict contrasts.
	assertTwoLevel(t, "prose_comparison", reports["S2"].ProseComparison.Value, reports["S5"].ProseComparison.Value)
	assertTwoLevel(t, "list_as_prose", reports["S2"].ListAsProse.Value, reports["S6"].ListAsProse.Value)
	assertTwoLevel(t, "entity_layer_churn.mean_distinct_entities", reports["S2"].EntityLayerChurn.MeanDistinctEntities, reports["S7"].EntityLayerChurn.MeanDistinctEntities)
	assertTwoLevel(t, "entity_layer_churn.transition_rate", reports["S2"].EntityLayerChurn.TransitionRate, reports["S7"].EntityLayerChurn.TransitionRate)
	assertTwoLevel(t, "diagrammable_prose", reports["S2"].DiagrammableProse.Value, reports["S8"].DiagrammableProse.Value)

	// Feed all 8 samples through Slice 1 derivation engine -> all 15 leaves MUST resolve to StateProposed!
	obs := []calibration.Observation{
		{Report: reports["S1"], Rating: calibration.RatingTooEasy, FocusLeaves: samples["S1"].FocusLeaves},
		{Report: reports["S2"], Rating: calibration.RatingLikeReading, FocusLeaves: samples["S2"].FocusLeaves},
		{Report: reports["S3"], Rating: calibration.RatingHardToRead, FocusLeaves: samples["S3"].FocusLeaves},
		{Report: reports["S4"], Rating: calibration.RatingHardToRead, FocusLeaves: samples["S4"].FocusLeaves},
		{Report: reports["S5"], Rating: calibration.RatingHardToRead, FocusLeaves: samples["S5"].FocusLeaves},
		{Report: reports["S6"], Rating: calibration.RatingHardToRead, FocusLeaves: samples["S6"].FocusLeaves},
		{Report: reports["S7"], Rating: calibration.RatingHardToRead, FocusLeaves: samples["S7"].FocusLeaves},
		{Report: reports["S8"], Rating: calibration.RatingHardToRead, FocusLeaves: samples["S8"].FocusLeaves},
	}
	res, err := calibration.Derive(obs)
	if err != nil {
		t.Fatalf("Derive(spacy+gliner): %v", err)
	}
	if len(res.Proposed()) != 15 {
		t.Fatalf("spacy+gliner proposed count = %d, want 15; omitted=%+v", len(res.Proposed()), res.Omitted())
	}

	// Verify live spaCy-only tier (en_core_web_trf available, GLiNER absent via empty SESAME_MODEL_CACHE):
	// S1-S6 satisfy all 12 Pure-Go + spaCy contrasts, propose 12 leaves, and mark the 3 GLiNER leaves unavailable.
	t.Run("spacy_only_tier", func(t *testing.T) {
		emptyCache := t.TempDir()
		spacyReuse := syntaxsidecar.NewReuse(syntaxsidecar.ReuseOptions{})
		t.Cleanup(spacyReuse.Close)
		spacyOpts := measure.Options{
			Env: isolatedMeasureEnv(t, map[string]string{
				"SESAME_SIDECAR_PYTHON":    py,
				"SESAME_SIDECAR_NO_DAEMON": "1",
				"SESAME_MODEL_CACHE":       emptyCache,
			}),
			Reuse: spacyReuse,
		}
		queue, err := calibration.QueueForTier(calibration.TierSpacy)
		if err != nil {
			t.Fatalf("QueueForTier(spacy): %v", err)
		}
		spacyReports := make(map[string]cogload.Report, len(queue))
		spacySamples := make(map[string]calibration.CuratedSample, len(queue))
		for _, s := range queue {
			r, err := calibration.MeasureLive(ctx, spacyOpts, s.Markdown)
			if err != nil {
				t.Fatalf("MeasureLive(%s, spacy-only): %v", s.ID, err)
			}
			if !r.SyntaxCapabilities.Spacy.Available || r.SyntaxCapabilities.Spacy.Model != pinnedSpacyModel {
				t.Fatalf("%s spacy-only missing %s: %+v", s.ID, pinnedSpacyModel, r.SyntaxCapabilities.Spacy)
			}
			if r.SyntaxCapabilities.Gliner.Available {
				t.Fatalf("%s spacy-only unexpectedly reported GLiNER available with empty cache", s.ID)
			}
			if tier := calibration.DetectRuntimeTier(r); tier != calibration.TierSpacy {
				t.Fatalf("%s DetectRuntimeTier = %q, want spacy", s.ID, tier)
			}
			spacyReports[s.ID] = r
			spacySamples[s.ID] = s
		}

		assertThreeLevel(t, "mean_t_unit_length", spacyReports["S1"].MeanTUnitLength.Value, spacyReports["S2"].MeanTUnitLength.Value, spacyReports["S3"].MeanTUnitLength.Value)
		assertThreeLevel(t, "clauses_per_t_unit", spacyReports["S1"].ClausesPerTUnit.Value, spacyReports["S2"].ClausesPerTUnit.Value, spacyReports["S3"].ClausesPerTUnit.Value)
		assertThreeLevel(t, "requirement_action_density", spacyReports["S1"].RequirementActionDensity.Value, spacyReports["S2"].RequirementActionDensity.Value, spacyReports["S6"].RequirementActionDensity.Value)
		assertTwoLevel(t, "list_as_prose", spacyReports["S2"].ListAsProse.Value, spacyReports["S6"].ListAsProse.Value)

		spacyObs := []calibration.Observation{
			{Report: spacyReports["S1"], Rating: calibration.RatingTooEasy, FocusLeaves: spacySamples["S1"].FocusLeaves},
			{Report: spacyReports["S2"], Rating: calibration.RatingLikeReading, FocusLeaves: spacySamples["S2"].FocusLeaves},
			{Report: spacyReports["S3"], Rating: calibration.RatingHardToRead, FocusLeaves: spacySamples["S3"].FocusLeaves},
			{Report: spacyReports["S4"], Rating: calibration.RatingHardToRead, FocusLeaves: spacySamples["S4"].FocusLeaves},
			{Report: spacyReports["S5"], Rating: calibration.RatingHardToRead, FocusLeaves: spacySamples["S5"].FocusLeaves},
			{Report: spacyReports["S6"], Rating: calibration.RatingHardToRead, FocusLeaves: spacySamples["S6"].FocusLeaves},
		}
		spacyRes, err := calibration.Derive(spacyObs)
		if err != nil {
			t.Fatalf("Derive(spacy): %v", err)
		}
		if len(spacyRes.Proposed()) != 12 {
			t.Fatalf("spacy-only proposed count = %d, want 12; omitted=%+v", len(spacyRes.Proposed()), spacyRes.Omitted())
		}
		for _, leafKey := range []string{
			"entity_layer_churn.mean_distinct_entities",
			"entity_layer_churn.transition_rate",
			"diagrammable_prose",
		} {
			leaf, ok := spacyRes.Leaf(leafKey)
			if !ok || leaf.State != calibration.StateUnavailable || leaf.Value != nil {
				t.Errorf("spacy-only GLiNER leaf %s = (%+v, ok=%v), want (unavailable, Value=nil)", leafKey, leaf, ok)
			}
		}
	})
}

func assertThreeLevel(t *testing.T, leaf string, low, mid, high float64) {
	t.Helper()
	if !(low < mid && mid < high) {
		t.Errorf("%s 3-level contrast failed: want low < mid < high, got %.4f, %.4f, %.4f", leaf, low, mid, high)
	}
}

func assertTwoLevel(t *testing.T, leaf string, base, high float64) {
	t.Helper()
	if !(base < high) {
		t.Errorf("%s 2-level contrast failed: want base < high, got %.4f, %.4f", leaf, base, high)
	}
}

func sameKeySet(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	m := make(map[string]int, len(want))
	for _, k := range want {
		m[k]++
	}
	for _, k := range got {
		m[k]--
		if m[k] < 0 {
			return false
		}
	}
	return true
}
