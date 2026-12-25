package main

import (
	"context"
	"debug/elf"
	"debug/macho"
	"debug/pe"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
)

// smoke checks what is in the archive of t, how the program is linked and that it starts.
// It copies the program to bin, for the e2e tests, unless bin is empty.
func smoke(ctx context.Context, dist, version string, t target, bin string) error {
	files, err := unpack(filepath.Join(dist, t.archive(version)))
	if err != nil {
		return err
	}

	for _, name := range []string{t.program(), "README.md", "LICENSE", "THIRD-PARTY-LICENSES.txt"} {
		if len(files[path.Join(t.dir(version), name)]) == 0 {
			return fmt.Errorf("%s is not in the archive", name)
		}
	}

	if bin == "" {
		tmp, err := os.MkdirTemp("", "cci-lint-smoke")
		if err != nil {
			return err
		}
		defer func() { _ = os.RemoveAll(tmp) }()

		bin = filepath.Join(tmp, t.program())
	}

	if err := os.MkdirAll(filepath.Dir(bin), 0o755); err != nil {
		return err
	}

	if err := os.WriteFile(bin, files[path.Join(t.dir(version), t.program())], 0o755); err != nil {
		return err
	}

	if err := checkLinkage(bin, t); err != nil {
		return err
	}

	fmt.Println("ok: files and linkage")

	if t.OS != runtime.GOOS || t.Arch != runtime.GOARCH {
		fmt.Printf("skipped: %s does not start on this machine\n", t)
		return nil
	}

	program, err := filepath.Abs(bin)
	if err != nil {
		return err
	}

	out, err := output(ctx, program, "version", "--json")
	if err != nil {
		return err
	}

	var info struct{ Version string }
	if err := json.Unmarshal([]byte(out), &info); err != nil {
		return err
	}

	if info.Version != version {
		return fmt.Errorf("the program says it is %q, want %q", info.Version, version)
	}

	fmt.Println("ok: starts, version", version)

	return nil
}

// checkLinkage fails if the program needs a library that the OS does not have.
func checkLinkage(file string, t target) error {
	switch t.OS {
	case "linux":
		return checkELF(file)
	case "darwin":
		return checkMachO(file)
	default:
		return checkPE(file)
	}
}

func checkELF(file string) error {
	f, err := elf.Open(file)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()

	for _, p := range f.Progs {
		if p.Type == elf.PT_INTERP {
			return errors.New("the program is not static")
		}
	}

	return nil
}

func checkMachO(file string) error {
	f, err := macho.Open(file)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()

	libs, err := f.ImportedLibraries()
	if err != nil {
		return err
	}

	for _, lib := range libs {
		if !strings.HasPrefix(lib, "/usr/lib/") && !strings.HasPrefix(lib, "/System/") {
			return fmt.Errorf("the program needs %s", lib)
		}
	}

	// LC_BUILD_VERSION: cmd, size, platform, minos as xxxx.yy.zz.
	const buildVersion = 0x32

	i := slices.IndexFunc(f.Loads, func(l macho.Load) bool {
		raw := l.Raw()
		return len(raw) >= 16 && f.ByteOrder.Uint32(raw) == buildVersion
	})
	if i < 0 {
		return errors.New("the program does not tell the macOS version it needs")
	}

	v := f.ByteOrder.Uint32(f.Loads[i].Raw()[12:])
	if got := fmt.Sprintf("%d.%d", v>>16, v>>8&0xff); got != macOSVersion {
		return fmt.Errorf("the program needs macOS %s, want %s", got, macOSVersion)
	}

	return nil
}

// systemDLL matches the DLLs of Windows 10 and later, such as the C runtime.
var systemDLL = regexp.MustCompile(`(?i)^(kernel32|ntdll|ucrtbase|api-ms-win-[a-z0-9-]+)\.dll$`)

func checkPE(file string) error {
	f, err := pe.Open(file)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()

	// Go looks up the DLLs of its own packages at run time, so few are listed.
	symbols, err := f.ImportedSymbols()
	if err != nil {
		return err
	}

	for _, s := range symbols {
		_, dll, _ := strings.Cut(s, ":")
		if !systemDLL.MatchString(dll) {
			return fmt.Errorf("the program needs %s", dll)
		}
	}

	return nil
}
