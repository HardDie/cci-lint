package toolrun

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"github.com/HardDie/cci-lint/pkg/compdb"
)

// ClangEnv returns the environment that standalone clang tools need to find system headers.
//
// On macOS the headers are in an SDK that only Apple's clang finds by itself.
// Elsewhere, and when the user has set SDKROOT, it is empty.
func ClangEnv() []string {
	if runtime.GOOS != "darwin" || os.Getenv("SDKROOT") != "" {
		return nil
	}

	if sdk := macSDK(); sdk != "" {
		return []string{"SDKROOT=" + sdk}
	}

	return nil
}

var macSDK = sync.OnceValue(func() string {
	out, err := exec.Command("xcrun", "--show-sdk-path").Output()
	if err != nil {
		return "" // no developer tools: the missing headers are reported by the linter
	}

	return strings.TrimSpace(string(out))
})

// TempDatabase writes entries to a compilation database in a new temp directory, for the
// "-p" of clang tools. The caller must call remove at the end.
func TempDatabase(entries []compdb.Entry) (dir string, remove func(), err error) {
	dir, err = os.MkdirTemp("", "cci-lint-db-")
	if err != nil {
		return "", nil, err
	}

	remove = func() { _ = os.RemoveAll(dir) }

	if err := compdb.Write(filepath.Join(dir, compdb.FileName), entries); err != nil {
		remove()
		return "", nil, err
	}

	return dir, remove, nil
}
