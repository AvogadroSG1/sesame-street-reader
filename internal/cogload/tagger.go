package cogload

import (
	"fmt"
	"strings"
	"sync"
	"unicode"

	prosetag "github.com/jdkato/prose/v3/tag"
	prosetokenize "github.com/jdkato/prose/v3/tokenize"
)

// Tagger gives the tokens of one Sentence their part-of-speech tags. The text is
// the Sentence's Words joined by single spaces, with a placeholder for each Word
// that is not prose.
type Tagger interface {
	Tag(sentence string) []TaggedToken
}

// TaggedToken is a token of a tagged Sentence. Text is the token exactly as it
// appears in the text the tagger was given, and Tag is its part-of-speech tag.
type TaggedToken struct {
	Text string
	Tag  string
}

// placeholderText stands in for a Word that is not prose, so that the tagger
// reads it as one neutral token.
const placeholderText = "X"

// proseTagger tokenises and tags with the English model of prose.
type proseTagger struct {
	tokenizer *prosetokenize.Tokenizer
	tagger    *prosetag.Tagger
}

// Tag tokenises the sentence and tags the tokens. Every token's Text is a
// verbatim piece of the sentence.
func (p proseTagger) Tag(sentence string) []TaggedToken {
	tokens := p.tokenizer.Tokenize(sentence)
	p.tagger.TagTokens(tokens)
	tagged := make([]TaggedToken, len(tokens))
	for i, token := range tokens {
		tagged[i] = TaggedToken{Text: token.Text, Tag: token.Tag}
	}
	return tagged
}

// defaultTagger builds the English tagger the first time it is needed, and every
// Analyzer shares it. The model is embedded in the binary, so a failure to build
// it is a defect in the build, and it panics.
var defaultTagger = sync.OnceValue(func() Tagger {
	tagger, err := prosetag.New()
	if err != nil {
		panic(fmt.Sprintf("build the English tagger: %v", err))
	}
	return proseTagger{tokenizer: prosetokenize.New(), tagger: tagger}
})

// tagSentence sets the POS of each Word of kind word in a Sentence from the
// tagger. Each Word takes the tag of the first token aligned to it. A Word of
// another kind is only a placeholder for the tagger, so it keeps an empty POS. It
// reports false when the tokens cannot be aligned to the Words; then no Word is
// tagged, so none is a Nominalization.
func tagSentence(tagger Tagger, words []Word) bool {
	parts := make([]string, len(words))
	for i, word := range words {
		parts[i] = taggerText(word)
	}
	tags, ok := alignTags(parts, tagger.Tag(strings.Join(parts, " ")))
	if !ok {
		return false
	}
	for i := range words {
		if words[i].Kind == WordKindWord {
			words[i].POS = tags[i]
		}
	}
	return true
}

// taggerText is the text a Word is given to the tagger. A Word of kind word is
// its text, with every whitespace character made a plain space. Any other Word
// is the placeholder.
func taggerText(word Word) string {
	if word.Kind != WordKindWord {
		return placeholderText
	}
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return ' '
		}
		return r
	}, word.Text)
}

// alignTags returns one tag per part, given the tokens the tagger made from the
// parts joined by single spaces. It walks the text and the tokens together. A
// token must match the text where it starts, and must end inside the part it
// starts in. A part takes the tag of its first token. It reports false when the
// tokens do not cover the parts exactly, so that no tag is guessed.
func alignTags(parts []string, tokens []TaggedToken) ([]string, bool) {
	text := strings.Join(parts, " ")
	tags := make([]string, len(parts))
	pos, next := 0, 0 // pos is a byte offset into text; next indexes tokens
	for i, part := range parts {
		end := pos + len(part)
		first := true
		for pos < end {
			if text[pos] == ' ' {
				pos++
				continue
			}
			if next == len(tokens) {
				return nil, false
			}
			token := tokens[next]
			if token.Text == "" || !strings.HasPrefix(text[pos:], token.Text) || pos+len(token.Text) > end {
				return nil, false
			}
			if first {
				tags[i] = token.Tag
				first = false
			}
			pos += len(token.Text)
			next++
		}
		pos = end + 1 // skip the space that separates this part from the next
	}
	if next != len(tokens) {
		return nil, false
	}
	return tags, true
}

// WithTagger sets the part-of-speech tagger that gives each Word its POS. The
// default is the English tagger of prose. A nil Tagger leaves every POS empty, so
// no Word is a Nominalization.
func WithTagger(t Tagger) Option {
	return func(a *Analyzer) {
		a.tagger = t
	}
}
