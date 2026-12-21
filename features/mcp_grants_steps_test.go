package features

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/cucumber/godog"
)

// proseUnit is valid UTF-8 prose that the Go-only metrics measure quickly.
const proseUnit = "One two three. "

func registerMCPGrantSteps(sc *godog.ScenarioContext, w *world) {
	sc.Step(`^the MCP server is running with the arguments:$`, w.startMCPWithArguments)
	sc.Step(`^a symbolic link "([^"]*)" pointing to "([^"]*)"$`, w.aSymbolicLink)
	sc.Step(`^a file "([^"]*)" of exactly (\d+) bytes of prose$`, w.aFileOfProse)
	sc.Step(`^a file "([^"]*)" holding the bytes "([0-9a-f]*)"$`, w.aFileOfBytes)
	sc.Step(`^a recording Sidecar interpreter$`, w.aRecordingSidecar)
	sc.Step(`^the Sidecar was started$`, func() error { return w.sidecarStarted(true) })
	sc.Step(`^the Sidecar was not started$`, func() error { return w.sidecarStarted(false) })
	sc.Step(`^the host measures the text of the file "([^"]*)"$`, func(name string) error { return w.hostMeasuresTextOf(name, "") })
	sc.Step(`^the host measures the text of the file "([^"]*)" with the directory "([^"]*)"$`, w.hostMeasuresTextOf)
	sc.Step(`^the host measures the path "([^"]*)"$`, w.hostMeasuresPath)
	sc.Step(`^the host measures inline text of exactly (\d+) bytes of prose$`, w.hostMeasuresGeneratedText)
	sc.Step(`^the JSON at "([^"]*)" contains "([^"]*)"$`, w.jsonContains)
	sc.Step(`^the JSON at "([^"]*)" contains the path "([^"]*)"$`, w.jsonContainsPath)
	sc.Step(`^the tool result text contains the path "([^"]*)"$`, func(template string) error {
		return w.toolResultTextContains(filepath.FromSlash(w.expand(template)))
	})
	sc.Step(`^stdout is empty$`, w.stdoutIsEmpty)
	sc.Step(`^the server never asked the host for roots$`, w.neverAskedForRoots)
	sc.Step(`^the host initializes with the roots capability$`, w.hostInitializesWithRoots)
}

// expand fills the scenario's folders into a template: {work} is the startup
// directory, {root} the home directory above it and {deep} the long folder of
// the size scenarios.
func (w *world) expand(template string) string {
	template = strings.ReplaceAll(template, "{work}", w.work)
	template = strings.ReplaceAll(template, "{deep}", w.deepFolder())
	return strings.ReplaceAll(template, "{root}", filepath.Dir(w.work))
}

// startMCPWithArguments launches the real command with one argument per line.
// Paths may hold spaces; {work} and {root} expand to the scenario's folders.
func (w *world) startMCPWithArguments(body *godog.DocString) error {
	var args []string
	for _, line := range strings.Split(body.Content, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			args = append(args, filepath.FromSlash(w.expand(line)))
		}
	}
	return w.startMCP(binary, args...)
}

// aSymbolicLink skips the scenario where the OS refuses links, as Windows does
// without the privilege.
func (w *world) aSymbolicLink(name, target string) error {
	link := filepath.Join(w.work, name)
	if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
		return err
	}
	if err := os.Symlink(filepath.FromSlash(w.expand(target)), link); err != nil {
		if runtime.GOOS == "windows" {
			return godog.ErrSkip
		}
		return err
	}
	return nil
}

func prose(size int) string {
	text := strings.Repeat(proseUnit, size/len(proseUnit)+1)[:size]
	// Cutting mid-unit leaves ASCII only, so any length is valid UTF-8.
	return text
}

func (w *world) aFileOfProse(name string, size int) error {
	path := filepath.Join(w.work, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(prose(size)), 0o644)
}

func (w *world) aFileOfBytes(name, digits string) error {
	data, err := hex.DecodeString(digits)
	if err != nil {
		return err
	}
	path := filepath.Join(w.work, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func (w *world) recordingSidecarDir() string {
	return filepath.Join(filepath.Dir(w.work), "recording-sidecar")
}

// aRecordingSidecar points SESAME_SIDECAR_PYTHON at a stand-in interpreter that
// notes each start in a file and fails at once. A measurement that starts the
// Sidecar leaves the note. A call rejected before setup leaves none.
func (w *world) aRecordingSidecar() error {
	dir := w.recordingSidecarDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	note := filepath.Join(dir, "starts.txt")
	name, body := "python", "#!/bin/sh\necho started >> '"+note+"'\nexit 1\n"
	if runtime.GOOS == "windows" {
		name, body = "python.cmd", "@echo off\r\necho started>> \""+note+"\"\r\nexit /b 1\r\n"
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(body), 0o755); err != nil {
		return err
	}
	return w.setEnv("SESAME_SIDECAR_PYTHON", path)
}

func (w *world) sidecarStarted(want bool) error {
	note := filepath.Join(w.recordingSidecarDir(), "starts.txt")
	deadline := time.Now().Add(5 * time.Second)
	for {
		_, err := os.Stat(note)
		started := err == nil
		if started == want {
			return nil
		}
		if !want || time.Now().After(deadline) {
			return fmt.Errorf("Sidecar started = %v, want %v", started, want)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func (w *world) callMeasure(arguments map[string]any) error {
	encoded, err := json.Marshal(arguments)
	if err != nil {
		return err
	}
	_, err = w.call("tools/call", fmt.Sprintf(`{"name":"measure_document","arguments":%s}`, encoded))
	return err
}

func (w *world) hostMeasuresPath(template string) error {
	return w.callMeasure(map[string]any{"path": filepath.FromSlash(w.expand(template))})
}

func (w *world) hostMeasuresTextOf(name, directory string) error {
	data, err := os.ReadFile(filepath.Join(w.work, name))
	if err != nil {
		return err
	}
	arguments := map[string]any{"text": string(data)}
	if directory != "" {
		arguments["directory"] = directory
	}
	return w.callMeasure(arguments)
}

func (w *world) hostMeasuresGeneratedText(size int) error {
	return w.callMeasure(map[string]any{"text": prose(size)})
}

func (w *world) jsonContains(path, want string) error {
	got, err := w.jsonAt(path)
	if err != nil {
		return err
	}
	if !strings.Contains(got.String(), want) {
		return fmt.Errorf("JSON at %q is %q, want it to contain %q", path, got.String(), want)
	}
	return nil
}

func (w *world) jsonContainsPath(path, template string) error {
	return w.jsonContains(path, filepath.FromSlash(w.expand(template)))
}

func (w *world) stdoutIsEmpty() error {
	if w.stdout != "" {
		return fmt.Errorf("stdout = %q, want it empty", w.stdout)
	}
	return nil
}

// neverAskedForRoots checks the whole stdout stream for a roots/list request:
// the server must set its folders from launch and never enlarge them from the
// host's roots.
func (w *world) neverAskedForRoots() error {
	session, err := w.session()
	if err != nil {
		return err
	}
	if raw := session.raw.String(); strings.Contains(raw, "roots/list") {
		return fmt.Errorf("the server asked the host for roots:\n%s", raw)
	}
	return nil
}

func (w *world) hostInitializesWithRoots() error {
	session, err := w.session()
	if err != nil {
		return err
	}
	session.modern = false
	params := `{"protocolVersion":"2025-06-18","capabilities":{"roots":{"listChanged":true}},"clientInfo":{"name":"bdd-host","version":"1"}}`
	if _, err := w.call("initialize", params); err != nil {
		return err
	}
	return session.send(`{"jsonrpc":"2.0","method":"notifications/initialized"}`)
}
