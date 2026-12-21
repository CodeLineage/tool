package shortid

import (
	"math"
	"strings"
	"testing"
)

const testAlphabet = "MaEOTQwuIhd4BbmtYcivKAsJfZV9rjCUPNl12o7LSWX05Rg6DznH8pFGkex3yq"

func TestNew(t *testing.T) {
	invalid := []struct {
		alphabet string
		length   int
	}{
		{testAlphabet, 1},
		{testAlphabet, 256},
		{"ab", 8},
		{"aab", 8},
		{"abc中", 8},
	}
	for _, c := range invalid {
		if _, err := New(c.alphabet, c.length); err == nil {
			t.Fatalf("New(%q, %d) should fail", c.alphabet, c.length)
		}
	}
}

func TestMaxID(t *testing.T) {
	cases := []struct {
		length int
		want   uint64
	}{
		{2, 60},
		{8, 3142742836020},   // 61^7 - 1
		{12, math.MaxUint64}, // 61^11 > MaxUint64
	}
	for _, c := range cases {
		if got := MustNew(testAlphabet, c.length).MaxID(); got != c.want {
			t.Fatalf("length %d: MaxID %d, want %d", c.length, got, c.want)
		}
	}
}

func TestEncodeDecode(t *testing.T) {
	for _, length := range []int{2, 6, 8, 12, 20} {
		c := MustNew(testAlphabet, length)
		ids := []uint64{0, 1, 2, 61, 1000, c.MaxID() / 2, c.MaxID() - 1, c.MaxID()}
		for i := range uint64(10000) {
			ids = append(ids, i)
		}
		for _, id := range ids {
			if id > c.MaxID() {
				continue
			}
			s, err := c.Encode(id)
			if err != nil {
				t.Fatalf("length %d: Encode(%d): %v", length, id, err)
			}
			if len(s) != length {
				t.Fatalf("length %d: Encode(%d) = %q, len %d", length, id, s, len(s))
			}
			if got, ok := c.Decode(s); !ok || got != id {
				t.Fatalf("length %d: Decode(%q) = %d, %v, want %d", length, s, got, ok, id)
			}
		}
		if c.MaxID() < math.MaxUint64 {
			if _, err := c.Encode(c.MaxID() + 1); err != ErrOutOfRange {
				t.Fatalf("length %d: Encode(MaxID+1) err %v, want ErrOutOfRange", length, err)
			}
		}
	}
}

func TestDecodeInvalid(t *testing.T) {
	c := MustNew(testAlphabet, 10)
	s, _ := c.Encode(123456789)
	last := strings.IndexByte(testAlphabet, s[len(s)-1])
	invalid := []string{
		"",
		s[:len(s)-1],
		s + "a",
		"__________",
		strings.Repeat("M", 10),
		// tamper the last char
		s[:len(s)-1] + string(testAlphabet[(last+1)%len(testAlphabet)]),
	}
	for _, v := range invalid {
		if id, ok := c.Decode(v); ok {
			t.Fatalf("%q should be invalid, decoded %d", v, id)
		}
	}
	// Different alphabet must not decode the same string to the same id.
	other := MustNew(testAlphabet[1:2]+testAlphabet[:1]+testAlphabet[2:], 10)
	if id, ok := other.Decode(s); ok && id == 123456789 {
		t.Fatalf("decoded by other alphabet")
	}
}

func BenchmarkEncode(b *testing.B) {
	c := MustNew(testAlphabet, 10)
	for i := range b.N {
		c.Encode(uint64(i))
	}
}

func BenchmarkDecode(b *testing.B) {
	c := MustNew(testAlphabet, 10)
	s, _ := c.Encode(123456789)
	for range b.N {
		c.Decode(s)
	}
}
