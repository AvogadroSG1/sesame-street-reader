// Package features runs the Gherkin acceptance contracts in this directory
// against the built command. Every scenario is end-to-end: it writes files to
// a temporary workspace, runs the real binary and inspects what it printed.
package features

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/cucumber/godog"
	"github.com/tidwall/gjson"

	"github.com/AvogadroSG1/sesame-street-reader/internal/sidecarsetup"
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

	binary = filepath.Join(dir, "sesame-street-reader"+exeSuffix())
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
			Tags:     osTags(os.Getenv("BDD_TAGS")),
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
	work          string // the docs repo the command runs in
	config        string // XDG_CONFIG_HOME
	env           []string
	stdout        string
	stderr        string
	exitCode      int
	mcp           *mcpSession       // the running `mcp` child, when a scenario started one
	mcpOthers     []*mcpSession     // servers a scenario set aside to start another
	cleanups      []func()          // run before the scenario's folders are removed
	mcpRequested  []int             // the positions of the last measure_sections request
	skillPages    []string          // every skills/list page the host walked
	tree          map[string]string // a snapshot of the folder tree, for the edit scenarios
	installRun    *sidecarsetup.Run // an install this scenario holds open at the data directory
	collector     *otlpCollector    // the local OTLP receiver a telemetry scenario started
	incomingTrace string            // the trace id a host sent as incoming trace context
	cliBinary     string            // a copy of the command to run instead of the built one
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
		for _, cleanup := range w.cleanups {
			cleanup()
		}
		w.stopMCP()
		_ = os.RemoveAll(filepath.Dir(w.work))
		return ctx, nil
	})

	registerMCPSteps(sc, w)
	registerMCPReuseSteps(sc, w)
	registerMCPRegisterSteps(sc, w)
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
	sc.Step(`^stderr does not contain "([^"]*)"$`, w.stderrDoesNotContain)
	sc.Step(`^the cache directory is "([^"]*)"$`, w.cacheDirectoryIs)
	sc.Step(`^the Sidecar script cache under "([^"]*)" holds the embedded script$`, w.scriptCacheUnderHolds)
	sc.Step(`^the Sidecar script cache under "([^"]*)" holds a corrupted script$`, w.scriptCacheUnderCorrupted)
	sc.Step(`^the Sidecar script cache in the user cache directory holds the embedded script$`, w.scriptCacheInUserCacheHolds)
	sc.Step(`^a fake uv on PATH that records its environment and (succeeds|fails)$`, w.aFakeUV)
	sc.Step(`^the data directory is "([^"]*)"$`, w.dataDirectoryIs)
	sc.Step(`^the local app data directory is "([^"]*)"$`, w.localAppDataIs)
	sc.Step(`^the environment variable "([^"]*)" is the path "([^"]*)"$`, w.setEnvPath)
	sc.Step(`^stderr contains the path "([^"]*)"$`, w.stderrContainsPath)
	sc.Step(`^stdout contains the path "([^"]*)"$`, w.stdoutContainsPath)
	sc.Step(`^the recorded uv environment has "([^"]*)" set to "([^"]*)"$`, w.recordedUVEnvIs)
	sc.Step(`^the recorded uv environment has "([^"]*)" set to the path "([^"]*)"$`, w.recordedUVEnvIsPath)
	sc.Step(`^the recorded uv environment does not set "([^"]*)"$`, w.recordedUVEnvUnset)
	sc.Step(`^I run the parity tool with "([^"]*)"$`, w.iRunParityTool)
	sc.Step(`^the parity tool printed between (\d+) and (\d+) documents$`, w.parityToolPrintedDocuments)
	sc.Step(`^the captured table "([^"]*)" has one digit changed$`, w.capturedTableDigitChanged)
	sc.Step(`^I run the repository tool "([^"]*)" with "([^"]*)"$`, w.iRunRepositoryTool)
	sc.Step(`^the repository file "([^"]*)" exists$`, w.repositoryFileExists)
	sc.Step(`^the JSON file "([^"]*)" at "([^"]*)" is "([^"]*)"$`, w.jsonFileString)
	sc.Step(`^the JSON file "([^"]*)" at "([^"]*)" does not exist$`, w.jsonFileAbsent)
	sc.Step(`^the JSON file "([^"]*)" at "([^"]*)" contains "([^"]*)"$`, w.jsonFileContains)
	sc.Step(`^the zip "([^"]*)" has exactly the entries:$`, w.zipHasExactlyEntries)
	sc.Step(`^the zip "([^"]*)" entry "([^"]*)" equals the file "([^"]*)"$`, w.zipEntryEqualsFile)
	sc.Step(`^the zip "([^"]*)" entry "([^"]*)" equals the repository file "([^"]*)"$`, w.zipEntryEqualsRepositoryFile)
	sc.Step(`^the file "([^"]*)" is the sha256sum line for "([^"]*)"$`, w.fileIsSHA256SumLine)
	sc.Step(`^a zip "([^"]*)" with a sha256sum file and the entries:$`, w.aZipWithSHA256)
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
	return w.runCLI(w.work, strings.Fields(command))
}

// runCLI runs the command in dir with the arguments, as iRun does. The
// arguments are not split, so a path may hold spaces.
func (w *world) runCLI(dir string, args []string) error {
	exe := binary
	if w.cliBinary != "" {
		exe = w.cliBinary
	}
	cmd := exec.Command(exe, args...)
	cmd.Dir = dir
	cmd.Env = w.baseEnv()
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
	python, err := w.realSidecarEnv()
	if err != nil {
		return err
	}
	return w.setEnv("SESAME_SIDECAR_PYTHON", python)
}

// realSidecarEnv sets the model-cache variables the real Sidecar needs under
// the scenario's temporary HOME and returns its interpreter. It does not select
// the interpreter, so a scenario can reach it another way.
func (w *world) realSidecarEnv() (string, error) {
	python, err := filepath.Abs(venvPython(filepath.Join("..", "sidecar")))
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(python); err != nil {
		return "", fmt.Errorf("the sidecar environment is missing (%s); run `mise run setup`", python)
	}
	// Scenario HOME is temporary; preserve the installed model cache unless a
	// scenario explicitly redirects HF_HOME.
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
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
		return "", err
	}
	for _, key := range []string{"HF_HUB_CACHE", "HUGGINGFACE_HUB_CACHE"} {
		if val := os.Getenv(key); val != "" {
			if err := w.setEnv(key, val); err != nil {
				return "", err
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
				return "", err
			}
		}
		if err := w.setEnv("SESAME_MODEL_CACHE", cache); err != nil {
			return "", err
		}
	}
	return python, nil
}

// osTags limits scenarios to the host OS: @windows runs only on Windows and
// @unix runs everywhere else. It is joined with any BDD_TAGS filter.
func osTags(user string) string {
	exclude := "~@windows"
	if runtime.GOOS == "windows" {
		exclude = "~@unix"
	}
	if user == "" {
		return exclude
	}
	return user + " && " + exclude
}

func (w *world) stderrDoesNotContain(unwanted string) error {
	if strings.Contains(w.stderr, unwanted) {
		return fmt.Errorf("stderr contains %q:\n%s", unwanted, w.stderr)
	}
	return nil
}

// cacheDirectoryIs points XDG_CACHE_HOME at an absolute directory beside the
// scenario's docs repo.
func (w *world) cacheDirectoryIs(name string) error {
	return w.setEnv("XDG_CACHE_HOME", filepath.Join(filepath.Dir(w.work), name))
}

// embeddedSidecarScript reads the script the binary embeds, straight from the
// source tree, and names its cache file independently of the implementation.
func embeddedSidecarScript() ([]byte, string, error) {
	body, err := os.ReadFile(filepath.Join("..", "internal", "sidecar", "tunits.py"))
	if err != nil {
		return nil, "", err
	}
	sum := sha256.Sum256(body)
	return body, "tunits-" + hex.EncodeToString(sum[:])[:12] + ".py", nil
}

func scriptCacheFile(base string) (string, []byte, error) {
	body, name, err := embeddedSidecarScript()
	if err != nil {
		return "", nil, err
	}
	return filepath.Join(base, "sesame-street-reader", "sidecar-script", name), body, nil
}

func checkScriptCache(base string) error {
	path, want, err := scriptCacheFile(base)
	if err != nil {
		return err
	}
	got, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("the Sidecar script cache file is missing: %w", err)
	}
	if !bytes.Equal(got, want) {
		return fmt.Errorf("%s does not match the embedded tunits.py (%d bytes, want %d)", path, len(got), len(want))
	}
	return nil
}

func (w *world) scriptCacheUnderHolds(name string) error {
	return checkScriptCache(filepath.Join(filepath.Dir(w.work), name))
}

func (w *world) scriptCacheUnderCorrupted(name string) error {
	path, _, err := scriptCacheFile(filepath.Join(filepath.Dir(w.work), name))
	if err != nil {
		return err
	}
	return write(path, "raise SystemExit('corrupted cache')")
}

// userCacheBase mirrors os.UserCacheDir for the scenario's environment.
func (w *world) userCacheBase() (string, error) {
	home := filepath.Dir(w.work)
	switch runtime.GOOS {
	case "windows":
		for i := len(w.env) - 1; i >= 0; i-- {
			if v, ok := strings.CutPrefix(w.env[i], "LOCALAPPDATA="); ok {
				return v, nil
			}
		}
		return filepath.Join(home, "AppData", "Local"), nil
	case "darwin":
		return filepath.Join(home, "Library", "Caches"), nil
	default:
		return filepath.Join(home, ".cache"), nil
	}
}

func (w *world) scriptCacheInUserCacheHolds() error {
	base, err := w.userCacheBase()
	if err != nil {
		return err
	}
	return checkScriptCache(base)
}

// scenarioPath expands {root} to the scenario's home directory and converts
// "/" to the host separator.
func (w *world) scenarioPath(template string) string {
	return strings.ReplaceAll(filepath.FromSlash(template), "{root}", filepath.Dir(w.work))
}

func (w *world) fakeUVDir() string {
	return filepath.Join(filepath.Dir(w.work), "fake-uv")
}

// aFakeUV puts a uv on PATH that writes its environment to uv-env.txt and
// then exits 0 or 1. It never downloads anything.
func (w *world) aFakeUV(outcome string) error {
	dir := w.fakeUVDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	code := "1"
	if outcome == "succeeds" {
		code = "0"
	}
	log := filepath.Join(dir, "uv-env.txt")
	name, body := "uv", "#!/bin/sh\nenv > '"+log+"'\nexit "+code+"\n"
	if runtime.GOOS == "windows" {
		name, body = "uv.cmd", "@echo off\r\nset > \""+log+"\"\r\nexit /b "+code+"\r\n"
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o755); err != nil {
		return err
	}
	return w.setEnv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func (w *world) dataDirectoryIs(name string) error {
	return w.setEnv("XDG_DATA_HOME", filepath.Join(filepath.Dir(w.work), name))
}

func (w *world) localAppDataIs(name string) error {
	return w.setEnv("LOCALAPPDATA", filepath.Join(filepath.Dir(w.work), name))
}

func (w *world) setEnvPath(key, template string) error {
	return w.setEnv(key, w.scenarioPath(template))
}

func (w *world) stderrContainsPath(template string) error {
	return w.stderrContains(w.scenarioPath(template))
}

func (w *world) stdoutContainsPath(template string) error {
	return w.stdoutContains(w.scenarioPath(template))
}

// recordedUVEnv reads the environment the fake uv saw. Windows `set` and Unix
// `env` both print NAME=VALUE lines.
func (w *world) recordedUVEnv() (map[string]string, error) {
	data, err := os.ReadFile(filepath.Join(w.fakeUVDir(), "uv-env.txt"))
	if err != nil {
		return nil, fmt.Errorf("the fake uv did not run: %w", err)
	}
	env := map[string]string{}
	for _, line := range strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n") {
		if key, value, ok := strings.Cut(line, "="); ok && key != "" {
			if runtime.GOOS == "windows" {
				key = strings.ToUpper(key)
			}
			env[key] = value
		}
	}
	return env, nil
}

func (w *world) recordedUVEnvIs(key, want string) error {
	env, err := w.recordedUVEnv()
	if err != nil {
		return err
	}
	got, ok := env[key]
	if !ok {
		return fmt.Errorf("uv was not given %s", key)
	}
	if got != want {
		return fmt.Errorf("uv was given %s=%q, want %q", key, got, want)
	}
	return nil
}

func (w *world) recordedUVEnvIsPath(key, template string) error {
	return w.recordedUVEnvIs(key, w.scenarioPath(template))
}

func (w *world) recordedUVEnvUnset(key string) error {
	env, err := w.recordedUVEnv()
	if err != nil {
		return err
	}
	if got, ok := env[key]; ok {
		return fmt.Errorf("uv was given %s=%q, want it unset", key, got)
	}
	return nil
}

func exeSuffix() string {
	if runtime.GOOS == "windows" {
		return ".exe"
	}
	return ""
}

// venvPython is the interpreter uv creates in <project>/.venv on this OS.
func venvPython(project string) string {
	if runtime.GOOS == "windows" {
		return filepath.Join(project, ".venv", "Scripts", "python.exe")
	}
	return filepath.Join(project, ".venv", "bin", "python")
}

// windowsPassthrough is the host environment a Windows process needs to start
// subprocesses, find temp space, and load Python.
var windowsPassthrough = []string{
	"SystemRoot", "SystemDrive", "windir", "ComSpec", "PATHEXT", "TEMP", "TMP",
	"PROCESSOR_ARCHITECTURE", "NUMBER_OF_PROCESSORS",
}

// baseEnv is the isolated environment every command starts from. The
// scenario's home holds the user profile, so Windows config and cache
// lookups (APPDATA, LOCALAPPDATA) stay inside the scenario too.
func (w *world) baseEnv() []string {
	home := filepath.Dir(w.work)
	env := []string{
		"PATH=" + os.Getenv("PATH"),
		"HOME=" + home,
		"XDG_CONFIG_HOME=" + w.config,
	}
	if runtime.GOOS == "windows" {
		env = append(env,
			"USERPROFILE="+home,
			"APPDATA="+filepath.Join(home, "AppData", "Roaming"),
			"LOCALAPPDATA="+filepath.Join(home, "AppData", "Local"),
		)
		for _, key := range windowsPassthrough {
			if value := os.Getenv(key); value != "" {
				env = append(env, key+"="+value)
			}
		}
	}
	return env
}

// iRunParityTool runs `go run ./scripts/parity` from the repository root with
// {root} and {binary} expanded in its arguments.
func (w *world) iRunParityTool(args string) error {
	expanded := strings.ReplaceAll(args, "{binary}", binary)
	expanded = strings.ReplaceAll(expanded, "{root}", filepath.Dir(w.work))
	cmd := exec.Command("go", append([]string{"run", "./scripts/parity"}, strings.Fields(expanded)...)...)
	cmd.Dir = ".."
	cmd.Env = append(os.Environ(), w.env...)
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

func (w *world) parityToolPrintedDocuments(lowest, highest int) error {
	count := 0
	for _, line := range strings.Split(w.stdout, "\n") {
		if strings.HasSuffix(strings.TrimSpace(line), ".md") {
			count++
		}
	}
	if count < lowest || count > highest {
		return fmt.Errorf("the parity tool listed %d documents, want %d to %d:\n%s", count, lowest, highest, w.stdout)
	}
	return nil
}

// capturedTableDigitChanged bumps the first digit in the first table row after
// the header, so the table differs by exactly one character.
func (w *world) capturedTableDigitChanged(template string) error {
	path := strings.ReplaceAll(template, "{root}", filepath.Dir(w.work))
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	header := bytes.IndexByte(data, '\n')
	for i := header + 1; header >= 0 && i < len(data); i++ {
		if data[i] >= '0' && data[i] <= '9' {
			data[i] = '0' + (data[i]-'0'+1)%10
			return os.WriteFile(path, data, 0o644)
		}
	}
	return fmt.Errorf("no digit after the header in %s", path)
}

// iRunRepositoryTool runs `go run ./scripts/<tool>` from the repository root
// with {root} expanded in its arguments.
func (w *world) iRunRepositoryTool(tool, args string) error {
	expanded := strings.ReplaceAll(args, "{root}", filepath.Dir(w.work))
	cmd := exec.Command("go", append([]string{"run", "./scripts/" + tool}, strings.Fields(expanded)...)...)
	cmd.Dir = ".."
	cmd.Env = append(os.Environ(), w.env...)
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

func (w *world) repositoryFileExists(name string) error {
	_, err := os.Stat(filepath.Join("..", filepath.FromSlash(name)))
	return err
}

func (w *world) jsonFileAt(template, path string) (gjson.Result, error) {
	data, err := os.ReadFile(strings.ReplaceAll(template, "{root}", filepath.Dir(w.work)))
	if err != nil {
		return gjson.Result{}, err
	}
	if !gjson.ValidBytes(data) {
		return gjson.Result{}, fmt.Errorf("%s is not valid JSON", template)
	}
	return gjson.GetBytes(data, path), nil
}

func (w *world) jsonFileString(template, path, want string) error {
	got, err := w.jsonFileAt(template, path)
	if err != nil {
		return err
	}
	if got.Type != gjson.String || got.String() != want {
		return fmt.Errorf("%s at %q is %s, want %q", template, path, got.Raw, want)
	}
	return nil
}

func (w *world) jsonFileAbsent(template, path string) error {
	got, err := w.jsonFileAt(template, path)
	if err != nil {
		return err
	}
	if got.Exists() {
		return fmt.Errorf("%s at %q exists: %s", template, path, got.Raw)
	}
	return nil
}

// jsonFileContains matches a string value, or any line of a string array
// (Scoop scripts and notes may be either).
func (w *world) jsonFileContains(template, path, want string) error {
	got, err := w.jsonFileAt(template, path)
	if err != nil {
		return err
	}
	text := got.String()
	if got.IsArray() {
		var lines []string
		for _, line := range got.Array() {
			lines = append(lines, line.String())
		}
		text = strings.Join(lines, "\n")
	}
	if !got.Exists() || !strings.Contains(text, want) {
		return fmt.Errorf("%s at %q does not contain %q: %s", template, path, want, got.Raw)
	}
	return nil
}

func (w *world) expandRoot(template string) string {
	return filepath.FromSlash(strings.ReplaceAll(template, "{root}", filepath.ToSlash(filepath.Dir(w.work))))
}

func docLines(body *godog.DocString) []string {
	var lines []string
	for _, line := range strings.Split(body.Content, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

func zipEntries(path string) (map[string][]byte, []string, error) {
	r, err := zip.OpenReader(path)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = r.Close() }()
	entries := map[string][]byte{}
	var names []string
	for _, f := range r.File {
		rc, err := f.Open()
		if err != nil {
			return nil, nil, err
		}
		data, err := io.ReadAll(rc)
		_ = rc.Close()
		if err != nil {
			return nil, nil, err
		}
		entries[f.Name] = data
		names = append(names, f.Name)
	}
	return entries, names, nil
}

func (w *world) zipHasExactlyEntries(template string, body *godog.DocString) error {
	_, names, err := zipEntries(w.expandRoot(template))
	if err != nil {
		return err
	}
	want := docLines(body)
	got := append([]string(nil), names...)
	sort.Strings(got)
	sort.Strings(want)
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		return fmt.Errorf("zip entries = %q, want exactly %q", got, want)
	}
	return nil
}

func (w *world) zipEntryEquals(template, entry string, want []byte) error {
	entries, _, err := zipEntries(w.expandRoot(template))
	if err != nil {
		return err
	}
	got, ok := entries[entry]
	if !ok {
		return fmt.Errorf("zip %s has no entry %q", template, entry)
	}
	if !bytes.Equal(got, want) {
		return fmt.Errorf("zip entry %q differs from the expected content", entry)
	}
	return nil
}

func (w *world) zipEntryEqualsFile(template, entry, file string) error {
	want, err := os.ReadFile(filepath.Join(w.work, file))
	if err != nil {
		return err
	}
	return w.zipEntryEquals(template, entry, want)
}

func (w *world) zipEntryEqualsRepositoryFile(template, entry, file string) error {
	want, err := os.ReadFile(filepath.Join("..", filepath.FromSlash(file)))
	if err != nil {
		return err
	}
	return w.zipEntryEquals(template, entry, want)
}

func (w *world) fileIsSHA256SumLine(sumFile, target string) error {
	data, err := os.ReadFile(filepath.Join(w.work, target))
	if err != nil {
		return err
	}
	sum := sha256.Sum256(data)
	want := hex.EncodeToString(sum[:]) + "  " + filepath.Base(target) + "\n"
	got, err := os.ReadFile(filepath.Join(w.work, sumFile))
	if err != nil {
		return err
	}
	if string(got) != want {
		return fmt.Errorf("%s = %q, want sha256sum line %q", sumFile, got, want)
	}
	return nil
}

// aZipWithSHA256 writes a zip whose entries hold their own names, plus a
// correct sha256sum file beside it, so only the entry list can fail a check.
func (w *world) aZipWithSHA256(template string, body *godog.DocString) error {
	path := w.expandRoot(template)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, name := range docLines(body) {
		f, err := zw.Create(name)
		if err != nil {
			return err
		}
		if _, err := f.Write([]byte(name)); err != nil {
			return err
		}
	}
	if err := zw.Close(); err != nil {
		return err
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		return err
	}
	sum := sha256.Sum256(buf.Bytes())
	line := hex.EncodeToString(sum[:]) + "  " + filepath.Base(path) + "\n"
	return os.WriteFile(path+".sha256", []byte(line), 0o644)
}
