// Command gen-syllable-data compacts NLTK's cmudict corpus into the syllable
// table embedded by internal/textstat/syllable.
//
// The input is the NLTK corpus file (nltk_data/corpora/cmudict/cmudict), whose
// lines look like "ABACUS 1 AE1 B AH0 K AH0 S". textstat loads that file through
// NLTK, so this generator follows NLTK's reader exactly: the word is the first
// field lower-cased, the phones start at the third field, and the first
// pronunciation of each word wins. Each output line is "word<TAB>syllables",
// where syllables counts the phones whose final character is a digit, which is
// how textstat counts vowels.
//
// Usage:
//
//	go run ./scripts/gen-syllable-data -in path/to/cmudict -out internal/textstat/syllable/data/cmudict.tsv.gz
package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"strconv"
	"strings"
	"unicode"
)

func main() {
	inPath := flag.String("in", "", "path to NLTK's cmudict corpus file (required)")
	outPath := flag.String("out", "", "path to the gzipped output table (required)")
	flag.Parse()
	if *inPath == "" || *outPath == "" {
		flag.Usage()
		os.Exit(2)
	}

	if err := run(*inPath, *outPath); err != nil {
		log.Fatal(err)
	}
}

func run(inPath, outPath string) error {
	in, err := os.Open(inPath)
	if err != nil {
		return fmt.Errorf("open input: %w", err)
	}
	defer func() { _ = in.Close() }() // read-only input; close cannot lose data

	table, err := buildTable(in)
	if err != nil {
		return err
	}

	var buf bytes.Buffer
	zw, err := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	if err != nil {
		return fmt.Errorf("gzip writer: %w", err)
	}
	if _, err := io.WriteString(zw, table); err != nil {
		return fmt.Errorf("write table: %w", err)
	}
	if err := zw.Close(); err != nil {
		return fmt.Errorf("close gzip: %w", err)
	}
	if err := os.WriteFile(outPath, buf.Bytes(), 0o644); err != nil {
		return fmt.Errorf("write output: %w", err)
	}
	return nil
}

// buildTable mirrors nltk.corpus.reader.cmudict.read_cmudict_block: blank lines
// are skipped and the first entry per word is kept, in file order.
func buildTable(r io.Reader) (string, error) {
	var out strings.Builder
	seen := map[string]bool{}
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) == 0 {
			continue
		}
		word := strings.ToLower(fields[0])
		if seen[word] {
			continue
		}
		seen[word] = true

		var phones []string
		if len(fields) > 2 {
			phones = fields[2:]
		}
		out.WriteString(word)
		out.WriteByte('\t')
		out.WriteString(strconv.Itoa(countVowelPhones(phones)))
		out.WriteByte('\n')
	}
	if err := scanner.Err(); err != nil {
		return "", fmt.Errorf("scan input: %w", err)
	}
	return out.String(), nil
}

// countVowelPhones counts phones whose final character is an ASCII digit,
// matching Python's p[-1].isdigit() for CMUdict's ASCII phone set.
func countVowelPhones(phones []string) int {
	count := 0
	for _, phone := range phones {
		last := rune(phone[len(phone)-1])
		if unicode.IsDigit(last) {
			count++
		}
	}
	return count
}
