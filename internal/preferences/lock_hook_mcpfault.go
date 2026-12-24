//go:build mcpfault

package preferences

import (
	"os"
	"sync"
)

func init() {
	var once sync.Once
	onLockBusy = func(string) {
		marker := os.Getenv("SSR_PREF_LOCK_WAIT_FILE")
		if marker == "" {
			return
		}
		once.Do(func() {
			_ = os.WriteFile(marker, []byte("waiting"), 0o600)
		})
	}
}
