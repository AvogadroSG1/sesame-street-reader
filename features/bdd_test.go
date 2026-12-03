// Package features runs the Gherkin acceptance contracts in this directory
// against the built command. Every scenario is end-to-end: it writes files to
// a temporary workspace, runs the real binary and inspects what it printed.
package features

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/cucumber/godog"
	"github.com/tidwall/gjson"
)

var binary string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "ssr-bdd-bin")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	cleanupDaemon, err := isolateBDDDaemon()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		_ = os.RemoveAll(dir)
		os.Exit(1)
	}

	binary = filepath.Join(dir, "sesame-street-reader")
	build := exec.Command("go", "build", "-o", binary, "..")
	build.Stderr = os.Stderr
	if err := build.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "build failed:", err)
		cleanupDaemon()
		_ = os.RemoveAll(dir)
		os.Exit(1)
	}
	code := m.Run()
	cleanupDaemon()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

func TestFeatures(t *testing.T) {
	suite := godog.TestSuite{
		ScenarioInitializer: initializeScenario,
		Options: &godog.Options{
			Format:   "pretty",
			Paths:    featurePaths(),
			Tags:     os.Getenv("BDD_TAGS"),
			Strict:   true,
			TestingT: t,
		},
	}
	if suite.Run() != 0 {
		t.Fatal("acceptance contracts failed")
	}
}

// featurePaths returns the feature files to run: every one by default, or
// the comma-separated list in BDD_FEATURES.
func featurePaths() []string {
	if only := os.Getenv("BDD_FEATURES"); only != "" {
		return strings.Split(only, ",")
	}
	return []string{"."}
}

// world is the state of one scenario.
type world struct {
	work     string // the docs repo the command runs in
	config   string // XDG_CONFIG_HOME
	env      []string
	stdout   string
	stderr   string
	exitCode int
}

func initializeScenario(sc *godog.ScenarioContext) {
	w := &world{}
	sc.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		root, err := os.MkdirTemp("", "ssr-bdd")
		if err != nil {
			return ctx, err
		}
		*w = world{work: filepath.Join(root, "repo"), config: filepath.Join(root, "config")}
		for _, d := range []string{w.work, w.config} {
			if err := os.MkdirAll(d, 0o755); err != nil {
				return ctx, err
			}
		}
		return ctx, nil
	})
	sc.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		_ = os.RemoveAll(filepath.Dir(w.work))
		return ctx, nil
	})

	sc.Step(`^a file "([^"]*)" containing:$`, w.aFile)
	sc.Step(`^a user config file "([^"]*)" containing:$`, w.aUserConfigFile)
	sc.Step(`^a home file "([^"]*)" containing:$`, w.aHomeFile)
	sc.Step(`^an empty directory "([^"]*)" exists$`, w.anEmptyDirectory)
	sc.Step(`^the environment variable "([^"]*)" is "([^"]*)"$`, w.setEnv)
	sc.Step(`^I run "([^"]*)"$`, w.iRun)
	sc.Step(`^the exit code is (\d+)$`, w.exitCodeIs)
	sc.Step(`^the exit code is not 0$`, w.exitCodeIsNotZero)
	sc.Step(`^stdout contains "([^"]*)"$`, w.stdoutContains)
	sc.Step(`^stdout does not contain "([^"]*)"$`, w.stdoutDoesNotContain)
	sc.Step(`^the stdout line after "([^"]*)" contains "([^"]*)"$`, w.stdoutLineAfterContains)
	sc.Step(`^stderr contains "([^"]*)"$`, w.stderrContains)
	sc.Step(`^the JSON at "([^"]*)" is (-?\d+(?:\.\d+)?)$`, w.jsonNumber)
	sc.Step(`^the JSON at "([^"]*)" is about (-?\d+(?:\.\d+)?)$`, w.jsonAbout)
	sc.Step(`^the JSON at "([^"]*)" is "([^"]*)"$`, w.jsonString)
	sc.Step(`^the JSON at "([^"]*)" has (\d+) items?$`, w.jsonLen)
	sc.Step(`^the JSON at "([^"]*)" does not exist$`, w.jsonAbsent)
	sc.Step(`^the JSON at "([^"]*)" is half of "([^"]*)"$`, w.jsonHalfOf)
	sc.Step(`^the JSON at "([^"]*)" equals the JSON at "([^"]*)"$`, w.jsonEquals)
	sc.Step(`^the sidecar is installed$`, w.sidecarIsInstalled)
	sc.Step(`^the user config file "([^"]*)" exists$`, w.userConfigFileExists)
	sc.Step(`^the user config file "([^"]*)" contains "([^"]*)"$`, w.userConfigFileContains)
	sc.Step(`^the user config file "([^"]*)" does not exist$`, w.userConfigFileDoesNotExist)
	sc.Step(`^the user config file "([^"]*)" does not contain "([^"]*)"$`, w.userConfigFileDoesNotContain)
	sc.Step(`^the file "([^"]*)" exists$`, w.fileExists)
	sc.Step(`^the file "([^"]*)" does not exist$`, w.fileDoesNotExist)
	sc.Step(`^the file "([^"]*)" contains "([^"]*)"$`, w.fileContains)
	sc.Step(`^the file "([^"]*)" does not contain "([^"]*)"$`, w.fileDoesNotContain)
	sc.Step(`^the file "([^"]*)" equals:$`, w.fileEquals)
}

func write(path, content string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content+"\n"), 0o644)
}

func (w *world) aFile(name string, body *godog.DocString) error {
	return write(filepath.Join(w.work, name), body.Content)
}

// User config files live under <config dir>/sesame-street-reader/.
func (w *world) userConfigPath(name string) string {
	return filepath.Join(w.config, "sesame-street-reader", name)
}

func (w *world) aUserConfigFile(name string, body *godog.DocString) error {
	return write(w.userConfigPath(name), body.Content)
}

func (w *world) aHomeFile(name string, body *godog.DocString) error {
	return write(filepath.Join(filepath.Dir(w.work), name), body.Content)
}

func (w *world) anEmptyDirectory(name string) error {
	return os.MkdirAll(filepath.Join(w.work, name), 0o755)
}

func (w *world) setEnv(key, value string) error {
	entry := key + "=" + value
	for i, existing := range w.env {
		if strings.HasPrefix(existing, key+"=") {
			w.env[i] = entry
			return nil
		}
	}
	w.env = append(w.env, entry)
	return nil
}

func (w *world) iRun(command string) error {
	cmd := exec.Command(binary, strings.Fields(command)...)
	cmd.Dir = w.work
	cmd.Env = []string{
		"PATH=" + os.Getenv("PATH"),
		"HOME=" + filepath.Dir(w.work),
		"XDG_CONFIG_HOME=" + w.config,
	}
	for _, key := range []string{"XDG_RUNTIME_DIR", "SESAME_SIDECAR_IDLE_TIMEOUT"} {
		if value := os.Getenv(key); value != "" {
			cmd.Env = append(cmd.Env, key+"="+value)
		}
	}
	// exec.Cmd uses the last value for a duplicate key, so scenario overrides win.
	cmd.Env = append(cmd.Env, w.env...)
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	err := cmd.Run()
	w.stdout, w.stderr, w.exitCode = out.String(), errOut.String(), 0
	var exit *exec.ExitError
	switch {
	case errors.As(err, &exit):
		w.exitCode = exit.ExitCode()
	case err != nil:
		return err
	}
	return nil
}

func (w *world) exitCodeIs(want int) error {
	if w.exitCode != want {
		return fmt.Errorf("exit code %d, want %d\nstdout: %s\nstderr: %s", w.exitCode, want, w.stdout, w.stderr)
	}
	return nil
}

func (w *world) exitCodeIsNotZero() error {
	if w.exitCode == 0 {
		return fmt.Errorf("exit code 0, want a failure\nstdout: %s", w.stdout)
	}
	return nil
}

func (w *world) stdoutContains(want string) error {
	if !strings.Contains(w.stdout, want) {
		return fmt.Errorf("stdout does not contain %q:\n%s", want, w.stdout)
	}
	return nil
}

func (w *world) stdoutDoesNotContain(unwanted string) error {
	if strings.Contains(w.stdout, unwanted) {
		return fmt.Errorf("stdout contains %q:\n%s", unwanted, w.stdout)
	}
	return nil
}

func (w *world) stdoutLineAfterContains(prev, want string) error {
	lines := strings.Split(w.stdout, "\n")
	for i, line := range lines {
		if strings.Contains(line, prev) {
			if i+1 < len(lines) && strings.Contains(lines[i+1], want) {
				return nil
			}
			next := "<eof>"
			if i+1 < len(lines) {
				next = lines[i+1]
			}
			return fmt.Errorf("line after %q is %q, does not contain %q:\n%s", prev, next, want, w.stdout)
		}
	}
	return fmt.Errorf("stdout does not contain %q:\n%s", prev, w.stdout)
}

func (w *world) stderrContains(want string) error {
	if !strings.Contains(w.stderr, want) {
		return fmt.Errorf("stderr does not contain %q:\n%s", want, w.stderr)
	}
	return nil
}

func (w *world) jsonAt(path string) (gjson.Result, error) {
	if !gjson.Valid(w.stdout) {
		return gjson.Result{}, fmt.Errorf("stdout is not JSON:\n%s\nstderr: %s", w.stdout, w.stderr)
	}
	got := gjson.Get(w.stdout, path)
	if !got.Exists() {
		return got, fmt.Errorf("no JSON value at %q in:\n%s", path, w.stdout)
	}
	return got, nil
}

func (w *world) jsonClose(path, want string, tolerance float64) error {
	got, err := w.jsonAt(path)
	if err != nil {
		return err
	}
	wantNum, err := strconv.ParseFloat(want, 64)
	if err != nil {
		return err
	}
	if got.Type != gjson.Number || math.Abs(got.Float()-wantNum) > tolerance {
		return fmt.Errorf("JSON at %q is %s, want %s", path, got.Raw, want)
	}
	return nil
}

func (w *world) jsonNumber(path, want string) error { return w.jsonClose(path, want, 1e-9) }

// jsonAbout allows for a hand-rounded expectation such as 4.67 for 14/3.
func (w *world) jsonAbout(path, want string) error { return w.jsonClose(path, want, 0.005) }

func (w *world) jsonHalfOf(path, otherPath string) error {
	got, err := w.jsonAt(path)
	if err != nil {
		return err
	}
	other, err := w.jsonAt(otherPath)
	if err != nil {
		return err
	}
	if got.Type != gjson.Number || other.Type != gjson.Number || math.Abs(got.Float()-other.Float()*0.5) > 1e-6 {
		return fmt.Errorf("JSON at %q is %s, want 0.5 * %s (%s)", path, got.Raw, otherPath, other.Raw)
	}
	return nil
}

func (w *world) jsonEquals(path, otherPath string) error {
	got, err := w.jsonAt(path)
	if err != nil {
		return err
	}
	other, err := w.jsonAt(otherPath)
	if err != nil {
		return err
	}
	if got.Type != gjson.Number || other.Type != gjson.Number || math.Abs(got.Float()-other.Float()) > 1e-6 {
		return fmt.Errorf("JSON at %q is %s, want equal to %s (%s)", path, got.Raw, otherPath, other.Raw)
	}
	return nil
}
func (w *world) jsonString(path, want string) error {
	got, err := w.jsonAt(path)
	if err != nil {
		return err
	}
	if got.Type != gjson.String || got.String() != want {
		return fmt.Errorf("JSON at %q is %s, want %q", path, got.Raw, want)
	}
	return nil
}

func (w *world) jsonLen(path string, want int) error {
	got, err := w.jsonAt(path)
	if err != nil {
		return err
	}
	if !got.IsArray() || len(got.Array()) != want {
		return fmt.Errorf("JSON at %q is %s, want %d items", path, got.Raw, want)
	}
	return nil
}

func (w *world) jsonAbsent(path string) error {
	if !gjson.Valid(w.stdout) {
		return fmt.Errorf("stdout is not JSON:\n%s", w.stdout)
	}
	if got := gjson.Get(w.stdout, path); got.Exists() {
		return fmt.Errorf("JSON at %q exists: %s", path, got.Raw)
	}
	return nil
}

func (w *world) userConfigFileExists(name string) error {
	_, err := os.Stat(w.userConfigPath(name))
	return err
}

func (w *world) userConfigFileContains(name, want string) error {
	data, err := os.ReadFile(w.userConfigPath(name))
	if err != nil {
		return err
	}
	if !strings.Contains(string(data), want) {
		return fmt.Errorf("%s does not contain %q:\n%s", name, want, data)
	}
	return nil
}

func (w *world) userConfigFileDoesNotExist(name string) error {
	path := w.userConfigPath(name)
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("user config file %s exists, want absent", name)
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func (w *world) userConfigFileDoesNotContain(name, unwanted string) error {
	data, err := os.ReadFile(w.userConfigPath(name))
	if err != nil {
		return err
	}
	if strings.Contains(string(data), unwanted) {
		return fmt.Errorf("%s contains %q:\n%s", name, unwanted, data)
	}
	return nil
}

func (w *world) fileExists(name string) error {
	_, err := os.Stat(filepath.Join(w.work, name))
	return err
}

func (w *world) fileDoesNotExist(name string) error {
	path := filepath.Join(w.work, name)
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("file %s exists, want absent", name)
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func (w *world) fileContains(name, want string) error {
	data, err := os.ReadFile(filepath.Join(w.work, name))
	if err != nil {
		return err
	}
	if !strings.Contains(string(data), want) {
		return fmt.Errorf("%s does not contain %q:\n%s", name, want, data)
	}
	return nil
}

func (w *world) fileDoesNotContain(name, unwanted string) error {
	data, err := os.ReadFile(filepath.Join(w.work, name))
	if err != nil {
		return err
	}
	if strings.Contains(string(data), unwanted) {
		return fmt.Errorf("%s contains %q:\n%s", name, unwanted, data)
	}
	return nil
}

func (w *world) fileEquals(name string, body *godog.DocString) error {
	data, err := os.ReadFile(filepath.Join(w.work, name))
	if err != nil {
		return err
	}
	want := body.Content + "\n"
	if string(data) != want {
		return fmt.Errorf("%s content mismatch:\ngot:\n%s\nwant:\n%s", name, data, want)
	}
	return nil
}

// sidecarIsInstalled points the command at the Python environment that
// `mise run setup` creates. It fails, rather than skips, when that is missing.
func (w *world) sidecarIsInstalled() error {
	python, err := filepath.Abs(filepath.Join("..", "sidecar", ".venv", "bin", "python"))
	if err != nil {
		return err
	}
	if _, err := os.Stat(python); err != nil {
		return fmt.Errorf("the sidecar environment is missing (%s); run `mise run setup`", python)
	}
	// Scenario HOME is temporary; preserve the installed model cache unless a
	// scenario explicitly redirects HF_HOME.
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	hfHome := os.Getenv("HF_HOME")
	if hfHome == "" {
		if xdgCache := os.Getenv("XDG_CACHE_HOME"); xdgCache != "" {
			hfHome = filepath.Join(xdgCache, "huggingface")
		} else {
			hfHome = filepath.Join(home, ".cache", "huggingface")
		}
	}
	if err := w.setEnv("HF_HOME", hfHome); err != nil {
		return err
	}
	for _, key := range []string{"HF_HUB_CACHE", "HUGGINGFACE_HUB_CACHE"} {
		if val := os.Getenv(key); val != "" {
			if err := w.setEnv(key, val); err != nil {
				return err
			}
		}
	}
	scenarioCacheSet := false
	for _, entry := range w.env {
		if strings.HasPrefix(entry, "SESAME_MODEL_CACHE=") {
			scenarioCacheSet = true
			break
		}
	}
	if cache := strings.TrimSpace(os.Getenv("SESAME_MODEL_CACHE")); cache != "" && !scenarioCacheSet {
		if cache == "~" {
			cache = home
		} else if strings.HasPrefix(cache, "~/") {
			cache = filepath.Join(home, cache[2:])
		}
		if !filepath.IsAbs(cache) {
			cache, err = filepath.Abs(filepath.Join("..", cache))
			if err != nil {
				return err
			}
		}
		if err := w.setEnv("SESAME_MODEL_CACHE", cache); err != nil {
			return err
		}
	}
	return w.setEnv("SESAME_SIDECAR_PYTHON", python)
}
