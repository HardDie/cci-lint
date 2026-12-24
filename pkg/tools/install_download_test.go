package tools

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMirrorURL(t *testing.T) {
	const raw = "https://github.com/o/r/releases/download/v1/a%2Bb.zip"

	tests := []struct {
		name   string
		mirror string
		raw    string
		want   string // "" for an error
	}{
		{"none", "", raw, raw},
		{"host", "https://proxy.corp", raw, "https://proxy.corp/o/r/releases/download/v1/a%2Bb.zip"},
		{"slash", "https://proxy.corp/", raw, "https://proxy.corp/o/r/releases/download/v1/a%2Bb.zip"},
		{"scheme and port", "http://proxy.corp:8080", raw, "http://proxy.corp:8080/o/r/releases/download/v1/a%2Bb.zip"},
		{"base path", "https://proxy.corp/github", raw, "https://proxy.corp/github/o/r/releases/download/v1/a%2Bb.zip"},
		{"base path and slash", "https://proxy.corp/a/github/", raw, "https://proxy.corp/a/github/o/r/releases/download/v1/a%2Bb.zip"},
		{"credentials", "https://u:p@proxy.corp", "https://github.com/x", "https://u:p@proxy.corp/x"},
		{"port is dropped", "https://proxy.corp", "https://host:444/x", "https://proxy.corp/x"},
		{"query is kept", "https://proxy.corp/m", "https://host/x?a=1", "https://proxy.corp/m/x?a=1"},
		{"no scheme", "proxy.corp/github", raw, ""},
		{"no scheme but port", "proxy.corp:8080", raw, ""},
		{"no host", "https:///github", raw, ""},
		{"directory", "file:///mnt/tools", raw, ""},
		{"query", "https://proxy.corp/?x=", raw, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u, err := mirrorURL(tt.mirror, tt.raw)
			if tt.want == "" {
				require.ErrorContains(t, err, EnvMirror)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.want, u.String())
		})
	}
}

func TestStore_Install_Mirror(t *testing.T) {
	srv := newServer(t, map[string][]byte{"/github/o/r/tool": []byte("program")})
	tool := newFile("https://github.invalid/o/r/tool", []byte("program"), "", "tool")

	s := newStore(t)
	s.mirror = srv.URL + "/github"

	_, err := s.Install(t.Context(), "t", "1", Build{Bin: "tool", Files: []File{tool}})
	require.NoError(t, err)

	// Passwords stay out of messages.
	s.mirror = "http://user:secret@" + srv.Listener.Addr().String()

	_, err = s.Install(t.Context(), "t", "2", Build{Bin: "tool", Files: []File{tool}})
	require.ErrorContains(t, err, "404")
	assert.NotContains(t, err.Error(), "secret")
}

func TestStore_Install_Retry(t *testing.T) {
	fail := func(status int) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(status) }
	}

	tests := []struct {
		name     string
		failures int32 // the first requests that get the bad answer
		bad      http.HandlerFunc
		requests int32
		err      string
	}{
		{"5xx", 2, fail(http.StatusBadGateway), 3, ""},
		{"429", 1, fail(http.StatusTooManyRequests), 2, ""},
		{"5xx forever", 100, fail(http.StatusBadGateway), downloadTries, "502 Bad Gateway"},
		{"404", 100, fail(http.StatusNotFound), 1, "404 Not Found"},
		{"broken connection", 1, func(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) }, 2, ""},
		{"cut body", 1, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Length", "7")
			_, _ = w.Write([]byte("pro"))
		}, 2, ""},
		{"stalled body", 1, func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte("pro"))
			_ = http.NewResponseController(w).Flush()
			<-r.Context().Done()
		}, 2, ""},
		{"stalled forever", 100, func(_ http.ResponseWriter, r *http.Request) {
			<-r.Context().Done()
		}, downloadTries, "no data for 200ms"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var requests atomic.Int32

			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "cci-lint", r.UserAgent())

				if requests.Add(1) <= tt.failures {
					tt.bad(w, r)
					return
				}

				_, _ = w.Write([]byte("program"))
			}))
			defer srv.Close()

			s := newStore(t)
			s.stall = 200 * time.Millisecond

			_, err := s.Install(t.Context(), "t", "1", Build{
				Bin: "tool", Files: []File{newFile(srv.URL, []byte("program"), "", "tool")},
			})
			if tt.err == "" {
				require.NoError(t, err)
			} else {
				require.ErrorContains(t, err, tt.err)
			}

			assert.Equal(t, tt.requests, requests.Load())
		})
	}
}

// A slow download is fine as long as data arrives.
func TestStore_Install_Slow(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		for _, c := range []byte("program") {
			_, _ = w.Write([]byte{c})
			_ = http.NewResponseController(w).Flush()

			time.Sleep(100 * time.Millisecond)
		}
	}))
	defer srv.Close()

	s := newStore(t)
	s.stall = 500 * time.Millisecond // less than the whole download

	_, err := s.Install(t.Context(), "t", "1", Build{
		Bin: "tool", Files: []File{newFile(srv.URL, []byte("program"), "", "tool")},
	})
	require.NoError(t, err)
}
