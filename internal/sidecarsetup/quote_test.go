package sidecarsetup_test

import (
	"testing"

	"github.com/AvogadroSG1/sesame-street-reader/internal/sidecarsetup"
)

// The expected commands are written out by hand from the quoting rules of the
// POSIX shell (a single quote ends the quoted text, so it is written '\”) and
// of PowerShell (a single quote or a typographic one doubles).
func TestRepairCommandQuotesForThePlatformShell(t *testing.T) {
	for _, tc := range []struct {
		name, goos, exe, root, want string
	}{
		{
			name: "unix plain paths",
			goos: "linux", exe: "/usr/local/bin/sesame-street-reader", root: "/home/ada/.local/share/sesame-street-reader",
			want: `'/usr/local/bin/sesame-street-reader' sidecar install --dir '/home/ada/.local/share/sesame-street-reader'`,
		},
		{
			name: "unix paths with spaces",
			goos: "darwin", exe: "/Applications/Sesame Street/sesame-street-reader", root: "/Users/ada lovelace/Library/Application Support/ssr",
			want: `'/Applications/Sesame Street/sesame-street-reader' sidecar install --dir '/Users/ada lovelace/Library/Application Support/ssr'`,
		},
		{
			name: "unix single quotes",
			goos: "linux", exe: "/opt/o'brien/ssr", root: "/data/it's here/ssr",
			want: `'/opt/o'\''brien/ssr' sidecar install --dir '/data/it'\''s here/ssr'`,
		},
		{
			name: "unix shell metacharacters stay literal",
			goos: "linux", exe: "/opt/$HOME/`id`/ssr", root: `/data/"x";echo *`,
			want: "'/opt/$HOME/`id`/ssr' sidecar install --dir '/data/\"x\";echo *'",
		},
		{
			name: "windows plain paths use the call operator",
			goos: "windows", exe: `C:\Tools\sesame-street-reader.exe`, root: `C:\Users\ada\AppData\Local\sesame-street-reader`,
			want: `& 'C:\Tools\sesame-street-reader.exe' sidecar install --dir 'C:\Users\ada\AppData\Local\sesame-street-reader'`,
		},
		{
			name: "windows paths with spaces",
			goos: "windows", exe: `C:\Program Files\Sesame Street\sesame-street-reader.exe`, root: `C:\Users\Ada Lovelace\AppData\Local\sesame-street-reader`,
			want: `& 'C:\Program Files\Sesame Street\sesame-street-reader.exe' sidecar install --dir 'C:\Users\Ada Lovelace\AppData\Local\sesame-street-reader'`,
		},
		{
			name: "windows single and typographic quotes double",
			goos: "windows", exe: `C:\o'brien\ssr.exe`, root: "C:\\it\u2019s\\\u2018x\u2019",
			want: "& 'C:\\o''brien\\ssr.exe' sidecar install --dir 'C:\\it\u2019\u2019s\\\u2018\u2018x\u2019\u2019'",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := sidecarsetup.RepairCommand(tc.goos, tc.exe, tc.root); got != tc.want {
				t.Errorf("RepairCommand =\n %s\nwant\n %s", got, tc.want)
			}
		})
	}
}
