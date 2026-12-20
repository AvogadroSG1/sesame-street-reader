package mcpserver

import (
	"fmt"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"sync"

	"go.opentelemetry.io/otel"

	"github.com/AvogadroSG1/sesame-street-reader/internal/skillsext"
	"github.com/AvogadroSG1/sesame-street-reader/skills"
)

var (
	nativeOnce    sync.Once
	nativeCatalog *skillsext.Catalog
	nativeErr     error
)

// NativeSkills returns the catalog the Skills extension serves: the writer and
// the four Mermaid skills, each bound to its directory and held to 512 files
// and 16 MiB. The files come from the binary, so the result is the same on
// every call. An error means the bundled skills break a limit or a naming rule.
func NativeSkills() (*skillsext.Catalog, error) {
	nativeOnce.Do(func() {
		nativeCatalog, nativeErr = skillsext.NewCatalog(skills.Native, skills.Names, skillsext.BaselineLimits())
	})
	return nativeCatalog, nativeErr
}

// declareSkills adds the Skills extension and the base Resources capability.
// Discovery and legacy initialization both report these capabilities.
func declareSkills(caps *mcp.ServerCapabilities) { skillsext.Declare(caps) }

// addNativeSkills registers skills/list, skills/get and the skill:// resources.
// A bundled skill that breaks a limit stops the server at startup: the build
// ships fixed files, so the failure is a defect to fix, never a state to serve
// in part.
func (s *Server) addNativeSkills() {
	catalog, err := NativeSkills()
	if err != nil {
		panic(fmt.Sprintf("sesame-street-reader: the bundled skills cannot be served: %v", err))
	}
	if err := skillsext.Add(s.mcp, catalog, skillsext.Options{Tracer: otel.Tracer(instrumentationName)}); err != nil {
		panic(fmt.Sprintf("sesame-street-reader: registering the Skills extension: %v", err))
	}
}
