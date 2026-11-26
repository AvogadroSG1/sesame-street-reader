package cogload

import (
	"fmt"
	"strings"
	"sync"

	golem "github.com/aaaton/golem/v4"
	"github.com/aaaton/golem/v4/dicts/en"
)

// Lemmatizer gives the base form of an English word. The word is lowercase. An
// empty result means the lemmatizer does not know the word, and the word keeps
// its lowercase text as its lemma.
type Lemmatizer interface {
	Lemma(word string) string
}

// golemLemmatizer adapts a golem lemmatizer to the Lemmatizer interface.
type golemLemmatizer struct {
	lemmatizer *golem.Lemmatizer
}

// keptLemmas are common function words that golem merges with another word,
// such as "as" with "a" or "more" with "many". Each keeps its own lemma, so
// that merging does not lower the MTLD of every document. The map is checked
// before the dictionary.
var keptLemmas = map[string]string{
	"as":    "as",
	"more":  "more",
	"most":  "most",
	"less":  "less",
	"least": "least",
	"these": "these",
	"those": "those",
}

// Lemma returns the base form of a lowercase word. A word in keptLemmas keeps its
// own form. Any other word takes the dictionary's base form, or is returned
// unchanged when the dictionary does not hold it.
func (g golemLemmatizer) Lemma(word string) string {
	if lemma, ok := keptLemmas[word]; ok {
		return lemma
	}
	return g.lemmatizer.LemmaLower(word)
}

// defaultLemmatizer builds the English lemmatizer the first time it is needed,
// and every Analyzer shares it. Building it decodes the embedded dictionary, which
// takes a noticeable part of a second, so it is built once per process. The
// dictionary is embedded in the binary, so a failure to build it is a defect in
// the build, and it panics.
var defaultLemmatizer = sync.OnceValue(func() Lemmatizer {
	lemmatizer, err := golem.New(en.New())
	if err != nil {
		panic(fmt.Sprintf("build the English lemmatizer: %v", err))
	}
	return golemLemmatizer{lemmatizer: lemmatizer}
})

// lemmaOf returns the lemma of a Word of kind word from its lowercase text. A
// possessive "'s" is removed before the lookup, so "dog's" is looked up as "dog".
// A word the lemmatizer does not know keeps its lowercase text.
func lemmaOf(lemmatizer Lemmatizer, lower string) string {
	base := strings.TrimSuffix(lower, "'s")
	if base == "" {
		base = lower
	}
	if lemmatizer == nil {
		return base
	}
	if lemma := lemmatizer.Lemma(base); lemma != "" {
		return lemma
	}
	return base
}
