package features

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/cucumber/godog"
	"github.com/tidwall/gjson"

	"github.com/AvogadroSG1/sesame-street-reader/internal/hostenv"
	"github.com/AvogadroSG1/sesame-street-reader/internal/preferences"
)

type ifMatchState struct {
	capturedToken   string
	retargetedToken string

	concurrentMax int
	cliOutput     string
	cliExitCode   int
	cliErr        error
	mcpResp       string
	mcpErr        error
}

func registerMCPIfMatchSteps(sc *godog.ScenarioContext, w *world) {
	state := &ifMatchState{}
	sc.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		*state = ifMatchState{}
		return ctx, nil
	})

	sc.Step(`^I capture the User Preferences if_match token$`, func() error {
		tok, _, _, err := preferences.UserIfMatch(w.ifMatchHostEnv())
		if err != nil {
			return fmt.Errorf("UserIfMatch: %w", err)
		}
		if tok == "" {
			return errors.New("UserIfMatch returned empty token")
		}
		state.capturedToken = tok
		return nil
	})

	sc.Step(`^I capture a retargeted if_match token from another User Preferences directory$`, func() error {
		tok, _, _, err := preferences.UserIfMatch(w.retargetedHostEnv())
		if err != nil {
			return fmt.Errorf("UserIfMatch(retargeted): %w", err)
		}
		if tok == "" {
			return errors.New("UserIfMatch(retargeted) returned empty token")
		}
		if tok == state.capturedToken {
			return errors.New("retargeted token matched captured token")
		}
		state.retargetedToken = tok
		return nil
	})

	sc.Step(`^the host updates the Target Values with the captured if_match token and arguments:$`, func(arguments *godog.DocString) error {
		return w.hostUpdatesTargetValuesWithIfMatch(state.capturedToken, arguments)
	})

	sc.Step(`^the host updates the Target Values with the retargeted if_match token and arguments:$`, func(arguments *godog.DocString) error {
		return w.hostUpdatesTargetValuesWithIfMatch(state.retargetedToken, arguments)
	})

	sc.Step(`^the JSON at "([^"]*)" is (true|false)$`, w.jsonBool)

	sc.Step(`^the tool result and server stderr do not contain the captured if_match token$`, func() error {
		if state.capturedToken == "" {
			return errors.New("no captured if_match token")
		}
		if strings.Contains(w.stdout, state.capturedToken) {
			return fmt.Errorf("tool result leaked captured if_match token:\n%s", w.stdout)
		}
		if w.mcp != nil && strings.Contains(w.mcp.stderr.String(), state.capturedToken) {
			return fmt.Errorf("server stderr leaked captured if_match token:\n%s", w.mcp.stderr.String())
		}
		return nil
	})

	sc.Step(`^a real CLI subprocess runs "([^"]*)" concurrently with the MCP server updating max_sentence_length to (\d+) using the captured if_match token$`, func(command string, maxSentenceLength int) error {
		if state.capturedToken == "" {
			return errors.New("no captured if_match token")
		}
		state.concurrentMax = maxSentenceLength
		args := strings.Fields(command)

		// 1. Deterministic lock-boundary rendezvous proof using the mcpfault
		//    build tag on an isolated scratch User Preferences directory: both
		//    a real CLI subprocess and a real MCP server subprocess must record
		//    errLockBusy via SSR_PREF_LOCK_WAIT_FILE while we hold the lock.
		if err := w.verifyDeterministicLockContention(args, maxSentenceLength); err != nil {
			return err
		}

		// 2. Run the scenario's own shipped CLI binary and running MCP server
		//    concurrently against the scenario's User Preferences file, always
		//    joining both goroutines via sync.WaitGroup on every exit path.
		env := w.ifMatchHostEnv()
		userPath, err := preferences.UserFileIn(env)
		if err != nil {
			return fmt.Errorf("UserFileIn: %w", err)
		}
		exe := binary
		if w.cliBinary != "" {
			exe = w.cliBinary
		}
		encoded, err := json.Marshal(map[string]any{
			"name": "update_target_values",
			"arguments": map[string]any{
				"scope":    "user",
				"set":      map[string]any{"max_sentence_length": maxSentenceLength},
				"if_match": state.capturedToken,
			},
		})
		if err != nil {
			return err
		}

		holdLock, err := preferences.AcquireWriteLock(userPath)
		if err != nil {
			return fmt.Errorf("AcquireWriteLock: %w", err)
		}

		var (
			cliOut  []byte
			cliCode int
			cliErr  error
			mcpResp string
			mcpErr  error
		)
		cliDone := make(chan struct{})
		mcpDone := make(chan struct{})
		var wg sync.WaitGroup
		wg.Add(2)
		defer func() {
			_ = holdLock.Release()
			wg.Wait()
		}()

		go func() {
			defer wg.Done()
			defer close(cliDone)
			cmd := exec.Command(exe, args...)
			cmd.Dir = w.work
			cmd.Env = w.mcpEnv()
			out, runErr := cmd.CombinedOutput()
			cliOut = out
			var exit *exec.ExitError
			switch {
			case errors.As(runErr, &exit):
				cliCode = exit.ExitCode()
			case runErr != nil:
				cliErr = runErr
			}
		}()

		go func() {
			defer wg.Done()
			defer close(mcpDone)
			mcpResp, mcpErr = w.call("tools/call", string(encoded))
		}()

		timer := time.NewTimer(150 * time.Millisecond)
		defer timer.Stop()
		select {
		case <-cliDone:
			return fmt.Errorf("CLI subprocess completed while test held preferences write lock")
		case <-mcpDone:
			return fmt.Errorf("MCP server completed while test held preferences write lock")
		case <-timer.C:
		}

		if err := holdLock.Release(); err != nil {
			return fmt.Errorf("Release holdLock: %w", err)
		}
		wg.Wait()

		state.cliOutput = string(cliOut)
		state.cliExitCode = cliCode
		state.cliErr = cliErr
		state.mcpResp = mcpResp
		state.mcpErr = mcpErr
		return nil
	})

	sc.Step(`^the concurrent CLI and MCP write outcome preserves nominalization_density = 4\.5 and mean_sentence_length = 15\.0 with valid TOML and strict if_match semantics$`, func() error {
		stderrText := ""
		if w.mcp != nil {
			stderrText = w.mcp.stderr.String()
		}
		return verifyConcurrentWriteOutcome(
			w.ifMatchHostEnv(),
			state.capturedToken,
			state.concurrentMax,
			state.cliOutput,
			state.cliExitCode,
			state.cliErr,
			state.mcpResp,
			state.mcpErr,
			stderrText,
		)
	})
}

func (w *world) verifyDeterministicLockContention(cliArgs []string, maxSentenceLength int) error {
	faultBin, err := ensureMCPFaultBinary()
	if err != nil {
		return err
	}
	probeRoot := filepath.Join(filepath.Dir(w.work), "lock-probe")
	probeCfg := filepath.Join(probeRoot, "config")
	probePref := filepath.Join(probeCfg, "sesame-street-reader", "cogload-preferences.toml")
	if err := write(probePref, "[targets]\nnominalization_density = 4.5"); err != nil {
		return fmt.Errorf("write probe preferences: %w", err)
	}
	cliWaitFile := filepath.Join(probeRoot, "cli-waiting")
	mcpWaitFile := filepath.Join(probeRoot, "mcp-waiting")

	probeVars := envSliceToMap(w.mcpEnv())
	probeVars["XDG_CONFIG_HOME"] = probeCfg
	if runtime.GOOS == "windows" {
		probeVars["APPDATA"] = probeCfg
	}
	probeHostEnv := hostenv.New(w.work, probeVars)
	probeTok, probeUserPath, _, err := preferences.UserIfMatch(probeHostEnv)
	if err != nil {
		return fmt.Errorf("probe UserIfMatch: %w", err)
	}

	probeEnvSlice := make([]string, 0, len(probeVars)+1)
	for k, v := range probeVars {
		probeEnvSlice = append(probeEnvSlice, k+"="+v)
	}

	mcpEnv := append(append([]string(nil), probeEnvSlice...), "SSR_PREF_LOCK_WAIT_FILE="+mcpWaitFile)
	probeMCP, err := startMCPChild(faultBin, w.work, mcpEnv)
	if err != nil {
		return fmt.Errorf("start mcpfault probe server: %w", err)
	}
	defer stopMCPChild(probeMCP)

	// Warm up the mcpfault server via modern discovery before acquiring the lock.
	probeMCP.modern = true
	if _, err := probeMCP.call("server/discover", "{}"); err != nil {
		return fmt.Errorf("probe server/discover: %w", err)
	}

	encoded, err := json.Marshal(map[string]any{
		"name": "update_target_values",
		"arguments": map[string]any{
			"scope":    "user",
			"set":      map[string]any{"max_sentence_length": maxSentenceLength},
			"if_match": probeTok,
		},
	})
	if err != nil {
		return err
	}

	holdLock, err := preferences.AcquireWriteLock(probeUserPath)
	if err != nil {
		return fmt.Errorf("probe AcquireWriteLock: %w", err)
	}

	var (
		cliOut  []byte
		cliCode int
		cliErr  error
		mcpResp string
		mcpErr  error
	)
	cliDone := make(chan struct{})
	mcpDone := make(chan struct{})
	probeCtx, probeCancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	wg.Add(2)
	joined := false
	defer func() {
		_ = holdLock.Release()
		if !joined {
			probeCancel()
			stopMCPChild(probeMCP)
			wg.Wait()
		} else {
			probeCancel()
		}
	}()

	cliEnv := append(append([]string(nil), probeEnvSlice...), "SSR_PREF_LOCK_WAIT_FILE="+cliWaitFile)
	go func() {
		defer wg.Done()
		defer close(cliDone)
		cmd := exec.CommandContext(probeCtx, faultBin, cliArgs...)
		cmd.Dir = w.work
		cmd.Env = cliEnv
		out, runErr := cmd.CombinedOutput()
		cliOut = out
		var exit *exec.ExitError
		switch {
		case errors.As(runErr, &exit):
			cliCode = exit.ExitCode()
		case runErr != nil:
			cliErr = runErr
		}
	}()

	go func() {
		defer wg.Done()
		defer close(mcpDone)
		mcpResp, mcpErr = probeMCP.call("tools/call", string(encoded))
	}()

	deadline := time.Now().Add(10 * time.Second)
	for {
		_, cliWaitingErr := os.Stat(cliWaitFile)
		_, mcpWaitingErr := os.Stat(mcpWaitFile)
		if cliWaitingErr == nil && mcpWaitingErr == nil {
			break
		}
		select {
		case <-cliDone:
			return errors.New("probe CLI subprocess finished before both processes hit lock contention")
		case <-mcpDone:
			return errors.New("probe MCP server finished before both processes hit lock contention")
		default:
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("timed out waiting for both probe processes to contend on lock (cliWaiting=%v, mcpWaiting=%v)", cliWaitingErr == nil, mcpWaitingErr == nil)
		}
		time.Sleep(10 * time.Millisecond)
	}

	// Both real OS processes have hit errLockBusy on the shared lock; confirm
	// neither has completed yet.
	select {
	case <-cliDone:
		return errors.New("probe CLI subprocess completed while lock was still held")
	case <-mcpDone:
		return errors.New("probe MCP server completed while lock was still held")
	default:
	}

	if err := holdLock.Release(); err != nil {
		return fmt.Errorf("probe Release holdLock: %w", err)
	}
	wg.Wait()
	joined = true

	return verifyConcurrentWriteOutcome(
		probeHostEnv,
		probeTok,
		maxSentenceLength,
		string(cliOut),
		cliCode,
		cliErr,
		mcpResp,
		mcpErr,
		probeMCP.stderr.String(),
	)
}

func ensureMCPFaultBinary() (string, error) {
	faultBinaryOnce.Do(func() {
		dir, err := os.MkdirTemp("", "ssr-bdd-fault")
		if err != nil {
			faultBinaryErr = err
			return
		}
		faultBinaryPath = filepath.Join(dir, "sesame-street-reader-mcpfault"+exeSuffix())
		build := exec.Command("go", "build", "-tags", "mcpfault", "-o", faultBinaryPath, "..")
		build.Stderr = os.Stderr
		faultBinaryErr = build.Run()
	})
	if faultBinaryErr != nil {
		return "", fmt.Errorf("build the mcpfault test binary: %w", faultBinaryErr)
	}
	return faultBinaryPath, nil
}

func startMCPChild(exe, dir string, env []string) (*mcpSession, error) {
	cmd := exec.Command(exe, "mcp")
	cmd.Dir = dir
	cmd.Env = env
	hostProcessGroup(cmd)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	session := &mcpSession{
		cmd:    cmd,
		stdin:  stdin,
		stderr: &syncBuffer{},
		lines:  make(chan string, 256),
		exited: make(chan struct{}),
	}
	cmd.Stderr = session.stderr
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	go func() {
		reader := bufio.NewReader(stdout)
		for {
			chunk, readErr := reader.ReadString('\n')
			if chunk != "" {
				_, _ = session.raw.Write([]byte(chunk))
				if strings.HasSuffix(chunk, "\n") {
					session.lines <- strings.TrimSuffix(chunk, "\n")
				}
			}
			if readErr != nil {
				close(session.lines)
				return
			}
		}
	}()
	go func() {
		session.exitErr = cmd.Wait()
		close(session.exited)
	}()
	return session, nil
}

func stopMCPChild(session *mcpSession) {
	if session == nil {
		return
	}
	_ = session.stdin.Close()
	select {
	case <-session.exited:
	case <-time.After(10 * time.Second):
		_ = session.cmd.Process.Kill()
		<-session.exited
	}
}

func (s *mcpSession) call(method, params string) (string, error) {
	s.nextID++
	id := s.nextID
	if s.modern {
		params = withModernMeta(params, s.caps)
	}
	message := fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"method":%q,"params":%s}`, id, method, params)
	if err := s.send(message); err != nil {
		return "", err
	}
	return s.await(id)
}

func verifyConcurrentWriteOutcome(
	env hostenv.Env,
	token string,
	maxSentenceLength int,
	cliOutput string,
	cliExitCode int,
	cliErr error,
	mcpResp string,
	mcpErr error,
	stderrText string,
) error {
	if cliErr != nil {
		return fmt.Errorf("concurrent CLI failed to run: %w\noutput: %s", cliErr, cliOutput)
	}
	if cliExitCode != 0 {
		return fmt.Errorf("concurrent CLI exited %d, want 0\noutput: %s", cliExitCode, cliOutput)
	}
	if mcpErr != nil {
		return fmt.Errorf("concurrent MCP call failed: %w", mcpErr)
	}
	if !gjson.Get(mcpResp, "result").Exists() {
		return fmt.Errorf("concurrent MCP response missing result object:\n%s", mcpResp)
	}
	if strings.Contains(mcpResp, token) {
		return fmt.Errorf("concurrent MCP response leaked if_match token:\n%s", mcpResp)
	}
	if strings.Contains(stderrText, token) {
		return fmt.Errorf("concurrent MCP stderr leaked if_match token:\n%s", stderrText)
	}

	payload, err := preferences.LoadUserIn(env)
	if err != nil {
		return fmt.Errorf("User Preferences TOML invalid after concurrent writes: %w", err)
	}
	nom, ok := payload.Get("nominalization_density")
	if !ok || nom.Value != 4.5 {
		return fmt.Errorf("nominalization_density = %+v (ok=%v), want 4.5", nom, ok)
	}
	mean, ok := payload.Get("mean_sentence_length")
	if !ok || mean.Value != 15.0 {
		return fmt.Errorf("mean_sentence_length = %+v (ok=%v), want 15.0", mean, ok)
	}

	isErrRes := gjson.Get(mcpResp, "result.isError")
	if isErrRes.Exists() && isErrRes.Type != gjson.True && isErrRes.Type != gjson.False {
		return fmt.Errorf("result.isError = %s (%v), want JSON boolean\nresponse: %s", isErrRes.Raw, isErrRes.Type, mcpResp)
	}

	maxTarget, hasMax := payload.Get("max_sentence_length")
	if !isErrRes.Exists() || isErrRes.Type == gjson.False {
		val := gjson.Get(mcpResp, "result.structuredContent.targets.max_sentence_length.value")
		if val.Type != gjson.Number || val.Int() != int64(maxSentenceLength) {
			return fmt.Errorf("MCP success targets.max_sentence_length.value = %s (%v), want JSON number %d\nresponse: %s", val.Raw, val.Type, maxSentenceLength, mcpResp)
		}
		if !hasMax || maxTarget.Value != int64(maxSentenceLength) {
			return fmt.Errorf("MCP write succeeded but max_sentence_length = %+v (ok=%v), want %d\nMCP response: %s", maxTarget, hasMax, maxSentenceLength, mcpResp)
		}
		return nil
	}

	code := gjson.Get(mcpResp, "result.structuredContent.code")
	if code.Type != gjson.String || code.String() != "if_match_mismatch" {
		return fmt.Errorf("MCP error code = %s (%v), want JSON string if_match_mismatch\nresponse: %s", code.Raw, code.Type, mcpResp)
	}
	stale := gjson.Get(mcpResp, "result.structuredContent.stale_preview")
	if stale.Type != gjson.True {
		return fmt.Errorf("MCP error stale_preview = %s (%v), want JSON boolean true\nresponse: %s", stale.Raw, stale.Type, mcpResp)
	}
	if text := gjson.Get(mcpResp, "result.content.0.text").String(); !strings.Contains(text, "Nothing was written") {
		return fmt.Errorf("MCP error text missing 'Nothing was written': %q", text)
	}
	if hasMax {
		return fmt.Errorf("MCP returned if_match_mismatch yet max_sentence_length = %+v is on disk", maxTarget)
	}
	return nil
}

func envSliceToMap(entries []string) map[string]string {
	m := make(map[string]string, len(entries))
	for _, entry := range entries {
		if k, v, ok := strings.Cut(entry, "="); ok {
			m[k] = v
		}
	}
	return m
}

func (w *world) ifMatchHostEnv() hostenv.Env {
	return hostenv.New(w.work, envSliceToMap(w.mcpEnv()))
}

func (w *world) retargetedHostEnv() hostenv.Env {
	vars := envSliceToMap(w.mcpEnv())
	other := w.secondProfile()
	vars["XDG_CONFIG_HOME"] = other
	if runtime.GOOS == "windows" {
		vars["APPDATA"] = other
	}
	return hostenv.New(w.work, vars)
}

func (w *world) hostUpdatesTargetValuesWithIfMatch(token string, arguments *godog.DocString) error {
	if token == "" {
		return errors.New("if_match token was not captured")
	}
	var args map[string]any
	if err := json.Unmarshal([]byte(arguments.Content), &args); err != nil {
		return fmt.Errorf("the arguments are not JSON: %w", err)
	}
	if dir, ok := args["directory"].(string); ok {
		args["directory"] = filepath.FromSlash(w.expand(dir))
	}
	args["if_match"] = token
	encoded, err := json.Marshal(map[string]any{"name": "update_target_values", "arguments": args})
	if err != nil {
		return err
	}
	_, err = w.call("tools/call", string(encoded))
	return err
}

func (w *world) jsonBool(path, want string) error {
	v, err := w.jsonAt(path)
	if err != nil {
		return err
	}
	if v.Type != gjson.True && v.Type != gjson.False {
		return fmt.Errorf("at %s: got %s (%v), want boolean %s\nstdout: %s", path, v.Raw, v.Type, want, w.stdout)
	}
	wantBool := want == "true"
	if v.Bool() != wantBool {
		return fmt.Errorf("at %s: got %v, want %v\nstdout: %s", path, v.Bool(), wantBool, w.stdout)
	}
	return nil
}
