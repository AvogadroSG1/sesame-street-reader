// Package sidecar runs the Python sidecar that parses Sentences for the
// syntax-based Cognitive Load Metrics. The sidecar exchanges JSON lines with
// this package over subprocess pipes or a Unix socket. Its program is tunits.py,
// which is embedded in the binary.
//
// A Client is not safe for concurrent use. Every failure is returned as an error.
// A failed Client is closed, and each later call returns the same error.
package sidecar

import (
	"bufio"
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os/exec"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/AvogadroSG1/sesame-street-reader/internal/hostenv"
)

// script is the sidecar program. It runs from a copy in the per-user cache (see
// cachedScript), as `python <cached file>`. Where that cache is unusable, macOS
// and Linux run it as `python -c script` instead (see scriptArgs).
//
//go:embed tunits.py
var script string

// Defaults for a Config that leaves a setting at zero.
const (
	// DefaultStartupTimeout bounds the wait for the ready line. The model is slow to load.
	DefaultStartupTimeout = 180 * time.Second
	// DefaultRequestTimeout bounds one batch: its send and its reply.
	DefaultRequestTimeout = 120 * time.Second
	// DefaultBatchSize is the number of Sentences sent to the sidecar in one batch.
	// Kept modest so CPU GLiNER inference completes well inside DefaultRequestTimeout.
	DefaultBatchSize = 100
	// DefaultCloseTimeout is how long Close waits for the sidecar to exit after its stdin closes.
	DefaultCloseTimeout = 5 * time.Second
	// DefaultIdleTimeout is how long the daemon waits for another connection.
	DefaultIdleTimeout = 10 * time.Minute
)

const (
	// waitDelay bounds how long Wait waits for the pipes once the sidecar has exited.
	// A grandchild that inherited the pipes can hold them open.
	waitDelay       = 2 * time.Second
	exitGrace       = 2 * time.Second // how long a failure waits for the exit status
	stderrTailLimit = 4 << 10         // bytes of stderr kept for error messages
	reasonLimit     = 200             // bytes of a message quoted from the sidecar
)

// Config says how to start the sidecar.
type Config struct {
	// Python is the interpreter to run, such as sidecar/.venv/bin/python.
	Python string
	// StartupTimeout bounds the wait for the ready line. Zero means DefaultStartupTimeout.
	StartupTimeout time.Duration
	// RequestTimeout bounds one batch: its send and its reply. Zero means DefaultRequestTimeout.
	RequestTimeout time.Duration
	// BatchSize is the number of Sentences per batch. Zero means DefaultBatchSize.
	BatchSize int
	// CloseTimeout bounds how long Close waits before it kills the sidecar. Zero means DefaultCloseTimeout.
	CloseTimeout time.Duration
	// UseDaemon lets Connect reuse or launch a Unix-socket daemon.
	UseDaemon bool
	// IdleTimeout sets the daemon's idle lifetime. Zero means DefaultIdleTimeout.
	IdleTimeout time.Duration
	// SocketDir overrides the default per-user socket directory.
	SocketDir string
	// Revision is the managed install revision of the Sidecar root in use. It is
	// part of the daemon key, so a repair selects a new daemon, and of the key a
	// private child is reused under. Empty means a legacy installation with no
	// marker, or an interpreter outside the managed root.
	Revision string
	// Env is the environment the sidecar's directories, caches and child process
	// come from. Nil means the process environment, which the child inherits.
	Env *hostenv.Env
}

// env returns the configured environment, or the process environment.
func (c Config) env() hostenv.Env {
	if c.Env == nil {
		return hostenv.Env{}
	}
	return *c.Env
}

// childEnv returns the environment of the sidecar process. Nil makes the child
// inherit the process environment.
func childEnv(cfg Config) []string {
	return cfg.env().Environ()
}

// cacheVariables are the variables that choose where the models are read from.
var cacheVariables = [...]string{"SESAME_MODEL_CACHE", "HF_HOME", "HF_HUB_CACHE", "HUGGINGFACE_HUB_CACHE"}

// ReuseKey identifies what a running private child was started with: the
// interpreter, the managed revision and the model caches. A child is reused only
// while the key of the next call equals its own.
func (c Config) ReuseKey() string {
	env := c.env()
	parts := []string{c.Python, c.Revision}
	for _, name := range cacheVariables {
		parts = append(parts, env.Getenv(name))
	}
	return strings.Join(parts, "\x00")
}

// ModelCapability describes whether one model-backed capability is available.
type ModelCapability struct {
	Available bool   `json:"available"`
	Model     string `json:"model,omitempty"`
	Revision  string `json:"revision,omitempty"`
	Reason    string `json:"reason,omitempty"`
}

// Capabilities reports the independent model-backed capabilities of the sidecar.
type Capabilities struct {
	Spacy  ModelCapability `json:"spacy"`
	Gliner ModelCapability `json:"gliner"`
}

// Span is a half-open character range within one Sentence.
type Span struct {
	Start int `json:"start"`
	End   int `json:"end"`
}

// InlineEnumeration is a 3-or-more-item coordination chain within a Sentence.
type InlineEnumeration struct {
	Start int `json:"start"`
	End   int `json:"end"`
	Items int `json:"items"`
}

// EntitySpan is a GLiNER entity within one Sentence.
type EntitySpan struct {
	Text       string  `json:"text"`
	Normalized string  `json:"normalized"`
	Label      string  `json:"label,omitempty"`
	Start      int     `json:"start"`
	End        int     `json:"end"`
	Score      float64 `json:"score"`
}

// ControlFlow holds per-Sentence control-flow structural counts extracted by
// the Python sidecar.
type ControlFlow struct {
	CondClauses  int `json:"cond_clauses"`
	WhenClauses  int `json:"when_clauses"`
	MaxCondDepth int `json:"max_cond_depth"`
	ElseBranches int `json:"else_branches"`
	RetryLoops   int `json:"retry_loops"`
	ParallelOps  int `json:"parallel_ops"`
}

// StateTransitionFromTo is an explicit "from X to Y" transition span pair in a Sentence.
type StateTransitionFromTo struct {
	From         Span `json:"from"`
	To           Span `json:"to"`
	HasStateNoun bool `json:"has_state_noun,omitempty"`
}

// StateTransitionTo is an explicit "to/into STATE" target span in a Sentence.
type StateTransitionTo struct {
	To           Span `json:"to"`
	HasStateNoun bool `json:"has_state_noun,omitempty"`
}

// StateTransitionState is a state-token span for an EARS while guard or
// standalone lifecycle predicate in a Sentence.
type StateTransitionState struct {
	State Span `json:"state"`
	Exit  bool `json:"exit,omitempty"`
}

// StateTransitions holds per-Sentence state-transition span primitives extracted
// by the Python sidecar in syntaxText character coordinates.
type StateTransitions struct {
	FromTo       []StateTransitionFromTo `json:"from_to"`
	ToState      []StateTransitionTo     `json:"to_state"`
	EarsWhile    []StateTransitionState  `json:"ears_while"`
	LifecycleOps []StateTransitionState  `json:"lifecycle_ops"`
}

// EntityInteraction is a directed predicate-argument interaction frame in a
// Sentence in syntaxText character coordinates.
type EntityInteraction struct {
	Predicate      string `json:"predicate"`
	SubjectSpan    *Span  `json:"subject_span"`
	SubjectPronoun bool   `json:"subject_pronoun"`
	ObjectSpans    []Span `json:"object_spans"`
	RecipientSpans []Span `json:"recipient_spans"`
	PredicateGroup int    `json:"predicate_group,omitempty"`
}

// Result is the parse of one Sentence.
type Result struct {
	// Fragment reports whether the Sentence has no T-unit.
	Fragment bool `json:"fragment"`
	// TUnits lists the T-units in order. It is empty for a fragment.
	TUnits []TUnit `json:"t_units"`
	// ActionUnits is the number of distinct action predicates in the Sentence.
	ActionUnits int `json:"action_units"`
	// InlineEnumerations lists detected inline enumeration chains.
	InlineEnumerations []InlineEnumeration `json:"inline_enumerations"`
	// Entities lists normalized GLiNER entity spans when GLiNER is available.
	Entities []EntitySpan `json:"entities,omitempty"`
	// GlinerError reports an inference error without affecting spaCy results.
	GlinerError string `json:"gliner_error,omitempty"`
	// NsubjSpan is the root clause's grammatical subject span, when present.
	NsubjSpan *Span `json:"nsubj_span"`
	// ControlFlow holds control-flow branching, loop, and parallelism counts.
	ControlFlow ControlFlow `json:"control_flow"`
	// StateTransitions holds state-transition span primitives in syntaxText coordinates.
	StateTransitions StateTransitions `json:"state_transitions"`
	// EntityInteractions holds directed predicate-argument interaction frames.
	EntityInteractions []EntityInteraction `json:"entity_interactions"`
}

// TUnit is one T-unit of a Sentence.
type TUnit struct {
	// Clauses is the number of Clauses that belong to the T-unit.
	Clauses int `json:"clauses"`
	// Start is the character offset where the T-unit starts in the Sentence.
	Start int `json:"start"`
	// End is the character offset just after the T-unit, in the Sentence.
	End int `json:"end"`
}

// Client is a running sidecar.
type Client struct {
	cfg     Config
	conn    net.Conn
	cmd     *exec.Cmd
	stdin   io.WriteCloser
	stdoutR *io.PipeReader
	stdoutW *io.PipeWriter // the sidecar's stdout, copied here by os/exec
	lines   chan []byte    // reply lines; closed when stdout ends
	stderr  *tail

	capabilities Capabilities

	exited  chan struct{} // closed once the process has been waited for
	waitErr error         // written before exited is closed
	quit    chan struct{} // closed by Close

	// job is the Windows Job Object that holds the sidecar's process tree. It
	// is nil on other platforms, for a daemon connection, and when jobErr is set.
	job io.Closer
	// jobErr says why the Job Object could not be set up. Close then kills
	// only the direct child.
	jobErr error

	nextID    int
	broken    error
	closeOnce sync.Once
	closeErr  error
}

// JobFallbackErr reports why the sidecar could not be put in a Windows Job
// Object, in which case Close kills only the direct child. It is nil when the
// Job Object works, on other platforms, and for a daemon connection. The
// sidecar runs normally either way.
func (c *Client) JobFallbackErr() error {
	return c.jobErr
}

// Private reports whether this client owns a subprocess of its own, as opposed
// to a connection to the shared daemon. Closing a private client stops the
// subprocess; closing a daemon connection leaves the daemon running.
func (c *Client) Private() bool { return c.conn == nil }

// Exited reports whether the private subprocess has exited. A daemon connection
// has no subprocess, so it reports false.
func (c *Client) Exited() bool {
	if c.exited == nil {
		return false
	}
	select {
	case <-c.exited:
		return true
	default:
		return false
	}
}

// Connect reuses or launches a daemon when requested and supported. Otherwise,
// it starts a subprocess for this client.
func Connect(ctx context.Context, cfg Config) (*Client, error) {
	if cfg.Python == "" {
		return nil, errors.New("no Python interpreter is set")
	}
	if !cfg.UseDaemon || !daemonSupported {
		return Start(ctx, cfg)
	}
	return connectDaemon(ctx, withDefaults(cfg))
}

// Start runs the sidecar and waits for its ready line. The wait ends when the
// ready line arrives, when the process exits, when ctx is done or when the
// startup timeout passes. On failure the process is stopped.
func Start(ctx context.Context, cfg Config) (*Client, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if cfg.Python == "" {
		return nil, errors.New("no Python interpreter is set")
	}
	cfg = withDefaults(cfg)

	args, err := scriptArgs(cfg)
	if err != nil {
		return nil, err
	}
	cmd := exec.Command(cfg.Python, args...)
	cmd.Env = childEnv(cfg)
	configureProcess(cmd)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("open sidecar stdin: %w", err)
	}
	// Stdout and stderr are not *os.File values, so os/exec copies them and Wait
	// waits for the copies. Wait returns within waitDelay even when a grandchild
	// still holds the pipes.
	stdoutR, stdoutW := io.Pipe()
	stderr := &tail{limit: stderrTailLimit}
	cmd.Stdout = stdoutW
	cmd.Stderr = stderr
	cmd.WaitDelay = waitDelay
	if err := cmd.Start(); err != nil {
		_ = stdin.Close()
		_ = stdoutW.Close()
		_ = stdoutR.Close()
		return nil, fmt.Errorf("start %s: %w", cfg.Python, err)
	}
	// A Job Object failure never fails the sidecar: Close falls back to killing
	// the direct child, and the caller can report JobFallbackErr.
	job, jobErr := attachJob(cmd)

	c := &Client{
		job:     job,
		jobErr:  jobErr,
		cfg:     cfg,
		cmd:     cmd,
		stdin:   stdin,
		stdoutR: stdoutR,
		stdoutW: stdoutW,
		lines:   make(chan []byte),
		stderr:  stderr,
		exited:  make(chan struct{}),
		quit:    make(chan struct{}),
	}
	go c.readStdout()
	go c.wait()

	line, err := c.readLine(ctx, cfg.StartupTimeout, "ready line")
	if err != nil {
		if ctx.Err() != nil {
			// An interpreter that is still loading cannot stop by reading EOF.
			_ = killGroup(c.cmd)
		}
		_ = c.Close()
		return nil, fmt.Errorf("the sidecar did not start: %w", err)
	}
	c.capabilities, err = parseReadyLine(line)
	if err != nil {
		_ = c.Close()
		return nil, err
	}
	return c, nil
}

func parseReadyLine(line []byte) (Capabilities, error) {
	var ready readyLine
	if err := json.Unmarshal(line, &ready); err != nil {
		return Capabilities{}, fmt.Errorf("the sidecar sent a bad ready line %q: %w", reasonText(string(line)), err)
	}
	if !ready.Ready {
		reason := ready.Error
		if reason == "" {
			reason = "it reported that it is not ready"
		}
		return Capabilities{}, &notReadyError{reason: reason, socketError: ready.SocketError}
	}
	if ready.Capabilities == nil {
		return Capabilities{
			Spacy:  ModelCapability{Available: true, Model: ready.Model},
			Gliner: ModelCapability{Available: false, Reason: "the sidecar did not report GLiNER capability"},
		}, nil
	}
	return *ready.Capabilities, nil
}

// withDefaults fills the settings that a Config leaves at zero.
func withDefaults(cfg Config) Config {
	if cfg.StartupTimeout <= 0 {
		cfg.StartupTimeout = DefaultStartupTimeout
	}
	if cfg.RequestTimeout <= 0 {
		cfg.RequestTimeout = DefaultRequestTimeout
	}
	if cfg.BatchSize <= 0 {
		cfg.BatchSize = DefaultBatchSize
	}
	if cfg.CloseTimeout <= 0 {
		cfg.CloseTimeout = DefaultCloseTimeout
	}
	if cfg.IdleTimeout <= 0 {
		cfg.IdleTimeout = DefaultIdleTimeout
	}
	return cfg
}

// Capabilities reports the models that the sidecar made available at startup.
func (c *Client) Capabilities() Capabilities {
	return c.capabilities
}

// Parse sends Sentences in batches of at most Config.BatchSize and returns one
// Result per Sentence, in order.
func (c *Client) Parse(ctx context.Context, sentences []string) ([]Result, error) {
	return c.ParseWithSpans(ctx, sentences, nil, nil)
}

// ParseWithSpans sends per-Sentence Immutable Term and masked Code Span / URL
// ranges. Either range collection may be nil, or must contain one span list per
// Sentence.
func (c *Client) ParseWithSpans(ctx context.Context, sentences []string, immutableSpans, codeSpans [][]Span) ([]Result, error) {
	if c.broken != nil {
		return nil, c.broken
	}
	if len(immutableSpans) != 0 && len(immutableSpans) != len(sentences) {
		return nil, fmt.Errorf("got immutable spans for %d sentences, want %d", len(immutableSpans), len(sentences))
	}
	if codeSpans != nil && len(codeSpans) != len(sentences) {
		return nil, fmt.Errorf("got code spans for %d sentences, want %d", len(codeSpans), len(sentences))
	}
	results := make([]Result, 0, len(sentences))
	for start := 0; start < len(sentences); start += c.cfg.BatchSize {
		end := min(start+c.cfg.BatchSize, len(sentences))
		var batchSpans, batchCodeSpans [][]Span
		if len(immutableSpans) != 0 {
			batchSpans = immutableSpans[start:end]
		}
		if codeSpans != nil {
			batchCodeSpans = codeSpans[start:end]
		}
		batch, err := c.parseBatch(ctx, sentences[start:end], batchSpans, batchCodeSpans)
		if err != nil {
			return nil, c.fail(err)
		}
		results = append(results, batch...)
	}
	return results, nil
}

// parseBatch sends one batch and reads its reply, within the request timeout each.
func (c *Client) parseBatch(ctx context.Context, sentences []string, immutableSpans, codeSpans [][]Span) ([]Result, error) {
	c.nextID++
	id := c.nextID
	hasSpans := false
	for _, spans := range immutableSpans {
		if len(spans) != 0 {
			hasSpans = true
			break
		}
	}
	var requestSpans [][]Span
	if hasSpans {
		requestSpans = make([][]Span, len(immutableSpans))
		for i, spans := range immutableSpans {
			if spans == nil {
				requestSpans[i] = []Span{}
			} else {
				requestSpans[i] = spans
			}
		}
	}
	var requestCodeSpans [][]Span
	if codeSpans != nil {
		requestCodeSpans = make([][]Span, len(codeSpans))
		for i, spans := range codeSpans {
			if spans == nil {
				requestCodeSpans[i] = []Span{}
			} else {
				requestCodeSpans[i] = spans
			}
		}
	}
	body, err := json.Marshal(request{
		ID:             id,
		Sentences:      sentences,
		ImmutableSpans: requestSpans,
		CodeSpans:      requestCodeSpans,
	})
	if err != nil {
		return nil, fmt.Errorf("encode the sidecar request: %w", err)
	}
	body = append(body, '\n')
	if err := c.write(ctx, body); err != nil {
		return nil, err
	}
	line, err := c.readLine(ctx, c.cfg.RequestTimeout, "reply")
	if err != nil {
		return nil, err
	}
	return decodeReplyForSentences(line, id, sentences)
}

// Close disconnects from a daemon without stopping it. For a subprocess it
// closes stdin and kills the process tree if it has not exited within
// CloseTimeout. Any grandchild holding the pipes is killed too: on Unix through
// the process group, and on Windows by closing the Job Object. Without a Job
// Object (see JobFallbackErr) only the direct child is killed on Windows. It is
// safe to call more than once.
func (c *Client) Close() error {
	c.closeOnce.Do(func() {
		close(c.quit)
		if c.conn != nil {
			c.closeErr = c.conn.Close()
			return
		}
		// Closing the reader stops the copy from stdout, so Wait cannot block on it.
		_ = c.stdoutR.Close()
		_ = c.stdin.Close()
		select {
		case <-c.exited:
		case <-time.After(c.cfg.CloseTimeout):
			c.closeErr = c.killTree()
			<-c.exited
		}
		// The sidecar has been waited for. Kill only what it left behind, so a
		// grandchild that outlived it is not left running.
		if err := c.killDescendants(); err != nil && c.closeErr == nil {
			c.closeErr = err
		}
	})
	return c.closeErr
}

// killChild kills the direct child. Tests replace it to observe when Close
// kills the sidecar itself.
var killChild = killProcess

// killTree stops a sidecar that is still running, with any grandchild. Closing
// the Job Object, if there is one, kills every process in it, so the direct
// child is not killed separately: on Windows that would race the job's own kill.
// Without a Job Object, or when closing it fails, it kills the process group
// (on Unix) and the direct child.
func (c *Client) killTree() error {
	var err error
	if c.job != nil {
		job := c.job
		c.job = nil
		if err = job.Close(); err == nil {
			return nil
		}
	}
	killGroupMembers(c.cmd)
	if killErr := killChild(c.cmd); err == nil {
		err = killErr
	}
	return err
}

// killDescendants runs once the sidecar has been waited for. It closes the Job
// Object, if one is still open, or kills the process group, and never touches
// the direct child, whose process handle Wait has released.
func (c *Client) killDescendants() error {
	if c.job != nil {
		job := c.job
		c.job = nil
		return job.Close()
	}
	killGroupMembers(c.cmd)
	return nil
}

// fail marks the Client as broken, stops the process and returns err.
func (c *Client) fail(err error) error {
	c.broken = err
	_ = c.Close()
	return err
}

// write sends one batch. A send that the process does not take within the request
// timeout is an error, because the pipe may be full and the process stuck.
func (c *Client) write(ctx context.Context, body []byte) error {
	var transport io.Writer = c.stdin
	if c.conn != nil {
		transport = c.conn
	}
	done := make(chan error, 1)
	go func() {
		_, err := transport.Write(body)
		done <- err
	}()
	timer := time.NewTimer(c.cfg.RequestTimeout)
	defer timer.Stop()
	select {
	case err := <-done:
		if err != nil {
			if c.conn == nil {
				err = c.exitCause(err)
			}
			return fmt.Errorf("send the request to the sidecar: %w", err)
		}
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return fmt.Errorf("the sidecar did not take the request within %s", c.cfg.RequestTimeout)
	}
}

// readLine returns the next line from the sidecar. It waits at most timeout, and
// stops early when ctx is done. what names the line in the timeout error.
func (c *Client) readLine(ctx context.Context, timeout time.Duration, what string) ([]byte, error) {
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case line, ok := <-c.lines:
		if !ok {
			return nil, c.exitError()
		}
		return line, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-timer.C:
		return nil, fmt.Errorf("no %s within %s", what, timeout)
	}
}

// exitError explains that the sidecar's stdout ended. It adds the exit status and
// the last line of stderr, when the process has been waited for in time.
func (c *Client) exitError() error {
	if c.conn != nil {
		return errors.New("the sidecar daemon closed the connection")
	}
	exited := false
	select {
	case <-c.exited:
		exited = true
	case <-time.After(exitGrace):
	}
	msg := "the sidecar exited"
	if exited && c.waitErr != nil {
		msg += ": " + c.waitErr.Error()
	}
	if text := reasonText(c.stderr.String()); text != "" {
		msg += "; stderr: " + text
	}
	return errors.New(msg)
}

// exitCause returns the error to report for a failed send. A send fails when the
// process has gone, and the exit explanation is more useful than the broken-pipe
// error. The process may still be on its way out, so the wait is short.
func (c *Client) exitCause(err error) error {
	select {
	case <-c.exited:
		return c.exitError()
	case <-time.After(exitGrace):
		return err
	}
}

// readStdout forwards protocol lines and closes lines when the transport ends.
func (c *Client) readStdout() {
	defer close(c.lines)
	var transport io.Reader = c.stdoutR
	if c.conn != nil {
		transport = c.conn
	}
	br := bufio.NewReaderSize(transport, 64<<10)
	for {
		line, err := br.ReadBytes('\n')
		if err != nil {
			return
		}
		select {
		case c.lines <- line:
		case <-c.quit:
			return
		}
	}
}

// wait reaps the process. Once it has gone, stdout ends for the reader.
func (c *Client) wait() {
	c.waitErr = c.cmd.Wait()
	_ = c.stdoutW.Close()
	close(c.exited)
}

type request struct {
	ID             int      `json:"id"`
	Sentences      []string `json:"sentences"`
	ImmutableSpans [][]Span `json:"immutable_spans,omitempty"`
	CodeSpans      [][]Span `json:"code_spans,omitempty"`
}

type readyLine struct {
	Ready        bool          `json:"ready"`
	Model        string        `json:"model"`
	Error        string        `json:"error"`
	SocketError  bool          `json:"socket_error,omitempty"`
	Capabilities *Capabilities `json:"capabilities"`
}

type notReadyError struct {
	reason      string
	socketError bool
}

func (e *notReadyError) Error() string {
	return "the sidecar is not ready: " + e.reason
}

type reply struct {
	ID      *int     `json:"id"`
	Results []Result `json:"results"`
	Error   *string  `json:"error"`
}

// decodeReply checks a reply against the request it answers: the id, the number
// of results, the shape of each T-unit, and that a Sentence which is not a
// fragment has at least one T-unit.
func decodeReply(line []byte, id, sentences int) ([]Result, error) {
	return decodeReplyWithRuneLens(line, id, sentences, nil)
}

// decodeReplyForSentences validates a reply using the exact rune length of each
// request Sentence so out-of-range entity-interaction spans are rejected.
func decodeReplyForSentences(line []byte, id int, sentences []string) ([]Result, error) {
	lens := make([]int, len(sentences))
	for i, s := range sentences {
		lens[i] = utf8.RuneCountInString(s)
	}
	return decodeReplyWithRuneLens(line, id, len(sentences), lens)
}

func decodeReplyWithRuneLens(line []byte, id, sentences int, sentenceRuneLens []int) ([]Result, error) {
	var r reply
	if err := json.Unmarshal(line, &r); err != nil {
		return nil, fmt.Errorf("the sidecar sent a bad reply %q: %w", reasonText(string(line)), err)
	}
	if r.Error != nil {
		return nil, fmt.Errorf("the sidecar reported an error: %s", reasonText(*r.Error))
	}
	if r.ID == nil || *r.ID != id {
		return nil, fmt.Errorf("the sidecar replied to request %v, want %d", idText(r.ID), id)
	}
	if len(r.Results) != sentences {
		return nil, fmt.Errorf("the sidecar returned %d results for %d sentences", len(r.Results), sentences)
	}
	for i, result := range r.Results {
		if !result.Fragment && len(result.TUnits) == 0 {
			return nil, fmt.Errorf("the sidecar returned no T-unit for sentence %d, which is not a fragment", i+1)
		}
		for _, t := range result.TUnits {
			if t.Clauses < 0 || t.Start < 0 || t.End < t.Start {
				return nil, fmt.Errorf("the sidecar returned a bad T-unit %+v", t)
			}
		}
		for _, enumeration := range result.InlineEnumerations {
			if enumeration.Start < 0 || enumeration.End <= enumeration.Start || enumeration.Items < 3 {
				return nil, fmt.Errorf("the sidecar returned a bad inline enumeration %+v", enumeration)
			}
		}
		cf := result.ControlFlow
		if cf.CondClauses < 0 || cf.WhenClauses < 0 || cf.MaxCondDepth < 0 || cf.ElseBranches < 0 || cf.RetryLoops < 0 || cf.ParallelOps < 0 {
			return nil, fmt.Errorf("the sidecar returned a bad control flow %+v", cf)
		}
		if err := validateStateTransitions(result.StateTransitions); err != nil {
			return nil, err
		}
		maxEnd := -1
		if sentenceRuneLens != nil {
			maxEnd = sentenceRuneLens[i]
		}
		if err := validateEntityInteractions(result.EntityInteractions, maxEnd); err != nil {
			return nil, err
		}
	}
	return r.Results, nil
}

func validStateSpan(s Span) bool {
	return s.Start >= 0 && s.End > s.Start
}

func validBoundedSpan(s Span, maxEnd int) bool {
	if !validStateSpan(s) {
		return false
	}
	return maxEnd < 0 || s.End <= maxEnd
}

func validateStateTransitions(st StateTransitions) error {
	for _, item := range st.FromTo {
		if !validStateSpan(item.From) || !validStateSpan(item.To) {
			return fmt.Errorf("the sidecar returned a bad state transition %+v", item)
		}
	}
	for _, item := range st.ToState {
		if !validStateSpan(item.To) {
			return fmt.Errorf("the sidecar returned a bad state transition %+v", item)
		}
	}
	for _, item := range st.EarsWhile {
		if !validStateSpan(item.State) {
			return fmt.Errorf("the sidecar returned a bad state transition %+v", item)
		}
	}
	for _, item := range st.LifecycleOps {
		if !validStateSpan(item.State) {
			return fmt.Errorf("the sidecar returned a bad state transition %+v", item)
		}
	}
	return nil
}

func validateEntityInteractions(interactions []EntityInteraction, maxEnd int) error {
	for _, item := range interactions {
		if item.PredicateGroup < 0 {
			return fmt.Errorf("the sidecar returned a bad entity interaction %+v", item)
		}
		if item.SubjectSpan != nil && !validBoundedSpan(*item.SubjectSpan, maxEnd) {
			return fmt.Errorf("the sidecar returned a bad entity interaction %+v", item)
		}
		for _, sp := range item.ObjectSpans {
			if !validBoundedSpan(sp, maxEnd) {
				return fmt.Errorf("the sidecar returned a bad entity interaction %+v", item)
			}
		}
		for _, sp := range item.RecipientSpans {
			if !validBoundedSpan(sp, maxEnd) {
				return fmt.Errorf("the sidecar returned a bad entity interaction %+v", item)
			}
		}
	}
	return nil
}
func idText(id *int) string {
	if id == nil {
		return "null"
	}
	return fmt.Sprint(*id)
}

// reasonText makes one short line of text for an error message. Only the last
// non-empty line is kept, whitespace is collapsed to single spaces, and the result
// is clipped to reasonLimit bytes on a rune boundary.
func reasonText(text string) string {
	last := ""
	for _, line := range strings.Split(text, "\n") {
		if strings.TrimSpace(line) != "" {
			last = line
		}
	}
	line := strings.Join(strings.Fields(last), " ")
	if len(line) <= reasonLimit {
		return line
	}
	const ellipsis = "…"
	cut := reasonLimit - len(ellipsis)
	for cut > 0 && !utf8.RuneStart(line[cut]) {
		cut--
	}
	return line[:cut] + ellipsis
}

// tail keeps the last limit bytes written to it.
type tail struct {
	mu    sync.Mutex
	limit int
	buf   []byte
}

// Write keeps the end of p. It reports all of p as written, as io.Writer requires,
// so that a copy from stderr never stops early.
func (t *tail) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	n := len(p)
	if len(p) > t.limit {
		p = p[len(p)-t.limit:]
	}
	t.buf = append(t.buf, p...)
	if over := len(t.buf) - t.limit; over > 0 {
		t.buf = bytes.Clone(t.buf[over:])
	}
	return n, nil
}

func (t *tail) String() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return strings.TrimSpace(string(t.buf))
}
