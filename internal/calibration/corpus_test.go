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
