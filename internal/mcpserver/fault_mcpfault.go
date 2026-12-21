//go:build mcpfault

package mcpserver

import (
	"fmt"
	"os"

	"github.com/AvogadroSG1/sesame-street-reader/internal/hostenv"
)

// FaultEnv selects the fault this test-only build injects: "panic" or "stray".
const FaultEnv = "SSR_MCP_FAULT"

func init() {
	faultHook = func(env hostenv.Env) {
		switch env.Getenv(FaultEnv) {
		case "panic":
			panic("forced handler panic")
		case "stray":
			fmt.Println("stray bytes from fmt.Println")
			_, _ = os.Stdout.WriteString("stray bytes from os.Stdout\n")
		}
	}
}
