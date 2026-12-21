package mcpserver_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/tidwall/gjson"

	"github.com/AvogadroSG1/sesame-street-reader/internal/hostenv"
	"github.com/AvogadroSG1/sesame-street-reader/internal/mcpserver"
)

const modernMeta = `{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientCapabilities":{}}`

// host is a raw JSON-RPC peer of an in-process server. It holds every byte the
// server wrote to its stdout stream.
type host struct {
	t      *testing.T
	in     *io.PipeWriter
	out    *io.PipeReader
	lines  chan string
	mu     sync.Mutex
	raw    bytes.Buffer
	stderr bytes.Buffer
	done   chan struct{}
	nextID int
}

// startHost runs a server over pipes. dir is its startup directory; vars set the
// environment. The server stops when the test ends.
func startHost(t *testing.T, dir string, vars map[string]string, tune func(*mcpserver.Config)) *host {
	t.Helper()
	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	h := &host{t: t, in: inW, out: outR, lines: make(chan string, 64), done: make(chan struct{})}
	cfg := mcpserver.Config{
		Version:  "test",
		Env:      hostenv.New(dir, vars),
		StartDir: dir,
		Err:      &lockedWriter{mu: &h.mu, buf: &h.stderr},
	}
	if tune != nil {
		tune(&cfg)
	}
	// A server that builds its own grants must release them when it stops.
	ownGrants := cfg.Grants == nil
	server := mcpserver.New(cfg)
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		_ = server.Run(ctx, inR, outW)
		_ = outW.Close()
		close(h.done)
	}()
	go func() {
		reader := bufio.NewReader(outR)
		for {
			chunk, err := reader.ReadString('\n')
			h.mu.Lock()
			h.raw.WriteString(chunk)
			h.mu.Unlock()
			if strings.HasSuffix(chunk, "\n") {
				h.lines <- strings.TrimSuffix(chunk, "\n")
			}
			if err != nil {
				close(h.lines)
				return
			}
		}
	}()
	t.Cleanup(func() {
		_ = inW.Close()
		select {
		case <-h.done:
			if ownGrants {
				if got := openDescriptorsOf(t, dir); got > 0 {
					t.Errorf("%d descriptors still hold %s after the server stopped", got, dir)
				}
			}
		case <-time.After(10 * time.Second):
			cancel()
		}
	})
	return h
}

type lockedWriter struct {
	mu  *sync.Mutex
	buf *bytes.Buffer
}

func (w *lockedWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.buf.Write(p)
}

// call sends one request and returns its response line.
func (h *host) call(method, params string, modern bool) string {
	h.t.Helper()
	if modern {
		return h.callMeta(method, params, modernMeta)
	}
	return h.callMeta(method, params, "")
}

// callMeta is call with the per-request _meta of a 2026-07-28 host, which says
// what the host supports. An empty meta sends none.
func (h *host) callMeta(method, params, meta string) string {
	h.t.Helper()
	h.nextID++
	if meta != "" {
		var fields map[string]json.RawMessage
		if err := json.Unmarshal([]byte(params), &fields); err != nil {
			h.t.Fatal(err)
		}
		fields["_meta"] = json.RawMessage(meta)
		encoded, err := json.Marshal(fields)
		if err != nil {
			h.t.Fatal(err)
		}
		params = string(encoded)
	}
	line := fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"method":%q,"params":%s}`, h.nextID, method, params)
	if _, err := io.WriteString(h.in, line+"\n"); err != nil {
		h.t.Fatal(err)
	}
	for {
		select {
		case got, ok := <-h.lines:
			if !ok {
				h.t.Fatalf("server closed stdout before answering %s", method)
			}
			if gjson.Get(got, "id").Int() == int64(h.nextID) && !gjson.Get(got, "method").Exists() {
				return got
			}
		case <-time.After(60 * time.Second):
			h.t.Fatalf("no answer to %s", method)
		}
	}
}

// stdout stops the server and returns every byte it wrote to stdout.
func (h *host) stdout() string {
	h.t.Helper()
	_ = h.in.Close()
	select {
	case <-h.done:
	case <-time.After(10 * time.Second):
		h.t.Fatal("server did not stop when stdin closed")
	}
	// The reader goroutine closes lines after the last byte.
	for range h.lines {
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.raw.String()
}

func (h *host) stderrText() string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.stderr.String()
}

// assertJSONRPCOnly fails unless raw is whole lines of JSON-RPC 2.0 messages.
func assertJSONRPCOnly(t *testing.T, raw string) {
	t.Helper()
	if raw == "" || !strings.HasSuffix(raw, "\n") {
		t.Fatalf("stdout %q is empty or ends inside a message", raw)
	}
	for i, line := range strings.Split(strings.TrimSuffix(raw, "\n"), "\n") {
		var message map[string]json.RawMessage
		if err := json.Unmarshal([]byte(line), &message); err != nil {
			t.Fatalf("stdout line %d is not JSON: %q", i+1, line)
		}
		_, isRequest := message["method"]
		_, hasResult := message["result"]
		_, hasError := message["error"]
		if string(message["jsonrpc"]) != `"2.0"` || (!isRequest && !hasResult && !hasError) {
			t.Fatalf("stdout line %d is not a JSON-RPC 2.0 message: %q", i+1, line)
		}
	}
}
