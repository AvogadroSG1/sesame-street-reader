package preferences

import (
	"fmt"
	"io"
	"os"
)

const maxPreferenceBytes = 1 << 20

func readPreferencesFile(path string, noFollow bool) ([]byte, os.FileInfo, error) {
	file, err := os.OpenFile(path, preferenceOpenFlags(noFollow), 0)
	if err != nil {
		return nil, nil, fmt.Errorf("open preferences %s: %w", path, err)
	}
	defer func() { _ = file.Close() }()

	info, err := file.Stat()
	if err != nil {
		return nil, nil, fmt.Errorf("inspect preferences %s: %w", path, err)
	}
	if !info.Mode().IsRegular() {
		return nil, nil, fmt.Errorf("preferences %s is not a regular file", path)
	}
	data, err := io.ReadAll(io.LimitReader(file, maxPreferenceBytes+1))
	if err != nil {
		return nil, nil, fmt.Errorf("read preferences %s: %w", path, err)
	}
	if len(data) > maxPreferenceBytes {
		return nil, nil, fmt.Errorf("preferences %s exceeds %d bytes", path, maxPreferenceBytes)
	}
	return data, info, nil
}
