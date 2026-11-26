package cogload

import (
	"math"
	"strconv"
	"strings"
	"testing"
)

// types returns the types of the words, each a single letter given in order.
func types(words ...string) []string {
	return words
}

// repeatType returns the same type n times.
func repeatType(t string, n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = t
	}
	return out
}

func TestMTLDFactorsHandWorked(t *testing.T) {
	t.Parallel()
	// The partial factor of a leftover with ratio r is (1 - r) / 0.28.
	partialOfThreeOfFour := (1 - 3.0/4.0) / (1 - 0.72)
	tests := []struct {
		name  string
		types []string
		want  float64
	}{
		{
			// The factor completes at the last word, so no partial factor is added.
			name:  "factor completes exactly at the end",
			types: types("a", "b", "a"),
			want:  1,
		},
		{
			// The ratio falls to 1/2 at the second a, one factor completes, and the
			// leftover b, c is all distinct, so its partial factor is 0.
			name:  "completed factor and an all-distinct leftover",
			types: types("a", "a", "b", "c"),
			want:  1,
		},
		{
			// Four distinct types never drop below 0.72 until the end, where the
			// three distinct types of the leftover give a partial factor.
			name:  "partial factor only",
			types: types("a", "b", "c", "a"),
			want:  partialOfThreeOfFour,
		},
		{
			// Each pair of the same type completes a factor.
			name:  "single repeated type",
			types: repeatType("a", 100),
			want:  50,
		},
		{
			name:  "all types distinct has no factors",
			types: types("a", "b", "c", "d"),
			want:  0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := mtldFactors(tt.types); math.Abs(got-tt.want) > 1e-12 {
				t.Fatalf("mtldFactors(%v) = %v, want %v", tt.types, got, tt.want)
			}
		})
	}
}

func TestMTLDRatioOfExactlyThresholdDoesNotComplete(t *testing.T) {
	t.Parallel()
	// Eighteen distinct types in the first 25 words give a ratio of exactly 0.72,
	// which is not below 0.72, so no factor completes there. The 26th word is new
	// and the leftover of 26 words holds 19 types.
	var sequence []string
	for i := 1; i <= 18; i++ {
		sequence = append(sequence, "w"+strconv.Itoa(i))
	}
	for i := 1; i <= 7; i++ {
		sequence = append(sequence, "w"+strconv.Itoa(i))
	}
	sequence = append(sequence, "w19")
	want := (1 - 19.0/26.0) / (1 - 0.72)
	if got := mtldFactors(sequence); math.Abs(got-want) > 1e-12 {
		t.Fatalf("mtldFactors() = %v, want %v: a ratio of exactly 0.72 must not complete a factor", got, want)
	}
}

func TestMTLDValueAveragesForwardAndBackward(t *testing.T) {
	t.Parallel()
	// Forward, [a a b c] has one factor, so 4 / 1 = 4. Backward, [c b a a] has
	// a leftover of three types in four words, so 4 / (0.25 / 0.28) = 4.48. The
	// value is their mean.
	got, ok := mtldValue(types("a", "a", "b", "c"))
	if !ok {
		t.Fatal("mtldValue() is undefined, want a value")
	}
	if want := (4 + 4.48) / 2; math.Abs(got-want) > 1e-9 {
		t.Fatalf("mtldValue() = %v, want %v", got, want)
	}
}

func TestMTLDValueIsUndefinedWhenEveryTypeIsDistinct(t *testing.T) {
	t.Parallel()
	if _, ok := mtldValue(types("a", "b", "c")); ok {
		t.Fatal("mtldValue() reports a value for all-distinct types, want undefined")
	}
}

func TestMeasureMTLDStatuses(t *testing.T) {
	t.Parallel()
	distinct := make([]string, 100)
	for i := range distinct {
		distinct[i] = "t" + strconv.Itoa(i)
	}
	tests := []struct {
		name  string
		types []string
		want  MTLD
	}{
		{
			name:  "99 eligible words is too short",
			types: repeatType("a", 99),
			want:  MTLD{Status: MTLDTooShort, EligibleWords: 99},
		},
		{
			name:  "no eligible words is too short",
			types: nil,
			want:  MTLD{Status: MTLDTooShort},
		},
		{
			name:  "100 distinct types are undefined",
			types: distinct,
			want:  MTLD{Status: MTLDUndefined, EligibleWords: 100},
		},
		{
			name:  "100 of one type is ok",
			types: repeatType("a", 100),
			want:  MTLD{Status: MTLDOK, Value: 2, EligibleWords: 100},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := measureMTLD(tt.types); got != tt.want {
				t.Fatalf("measureMTLD() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

// TestMTLDTypeOfEachKind checks which Words take part in MTLD and what type each
// one counts as.
func TestMTLDTypeOfEachKind(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		word     Word
		wantType string
		wantOK   bool
	}{
		{name: "ordinary word is its lemma", word: Word{Kind: WordKindWord, Lower: "lakes", Lemma: "lake"}, wantType: "lake", wantOK: true},
		{name: "canonical term wins over the lemma", word: Word{Kind: WordKindWord, Lower: "fail over", Lemma: "fail over", Canonical: "failover"}, wantType: "failover", wantOK: true},
		{name: "identifier takes no part", word: Word{Kind: WordKindIdentifier, Lower: "us-east-1"}, wantOK: false},
		{name: "code takes no part", word: Word{Kind: WordKindCode, Lower: "retry()"}, wantOK: false},
		{name: "number takes no part", word: Word{Kind: WordKindNumber, Lower: "42"}, wantOK: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, ok := mtldType(tt.word)
			if ok != tt.wantOK || got != tt.wantType {
				t.Fatalf("mtldType() = %q, %v; want %q, %v", got, ok, tt.wantType, tt.wantOK)
			}
		})
	}
}

// TestOneHundredFiftyThousandWordsStayFast guards the cost of a long document, which
// includes lemmatizing every Word and measuring MTLD for the Document and for
// each Section.
func TestOneHundredFiftyThousandWordsStayFast(t *testing.T) {
	const total = 150000
	var report Report
	assertNoQuadraticGrowth(t, total/4, func(n int) error {
		r, err := Analyze(mtldDocument(n))
		if n == total {
			report = r
		}
		return err
	})
	if report.Words != total {
		t.Fatalf("Words = %d, want %d", report.Words, total)
	}
	if report.MTLD.Status != MTLDOK || report.MTLD.EligibleWords != total {
		t.Fatalf("MTLD = %+v, want ok over %d eligible Words", report.MTLD, total)
	}
}

// mtldDocument returns a Document of n Words with a Sentence every ten Words and a
// paragraph every fifty.
func mtldDocument(n int) []byte {
	var b strings.Builder
	for i := range n {
		b.WriteString(lexicalWord((i * 7919) % 4000))
		switch {
		case (i+1)%50 == 0:
			b.WriteString(".\n\n")
		case (i+1)%10 == 0:
			b.WriteString(". ")
		default:
			b.WriteByte(' ')
		}
	}
	return []byte(b.String())
}

// lexicalWord returns a distinct lowercase word of letters for index n in a
// lexicon of a few thousand words.
func lexicalWord(n int) string {
	var letters []byte
	for {
		letters = append(letters, byte('a'+n%26))
		n /= 26
		if n == 0 {
			break
		}
	}
	return "x" + string(letters)
}
