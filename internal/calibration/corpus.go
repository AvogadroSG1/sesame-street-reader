package calibration

import (
	"context"
	"embed"
	"fmt"
	"slices"

	"github.com/AvogadroSG1/sesame-street-reader/internal/cogload"
	"github.com/AvogadroSG1/sesame-street-reader/internal/measure"
	"github.com/AvogadroSG1/sesame-street-reader/internal/preferences"
)

//go:embed corpus/*.md
var corpusFS embed.FS

// RuntimeTier identifies which measurement capabilities are available when
// calibrating against the curated sample corpus.
type RuntimeTier string

const (
	TierPureGo      RuntimeTier = "pure_go"
	TierSpacy       RuntimeTier = "spacy"
	TierSpacyGliner RuntimeTier = "spacy+gliner"
)

// CuratedSample is one embedded calibration prose excerpt and its neutral
// structural metadata.
type CuratedSample struct {
	ID          string      `json:"id"`
	Title       string      `json:"title"`
	Genre       string      `json:"genre"`
	Tier        RuntimeTier `json:"tier"`
	FocusLeaves []string    `json:"focus_leaves"`
	Markdown    string      `json:"markdown"`
}

// FirstWinPair is the standalone skippable before/after demonstration pair.
// It is excluded from CuratedSamples and QueueForTier.
type FirstWinPair struct {
	Title        string   `json:"title"`
	Before       string   `json:"before"`
	After        string   `json:"after"`
	EditsSummary []string `json:"edits_summary"`
}

var leafRequiredTier = map[string]RuntimeTier{
	"mean_sentence_length":                      TierPureGo,
	"flesch_kincaid_grade":                      TierPureGo,
	"max_sentence_length":                       TierPureGo,
	"paragraph_length.mean":                     TierPureGo,
	"paragraph_length.max":                      TierPureGo,
	"mtld":                                      TierPureGo,
	"nominalization_density":                    TierPureGo,
	"prose_comparison":                          TierPureGo,
	"mean_t_unit_length":                        TierSpacy,
	"clauses_per_t_unit":                        TierSpacy,
	"requirement_action_density":                TierSpacy,
	"list_as_prose":                             TierSpacy,
	"entity_layer_churn.mean_distinct_entities": TierSpacyGliner,
	"entity_layer_churn.transition_rate":        TierSpacyGliner,
	"diagrammable_prose":                        TierSpacyGliner,
}

type sampleSpec struct {
	id          string
	title       string
	genre       string
	tier        RuntimeTier
	file        string
	focusLeaves []string
}

var (
	curatedSamples []CuratedSample
	firstWinPair   FirstWinPair
)

func init() {
	allLeaves := make([]string, len(preferences.Metrics))
	for i, metric := range preferences.Metrics {
		allLeaves[i] = metric.Key
	}

	specs := []sampleSpec{
		{
			id:    "S1",
			title: "Edge Gateway Rollout Note (Brief)",
			genre: "Operations Runbook",
			tier:  TierPureGo,
			file:  "corpus/S1.md",
			focusLeaves: []string{
				"mean_sentence_length",
				"flesch_kincaid_grade",
				"max_sentence_length",
				"paragraph_length.mean",
				"paragraph_length.max",
				"mean_t_unit_length",
				"clauses_per_t_unit",
				"nominalization_density",
				"mtld",
				"requirement_action_density",
			},
		},
		{
			id:          "S2",
			title:       "Edge Gateway Rollout Summary",
			genre:       "Operations Runbook",
			tier:        TierPureGo,
			file:        "corpus/S2.md",
			focusLeaves: allLeaves,
		},
		{
			id:    "S3",
			title: "Edge Gateway Rollout Analysis",
			genre: "Architecture Memo",
			tier:  TierPureGo,
			file:  "corpus/S3.md",
			focusLeaves: []string{
				"mean_sentence_length",
				"flesch_kincaid_grade",
				"max_sentence_length",
				"paragraph_length.mean",
				"paragraph_length.max",
				"mean_t_unit_length",
				"clauses_per_t_unit",
			},
		},
		{
			id:    "S4",
			title: "Platform Governance Overview",
			genre: "Architecture Memo",
			tier:  TierPureGo,
			file:  "corpus/S4.md",
			focusLeaves: []string{
				"nominalization_density",
				"mtld",
			},
		},
		{
			id:    "S5",
			title: "Storage Tier Trade-Off Summary",
			genre: "Design Comparison",
			tier:  TierPureGo,
			file:  "corpus/S5.md",
			focusLeaves: []string{
				"prose_comparison",
			},
		},
		{
			id:    "S6",
			title: "Release Promotion Procedure",
			genre: "Deployment Checklist",
			tier:  TierSpacy,
			file:  "corpus/S6.md",
			focusLeaves: []string{
				"requirement_action_density",
				"list_as_prose",
			},
		},
		{
			id:    "S7",
			title: "Platform Stack Ownership Map",
			genre: "System Overview",
			tier:  TierSpacyGliner,
			file:  "corpus/S7.md",
			focusLeaves: []string{
				"entity_layer_churn.mean_distinct_entities",
				"entity_layer_churn.transition_rate",
			},
		},
		{
			id:    "S8",
			title: "Checkout and Fulfillment Orchestration",
			genre: "Workflow Specification",
			tier:  TierSpacyGliner,
			file:  "corpus/S8.md",
			focusLeaves: []string{
				"diagrammable_prose",
			},
		},
	}

	curatedSamples = make([]CuratedSample, len(specs))
	for i, spec := range specs {
		if err := ValidateMetadataNeutrality(spec.title, spec.genre); err != nil {
			panic(fmt.Sprintf("calibration: embedded sample %s metadata neutrality: %v", spec.id, err))
		}
		raw, err := corpusFS.ReadFile(spec.file)
		if err != nil {
			panic(fmt.Sprintf("calibration: read embedded sample %s: %v", spec.file, err))
		}
		curatedSamples[i] = CuratedSample{
			ID:          spec.id,
			Title:       spec.title,
			Genre:       spec.genre,
			Tier:        spec.tier,
			FocusLeaves: slices.Clone(spec.focusLeaves),
			Markdown:    string(raw),
		}
	}

	beforeRaw, err := corpusFS.ReadFile("corpus/first_win_before.md")
	if err != nil {
		panic(fmt.Sprintf("calibration: read embedded first_win_before.md: %v", err))
	}
	afterRaw, err := corpusFS.ReadFile("corpus/first_win_after.md")
	if err != nil {
		panic(fmt.Sprintf("calibration: read embedded first_win_after.md: %v", err))
	}
	firstWinPair = FirstWinPair{
		Title:  "Load Balancer Health-Probe Policy",
		Before: string(beforeRaw),
		After:  string(afterRaw),
		EditsSummary: []string{
			"Split two multi-clause sentences into five shorter sentences to lighten sentence length and clause nesting.",
			"Replaced abstract noun phrases with direct verbs while preserving every probe interval, failure count, drain window, and alert detail.",
		},
	}
}

func cloneSample(s CuratedSample) CuratedSample {
	s.FocusLeaves = slices.Clone(s.FocusLeaves)
	return s
}

func tierRank(tier RuntimeTier) (int, bool) {
	switch tier {
	case TierPureGo:
		return 1, true
	case TierSpacy:
		return 2, true
	case TierSpacyGliner:
		return 3, true
	default:
		return 0, false
	}
}

// CuratedSamples returns a defensive copy of all curated samples in canonical
// order S1..S8.
func CuratedSamples() []CuratedSample {
	out := make([]CuratedSample, len(curatedSamples))
	for i, sample := range curatedSamples {
		out[i] = cloneSample(sample)
	}
	return out
}

// CuratedSampleByID looks up one curated sample by canonical ID and returns a
// defensive copy.
func CuratedSampleByID(id string) (CuratedSample, bool) {
	for _, sample := range curatedSamples {
		if sample.ID == id {
			return cloneSample(sample), true
		}
	}
	return CuratedSample{}, false
}

// CoverableLeavesForTier returns the canonical leaf keys measurable under tier,
// in schema order. Unknown tiers return an error.
func CoverableLeavesForTier(tier RuntimeTier) ([]string, error) {
	rank, ok := tierRank(tier)
	if !ok {
		return nil, fmt.Errorf("unknown runtime tier %q", tier)
	}
	leaves := make([]string, 0, len(preferences.Metrics))
	for _, metric := range preferences.Metrics {
		reqTier, known := leafRequiredTier[metric.Key]
		if !known {
			continue
		}
		reqRank, _ := tierRank(reqTier)
		if reqRank <= rank {
			leaves = append(leaves, metric.Key)
		}
	}
	return leaves, nil
}

// QueueForTier returns the progressive curated sample queue for tier in
// canonical order, including a sample only when at least one of its
// FocusLeaves is coverable in tier. Unknown tiers return an error.
func QueueForTier(tier RuntimeTier) ([]CuratedSample, error) {
	leaves, err := CoverableLeavesForTier(tier)
	if err != nil {
		return nil, err
	}
	available := make(map[string]struct{}, len(leaves))
	for _, leaf := range leaves {
		available[leaf] = struct{}{}
	}

	queue := make([]CuratedSample, 0, len(curatedSamples))
	for _, sample := range curatedSamples {
		for _, leaf := range sample.FocusLeaves {
			if _, ok := available[leaf]; ok {
				queue = append(queue, cloneSample(sample))
				break
			}
		}
	}
	return queue, nil
}

// FirstWin returns a defensive copy of the standalone skippable First-Win
// before/after pair.
func FirstWin() FirstWinPair {
	return FirstWinPair{
		Title:        firstWinPair.Title,
		Before:       firstWinPair.Before,
		After:        firstWinPair.After,
		EditsSummary: slices.Clone(firstWinPair.EditsSummary),
	}
}

// MeasureLive runs a live measurement of markdown through measure.Measure with
// no project settings directory, no static scores, and no measurement result
// cache.
func MeasureLive(ctx context.Context, opts measure.Options, markdown string) (cogload.Report, error) {
	return MeasureLiveInDir(ctx, opts, "", markdown)
}

// MeasureLiveInDir runs a live measurement of markdown through measure.Measure
// scoped to dir so active project Vocabulary Sets apply when dir is non-empty,
// with no static scores and no measurement result cache.
func MeasureLiveInDir(ctx context.Context, opts measure.Options, dir string, markdown string) (cogload.Report, error) {
	res, err := measure.Measure(ctx, opts, measure.Input{Dir: dir, Source: []byte(markdown)})
	if err != nil {
		return cogload.Report{}, err
	}
	return res.Report, nil
}

// DetectRuntimeTier infers the active measurement RuntimeTier from a live
// cogload.Report's syntax capabilities.
func DetectRuntimeTier(r cogload.Report) RuntimeTier {
	if r.SyntaxCapabilities.Spacy.Available && r.SyntaxCapabilities.Gliner.Available {
		return TierSpacyGliner
	}
	if r.SyntaxCapabilities.Spacy.Available {
		return TierSpacy
	}
	return TierPureGo
}
