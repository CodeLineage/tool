// Package shortid encodes integer IDs (e.g. database auto-increment IDs) into
// fixed-length, reversible strings based on sqids.
//
// Layout:
//
//	ID = prefix (1) + base(len(alphabet)-1) digits + padding   // fixed length
//
// It is obfuscation rather than encryption: the shuffled alphabet acts as the
// salt, and anyone knowing it can decode the IDs.
package shortid

import (
	"errors"
	"fmt"
	"math"
	"math/bits"

	"github.com/sqids/sqids-go"
)

var ErrOutOfRange = errors.New("shortid: id exceeds max encodable value")

// Coder converts uint64 IDs to fixed-length strings and back.
type Coder struct {
	s      *sqids.Sqids
	length int
	maxID  uint64
}

// New creates a Coder. alphabet must consist of unique ASCII chars, and it
// must never change once IDs are published, otherwise old IDs can't be decoded.
// length must be in [2, 255].
func New(alphabet string, length int) (*Coder, error) {
	if length < 2 || length > math.MaxUint8 {
		return nil, fmt.Errorf("shortid: length %d out of range [2, 255]", length)
	}
	for i := range len(alphabet) {
		if alphabet[i] >= 0x80 {
			return nil, errors.New("shortid: alphabet must be ASCII")
		}
	}
	// A nil blocklist disables re-encoding, which keeps outputs stable.
	s, err := sqids.New(sqids.Options{Alphabet: alphabet, MinLength: uint8(length)})
	if err != nil {
		return nil, fmt.Errorf("shortid: %w", err)
	}
	return &Coder{s: s, length: length, maxID: maxID(uint64(len(alphabet)-1), length-1)}, nil
}

// MustNew is like New but panics on error.
func MustNew(alphabet string, length int) *Coder {
	c, err := New(alphabet, length)
	if err != nil {
		panic(err)
	}
	return c
}

// maxID returns base^digits - 1, saturated at math.MaxUint64.
func maxID(base uint64, digits int) uint64 {
	n := uint64(1)
	for range digits {
		hi, lo := bits.Mul64(n, base)
		if hi != 0 {
			return math.MaxUint64
		}
		n = lo
	}
	return n - 1
}

// Length returns the fixed length of encoded IDs.
func (c *Coder) Length() int { return c.length }

// MaxID returns the largest id that can be encoded within Length.
func (c *Coder) MaxID() uint64 { return c.maxID }

// Encode encodes id into a string of exactly Length chars.
func (c *Coder) Encode(id uint64) (string, error) {
	if id > c.maxID {
		return "", ErrOutOfRange
	}
	// Encode only fails when blocklist regeneration is exhausted,
	// which cannot happen since the blocklist is disabled.
	return c.s.Encode([]uint64{id})
}

// Decode decodes s back to id, ok is false if s is invalid.
func (c *Coder) Decode(s string) (id uint64, ok bool) {
	if len(s) != c.length {
		return 0, false
	}
	nums := c.s.Decode(s)
	if len(nums) != 1 {
		return 0, false
	}
	// Re-encode to reject non-canonical or overflowed inputs.
	if e, err := c.Encode(nums[0]); err != nil || e != s {
		return 0, false
	}
	return nums[0], true
}
