// Package grants holds the Folder Grants of the MCP server: the folders a user
// shares at launch, the argument syntax that sets them and the checks that keep
// every read inside them. Tool arguments never widen a grant, and neither do
// the roots an MCP host offers.
package grants

import (
	"errors"
	"fmt"
	"strings"
)

// Marker flags and environment variable that configure Folder Grants.
const (
	ReadOnlyFlag         = "--read-only"
	WritableFlag         = "--writable"
	WritableAnywhereFlag = "--writable-anywhere"
	WritableAnywhereEnv  = "SESAME_MCP_WRITABLE_ANYWHERE"
)

// Folders are the folder groups of one launch, in the order given. A writable
// folder also allows reads. WritableAnywhere grants read and write access to
// any existing directory and cannot be combined with ReadOnly or Writable.
type Folders struct {
	ReadOnly         []string
	Writable         []string
	WritableAnywhere bool
}

// Args renders the groups as launch arguments, for registration to save. A group
// with no folder is left out, so the result parses back to the same Folders.
func (f Folders) Args() []string {
	if f.WritableAnywhere {
		return []string{WritableAnywhereFlag}
	}
	var args []string
	if len(f.ReadOnly) > 0 {
		args = append(args, ReadOnlyFlag)
		args = append(args, f.ReadOnly...)
	}
	if len(f.Writable) > 0 {
		args = append(args, WritableFlag)
		args = append(args, f.Writable...)
	}
	return args
}

// ParseArgs reads the arguments of `mcp`. A group starts at --read-only or
// --writable and ends at the next flag or the end of the arguments, so one
// marker can introduce several paths or none. Repeating a marker appends. Each
// path is one argument and keeps its spaces.
//
// The parser is its own, because a string flag takes one value and a marker
// takes any number. It rejects an unknown flag even inside a group, the
// --flag=value form, a stray argument, and an empty path. help is true when -h
// or --help appears; it wins over every other problem.
func ParseArgs(args []string) (folders Folders, help bool, err error) {
	launch, help, err := ParseWithValues(args)
	return launch.Folders, help, err
}

// Launch is the parsed arguments of `mcp register`: the folder groups, whether
// each marker appeared (an explicitly empty group differs from an omitted one),
// and the value of each single-value flag.
type Launch struct {
	Folders       Folders
	ReadOnlyGiven bool
	WritableGiven bool
	// Values maps each single-value flag that appeared to its value.
	Values map[string]string
}

// ParseWithValues reads folder groups as ParseArgs does, and also accepts each
// flag in valueFlags. Such a flag takes one separate value, may appear once and
// ends a folder group. A missing value, a value that is itself a flag, a
// repeat and the --flag=value form are errors.
func ParseWithValues(args []string, valueFlags ...string) (launch Launch, help bool, err error) {
	var group *[]string
	var first error
	reject := func(format string, a ...any) {
		if first == nil {
			first = fmt.Errorf(format, a...)
		}
	}
	isValueFlag := func(arg string) bool {
		for _, flag := range valueFlags {
			if arg == flag {
				return true
			}
		}
		return false
	}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "-h" || arg == "--help":
			help = true
			group = nil
		case arg == ReadOnlyFlag:
			group = &launch.Folders.ReadOnly
			launch.ReadOnlyGiven = true
		case arg == WritableFlag:
			group = &launch.Folders.Writable
			launch.WritableGiven = true
		case arg == WritableAnywhereFlag:
			group = nil
			if launch.Folders.WritableAnywhere {
				reject("%s may appear only once", WritableAnywhereFlag)
			} else {
				launch.Folders.WritableAnywhere = true
			}
		case isValueFlag(arg):
			group = nil
			if _, again := launch.Values[arg]; again {
				reject("%s may appear only once", arg)
			}
			if i+1 >= len(args) || strings.HasPrefix(args[i+1], "-") {
				reject("%s needs a value", arg)
				break
			}
			i++
			if launch.Values == nil {
				launch.Values = map[string]string{}
			}
			if _, again := launch.Values[arg]; !again {
				launch.Values[arg] = args[i]
			}
		case strings.HasPrefix(arg, "-"):
			if strings.Contains(arg, "=") {
				reject("%q is not accepted: pass each value as its own argument, not --flag=value", arg)
			} else {
				reject("unknown flag %q", arg)
			}
			group = nil
		case group == nil:
			reject("unexpected argument %q: a folder must follow %s or %s", arg, ReadOnlyFlag, WritableFlag)
		case arg == "":
			reject("a folder path is empty")
		default:
			*group = append(*group, arg)
		}
	}
	if launch.Folders.WritableAnywhere && (launch.ReadOnlyGiven || launch.WritableGiven) {
		reject("%s cannot be combined with %s or %s", WritableAnywhereFlag, ReadOnlyFlag, WritableFlag)
	}
	if help {
		return Launch{}, true, nil
	}
	if first != nil {
		return Launch{}, false, first
	}
	return launch, false, nil
}

// ErrInvalid marks a Folder Grant that cannot be enabled.
var ErrInvalid = errors.New("invalid folder grant")

// ParseWritableAnywhereEnv interprets SESAME_MCP_WRITABLE_ANYWHERE. An unset
// variable is false; only literal "true" and "false" are accepted.
func ParseWritableAnywhereEnv(value string, set bool) (bool, error) {
	if !set {
		return false, nil
	}
	switch value {
	case "true":
		return true, nil
	case "false":
		return false, nil
	default:
		return false, fmt.Errorf("%w: %s=%q is not valid: use true or false", ErrInvalid, WritableAnywhereEnv, value)
	}
}
