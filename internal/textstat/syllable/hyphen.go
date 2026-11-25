package syllable

import (
	"bufio"
	_ "embed"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"
)

// hyphenLeftMin and hyphenRightMin are Pyphen's defaults (left=2, right=2),
// which textstat relies on through Pyphen("en_US").
const (
	hyphenLeftMin  = 2
	hyphenRightMin = 2
)

//go:embed data/hyph_en_US.dic
var hyphDic string

var (
	hyphOnce sync.Once
	hyphDict *hyphDictionary
)

// hyphPattern is one Liang pattern: the pattern values start at offset within
// the matched substring.
type hyphPattern struct {
	offset int
	values []int
}

type hyphDictionary struct {
	patterns map[string]hyphPattern
	maxLen   int
}

var (
	hexEscape       = regexp.MustCompile(`\^\^([0-9a-f]{2})`)
	ignoredPrefixes = []string{"%", "#", "LEFTHYPHENMIN", "RIGHTHYPHENMIN", "COMPOUNDLEFTHYPHENMIN", "COMPOUNDRIGHTHYPHENMIN"}
)

// Positions returns the hyphenation points textstat would see for word,
// after Pyphen's left/right minimums are applied. Each point is the number of
// characters before the break, as Pyphen.positions reports it.
func Positions(word string) []int {
	hyphOnce.Do(loadHyph)
	points := hyphDict.positions(word)
	// Pyphen.positions filters with len(word), the original (not lower-cased) length.
	right := utf8.RuneCountInString(word) - hyphenRightMin
	kept := points[:0]
	for _, p := range points {
		if hyphenLeftMin <= p && p <= right {
			kept = append(kept, p)
		}
	}
	return kept
}

// loadHyph panics on a malformed embedded dictionary; see loadCMUDict.
func loadHyph() {
	dict, err := parseHyphDictionary(hyphDic)
	if err != nil {
		panic(fmt.Sprintf("syllable: parse embedded hyphenation dictionary: %v", err))
	}
	hyphDict = dict
}

// parseHyphDictionary ports pyphen.HyphDict.__init__ for OpenOffice/Hunspell
// hyph_*.dic files. Nonstandard hyphen alternatives ("/change,index,cut") only
// affect the data attached to a break, never its position, so the alternative
// is dropped after its digit is read.
func parseHyphDictionary(text string) (*hyphDictionary, error) {
	dict := &hyphDictionary{patterns: map[string]hyphPattern{}}
	scanner := bufio.NewScanner(strings.NewReader(text))
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	first := true
	for scanner.Scan() {
		if first {
			// The first line names the encoding; the file is always UTF-8.
			first = false
			continue
		}
		pattern := strings.TrimSpace(scanner.Text())
		if pattern == "" || hasIgnoredPrefix(pattern) {
			continue
		}
		pattern = hexEscape.ReplaceAllStringFunc(pattern, unescapeHex)
		if strings.Contains(pattern, "/") && strings.Contains(pattern, "=") {
			pattern, _, _ = strings.Cut(pattern, "/")
		}
		tags, values := parsePatternTags(pattern)
		if allZero(values) {
			continue
		}
		start, end := 0, len(values)
		for values[start] == 0 {
			start++
		}
		for values[end-1] == 0 {
			end--
		}
		key := strings.Join(tags, "")
		dict.patterns[key] = hyphPattern{offset: start, values: values[start:end]}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read hyphenation dictionary: %w", err)
	}
	if len(dict.patterns) == 0 {
		return nil, fmt.Errorf("hyphenation dictionary has no patterns")
	}
	for key := range dict.patterns {
		if n := utf8.RuneCountInString(key); n > dict.maxLen {
			dict.maxLen = n
		}
	}
	return dict, nil
}

func hasIgnoredPrefix(pattern string) bool {
	for _, prefix := range ignoredPrefixes {
		if strings.HasPrefix(pattern, prefix) {
			return true
		}
	}
	return false
}

// unescapeHex turns a Pyphen-style "^^hh" escape into its character. The regex
// only matches two hex digits, so parsing cannot fail; the match is returned
// unchanged if it somehow does.
func unescapeHex(match string) string {
	value, err := strconv.ParseUint(match[2:], 16, 8)
	if err != nil {
		return match
	}
	return string(rune(value))
}

// parsePatternTags splits a pattern such as "a1b2c" into its letters (tags) and
// the digit that precedes each one. It mirrors pyphen's
// re.findall(r'(\d?)(\D?)') including the trailing empty match, which is why
// there is one more value than letters.
func parsePatternTags(pattern string) ([]string, []int) {
	runes := []rune(pattern)
	var tags []string
	var values []int
	for i := 0; i < len(runes); {
		value := 0
		if isASCIIDigit(runes[i]) {
			value = int(runes[i] - '0')
			i++
		}
		tag := ""
		if i < len(runes) && !isASCIIDigit(runes[i]) {
			tag = string(runes[i])
			i++
		}
		tags = append(tags, tag)
		values = append(values, value)
	}
	tags = append(tags, "")
	values = append(values, 0)
	return tags, values
}

func isASCIIDigit(r rune) bool {
	return r >= '0' && r <= '9'
}

func allZero(values []int) bool {
	for _, v := range values {
		if v != 0 {
			return false
		}
	}
	return true
}

// positions ports pyphen.HyphDict.positions. Word is lower-cased first, matching
// Pyphen's behavior.
func (d *hyphDictionary) positions(word string) []int {
	lowered := strings.ToLower(word)
	pointed := []rune("." + lowered + ".")
	references := make([]int, len(pointed)+1)
	for i := 0; i < len(pointed)-1; i++ {
		stop := min(i+d.maxLen, len(pointed)) + 1
		for j := i + 1; j < stop; j++ {
			pattern, ok := d.patterns[string(pointed[i:j])]
			if !ok {
				continue
			}
			base := i + pattern.offset
			for t, v := range pattern.values {
				idx := base + t
				if idx < len(references) && v > references[idx] {
					references[idx] = v
				}
			}
		}
	}
	var points []int
	for i, ref := range references {
		if ref%2 == 1 {
			points = append(points, i-1)
		}
	}
	return points
}
