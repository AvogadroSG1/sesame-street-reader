// Package syllable provides the pronunciation and hyphenation data that
// textstat uses to count syllables for English text.
package syllable

import (
	"bufio"
	"bytes"
	"compress/gzip"
	_ "embed"
	"fmt"
	"io"
	"strconv"
	"strings"
	"sync"
)

//go:embed data/cmudict.tsv.gz
var cmudictGz []byte

var (
	cmudictOnce sync.Once
	cmudictMap  map[string]int
)

// CMUDictSyllables returns the syllable count of the first CMUdict
// pronunciation of word (lower-cased by the caller), and whether the word is
// in the dictionary. A dictionary entry with no phones reports zero syllables,
// as textstat does.
func CMUDictSyllables(word string) (int, bool) {
	cmudictOnce.Do(loadCMUDict)
	count, ok := cmudictMap[word]
	return count, ok
}

// loadCMUDict panics on a malformed embedded table: the table is a build input,
// so corruption is a defect caught by the package tests, not a runtime error.
func loadCMUDict() {
	zr, err := gzip.NewReader(bytes.NewReader(cmudictGz))
	if err != nil {
		panic(fmt.Sprintf("syllable: open embedded cmudict: %v", err))
	}
	defer func() { _ = zr.Close() }() // reading a fully buffered table; close cannot lose data

	table, err := parseCMUDict(zr)
	if err != nil {
		panic(fmt.Sprintf("syllable: parse embedded cmudict: %v", err))
	}
	cmudictMap = table
}

// parseCMUDict reads the "word<TAB>syllables" table produced by
// scripts/gen-syllable-data.
func parseCMUDict(r io.Reader) (map[string]int, error) {
	table := map[string]int{}
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for line := 1; scanner.Scan(); line++ {
		word, count, found := strings.Cut(scanner.Text(), "\t")
		if !found {
			return nil, fmt.Errorf("cmudict line %d: missing tab separator", line)
		}
		n, err := strconv.Atoi(count)
		if err != nil {
			return nil, fmt.Errorf("cmudict line %d: %w", line, err)
		}
		table[word] = n
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read cmudict: %w", err)
	}
	return table, nil
}
