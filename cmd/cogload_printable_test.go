package cmd

import "testing"

func TestPrintableReplacesControlAndFormatCharacters(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "plain text is unchanged", in: "Alpha beta", want: "Alpha beta"},
		{name: "ANSI escape is replaced", in: "\x1b[31mRed", want: "?[31mRed"},
		{name: "right-to-left override is replaced", in: "a\u202eb", want: "a?b"},
		{name: "zero-width joiner is kept", in: "a\u200db", want: "a\u200db"},
		{name: "zero-width space is replaced", in: "a\u200bb", want: "a?b"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := printable(tt.in); got != tt.want {
				t.Fatalf("printable(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
