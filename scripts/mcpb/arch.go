package main

import (
	"bytes"
	"debug/elf"
	"debug/macho"
	"debug/pe"
	"fmt"
)

// checkArchitecture requires data to be a thin executable for p: a Mach-O arm64
// executable for macOS, or a PE x64 image for Windows. It names what it found
// otherwise, so a wrong-architecture build is easy to spot.
func checkArchitecture(data []byte, p platform) error {
	switch p.GOOS {
	case "darwin":
		return checkMachOArm64(data)
	case "windows":
		return checkPEAmd64(data)
	}
	return fmt.Errorf("no architecture check for %s", p.Name)
}

func checkMachOArm64(data []byte) error {
	f, err := macho.NewFile(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("want a thin macOS arm64 executable: %w (found %s)", err, describeFormat(data))
	}
	defer func() { _ = f.Close() }()
	if f.Cpu != macho.CpuArm64 {
		return fmt.Errorf("want a macOS arm64 executable, found Mach-O cpu %s", f.Cpu)
	}
	if f.Type != macho.TypeExec {
		return fmt.Errorf("want a macOS arm64 executable, found Mach-O type %v", f.Type)
	}
	return nil
}

func checkPEAmd64(data []byte) error {
	f, err := pe.NewFile(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("want a Windows x64 executable: %w (found %s)", err, describeFormat(data))
	}
	defer func() { _ = f.Close() }()
	if f.Machine != pe.IMAGE_FILE_MACHINE_AMD64 {
		return fmt.Errorf("want a Windows x64 executable, found PE machine 0x%x", f.Machine)
	}
	return nil
}

// describeFormat names the executable format of data, for error messages.
func describeFormat(data []byte) string {
	if f, err := elf.NewFile(bytes.NewReader(data)); err == nil {
		defer func() { _ = f.Close() }()
		return fmt.Sprintf("an ELF %s executable", f.Machine)
	}
	if f, err := macho.NewFile(bytes.NewReader(data)); err == nil {
		defer func() { _ = f.Close() }()
		return fmt.Sprintf("a Mach-O %s executable", f.Cpu)
	}
	if _, err := macho.NewFatFile(bytes.NewReader(data)); err == nil {
		return "a universal Mach-O executable"
	}
	if f, err := pe.NewFile(bytes.NewReader(data)); err == nil {
		defer func() { _ = f.Close() }()
		return fmt.Sprintf("a PE image for machine 0x%x", f.Machine)
	}
	return "an unrecognised file"
}
