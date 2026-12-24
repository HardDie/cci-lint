package tools

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// Kinds of archives in File.Archive.
const (
	archiveTarGz = "tar.gz"
	archiveZip   = "zip"
)

const (
	// entryCost is what an entry takes at least, so that the size limit also bounds their number.
	entryCost = 4096
	// maxLink limits the target of a symlink.
	maxLink = 4096
)

var errTooLarge = errors.New("the unpacked files are too large")

// unpacker writes the entries of archives below root.
//
// Archives are verified before, so the checks here are a second line of defense.
// os.Root keeps every write inside, whatever links are there; checkLinks completes it.
type unpacker struct {
	ctx  context.Context
	root *os.Root
	left int64 // bytes that may still be written
}

// unpack writes the content of an archive into dir, a slash-separated path.
func (u *unpacker) unpack(archive, kind, dir string) error {
	f, err := os.Open(archive)
	if err != nil {
		return err
	}
	defer f.Close()

	switch kind {
	case archiveTarGz:
		return u.tarGz(f, dir)
	case archiveZip:
		return u.zip(f, dir)
	default:
		return fmt.Errorf("unknown kind of archive %q", kind)
	}
}

func (u *unpacker) tarGz(r io.Reader, dir string) error {
	gz, err := gzip.NewReader(r)
	if err != nil {
		return err
	}

	tr := tar.NewReader(gz)

	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}

		if err != nil {
			return err
		}

		var typ fs.FileMode

		switch h.Typeflag {
		case tar.TypeReg:
		case tar.TypeDir:
			typ = fs.ModeDir
		case tar.TypeSymlink:
			typ = fs.ModeSymlink
		case tar.TypeXGlobalHeader: // git archive writes one, it is not a file
			continue
		default: // also hard links, which FileInfo shows as files
			typ = fs.ModeIrregular
		}

		var content io.Reader = tr
		if typ == fs.ModeSymlink {
			content = strings.NewReader(h.Linkname)
		}

		if err := u.add(dir, h.Name, typ|h.FileInfo().Mode().Perm(), content); err != nil {
			return fmt.Errorf("%q: %w", h.Name, err)
		}
	}
}

func (u *unpacker) zip(f *os.File, dir string) error {
	fi, err := f.Stat()
	if err != nil {
		return err
	}

	zr, err := zip.NewReader(f, fi.Size())
	if err != nil {
		return err
	}

	for _, zf := range zr.File {
		if err := u.addZip(dir, zf); err != nil {
			return fmt.Errorf("%q: %w", zf.Name, err)
		}
	}

	return nil
}

func (u *unpacker) addZip(dir string, zf *zip.File) error {
	r, err := zf.Open()
	if err != nil {
		return err
	}
	defer r.Close()

	return u.add(dir, zf.Name, zf.Mode(), r)
}

// add writes one entry. The content of a symlink is its target.
func (u *unpacker) add(dir, name string, mode fs.FileMode, content io.Reader) error {
	if err := u.ctx.Err(); err != nil {
		return err
	}

	if u.left -= entryCost; u.left < 0 {
		return errTooLarge
	}

	// Clean the name alone: joined with dir, "../x" would look fine.
	// Localize refuses absolute paths, "..", and names that are special on Windows.
	name, err := filepath.Localize(path.Clean(name))
	if err != nil {
		return errors.New("unsafe path")
	}

	name = filepath.Join(filepath.FromSlash(dir), name)

	if mode.IsDir() {
		return u.root.MkdirAll(name, 0o755)
	}

	if err := u.root.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		return err
	}

	switch mode.Type() {
	case 0:
		return u.file(name, mode, content)
	case fs.ModeSymlink:
		target, err := io.ReadAll(io.LimitReader(content, maxLink))
		if err != nil {
			return err
		}

		return u.root.Symlink(filepath.FromSlash(string(target)), name)
	default:
		return errors.New("not a file, a directory or a symlink")
	}
}

// file writes a new file. Of its permissions only the executable bit matters.
func (u *unpacker) file(name string, mode fs.FileMode, content io.Reader) error {
	perm := fs.FileMode(0o644)
	if mode&0o111 != 0 {
		perm = 0o755
	}

	f, err := u.root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm)
	if err != nil {
		return err
	}
	defer f.Close()

	// The sizes in the headers may lie, count what is written.
	n, err := io.Copy(f, io.LimitReader(content, u.left+1))
	if err != nil {
		return err
	}

	if u.left -= n; u.left < 0 {
		return errTooLarge
	}

	return f.Close()
}

// checkLinks refuses symlinks that lead out of root or nowhere. Only the complete tree can tell:
// a link may go through other links.
func checkLinks(root *os.Root) error {
	return fs.WalkDir(root.FS(), ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.Type() != fs.ModeSymlink {
			return err
		}

		if _, err := root.Stat(filepath.FromSlash(name)); err != nil {
			return fmt.Errorf("bad symlink: %w", err)
		}

		return nil
	})
}
