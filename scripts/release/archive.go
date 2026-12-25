package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

// packed is a file that goes into the archive: from path, or data if path is empty.
type packed struct {
	name string
	path string
	data []byte
	mode fs.FileMode
}

// pack writes files into the directory dir of a new .zip or .tar.gz.
// Equal files and modified give an equal archive.
func pack(out, dir string, files []packed, modified time.Time) (err error) {
	f, err := os.Create(out)
	if err != nil {
		return err
	}

	defer func() {
		if err = errors.Join(err, f.Close()); err != nil {
			_ = os.Remove(out)
		}
	}()

	var (
		add     func(name string, data []byte, mode fs.FileMode) error
		closers []io.Closer
	)

	if strings.HasSuffix(out, ".zip") {
		w := zip.NewWriter(f)
		closers = []io.Closer{w}
		add = func(name string, data []byte, mode fs.FileMode) error {
			h := &zip.FileHeader{Name: name, Method: zip.Deflate, Modified: modified}
			h.SetMode(mode)

			fw, err := w.CreateHeader(h)
			if err != nil {
				return err
			}

			_, err = fw.Write(data)

			return err
		}
	} else {
		gz, err := gzip.NewWriterLevel(f, gzip.BestCompression)
		if err != nil {
			return err
		}

		w := tar.NewWriter(gz)
		closers = []io.Closer{w, gz}
		add = func(name string, data []byte, mode fs.FileMode) error {
			err := w.WriteHeader(&tar.Header{
				Typeflag: tar.TypeReg, Name: name, Size: int64(len(data)), Mode: int64(mode), ModTime: modified,
			})
			if err != nil {
				return err
			}

			_, err = w.Write(data)

			return err
		}
	}

	for _, file := range files {
		data := file.data
		if file.path != "" {
			if data, err = os.ReadFile(file.path); err != nil {
				return err
			}
		}

		if err := add(path.Join(dir, file.name), data, file.mode); err != nil {
			return err
		}
	}

	return closeAll(closers...)
}

// unpack reads an archive of pack into memory: names to contents.
func unpack(archive string) (map[string][]byte, error) {
	files := map[string][]byte{}

	if filepath.Ext(archive) == ".zip" {
		r, err := zip.OpenReader(archive)
		if err != nil {
			return nil, err
		}
		defer func() { _ = r.Close() }()

		for _, f := range r.File {
			data, err := fs.ReadFile(r, f.Name)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", f.Name, err)
			}

			files[f.Name] = data
		}

		return files, nil
	}

	data, err := os.ReadFile(archive)
	if err != nil {
		return nil, err
	}

	gz, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}

	for r := tar.NewReader(gz); ; {
		h, err := r.Next()
		if errors.Is(err, io.EOF) {
			return files, nil
		}

		if err != nil {
			return nil, err
		}

		if files[h.Name], err = io.ReadAll(r); err != nil {
			return nil, err
		}
	}
}
