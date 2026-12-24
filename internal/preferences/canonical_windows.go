//go:build windows

package preferences

import (
	"fmt"
	"path/filepath"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

type fileCaseSensitiveInfo struct {
	Flags uint32
}

// canonicalizeDestination resolves the true on-disk casing of resolvedDir via
// GetFinalPathNameByHandle and builds a canonical key honoring Windows
// per-directory NTFS case-sensitivity (FileCaseSensitiveInfo) from drive root
// down through existing and missing path components.
func canonicalizeDestination(resolvedDir string, missingDirs []string, base string) (resolvedTarget, error) {
	ptr, err := windows.UTF16PtrFromString(resolvedDir)
	if err != nil {
		return resolvedTarget{}, err
	}
	handle, err := windows.CreateFile(
		ptr,
		windows.FILE_READ_ATTRIBUTES,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil,
		windows.OPEN_EXISTING,
		windows.FILE_FLAG_BACKUP_SEMANTICS,
		0,
	)
	if err != nil {
		return resolvedTarget{}, err
	}
	defer func() { _ = windows.CloseHandle(handle) }()

	var fi windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(handle, &fi); err != nil {
		return resolvedTarget{}, err
	}
	if fi.FileAttributes&windows.FILE_ATTRIBUTE_DIRECTORY == 0 {
		return resolvedTarget{}, fmt.Errorf("%s is not a directory", resolvedDir)
	}

	realDir, err := finalPathByHandle(handle)
	if err != nil {
		return resolvedTarget{}, err
	}

	parts := make([]string, 0, len(missingDirs)+2)
	parts = append(parts, realDir)
	parts = append(parts, missingDirs...)
	parts = append(parts, base)
	resolved := filepath.Clean(filepath.Join(parts...))

	canonKey := canonicalWindowsKey(realDir, handle, missingDirs, base)
	return resolvedTarget{resolved: resolved, canonicalKey: canonKey}, nil
}

func finalPathByHandle(handle windows.Handle) (string, error) {
	const fileNameNormalized = 0 // FILE_NAME_NORMALIZED | VOLUME_NAME_DOS
	buf := make([]uint16, 260)
	for {
		n, err := windows.GetFinalPathNameByHandle(handle, &buf[0], uint32(len(buf)), fileNameNormalized)
		if err != nil {
			return "", err
		}
		if int(n) < len(buf) {
			out := windows.UTF16ToString(buf[:n])
			if strings.HasPrefix(out, `\\?\UNC\`) {
				out = `\\` + strings.TrimPrefix(out, `\\?\UNC\`)
			} else {
				out = strings.TrimPrefix(out, `\\?\`)
			}
			return filepath.Clean(out), nil
		}
		buf = make([]uint16, n+1)
	}
}

func handleIsCaseSensitive(handle windows.Handle) bool {
	var info fileCaseSensitiveInfo
	err := windows.GetFileInformationByHandleEx(
		handle,
		windows.FileCaseSensitiveInfo,
		(*byte)(unsafe.Pointer(&info)),
		uint32(unsafe.Sizeof(info)),
	)
	if err != nil {
		// Volumes or Windows builds that do not support FileCaseSensitiveInfo
		// default to Windows' standard case-insensitive semantics.
		return false
	}
	return info.Flags&windows.FILE_CS_FLAG_CASE_SENSITIVE_DIR != 0
}

func dirIsCaseSensitiveWindows(dir string) bool {
	ptr, err := windows.UTF16PtrFromString(dir)
	if err != nil {
		return false
	}
	handle, err := windows.CreateFile(
		ptr,
		windows.FILE_READ_ATTRIBUTES,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil,
		windows.OPEN_EXISTING,
		windows.FILE_FLAG_BACKUP_SEMANTICS,
		0,
	)
	if err != nil {
		return false
	}
	defer func() { _ = windows.CloseHandle(handle) }()
	return handleIsCaseSensitive(handle)
}

func canonicalWindowsKey(realDir string, realDirHandle windows.Handle, missingDirs []string, base string) string {
	vol := filepath.VolumeName(realDir)
	rest := strings.TrimPrefix(realDir, vol)
	rest = strings.TrimLeft(rest, `\/`)

	rootReal := vol + string(filepath.Separator)
	rootCanon := strings.ToUpper(vol) + string(filepath.Separator)

	var segs []string
	if rest != "" {
		segs = strings.Split(rest, string(filepath.Separator))
	}

	canonParts := make([]string, 0, len(segs)+len(missingDirs)+2)
	canonParts = append(canonParts, rootCanon)

	curReal := rootReal
	for _, seg := range segs {
		if seg == "" {
			continue
		}
		if dirIsCaseSensitiveWindows(curReal) {
			canonParts = append(canonParts, seg)
		} else {
			canonParts = append(canonParts, strings.ToUpper(seg))
		}
		curReal = filepath.Join(curReal, seg)
	}

	tailCS := handleIsCaseSensitive(realDirHandle)
	for _, seg := range missingDirs {
		if tailCS {
			canonParts = append(canonParts, seg)
		} else {
			canonParts = append(canonParts, strings.ToUpper(seg))
		}
	}
	if tailCS {
		canonParts = append(canonParts, base)
	} else {
		canonParts = append(canonParts, strings.ToUpper(base))
	}
	return filepath.Clean(filepath.Join(canonParts...))
}
