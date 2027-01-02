// Package tuning serves one authenticated, ephemeral local browser session.
package tuning

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"time"
)

const (
	idleTimeout        = 30 * time.Minute
	replacementHandoff = 750 * time.Millisecond
)

var errSessionClosed = errors.New("tuning session closed before browser launch completed")

// Config injects the timer, browser launcher, and metric probe used by a tuning manager.
// Nil functions use the real timer and browser opener and omit model-dependent goals.
type Config struct {
	// AfterFunc schedules a callback and returns a cancellation function.
	AfterFunc func(time.Duration, func()) func() bool
	// OpenBrowser starts the platform URL opener for a generated session URL.
	OpenBrowser func(string) error
	// MeanTUnitAvailable checks the sample with the actual metric path.
	MeanTUnitAvailable func(context.Context, string) (bool, error)
}

// Manager owns one ephemeral Maple Library browser session.
type Manager struct {
	startGate  chan struct{}
	mu         sync.Mutex
	current    *session
	retired    map[*session]context.CancelFunc
	closed     bool
	closeOnce  sync.Once
	servers    sync.WaitGroup
	retireWG   sync.WaitGroup
	afterFunc  func(time.Duration, func()) func() bool
	open       func(string) error
	checkTUnit func(context.Context, string) (bool, error)
}

// New creates a manager that does not start a listener until Start is called.
func New(cfg Config) *Manager {
	after := cfg.AfterFunc
	if after == nil {
		after = func(d time.Duration, f func()) func() bool {
			return time.AfterFunc(d, f).Stop
		}
	}
	open := cfg.OpenBrowser
	if open == nil {
		open = openBrowser
	}
	startGate := make(chan struct{}, 1)
	startGate <- struct{}{}
	return &Manager{
		startGate:  startGate,
		retired:    make(map[*session]context.CancelFunc),
		afterFunc:  after,
		open:       open,
		checkTUnit: cfg.MeanTUnitAvailable,
	}
}

// Start creates a fresh loopback listener and replaces any previous session.
// launcherStatus is "started" when the platform opener process starts and
// "failed" when it cannot be started; the returned URL remains usable either way.
func (m *Manager) Start(ctx context.Context) (address, launcherStatus string, err error) {
	select {
	case <-ctx.Done():
		return "", "", ctx.Err()
	case <-m.startGate:
	}
	defer func() { m.startGate <- struct{}{} }()
	if err := ctx.Err(); err != nil {
		return "", "", err
	}
	m.mu.Lock()
	closed := m.closed
	m.mu.Unlock()
	if closed {
		return "", "", context.Canceled
	}

	var rawToken [32]byte
	if _, err := rand.Read(rawToken[:]); err != nil {
		return "", "", err
	}
	if err := ctx.Err(); err != nil {
		return "", "", err
	}
	token := base64.RawURLEncoding.EncodeToString(rawToken[:])
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return "", "", err
	}
	if err := ctx.Err(); err != nil {
		_ = listener.Close()
		return "", "", err
	}

	host := listener.Addr().String()
	link := url.URL{
		Scheme:   "http",
		Host:     host,
		Path:     "/",
		RawQuery: url.Values{"token": []string{token}}.Encode(),
	}
	s := &session{
		manager:   m,
		host:      host,
		origin:    "http://" + host,
		token:     token,
		address:   link.String(),
		done:      make(chan struct{}),
		serveDone: make(chan struct{}),
		changed:   make(chan struct{}),
	}
	s.server = &http.Server{
		Handler:           http.HandlerFunc(s.serveHTTP),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       2 * time.Second,
		IdleTimeout:       time.Minute,
		MaxHeaderBytes:    8 << 10,
		ErrorLog:          log.New(io.Discard, "", 0),
	}

	m.mu.Lock()
	if err := ctx.Err(); err != nil {
		m.mu.Unlock()
		_ = listener.Close()
		return "", "", err
	}
	if m.closed {
		m.mu.Unlock()
		_ = listener.Close()
		return "", "", context.Canceled
	}
	m.servers.Add(1)
	previous := m.current
	var oldTimer func() bool
	var retirement context.Context
	var cancelRetirement context.CancelFunc
	if previous != nil {
		previous.generation++
		oldTimer = previous.timerStop
		previous.timerStop = nil
		previous.replaced = true
		previous.handoffUntil = time.Now().Add(replacementHandoff)
		previous.end("Session replaced")
		retirement, cancelRetirement = context.WithCancel(context.Background())
		m.retired[previous] = cancelRetirement
		m.retireWG.Add(1)
	}
	m.current = s
	m.setStateLocked(s, tuningEvent{Status: "ready"})
	s.generation++
	generation := s.generation
	m.mu.Unlock()
	go func() {
		defer m.servers.Done()
		defer close(s.serveDone)
		_ = s.server.Serve(listener)
	}()

	if previous != nil {
		go m.retireAfter(previous, retirement, oldTimer)
	}
	// The listener is accepted independently of ctx from this point onward.

	launcherStatus = "started"
	if err := m.open(s.address); err != nil {
		launcherStatus = "failed"
	}
	m.schedule(s, generation)
	m.mu.Lock()
	active := !m.closed && m.current == s
	m.mu.Unlock()
	if !active {
		return "", "", errSessionClosed
	}
	return s.address, launcherStatus, nil
}

func (m *Manager) retireAfter(s *session, ctx context.Context, oldTimer func() bool) {
	if oldTimer != nil {
		oldTimer()
	}
	defer m.retireWG.Done()
	timer := time.NewTimer(time.Until(s.handoffUntil))
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return
	case <-timer.C:
	}

	m.mu.Lock()
	cancel := m.retired[s]
	delete(m.retired, s)
	m.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	s.shutdown()
}

// Close stops the current and retired listeners and waits for their handlers to exit.
func (m *Manager) Close() {
	m.closeOnce.Do(func() {
		<-m.startGate
		defer func() { m.startGate <- struct{}{} }()
		m.mu.Lock()
		m.closed = true
		s := m.current
		m.current = nil
		var stop func() bool
		if s != nil {
			s.generation++
			stop = s.timerStop
			s.timerStop = nil
		}
		retired := make([]*session, 0, len(m.retired))
		cancels := make([]context.CancelFunc, 0, len(m.retired))
		for old, cancel := range m.retired {
			retired = append(retired, old)
			cancels = append(cancels, cancel)
			delete(m.retired, old)
		}
		m.mu.Unlock()

		for _, cancel := range cancels {
			cancel()
		}
		if s != nil {
			if stop != nil {
				stop()
			}
			s.end("")
			s.shutdown()
		}
		for _, old := range retired {
			old.end("")
			old.shutdown()
		}
		m.retireWG.Wait()
		m.servers.Wait()
	})
}
func (m *Manager) meanTUnitAvailable(ctx context.Context, s *session) (bool, error) {
	if m.checkTUnit == nil {
		return false, nil
	}
	if err := ctx.Err(); err != nil {
		return false, err
	}

	m.mu.Lock()
	active := !m.closed && m.current == s
	m.mu.Unlock()
	if !active {
		return false, ErrNoActiveSession
	}

	workCtx, cancel := context.WithCancel(ctx)
	go func() {
		select {
		case <-s.done:
			cancel()
		case <-workCtx.Done():
		}
	}()
	defer cancel()

	available, err := m.checkTUnit(workCtx, mapleMarkdown)
	if ctx.Err() != nil {
		return false, ctx.Err()
	}
	m.mu.Lock()
	active = !m.closed && m.current == s
	m.mu.Unlock()
	if !active {
		return false, ErrNoActiveSession
	}
	if err != nil {
		return false, err
	}
	return available, nil
}

func (m *Manager) authorize(s *session, request *http.Request) bool {
	if request.Host != s.host || !validOrigin(request, s.origin) || !validToken(request, s.token) {
		return false
	}

	m.mu.Lock()
	current := !m.closed && m.current == s
	handoff := !m.closed && !current && s.replaced &&
		request.URL.Path == "/events" && time.Now().Before(s.handoffUntil)
	if !current && !handoff {
		m.mu.Unlock()
		return false
	}
	if request.URL.Path == "/events" || handoff {
		m.mu.Unlock()
		return true
	}
	s.generation++
	generation := s.generation
	stop := s.timerStop
	s.timerStop = nil
	m.mu.Unlock()

	if stop != nil {
		stop()
	}
	m.schedule(s, generation)
	return true
}

func validOrigin(request *http.Request, expected string) bool {
	origins := request.Header.Values("Origin")
	return len(origins) == 0 || len(origins) == 1 && origins[0] == expected
}

func validToken(request *http.Request, expected string) bool {
	values, err := url.ParseQuery(request.URL.RawQuery)
	if err != nil || len(values) != 1 {
		return false
	}
	tokens, ok := values["token"]
	return ok && len(tokens) == 1 && subtle.ConstantTimeCompare([]byte(tokens[0]), []byte(expected)) == 1
}

func (m *Manager) schedule(s *session, generation uint64) {
	stop := m.afterFunc(idleTimeout, func() { m.expire(s, generation) })
	m.mu.Lock()
	if !m.closed && m.current == s && s.generation == generation {
		s.timerStop = stop
		stop = nil
	}
	m.mu.Unlock()
	if stop != nil {
		stop()
	}
}

func (m *Manager) expire(s *session, generation uint64) {
	m.mu.Lock()
	if m.current != s || s.generation != generation {
		m.mu.Unlock()
		return
	}
	m.current = nil
	s.generation++
	stop := s.timerStop
	s.timerStop = nil
	m.mu.Unlock()

	if stop != nil {
		stop()
	}
	s.end("")
	s.shutdown()
}

func (m *Manager) finish(s *session, notice string) {
	m.mu.Lock()
	if m.current != s {
		m.mu.Unlock()
		return
	}
	m.current = nil
	s.generation++
	stop := s.timerStop
	s.timerStop = nil
	m.mu.Unlock()

	if stop != nil {
		stop()
	}
	s.end(notice)
	s.shutdown()
}

type session struct {
	manager   *Manager
	server    *http.Server
	host      string
	origin    string
	token     string
	address   string
	done      chan struct{}
	serveDone chan struct{}

	generation   uint64
	timerStop    func() bool
	replaced     bool
	handoffUntil time.Time
	endOnce      sync.Once
	endReason    string
	stopOnce     sync.Once

	listening      bool
	rewrite        *rewriteAction
	state          tuningEvent
	latestTryFrame []byte
	events         []eventFrame
	eventID        uint64
	changed        chan struct{}
}

func (s *session) end(reason string) {
	s.endOnce.Do(func() {
		s.endReason = reason
		close(s.done)
	})
}

func (s *session) shutdown() {
	s.stopOnce.Do(func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		if err := s.server.Shutdown(ctx); err != nil {
			_ = s.server.Close()
		}
		<-s.serveDone
	})
}

func (s *session) serveHTTP(w http.ResponseWriter, request *http.Request) {
	w.Header().Set("Cache-Control", "no-store, max-age=0")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Referrer-Policy", "strict-origin")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	hasBody := request.ContentLength != 0 || len(request.TransferEncoding) != 0
	if hasBody {
		request.Close = true
		if request.ProtoMajor == 1 {
			w.Header().Set("Connection", "close")
		}
	}
	if !s.manager.authorize(s, request) {
		flushHTTPError(w, "Forbidden", http.StatusForbidden)
		return
	}
	if hasBody && request.URL.Path != "/rewrite" && request.URL.Path != "/abandon" {
		flushHTTPError(w, "Request bodies are not supported.", http.StatusBadRequest)
		return
	}
	if request.URL.Path == "/events" {
		s.serveEvents(w, request)
		return
	}
	if request.URL.Path == "/availability" {
		s.serveTUnitAvailability(w, request)
		return
	}

	switch request.URL.Path {
	case "/":
		s.servePage(w, request)
	case "/rewrite":
		s.serveRewrite(w, request)
	case "/abandon":
		s.serveAbandonApproval(w, request)
	case "/close":
		s.closePage(w, request)
	default:
		http.NotFound(w, request)
	}
}

func (s *session) servePage(w http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		methodNotAllowed(w, http.MethodGet)
		return
	}
	if mapleArticleErr != nil || shortestArticleErr != nil || longestArticleErr != nil {
		http.Error(w, "The Maple Library page is unavailable.", http.StatusInternalServerError)
		return
	}
	setPageHeaders(w)
	if err := pageTemplate.Execute(w, pageData{Article: mapleArticle, Shortest: shortestArticle, Longest: longestArticle, Token: s.token}); err != nil {
		return
	}
}

func (s *session) serveEvents(w http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		methodNotAllowed(w, http.MethodGet)
		return
	}
	if request.Host != s.host || !validOrigin(request, s.origin) || !validToken(request, s.token) {
		flushHTTPError(w, "Forbidden", http.StatusForbidden)
		return
	}
	if _, ok := w.(http.Flusher); !ok {
		http.Error(w, "Streaming is unavailable.", http.StatusInternalServerError)
		return
	}

	controller := http.NewResponseController(w)
	if err := controller.SetWriteDeadline(time.Now().Add(250 * time.Millisecond)); err != nil {
		http.Error(w, "Streaming is unavailable.", http.StatusInternalServerError)
		return
	}
	m := s.manager
	m.mu.Lock()
	current := !m.closed && m.current == s
	handoff := !m.closed && !current && s.replaced &&
		time.Now().Before(s.handoffUntil)
	if !current && !handoff {
		m.mu.Unlock()
		_ = controller.SetWriteDeadline(time.Time{})
		flushHTTPError(w, "Forbidden", http.StatusForbidden)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	frame := "event: ready\ndata: ready\n\n"
	if handoff {
		frame = "data: Session replaced\n\n"
	}
	_, err := io.WriteString(w, frame)
	if err == nil {
		if flusher, ok := w.(http.Flusher); ok {
			flusher.Flush()
		}
	}
	_ = controller.SetWriteDeadline(time.Time{})
	m.mu.Unlock()
	if err != nil || handoff {
		return
	}

	lastID, parseErr := strconv.ParseUint(request.Header.Get("Last-Event-ID"), 10, 64)
	if parseErr != nil {
		lastID = 0
	}
	first := true
	for {
		frames, changed, active := m.nextEvents(s, lastID, first)
		first = false
		if !active {
			select {
			case <-s.done:
				writeSessionEnd(w, controller, s.endReason)
			case <-request.Context().Done():
				select {
				case <-s.done:
					writeSessionEnd(w, controller, s.endReason)
				default:
				}
			}
			return
		}
		for _, event := range frames {
			if err := writeTuningEvent(w, controller, event); err != nil {
				return
			}
			lastID = event.id
		}
		select {
		case <-request.Context().Done():
			select {
			case <-s.done:
				writeSessionEnd(w, controller, s.endReason)
			default:
			}
			return
		case <-s.done:
			writeSessionEnd(w, controller, s.endReason)
			return
		case <-changed:
		}
	}
}

func writeSessionEnd(w http.ResponseWriter, controller *http.ResponseController, reason string) {
	if controller.SetWriteDeadline(time.Now().Add(250*time.Millisecond)) != nil {
		return
	}
	frame := "event: ended\ndata: Session ended\n\n"
	if reason == "Session replaced" {
		frame = "data: Session replaced\n\n"
	}
	_, _ = io.WriteString(w, frame)
	if flusher, ok := w.(http.Flusher); ok {
		flusher.Flush()
	}
	_ = controller.SetWriteDeadline(time.Time{})
}

func (s *session) closePage(w http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		methodNotAllowed(w, http.MethodPost)
		return
	}
	setPageHeaders(w)
	w.WriteHeader(http.StatusOK)
	_, _ = io.WriteString(w, `<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><meta name="referrer" content="strict-origin"><title>Tuning session closed</title></head><body><main><h1>Tuning session closed</h1><p>You can close this tab.</p></main></body></html>`)
	if flusher, ok := w.(http.Flusher); ok {
		flusher.Flush()
	}
	go s.manager.finish(s, "")
}

func setPageHeaders(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; connect-src 'self'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'")
}

func methodNotAllowed(w http.ResponseWriter, allowed string) {
	w.Header().Set("Allow", allowed)
	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}
func flushHTTPError(w http.ResponseWriter, message string, status int) {
	http.Error(w, message, status)
	if flusher, ok := w.(http.Flusher); ok {
		flusher.Flush()
	}
}
