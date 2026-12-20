package grants_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/AvogadroSG1/sesame-street-reader/internal/grants"
)

// ParseArgs expectations come from decision 16 (folder arguments) and its
// verification table in decision 13.
func TestParseArgs(t *testing.T) {
	for _, tc := range []struct {
		name    string
		args    []string
		want    grants.Folders
		help    bool
		wantErr string // empty means success
	}{
		{name: "neither list", args: nil, want: grants.Folders{}},
		{name: "read-only with a space and a second path", args: []string{"--read-only", "/Team Docs", "/notes"},
			want: grants.Folders{ReadOnly: []string{"/Team Docs", "/notes"}}},
		{name: "writable alone", args: []string{"--writable", "/Team Drafts"},
			want: grants.Folders{Writable: []string{"/Team Drafts"}}},
		{name: "both lists", args: []string{"--read-only", "/Team Docs", "--writable", "/Team Drafts"},
			want: grants.Folders{ReadOnly: []string{"/Team Docs"}, Writable: []string{"/Team Drafts"}}},
		{name: "repeated markers append in order",
			args: []string{"--read-only", "/a b", "--writable", "/w", "--read-only", "/c", "/d e"},
			want: grants.Folders{ReadOnly: []string{"/a b", "/c", "/d e"}, Writable: []string{"/w"}}},
		{name: "read-only then empty writable grants only the writable folder",
			args: []string{"--read-only", "--writable", "/Team Drafts"},
			want: grants.Folders{Writable: []string{"/Team Drafts"}}},
		{name: "both groups empty is the default", args: []string{"--read-only", "--writable"}, want: grants.Folders{}},
		{name: "a trailing empty group", args: []string{"--writable", "/w", "--read-only"}, want: grants.Folders{Writable: []string{"/w"}}},
		{name: "help", args: []string{"--help"}, help: true},
		{name: "short help beats other flags", args: []string{"--read-only", "/x", "-h", "--bogus"}, help: true},
		{name: "unknown flag", args: []string{"--bogus"}, wantErr: `unknown flag "--bogus"`},
		{name: "unknown flag after a marker", args: []string{"--read-only", "/x", "--bogus", "/y"}, wantErr: `unknown flag "--bogus"`},
		{name: "unknown flag inside a group", args: []string{"--writable", "--bogus", "/y"}, wantErr: `unknown flag "--bogus"`},
		{name: "flag=value", args: []string{"--read-only=/x"}, wantErr: "--flag=value"},
		{name: "registration flag on mcp", args: []string{"--host", "pi"}, wantErr: `unknown flag "--host"`},
		{name: "stray argument", args: []string{"unexpected"}, wantErr: `unexpected argument "unexpected"`},
		{name: "path before any marker", args: []string{"/x", "--read-only", "/y"}, wantErr: `unexpected argument "/x"`},
		{name: "empty string", args: []string{"--read-only", ""}, wantErr: "empty"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, help, err := grants.ParseArgs(tc.args)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("error = %v, want one containing %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if help != tc.help {
				t.Errorf("help = %v, want %v", help, tc.help)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("folders = %#v, want %#v", got, tc.want)
			}
		})
	}
}

func TestFoldersArgsParseBackToTheSameGroups(t *testing.T) {
	for _, folders := range []grants.Folders{
		{},
		{ReadOnly: []string{"/Team Docs", "/notes"}},
		{Writable: []string{"/Team Drafts"}},
		{ReadOnly: []string{"/a b"}, Writable: []string{"/w x", "/y"}},
	} {
		got, _, err := grants.ParseArgs(folders.Args())
		if err != nil || !reflect.DeepEqual(got, folders) {
			t.Errorf("round trip of %#v = %#v, %v", folders, got, err)
		}
	}
}
