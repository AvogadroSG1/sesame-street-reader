package tuning

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/AvogadroSG1/sesame-street-reader/internal/preferences"
)

const (
	maxRewritePasses  = 3
	maxRewriteBytes   = 1 << 20
	eventHistorySize  = 8
	maxEventBytes     = 4 << 20
	rewriteChatNudge  = "Ask your writing agent to call await_tuning_action, rewrite from action.original, preserve every fact, requirement, and Immutable Term, then publish with publish_tuning_try."
	recoveryChatNudge = "If your writing agent stops responding, ask it to call await_tuning_action to recover the same action ID, then continue from action.original and publish with publish_tuning_try."
)

var (
	ErrNoActiveSession   = errors.New("no active tuning session")
	ErrRewritePending    = errors.New("a rewrite is already pending")
	ErrAwaitActive       = errors.New("an action wait is already active")
	ErrActionChanged     = errors.New("the rewrite action is no longer current")
	ErrPublishActive     = errors.New("a rewrite is already being measured")
	ErrNoPendingApproval = errors.New("there is no setup approval to abandon")
	ErrPassOrder         = errors.New("rewrite passes must be published in order")
	ErrPassLimit         = errors.New("the action has reached its published pass limit")
	ErrInvalidGoals      = errors.New("rewrite goals are invalid")
	ErrEventTooLarge     = errors.New("the rewrite event exceeds its size limit")
)

// Action is one browser request for a rewrite from the untouched Original.
type Action struct {
	ID       string             `json:"id"`
	Kind     string             `json:"kind"`
	Original string             `json:"original"`
	Goals    map[string]float64 `json:"goals"`
}

// AwaitResult is the bounded result of waiting for a browser action.
type AwaitResult struct {
	Status string  `json:"status"`
	Action *Action `json:"action,omitempty"`
}

// TryMeasurement is a measured rewrite, or an explicit host approval request.
type TryMeasurement struct {
	Scores  any
	Setup   any
	HTML    string
	Pending bool
}

// TryResult is the measured rewrite sent to active browser tabs.
type TryResult struct {
	ActionID string             `json:"action_id"`
	Pass     int                `json:"pass"`
	Goals    map[string]float64 `json:"goals"`
	Scores   any                `json:"scores"`
	Setup    any                `json:"setup,omitempty"`
	Markdown string             `json:"markdown"`
	HTML     string             `json:"html,omitempty"`
}

type rewriteAction struct {
	action          Action
	acknowledged    bool
	delivered       bool
	publishing      bool
	waitingApproval bool
	approvalID      string
	rejected        bool
	abandoned       bool
	failed          bool
	published       int
}

type eventFrame struct {
	id   uint64
	data []byte
}

type tuningEvent struct {
	Status        string              `json:"status"`
	ActionID      string              `json:"action_id,omitempty"`
	Pass          int                 `json:"pass,omitempty"`
	Goals         *map[string]float64 `json:"goals,omitempty"`
	Scores        any                 `json:"scores,omitempty"`
	Setup         any                 `json:"setup,omitempty"`
	Markdown      string              `json:"markdown,omitempty"`
	HTML          string              `json:"html,omitempty"`
	ChatNudge     string              `json:"chat_nudge,omitempty"`
	RecoveryNudge string              `json:"recovery_nudge,omitempty"`
	ApprovalID    string              `json:"approval_id,omitempty"`
	Message       string              `json:"message,omitempty"`
}

// ValidateGoals accepts only finite numeric values from the existing preference schema.
func ValidateGoals(goals map[string]float64) error {
	if goals == nil || len(goals) > len(preferences.Metrics) {
		return ErrInvalidGoals
	}
	if len(goals) == 0 {
		return nil
	}
	set := make(map[string]any, len(goals))
	for key, value := range goals {
		set[key] = value
	}
	if _, err := preferences.NewEdit(set, nil); err != nil {
		return ErrInvalidGoals
	}
	return nil
}

// requestRewrite queues one bounded request for the authenticated session.
func (m *Manager) requestRewrite(s *session, goals map[string]float64) (string, uint64, error) {
	if err := ValidateGoals(goals); err != nil {
		return "", 0, err
	}
	id, err := newOpaqueID()
	if err != nil {
		return "", 0, err
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed || m.current != s {
		return "", 0, ErrNoActiveSession
	}
	if current := s.rewrite; current != nil {
		if current.publishing || current.waitingApproval || (current.published == 0 && !current.failed && !current.abandoned && !current.rejected) {
			return "", 0, ErrRewritePending
		}
	}
	action := Action{ID: id, Kind: "rewrite", Original: mapleMarkdown, Goals: cloneGoals(goals)}
	s.rewrite = &rewriteAction{action: action}
	m.setStateLocked(s, queuedRewriteEvent(id))
	return id, s.eventID, nil
}
func (m *Manager) abandonApproval(s *session, approvalID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed || m.current != s {
		return ErrNoActiveSession
	}
	action := s.rewrite
	if approvalID == "" || action == nil || !action.waitingApproval || action.publishing || action.approvalID != approvalID {
		return ErrNoPendingApproval
	}
	action.waitingApproval = false
	action.approvalID = ""
	action.abandoned = true
	m.setStateLocked(s, tuningEvent{
		Status:   "approval_abandoned",
		ActionID: action.action.ID,
		Message:  "This rewrite was abandoned. The page did not grant setup approval. Request a fresh rewrite when you are ready.",
	})
	return nil
}

// AwaitAction waits for one queued browser request or returns on timeout, cancellation, or retirement.
func (m *Manager) AwaitAction(ctx context.Context, timeout time.Duration) (AwaitResult, error) {
	if err := ctx.Err(); err != nil {
		return AwaitResult{}, err
	}
	timer := time.NewTimer(timeout)
	defer timer.Stop()

	m.mu.Lock()
	if m.closed || m.current == nil {
		m.mu.Unlock()
		return AwaitResult{Status: "closed"}, nil
	}
	s := m.current
	if s.listening {
		m.mu.Unlock()
		return AwaitResult{}, ErrAwaitActive
	}
	s.listening = true
	defer m.releaseWaiter(s)
	if canAwaitAction(s.rewrite) {
		if err := ctx.Err(); err != nil {
			m.mu.Unlock()
			return AwaitResult{}, err
		}
		s.rewrite.delivered = true
		action := copyAction(s.rewrite.action)
		m.setStateLocked(s, assignedRewriteEvent(s.rewrite.action.ID))
		m.mu.Unlock()
		if err := ctx.Err(); err != nil {
			return AwaitResult{}, err
		}
		return AwaitResult{Status: "action", Action: &action}, nil
	}
	if !actionBusy(s.rewrite) {
		m.setStateLocked(s, tuningEvent{Status: "listening"})
	}
	changed := s.changed
	m.mu.Unlock()

	for {
		select {
		case <-ctx.Done():
			return AwaitResult{}, ctx.Err()
		case <-timer.C:
			return AwaitResult{Status: "timeout"}, nil
		case <-s.done:
			return AwaitResult{Status: "closed"}, nil
		case <-changed:
			m.mu.Lock()
			if m.closed || m.current != s {
				m.mu.Unlock()
				return AwaitResult{Status: "closed"}, nil
			}
			if err := ctx.Err(); err != nil {
				m.mu.Unlock()
				return AwaitResult{}, err
			}
			if canAwaitAction(s.rewrite) {
				s.rewrite.delivered = true
				action := copyAction(s.rewrite.action)
				m.setStateLocked(s, assignedRewriteEvent(s.rewrite.action.ID))
				m.mu.Unlock()
				if err := ctx.Err(); err != nil {
					return AwaitResult{}, err
				}
				return AwaitResult{Status: "action", Action: &action}, nil
			}
			changed = s.changed
			m.mu.Unlock()
		}
	}
}

// PublishTry reserves a sequential pass, measures it, then publishes only if the
// same action and session are still current.
func (m *Manager) PublishTry(
	ctx context.Context,
	actionID string,
	pass int,
	markdown string,
	measureTry func(context.Context, string) (TryMeasurement, error),
) (TryResult, bool, error) {
	return m.publishTry(ctx, actionID, pass, markdown, measureTry, nil)
}

// PublishTryWithPreflight checks the host result limit before publishing a pass.
func (m *Manager) PublishTryWithPreflight(
	ctx context.Context,
	actionID string,
	pass int,
	markdown string,
	measureTry func(context.Context, string) (TryMeasurement, error),
	preflight func(TryResult) error,
) (TryResult, bool, error) {
	return m.publishTry(ctx, actionID, pass, markdown, measureTry, preflight)
}

func (m *Manager) publishTry(
	ctx context.Context,
	actionID string,
	pass int,
	markdown string,
	measureTry func(context.Context, string) (TryMeasurement, error),
	preflight func(TryResult) error,
) (TryResult, bool, error) {
	if pass < 1 || pass > maxRewritePasses || len(markdown) > maxRewriteBytes {
		return TryResult{}, false, ErrPassLimit
	}
	if err := ctx.Err(); err != nil {
		return TryResult{}, false, err
	}

	m.mu.Lock()
	if m.closed || m.current == nil {
		m.mu.Unlock()
		return TryResult{}, false, ErrNoActiveSession
	}
	s := m.current
	action := s.rewrite
	if action == nil || action.abandoned || action.action.ID != actionID {
		m.mu.Unlock()
		return TryResult{}, false, ErrActionChanged
	}
	if action.publishing {
		m.mu.Unlock()
		return TryResult{}, false, ErrPublishActive
	}
	if pass != action.published+1 {
		m.mu.Unlock()
		return TryResult{}, false, ErrPassOrder
	}
	action.publishing = true
	action.acknowledged = true
	action.waitingApproval = false
	action.approvalID = ""
	action.rejected = false
	action.failed = false
	goals := cloneGoals(action.action.Goals)
	goalFrame := cloneGoals(goals)
	m.setStateLocked(s, tuningEvent{Status: "measuring", ActionID: actionID, Pass: pass, Goals: &goalFrame})
	m.mu.Unlock()

	workCtx, cancel := context.WithCancel(ctx)
	go func() {
		select {
		case <-s.done:
			cancel()
		case <-workCtx.Done():
		}
	}()
	defer cancel()

	measured, err := measureTry(workCtx, markdown)
	if ctx.Err() != nil {
		err = ctx.Err()
	}
	if err != nil {
		if !m.failPublish(s, action, err) {
			return TryResult{}, false, ErrActionChanged
		}
		return TryResult{}, false, err
	}
	if measured.Pending {
		if err := ctx.Err(); err != nil {
			if !m.failPublish(s, action, err) {
				return TryResult{}, false, ErrActionChanged
			}
			return TryResult{}, false, err
		}
		approvalID, err := newOpaqueID()
		if err != nil {
			if !m.failPublish(s, action, err) {
				return TryResult{}, false, ErrActionChanged
			}
			return TryResult{}, false, err
		}
		m.mu.Lock()
		defer m.mu.Unlock()
		if m.closed || m.current != s || s.rewrite != action {
			return TryResult{}, false, ErrActionChanged
		}
		if err := ctx.Err(); err != nil {
			action.publishing = false
			action.failed = true
			m.setStateLocked(s, tuningEvent{Status: "failed", ActionID: actionID, Message: "Measurement was cancelled. Request a fresh rewrite when you are ready."})
			return TryResult{}, false, err
		}
		action.publishing = false
		action.waitingApproval = true
		action.approvalID = approvalID
		m.setStateLocked(s, tuningEvent{
			Status:     "approval_required",
			ActionID:   actionID,
			Pass:       pass,
			ApprovalID: approvalID,
			Message:    "Your writing agent needs setup approval in its MCP host before measurement can continue.",
		})
		return TryResult{}, true, nil
	}

	result := TryResult{
		ActionID: actionID,
		Pass:     pass,
		Goals:    goals,
		Scores:   measured.Scores,
		Setup:    measured.Setup,
		Markdown: markdown,
		HTML:     measured.HTML,
	}
	if preflight != nil {
		if err := preflight(result); err != nil {
			if cancelErr := ctx.Err(); cancelErr != nil {
				if !m.failPublish(s, action, cancelErr) {
					return TryResult{}, false, ErrActionChanged
				}
				return TryResult{}, false, cancelErr
			}
			if !m.rejectPublish(s, action, pass) {
				return TryResult{}, false, ErrActionChanged
			}
			return TryResult{}, false, err
		}
	}
	snapshotGoals := cloneGoals(goals)
	snapshotData, err := json.Marshal(tuningEvent{
		Status:   "selected",
		ActionID: actionID,
		Pass:     pass,
		Goals:    &snapshotGoals,
		Scores:   measured.Scores,
		Setup:    measured.Setup,
		Markdown: markdown,
		HTML:     measured.HTML,
	})
	if err != nil {
		if !m.failPublish(s, action, err) {
			return TryResult{}, false, ErrActionChanged
		}
		return TryResult{}, false, err
	}
	if len(snapshotData) > maxEventBytes {
		if !m.failPublish(s, action, ErrEventTooLarge) {
			return TryResult{}, false, ErrActionChanged
		}
		return TryResult{}, false, ErrEventTooLarge
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed || m.current != s || s.rewrite != action || !action.publishing || action.action.ID != actionID {
		return TryResult{}, false, ErrActionChanged
	}
	if err := ctx.Err(); err != nil {
		action.publishing = false
		action.failed = true
		m.setStateLocked(s, tuningEvent{Status: "failed", ActionID: actionID, Message: "Measurement was cancelled. Request a fresh rewrite when you are ready."})
		return TryResult{}, false, err
	}
	goalFrame = cloneGoals(goals)
	if !m.setStateLocked(s, tuningEvent{
		Status:   "measured",
		ActionID: actionID,
		Pass:     pass,
		Goals:    &goalFrame,
		Scores:   measured.Scores,
		Setup:    measured.Setup,
		Markdown: markdown,
		HTML:     measured.HTML,
	}) {
		action.publishing = false
		action.failed = true
		m.setStateLocked(s, tuningEvent{Status: "failed", ActionID: actionID, Message: "The rewrite could not be delivered to this page."})
		return TryResult{}, false, ErrEventTooLarge
	}
	action.publishing = false
	action.published = pass
	action.failed = false
	s.latestTryFrame = snapshotData
	return result, false, nil
}

func (m *Manager) failPublish(s *session, action *rewriteAction, cause error) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed || m.current != s || s.rewrite != action {
		return false
	}
	action.publishing = false
	action.failed = true
	message := "The rewrite could not be measured. Request a fresh rewrite or ask your agent to retry."
	if errors.Is(cause, context.Canceled) || errors.Is(cause, context.DeadlineExceeded) {
		message = "Measurement was cancelled. Request a fresh rewrite when you are ready."
	}
	return m.setStateLocked(s, tuningEvent{Status: "failed", ActionID: action.action.ID, Message: message})
}
func (m *Manager) rejectPublish(s *session, action *rewriteAction, pass int) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed || m.current != s || s.rewrite != action || !action.publishing {
		return false
	}
	action.publishing = false
	action.rejected = true
	return m.setStateLocked(s, tuningEvent{
		Status:   "publish_rejected",
		ActionID: action.action.ID,
		Pass:     pass,
		Message:  "The measured result could not be returned. Your writing agent can retry this pass or request a fresh rewrite.",
	})
}

func (m *Manager) releaseWaiter(s *session) {
	m.mu.Lock()
	defer m.mu.Unlock()
	wasListening := s.listening
	s.listening = false
	if m.closed || m.current != s {
		return
	}
	if canAwaitAction(s.rewrite) {
		if s.rewrite.delivered {
			if s.state.Status != "assigned" || s.state.RecoveryNudge == "" {
				m.setStateLocked(s, assignedRewriteEvent(s.rewrite.action.ID))
			}
		} else if s.state.Status != "queued" {
			m.setStateLocked(s, queuedRewriteEvent(s.rewrite.action.ID))
		}
		return
	}
	if wasListening && s.state.Status == "listening" {
		m.setStateLocked(s, tuningEvent{Status: "ready"})
	}
}

func canAwaitAction(action *rewriteAction) bool {
	return action != nil &&
		!action.acknowledged &&
		!action.publishing &&
		!action.waitingApproval &&
		!action.rejected &&
		!action.abandoned &&
		!action.failed
}

func actionBusy(action *rewriteAction) bool {
	return action != nil && (action.publishing || action.waitingApproval || action.rejected)
}

func queuedRewriteEvent(actionID string) tuningEvent {
	return tuningEvent{Status: "queued", ActionID: actionID, ChatNudge: rewriteChatNudge}
}

func assignedRewriteEvent(actionID string) tuningEvent {
	return tuningEvent{Status: "assigned", ActionID: actionID, RecoveryNudge: recoveryChatNudge}
}

func (m *Manager) nextEvents(s *session, after uint64, initial bool) ([]eventFrame, <-chan struct{}, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed || m.current != s {
		return nil, nil, false
	}
	changed := s.changed
	if after == 0 || after > s.eventID || initial && after == s.eventID || len(s.events) > 0 && after < s.events[0].id-1 {
		current := s.events[len(s.events)-1]
		if s.latestTryFrame != nil && s.state.Status != "measured" {
			return []eventFrame{
				{id: s.eventID, data: s.latestTryFrame},
				{id: s.eventID, data: current.data},
			}, changed, true
		}
		return []eventFrame{{id: s.eventID, data: current.data}}, changed, true
	}
	frames := make([]eventFrame, 0, len(s.events))
	for _, frame := range s.events {
		if frame.id > after {
			frames = append(frames, frame)
		}
	}
	return frames, changed, true
}

func (m *Manager) setStateLocked(s *session, state tuningEvent) bool {
	id := s.eventID + 1
	data, err := json.Marshal(state)
	if err != nil || len(data) > maxEventBytes {
		return false
	}
	s.eventID = id
	s.state = state
	s.events = append(s.events, eventFrame{id: id, data: data})
	if len(s.events) > eventHistorySize {
		copy(s.events, s.events[len(s.events)-eventHistorySize:])
		s.events = s.events[:eventHistorySize]
	}
	m.signalLocked(s)
	return true
}

func (m *Manager) signalLocked(s *session) {
	close(s.changed)
	s.changed = make(chan struct{})
}

func newOpaqueID() (string, error) {
	var raw [18]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", fmt.Errorf("create opaque tuning ID: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(raw[:]), nil
}

func cloneGoals(goals map[string]float64) map[string]float64 {
	copy := make(map[string]float64, len(goals))
	for key, value := range goals {
		copy[key] = value
	}
	return copy
}

func copyAction(action Action) Action {
	return Action{ID: action.ID, Kind: action.Kind, Original: mapleMarkdown, Goals: cloneGoals(action.Goals)}
}
