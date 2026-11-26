package cogload

import (
	"bufio"
	"bytes"
	"compress/gzip"
	_ "embed"
	"fmt"
	"strings"
	"sync"
)

// The word lists are lowercase lemmas, one per line, gzip-compressed. Verbs are
// WordNet verbs and adjectives are WordNet adjectives, taken from the WordNet
// 3.0 lemma index in spacy-lookups-data. See NOTICE.
var (
	//go:embed data/verbs.txt.gz
	verbsList []byte
	//go:embed data/adjectives.txt.gz
	adjectivesList []byte
)

// baseClass is the part of speech a base form must have.
type baseClass uint8

const (
	classVerb baseClass = iota + 1
	classAdjective
	classVerbOrAdjective
)

// baseCandidate is one way to turn the stem of a noun into a base form. Either
// it adds a string to the stem, or, when undouble is set, it removes one of a
// doubled final consonant from the stem. The base form must then be of class.
type baseCandidate struct {
	add      string
	undouble bool
	class    baseClass
}

// suffixRule is one row of the base-word check. A lemma that ends in ends has
// its stem made by removing strip from its end, and each candidate is tried on
// that stem.
type suffixRule struct {
	ends       string
	strip      string
	candidates []baseCandidate
}

func verb(add string) baseCandidate {
	return baseCandidate{add: add, class: classVerb}
}

func adjective(add string) baseCandidate {
	return baseCandidate{add: add, class: classAdjective}
}

func verbOrAdjective(add string) baseCandidate {
	return baseCandidate{add: add, class: classVerbOrAdjective}
}

func undoubledVerb() baseCandidate {
	return baseCandidate{undouble: true, class: classVerb}
}

// rule returns a suffixRule whose stem removes the whole ending.
func rule(ends string, candidates ...baseCandidate) suffixRule {
	return suffixRule{ends: ends, strip: ends, candidates: candidates}
}

// baseRules is the base-word check, longest ending first. A lemma that matches
// a longer rule is tried against it before a shorter one, and falls through to
// the shorter rules when the longer one yields no accepted base. The "tion"
// row removes only "ion", so its stem keeps the "t" of "-tion".
var baseRules = []suffixRule{
	rule("ification", verb("ify")),
	rule("ization", verb("ize")),
	rule("isation", verb("ise")),
	rule("ability", adjective("able")),
	rule("ibility", adjective("ible")),
	rule("umption", verb("ume")),
	rule("anation", verb("ain")),
	rule("uction", verb("uce"), verb("uct")),
	rule("enance", verb("ain")),
	rule("ation", verb(""), verb("e"), verb("ate")),
	rule("ition", verb(""), verb("e"), verb("ish")),
	rule("ption", verb("be"), verb("pt")),
	rule("icity", adjective("ic")),
	rule("ivity", adjective("ive")),
	rule("osity", adjective("ous")),
	rule("ssion", verb("t"), verb("ss"), verb("d")),
	rule("iness", adjective("y")),
	{ends: "tion", strip: "ion", candidates: []baseCandidate{verbOrAdjective(""), verbOrAdjective("e")}},
	rule("sion", verb("d"), verb("de"), verb("se"), verb("t")),
	rule("ment", verb(""), verb("e")),
	rule("ance", verb(""), verb("e"), adjective("ant")),
	rule("ence", verb(""), verb("e"), adjective("ent")),
	rule("ness", adjective("")),
	rule("ture", verb("")),
	rule("ity", adjective(""), adjective("e")),
	rule("ure", verb(""), verb("e")),
	rule("ism", adjective("")),
	rule("ial", verb("y")),
	rule("al", verb(""), verb("e"), undoubledVerb()),
}

// nominalizationExceptionWords are nouns that a rule accepts but that are not
// nominalizations, in alphabetical order. The list is checked on the lemma (or on
// the part after the last hyphen) before the base-word check. The production,
// environment and business entries are plain nouns in engineering prose that the
// rules misread as nominalizations.
var nominalizationExceptionWords = []string{
	"apartment", "business", "capital", "caution", "comment", "connection", "department",
	"documentation", "element", "environment", "exception", "facility", "festival",
	"finance", "fraction", "information", "instance", "journal", "location", "lotion",
	"mansion", "metal", "mission", "moment", "motion", "nation", "notion", "opportunity",
	"option", "organisation", "organization", "partition", "passion", "pension", "portal",
	"portion", "position", "potion", "priority", "production", "question", "ration",
	"section", "security", "segment", "sequence", "session", "signal", "station", "total",
	"transaction", "version",
}

// nominalizationExceptions is nominalizationExceptionWords as a set.
var nominalizationExceptions = exceptionSet(nominalizationExceptionWords)

// exceptionSet returns the words as a set.
func exceptionSet(words []string) map[string]bool {
	set := make(map[string]bool, len(words))
	for _, word := range words {
		set[word] = true
	}
	return set
}

// minimumBaseLength is the length, in bytes, a base form needs.
const minimumBaseLength = 3

// baseLexicon holds the verbs and adjectives a base form may be.
type baseLexicon struct {
	verbs      map[string]bool
	adjectives map[string]bool
}

// defaultBaseLexicon reads the embedded word lists the first time they are
// needed. They are compiled into the binary, so a failure to read them is a
// defect in the build, and it panics.
var defaultBaseLexicon = sync.OnceValue(func() baseLexicon {
	verbs, err := readWordList(verbsList)
	if err != nil {
		panic(fmt.Sprintf("read the verb list: %v", err))
	}
	adjectives, err := readWordList(adjectivesList)
	if err != nil {
		panic(fmt.Sprintf("read the adjective list: %v", err))
	}
	return baseLexicon{verbs: verbs, adjectives: adjectives}
})

// readWordList decodes a gzip-compressed list of words, one per line.
func readWordList(data []byte) (map[string]bool, error) {
	zr, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer func() { _ = zr.Close() }() // the data is in memory, so closing cannot lose anything
	words := make(map[string]bool)
	scanner := bufio.NewScanner(zr)
	for scanner.Scan() {
		if word := strings.TrimSpace(scanner.Text()); word != "" {
			words[word] = true
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return words, nil
}

// hasBaseForm reports whether the lemma ends in a rule's ending and removing it
// gives a base form of the right class. A base form must be at least
// minimumBaseLength bytes long.
func hasBaseForm(lemma string, lexicon baseLexicon) bool {
	for _, r := range baseRules {
		if !strings.HasSuffix(lemma, r.ends) {
			continue
		}
		stem := lemma[:len(lemma)-len(r.strip)]
		for _, c := range r.candidates {
			base, ok := c.apply(stem)
			if ok && len(base) >= minimumBaseLength && lexicon.accepts(base, c.class) {
				return true
			}
		}
	}
	return false
}

// apply returns the base form a candidate makes from a stem. An undoubling
// candidate needs a stem that ends in a doubled consonant.
func (c baseCandidate) apply(stem string) (string, bool) {
	if !c.undouble {
		return stem + c.add, true
	}
	n := len(stem)
	if n < 2 || stem[n-1] != stem[n-2] || strings.ContainsRune("aeiou", rune(stem[n-1])) {
		return "", false
	}
	return stem[:n-1], true
}

// accepts reports whether word is in the list for class.
func (l baseLexicon) accepts(word string, class baseClass) bool {
	switch class {
	case classVerb:
		return l.verbs[word]
	case classAdjective:
		return l.adjectives[word]
	case classVerbOrAdjective:
		return l.verbs[word] || l.adjectives[word]
	}
	return false
}
