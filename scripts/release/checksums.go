package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const checksumsFile = "SHA256SUMS"

// writeChecksums writes SHA256SUMS in the format of sha256sum. All archives must be there.
func writeChecksums(dist, version string) error {
	var buf bytes.Buffer

	for _, t := range targets {
		data, err := os.ReadFile(filepath.Join(dist, t.archive(version)))
		if err != nil {
			return err
		}

		sum := sha256.Sum256(data)
		fmt.Fprintf(&buf, "%s  %s\n", hex.EncodeToString(sum[:]), t.archive(version))
	}

	fmt.Print(buf.String())

	return os.WriteFile(filepath.Join(dist, checksumsFile), buf.Bytes(), 0o644)
}

var checksumRE = regexp.MustCompile(`^([0-9a-f]{64})  (\S+)$`)

// readChecksums returns the SHA-256 of each file in SHA256SUMS.
func readChecksums(dist string) (map[string]string, error) {
	data, err := os.ReadFile(filepath.Join(dist, checksumsFile))
	if err != nil {
		return nil, err
	}

	sums := map[string]string{}

	for line := range strings.Lines(string(data)) {
		m := checksumRE.FindStringSubmatch(strings.TrimRight(line, "\n"))
		if m == nil {
			return nil, fmt.Errorf("%s: malformed line %q", checksumsFile, line)
		}

		sums[m[2]] = m[1]
	}

	return sums, nil
}

// checkTag fails if the repo is not ready to be released as version.
func checkTag(root, version string) error {
	if version == snapshotVersion {
		return errors.New("a snapshot can't be released")
	}

	// Without a license nobody may use the binaries.
	if _, err := os.Stat(filepath.Join(root, "LICENSE")); err != nil {
		return fmt.Errorf("a release needs a license: %w", err)
	}

	return nil
}
