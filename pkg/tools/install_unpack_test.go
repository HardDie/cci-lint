package tools

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// entry is a file of a test archive.
type entry struct {
	name string
	body string // for a link, its target
	mode fs.FileMode
	typ  byte // of tar, 0 for a file
}

func makeTarGz(t *testing.T, entries []entry) []byte {
	t.Helper()

	var buf bytes.Buffer

	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)

	for _, e := range entries {
		h := &tar.Header{Name: e.name, Typeflag: e.typ, Mode: int64(e.mode.Perm())}

		switch e.typ {
		case 0, tar.TypeReg:
			h.Typeflag = tar.TypeReg
			h.Size = int64(len(e.body))
		case tar.TypeXGlobalHeader:
			h = &tar.Header{Typeflag: e.typ, PAXRecords: map[string]string{"comment": "x"}}
		default:
			h.Linkname = e.body
		}

		require.NoError(t, tw.WriteHeader(h))

		if h.Size > 0 {
			_, err := tw.Write([]byte(e.body))
			require.NoError(t, err)
		}
	}

	require.NoError(t, tw.Close())
	require.NoError(t, gz.Close())

	return buf.Bytes()
}

func makeZip(t *testing.T, entries []entry) []byte {
	t.Helper()

	var buf bytes.Buffer

	zw := zip.NewWriter(&buf)

	for _, e := range entries {
		mode := e.mode

		switch e.typ {
		case tar.TypeSymlink:
			mode |= fs.ModeSymlink
		case tar.TypeDir:
			mode |= fs.ModeDir
		case tar.TypeFifo:
			mode |= fs.ModeNamedPipe
		}

		h := &zip.FileHeader{Name: e.name, Method: zip.Deflate}
		h.SetMode(mode)

		w, err := zw.CreateHeader(h)
		require.NoError(t, err)

		if e.typ != tar.TypeDir {
			_, err = w.Write([]byte(e.body))
			require.NoError(t, err)
		}
	}

	require.NoError(t, zw.Close())

	return buf.Bytes()
}

// unpackTo unpacks an archive into the top/ directory of dir, as a release would.
func unpackTo(ctx context.Context, t *testing.T, dir, kind string, data []byte, limit int64) error {
	t.Helper()

	archive := filepath.Join(t.TempDir(), "archive")
	require.NoError(t, os.WriteFile(archive, data, 0o644))

	root, err := os.OpenRoot(dir)
	require.NoError(t, err)

	defer root.Close()

	u := &unpacker{ctx: ctx, root: root, left: limit}
	if err := u.unpack(archive, kind, "top"); err != nil {
		return err
	}

	return checkLinks(root)
}

// kinds makes the same archive in every format.
var kinds = map[string]func(*testing.T, []entry) []byte{archiveTarGz: makeTarGz, archiveZip: makeZip}

func TestUnpack(t *testing.T) {
	for kind, pack := range kinds {
		t.Run(kind, func(t *testing.T) {
			entries := []entry{
				{name: "./", typ: tar.TypeDir, mode: 0o755},
				{name: "./empty/", typ: tar.TypeDir}, // no permissions at all
				{name: "./bin/tool", body: "program", mode: 0o755 | fs.ModeSetuid},
				{name: "lib/a.h", body: "header", mode: 0o600},
			}
			if kind == archiveTarGz {
				entries = append(entries, entry{typ: tar.TypeXGlobalHeader})
			}

			if runtime.GOOS != windows { // needs a privilege there
				entries = append(entries, entry{name: "lib/link", body: "../bin/tool", typ: tar.TypeSymlink, mode: 0o777})
			}

			dir := t.TempDir()
			require.NoError(t, unpackTo(t.Context(), t, dir, kind, pack(t, entries), 1<<20))

			assert.DirExists(t, filepath.Join(dir, "top", "empty"))

			data, err := os.ReadFile(filepath.Join(dir, "top", "lib", "a.h"))
			require.NoError(t, err)
			assert.Equal(t, "header", string(data))

			if runtime.GOOS == windows {
				return
			}

			data, err = os.ReadFile(filepath.Join(dir, "top", "lib", "link"))
			require.NoError(t, err)
			assert.Equal(t, "program", string(data))

			for name, exec := range map[string]bool{"bin/tool": true, "lib/a.h": false} {
				fi, err := os.Stat(filepath.Join(dir, "top", name))
				require.NoError(t, err)
				assert.Equal(t, exec, fi.Mode()&0o100 != 0, name)
				assert.Zero(t, fi.Mode()&fs.ModeSetuid, name)
			}
		})
	}
}

func TestUnpack_Malicious(t *testing.T) {
	outside := filepath.ToSlash(t.TempDir())

	tests := []struct {
		name    string
		entries []entry
		only    string // the kind of archive, "" for all
		links   bool   // creates symlinks
	}{
		{name: "absolute path", entries: []entry{{name: outside + "/evil"}}},
		{name: "parent", entries: []entry{{name: "../evil"}}},
		{name: "hidden parent", entries: []entry{{name: "a/../../evil"}}},
		{name: "parent directory", entries: []entry{{name: "../evil/", typ: tar.TypeDir}}},
		{name: "duplicate", entries: []entry{{name: "a"}, {name: "a"}}},
		{name: "fifo", entries: []entry{{name: "a", typ: tar.TypeFifo}}},
		{name: "device", entries: []entry{{name: "a", typ: tar.TypeChar}}, only: archiveTarGz},
		{name: "hard link", entries: []entry{{name: "b"}, {name: "a", body: "b", typ: tar.TypeLink}}, only: archiveTarGz},
		{name: "absolute link", links: true, entries: []entry{{name: "a", body: outside, typ: tar.TypeSymlink}}},
		{name: "parent link", links: true, entries: []entry{{name: "a", body: "../..", typ: tar.TypeSymlink}}},
		{name: "dangling link", links: true, entries: []entry{{name: "a", body: "b", typ: tar.TypeSymlink}}},
		{name: "link loop", links: true, entries: []entry{{name: "a", body: "a", typ: tar.TypeSymlink}}},
		{name: "link through a link", links: true, entries: []entry{
			{name: "x/y/z", body: "../..", typ: tar.TypeSymlink},   // top/, fine by itself
			{name: "a", body: "x/y/z/../..", typ: tar.TypeSymlink}, // looks like top/x, is above the root
		}},
		{name: "write through a link", links: true, entries: []entry{
			{name: "a", body: outside, typ: tar.TypeSymlink}, {name: "a/evil"},
		}},
		{name: "write over a link", links: true, entries: []entry{
			{name: "a", body: outside + "/evil", typ: tar.TypeSymlink}, {name: "a"},
		}},
	}

	for _, tt := range tests {
		for kind, pack := range kinds {
			if tt.only != "" && tt.only != kind {
				continue
			}

			t.Run(tt.name+"/"+kind, func(t *testing.T) {
				if tt.links && runtime.GOOS == windows {
					t.Skip("symlinks need a privilege")
				}

				parent := t.TempDir()
				dir := filepath.Join(parent, "release")
				require.NoError(t, os.Mkdir(dir, 0o755))

				require.Error(t, unpackTo(t.Context(), t, dir, kind, pack(t, tt.entries), 1<<20))

				assert.NoFileExists(t, filepath.Join(outside, "evil"))
				assert.NoFileExists(t, filepath.Join(dir, "evil"))

				items, err := os.ReadDir(parent)
				require.NoError(t, err)
				assert.Len(t, items, 1)
			})
		}
	}
}

func TestUnpack_Limit(t *testing.T) {
	const limit = 100_000

	many := make([]entry, limit/entryCost+1)
	for i := range many {
		many[i].name = strings.Repeat("a", i+1)
	}

	for kind, pack := range kinds {
		for name, entries := range map[string][]entry{
			"one file":    {{name: "a", body: strings.Repeat("0", limit)}},
			"all files":   {{name: "a", body: strings.Repeat("0", limit/2)}, {name: "b", body: strings.Repeat("0", limit/2)}},
			"empty files": many,
		} {
			t.Run(kind+"/"+name, func(t *testing.T) {
				data := pack(t, entries)
				require.ErrorIs(t, unpackTo(t.Context(), t, t.TempDir(), kind, data, limit), errTooLarge)
				require.NoError(t, unpackTo(t.Context(), t, t.TempDir(), kind, data, 3*limit))
			})
		}
	}
}

func TestUnpack_Broken(t *testing.T) {
	for kind, pack := range kinds {
		data := pack(t, []entry{{name: "a", body: strings.Repeat("abc", 1000)}})

		require.Error(t, unpackTo(t.Context(), t, t.TempDir(), kind, data[:len(data)/2], 1<<20))
		require.Error(t, unpackTo(t.Context(), t, t.TempDir(), kind, []byte("no archive"), 1<<20))

		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		require.ErrorIs(t, unpackTo(ctx, t, t.TempDir(), kind, data, 1<<20), context.Canceled)
	}
}
