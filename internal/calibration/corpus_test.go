package calibration_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/AvogadroSG1/sesame-street-reader/internal/calibration"
	"github.com/AvogadroSG1/sesame-street-reader/internal/cogload"
	"github.com/AvogadroSG1/sesame-street-reader/internal/measure"
	"github.com/AvogadroSG1/sesame-street-reader/internal/preferences"
	"github.com/AvogadroSG1/sesame-street-reader/internal/sidecar"
	"github.com/AvogadroSG1/sesame-street-reader/internal/syntaxsidecar"
)

func TestCuratedCorpusDefensiveCopies(t *testing.T) {
	samples := calibration.CuratedSamples()
	origID := samples[0].ID
	origLeaf := samples[0].FocusLeaves[0]
	samples[0].ID = "MUTATED"
	samples[0].FocusLeaves[0] = "mutated_leaf"
	samples[0].Markdown = "mutated"

	fresh := calibration.CuratedSamples()
	if fresh[0].ID != origID || fresh[0].FocusLeaves[0] != origLeaf || fresh[0].Markdown == "mutated" {
		t.Fatalf("CuratedSamples() leaked internal state: %+v", fresh[0])
	}

	s2, ok := calibration.CuratedSampleByID("S2")
	if !ok {
		t.Fatal("CuratedSampleByID(S2) returned false")
	}
	origS2Leaf := s2.FocusLeaves[0]
	s2.FocusLeaves[0] = "mutated_leaf"
	s2Fresh, _ := calibration.CuratedSampleByID("S2")
	if s2Fresh.FocusLeaves[0] != origS2Leaf {
		t.Fatalf("CuratedSampleByID() leaked FocusLeaves slice: got %q, want %q", s2Fresh.FocusLeaves[0], origS2Leaf)
	}

	if _, ok := calibration.CuratedSampleByID("S99"); ok {
		t.Error("CuratedSampleByID(S99) = true, want false")
	}

	queue, err := calibration.QueueForTier(calibration.TierSpacy)
	if err != nil {
		t.Fatalf("QueueForTier(spacy): %v", err)
	}
	origQLeaf := queue[0].FocusLeaves[0]
	queue[0].FocusLeaves[0] = "mutated_leaf"
	queueFresh, _ := calibration.QueueForTier(calibration.TierSpacy)
	if queueFresh[0].FocusLeaves[0] != origQLeaf {
		t.Fatalf("QueueForTier() leaked FocusLeaves slice: got %q, want %q", queueFresh[0].FocusLeaves[0], origQLeaf)
	}

	fw := calibration.FirstWin()
	origSummary := fw.EditsSummary[0]
	fw.EditsSummary[0] = "mutated"
	fwFresh := calibration.FirstWin()
	if fwFresh.EditsSummary[0] != origSummary {
		t.Fatalf("FirstWin() leaked EditsSummary slice: got %q, want %q", fwFresh.EditsSummary[0], origSummary)
	}
}

func TestCoverableLeavesForTierCanonicalOrderAndErrors(t *testing.T) {
	wantPureGo := []string{
		"mean_sentence_length",
		"flesch_kincaid_grade",
		"max_sentence_length",
		"paragraph_length.mean",
		"paragraph_length.max",
		"mtld",
		"nominalization_density",
		"prose_comparison",
	}
	wantSpacy := []string{
		"mean_sentence_length",
		"flesch_kincaid_grade",
		"max_sentence_length",
		"paragraph_length.mean",
		"paragraph_length.max",
		"mtld",
		"nominalization_density",
		"mean_t_unit_length",
		"clauses_per_t_unit",
		"requirement_action_density",
		"list_as_prose",
		"prose_comparison",
	}
	wantAll := make([]string, len(preferences.Metrics))
	for i, m := range preferences.Metrics {
		wantAll[i] = m.Key
	}

	for _, tc := range []struct {
		tier calibration.RuntimeTier
		want []string
	}{
		{calibration.TierPureGo, wantPureGo},
		{calibration.TierSpacy, wantSpacy},
		{calibration.TierSpacyGliner, wantAll},
	} {
		got, err := calibration.CoverableLeavesForTier(tc.tier)
		if err != nil {
			t.Fatalf("CoverableLeavesForTier(%q): %v", tc.tier, err)
		}
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("CoverableLeavesForTier(%q) = %v, want %v", tc.tier, got, tc.want)
		}
	}

	if _, err := calibration.CoverableLeavesForTier("bogus"); err == nil {
		t.Error("CoverableLeavesForTier(bogus) should fail")
	}
}

func TestDetectRuntimeTierAllCapabilityCombinations(t *testing.T) {
	for _, tc := range []struct {
		name   string
		spacy  bool
		gliner bool
		want   calibration.RuntimeTier
	}{
		{"neither", false, false, calibration.TierPureGo},
		{"gliner_without_spacy", false, true, calibration.TierPureGo},
		{"spacy_only", true, false, calibration.TierSpacy},
		{"spacy_and_gliner", true, true, calibration.TierSpacyGliner},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var r cogload.Report
			r.SyntaxCapabilities.Spacy.Available = tc.spacy
			r.SyntaxCapabilities.Gliner.Available = tc.gliner
			if got := calibration.DetectRuntimeTier(r); got != tc.want {
				t.Errorf("DetectRuntimeTier = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestMeasureLiveNeverCachesResults(t *testing.T) {
	fakePy := filepath.Join(t.TempDir(), "fake-python")
	if err := os.WriteFile(fakePy, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatalf("write fake python: %v", err)
	}
	var connects atomic.Int32
	opts := measure.Options{
		Env: isolatedMeasureEnv(t, map[string]string{"SESAME_SIDECAR_PYTHON": fakePy}),
		Connect: func(context.Context, sidecar.Config) (syntaxsidecar.Client, error) {
			connects.Add(1)
			return nil, errors.New("sidecar disabled")
		},
	}
	s1, _ := calibration.CuratedSampleByID("S1")
	ctx := context.Background()
	r1, err := calibration.MeasureLive(ctx, opts, s1.Markdown)
	if err != nil {
		t.Fatalf("first MeasureLive: %v", err)
	}
	r2, err := calibration.MeasureLive(ctx, opts, s1.Markdown)
	if err != nil {
		t.Fatalf("second MeasureLive: %v", err)
	}
	if connects.Load() != 2 {
		t.Errorf("MeasureLive invoked Connect %d times for 2 calls, want 2 (no result caching)", connects.Load())
	}
	if r1.Words != r2.Words {
		t.Errorf("repeated live measurement Words mismatch: %d vs %d", r1.Words, r2.Words)
	}
}

func TestMeasureLiveInDirHonorsProjectVocabulary(t *testing.T) {
	projectDir := t.TempDir()
	vocabDir := filepath.Join(projectDir, ".sesame-street-reader", "vocabulary")
	if err := os.MkdirAll(vocabDir, 0o755); err != nil {
		t.Fatalf("mkdir vocabulary dir: %v", err)
	}
	vocabTOML := "immutable = [\"configuration\", \"validation\"]\n"
	if err := os.WriteFile(filepath.Join(vocabDir, "team.toml"), []byte(vocabTOML), 0o644); err != nil {
		t.Fatalf("write team.toml: %v", err)
	}

	s2, ok := calibration.CuratedSampleByID("S2")
	if !ok {
		t.Fatal("CuratedSampleByID(S2) returned false")
	}
	ctx := context.Background()
	opts := pureGoMeasureOpts(t)

	withoutDir, err := calibration.MeasureLive(ctx, opts, s2.Markdown)
	if err != nil {
		t.Fatalf("MeasureLive(S2): %v", err)
	}
	withDir, err := calibration.MeasureLiveInDir(ctx, opts, projectDir, s2.Markdown)
	if err != nil {
		t.Fatalf("MeasureLiveInDir(S2): %v", err)
	}

	if withDir.NominalizationDensity.Exempted <= withoutDir.NominalizationDensity.Exempted {
		t.Errorf("MeasureLiveInDir did not exempt project immutable terms: without=%d with=%d",
			withoutDir.NominalizationDensity.Exempted, withDir.NominalizationDensity.Exempted)
	}
	if !(withDir.NominalizationDensity.Value < withoutDir.NominalizationDensity.Value) {
		t.Errorf("MeasureLiveInDir NominalizationDensity.Value = %.4f, want < %.4f",
			withDir.NominalizationDensity.Value, withoutDir.NominalizationDensity.Value)
	}
}

func TestCuratedCorpusPinnedModelsEnvGate(t *testing.T) {
	t.Parallel()

	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable: %v", err)
	}

	baseEnv := make([]string, 0, len(os.Environ()))
	for _, kv := range os.Environ() {
		k, _, _ := strings.Cut(kv, "=")
		if strings.EqualFold(k, "CI") || strings.EqualFold(k, "SESAME_SIDECAR_PYTHON") {
			continue
		}
		baseEnv = append(baseEnv, kv)
	}
	missingPython := filepath.Join(t.TempDir(), "missing-python")
	cases := []struct {
		name           string
		ci             string
		python         string
		wantFail       bool
		wantStatusLine string
		wantMessage    string
		forbidLine     string
	}{
		{
			name:           "ci_unset_python_fails_hard",
			ci:             "true",
			python:         "",
			wantFail:       true,
			wantStatusLine: "--- FAIL: TestCuratedCorpusPinnedModels",
			wantMessage:    "CI requires SESAME_SIDECAR_PYTHON",
			forbidLine:     "--- SKIP: TestCuratedCorpusPinnedModels",
		},
		{
			name:           "ci_missing_python_fails_hard",
			ci:             "true",
			python:         missingPython,
			wantFail:       true,
			wantStatusLine: "--- FAIL: TestCuratedCorpusPinnedModels",
			wantMessage:    fmt.Sprintf("CI SESAME_SIDECAR_PYTHON %q is unusable", missingPython),
			forbidLine:     "--- SKIP: TestCuratedCorpusPinnedModels",
		},
		{
			name:           "local_unset_python_skips",
			ci:             "",
			python:         "",
			wantFail:       false,
			wantStatusLine: "--- SKIP: TestCuratedCorpusPinnedModels",
			wantMessage:    "skipping pinned-model corpus test locally: SESAME_SIDECAR_PYTHON is unset",
			forbidLine:     "--- FAIL: TestCuratedCorpusPinnedModels",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			env := make([]string, len(baseEnv), len(baseEnv)+2)
			copy(env, baseEnv)
			if tc.ci != "" {
				env = append(env, "CI="+tc.ci)
			}
			if tc.python != "" {
				env = append(env, "SESAME_SIDECAR_PYTHON="+tc.python)
			}

			cmd := exec.CommandContext(t.Context(), exe, "-test.v", "-test.run=^TestCuratedCorpusPinnedModels$")
			cmd.Env = env
			out, runErr := cmd.CombinedOutput()
			output := string(out)

			if tc.wantFail {
				var exitErr *exec.ExitError
				if !errors.As(runErr, &exitErr) || exitErr.ExitCode() == 0 {
					t.Fatalf("expected non-zero exit from TestCuratedCorpusPinnedModels, got err=%v\noutput:\n%s", runErr, output)
				}
			} else if runErr != nil {
				t.Fatalf("expected clean exit from TestCuratedCorpusPinnedModels, got err=%v\noutput:\n%s", runErr, output)
			}

			if !strings.Contains(output, tc.wantStatusLine) {
				t.Errorf("output missing %q:\n%s", tc.wantStatusLine, output)
			}
			if !strings.Contains(output, tc.wantMessage) {
				t.Errorf("output missing %q:\n%s", tc.wantMessage, output)
			}
			if strings.Contains(output, tc.forbidLine) {
				t.Errorf("output unexpectedly contained %q:\n%s", tc.forbidLine, output)
			}
		})
	}
}

func TestValidateMetadataNeutralityContextual(t *testing.T) {
	t.Parallel()

	t.Run("accepts_neutral_engineering_metadata", func(t *testing.T) {
		t.Parallel()

		for _, tc := range []struct {
			title string
			genre string
		}{
			{"API Rate Limits", "Platform engineering note"},
			{"Build Target Selection", "CI pipeline specification"},
			{"Alert Threshold Configuration", "Observability runbook"},
			{"Performance Baseline Capture", "Load testing procedure"},
			{"Deployment Target Routing", "Release engineering guide"},
			{"Hard Link Cleanup", "Storage maintenance note"},
			{"Hard Timeout Enforcement", "Networking runbook"},
			{"Best-Effort Delivery Queue", "Messaging architecture note"},
			{"Best Effort QoS", "Networking specification"},
			{"HTTP 400 Bad Request Handling", "API reference"},
			{"Bad Gateway", "Operations runbook"},
			{"Bad Sector", "Storage maintenance note"},
			{"High Load Incident Runbook", "Operations runbook"},
			{"Load Threshold Configuration", "Observability runbook"},
			{"Target for Deployment", "Release engineering guide"},
			{"Threshold for Alerts", "Observability runbook"},
			{"Default Threshold Configuration for Alerts", "Observability runbook"},
			{"Target Value Encoding for Telemetry", "Telemetry specification"},
			{"Load Balancer Health-Probe Policy", "Operations runbook"},
			{"Sensor Calibration Procedure", "Hardware integration note"},
			{"Schema Anchor Versioning", "Database migration guide"},
			{"S3 Bucket Policy", "Cloud infrastructure runbook"},
			{"Sentence Boundary Detection", "NLP pipeline note"},
			{"Default Route Configuration", "Network architecture memo"},
			{"Limits on Writing to Shared Storage", "Storage engineering note"},
			{"Limits for Reading from Replicas", "Database operations runbook"},
			{"Writing Limits for Object Storage", "Storage engineering note"},
			{"Amazon S3 Baseline Configuration", "Cloud operations runbook"},
			{"AWS S3 Baseline Policy", "Cloud infrastructure guide"},
			{"Worst-Case Latency Analysis", "Performance engineering note"},
			{"Worst Case Memory Bound", "Systems specification"},
			{"Grade 8 Bolts: Torque and Inspection", "Hardware maintenance procedure"},
			{"Steel Grade 304 Weld Procedure", "Manufacturing specification"},
			{"Grade 316 Piping Corrosion Note", "Materials engineering memo"},
		} {
			if err := calibration.ValidateMetadataNeutrality(tc.title, tc.genre); err != nil {
				t.Errorf("ValidateMetadataNeutrality(%q, %q) = %v, want nil", tc.title, tc.genre, err)
			}
		}
	})

	t.Run("accepts_all_shipped_curated_samples", func(t *testing.T) {
		t.Parallel()

		samples := calibration.CuratedSamples()
		if len(samples) != 8 {
			t.Fatalf("CuratedSamples() len = %d, want 8", len(samples))
		}
		for _, s := range samples {
			if err := calibration.ValidateMetadataNeutrality(s.Title, s.Genre); err != nil {
				t.Errorf("shipped sample %s (%q / %q) failed neutrality: %v", s.ID, s.Title, s.Genre, err)
			}
		}
	})

	t.Run("rejects_empty_or_whitespace_metadata", func(t *testing.T) {
		t.Parallel()

		for _, tc := range []struct {
			name    string
			title   string
			genre   string
			wantSub string
		}{
			{"empty_title", "", "Operations Runbook", "title"},
			{"whitespace_title", "   \t\n ", "Operations Runbook", "title"},
			{"empty_genre", "API Rate Limits", "", "genre"},
			{"whitespace_genre", "API Rate Limits", " \t ", "genre"},
		} {
			err := calibration.ValidateMetadataNeutrality(tc.title, tc.genre)
			if err == nil {
				t.Errorf("%s: ValidateMetadataNeutrality(%q, %q) = nil, want error", tc.name, tc.title, tc.genre)
				continue
			}
			if !strings.Contains(strings.ToLower(err.Error()), tc.wantSub) {
				t.Errorf("%s: error %q missing %q", tc.name, err.Error(), tc.wantSub)
			}
		}
	})

	t.Run("rejects_evaluative_prescriptive_and_score_hints", func(t *testing.T) {
		t.Parallel()

		for _, tc := range []struct {
			name    string
			title   string
			genre   string
			wantSub string
		}{
			// Evaluative quality judgments (title and genre)
			{"evaluative_good_title", "Good API Documentation", "Reference guide", "good"},
			{"evaluative_bad_title", "Bad Wall of Text Example", "Technical spec", "bad"},
			{"evaluative_better_genre", "API Rate Limits", "Better engineering note", "better"},
			{"evaluative_worse_title", "Worse Latency Profile", "Operations runbook", "worse"},
			{"evaluative_worst_title", "Worst API Guide", "Operations runbook", "worst"},
			{"evaluative_best_title", "Best Writing Style", "Architecture memo", "best"},
			{"evaluative_ideal_title", "Ideal Reading Target Guide", "Technical guide", "ideal"},
			{"evaluative_optimal_genre", "API Rate Limits", "Optimal runbook", "optimal"},
			{"evaluative_recommended_title", "Recommended Prose Threshold", "Engineering memo", "recommended"},
			{"evaluative_preferred_title", "Preferred Service Topology", "Architecture memo", "preferred"},
			{"evaluative_superior_title", "Superior Caching Strategy", "Design comparison", "superior"},
			{"evaluative_inferior_title", "Inferior Storage Layout", "Design comparison", "inferior"},
			{"evaluative_poor_title", "Poor Error Handling", "Operations runbook", "poor"},
			{"evaluative_cleanest_title", "Cleanest Deployment Flow", "Release guide", "cleanest"},
			{"evaluative_messy_genre", "API Rate Limits", "Messy draft note", "messy"},

			// Prescriptive reading / calibration / prose framing (including for/of prepositions)
			{"reading_target", "Reading Target Guide", "Technical guide", "reading target"},
			{"prose_threshold", "Prose Threshold Memo", "Engineering memo", "prose threshold"},
			{"calibration_target_value", "Calibration Target Value", "Technical note", "calibration target value"},
			{"target_score", "Target Score Summary", "Technical note", "target score"},
			{"calibration_hotspot", "Calibration Hotspot: Service Comparison", "Technical note", "calibration hotspot"},
			{"calibration_anchor", "Gateway Rollout", "Calibration anchor memo", "calibration anchor"},
			{"calibration_baseline", "Calibration Baseline Overview", "Operations runbook", "calibration baseline"},
			{"reading_difficulty", "High Reading Difficulty Specification", "Architecture note", "reading difficulty"},
			{"grade_level", "Grade Level 8 Rollout Guide", "Engineering note", "grade level"},
			{"reading_level", "Gateway Rollout", "Reading level guide", "reading level"},
			{"difficulty_level", "Difficulty Level Reference", "Technical note", "difficulty level"},
			{"cognitive_load_score", "Cognitive Load Score Summary", "Technical note", "cognitive load score"},
			{"reading_load_threshold", "Reading Load Threshold", "Engineering memo", "reading load threshold"},
			{"sentence_length_limit", "Sentence Length Limit Spec", "Style note", "sentence length limit"},
			{"paragraph_length_threshold", "Paragraph Length Threshold", "Style note", "paragraph length threshold"},
			{"threshold_for_sentence_length", "Threshold for Sentence Length", "Style note", "threshold for sentence length"},
			{"target_for_reading_load", "Target for Reading Load", "Engineering memo", "target for reading load"},
			{"limit_of_paragraph_length", "Limit of Paragraph Length", "Style note", "limit of paragraph length"},
			{"threshold_for_reading_level", "Threshold for Reading Level", "Style note", "threshold for reading level"},
			{"limit_for_prose_length", "Limit for Prose Length", "Style note", "limit for prose length"},

			// Prescriptive qualifiers with reading/calibration context
			{"default_reading_threshold", "Default Reading Threshold", "Engineering memo", "default reading threshold"},
			{"prescribed_target_value_for_prose", "Prescribed Target Value for Prose", "Style note", "prescribed target value for prose"},
			{"suggested_prose_threshold", "API Rate Limits", "Suggested prose threshold guide", "suggested prose threshold"},
			{"default_calibration_baseline", "Default Calibration Baseline", "Operations runbook", "default calibration baseline"},

			// Calibration sample-role labels (with and without calibration prefix)
			{"s2_anchor", "S2 Anchor: Gateway Rollout", "Operations runbook", "s2 anchor"},
			{"s3_baseline", "S3 Baseline: Dense Specification", "Architecture memo", "s3 baseline"},
			{"anchor_sample", "Anchor Sample", "Operations runbook", "anchor sample"},
			{"baseline_sample", "Baseline Sample", "Operations runbook", "baseline sample"},
			{"hotspot_sample", "Hotspot Sample", "Operations runbook", "hotspot sample"},
			{"s4_hotspot", "S4 Hotspot: Policy Memo", "Architecture memo", "s4 hotspot"},
			{"core_spectrum", "Gateway Rollout", "Core spectrum note", "core spectrum"},
			{"specialized_hotspot", "Specialized Hotspot Spec", "Technical note", "specialized hotspot"},

			// Reader-effort, reading/cognitive load & grade-level labels
			{"high_reading_load", "High Reading Load Summary", "Operations runbook", "high reading load"},
			{"low_cognitive_load", "Low Cognitive Load Note", "Engineering memo", "low cognitive load"},
			{"low_load_prose", "Low-Load Prose Guide", "Style note", "low-load prose"},
			{"easy_reading_sample", "Easy Reading Sample", "Operations runbook", "easy reading"},
			{"hard_reading_excerpt", "Hard Reading Excerpt", "Operations runbook", "hard reading"},
			{"eighth_grade_readers", "Gateway Rollout for 8th-Grade Readers", "Operations runbook", "8th-grade"},
			{"tenth_grade_reading", "10th Grade Reading Note", "Operations runbook", "10th grade"},
			{"too_easy", "Too Easy Rollout Note", "Operations runbook", "too easy"},
			{"too_hard", "Too Hard Rollout Note", "Operations runbook", "too hard"},
			{"easy_to_read", "Easy to Read Gateway Rollout", "Platform note", "easy to read"},
			{"hard_to_read", "Hard-to-Read Service Spec", "Architecture memo", "hard-to-read"},
			{"like_reading", "Feels Like Reading a Spec", "Engineering note", "like reading"},
			{"easy_prose", "Easy Prose Rollout Note", "Operations runbook", "easy prose"},
			{"hard_prose", "Hard Prose Rollout Note", "Operations runbook", "hard prose"},
			{"dense_prose", "Dense Prose Specification", "Architecture memo", "dense prose"},
			{"light_prose", "Gateway Rollout", "Light prose runbook", "light prose"},
			{"heavy_prose", "Heavy Prose Reference", "Technical note", "heavy prose"},
			{"simple_prose", "Simple Prose Guide", "Technical note", "simple prose"},
			{"complex_prose", "Complex Prose Analysis", "Architecture memo", "complex prose"},
			{"wall_of_text", "Wall of Text Example", "Technical spec", "wall of text"},
			{"standalone_difficulty", "Rollout Difficulty Overview", "Operations runbook", "difficulty"},

			// Numeric metric/score cues (all documented metrics + ASCII/Unicode comparators)
			{"msl_score", "Gateway Rollout (MSL 14.2)", "Platform note", "msl 14.2"},
			{"mean_sentence_length_full", "Gateway Rollout (Mean Sentence Length: 14.2)", "Platform note", "mean sentence length: 14.2"},
			{"max_sentence_length_full", "Rollout Note (Max Sentence Length: 38)", "Platform note", "max sentence length: 38"},
			{"paragraph_length_full", "Rollout Note (Paragraph Length: 120)", "Platform note", "paragraph length: 120"},
			{"fkg_comparator", "Gateway Rollout", "Technical note (FKG >= 12)", "fkg >= 12"},
			{"flesch_kincaid_unicode", "Flesch-Kincaid ≤ 9.4", "Technical note", "flesch-kincaid ≤ 9.4"},
			{"mtld_unicode", "MTLD ≥ 85", "Technical note", "mtld ≥ 85"},
			{"mtld_colon", "Governance Overview (MTLD: 85)", "Architecture memo", "mtld: 85"},
			{"nominalization_density", "Nominalization Density: 4.5%", "Technical note", "nominalization density: 4.5%"},
			{"mean_t_unit_length", "Mean T-Unit Length ≤ 15.6", "Technical note", "mean t-unit length ≤ 15.6"},
			{"clauses_per_t_unit", "Clauses per T-Unit 1.8", "Technical note", "clauses per t-unit 1.8"},
			{"requirement_action_density", "Requirement / Action Density: 2.5", "Technical note", "requirement / action density: 2.5"},
			{"list_as_prose", "List-as-Prose 12%", "Technical note", "list-as-prose 12%"},
			{"entity_layer_churn", "Entity Layer Churn 0.5", "Technical note", "entity layer churn 0.5"},
			{"prose_comparison", "Prose Comparison: 2.1", "Technical note", "prose comparison: 2.1"},
			{"diagrammable_prose", "Diagrammable Prose: 3.0", "Technical note", "diagrammable prose: 3.0"},
			{"score_equals", "Service Spec Score=90", "Technical note", "score=90"},
			{"grade_number", "Grade 8 Rollout Guide", "Engineering note", "grade 8"},
			{"fkg_negative_signed", "Gateway Rollout (FKG: -0.4)", "Platform note", "fkg: -0.4"},
			{"flesch_kincaid_grade_negative", "Flesch-Kincaid Grade -1.5", "Technical note", "flesch-kincaid grade -1.5"},
			{"grade_8_reading_guide", "Grade 8 Reading Guide", "Engineering note", "grade 8"},
			{"requirement_action_density_per_sentence_spaced", "Release Procedure (Requirement / Action Density per Sentence: 2.5)", "Deployment checklist", "requirement / action density per sentence: 2.5"},
			{"requirement_action_density_per_sentence_compact", "Release Procedure (Requirement/Action Density per Sentence: 2.5)", "Deployment checklist", "requirement/action density per sentence: 2.5"},
			{"list_as_prose_enumeration_density", "Release Procedure (List-as-Prose / Enumeration Density: 12%)", "Deployment checklist", "list-as-prose / enumeration density: 12%"},
			{"enumeration_density", "Enumeration Density: 15%", "Technical note", "enumeration density: 15%"},
			{"prose_comparison_pseudo_table_density", "Prose Comparison & Pseudo-Table Density: 2.1", "Technical note", "prose comparison & pseudo-table density: 2.1"},
			{"entity_slash_layer_churn", "Entity / Layer Churn: 0.45", "Technical note", "entity / layer churn: 0.45"},
			{"grade_zero_padded_rollout", "Grade 008 Rollout Guide", "Engineering note", "grade 008"},
			{"worst_case_writing_quality", "Worst-Case Writing Quality Example", "Style note", "worst"},
			{"writing_load_target", "Writing Load Target Guide", "Style note", "writing load target"},
		} {
			err := calibration.ValidateMetadataNeutrality(tc.title, tc.genre)
			if err == nil {
				t.Errorf("%s: ValidateMetadataNeutrality(%q, %q) = nil, want error containing %q", tc.name, tc.title, tc.genre, tc.wantSub)
				continue
			}
			if !strings.Contains(strings.ToLower(err.Error()), tc.wantSub) {
				t.Errorf("%s: error %q missing expected matched framing %q", tc.name, err.Error(), tc.wantSub)
			}
		}
	})
}
