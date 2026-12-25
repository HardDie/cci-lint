// Package cache keeps results of linters between runs (see ADR 016).
package cache

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"hash"
	"io"
)

// Key names a result by everything that it depends on.
type Key [sha256.Size]byte

func (k Key) String() string { return hex.EncodeToString(k[:]) }

// KeyBuilder collects the parts of a Key. Other parts, or the same ones in another order or
// split in another way, give another key.
type KeyBuilder struct{ h hash.Hash }

// NewKey starts a key with parts.
func NewKey(parts ...string) *KeyBuilder {
	return (&KeyBuilder{h: sha256.New()}).Add(parts...)
}

// Add adds parts, and how many they are.
func (b *KeyBuilder) Add(parts ...string) *KeyBuilder {
	b.size(len(parts))

	for _, p := range parts {
		b.size(len(p))
		_, _ = io.WriteString(b.h, p)
	}

	return b
}

// AddBytes adds one part.
func (b *KeyBuilder) AddBytes(p []byte) *KeyBuilder {
	b.size(len(p))
	_, _ = b.h.Write(p)

	return b
}

func (b *KeyBuilder) size(n int) {
	var buf [8]byte

	binary.LittleEndian.PutUint64(buf[:], uint64(n)) //nolint:gosec // a length
	_, _ = b.h.Write(buf[:])
}

// Key returns the key of the parts so far.
func (b *KeyBuilder) Key() Key { return Key(b.h.Sum(nil)) }
