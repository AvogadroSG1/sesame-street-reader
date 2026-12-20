// Package measure builds the values the CLI prints for a document: the
// `cogload --json` payload with its target differences, and the measurement that
// feeds it. Every function takes its directories, environment and writers as
// arguments. Nothing here reads the process streams, the working directory or
// the process environment.
package measure

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/AvogadroSG1/sesame-street-reader/internal/cogload"
	"github.com/AvogadroSG1/sesame-street-reader/internal/preferences"
	"github.com/AvogadroSG1/sesame-street-reader/internal/vocabulary"
)

// Payload is the --json object: the document, the Vocabulary Sets in effect,
// every Section and every Prose Block.
type Payload struct {
	Preferences preferences.PreferencesPayload `json:"preferences"`
	Document    cogloadDocumentJSON            `json:"document"`
	Vocabulary  cogloadVocabularyJSON          `json:"vocabulary"`
	Sections    []cogloadSectionJSON           `json:"sections"`
	Blocks      []cogloadBlockJSON             `json:"blocks"`
}

// cogloadVocabularyJSON lists the Vocabulary Sets in effect, in layer order.
type cogloadVocabularyJSON struct {
	Sets []cogloadSetJSON `json:"sets"`
}

type cogloadSetJSON struct {
	Name   string `json:"name"`
	Source string `json:"source"`
	Path   string `json:"path"`
	Mode   string `json:"mode"`
}

type cogloadDocumentJSON struct {
	Words                    int                          `json:"words"`
	Sentences                int                          `json:"sentences"`
	ProseWords               int                          `json:"prose_words"`
	Syllables                int                          `json:"syllables"`
	MeanSentenceLength       float64                      `json:"mean_sentence_length"`
	FleschKincaidGrade       *float64                     `json:"flesch_kincaid_grade,omitempty"`
	MaxSentenceLength        cogloadLongestJSON           `json:"max_sentence_length"`
	ParagraphLength          cogloadParagraphJSON         `json:"paragraph_length"`
	MTLD                     cogloadMTLDJSON              `json:"mtld"`
	NominalizationDensity    cogloadNominalizationJSON    `json:"nominalization_density"`
	MeanTUnitLength          cogloadMeanTUnitJSON         `json:"mean_t_unit_length"`
	ClausesPerTUnit          cogloadClausesJSON           `json:"clauses_per_t_unit"`
	RequirementActionDensity cogloadActionDensityJSON     `json:"requirement_action_density"`
	ListAsProse              cogloadListAsProseJSON       `json:"list_as_prose"`
	EntityLayerChurn         cogloadEntityLayerChurnJSON  `json:"entity_layer_churn"`
	Tables                   int                          `json:"tables"`
	Diagrams                 int                          `json:"diagrams"`
	DiagramFreeSections      int                          `json:"diagram_free_sections"`
	ProseComparison          cogloadProseComparisonJSON   `json:"prose_comparison"`
	DiagrammableProse        cogloadDiagrammableProseJSON `json:"diagrammable_prose"`
	Targets                  *cogloadTargetsJSON          `json:"targets,omitempty"`
	// The T-unit counts are present only when MeanTUnitLength is ok.
	TUnits            *int `json:"t_units,omitempty"`
	Clauses           *int `json:"clauses,omitempty"`
	FragmentsExcluded *int `json:"fragments_excluded,omitempty"`
}

// cogloadMeanTUnitJSON is a Mean T-Unit Length. A value is present only when the
// status is ok, and a reason only when it is unavailable.
type cogloadMeanTUnitJSON struct {
	Status string   `json:"status"`
	Value  *float64 `json:"value,omitempty"`
	Reason *string  `json:"reason,omitempty"`
}

// newCogloadMeanTUnitJSON converts a Mean T-Unit Length.
func newCogloadMeanTUnitJSON(m cogload.MeanTUnitLength) cogloadMeanTUnitJSON {
	if !m.Available {
		reason := m.Reason
		return cogloadMeanTUnitJSON{Status: "unavailable", Reason: &reason}
	}
	value := m.Value
	return cogloadMeanTUnitJSON{Status: "ok", Value: &value}
}

// cogloadClausesJSON is a Clauses per T-Unit. A value is present only when the
// status is ok, a reason only when it is unavailable, and densest only on the
// Document when it has a T-unit.
type cogloadClausesJSON struct {
	Status  string                   `json:"status"`
	Value   *float64                 `json:"value,omitempty"`
	Reason  *string                  `json:"reason,omitempty"`
	Densest *cogloadDensestTUnitJSON `json:"densest,omitempty"`
}

// cogloadDensestTUnitJSON is the T-unit with the most Clauses in the Document.
type cogloadDensestTUnitJSON struct {
	Clauses int    `json:"clauses"`
	Line    int    `json:"line"`
	Text    string `json:"text"`
}

// newCogloadClausesJSON converts a Clauses per T-Unit.
func newCogloadClausesJSON(m cogload.ClausesPerTUnit) cogloadClausesJSON {
	if !m.Available {
		reason := m.Reason
		return cogloadClausesJSON{Status: "unavailable", Reason: &reason}
	}
	value := m.Value
	out := cogloadClausesJSON{Status: "ok", Value: &value}
	if d := m.Densest; d != nil {
		out.Densest = &cogloadDensestTUnitJSON{Clauses: d.Clauses, Line: d.Line, Text: d.Text}
	}
	return out
}

// cogloadActionDensityJSON is a Requirement / Action Density summary.
type cogloadActionDensityJSON struct {
	Status  string                            `json:"status"`
	Value   *float64                          `json:"value,omitempty"`
	Total   *int                              `json:"total,omitempty"`
	Densest *cogloadDensestActionSentenceJSON `json:"densest,omitempty"`
	Reason  *string                           `json:"reason,omitempty"`
}

type cogloadDensestActionSentenceJSON struct {
	ActionUnits int    `json:"action_units"`
	Line        int    `json:"line"`
	Text        string `json:"text"`
}

func newCogloadActionDensityJSON(m cogload.RequirementActionDensity) cogloadActionDensityJSON {
	if !m.Available {
		reason := m.Reason
		return cogloadActionDensityJSON{Status: "unavailable", Reason: &reason}
	}
	value, total := m.Value, m.Total
	out := cogloadActionDensityJSON{Status: "ok", Value: &value, Total: &total}
	if d := m.Densest; d != nil {
		out.Densest = &cogloadDensestActionSentenceJSON{
			ActionUnits: d.ActionUnits,
			Line:        d.Line,
			Text:        d.Text,
		}
	}
	return out
}

// cogloadListAsProseJSON is a Document or Section enumeration summary.
type cogloadListAsProseJSON struct {
	Status              string                                 `json:"status"`
	Value               *float64                               `json:"value,omitempty"`
	EnumeratedSentences *int                                   `json:"enumerated_sentences,omitempty"`
	InlineEnumerations  *int                                   `json:"inline_enumerations,omitempty"`
	Densest             *cogloadDensestEnumerationSentenceJSON `json:"densest,omitempty"`
	Reason              *string                                `json:"reason,omitempty"`
}

type cogloadDensestEnumerationSentenceJSON struct {
	InlineEnumerations int    `json:"inline_enumerations"`
	MaxItems           int    `json:"max_items"`
	Line               int    `json:"line"`
	Text               string `json:"text"`
}

func newCogloadListAsProseJSON(m cogload.ListAsProse) cogloadListAsProseJSON {
	if !m.Available {
		reason := m.Reason
		return cogloadListAsProseJSON{Status: "unavailable", Reason: &reason}
	}
	value, enumerated, enumerations := m.Value, m.EnumeratedSentences, m.InlineEnumerations
	out := cogloadListAsProseJSON{
		Status:              "ok",
		Value:               &value,
		EnumeratedSentences: &enumerated,
		InlineEnumerations:  &enumerations,
	}
	if d := m.Densest; d != nil {
		out.Densest = &cogloadDensestEnumerationSentenceJSON{
			InlineEnumerations: d.InlineEnumerations,
			MaxItems:           d.MaxItems,
			Line:               d.Line,
			Text:               d.Text,
		}
	}
	return out
}

// cogloadEntityLayerChurnJSON summarizes a Document or Section.
type cogloadEntityLayerChurnJSON struct {
	Status               string                           `json:"status"`
	Reason               *string                          `json:"reason,omitempty"`
	MeanDistinctEntities *float64                         `json:"mean_distinct_entities,omitempty"`
	MaxDistinctEntities  *int                             `json:"max_distinct_entities,omitempty"`
	Transitions          *int                             `json:"transitions,omitempty"`
	TransitionStatus     *string                          `json:"transition_status,omitempty"`
	TransitionRate       *float64                         `json:"transition_rate,omitempty"`
	DensestEntitiesBlock *cogloadDensestEntitiesBlockJSON `json:"densest_entities_block,omitempty"`
	MostTransitionsBlock *cogloadMostTransitionsBlockJSON `json:"most_transitions_block,omitempty"`
}

type cogloadDensestEntitiesBlockJSON struct {
	DistinctEntities int    `json:"distinct_entities"`
	Line             int    `json:"line"`
	Text             string `json:"text"`
}

type cogloadMostTransitionsBlockJSON struct {
	Transitions    int     `json:"transitions"`
	TransitionRate float64 `json:"transition_rate"`
	Line           int     `json:"line"`
	Text           string  `json:"text"`
}

func newCogloadEntityLayerChurnJSON(m cogload.EntityLayerChurn) cogloadEntityLayerChurnJSON {
	if !m.Available {
		reason := m.Reason
		return cogloadEntityLayerChurnJSON{Status: "unavailable", Reason: &reason}
	}
	mean, max, transitions := m.MeanDistinctEntities, m.MaxDistinctEntities, m.Transitions
	status := string(m.TransitionStatus)
	out := cogloadEntityLayerChurnJSON{
		Status:               "ok",
		MeanDistinctEntities: &mean,
		MaxDistinctEntities:  &max,
		Transitions:          &transitions,
		TransitionStatus:     &status,
	}
	if m.TransitionStatus == cogload.ChurnOK {
		rate := m.TransitionRate
		out.TransitionRate = &rate
	}
	if d := m.DensestEntitiesBlock; d != nil {
		out.DensestEntitiesBlock = &cogloadDensestEntitiesBlockJSON{
			DistinctEntities: d.DistinctEntities,
			Line:             d.Line,
			Text:             d.Text,
		}
	}
	if d := m.MostTransitionsBlock; d != nil {
		out.MostTransitionsBlock = &cogloadMostTransitionsBlockJSON{
			Transitions:    d.Transitions,
			TransitionRate: d.TransitionRate,
			Line:           d.Line,
			Text:           d.Text,
		}
	}
	return out
}

type cogloadBlockEntityLayerChurnJSON struct {
	Status           string   `json:"status"`
	Reason           *string  `json:"reason,omitempty"`
	DistinctEntities *int     `json:"distinct_entities,omitempty"`
	Transitions      *int     `json:"transitions,omitempty"`
	TransitionStatus *string  `json:"transition_status,omitempty"`
	TransitionRate   *float64 `json:"transition_rate,omitempty"`
}

func newCogloadBlockEntityLayerChurnJSON(m cogload.BlockEntityLayerChurn) cogloadBlockEntityLayerChurnJSON {
	if !m.Available {
		reason := m.Reason
		return cogloadBlockEntityLayerChurnJSON{Status: "unavailable", Reason: &reason}
	}
	distinct, transitions := m.DistinctEntities, m.Transitions
	status := string(m.TransitionStatus)
	out := cogloadBlockEntityLayerChurnJSON{
		Status:           "ok",
		DistinctEntities: &distinct,
		Transitions:      &transitions,
		TransitionStatus: &status,
	}
	if m.TransitionStatus == cogload.ChurnOK {
		rate := m.TransitionRate
		out.TransitionRate = &rate
	}
	return out
}

type cogloadBlockListAsProseJSON struct {
	Status              string  `json:"status"`
	EnumeratedSentences *int    `json:"enumerated_sentences,omitempty"`
	InlineEnumerations  *int    `json:"inline_enumerations,omitempty"`
	Reason              *string `json:"reason,omitempty"`
}

func newCogloadBlockListAsProseJSON(m cogload.BlockListAsProse) cogloadBlockListAsProseJSON {
	if !m.Available {
		reason := m.Reason
		return cogloadBlockListAsProseJSON{Status: "unavailable", Reason: &reason}
	}
	enumerated, enumerations := m.EnumeratedSentences, m.InlineEnumerations
	return cogloadBlockListAsProseJSON{
		Status:              "ok",
		EnumeratedSentences: &enumerated,
		InlineEnumerations:  &enumerations,
	}
}

type cogloadProseComparisonJSON struct {
	Value                  float64                              `json:"value"`
	Score                  float64                              `json:"score"`
	RawScore               float64                              `json:"raw_score"`
	ComparisonMarkers      int                                  `json:"comparison_markers"`
	RepeatedAttributeSlots int                                  `json:"repeated_attribute_slots"`
	SpecTokens             int                                  `json:"spec_tokens"`
	Tables                 int                                  `json:"tables"`
	TableFreeSections      int                                  `json:"table_free_sections"`
	DensestBlock           *cogloadDensestComparisonBlockJSON   `json:"densest_block,omitempty"`
	DensestSection         *cogloadDensestComparisonSectionJSON `json:"densest_section,omitempty"`
}

type cogloadSectionProseComparisonJSON struct {
	Value                  float64 `json:"value"`
	Score                  float64 `json:"score"`
	RawScore               float64 `json:"raw_score"`
	ComparisonMarkers      int     `json:"comparison_markers"`
	RepeatedAttributeSlots int     `json:"repeated_attribute_slots"`
	SpecTokens             int     `json:"spec_tokens"`
	Tables                 int     `json:"tables"`
}

type cogloadBlockProseComparisonJSON struct {
	Value                  float64 `json:"value"`
	Score                  float64 `json:"score"`
	RawScore               float64 `json:"raw_score"`
	ComparisonMarkers      int     `json:"comparison_markers"`
	RepeatedAttributeSlots int     `json:"repeated_attribute_slots"`
	SpecTokens             int     `json:"spec_tokens"`
}

type cogloadDensestComparisonBlockJSON struct {
	Score                  float64 `json:"score"`
	Value                  float64 `json:"value"`
	ComparisonMarkers      int     `json:"comparison_markers"`
	RepeatedAttributeSlots int     `json:"repeated_attribute_slots"`
	SpecTokens             int     `json:"spec_tokens"`
	Line                   int     `json:"line"`
	Text                   string  `json:"text"`
}

type cogloadDensestComparisonSectionJSON struct {
	Title  string  `json:"title"`
	Line   int     `json:"line"`
	Score  float64 `json:"score"`
	Value  float64 `json:"value"`
	Tables int     `json:"tables"`
}

func newCogloadProseComparisonJSON(m cogload.ProseComparisonDensity) cogloadProseComparisonJSON {
	out := cogloadProseComparisonJSON{
		Value:                  m.Value,
		Score:                  m.Score,
		RawScore:               m.RawScore,
		ComparisonMarkers:      m.ComparisonMarkers,
		RepeatedAttributeSlots: m.RepeatedAttributeSlots,
		SpecTokens:             m.SpecTokens,
		Tables:                 m.Tables,
		TableFreeSections:      m.TableFreeSections,
	}
	if m.DensestBlock != nil {
		out.DensestBlock = &cogloadDensestComparisonBlockJSON{
			Score:                  m.DensestBlock.Score,
			Value:                  m.DensestBlock.Value,
			ComparisonMarkers:      m.DensestBlock.ComparisonMarkers,
			RepeatedAttributeSlots: m.DensestBlock.RepeatedAttributeSlots,
			SpecTokens:             m.DensestBlock.SpecTokens,
			Line:                   m.DensestBlock.Line,
			Text:                   m.DensestBlock.Text,
		}
	}
	if m.DensestSection != nil {
		out.DensestSection = &cogloadDensestComparisonSectionJSON{
			Title:  m.DensestSection.Title,
			Line:   m.DensestSection.Line,
			Score:  m.DensestSection.Score,
			Value:  m.DensestSection.Value,
			Tables: m.DensestSection.Tables,
		}
	}
	return out
}

func newCogloadSectionProseComparisonJSON(m cogload.ProseComparisonDensity) cogloadSectionProseComparisonJSON {
	return cogloadSectionProseComparisonJSON{
		Value:                  m.Value,
		Score:                  m.Score,
		RawScore:               m.RawScore,
		ComparisonMarkers:      m.ComparisonMarkers,
		RepeatedAttributeSlots: m.RepeatedAttributeSlots,
		SpecTokens:             m.SpecTokens,
		Tables:                 m.Tables,
	}
}

func newCogloadBlockProseComparisonJSON(m cogload.BlockProseComparison) cogloadBlockProseComparisonJSON {
	return cogloadBlockProseComparisonJSON{
		Value:                  m.Value,
		Score:                  m.Score,
		RawScore:               m.RawScore,
		ComparisonMarkers:      m.ComparisonMarkers,
		RepeatedAttributeSlots: m.RepeatedAttributeSlots,
		SpecTokens:             m.SpecTokens,
	}
}

type cogloadDiagrammableProseJSON struct {
	Status                 string                                 `json:"status"`
	Reason                 *string                                `json:"reason,omitempty"`
	Value                  *float64                               `json:"value,omitempty"`
	Score                  *float64                               `json:"score,omitempty"`
	RawScore               *float64                               `json:"raw_score,omitempty"`
	ControlFlowUnits       *int                                   `json:"control_flow_units,omitempty"`
	StateTransitionUnits   *int                                   `json:"state_transition_units,omitempty"`
	EntityInteractionUnits *int                                   `json:"entity_interaction_units,omitempty"`
	Diagrams               *int                                   `json:"diagrams,omitempty"`
	DiagramFreeSections    *int                                   `json:"diagram_free_sections,omitempty"`
	DensestBlock           *cogloadDensestDiagrammableBlockJSON   `json:"densest_block,omitempty"`
	DensestSection         *cogloadDensestDiagrammableSectionJSON `json:"densest_section,omitempty"`
}

type cogloadSectionDiagrammableProseJSON struct {
	Status                 string   `json:"status"`
	Reason                 *string  `json:"reason,omitempty"`
	Value                  *float64 `json:"value,omitempty"`
	Score                  *float64 `json:"score,omitempty"`
	RawScore               *float64 `json:"raw_score,omitempty"`
	ControlFlowUnits       *int     `json:"control_flow_units,omitempty"`
	StateTransitionUnits   *int     `json:"state_transition_units,omitempty"`
	EntityInteractionUnits *int     `json:"entity_interaction_units,omitempty"`
	Diagrams               *int     `json:"diagrams,omitempty"`
}

type cogloadBlockDiagrammableProseJSON struct {
	Status                 string   `json:"status"`
	Reason                 *string  `json:"reason,omitempty"`
	Value                  *float64 `json:"value,omitempty"`
	Score                  *float64 `json:"score,omitempty"`
	RawScore               *float64 `json:"raw_score,omitempty"`
	ControlFlowUnits       *int     `json:"control_flow_units,omitempty"`
	StateTransitionUnits   *int     `json:"state_transition_units,omitempty"`
	EntityInteractionUnits *int     `json:"entity_interaction_units,omitempty"`
}

type cogloadDensestDiagrammableBlockJSON struct {
	Score                  float64 `json:"score"`
	Value                  float64 `json:"value"`
	ControlFlowUnits       int     `json:"control_flow_units"`
	StateTransitionUnits   int     `json:"state_transition_units"`
	EntityInteractionUnits int     `json:"entity_interaction_units"`
	Line                   int     `json:"line"`
	Text                   string  `json:"text"`
}

type cogloadDensestDiagrammableSectionJSON struct {
	Title    string  `json:"title"`
	Line     int     `json:"line"`
	Score    float64 `json:"score"`
	Value    float64 `json:"value"`
	Diagrams int     `json:"diagrams"`
}

func newCogloadDiagrammableProseJSON(m cogload.DiagrammableProseDensity) cogloadDiagrammableProseJSON {
	if !m.Available {
		reason := m.Reason
		return cogloadDiagrammableProseJSON{Status: "unavailable", Reason: &reason}
	}
	value, score, rawScore := m.Value, m.Score, m.RawScore
	cf, st, ei := m.ControlFlowUnits, m.StateTransitionUnits, m.EntityInteractionUnits
	diagrams, diagramFree := m.Diagrams, m.DiagramFreeSections
	out := cogloadDiagrammableProseJSON{
		Status:                 "ok",
		Value:                  &value,
		Score:                  &score,
		RawScore:               &rawScore,
		ControlFlowUnits:       &cf,
		StateTransitionUnits:   &st,
		EntityInteractionUnits: &ei,
		Diagrams:               &diagrams,
		DiagramFreeSections:    &diagramFree,
	}
	if m.DensestBlock != nil {
		out.DensestBlock = &cogloadDensestDiagrammableBlockJSON{
			Score:                  m.DensestBlock.Score,
			Value:                  m.DensestBlock.Value,
			ControlFlowUnits:       m.DensestBlock.ControlFlowUnits,
			StateTransitionUnits:   m.DensestBlock.StateTransitionUnits,
			EntityInteractionUnits: m.DensestBlock.EntityInteractionUnits,
			Line:                   m.DensestBlock.Line,
			Text:                   m.DensestBlock.Text,
		}
	}
	if m.DensestSection != nil {
		out.DensestSection = &cogloadDensestDiagrammableSectionJSON{
			Title:    m.DensestSection.Title,
			Line:     m.DensestSection.Line,
			Score:    m.DensestSection.Score,
			Value:    m.DensestSection.Value,
			Diagrams: m.DensestSection.Diagrams,
		}
	}
	return out
}

func newCogloadSectionDiagrammableProseJSON(m cogload.DiagrammableProseDensity) cogloadSectionDiagrammableProseJSON {
	if !m.Available {
		reason := m.Reason
		return cogloadSectionDiagrammableProseJSON{Status: "unavailable", Reason: &reason}
	}
	value, score, rawScore := m.Value, m.Score, m.RawScore
	cf, st, ei, diagrams := m.ControlFlowUnits, m.StateTransitionUnits, m.EntityInteractionUnits, m.Diagrams
	return cogloadSectionDiagrammableProseJSON{
		Status:                 "ok",
		Value:                  &value,
		Score:                  &score,
		RawScore:               &rawScore,
		ControlFlowUnits:       &cf,
		StateTransitionUnits:   &st,
		EntityInteractionUnits: &ei,
		Diagrams:               &diagrams,
	}
}

func newCogloadBlockDiagrammableProseJSON(m cogload.BlockDiagrammableProse) cogloadBlockDiagrammableProseJSON {
	if !m.Available {
		reason := m.Reason
		return cogloadBlockDiagrammableProseJSON{Status: "unavailable", Reason: &reason}
	}
	value, score, rawScore := m.Value, m.Score, m.RawScore
	cf, st, ei := m.ControlFlowUnits, m.StateTransitionUnits, m.EntityInteractionUnits
	return cogloadBlockDiagrammableProseJSON{
		Status:                 "ok",
		Value:                  &value,
		Score:                  &score,
		RawScore:               &rawScore,
		ControlFlowUnits:       &cf,
		StateTransitionUnits:   &st,
		EntityInteractionUnits: &ei,
	}
}

// cogloadNominalizationJSON is the Document's Nominalization Density. Top is an
// empty list when there are no Nominalizations, and densest_block is left out
// when no block has one. Untagged sentences are those the tagger could not align
// with their Words.
type cogloadNominalizationJSON struct {
	Value             float64                  `json:"value"`
	Nominalizations   int                      `json:"nominalizations"`
	Exempted          int                      `json:"exempted"`
	UntaggedSentences int                      `json:"untagged_sentences"`
	Top               []cogloadLemmaCountJSON  `json:"top"`
	DensestBlock      *cogloadDensestBlockJSON `json:"densest_block,omitempty"`
}

type cogloadLemmaCountJSON struct {
	Word  string `json:"word"`
	Count int    `json:"count"`
}

type cogloadDensestBlockJSON struct {
	Line  int      `json:"line"`
	Value float64  `json:"value"`
	Words []string `json:"words"`
}

// newCogloadNominalizationJSON converts the Document's Nominalization Density.
func newCogloadNominalizationJSON(d cogload.NominalizationDensity) cogloadNominalizationJSON {
	out := cogloadNominalizationJSON{
		Value:             d.Value,
		Nominalizations:   d.Nominalizations,
		Exempted:          d.Exempted,
		UntaggedSentences: d.UntaggedSentences,
		Top:               make([]cogloadLemmaCountJSON, 0, len(d.Top)),
	}
	for _, lemma := range d.Top {
		out.Top = append(out.Top, cogloadLemmaCountJSON{Word: lemma.Lemma, Count: lemma.Count})
	}
	if block := d.DensestBlock; block != nil {
		out.DensestBlock = &cogloadDensestBlockJSON{
			Line:  block.Line,
			Value: block.Value,
			Words: append([]string{}, block.Lemmas...),
		}
	}
	return out
}

// cogloadMTLDJSON is an MTLD. Its value is present only when the status is ok.
type cogloadMTLDJSON struct {
	Status        string   `json:"status"`
	Value         *float64 `json:"value,omitempty"`
	EligibleWords int      `json:"eligible_words"`
}

// newCogloadMTLDJSON converts an MTLD, leaving out the value unless it has one.
func newCogloadMTLDJSON(m cogload.MTLD) cogloadMTLDJSON {
	out := cogloadMTLDJSON{Status: string(m.Status), EligibleWords: m.EligibleWords}
	if m.Status == cogload.MTLDOK {
		value := m.Value
		out.Value = &value
	}
	return out
}

// cogloadParagraphJSON summarises the Prose Blocks: their count, the mean Words
// per block and the longest block. An empty Document has zeros.
type cogloadParagraphJSON struct {
	Blocks int                `json:"blocks"`
	Mean   float64            `json:"mean"`
	Max    cogloadLongestJSON `json:"max"`
}

// cogloadLongestJSON is a longest Sentence or Prose Block: its Word count, start
// line and display text. An empty one has zeros and an empty text.
type cogloadLongestJSON struct {
	Words int    `json:"words"`
	Line  int    `json:"line"`
	Text  string `json:"text"`
}

type cogloadBlockActionDensityJSON struct {
	Status string   `json:"status"`
	Mean   *float64 `json:"mean,omitempty"`
	Max    *int     `json:"max,omitempty"`
	Total  *int     `json:"total,omitempty"`
	Reason *string  `json:"reason,omitempty"`
}

func newCogloadBlockActionDensityJSON(m cogload.BlockActionDensity) cogloadBlockActionDensityJSON {
	if !m.Available {
		reason := m.Reason
		return cogloadBlockActionDensityJSON{Status: "unavailable", Reason: &reason}
	}
	mean, max, total := m.Mean, m.Max, m.Total
	return cogloadBlockActionDensityJSON{
		Status: "ok",
		Mean:   &mean,
		Max:    &max,
		Total:  &total,
	}
}

type cogloadSentenceJSON struct {
	Line               int                 `json:"line"`
	Words              int                 `json:"words"`
	Text               string              `json:"text"`
	ActionUnits        *int                `json:"action_units,omitempty"`
	InlineEnumerations *int                `json:"inline_enumerations,omitempty"`
	Entities           *[]string           `json:"entities,omitempty"`
	PrimaryEntity      string              `json:"primary_entity,omitempty"`
	Targets            *cogloadTargetsJSON `json:"targets,omitempty"`
}

type cogloadSectionJSON struct {
	Title                    string                              `json:"title"`
	Line                     int                                 `json:"line"`
	Sentences                int                                 `json:"sentences"`
	Words                    int                                 `json:"words"`
	ProseWords               int                                 `json:"prose_words"`
	Syllables                int                                 `json:"syllables"`
	MeanSentenceLength       float64                             `json:"mean_sentence_length"`
	FleschKincaidGrade       *float64                            `json:"flesch_kincaid_grade,omitempty"`
	MTLD                     cogloadMTLDJSON                     `json:"mtld"`
	MeanTUnitLength          cogloadMeanTUnitJSON                `json:"mean_t_unit_length"`
	ClausesPerTUnit          cogloadClausesJSON                  `json:"clauses_per_t_unit"`
	RequirementActionDensity cogloadActionDensityJSON            `json:"requirement_action_density"`
	ListAsProse              cogloadListAsProseJSON              `json:"list_as_prose"`
	EntityLayerChurn         cogloadEntityLayerChurnJSON         `json:"entity_layer_churn"`
	Tables                   int                                 `json:"tables"`
	Diagrams                 int                                 `json:"diagrams"`
	ProseComparison          cogloadSectionProseComparisonJSON   `json:"prose_comparison"`
	DiagrammableProse        cogloadSectionDiagrammableProseJSON `json:"diagrammable_prose"`
	Targets                  *cogloadTargetsJSON                 `json:"targets,omitempty"`
}

type cogloadBlockJSON struct {
	Line                     int                               `json:"line"`
	Kind                     string                            `json:"kind"`
	Section                  int                               `json:"section"`
	Words                    int                               `json:"words"`
	NominalizationDensity    cogloadBlockNominalizationJSON    `json:"nominalization_density"`
	RequirementActionDensity cogloadBlockActionDensityJSON     `json:"requirement_action_density"`
	ListAsProse              cogloadBlockListAsProseJSON       `json:"list_as_prose"`
	EntityLayerChurn         cogloadBlockEntityLayerChurnJSON  `json:"entity_layer_churn"`
	ProseComparison          cogloadBlockProseComparisonJSON   `json:"prose_comparison"`
	DiagrammableProse        cogloadBlockDiagrammableProseJSON `json:"diagrammable_prose"`
	Targets                  *cogloadTargetsJSON               `json:"targets,omitempty"`
	Sentences                []cogloadSentenceJSON             `json:"sentences"`
}

// cogloadBlockNominalizationJSON is a block's Nominalization Density. Its value
// is present only when the status is ok.
type cogloadBlockNominalizationJSON struct {
	Status string   `json:"status"`
	Value  *float64 `json:"value,omitempty"`
}

// newCogloadBlockNominalizationJSON converts a block's Nominalization Density,
// leaving out the value unless it has one.
func newCogloadBlockNominalizationJSON(n cogload.BlockNominalization) cogloadBlockNominalizationJSON {
	out := cogloadBlockNominalizationJSON{Status: string(n.Status)}
	if n.Status == cogload.NominalizationOK {
		value := n.Value
		out.Value = &value
	}
	return out
}

// BuildPayload returns the `cogload --json` object for report: the Document, the
// Vocabulary Sets in effect, every Section and every Prose Block, with the
// target and difference of each measured value. Empty lists encode as [] rather
// than null.
func BuildPayload(report cogload.Report, sets []vocabulary.Set, prefs preferences.PreferencesPayload) Payload {
	if prefs.Files == nil {
		prefs.Files = []preferences.File{}
	}
	if prefs.Targets == nil {
		prefs.Targets = map[string]any{}
	}
	longest := report.LongestSentence()
	paragraphs := report.ParagraphLength()
	payload := Payload{
		Preferences: prefs,
		Document: cogloadDocumentJSON{
			Words:              report.Words,
			Sentences:          report.Sentences,
			ProseWords:         report.ProseWords,
			Syllables:          report.Syllables,
			MeanSentenceLength: report.MeanSentenceLength(),
			FleschKincaidGrade: fkGradePtr(report.HasFleschKincaidGrade(), report.FleschKincaidGrade()),
			MaxSentenceLength: cogloadLongestJSON{
				Words: longest.Words,
				Line:  longest.Line,
				Text:  longest.Text,
			},
			ParagraphLength: cogloadParagraphJSON{
				Blocks: paragraphs.Blocks,
				Mean:   paragraphs.Mean,
				Max: cogloadLongestJSON{
					Words: paragraphs.Max.Words,
					Line:  paragraphs.Max.Line,
					Text:  paragraphs.Max.Text,
				},
			},
			MTLD:                     newCogloadMTLDJSON(report.MTLD),
			NominalizationDensity:    newCogloadNominalizationJSON(report.NominalizationDensity),
			MeanTUnitLength:          newCogloadMeanTUnitJSON(report.MeanTUnitLength),
			ClausesPerTUnit:          newCogloadClausesJSON(report.ClausesPerTUnit),
			RequirementActionDensity: newCogloadActionDensityJSON(report.RequirementActionDensity),
			ListAsProse:              newCogloadListAsProseJSON(report.ListAsProse),
			EntityLayerChurn:         newCogloadEntityLayerChurnJSON(report.EntityLayerChurn),
			Tables:                   report.Tables,
			Diagrams:                 report.Diagrams,
			DiagramFreeSections:      report.DiagramFreeSections,
			ProseComparison:          newCogloadProseComparisonJSON(report.ProseComparison),
			DiagrammableProse:        newCogloadDiagrammableProseJSON(report.DiagrammableProse),
		},
		Vocabulary: cogloadVocabularyJSON{Sets: make([]cogloadSetJSON, 0, len(sets))},
		Sections:   make([]cogloadSectionJSON, 0, len(report.Sections)),
		Blocks:     make([]cogloadBlockJSON, 0, len(report.Blocks)),
	}
	payload.Document.Targets = documentTargets(prefs, &payload.Document)
	if m := report.MeanTUnitLength; m.Available {
		tunits, clauses, fragments := m.TUnits, m.Clauses, m.FragmentsExcluded
		payload.Document.TUnits = &tunits
		payload.Document.Clauses = &clauses
		payload.Document.FragmentsExcluded = &fragments
	}
	for _, set := range sets {
		payload.Vocabulary.Sets = append(payload.Vocabulary.Sets, cogloadSetJSON{
			Name:   set.Name,
			Source: string(set.Source),
			Path:   set.Path,
			Mode:   string(set.Mode),
		})
	}
	for _, section := range report.Sections {
		sectionJSON := cogloadSectionJSON{
			Title:                    section.Title,
			Line:                     section.Line,
			Sentences:                section.Sentences,
			Words:                    section.Words,
			ProseWords:               section.ProseWords,
			Syllables:                section.Syllables,
			MeanSentenceLength:       section.MeanSentenceLength(),
			FleschKincaidGrade:       fkGradePtr(section.HasFleschKincaidGrade(), section.FleschKincaidGrade()),
			MTLD:                     newCogloadMTLDJSON(section.MTLD),
			MeanTUnitLength:          newCogloadMeanTUnitJSON(section.MeanTUnitLength),
			ClausesPerTUnit:          newCogloadClausesJSON(section.ClausesPerTUnit),
			RequirementActionDensity: newCogloadActionDensityJSON(section.RequirementActionDensity),
			ListAsProse:              newCogloadListAsProseJSON(section.ListAsProse),
			EntityLayerChurn:         newCogloadEntityLayerChurnJSON(section.EntityLayerChurn),
			Tables:                   section.Tables,
			Diagrams:                 section.Diagrams,
			ProseComparison:          newCogloadSectionProseComparisonJSON(section.ProseComparison),
			DiagrammableProse:        newCogloadSectionDiagrammableProseJSON(section.DiagrammableProse),
		}
		sectionJSON.Targets = sectionTargets(prefs, &sectionJSON)
		payload.Sections = append(payload.Sections, sectionJSON)
	}
	for _, block := range report.Blocks {
		blockJSON := cogloadBlockJSON{
			Line:                     block.Line,
			Kind:                     string(block.Kind),
			Section:                  block.Section,
			Words:                    block.Words,
			NominalizationDensity:    newCogloadBlockNominalizationJSON(block.Nominalization),
			RequirementActionDensity: newCogloadBlockActionDensityJSON(block.ActionDensity),
			ListAsProse:              newCogloadBlockListAsProseJSON(block.ListAsProse),
			Sentences:                make([]cogloadSentenceJSON, 0, len(block.Sentences)),
			EntityLayerChurn:         newCogloadBlockEntityLayerChurnJSON(block.EntityLayerChurn),
			ProseComparison:          newCogloadBlockProseComparisonJSON(block.ProseComparison),
			DiagrammableProse:        newCogloadBlockDiagrammableProseJSON(block.DiagrammableProse),
		}
		blockJSON.Targets = blockTargets(prefs, &blockJSON)
		for _, sentence := range block.Sentences {
			text := sentence.Text
			var actionUnits *int
			if block.ActionDensity.Available {
				value := sentence.ActionUnits
				actionUnits = &value
			}
			var inlineEnumerations *int
			if block.ListAsProse.Available {
				value := len(sentence.InlineEnumerations)
				inlineEnumerations = &value
			}
			var entities *[]string
			if block.EntityLayerChurn.Available {
				value := append([]string{}, sentence.Entities...)
				entities = &value
			}
			blockJSON.Sentences = append(blockJSON.Sentences, cogloadSentenceJSON{
				Line:               sentence.Line,
				Words:              len(sentence.Words),
				Text:               text,
				ActionUnits:        actionUnits,
				InlineEnumerations: inlineEnumerations,
				Entities:           entities,
				PrimaryEntity:      sentence.PrimaryEntity,
				Targets:            sentenceTargets(prefs, len(sentence.Words), actionUnits),
			})
		}
		payload.Blocks = append(payload.Blocks, blockJSON)
	}
	return payload
}

// WriteJSON writes payload as the indented JSON object that `cogload --json`
// prints, followed by a newline.
func WriteJSON(out io.Writer, payload Payload) error {
	encoded, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return fmt.Errorf("encode json: %w", err)
	}
	if _, err := fmt.Fprintln(out, string(encoded)); err != nil {
		return fmt.Errorf("write json: %w", err)
	}
	return nil
}

// fkGradePtr returns a pointer to grade when measurable, or nil when omitted.
func fkGradePtr(has bool, grade float64) *float64 {
	if !has {
		return nil
	}
	return &grade
}

// Target fields follow the canonical metric order. Pointers omit unset leaves
// and composite objects without conflating an unmeasurable value with zero.
type cogloadTargetJSON[T int64 | float64] struct {
	Target T      `json:"target"`
	Diff   *T     `json:"diff,omitempty"`
	Source string `json:"source,omitempty"`
}

type cogloadParagraphTargetsJSON struct {
	Mean *cogloadTargetJSON[float64] `json:"mean,omitempty"`
	Max  *cogloadTargetJSON[int64]   `json:"max,omitempty"`
}

type cogloadChurnTargetsJSON struct {
	MeanDistinctEntities *cogloadTargetJSON[float64] `json:"mean_distinct_entities,omitempty"`
	TransitionRate       *cogloadTargetJSON[float64] `json:"transition_rate,omitempty"`
}

type cogloadTargetsJSON struct {
	MeanSentenceLength       *cogloadTargetJSON[float64]  `json:"mean_sentence_length,omitempty"`
	FleschKincaidGrade       *cogloadTargetJSON[float64]  `json:"flesch_kincaid_grade,omitempty"`
	MaxSentenceLength        *cogloadTargetJSON[int64]    `json:"max_sentence_length,omitempty"`
	ParagraphLength          *cogloadParagraphTargetsJSON `json:"paragraph_length,omitempty"`
	MTLD                     *cogloadTargetJSON[float64]  `json:"mtld,omitempty"`
	NominalizationDensity    *cogloadTargetJSON[float64]  `json:"nominalization_density,omitempty"`
	MeanTUnitLength          *cogloadTargetJSON[float64]  `json:"mean_t_unit_length,omitempty"`
	ClausesPerTUnit          *cogloadTargetJSON[float64]  `json:"clauses_per_t_unit,omitempty"`
	RequirementActionDensity *cogloadTargetJSON[float64]  `json:"requirement_action_density,omitempty"`
	ListAsProse              *cogloadTargetJSON[float64]  `json:"list_as_prose,omitempty"`
	EntityLayerChurn         *cogloadChurnTargetsJSON     `json:"entity_layer_churn,omitempty"`
	ProseComparison          *cogloadTargetJSON[float64]  `json:"prose_comparison,omitempty"`
	DiagrammableProse        *cogloadTargetJSON[float64]  `json:"diagrammable_prose,omitempty"`
}

type cogloadTargetBuilder struct {
	prefs      preferences.PreferencesPayload
	document   bool
	hasTargets bool
}

func (b *cogloadTargetBuilder) float(key string, measured *float64) *cogloadTargetJSON[float64] {
	target, ok := b.prefs.Get(key)
	if !ok {
		return nil
	}
	value, ok := target.FloatValue()
	if !ok {
		return nil
	}
	if value == 0 {
		value = 0
	}
	out := &cogloadTargetJSON[float64]{Target: value}
	if b.document {
		out.Source = target.Source
	}
	if measured != nil {
		diff := preferences.FloatDiff(*measured, value)
		out.Diff = &diff
	}
	b.hasTargets = true
	return out
}

func (b *cogloadTargetBuilder) integer(key string, measured int) *cogloadTargetJSON[int64] {
	target, ok := b.prefs.Get(key)
	if !ok {
		return nil
	}
	value, ok := target.IntValue()
	if !ok {
		return nil
	}
	diff := preferences.IntDiff(measured, value)
	out := &cogloadTargetJSON[int64]{Target: value, Diff: &diff}
	if b.document {
		out.Source = target.Source
	}
	b.hasTargets = true
	return out
}

func (b *cogloadTargetBuilder) churn(mean, rate *float64) *cogloadChurnTargetsJSON {
	out := cogloadChurnTargetsJSON{
		MeanDistinctEntities: b.float("entity_layer_churn.mean_distinct_entities", mean),
		TransitionRate:       b.float("entity_layer_churn.transition_rate", rate),
	}
	if out.MeanDistinctEntities == nil && out.TransitionRate == nil {
		return nil
	}
	return &out
}

func (b *cogloadTargetBuilder) result(targets cogloadTargetsJSON) *cogloadTargetsJSON {
	if !b.hasTargets {
		return nil
	}
	return &targets
}

func documentTargets(prefs preferences.PreferencesPayload, doc *cogloadDocumentJSON) *cogloadTargetsJSON {
	if len(prefs.Targets) == 0 {
		return nil
	}
	b := cogloadTargetBuilder{prefs: prefs, document: true}
	out := cogloadTargetsJSON{
		MeanSentenceLength:       b.float("mean_sentence_length", &doc.MeanSentenceLength),
		FleschKincaidGrade:       b.float("flesch_kincaid_grade", doc.FleschKincaidGrade),
		MaxSentenceLength:        b.integer("max_sentence_length", doc.MaxSentenceLength.Words),
		MTLD:                     b.float("mtld", doc.MTLD.Value),
		NominalizationDensity:    b.float("nominalization_density", &doc.NominalizationDensity.Value),
		MeanTUnitLength:          b.float("mean_t_unit_length", doc.MeanTUnitLength.Value),
		ClausesPerTUnit:          b.float("clauses_per_t_unit", doc.ClausesPerTUnit.Value),
		RequirementActionDensity: b.float("requirement_action_density", doc.RequirementActionDensity.Value),
		ListAsProse:              b.float("list_as_prose", doc.ListAsProse.Value),
		EntityLayerChurn:         b.churn(doc.EntityLayerChurn.MeanDistinctEntities, doc.EntityLayerChurn.TransitionRate),
		ProseComparison:          b.float("prose_comparison", &doc.ProseComparison.Value),
		DiagrammableProse:        b.float("diagrammable_prose", doc.DiagrammableProse.Value),
	}
	paragraph := cogloadParagraphTargetsJSON{
		Mean: b.float("paragraph_length.mean", &doc.ParagraphLength.Mean),
		Max:  b.integer("paragraph_length.max", doc.ParagraphLength.Max.Words),
	}
	if paragraph.Mean != nil || paragraph.Max != nil {
		out.ParagraphLength = &paragraph
	}
	return b.result(out)
}

func sectionTargets(prefs preferences.PreferencesPayload, section *cogloadSectionJSON) *cogloadTargetsJSON {
	if len(prefs.Targets) == 0 {
		return nil
	}
	b := cogloadTargetBuilder{prefs: prefs}
	out := cogloadTargetsJSON{
		MeanSentenceLength:       b.float("mean_sentence_length", &section.MeanSentenceLength),
		FleschKincaidGrade:       b.float("flesch_kincaid_grade", section.FleschKincaidGrade),
		MTLD:                     b.float("mtld", section.MTLD.Value),
		MeanTUnitLength:          b.float("mean_t_unit_length", section.MeanTUnitLength.Value),
		ClausesPerTUnit:          b.float("clauses_per_t_unit", section.ClausesPerTUnit.Value),
		RequirementActionDensity: b.float("requirement_action_density", section.RequirementActionDensity.Value),
		ListAsProse:              b.float("list_as_prose", section.ListAsProse.Value),
		EntityLayerChurn:         b.churn(section.EntityLayerChurn.MeanDistinctEntities, section.EntityLayerChurn.TransitionRate),
		ProseComparison:          b.float("prose_comparison", &section.ProseComparison.Value),
		DiagrammableProse:        b.float("diagrammable_prose", section.DiagrammableProse.Value),
	}
	return b.result(out)
}

func blockTargets(prefs preferences.PreferencesPayload, block *cogloadBlockJSON) *cogloadTargetsJSON {
	if len(prefs.Targets) == 0 {
		return nil
	}
	b := cogloadTargetBuilder{prefs: prefs}
	var distinct *float64
	if block.EntityLayerChurn.DistinctEntities != nil {
		value := float64(*block.EntityLayerChurn.DistinctEntities)
		distinct = &value
	}
	out := cogloadTargetsJSON{
		NominalizationDensity:    b.float("nominalization_density", block.NominalizationDensity.Value),
		RequirementActionDensity: b.float("requirement_action_density", block.RequirementActionDensity.Mean),
		EntityLayerChurn:         b.churn(distinct, block.EntityLayerChurn.TransitionRate),
		ProseComparison:          b.float("prose_comparison", &block.ProseComparison.Value),
		DiagrammableProse:        b.float("diagrammable_prose", block.DiagrammableProse.Value),
	}
	if maxTarget := b.integer("paragraph_length.max", block.Words); maxTarget != nil {
		out.ParagraphLength = &cogloadParagraphTargetsJSON{Max: maxTarget}
	}
	return b.result(out)
}

func sentenceTargets(prefs preferences.PreferencesPayload, words int, actionUnits *int) *cogloadTargetsJSON {
	if len(prefs.Targets) == 0 {
		return nil
	}
	b := cogloadTargetBuilder{prefs: prefs}
	var action *float64
	if actionUnits != nil {
		value := float64(*actionUnits)
		action = &value
	}
	out := cogloadTargetsJSON{
		MaxSentenceLength:        b.integer("max_sentence_length", words),
		RequirementActionDensity: b.float("requirement_action_density", action),
	}
	return b.result(out)
}
