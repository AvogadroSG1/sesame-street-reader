package mcpserver

import (
	"context"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"sync"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"

	"github.com/AvogadroSG1/sesame-street-reader/skills"
)

// workflowEntry is the key read_workflow returns when the caller omits file.
const workflowEntry = "cognitive-load-writer/SKILL.md"

// ReadWorkflowInput is the read_workflow request. A pointer tells an omitted
// file from an empty one: an omitted file reads the writer entry, an empty one
// is an error.
type ReadWorkflowInput struct {
	File *string `json:"file,omitempty"`
}

// ReadWorkflowResult is the read_workflow result. Index appears only when the
// caller omitted file.
type ReadWorkflowResult struct {
	File            string   `json:"file"`
	Content         string   `json:"content"`
	Index           []string `json:"index,omitempty"`
	MermaidGuidance string   `json:"mermaid_guidance"`
}

var (
	workflowOnce  sync.Once
	workflowKeys  []string
	workflowFound map[string]bool
)

// WorkflowIndex returns every key read_workflow serves: for each bundled skill,
// SKILL.md and then its Markdown references in name order. Each key starts with
// the skill name. The slice is a copy.
func WorkflowIndex() []string {
	workflowOnce.Do(func() {
		workflowFound = map[string]bool{}
		for _, skill := range skills.Names {
			keys := []string{skill + "/SKILL.md"}
			if entries, err := fs.ReadDir(skills.Files, skill+"/references"); err == nil {
				var references []string
				for _, entry := range entries {
					if !entry.IsDir() && path.Ext(entry.Name()) == ".md" {
						references = append(references, skill+"/references/"+entry.Name())
					}
				}
				sort.Strings(references)
				keys = append(keys, references...)
			}
			workflowKeys = append(workflowKeys, keys...)
		}
		for _, key := range workflowKeys {
			workflowFound[key] = true
		}
	})
	return append([]string(nil), workflowKeys...)
}

func (s *Server) addReadWorkflow() {
	tool := &mcp.Tool{
		Name:         "read_workflow",
		Title:        readWorkflowTitle,
		Description:  readWorkflowDescription,
		Annotations:  listAnnotations(readWorkflowTitle),
		InputSchema:  readWorkflowInputSchema(),
		OutputSchema: readWorkflowOutputSchema(),
	}
	mcp.AddTool[ReadWorkflowInput, any](s.mcp, tool, s.readWorkflow)
}

func readWorkflowInputSchema() *jsonschema.Schema {
	return mustSchema("read_workflow input", fmt.Sprintf(`{
  "type": "object",
  "properties": {"file": {"type": "string", "description": %q}},
  "additionalProperties": false
}`, readWorkflowFileDescription))
}

func readWorkflowOutputSchema() *jsonschema.Schema {
	return mustSchema("read_workflow output", `{
  "type": "object",
  "properties": {
    "file": {"type": "string"},
    "content": {"type": "string"},
    "index": {"type": "array", "items": {"type": "string"}},
    "mermaid_guidance": {"type": "string"}
  },
  "required": ["file", "content", "mermaid_guidance"],
  "additionalProperties": false
}`)
}

// readWorkflow serves one indexed Markdown file from the binary. It opens no
// host file and runs nothing: a key is looked up in the index, never turned into
// a path, so no other key can reach a file. It is exempt from the result limits.
func (s *Server) readWorkflow(ctx context.Context, req *mcp.CallToolRequest, in ReadWorkflowInput) (result *mcp.CallToolResult, _ any, err error) {
	_, span := otel.Tracer(instrumentationName).Start(ctx, "mcp.tool.read_workflow")
	defer span.End()
	defer s.guardListing("read_workflow", span, &result, &err)

	index := WorkflowIndex()
	key, withIndex := workflowEntry, true
	if in.File != nil {
		key, withIndex = *in.File, false
		if !workflowFound[key] {
			span.SetStatus(codes.Error, "tool error")
			return nil, nil, newToolError(fmt.Sprintf("file is not an indexed key: %s.", display(key)), "Omit file to get "+workflowEntry+" and the full index, then retry with a listed key.")
		}
	}
	content, readErr := fs.ReadFile(skills.Files, key)
	if readErr != nil {
		return nil, nil, newToolError("the guidance could not be read.", "Omit file and retry. If it keeps failing, report it with the server's stderr log.")
	}
	out := ReadWorkflowResult{File: key, Content: string(content), MermaidGuidance: workflowMermaidGuidance}
	if withIndex {
		out.Index = index
	}
	res, err := s.shapeOf(req).build(out)
	return res, nil, err
}
