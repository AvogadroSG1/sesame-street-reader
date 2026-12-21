package main

import (
	"encoding/binary"
	"strings"
	"testing"
)

// peOffsets finds the COFF file header of a PE image: its Characteristics field
// and the optional header's magic.
func peOffsets(t *testing.T, data []byte) (characteristics, magic int) {
	t.Helper()
	coff := int(binary.LittleEndian.Uint32(data[0x3c:])) + 4
	return coff + 18, coff + 20
}

func TestWindowsArchitectureRequiresARunnableX64Executable(t *testing.T) {
	exe := readBytes(t, crossBuild(t, "windows", "amd64", fakeUVPackage))
	windows := platforms["windows-amd64"]
	if err := checkArchitecture(exe, windows); err != nil {
		t.Fatalf("a real x64 executable was refused: %v", err)
	}
	cases := []struct {
		name   string
		mutate func(data []byte, chars, magic int) []byte
		want   string
	}{
		{"a DLL", func(d []byte, c, _ int) []byte {
			binary.LittleEndian.PutUint16(d[c:], binary.LittleEndian.Uint16(d[c:])|0x2000)
			return d
		}, "DLL"},
		{"an image that is not executable", func(d []byte, c, _ int) []byte {
			binary.LittleEndian.PutUint16(d[c:], binary.LittleEndian.Uint16(d[c:])&^0x0002)
			return d
		}, "executable"},
		{"a PE32 optional header", func(d []byte, _, m int) []byte {
			binary.LittleEndian.PutUint16(d[m:], 0x10b)
			return d
		}, "Windows x64 executable"},
		{"a COFF object file", func([]byte, int, int) []byte {
			object := make([]byte, 20)
			binary.LittleEndian.PutUint16(object, 0x8664) // amd64, no sections, no optional header
			return object
		}, "executable"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			data := append([]byte(nil), exe...)
			chars, magic := peOffsets(t, data)
			err := checkArchitecture(tc.mutate(data, chars, magic), windows)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want a refusal naming %q", err, tc.want)
			}
		})
	}
}
