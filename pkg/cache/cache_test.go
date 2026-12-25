package cache

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/logutils"
)

func open(t *testing.T) (*Store, *bytes.Buffer) {
	t.Helper()
	t.Setenv(EnvDir, filepath.Join(t.TempDir(), "results"))

	var log bytes.Buffer

	s, err := Open(logutils.NewStderrLog(&log, false))
	require.NoError(t, err)

	return s, &log
}

func TestKey(t *testing.T) {
	keys := map[Key]bool{}

	for _, b := range []*KeyBuilder{
		NewKey(), NewKey(""), NewKey("ab"), NewKey("a", "b"), NewKey("b", "a"), NewKey("a").Add("b"), NewKey("a").AddBytes([]byte("b")),
	} {
		keys[b.Key()] = true
	}

	assert.Len(t, keys, 7)
	assert.True(t, keys[NewKey("a", "b").Key()])
}

func TestOpen(t *testing.T) {
	t.Setenv(EnvDir, "relative")

	_, err := Open(nil)
	require.ErrorContains(t, err, "must be an absolute path")

	t.Setenv(EnvDir, "")

	s, err := Open(nil)
	require.NoError(t, err)
	assert.Equal(t, "results", filepath.Base(s.Dir()))
}

func TestStore(t *testing.T) {
	s, _ := open(t)
	key := NewKey("a").Key()

	type value struct{ A []string }

	var got value

	assert.False(t, s.Get(key, &got))

	status, err := s.Status()
	require.NoError(t, err)
	assert.Zero(t, status)
	require.NoError(t, s.Clean(), "a missing directory is clean")

	s.Put(key, value{A: []string{"x"}})
	require.True(t, s.Get(key, &got))
	assert.Equal(t, value{A: []string{"x"}}, got)

	hits, misses := s.Stats()
	assert.Equal(t, []int64{1, 1}, []int64{hits, misses})

	status, err = s.Status()
	require.NoError(t, err)
	assert.Equal(t, 1, status.Results)
	assert.Positive(t, status.Size)

	// Files of others stay.
	own := filepath.Join(s.Dir(), "mine.txt")
	require.NoError(t, os.WriteFile(own, nil, 0o600))
	require.NoError(t, s.Clean())
	assert.FileExists(t, own)
	assert.False(t, s.Get(key, &got))

	require.NoError(t, os.Remove(own))
	require.NoError(t, s.Clean())
	assert.NoDirExists(t, s.Dir())
}

func TestStore_Damaged(t *testing.T) {
	s, _ := open(t)
	key := NewKey("a").Key()
	s.Put(key, "a long enough value")

	data, err := os.ReadFile(s.path(key))
	require.NoError(t, err)

	var got string

	for _, bad := range [][]byte{nil, []byte("text"), data[:len(data)-4], append(bytes.Clone(data[:len(data)-8]), make([]byte, 8)...)} {
		require.NoError(t, os.WriteFile(s.path(key), bad, 0o600))
		assert.False(t, s.Get(key, &got))
	}
}

func TestStore_CannotWrite(t *testing.T) {
	s, log := open(t)
	require.NoError(t, os.WriteFile(s.Dir(), nil, 0o600)) // a file in the place of the directory

	s.Put(NewKey("a").Key(), 1)
	s.Put(NewKey("b").Key(), 1)
	assert.Equal(t, 1, bytes.Count(log.Bytes(), []byte("results are not cached")))
}

func TestStore_Trim(t *testing.T) {
	s, _ := open(t)
	s.Trim() // no directory yet
	assert.NoDirExists(t, s.Dir())

	old, used, fresh := NewKey("old").Key(), NewKey("used").Key(), NewKey("fresh").Key()
	for _, k := range []Key{old, used, fresh} {
		s.Put(k, 1)
	}

	past := time.Now().Add(-2 * MaxAge)
	require.NoError(t, os.Chtimes(s.path(old), past, past))
	require.NoError(t, os.Chtimes(s.path(used), past, past))

	var n int

	require.True(t, s.Get(used, &n), "this makes it new")
	s.Trim()
	assert.NoFileExists(t, s.path(old))
	assert.FileExists(t, s.path(used))
	assert.FileExists(t, s.path(fresh))

	// Not again at once.
	require.NoError(t, os.Chtimes(s.path(used), past, past))
	s.Trim()
	assert.FileExists(t, s.path(used))
}

func TestStore_Nil(t *testing.T) {
	var s *Store

	s.Put(Key{}, 1)
	assert.False(t, s.Get(Key{}, new(int)))
	s.Trim()

	hits, misses := s.Stats()
	assert.Zero(t, hits+misses)
}

func TestFiles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a")
	require.NoError(t, os.WriteFile(path, []byte("1"), 0o600))

	f := NewFiles()
	first, err := f.Hash(path)
	require.NoError(t, err)
	assert.NotEmpty(t, first)
	assert.True(t, f.Unchanged(path))

	none, err := f.Hash(path + "x")
	require.NoError(t, err)
	assert.Empty(t, none)
	assert.True(t, f.Unchanged(path+"x"))

	require.NoError(t, os.WriteFile(path, []byte("22"), 0o600))
	require.NoError(t, os.WriteFile(path+"x", nil, 0o600))
	assert.False(t, f.Unchanged(path))
	assert.False(t, f.Unchanged(path+"x"))

	_, err = f.Hash(filepath.Dir(path))
	require.Error(t, err, "a directory")
}
