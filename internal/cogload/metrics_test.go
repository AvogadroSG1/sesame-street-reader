package cogload

import "testing"

func TestMeanSentenceLengthOfCounts(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		words     int
		sentences int
		want      float64
	}{
		{name: "no sentences is zero", words: 0, sentences: 0, want: 0},
		{name: "words without sentences is still zero", words: 5, sentences: 0, want: 0},
		{name: "one sentence", words: 4, sentences: 1, want: 4},
		{name: "exact division", words: 6, sentences: 2, want: 3},
		{name: "fractional mean", words: 19, sentences: 5, want: 3.8},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := meanSentenceLength(tt.words, tt.sentences); got != tt.want {
				t.Fatalf("meanSentenceLength(%d, %d) = %v, want %v", tt.words, tt.sentences, got, tt.want)
			}
		})
	}
}

func TestMeanSentenceLengthOfDocumentAndSections(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		source   string
		document float64
		sections []float64
	}{
		{
			name:     "empty document has one untitled section of zero",
			source:   "",
			document: 0,
			sections: []float64{0},
		},
		{
			name:     "heading with no prose has a zero section",
			source:   "# Alpha\n",
			document: 0,
			sections: []float64{0},
		},
		{
			name:     "one sentence of four words",
			source:   "One two three four.\n",
			document: 4,
			sections: []float64{4},
		},
		{
			name:     "two sentences share one mean",
			source:   "One two. Three four five six.\n",
			document: 3,
			sections: []float64{3},
		},
		{
			name:     "document is total words over total sentences",
			source:   "Intro here.\n\n# Alpha\n\nOne two three four five six. One two three four.\n",
			document: 4,
			sections: []float64{2, 5},
		},
		{
			name:     "list items count as sentences of their own section",
			source:   "# Beta\n\n- One two three\n",
			document: 3,
			sections: []float64{3},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			report, err := Analyze([]byte(tt.source))
			if err != nil {
				t.Fatalf("Analyze() error = %v", err)
			}
			if got := report.MeanSentenceLength(); got != tt.document {
				t.Errorf("document mean = %v, want %v", got, tt.document)
			}
			if len(report.Sections) != len(tt.sections) {
				t.Fatalf("got %d sections, want %d", len(report.Sections), len(tt.sections))
			}
			for i, want := range tt.sections {
				if got := report.Sections[i].MeanSentenceLength(); got != want {
					t.Errorf("section %d mean = %v, want %v", i, got, want)
				}
			}
		})
	}
}
