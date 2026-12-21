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

// ParseWithValues expectations come from decision 16: registration flags take
// one separate value, may appear once, and end a folder group.
func TestParseWithValues(t *testing.T) {
	values := []string{"--host", "--auto-install", "--executable"}
	for _, tc := range []struct {
		name         string
		args         []string
		want         grants.Launch
		wantErr      string
		wantHelp     bool
		wantReadOnly bool
		wantWritable bool
	}{
		{name: "host alone", args: []string{"--host", "codex"},
			want: grants.Launch{Values: map[string]string{"--host": "codex"}}},
		{name: "a value flag ends a group",
			args:    []string{"--read-only", "/a b", "--host", "pi", "/c"},
			wantErr: `unexpected argument "/c"`},
		{name: "groups and values interleave",
			args: []string{"--host", "pi", "--auto-install", "never", "--read-only", "/Team Docs", "/notes", "--writable", "/project"},
			want: grants.Launch{
				Folders: grants.Folders{ReadOnly: []string{"/Team Docs", "/notes"}, Writable: []string{"/project"}},
				Values:  map[string]string{"--host": "pi", "--auto-install": "never"}},
			wantReadOnly: true, wantWritable: true},
		{name: "an empty group is reported", args: []string{"--host", "pi", "--read-only", "--writable", "/w"},
			want:         grants.Launch{Folders: grants.Folders{Writable: []string{"/w"}}, Values: map[string]string{"--host": "pi"}},
			wantReadOnly: true, wantWritable: true},
		{name: "missing value at the end", args: []string{"--host"}, wantErr: "--host needs a value"},
		{name: "missing value before a flag", args: []string{"--host", "--writable", "/w"}, wantErr: "--host needs a value"},
		{name: "repeated value flag", args: []string{"--host", "pi", "--host", "codex"}, wantErr: "--host may appear only once"},
		{name: "equals form", args: []string{"--host=pi"}, wantErr: "--flag=value"},
		{name: "unknown flag", args: []string{"--host", "pi", "--bogus"}, wantErr: `unknown flag "--bogus"`},
		{name: "help wins", args: []string{"--host", "--bogus", "-h"}, wantHelp: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, help, err := grants.ParseWithValues(tc.args, values...)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("error = %v, want one containing %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if help != tc.wantHelp {
				t.Fatalf("help = %v, want %v", help, tc.wantHelp)
			}
			if help {
				return
			}
			if !reflect.DeepEqual(got.Folders, tc.want.Folders) || !reflect.DeepEqual(got.Values, tc.want.Values) {
				t.Errorf("got %+v, want %+v", got, tc.want)
			}
			if got.ReadOnlyGiven != tc.wantReadOnly || got.WritableGiven != tc.wantWritable {
				t.Errorf("markers = %v/%v, want %v/%v", got.ReadOnlyGiven, got.WritableGiven, tc.wantReadOnly, tc.wantWritable)
			}
		})
	}
}
