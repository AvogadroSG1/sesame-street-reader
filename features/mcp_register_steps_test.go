package features

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/cucumber/godog"
	"github.com/tidwall/gjson"

	"github.com/AvogadroSG1/sesame-street-reader/internal/hostreg/hosttest"
)

func registerMCPRegisterSteps(sc *godog.ScenarioContext, w *world) {
	sc.Step(`^a fake (Codex|Pi) host on PATH$`, w.aFakeRegistrationHost)
	sc.Step(`^no host command is on PATH$`, w.noHostOnPath)
	sc.Step(`^a Homebrew install of the command$`, w.aHomebrewInstall)
	sc.Step(`^I run mcp register with the arguments:$`, func(args *godog.DocString) error { return w.runRegister(w.work, args) })
	sc.Step(`^I run mcp register from the home directory with the arguments:$`, func(args *godog.DocString) error {
		return w.runRegister(filepath.Dir(w.work), args)
	})
	sc.Step(`^a home file "([^"]*)" with the paths expanded:$`, w.aHomeFileExpanded)
	sc.Step(`^the home file "([^"]*)" contains "([^"]*)"$`, w.homeFileContains)
	sc.Step(`^the home file "([^"]*)" does not contain "([^"]*)"$`, w.homeFileDoesNotContain)
	sc.Step(`^the home file "([^"]*)" does not exist$`, w.homeFileDoesNotExist)
	sc.Step(`^the host command was asked to add (\d+) servers?$`, w.hostAddCalls)
	sc.Step(`^the host command was asked to add with the argument "([^"]*)"$`, w.hostAddHasArgument)
	sc.Step(`^stdout is exactly one JSON object$`, w.stdoutIsOneJSONObject)
	sc.Step(`^the JSON at "([^"]*)" is the path "([^"]*)"$`, w.jsonIsPath)
	sc.Step(`^the JSON in the home file "([^"]*)" at "([^"]*)" is the path "([^"]*)"$`, w.homeJSONIsPath)
	sc.Step(`^the JSON in the home file "([^"]*)" at "([^"]*)" is "([^"]*)"$`, w.homeJSONIsString)
	sc.Step(`^the fake uv was never run$`, w.fakeUVNeverRan)
	sc.Step(`^the directory "([^"]*)" does not exist$`, w.rootDirectoryDoesNotExist)
}

func (w *world) root() string { return filepath.Dir(w.work) }

func (w *world) hostDir() string { return filepath.Join(w.root(), "fake-host") }

func (w *world) hostPath() string {
	path := w.hostDir()
	if _, err := os.Stat(w.fakeUVDir()); err == nil {
		path += string(os.PathListSeparator) + w.fakeUVDir()
	}
	return path
}

// aFakeRegistrationHost puts a fake host command first on PATH, and the only
// one: a real codex or pi on the machine is never run.
func (w *world) aFakeRegistrationHost(name string) error {
	if _, err := hosttest.Install(w.hostDir(), strings.ToLower(name)); err != nil {
		return err
	}
	if err := w.setEnv("FAKEHOST_LOG", filepath.Join(w.root(), "fakehost.log")); err != nil {
		return err
	}
	return w.setEnv("PATH", w.hostPath())
}

func (w *world) noHostOnPath() error {
	if err := os.MkdirAll(w.hostDir(), 0o755); err != nil {
		return err
	}
	return w.setEnv("PATH", w.hostPath())
}

// aHomebrewInstall copies the built command into a Homebrew-shaped prefix: the
// binary under Cellar and a link at <prefix>/bin. Later runs use the copy.
func (w *world) aHomebrewInstall() error {
	prefix := filepath.Join(w.root(), "brew")
	cellar := filepath.Join(prefix, "Cellar", "sesame-street-reader", "0.0.1", "bin", "sesame-street-reader"+exeSuffix())
	if err := os.MkdirAll(filepath.Dir(cellar), 0o755); err != nil {
		return err
	}
	data, err := os.ReadFile(binary)
	if err != nil {
		return err
	}
	if err := os.WriteFile(cellar, data, 0o755); err != nil {
		return err
	}
	stable := filepath.Join(prefix, "bin", "sesame-street-reader"+exeSuffix())
	if err := os.MkdirAll(filepath.Dir(stable), 0o755); err != nil {
		return err
	}
	if err := os.Symlink(cellar, stable); err != nil {
		if err := os.Link(cellar, stable); err != nil {
			return fmt.Errorf("link the Homebrew copy: %w", err)
		}
	}
	w.cliBinary = cellar
	return nil
}

// expand replaces the scenario placeholders. The _json forms are escaped for
// use inside a JSON string.
func (w *world) expandRegister(text string) string {
	esc := func(s string) string { b, _ := json.Marshal(s); return strings.Trim(string(b), `"`) }
	return strings.NewReplacer(
		"{binary_json}", esc(binary), "{binary}", binary,
		"{work_json}", esc(w.work), "{work}", w.work,
		"{root_json}", esc(w.root()), "{root}", w.root(),
	).Replace(text)
}

func (w *world) runRegister(dir string, args *godog.DocString) error {
	var list []string
	for _, line := range strings.Split(args.Content, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			list = append(list, w.expandRegister(line))
		}
	}
	return w.runCLI(dir, append([]string{"mcp", "register"}, list...))
}

func (w *world) aHomeFileExpanded(name string, body *godog.DocString) error {
	return write(filepath.Join(w.root(), name), w.expandRegister(body.Content))
}

func (w *world) homeFile(name string) (string, error) {
	data, err := os.ReadFile(filepath.Join(w.root(), filepath.FromSlash(name)))
	return string(data), err
}

func (w *world) homeFileContains(name, want string) error {
	data, err := w.homeFile(name)
	if err != nil {
		return err
	}
	if !strings.Contains(data, w.expandRegister(want)) {
		return fmt.Errorf("%s does not contain %q:\n%s", name, want, data)
	}
	return nil
}

func (w *world) homeFileDoesNotContain(name, unwanted string) error {
	data, err := w.homeFile(name)
	if err != nil {
		return err
	}
	if strings.Contains(data, w.expandRegister(unwanted)) {
		return fmt.Errorf("%s contains %q:\n%s", name, unwanted, data)
	}
	return nil
}

func (w *world) homeFileDoesNotExist(name string) error {
	if _, err := w.homeFile(name); !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("%s exists or cannot be checked: %v", name, err)
	}
	return nil
}

func (w *world) rootDirectoryDoesNotExist(name string) error {
	if _, err := os.Stat(filepath.Join(w.root(), filepath.FromSlash(name))); !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("%s exists or cannot be checked: %v", name, err)
	}
	return nil
}

func (w *world) hostAddCalls(want int) error {
	data, _ := os.ReadFile(filepath.Join(w.root(), "fakehost.log"))
	got := 0
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		var argv []string
		if json.Unmarshal([]byte(line), &argv) == nil && len(argv) >= 3 && argv[0] == "mcp" && argv[1] == "add" && argv[2] != "--help" {
			got++
		}
	}
	if got != want {
		return fmt.Errorf("the host was asked to add %d servers, want %d:\n%s", got, want, data)
	}
	return nil
}

func (w *world) hostAddHasArgument(want string) error {
	data, _ := os.ReadFile(filepath.Join(w.root(), "fakehost.log"))
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		var argv []string
		if json.Unmarshal([]byte(line), &argv) != nil || len(argv) < 3 || argv[1] != "add" || argv[2] == "--help" {
			continue
		}
		for _, arg := range argv {
			if arg == want {
				return nil
			}
		}
	}
	return fmt.Errorf("no add call carried %q:\n%s", want, data)
}

func (w *world) stdoutIsOneJSONObject() error {
	dec := json.NewDecoder(strings.NewReader(w.stdout))
	var object map[string]any
	if err := dec.Decode(&object); err != nil {
		return fmt.Errorf("stdout is not a JSON object: %v\n%s", err, w.stdout)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return fmt.Errorf("stdout holds more than one JSON value:\n%s", w.stdout)
	}
	return nil
}

func (w *world) jsonIsPath(path, template string) error {
	got, err := w.jsonAt(path)
	if err != nil {
		return err
	}
	if want := w.scenarioPath(w.expandRegister(template)); got.Type != gjson.String || got.String() != want {
		return fmt.Errorf("JSON at %q is %s, want %q", path, got.Raw, want)
	}
	return nil
}

func (w *world) homeJSON(name, path string) (gjson.Result, error) {
	data, err := w.homeFile(name)
	if err != nil {
		return gjson.Result{}, err
	}
	got := gjson.Get(data, path)
	if !got.Exists() {
		return got, fmt.Errorf("no JSON value at %q in %s:\n%s", path, name, data)
	}
	return got, nil
}

func (w *world) homeJSONIsPath(name, path, template string) error {
	got, err := w.homeJSON(name, path)
	if err != nil {
		return err
	}
	if want := w.scenarioPath(w.expandRegister(template)); got.String() != want {
		return fmt.Errorf("JSON at %q is %s, want %q", path, got.Raw, want)
	}
	return nil
}

func (w *world) homeJSONIsString(name, path, want string) error {
	got, err := w.homeJSON(name, path)
	if err != nil {
		return err
	}
	if got.Type != gjson.String || got.String() != want {
		return fmt.Errorf("JSON at %q is %s, want %q", path, got.Raw, want)
	}
	return nil
}

func (w *world) fakeUVNeverRan() error {
	if _, err := os.Stat(filepath.Join(w.fakeUVDir(), "uv-env.txt")); !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("the fake uv ran (model setup started): %v", err)
	}
	return nil
}
