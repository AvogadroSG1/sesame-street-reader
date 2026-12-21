package mcpserver

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/AvogadroSG1/sesame-street-reader/internal/cogload"
	"github.com/AvogadroSG1/sesame-street-reader/internal/sidecarsetup"
	"github.com/AvogadroSG1/sesame-street-reader/internal/syntaxsidecar"
)

// The install stages a measurement reports once at the top level. Decision 10
// lists the states a caller can see.
const (
	// StageReady means no setup is needed or under way. Models may still be
	// unavailable for a reason of their own, which the model block states.
	StageReady = "ready"
	// StageNotInstalled means setup was skipped. The reason says why.
	StageNotInstalled = "not_installed"
	// StageInstalling means a detached installer is working.
	StageInstalling = "installing"
	// StageFailed means the last setup failed.
	StageFailed = "failed"
	// StageInterrupted means the last setup ended before it finished.
	StageInterrupted = "interrupted"
	// StageOverride means SESAME_SIDECAR_PYTHON selects an interpreter that does
	// not work. Setup never replaces an override.
	StageOverride = "override"
)

// inputKey names the one question the server asks a host.
const inputKey = "model_setup"

// SetupBlock is the top-level setup report of both measurement tools: the
// install stage, the availability of each model and the reason for any gap.
type SetupBlock struct {
	Stage string `json:"stage"`
	// Detail names the step of a running install.
	Detail string `json:"detail,omitempty"`
	// Reason says why setup was skipped, failed, was interrupted or cannot run.
	Reason string `json:"reason,omitempty"`
	// NextStep says what the caller can do.
	NextStep string `json:"next_step,omitempty"`
	// RepairCommand is the copyable shell command that installs the models for
	// the running executable and the effective root.
	RepairCommand string      `json:"repair_command,omitempty"`
	Models        SetupModels `json:"models"`
}

// SetupModels is the availability of each model-backed capability.
type SetupModels struct {
	Spacy  ModelAvailability `json:"spacy"`
	Gliner ModelAvailability `json:"gliner"`
}

// ModelAvailability is whether one model works, and why not when it does not.
type ModelAvailability struct {
	Available bool   `json:"available"`
	Model     string `json:"model,omitempty"`
	Reason    string `json:"reason,omitempty"`
}

// missingFileMarkers are the phrases a Sidecar model reason carries when the
// files are missing, as opposed to failing while they run. GLiNER's reason tells
// the user to run `sidecar install`. spaCy's loader says it cannot find the
// model, and a missing package is a missing module.
var missingFileMarkers = []string{"sidecar install", "Can't find model", "[E050]", "No module named"}

// filesMissing reports whether a model reason says its files are missing.
func filesMissing(reason string) bool {
	for _, marker := range missingFileMarkers {
		if strings.Contains(reason, marker) {
			return true
		}
	}
	return false
}

// modelsOf reads the availability of each model from a report. When the Sidecar
// never reported, both models are unavailable for the reason the syntax metrics
// give.
func modelsOf(report cogload.Report) SetupModels {
	caps := report.SyntaxCapabilities
	if !caps.Spacy.Available && !caps.Gliner.Available && caps.Spacy.Reason == "" && caps.Gliner.Reason == "" {
		reason := report.MeanTUnitLength.Reason
		if reason == "" {
			reason = syntaxsidecar.MissingReason
		}
		return SetupModels{
			Spacy:  ModelAvailability{Reason: reason},
			Gliner: ModelAvailability{Reason: reason},
		}
	}
	convert := func(c cogload.SyntaxModelCapability) ModelAvailability {
		out := ModelAvailability{Available: c.Available, Model: c.Model}
		if !c.Available {
			out.Reason = c.Reason
		}
		return out
	}
	return SetupModels{Spacy: convert(caps.Spacy), Gliner: convert(caps.Gliner)}
}

// sidecarTarget says which Sidecar a measurement uses and where setup would put it.
type sidecarTarget struct {
	// override is SESAME_SIDECAR_PYTHON, when set.
	override string
	// installed is whether a managed interpreter file exists.
	installed bool
	// root is where setup installs. It is empty when no location is known.
	root string
	// before is the install state when the measurement began. A measurement
	// that started during an install must not act on it as if it still ran.
	before sidecarsetup.Snapshot
}

func (s *Server) sidecarTarget() sidecarTarget {
	python, _ := syntaxsidecar.ResolvePython(s.cfg.Env, s.cfg.PackagedRoot)
	target := sidecarTarget{override: s.cfg.Env.Getenv(syntaxsidecar.PythonEnv)}
	target.installed = target.override == "" && python != ""
	if packaged := syntaxsidecar.PackagedRootFor(syntaxsidecar.GOOS, s.cfg.PackagedRoot); packaged != "" {
		target.root = packaged
	} else {
		target.root = syntaxsidecar.UserRootFor(syntaxsidecar.GOOS, s.cfg.Env.Getenv, s.cfg.Env.UserHomeDir)
	}
	return target
}

// executable is the absolute path of the running executable.
func (s *Server) executable() (string, error) {
	exe := s.cfg.Executable
	if exe == "" {
		var err error
		if exe, err = os.Executable(); err != nil {
			return "", err
		}
	}
	if !filepath.IsAbs(exe) {
		return "", fmt.Errorf("%q is not an absolute path", exe)
	}
	return exe, nil
}

func (s *Server) shellGOOS() string {
	if s.cfg.ShellGOOS != "" {
		return s.cfg.ShellGOOS
	}
	return syntaxsidecar.GOOS
}

// repairCommand is the shell-quoted manual install for this executable and
// root. It is empty when either is unknown.
func (s *Server) repairCommand(root string) string {
	exe, err := s.executable()
	if err != nil || root == "" {
		return ""
	}
	return sidecarsetup.RepairCommand(s.shellGOOS(), exe, root)
}

// settleSetup decides what setup does for one measurement and reports it. The
// models are what the measurement found. It returns the block to attach, or a
// prompt that replaces the result: the question that asks the host for approval.
func (s *Server) settleSetup(ctx context.Context, req *mcp.CallToolRequest, tool string, target sidecarTarget, report cogload.Report) (*SetupBlock, *mcp.CallToolResult) {
	block := &SetupBlock{Models: modelsOf(report)}
	available := block.Models.Spacy.Available && block.Models.Gliner.Available

	if target.override != "" {
		block.Stage = StageReady
		if !block.Models.Spacy.Available {
			block.Stage = StageOverride
			block.Reason = fmt.Sprintf("SESAME_SIDECAR_PYTHON selects %s, which cannot run the Sidecar. Setup never replaces an override, so nothing was downloaded.", display(target.override))
			block.NextStep = "Fix SESAME_SIDECAR_PYTHON so it names a working Sidecar Python, or unset it to use the managed Sidecar, then restart the server."
		}
		return block, nil
	}
	if target.root == "" {
		block.Stage = StageNotInstalled
		block.Reason = "No Sidecar location is known: no home directory is set, so setup cannot run."
		block.NextStep = "Set a home directory, or run sidecar install with --dir, then restart the server."
		return block, nil
	}
	block.RepairCommand = s.repairCommand(target.root)

	snap, err := sidecarsetup.Status(target.root)
	if err != nil {
		block.Stage = StageNotInstalled
		block.Reason = "The install state cannot be read: " + display(err.Error())
		block.NextStep = "Run repair_command, then measure again."
		return block, nil
	}
	switch {
	case snap.Live:
		return s.installing(block, snap), nil
	case !available && snap.Outcome == sidecarsetup.OutcomeReady && (target.before.Live || snap.Revision != target.before.Revision):
		// An install finished while this measurement ran, so its models were
		// not there yet. Neither a second install nor a question is called for.
		block.Stage, block.RepairCommand = StageReady, ""
		block.NextStep = "Setup finished while this measurement ran. Measure again to use the models."
		return block, nil
	case available:
		// A manual repair outside the shared state still counts: a later call
		// that finds every model working clears the failure.
		if snap.Interrupted || snap.Outcome == sidecarsetup.OutcomeFailed {
			_ = sidecarsetup.MarkRecovered(target.root)
		}
		block.Stage, block.RepairCommand = StageReady, ""
		return block, nil
	case snap.Interrupted || snap.Outcome == sidecarsetup.OutcomeFailed:
		return s.blocked(block, snap), nil
	}
	missing := !target.installed || filesMissing(block.Models.Spacy.Reason) || filesMissing(block.Models.Gliner.Reason)
	if !missing {
		// An inference failure or a model that fails while it runs. Setup would
		// not fix it, so it never starts.
		block.Stage, block.RepairCommand = StageReady, ""
		return block, nil
	}
	return s.modeDecision(ctx, req, tool, target, block)
}

func (s *Server) installing(block *SetupBlock, snap sidecarsetup.Snapshot) *SetupBlock {
	block.Stage = StageInstalling
	block.Detail = snap.Stage
	if block.Detail == "" {
		block.Detail = "starting"
	}
	block.NextStep = "Setup continues in the background and survives this host. Measure again later."
	block.RepairCommand = ""
	return block
}

// blocked reports an install that failed or was interrupted. It blocks every
// automatic retry, so only the manual command remains.
func (s *Server) blocked(block *SetupBlock, snap sidecarsetup.Snapshot) *SetupBlock {
	if snap.Interrupted {
		block.Stage = StageInterrupted
		block.Reason = "A previous setup was interrupted before it finished. Automatic retries are blocked until it is repaired."
	} else {
		block.Stage = StageFailed
		block.Reason = "Setup failed: " + display(snap.Error) + ". Automatic retries are blocked until it is repaired."
	}
	block.NextStep = "Run repair_command, then measure again. The next measurement notices the repair without a restart."
	return block
}

func (s *Server) skipped(block *SetupBlock, reason, next string) *SetupBlock {
	block.Stage, block.Reason, block.NextStep = StageNotInstalled, reason, next
	return block
}

// modeDecision applies the install mode to a root whose managed files are
// missing and which has no live, failed or interrupted install.
func (s *Server) modeDecision(ctx context.Context, req *mcp.CallToolRequest, tool string, target sidecarTarget, block *SetupBlock) (*SetupBlock, *mcp.CallToolResult) {
	const manual = "Run repair_command, then measure again."
	switch s.mode {
	case InstallAlways:
		return s.start(ctx, target, block), nil
	case InstallAsk:
		if !supportsFormElicitation(req) {
			return s.skipped(block,
				"Setup needs your approval, and this host cannot show an approval prompt, so nothing was started.",
				"Set SESAME_MCP_AUTO_INSTALL to always to allow automatic setup, or "+lowerFirst(manual)), nil
		}
		if s.suppressed.Load() {
			return s.skipped(block, "Setup was declined for this server session, so it is not offered again.",
				"To install the models yourself, "+lowerFirst(manual)), nil
		}
		switch s.approval(req, tool, target.root) {
		case approvalGiven:
			return s.start(ctx, target, block), nil
		case approvalRefused:
			s.suppressed.Store(true)
			return s.skipped(block, "Setup was declined for this server session, so it is not offered again.",
				"To install the models yourself, "+lowerFirst(manual)), nil
		}
		return nil, s.prompt(req, tool, target.root)
	}
	return s.skipped(block, "Automatic setup is disabled because SESAME_MCP_AUTO_INSTALL selects never.",
		"To measure with the models, "+lowerFirst(manual)+" Or set SESAME_MCP_AUTO_INSTALL to ask or always and restart the server."), nil
}

func lowerFirst(text string) string {
	if text == "" {
		return text
	}
	return strings.ToLower(text[:1]) + text[1:]
}

// start launches the detached installer, at most once per root.
func (s *Server) start(ctx context.Context, target sidecarTarget, block *SetupBlock) *SetupBlock {
	exe, err := s.executable()
	if err != nil {
		return s.skipped(block, "Setup could not start because the running executable is unknown: "+display(err.Error()),
			"Run repair_command, then measure again.")
	}
	launch := s.cfg.Launch
	if launch == nil {
		launch = sidecarsetup.LaunchDetached
	}
	// An approved install must outlive this request, so the launch never takes the
	// request's cancellation.
	started, err := sidecarsetup.TryStart(context.WithoutCancel(ctx), target.root, sidecarsetup.Spec{
		Executable: exe,
		Root:       target.root,
		Env:        s.cfg.Env.Environ(),
	}, launch)
	if err != nil {
		return s.skipped(block, "Setup could not start: "+display(err.Error()), "Run repair_command, then measure again.")
	}
	switch snap := started.Snapshot; {
	case started.Started, snap.Live:
		// The call that launched the installer reports an install under way,
		// even if a fast installer has already ended by the time this reads it.
		return s.installing(block, snap)
	case snap.Interrupted || snap.Outcome == sidecarsetup.OutcomeFailed:
		return s.blocked(block, snap)
	}
	return s.skipped(block, "Setup did not start.", "Run repair_command, then measure again.")
}

// supportsFormElicitation reports whether the host declared form elicitation. An
// empty elicitation capability means form, as the protocol allows.
func supportsFormElicitation(req *mcp.CallToolRequest) bool {
	caps := req.ClientCapabilities()
	if caps == nil || caps.Elicitation == nil {
		return false
	}
	return caps.Elicitation.Form != nil || caps.Elicitation.URL == nil
}

type approvalState int

const (
	approvalNone approvalState = iota
	approvalGiven
	approvalRefused
)

// approval reads the host's answer to the question this server asked. Only a
// retry that echoes the state the server issued for this tool, root and request
// counts. Anything else grants nothing.
func (s *Server) approval(req *mcp.CallToolRequest, tool, root string) approvalState {
	params := req.Params
	if params == nil || len(params.InputResponses) == 0 {
		return approvalNone
	}
	answer, ok := params.InputResponses[inputKey].(*mcp.ElicitResult)
	epoch := s.epoch.Load()
	if !ok || answer == nil || params.RequestState != s.stateTokenAt(epoch, tool, root, params.Arguments) {
		return approvalNone
	}
	switch answer.Action {
	case "accept":
		if install, _ := answer.Content["install"].(bool); install {
			// One approval is one installation attempt. Spending it moves the
			// epoch on, so this token never matches again and a replay is asked
			// afresh. Of two racing retries only one wins the epoch.
			if !s.epoch.CompareAndSwap(epoch, epoch+1) {
				return approvalNone
			}
			return approvalGiven
		}
		return approvalRefused
	case "decline", "cancel":
		return approvalRefused
	}
	return approvalNone
}

// stateToken binds a retry to the question it answers: the tool, the root and
// the arguments, under a secret this server session made up.
func (s *Server) stateToken(tool, root string, arguments json.RawMessage) string {
	return s.stateTokenAt(s.epoch.Load(), tool, root, arguments)
}

// stateTokenAt is stateToken for one approval epoch.
func (s *Server) stateTokenAt(epoch uint64, tool, root string, arguments json.RawMessage) string {
	canonical := string(arguments)
	decoder := json.NewDecoder(bytes.NewReader(arguments))
	decoder.UseNumber() // numbers keep their written digits
	var value any
	if decoder.Decode(&value) == nil {
		// Marshal sorts object keys, so a host that re-encodes the arguments in
		// another key order or spacing still matches.
		if encoded, err := json.Marshal(value); err == nil {
			canonical = string(encoded)
		}
	}
	sum := sha256.Sum256([]byte(s.nonce + "\x00" + strconv.FormatUint(epoch, 10) + "\x00" + tool + "\x00" + root + "\x00" + canonical))
	return "model-setup:" + hex.EncodeToString(sum[:])
}

// newNonce returns a random session secret.
func newNonce() string {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "fixed-nonce"
	}
	return hex.EncodeToString(raw[:])
}

// setupQuestion is the form schema of the consent question: one boolean.
func setupQuestion() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"install": map[string]any{
				"type":        "boolean",
				"title":       "Install the Sidecar models",
				"description": "Approve one install attempt. Decline to keep measuring without the model-based metrics.",
				"default":     false,
			},
		},
		"required": []string{"install"},
	}
}

// prompt is the result that asks the host to ask its user for one install
// attempt. It carries no content: the host answers and calls the tool again.
func (s *Server) prompt(req *mcp.CallToolRequest, tool, root string) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		InputRequests: mcp.InputRequestMap{inputKey: &mcp.ElicitParams{
			Mode: "form",
			Message: fmt.Sprintf("Measuring all thirteen metrics needs the Sidecar models. Setup downloads several GB, writes local files under %s and continues in the background after the host exits. Approve one install attempt?",
				display(root)),
			RequestedSchema: setupQuestion(),
		}},
		RequestState: s.stateToken(tool, root, req.Params.Arguments),
	}
}

// modelSchema is the output schema of one model's availability.
const modelSchema = `{
          "type": "object",
          "properties": {
            "available": {"type": "boolean"},
            "model": {"type": "string"},
            "reason": {"type": "string"}
          },
          "required": ["available"],
          "additionalProperties": false
        }`

// setupSchema is the output schema of the top-level setup block.
const setupSchema = `{
      "type": "object",
      "properties": {
        "stage": {"type": "string", "enum": ["ready", "not_installed", "installing", "failed", "interrupted", "override"]},
        "detail": {"type": "string"},
        "reason": {"type": "string"},
        "next_step": {"type": "string"},
        "repair_command": {"type": "string"},
        "models": {
          "type": "object",
          "properties": {
            "spacy": ` + modelSchema + `,
            "gliner": ` + modelSchema + `
          },
          "required": ["spacy", "gliner"],
          "additionalProperties": false
        }
      },
      "required": ["stage", "models"],
      "additionalProperties": false
    }`
