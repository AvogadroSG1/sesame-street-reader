// Package preferences loads layered cognitive load target values.
package preferences

import "math"

// Metric describes one target leaf. Integer leaves require TOML integers.
type Metric struct {
	Key     string
	Integer bool
	Min     float64
	Max     float64
}

// Metrics lists target leaves in canonical display order.
var Metrics = []Metric{
	{Key: "mean_sentence_length", Min: 0, Max: math.Inf(1)},
	{Key: "flesch_kincaid_grade", Min: math.Inf(-1), Max: math.Inf(1)},
	{Key: "max_sentence_length", Integer: true, Min: 0, Max: math.Inf(1)},
	{Key: "paragraph_length.mean", Min: 0, Max: math.Inf(1)},
	{Key: "paragraph_length.max", Integer: true, Min: 0, Max: math.Inf(1)},
	{Key: "mtld", Min: 0, Max: math.Inf(1)},
	{Key: "nominalization_density", Min: 0, Max: 100},
	{Key: "mean_t_unit_length", Min: 0, Max: math.Inf(1)},
	{Key: "clauses_per_t_unit", Min: 0, Max: math.Inf(1)},
	{Key: "requirement_action_density", Min: 0, Max: math.Inf(1)},
	{Key: "list_as_prose", Min: 0, Max: 100},
	{Key: "entity_layer_churn.mean_distinct_entities", Min: 0, Max: math.Inf(1)},
	{Key: "entity_layer_churn.transition_rate", Min: 0, Max: 1},
	{Key: "prose_comparison", Min: 0, Max: math.Inf(1)},
	{Key: "diagrammable_prose", Min: 0, Max: math.Inf(1)},
}

// Lookup returns metadata for a canonical leaf key.
func Lookup(key string) (Metric, bool) {
	for _, metric := range Metrics {
		if metric.Key == key {
			return metric, true
		}
	}
	return Metric{}, false
}

// IsComposite reports whether key names a composite target parent.
func IsComposite(key string) bool {
	return key == "paragraph_length" || key == "entity_layer_churn"
}
