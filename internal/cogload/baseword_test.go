package cogload

import (
	"slices"
	"strings"
	"testing"
)

// fakeLexicon returns a lexicon holding the given verbs and adjectives.
func fakeLexicon(verbs, adjectives []string) baseLexicon {
	lexicon := baseLexicon{verbs: map[string]bool{}, adjectives: map[string]bool{}}
	for _, verb := range verbs {
		lexicon.verbs[verb] = true
	}
	for _, adjective := range adjectives {
		lexicon.adjectives[adjective] = true
	}
	return lexicon
}

// candidateLexicon holds every base form the rules make from lemma, as verbs and
// as adjectives. A lemma that the base check rejects under this lexicon has no
// rule that fits it, so an exception is the only reason for the rejection.
func candidateLexicon(lemma string) baseLexicon {
	lexicon := fakeLexicon(nil, nil)
	for _, r := range baseRules {
		if !strings.HasSuffix(lemma, r.ends) {
			continue
		}
		stem := lemma[:len(lemma)-len(r.strip)]
		for _, c := range r.candidates {
			if base, ok := c.apply(stem); ok {
				lexicon.verbs[base] = true
				lexicon.adjectives[base] = true
			}
		}
	}
	return lexicon
}

func TestBaseRulesAreOrderedLongestEndingFirst(t *testing.T) {
	t.Parallel()
	for i := 1; i < len(baseRules); i++ {
		if len(baseRules[i].ends) > len(baseRules[i-1].ends) {
			t.Fatalf("rule %q comes after the shorter rule %q", baseRules[i].ends, baseRules[i-1].ends)
		}
	}
}

// TestBaseCheckEachRule takes one lemma per rule. The base form it names is
// accepted when it is in the right list, and rejected from an empty lexicon.
func TestBaseCheckEachRule(t *testing.T) {
	t.Parallel()
	tests := []struct {
		rule, lemma, base, class string
	}{
		{"ification", "classification", "classify", "verb"},
		{"ization", "organization", "organize", "verb"},
		{"isation", "realisation", "realise", "verb"},
		{"ability", "scalability", "scalable", "adjective"},
		{"ibility", "possibility", "possible", "adjective"},
		{"umption", "assumption", "assume", "verb"},
		{"umption", "consumption", "consume", "verb"},
		{"anation", "explanation", "explain", "verb"},
		{"enance", "maintenance", "maintain", "verb"},
		{"uction", "construction", "construct", "verb"},
		{"ation", "creation", "create", "verb"},
		{"ition", "abolition", "abolish", "verb"},
		{"ption", "description", "describe", "verb"},
		{"icity", "publicity", "public", "adjective"},
		{"ivity", "activity", "active", "adjective"},
		{"osity", "curiosity", "curious", "adjective"},
		{"ssion", "discussion", "discuss", "verb"},
		{"iness", "happiness", "happy", "adjective"},
		{"tion", "action", "act", "either"},
		{"sion", "expansion", "expand", "verb"},
		{"ment", "requirement", "require", "verb"},
		{"ment", "deployment", "deploy", "verb"},
		{"ance", "acceptance", "accept", "verb"},
		{"ance", "tolerance", "tolerant", "adjective"},
		{"ence", "dependence", "depend", "verb"},
		{"ence", "absence", "absent", "adjective"},
		{"ness", "awareness", "aware", "adjective"},
		{"ity", "fluidity", "fluid", "adjective"},
		{"ture", "mixture", "mix", "verb"},
		{"ure", "failure", "fail", "verb"},
		{"ure", "creature", "create", "verb"},
		{"ism", "realism", "real", "adjective"},
		{"ial", "denial", "deny", "verb"},
		{"al", "approval", "approve", "verb"},
		{"al", "referral", "refer", "verb"},
	}
	for _, tt := range tests {
		t.Run(tt.rule+"/"+tt.lemma, func(t *testing.T) {
			t.Parallel()
			if hasBaseForm(tt.lemma, baseLexicon{}) {
				t.Errorf("%q has a base form in an empty lexicon", tt.lemma)
			}
			var verbs, adjectives []string
			switch tt.class {
			case "verb":
				verbs = []string{tt.base}
			case "adjective":
				adjectives = []string{tt.base}
			case "either":
				verbs = []string{tt.base}
			}
			if !hasBaseForm(tt.lemma, fakeLexicon(verbs, adjectives)) {
				t.Errorf("%q with base %q (%s) is rejected", tt.lemma, tt.base, tt.class)
			}
			if tt.class == "either" && !hasBaseForm(tt.lemma, fakeLexicon(nil, []string{tt.base})) {
				t.Errorf("%q with base %q as an adjective is rejected", tt.lemma, tt.base)
			}
		})
	}
}

func TestBaseCheckRejectsWithoutAFittingBase(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, lemma string
		lexicon     baseLexicon
	}{
		{"base shorter than three letters", "prism", fakeLexicon(nil, []string{"pr"})},
		{"base not in any list", "parliament", fakeLexicon([]string{"parliam"}, nil)},
		{"no rule ends the lemma", "table", fakeLexicon([]string{"tabl"}, nil)},
		{"adjective base offered as a verb", "scalability", fakeLexicon([]string{"scalable"}, nil)},
		{"verb base offered as an adjective", "failure", fakeLexicon(nil, []string{"fail"})},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if hasBaseForm(tt.lemma, tt.lexicon) {
				t.Errorf("hasBaseForm(%q) = true, want false", tt.lemma)
			}
		})
	}
}

func TestUndoublingNeedsADoubledConsonant(t *testing.T) {
	t.Parallel()
	undouble := undoubledVerb()
	tests := []struct {
		stem, want string
		ok         bool
	}{
		{"referr", "refer", true},
		{"refer", "", false},
		{"boo", "", false},
		{"r", "", false},
	}
	for _, tt := range tests {
		got, ok := undouble.apply(tt.stem)
		if ok != tt.ok || got != tt.want {
			t.Errorf("apply(%q) = %q, %v; want %q, %v", tt.stem, got, ok, tt.want, tt.ok)
		}
	}
}

// TestNoImplicitIcationRule checks that "-ication" is not turned into "-y": a
// base form only the "-ication" to "-y" reading would give is rejected.
func TestNoImplicitIcationRule(t *testing.T) {
	t.Parallel()
	if hasBaseForm("application", fakeLexicon([]string{"apply"}, nil)) {
		t.Error(`hasBaseForm("application") accepts "apply", so "-ication" became "-y"`)
	}
}

// TestExceptionsAreNeverNominalizations checks every entry of the exception list
// against a lexicon that accepts every base the rules can make, so only the
// exception list rejects it.
func TestExceptionsAreNeverNominalizations(t *testing.T) {
	t.Parallel()
	if !slices.IsSorted(nominalizationExceptionWords) {
		t.Fatal("nominalizationExceptionWords is not in alphabetical order")
	}
	if len(nominalizationExceptions) != len(nominalizationExceptionWords) {
		t.Fatalf("%d set entries for %d listed exceptions; the list has duplicates", len(nominalizationExceptions), len(nominalizationExceptionWords))
	}
	for _, lemma := range nominalizationExceptionWords {
		t.Run(lemma, func(t *testing.T) {
			t.Parallel()
			lexicon := candidateLexicon(lemma)
			if !hasBaseForm(lemma, lexicon) {
				t.Fatalf("the base check accepts %q under its own candidates, so the exception is untested", lemma)
			}
			word := Word{Text: lemma, Lower: lemma, Kind: WordKindWord, Lemma: lemma, POS: "NN"}
			if isNominalCandidate(word, lexicon) {
				t.Errorf("%q is a nominalization candidate, want an exception", lemma)
			}
		})
	}
}

// TestBaseWordListsLoad checks the embedded lists against the sizes they were
// taken from: 8,700 verbs and 20,993 adjectives.
func TestBaseWordListsLoad(t *testing.T) {
	t.Parallel()
	lexicon := defaultBaseLexicon()
	if len(lexicon.verbs) < 8000 || len(lexicon.adjectives) < 20000 {
		t.Fatalf("loaded %d verbs and %d adjectives, want about 8,700 and 20,993", len(lexicon.verbs), len(lexicon.adjectives))
	}
	for _, lemma := range []string{"decision", "deployment", "scalability", "requirement", "awareness", "approval", "failure", "referral"} {
		if !hasBaseForm(lemma, lexicon) {
			t.Errorf("hasBaseForm(%q) with the embedded lists = false, want true", lemma)
		}
	}
	for _, lemma := range []string{"prism", "sentence", "parliament", "structure"} {
		if hasBaseForm(lemma, lexicon) {
			t.Errorf("hasBaseForm(%q) with the embedded lists = true, want false", lemma)
		}
	}
}
