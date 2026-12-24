package tools

import (
	"context"
	"crypto/sha512"
	"crypto/tls"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"time"
)

// downloadTries limits the attempts to download one file.
const downloadTries = 4

// MismatchError tells that a downloaded file is not the one in the manifest.
type MismatchError struct {
	URL  string
	Want string // SHA-512
	Got  string // SHA-512, "" if the file is larger than Size and was not read to its end
	Size int64  // the wanted size in bytes
}

func (e *MismatchError) Error() string {
	got := e.Got
	if got == "" {
		got = fmt.Sprintf("unknown, the file is larger than the expected %d bytes", e.Size)
	}

	return fmt.Sprintf("checksum mismatch for %s: want SHA-512 %s, got %s", e.URL, e.Want, got)
}

// newClient returns a client that uses the proxy from the environment.
// It has no limit for the whole request: a large file on a slow line takes long.
func newClient() *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.DisableCompression = true // the hash is of the file as it is stored

	return &http.Client{Transport: transport}
}

// mirrorURL returns the URL to download raw from. The mirror replaces the scheme, the host and
// the port, and its path goes in front of the original one:
//
//	https://github.com/a/b.zip with http://proxy.corp:8080/github is
//	http://proxy.corp:8080/github/a/b.zip
func mirrorURL(mirror, raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil || mirror == "" {
		return u, err
	}

	// The value may have a password: don't print it.
	m, err := url.Parse(mirror)
	if err != nil || (m.Scheme != "http" && m.Scheme != "https") || m.Host == "" || m.RawQuery != "" || m.Fragment != "" {
		return nil, fmt.Errorf("%s must be a URL such as https://proxy.corp/github", EnvMirror)
	}

	res := m.JoinPath(u.EscapedPath())
	res.RawQuery = u.RawQuery

	return res, nil
}

// fetch downloads f to the new file dst and verifies it. It retries when that may help.
func (s *Store) fetch(ctx context.Context, f File, dst string) error {
	u, err := mirrorURL(s.mirror, f.URL)
	if err != nil {
		return err
	}

	if s.OnDownload != nil {
		s.OnDownload(f)
	}

	for i := 0; ; i++ {
		retry, err := s.download(ctx, u, f, dst)
		if err == nil {
			return nil
		}

		if ctx.Err() != nil {
			return ctx.Err()
		}

		if !retry || i == downloadTries-1 {
			return err
		}

		delay := s.backoff << i
		s.log.Warnf("%v; next try in %s", err, delay)

		if err := sleep(ctx, delay); err != nil {
			return err
		}
	}
}

// download makes one attempt. It tells whether another one makes sense after an error.
func (s *Store) download(ctx context.Context, u *url.URL, f File, dst string) (retry bool, err error) {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)

	timer := time.AfterFunc(s.stall, func() {
		cancel(fmt.Errorf("can't download %s: no data for %s", u.Redacted(), s.stall))
	})
	defer timer.Stop()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return false, err
	}

	req.Header.Set("User-Agent", "cci-lint")

	resp, err := s.client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return true, context.Cause(ctx)
		}

		var certErr *tls.CertificateVerificationError

		return !errors.As(err, &certErr), err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		retry = resp.StatusCode >= 500 || resp.StatusCode == http.StatusTooManyRequests

		return retry, fmt.Errorf("can't download %s: %s", u.Redacted(), resp.Status)
	}

	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return false, err
	}
	defer out.Close()

	hash := sha512.New()
	body := &watchedReader{r: io.LimitReader(resp.Body, f.Size+1), timer: timer, stall: s.stall}

	n, err := io.Copy(io.MultiWriter(out, hash), body)
	if err != nil {
		if ctx.Err() != nil {
			return true, context.Cause(ctx)
		}

		var pathErr *fs.PathError // from the file, such as a full disk

		return !errors.As(err, &pathErr), fmt.Errorf("can't download %s: %w", u.Redacted(), err)
	}

	if err := out.Close(); err != nil {
		return false, err
	}

	mismatch := &MismatchError{URL: u.Redacted(), Want: f.SHA512, Size: f.Size}
	if n <= f.Size {
		mismatch.Got = hex.EncodeToString(hash.Sum(nil))
	}

	if mismatch.Got != mismatch.Want {
		_ = os.Remove(dst)

		return false, mismatch
	}

	return false, nil
}

// watchedReader restarts the timer whenever data arrives.
type watchedReader struct {
	r     io.Reader
	timer *time.Timer
	stall time.Duration
}

func (w *watchedReader) Read(p []byte) (int, error) {
	n, err := w.r.Read(p)
	if n > 0 {
		w.timer.Reset(w.stall)
	}

	return n, err
}
