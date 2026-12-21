package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"sync"
	"time"
)

// protocolVersion is the legacy initialize path. Every installed channel
// answers it, so one driver covers them all.
const protocolVersion = "2025-06-18"

// lockedBuffer is a bytes.Buffer safe for a copying goroutine and a reader.
type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// session is one `sesame-street-reader mcp` child and the JSON-RPC stream a host
// would hold with it.
type session struct {
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	lines  chan string
	stderr lockedBuffer
	nextID int
	// noise holds every stdout line that was not a JSON-RPC message.
	noise []string
}

func startSession(ctx context.Context, exe string, args, env []string, dir string) (*session, error) {
	cmd := exec.CommandContext(ctx, exe, args...) //nolint:gosec // the executable under test
	cmd.Env = env
	cmd.Dir = dir
	s := &session{cmd: cmd, lines: make(chan string, 64)}
	cmd.Stderr = &s.stderr
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	s.stdin = stdin
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start %s: %w", exe, err)
	}
	go func() {
		defer close(s.lines)
		reader := bufio.NewReader(stdout)
		for {
			line, err := reader.ReadString('\n')
			if line = strings.TrimRight(line, "\r\n"); line != "" {
				s.lines <- line
			}
			if err != nil {
				return
			}
		}
	}()
	return s, nil
}

func (s *session) send(message any) error {
	data, err := json.Marshal(message)
	if err != nil {
		return err
	}
	_, err = s.stdin.Write(append(data, '\n'))
	return err
}

type rpcMessage struct {
	ID     *json.RawMessage `json:"id"`
	Method string           `json:"method"`
	Result json.RawMessage  `json:"result"`
	Error  *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

// parseMessage reports whether line is a JSON-RPC message.
func parseMessage(line string) (rpcMessage, bool) {
	var msg rpcMessage
	if err := json.Unmarshal([]byte(line), &msg); err != nil || (msg.ID == nil && msg.Method == "") {
		return rpcMessage{}, false
	}
	return msg, true
}

// call sends one request and waits for its response. Server requests are
// refused, as a host without that capability would, and anything on stdout that
// is not a JSON-RPC message is recorded as noise.
func (s *session) call(ctx context.Context, method string, params any) (json.RawMessage, error) {
	s.nextID++
	id := s.nextID
	if err := s.send(map[string]any{"jsonrpc": "2.0", "id": id, "method": method, "params": params}); err != nil {
		return nil, fmt.Errorf("%s: send: %w", method, err)
	}
	for {
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("%s: %w", method, ctx.Err())
		case line, ok := <-s.lines:
			if !ok {
				return nil, fmt.Errorf("%s: the server closed stdout before it answered%s", method, s.stderrTail())
			}
			msg, isRPC := parseMessage(line)
			if !isRPC {
				s.noise = append(s.noise, line)
				continue
			}
			if msg.Method != "" {
				if msg.ID != nil {
					_ = s.send(map[string]any{"jsonrpc": "2.0", "id": json.RawMessage(*msg.ID), "error": map[string]any{"code": -32601, "message": "not supported"}})
				}
				continue
			}
			if string(*msg.ID) != fmt.Sprint(id) {
				continue
			}
			if msg.Error != nil {
				return nil, fmt.Errorf("%s: JSON-RPC error %d: %s", method, msg.Error.Code, msg.Error.Message)
			}
			return msg.Result, nil
		}
	}
}

func (s *session) stderrTail() string {
	text := strings.TrimSpace(s.stderr.String())
	if text == "" {
		return ""
	}
	if len(text) > 400 {
		text = "..." + text[len(text)-400:]
	}
	return " (stderr: " + text + ")"
}

// close ends the session the way a host does: close stdin, then wait. A server
// that does not stop is killed, and that is reported.
func (s *session) close() error {
	_ = s.stdin.Close()
	// Read stdout to its end first, so late output is checked and Wait does not
	// close the pipe under the reader.
	drained := time.After(30 * time.Second)
drain:
	for {
		select {
		case line, ok := <-s.lines:
			if !ok {
				break drain
			}
			if _, isRPC := parseMessage(line); !isRPC {
				s.noise = append(s.noise, line)
			}
		case <-drained:
			break drain
		}
	}
	done := make(chan error, 1)
	go func() { done <- s.cmd.Wait() }()
	select {
	case err := <-done:
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return fmt.Errorf("the server exited with code %d after stdin closed%s", exit.ExitCode(), s.stderrTail())
		}
		return err
	case <-time.After(30 * time.Second):
		_ = s.cmd.Process.Kill()
		if err := <-done; err != nil {
			return fmt.Errorf("the server did not stop within 30s of stdin closing (%v)", err)
		}
		return errors.New("the server did not stop within 30s of stdin closing")
	}
}
