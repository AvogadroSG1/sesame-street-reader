package skillsext

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/noop"
)

// Defaults of Options. The catalog is embedded in the binary and never changes
// while it runs, so a host may keep an entry for five minutes. The entries are
// public: they hold no user data.
const (
	DefaultPageSize   = 2
	DefaultTTLMs      = 300000
	DefaultCacheScope = "public"
)

// resultTypeComplete is the value the extension requires on every result. The
// SDK stamps resultType only on its own result types, so these results carry it
// explicitly.
const resultTypeComplete = "complete"

// Options tune the handlers. A zero field takes its default.
type Options struct {
	// PageSize is the most whole entries one skills/list page holds.
	PageSize int
	// TTLMs and CacheScope fill the required cache fields of both results.
	TTLMs      int
	CacheScope string
	// Tracer times each handler. Nil records nothing.
	Tracer trace.Tracer
}

func (o Options) withDefaults() Options {
	if o.PageSize <= 0 {
		o.PageSize = DefaultPageSize
	}
	if o.TTLMs <= 0 {
		o.TTLMs = DefaultTTLMs
	}
	if o.CacheScope == "" {
		o.CacheScope = DefaultCacheScope
	}
	if o.Tracer == nil {
		o.Tracer = noop.NewTracerProvider().Tracer("skillsext")
	}
	return o
}

// ListParams are the params of skills/list.
type ListParams struct {
	mcp.ParamsBase
	Cursor string `json:"cursor,omitempty"`
}

// ListResult is the result of skills/list.
type ListResult struct {
	mcp.ResultBase
	ResultType string  `json:"resultType"`
	Skills     []Skill `json:"skills"`
	NextCursor string  `json:"nextCursor,omitempty"`
	TTLMs      int     `json:"ttlMs"`
	CacheScope string  `json:"cacheScope"`
}

// GetParams are the params of skills/get.
type GetParams struct {
	mcp.ParamsBase
	URI string `json:"uri"`
}

// GetResult is the result of skills/get.
type GetResult struct {
	mcp.ResultBase
	ResultType string `json:"resultType"`
	Skill      Skill  `json:"skill"`
	TTLMs      int    `json:"ttlMs"`
	CacheScope string `json:"cacheScope"`
}

// Declare adds the extension and the base Resources capability to caps. Both
// discovery paths read the same capabilities, so one call serves both. It does
// not set directoryRead: the server implements no directory reads.
func Declare(caps *mcp.ServerCapabilities) {
	if caps.Resources == nil {
		caps.Resources = &mcp.ResourceCapabilities{}
	}
	caps.AddExtension(ExtensionID, map[string]any{})
}

// Add registers skills/list, skills/get and one base resource per served file,
// so resources/read answers every skill:// URI of the manifest and nothing else.
// An unregistered URI gets the SDK's -32602 resource-not-found error.
func Add(server *mcp.Server, catalog *Catalog, opts Options) error {
	opts = opts.withDefaults()
	h := &handlers{catalog: catalog, opts: opts}
	if err := mcp.AddReceivingCustomMethod(server, MethodList, h.list); err != nil {
		return err
	}
	if err := mcp.AddReceivingCustomMethod(server, MethodGet, h.get); err != nil {
		return err
	}
	for _, skill := range catalog.Skills() {
		for _, resource := range skill.Resources {
			file, _ := catalog.File(resource.URI)
			entry := &mcp.Resource{URI: file.URI, Name: file.URI, MIMEType: file.MIMEType, Size: int64(len(file.Content))}
			if file.URI == skill.URI {
				entry.Name, _ = skill.Frontmatter["name"].(string)
				entry.Description, _ = skill.Frontmatter["description"].(string)
			}
			server.AddResource(entry, h.read)
		}
	}
	return nil
}

type handlers struct {
	catalog *Catalog
	opts    Options
}

func invalidParams(format string, args ...any) error {
	return &jsonrpc.Error{Code: jsonrpc.CodeInvalidParams, Message: fmt.Sprintf(format, args...)}
}

// cursor is the opaque page token: the name of the last skill of the previous
// page, so a walk is stable and a forged token is detectable.
type cursor struct {
	V     int    `json:"v"`
	After string `json:"after"`
}

func encodeCursor(after string) string {
	data, _ := json.Marshal(cursor{V: 1, After: after})
	return base64.RawURLEncoding.EncodeToString(data)
}

// decodeCursor returns the index of the first skill of the page the token
// opens. An empty token opens the first page.
func (h *handlers) decodeCursor(token string) (int, error) {
	if token == "" {
		return 0, nil
	}
	data, err := base64.RawURLEncoding.DecodeString(token)
	var c cursor
	if err != nil || json.Unmarshal(data, &c) != nil || c.V != 1 {
		return 0, errors.New("malformed")
	}
	for i, skill := range h.catalog.skills {
		if name, _ := skill.Frontmatter["name"].(string); name == c.After {
			return i + 1, nil
		}
	}
	return 0, errors.New("unknown position")
}

func (h *handlers) list(ctx context.Context, _ *mcp.ServerSession, params *ListParams) (*ListResult, error) {
	_, span := h.opts.Tracer.Start(ctx, "mcp.skills.list")
	defer span.End()
	token := ""
	if params != nil {
		token = params.Cursor
	}
	start, err := h.decodeCursor(token)
	if err != nil {
		span.SetStatus(codes.Error, "invalid cursor")
		return nil, invalidParams("Invalid cursor: pass the nextCursor of a previous skills/list result, or omit cursor for the first page.")
	}
	all := h.catalog.skills
	end := min(start+h.opts.PageSize, len(all))
	page := append([]Skill{}, all[start:end]...)
	result := &ListResult{ResultType: resultTypeComplete, Skills: page, TTLMs: h.opts.TTLMs, CacheScope: h.opts.CacheScope}
	if end < len(all) {
		name, _ := all[end-1].Frontmatter["name"].(string)
		result.NextCursor = encodeCursor(name)
	}
	span.SetAttributes(attribute.Int("skills.count", len(page)))
	return result, nil
}

func (h *handlers) get(ctx context.Context, _ *mcp.ServerSession, params *GetParams) (*GetResult, error) {
	_, span := h.opts.Tracer.Start(ctx, "mcp.skills.get")
	defer span.End()
	uri := ""
	if params != nil {
		uri = params.URI
	}
	skill, ok := h.catalog.Skill(uri)
	if !ok {
		span.SetStatus(codes.Error, "unknown skill")
		return nil, invalidParams("No skill is served at %s", uri)
	}
	return &GetResult{ResultType: resultTypeComplete, Skill: skill, TTLMs: h.opts.TTLMs, CacheScope: h.opts.CacheScope}, nil
}

func (h *handlers) read(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
	_, span := h.opts.Tracer.Start(ctx, "mcp.skills.read")
	defer span.End()
	file, ok := h.catalog.File(req.Params.URI)
	if !ok {
		span.SetStatus(codes.Error, "unknown resource")
		return nil, mcp.ResourceNotFoundError(req.Params.URI)
	}
	contents := &mcp.ResourceContents{URI: file.URI, MIMEType: file.MIMEType}
	if file.IsText() {
		contents.Text = string(file.Content)
	} else {
		contents.Blob = file.Content
	}
	return &mcp.ReadResourceResult{Contents: []*mcp.ResourceContents{contents}}, nil
}
