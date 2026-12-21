package grants_test

import (
	"errors"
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
		{name: "writable-anywhere alone", args: []string{"--writable-anywhere"}, want: grants.Folders{WritableAnywhere: true}},
		{name: "writable-anywhere repeated", args: []string{"--writable-anywhere", "--writable-anywhere"}, wantErr: "--writable-anywhere may appear only once"},
		{name: "writable-anywhere with trailing path", args: []string{"--writable-anywhere", "/x"}, wantErr: `unexpected argument "/x"`},
		{name: "writable-anywhere equals form", args: []string{"--writable-anywhere=true"}, wantErr: "--flag=value"},
		{name: "writable-anywhere with read-only path", args: []string{"--writable-anywhere", "--read-only", "/x"}, wantErr: "--writable-anywhere cannot be combined with --read-only or --writable"},
		{name: "writable-anywhere with writable path", args: []string{"--writable", "/x", "--writable-anywhere"}, wantErr: "--writable-anywhere cannot be combined with --read-only or --writable"},
		{name: "writable-anywhere with empty read-only", args: []string{"--read-only", "--writable-anywhere"}, wantErr: "--writable-anywhere cannot be combined with --read-only or --writable"},
		{name: "writable-anywhere with empty writable", args: []string{"--writable-anywhere", "--writable"}, wantErr: "--writable-anywhere cannot be combined with --read-only or --writable"},
		{name: "help beats writable-anywhere conflict", args: []string{"--writable-anywhere", "--read-only", "/x", "--help"}, help: true},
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
		{WritableAnywhere: true},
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
		{name: "writable-anywhere with value flags",
			args: []string{"--host", "omp", "--writable-anywhere"},
			want: grants.Launch{
				Folders: grants.Folders{WritableAnywhere: true},
				Values:  map[string]string{"--host": "omp"},
			}},
		{name: "writable-anywhere with empty read-only and value flag",
			args:    []string{"--host", "omp", "--writable-anywhere", "--read-only"},
			wantErr: "--writable-anywhere cannot be combined with --read-only or --writable"},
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

func TestParseWritableAnywhereEnv(t *testing.T) {
	for _, tc := range []struct {
		name    string
		value   string
		set     bool
		want    bool
		wantErr bool
	}{
		{name: "unset", set: false, want: false},
		{name: "true", value: "true", set: true, want: true},
		{name: "false", value: "false", set: true, want: false},
		{name: "empty", value: "", set: true, wantErr: true},
		{name: "numeric", value: "1", set: true, wantErr: true},
		{name: "yes", value: "yes", set: true, wantErr: true},
		{name: "uppercase", value: "TRUE", set: true, wantErr: true},
		{name: "unexpanded placeholder", value: "${user_config.writable_anywhere}", set: true, wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := grants.ParseWritableAnywhereEnv(tc.value, tc.set)
			if tc.wantErr {
				if !errors.Is(err, grants.ErrInvalid) {
					t.Fatalf("err = %v, want ErrInvalid", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}
