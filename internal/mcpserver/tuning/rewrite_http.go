package tuning

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"time"
)

const maxRewriteRequestBytes = 16 << 10
const maxAbandonRequestBytes = 256

func (s *session) serveTUnitAvailability(w http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		methodNotAllowed(w, http.MethodGet)
		return
	}
	available, err := s.manager.meanTUnitAvailable(request.Context(), s)
	if err != nil {
		if errors.Is(err, ErrNoActiveSession) {
			flushHTTPError(w, "This tuning session has ended.", http.StatusGone)
			return
		}
		flushHTTPError(w, "Sentence pacing availability could not be checked.", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(struct {
		MeanTUnitLength bool `json:"mean_t_unit_length"`
	}{MeanTUnitLength: available})
}

func (s *session) serveRewrite(w http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		methodNotAllowed(w, http.MethodPost)
		return
	}
	mediaType, _, err := mime.ParseMediaType(request.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		flushHTTPError(w, "A JSON rewrite request is required.", http.StatusUnsupportedMediaType)
		return
	}
	goals, status := decodeRewriteGoals(w, request)
	if status != 0 {
		flushHTTPError(w, "The rewrite goals are invalid or too large.", status)
		return
	}
	actionID, eventID, err := s.manager.requestRewrite(s, goals)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidGoals):
			flushHTTPError(w, "The rewrite goals are invalid.", http.StatusBadRequest)
		case errors.Is(err, ErrRewritePending):
			flushHTTPError(w, "A rewrite request is already pending.", http.StatusConflict)
		case errors.Is(err, ErrNoActiveSession):
			flushHTTPError(w, "This tuning session has ended.", http.StatusGone)
		default:
			flushHTTPError(w, "The rewrite request could not be accepted.", http.StatusInternalServerError)
		}
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusAccepted)
	_ = json.NewEncoder(w).Encode(struct {
		Status   string `json:"status"`
		ActionID string `json:"action_id"`
		EventID  uint64 `json:"event_id"`
	}{Status: "accepted", ActionID: actionID, EventID: eventID})
}

func (s *session) serveAbandonApproval(w http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		methodNotAllowed(w, http.MethodPost)
		return
	}
	mediaType, _, err := mime.ParseMediaType(request.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		flushHTTPError(w, "A JSON approval identifier is required.", http.StatusUnsupportedMediaType)
		return
	}
	approvalID, status := decodeApprovalID(w, request)
	if status != 0 {
		flushHTTPError(w, "The setup approval identifier is invalid or too large.", status)
		return
	}
	if err := s.manager.abandonApproval(s, approvalID); err != nil {
		switch {
		case errors.Is(err, ErrNoActiveSession):
			flushHTTPError(w, "This tuning session has ended.", http.StatusGone)
		case errors.Is(err, ErrNoPendingApproval):
			flushHTTPError(w, "There is no matching setup approval to abandon.", http.StatusConflict)
		default:
			flushHTTPError(w, "The setup approval could not be abandoned.", http.StatusInternalServerError)
		}
		return
	}
	w.WriteHeader(http.StatusAccepted)
}

func decodeRewriteGoals(w http.ResponseWriter, request *http.Request) (map[string]float64, int) {
	request.Body = http.MaxBytesReader(w, request.Body, maxRewriteRequestBytes)
	decoder := json.NewDecoder(request.Body)
	var fields map[string]json.RawMessage
	if err := decoder.Decode(&fields); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return nil, http.StatusRequestEntityTooLarge
		}
		return nil, http.StatusBadRequest
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return nil, http.StatusRequestEntityTooLarge
		}
		return nil, http.StatusBadRequest
	}
	if len(fields) != 1 {
		return nil, http.StatusBadRequest
	}
	raw, ok := fields["goals"]
	if !ok || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return nil, http.StatusBadRequest
	}
	goalDecoder := json.NewDecoder(bytes.NewReader(raw))
	goalDecoder.UseNumber()
	var values map[string]any
	if err := goalDecoder.Decode(&values); err != nil || values == nil {
		return nil, http.StatusBadRequest
	}
	goals := make(map[string]float64, len(values))
	for key, value := range values {
		number, ok := value.(json.Number)
		if !ok {
			return nil, http.StatusBadRequest
		}
		numeric, err := number.Float64()
		if err != nil {
			return nil, http.StatusBadRequest
		}
		goals[key] = numeric
	}
	return goals, 0
}

func decodeApprovalID(w http.ResponseWriter, request *http.Request) (string, int) {
	request.Body = http.MaxBytesReader(w, request.Body, maxAbandonRequestBytes)
	decoder := json.NewDecoder(request.Body)
	decoder.DisallowUnknownFields()
	var body struct {
		ApprovalID string `json:"approval_id"`
	}
	if err := decoder.Decode(&body); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return "", http.StatusRequestEntityTooLarge
		}
		return "", http.StatusBadRequest
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return "", http.StatusRequestEntityTooLarge
		}
		return "", http.StatusBadRequest
	}
	if len(body.ApprovalID) != 24 {
		return "", http.StatusBadRequest
	}
	return body.ApprovalID, 0
}

func writeTuningEvent(w http.ResponseWriter, controller *http.ResponseController, event eventFrame) error {
	if err := controller.SetWriteDeadline(time.Now().Add(5 * time.Second)); err != nil {
		return err
	}
	defer func() { _ = controller.SetWriteDeadline(time.Time{}) }()
	if _, err := fmt.Fprintf(w, "id: %d\nevent: tuning\ndata: %s\n\n", event.id, event.data); err != nil {
		return err
	}
	if flusher, ok := w.(http.Flusher); ok {
		flusher.Flush()
	}
	return nil
}
