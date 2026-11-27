package cogload

import (
	"context"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/AvogadroSG1/sesame-street-reader/internal/vocabulary"
)

type entitySyntaxParser struct {
	capabilities SyntaxCapabilities
	results      map[string]SyntaxResult
}

func (p entitySyntaxParser) ParseWithSpans(_ context.Context, sentences []string, _, _ [][]SyntaxSpan) ([]SyntaxResult, error) {
	results := make([]SyntaxResult, len(sentences))
	for i, sentence := range sentences {
		results[i] = p.results[sentence]
	}
	return results, nil
}

func (p entitySyntaxParser) SyntaxCapabilities() SyntaxCapabilities {
	return p.capabilities
}

func entityCapabilities() SyntaxCapabilities {
	return SyntaxCapabilities{
		Spacy:  SyntaxModelCapability{Available: true, Model: "spacy"},
		Gliner: SyntaxModelCapability{Available: true, Model: "gliner"},
	}
}

func entityVocabulary(t *testing.T) *vocabulary.Vocabulary {
	return entityVocabularyFromTOML(t, `
entity_ignore = ["data", "alerts"]

[entities]
"Knowledge Layer" = ["KL"]
"Layer" = []
"Slack" = []
"Platform" = []
"Alpha" = []
"Beta" = []
"Gamma" = []
"Delta" = []
`)
}

func entityVocabularyFromTOML(t *testing.T, config string) *vocabulary.Vocabulary {
	t.Helper()
	vocab, err := vocabulary.Load(vocabulary.Layer{
		Source: vocabulary.SourceUser,
		Root:   ".",
		FS: fstest.MapFS{
			"org.toml": &fstest.MapFile{Data: []byte(config)},
		},
	})
	if err != nil {
		t.Fatalf("vocabulary.Load() error = %v", err)
	}
	return vocab
}

func entitySpan(text, fragment, normalized string) EntitySpan {
	start := len([]rune(text[:strings.Index(text, fragment)]))
	end := start + len([]rune(fragment))
	return EntitySpan{Text: fragment, Normalized: normalized, Start: start, End: end}
}

func entityReport(t *testing.T, source string, results map[string]SyntaxResult, caps SyntaxCapabilities, vocab *vocabulary.Vocabulary) Report {
	t.Helper()
	report, err := New(WithVocabulary(vocab), WithSyntaxParser(entitySyntaxParser{
		capabilities: caps,
		results:      results,
	})).Analyze(t.Context(), []byte(source))
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	return report
}

func TestEntityMentionsMergeVocabularyGLiNERAndIgnoreMaskedSpans(t *testing.T) {
	t.Parallel()
	first := "kl trusts Slack."
	longest := "Knowledge Layer owns Platform."
	second := "data alerts inform Platform."
	third := "Use CODE now."
	report := entityReport(t,
		"kl trusts Slack. Knowledge Layer owns Platform. data alerts inform Platform. Use `Slack` now.\n",
		map[string]SyntaxResult{
			first: {
				Entities: []EntitySpan{
					entitySpan(first, "kl", "kl"),
					entitySpan(first, "Slack", "slack"),
				},
				NsubjSpan: &SyntaxSpan{Start: 0, End: 2},
			},
			longest: {
				Entities: []EntitySpan{entitySpan(longest, "Layer", "layer")},
			},
			second: {
				Entities: []EntitySpan{
					entitySpan(second, "data", "records"),
					entitySpan(second, "alerts", "data"),
					entitySpan(second, "Platform", "platform"),
				},
				NsubjSpan: &SyntaxSpan{Start: 0, End: 4},
			},
			third: {
				Entities: []EntitySpan{{Text: "Slack", Normalized: "slack", Start: 4, End: 8}},
			},
		},
		entityCapabilities(), entityVocabulary(t))
	sentences := report.Blocks[0].Sentences
	if got, want := sentences[0].Entities, []string{"Knowledge Layer", "Slack"}; !equalStrings(got, want) {
		t.Errorf("first sentence entities = %v, want %v", got, want)
	}
	if got := sentences[0].PrimaryEntity; got != "Knowledge Layer" {
		t.Errorf("first sentence primary = %q, want Vocabulary canonical name", got)
	}
	if got, want := sentences[1].Entities, []string{"Knowledge Layer", "Platform"}; !equalStrings(got, want) {
		t.Errorf("longest vocabulary match entities = %v, want %v", got, want)
	}
	if got, want := sentences[2].Entities, []string{"Platform"}; !equalStrings(got, want) {
		t.Errorf("second sentence entities = %v, want %v after entity_ignore suppression", got, want)
	}
	if got := sentences[2].PrimaryEntity; got != "Platform" {
		t.Errorf("second sentence primary = %q, want fallback Platform", got)
	}
	if got := sentences[3].Entities; len(got) != 0 {
		t.Errorf("masked code span entities = %v, want none", got)
	}
	if got := sentences[3].PrimaryEntity; got != "" {
		t.Errorf("masked code span primary = %q, want empty", got)
	}
}

func TestEntityVocabularyMatchesLongestSpellingWithUnicodeAndCodeSpans(t *testing.T) {
	t.Parallel()
	source := "C runs. C++ runs. ΟΣ runs. ος runs. οσ runs. Cafe\u0301 runs. " +
		"Compare Slack`:` with Teams.\n"
	vocab := entityVocabularyFromTOML(t, `
entity_ignore = []

[entities]
C = []
"C++" = []
"ΟΣ" = []
Cafe = []
Slack = []
Teams = []
`)
	report := entityReport(t, source, nil, entityCapabilities(), vocab)
	sentences := report.Blocks[0].Sentences
	if len(sentences) != 7 {
		t.Fatalf("sentences = %d, want 7", len(sentences))
	}
	for i, want := range [][]string{
		{"C"},
		{"C++"},
		{"ΟΣ"},
		{"ΟΣ"},
		{"ΟΣ"},
		{},
		{"Slack", "Teams"},
	} {
		if got := sentences[i].Entities; !equalStrings(got, want) {
			t.Errorf("sentence %d entities = %v, want %v", i, got, want)
		}
	}
	if got, want := sentences[6].syntaxText, "Compare SlackCODE with Teams."; got != want {
		t.Errorf("code-span syntax text = %q, want %q", got, want)
	}
}

func TestEntityIgnoreMatchesWholeVocabularyAndGLiNERSpans(t *testing.T) {
	t.Parallel()
	layer, knowledgeLayer := "Layer exists.", "Knowledge Layer exists."
	alias, fullAlias, greek := "Alias persists.", "Complete alias persists.", "ος exists."
	source := layer + " " + knowledgeLayer + " " + alias + " " + fullAlias + " " + greek + "\n"
	report := entityReport(t, source, map[string]SyntaxResult{
		layer: {
			Entities: []EntitySpan{entitySpan(layer, "Layer", "Layer")},
		},
		alias: {
			Entities: []EntitySpan{entitySpan(alias, "Alias", "Layer")},
		},
		fullAlias: {
			Entities: []EntitySpan{entitySpan(fullAlias, "alias", "Knowledge Layer")},
		},
		greek: {
			Entities: []EntitySpan{entitySpan(greek, "ος", "ος")},
		},
	}, entityCapabilities(), entityVocabularyFromTOML(t, `
entity_ignore = ["Layer", "ΟΣ"]

[entities]
"Knowledge Layer" = []
`))
	sentences := report.Blocks[0].Sentences
	for i, want := range [][]string{
		{},
		{"Knowledge Layer"},
		{},
		{"Knowledge Layer"},
		{},
	} {
		if got := sentences[i].Entities; !equalStrings(got, want) {
			t.Errorf("sentence %d entities = %v, want %v", i, got, want)
		}
	}
}

func TestAnalyzeIncludesUnlistedGLiNEREntitiesInChurn(t *testing.T) {
	t.Parallel()
	first, second := "Content ingestion begins.", "Content ingestion continues."
	report := entityReport(t, first+" "+second+"\n", map[string]SyntaxResult{
		first: {
			Entities:  []EntitySpan{entitySpan(first, "Content ingestion", "Content Ingestion")},
			NsubjSpan: &SyntaxSpan{Start: 0, End: len([]rune("Content ingestion"))},
		},
		second: {
			Entities: []EntitySpan{entitySpan(second, "Content ingestion", "Content Ingestion")},
		},
	}, entityCapabilities(), entityVocabulary(t))
	sentences := report.Blocks[0].Sentences
	for i, sentence := range sentences {
		if got, want := sentence.Entities, []string{"Content Ingestion"}; !equalStrings(got, want) {
			t.Errorf("sentence %d entities = %v, want %v", i, got, want)
		}
		if sentence.PrimaryEntity != "Content Ingestion" {
			t.Errorf("sentence %d primary entity = %q, want Content Ingestion", i, sentence.PrimaryEntity)
		}
	}
	if got := report.Blocks[0].EntityLayerChurn; !got.Available || got.DistinctEntities != 1 || got.Transitions != 0 {
		t.Errorf("block entity churn = %+v, want one distinct entity and no transitions", got)
	}
}

func TestEntityPrimaryUsesNsubjOverlapOrFirstMentionFallback(t *testing.T) {
	t.Parallel()
	text := "Beta precedes Alpha."
	fallback := "Slack follows Platform."
	report := entityReport(t, text+" "+fallback+"\n", map[string]SyntaxResult{
		text: {
			Entities: []EntitySpan{
				entitySpan(text, "Beta", "beta"),
				entitySpan(text, "Alpha", "alpha"),
			},
			NsubjSpan: &SyntaxSpan{Start: 14, End: 19},
		},
		fallback: {
			Entities: []EntitySpan{
				entitySpan(fallback, "Slack", "slack"),
				entitySpan(fallback, "Platform", "platform"),
			},
		},
	}, entityCapabilities(), entityVocabulary(t))
	got := report.Blocks[0].Sentences
	if got[0].PrimaryEntity != "Alpha" {
		t.Errorf("subject-aligned primary = %q, want Alpha", got[0].PrimaryEntity)
	}
	if got[1].PrimaryEntity != "Slack" {
		t.Errorf("fallback primary = %q, want first-mentioned Slack", got[1].PrimaryEntity)
	}
}

func TestEntityChurnSkipsEmptySentencesAndExcludesTooShortRates(t *testing.T) {
	t.Parallel()
	first, empty, last := "Alpha signals.", "A plain sentence.", "Beta responds."
	short := "Gamma starts."
	eligibleFirst, eligibleLast := "Alpha responds.", "Alpha continues."
	report := entityReport(t,
		first+" "+empty+" "+last+"\n\n"+short+"\n\n"+eligibleFirst+" "+eligibleLast+"\n",
		map[string]SyntaxResult{
			first:         {Entities: []EntitySpan{entitySpan(first, "Alpha", "alpha")}},
			last:          {Entities: []EntitySpan{entitySpan(last, "Beta", "beta")}},
			short:         {Entities: []EntitySpan{entitySpan(short, "Gamma", "gamma")}},
			eligibleFirst: {Entities: []EntitySpan{entitySpan(eligibleFirst, "Alpha", "alpha")}},
			eligibleLast:  {Entities: []EntitySpan{entitySpan(eligibleLast, "Alpha", "alpha")}},
		},
		entityCapabilities(), entityVocabulary(t))
	if got := report.Blocks[0].EntityLayerChurn; got.Transitions != 1 || got.TransitionRate != 1 || got.TransitionStatus != ChurnOK {
		t.Errorf("block with an empty middle sentence churn = %+v, want one transition and rate 1", got)
	}
	if got := report.Blocks[1].EntityLayerChurn; got.TransitionStatus != ChurnTooShort {
		t.Errorf("single entity-bearing sentence status = %q, want too short", got.TransitionStatus)
	}
	if got := report.EntityLayerChurn; got.TransitionStatus != ChurnOK || got.TransitionRate != 0.5 {
		t.Errorf("document transition rate = %+v, want mean of eligible block rates (1 and 0)", got)
	}
}

func TestEntityChurnWorstBlockTiesKeepFirst(t *testing.T) {
	t.Parallel()
	firstA, firstB := "Alpha responds.", "Beta follows."
	secondA, secondB := "Gamma responds.", "Delta follows."
	report := entityReport(t, firstA+" "+firstB+"\n\n"+secondA+" "+secondB+"\n", map[string]SyntaxResult{
		firstA:  {Entities: []EntitySpan{entitySpan(firstA, "Alpha", "alpha")}},
		firstB:  {Entities: []EntitySpan{entitySpan(firstB, "Beta", "beta")}},
		secondA: {Entities: []EntitySpan{entitySpan(secondA, "Gamma", "gamma")}},
		secondB: {Entities: []EntitySpan{entitySpan(secondB, "Delta", "delta")}},
	}, entityCapabilities(), entityVocabulary(t))
	metric := report.EntityLayerChurn
	if metric.DensestEntitiesBlock == nil || metric.DensestEntitiesBlock.Line != 1 {
		t.Errorf("densest block = %+v, want first block on line 1", metric.DensestEntitiesBlock)
	}
	if metric.MostTransitionsBlock == nil || metric.MostTransitionsBlock.Line != 1 {
		t.Errorf("most transitions block = %+v, want first block on line 1", metric.MostTransitionsBlock)
	}
}

func TestEntityChurnRequiresBothSyntaxCapabilities(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name string
		caps SyntaxCapabilities
		want string
	}{
		{
			name: "spaCy unavailable",
			caps: SyntaxCapabilities{
				Spacy:  SyntaxModelCapability{Reason: "spaCy model missing"},
				Gliner: SyntaxModelCapability{Available: true},
			},
			want: "spaCy: spaCy model missing",
		},
		{
			name: "GLiNER unavailable",
			caps: SyntaxCapabilities{
				Spacy:  SyntaxModelCapability{Available: true},
				Gliner: SyntaxModelCapability{Reason: "GLiNER weights missing"},
			},
			want: "GLiNER: GLiNER weights missing",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			report := entityReport(t, "Alpha runs.\n", nil, test.caps, entityVocabulary(t))
			if report.EntityLayerChurn.Available || !strings.Contains(report.EntityLayerChurn.Reason, test.want) {
				t.Fatalf("EntityLayerChurn = %+v, want unavailable reason containing %q", report.EntityLayerChurn, test.want)
			}
			if report.Blocks[0].EntityLayerChurn.Available {
				t.Errorf("block metric = %+v, want unavailable", report.Blocks[0].EntityLayerChurn)
			}
		})
	}
}

func TestEntityVocabularyMatchesLastWordPlurals(t *testing.T) {
	t.Parallel()
	vocab := entityVocabularyFromTOML(t, `
[entities]
"Knowledge Layer" = []
"Content Ingestion" = ["ingestion pipeline"]
"Message Bus" = ["message bus"]
"US" = []
`)
	text := "Knowledge Layers feed ingestion pipelines over message buses and uses stay separate."
	report := entityReport(t, text+"\n", map[string]SyntaxResult{
		text: {},
	}, entityCapabilities(), vocab)
	got := report.Blocks[0].Sentences[0].Entities
	want := []string{"Knowledge Layer", "Content Ingestion", "Message Bus"}
	if !equalStrings(got, want) {
		t.Fatalf("sentence entities = %v, want %v", got, want)
	}
}

func TestEntityGLiNERMapsNormalizedSpanThroughVocabularyAliases(t *testing.T) {
	t.Parallel()
	vocab := entityVocabularyFromTOML(t, `
[entities]
"Content Ingestion" = ["ingestion pipeline"]
`)
	first := "Content Ingestion starts."
	second := "The ingestion pipe continues."
	report := entityReport(t, first+" "+second+"\n", map[string]SyntaxResult{
		first: {},
		second: {
			Entities: []EntitySpan{
				{Text: "ingestion pipe", Normalized: "ingestion pipeline", Start: 4, End: 18, Score: 0.9},
			},
		},
	}, entityCapabilities(), vocab)
	if got := report.Blocks[0].Sentences[1].Entities; !equalStrings(got, []string{"Content Ingestion"}) {
		t.Fatalf("second sentence entities = %v, want [Content Ingestion]", got)
	}
	if got := report.Blocks[0].EntityLayerChurn; got.DistinctEntities != 1 || got.Transitions != 0 {
		t.Fatalf("block churn = %+v, want 1 distinct entity and 0 transitions", got)
	}
}

func TestEntityVocabularyMatchesFullUnicodeCaseFold(t *testing.T) {
	t.Parallel()
	vocab := entityVocabularyFromTOML(t, `
[entities]
"İstanbul" = []
`)
	source := "i\u0307stanbul arrives. İstanbul arrived. Istanbul is distinct.\n"
	report := entityReport(t, source, nil, entityCapabilities(), vocab)
	if got, want := len(report.Blocks[0].Sentences), 3; got != want {
		t.Fatalf("sentences = %d, want %d", got, want)
	}
	for i, want := range [][]string{
		{"İstanbul"},
		{"İstanbul"},
		{},
	} {
		if got := report.Blocks[0].Sentences[i].Entities; !equalStrings(got, want) {
			t.Errorf("sentence %d entities = %v, want %v", i, got, want)
		}
	}
	if got := report.Blocks[0].EntityLayerChurn.DistinctEntities; got != 1 {
		t.Fatalf("distinct entities = %d, want 1", got)
	}
}

func TestEntityChurnUsesFullUnicodeCaseFoldedIdentity(t *testing.T) {
	t.Parallel()
	vocab := entityVocabularyFromTOML(t, `
entity_ignore = []
[entities]
`)
	first := "İstanbul arrives."
	second := "i\u0307stanbul responds."
	third := "Istanbul differs."
	report := entityReport(t, first+" "+second+" "+third+"\n", map[string]SyntaxResult{
		first:  {Entities: []EntitySpan{entitySpan(first, "İstanbul", "İstanbul")}},
		second: {Entities: []EntitySpan{entitySpan(second, "i\u0307stanbul", "i\u0307stanbul")}},
		third:  {Entities: []EntitySpan{entitySpan(third, "Istanbul", "Istanbul")}},
	}, entityCapabilities(), vocab)
	if got := report.Blocks[0].EntityLayerChurn.DistinctEntities; got != 2 {
		t.Fatalf("distinct entities = %d, want 2", got)
	}
}

func TestEntityGLiNERMapsPythonCasefoldedName(t *testing.T) {
	t.Parallel()
	vocab := entityVocabularyFromTOML(t, `
[entities]
"İstanbul" = []
`)
	text := "Metropolis appears."
	report := entityReport(t, text+"\n", map[string]SyntaxResult{
		text: {
			Entities: []EntitySpan{
				entitySpan(text, "Metropolis", "i\u0307stanbul"),
			},
		},
	}, entityCapabilities(), vocab)
	if got := report.Blocks[0].Sentences[0].Entities; !equalStrings(got, []string{"İstanbul"}) {
		t.Fatalf("sentence entities = %v, want [İstanbul]", got)
	}
}

func TestEntityPluralMatchingRejectsFoldExpansionSuffix(t *testing.T) {
	t.Parallel()
	vocab := entityVocabularyFromTOML(t, `
[entities]
Gas = []
`)
	text := "Gaß routes traffic."
	direct := entityReport(t, text+"\n", map[string]SyntaxResult{text: {}}, entityCapabilities(), vocab)
	if got := direct.Blocks[0].Sentences[0].Entities; len(got) != 0 {
		t.Fatalf("direct entity matches = %v, want none", got)
	}

	gliner := entityReport(t, text+"\n", map[string]SyntaxResult{
		text: {
			Entities: []EntitySpan{
				entitySpan(text, "Gaß", "gass"),
			},
		},
	}, entityCapabilities(), vocab)
	if got := gliner.Blocks[0].Sentences[0].Entities; !equalStrings(got, []string{"gass"}) {
		t.Fatalf("GLiNER entity matches = %v, want uncanonicalized [gass]", got)
	}
}

func TestEntityGLiNERPluralUsesTextAfterDeterminerOnly(t *testing.T) {
	t.Parallel()
	vocab := entityVocabularyFromTOML(t, `
[entities]
Gas = []
"Maß" = []
`)
	tests := []struct {
		name       string
		text       string
		normalized string
	}{
		{name: "sharp S is not a gas plural", text: "The Gaß", normalized: "gass"},
		{name: "sharp S is not a measure plural", text: "The Masß", normalized: "masss"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := tt.text + " routes traffic."
			report := entityReport(t, source+"\n", map[string]SyntaxResult{
				source: {
					Entities: []EntitySpan{
						entitySpan(source, tt.text, tt.normalized),
					},
				},
			}, entityCapabilities(), vocab)
			if got := report.Blocks[0].Sentences[0].Entities; !equalStrings(got, []string{tt.normalized}) {
				t.Fatalf("sentence entities = %v, want [%s]", got, tt.normalized)
			}
		})
	}
}

func equalStrings(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}
