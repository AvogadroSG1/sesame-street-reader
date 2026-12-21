package mcpserver

import (
	"encoding/json"
	"math"
	"sort"

	"github.com/tidwall/gjson"

	"github.com/AvogadroSG1/sesame-street-reader/internal/measure"
	"github.com/AvogadroSG1/sesame-street-reader/internal/preferences"
)

// topRanks is how many Sections a metric ranks.
const topRanks = 3

// Ranking rules, stated on each ranked entry.
const (
	RankByTargetDifference = "target_difference"
	RankByRawValue         = "raw_value"
)

// RankingRuleText states how rows are ranked. A Target Value stays diagnostic.
const RankingRuleText = "A metric with a Target Value ranks Sections by absolute difference from it and shows the signed difference. A metric without one ranks by raw value. Target Values are diagnostic: there is no pass or fail."

// rankedMetric names a Section metric by its preferences key and the JSON path
// of its value in a `cogload --json` Section.
type rankedMetric struct{ key, valuePath string }

var rankedMetrics = []rankedMetric{
	{"mean_sentence_length", "mean_sentence_length"},
	{"flesch_kincaid_grade", "flesch_kincaid_grade"},
	{"mtld", "mtld.value"},
	{"mean_t_unit_length", "mean_t_unit_length.value"},
	{"clauses_per_t_unit", "clauses_per_t_unit.value"},
	{"requirement_action_density", "requirement_action_density.value"},
	{"list_as_prose", "list_as_prose.value"},
	{"entity_layer_churn.mean_distinct_entities", "entity_layer_churn.mean_distinct_entities"},
	{"entity_layer_churn.transition_rate", "entity_layer_churn.transition_rate"},
	{"prose_comparison", "prose_comparison.value"},
	{"diagrammable_prose", "diagrammable_prose.value"},
}

// RankedEntry says a Section is among the top three for one metric.
type RankedEntry struct {
	Metric string   `json:"metric"`
	Value  float64  `json:"value"`
	Target *float64 `json:"target,omitempty"`
	Diff   *float64 `json:"diff,omitempty"`
	RankBy string   `json:"rank_by"`
}

// SectionRow is one row of the Section index.
type SectionRow struct {
	Position  int           `json:"position"`
	Heading   string        `json:"heading"`
	Sentences int           `json:"sentences"`
	Ranked    []RankedEntry `json:"ranked,omitempty"`
}

// sectionIndex builds one row per Section. Rankings cover the whole Document, so
// a later page repeats them unchanged. A Section ranks when it is among the top
// three for a metric, whatever the rank key: decision 07 names no other
// condition, so a zero value or a zero difference ranks too.
func sectionIndex(payload measure.Payload, prefs preferences.PreferencesPayload) []SectionRow {
	rows := make([]SectionRow, len(payload.Sections))
	sections := make([]gjson.Result, len(payload.Sections))
	for i, section := range payload.Sections {
		rows[i] = SectionRow{Position: i, Heading: section.Title, Sentences: section.Sentences}
		encoded, err := json.Marshal(section)
		if err != nil {
			continue
		}
		sections[i] = gjson.ParseBytes(encoded)
	}
	for _, metric := range rankedMetrics {
		_, hasTarget := prefs.Get(metric.key)
		type candidate struct {
			position int
			entry    RankedEntry
			rankKey  float64
		}
		var candidates []candidate
		for i, section := range sections {
			value := section.Get(metric.valuePath)
			if !value.Exists() {
				continue
			}
			entry := RankedEntry{Metric: metric.key, Value: value.Float(), RankBy: RankByRawValue}
			rankKey := value.Float()
			if hasTarget {
				diff := section.Get("targets." + metric.key + ".diff")
				if !diff.Exists() {
					continue
				}
				target := section.Get("targets." + metric.key + ".target").Float()
				diffValue := diff.Float()
				entry.Target, entry.Diff, entry.RankBy = &target, &diffValue, RankByTargetDifference
				rankKey = math.Abs(diffValue)
			}
			candidates = append(candidates, candidate{position: i, entry: entry, rankKey: rankKey})
		}
		sort.SliceStable(candidates, func(a, b int) bool { return candidates[a].rankKey > candidates[b].rankKey })
		if len(candidates) > topRanks {
			candidates = candidates[:topRanks]
		}
		for _, c := range candidates {
			rows[c.position].Ranked = append(rows[c.position].Ranked, c.entry)
		}
	}
	return rows
}
