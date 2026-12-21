package shortlink

import (
	"bytes"
	"strings"
	"testing"
)

const testAlphabet = "MaEOTQwuIhd4BbmtYcivKAsJfZV9rjCUPNl12o7LSWX05Rg6DznH8pFGkex3yq"

var testKey = bytes.Repeat([]byte("k"), 32)

func TestNew(t *testing.T) {
	invalid := []struct {
		alphabet string
		idLen    int
		sigLen   int
		key      []byte
	}{
		{testAlphabet, 6, 4, testKey[:31]},
		{testAlphabet, 6, 1, testKey},
		{testAlphabet, 6, 9, testKey},
		{testAlphabet, 1, 4, testKey},
		{testAlphabet + "/", 6, 4, testKey},
		{testAlphabet + "M", 6, 4, testKey},
		{"ab", 6, 4, testKey},
	}
	for i, c := range invalid {
		if _, err := New(c.alphabet, c.idLen, c.sigLen, c.key); err == nil {
			t.Fatalf("case %d: want error", i)
		}
	}
}

func TestEncodeDecode(t *testing.T) {
	c := MustNew(testAlphabet, 6, 4, testKey)
	ids := []uint64{0, 1, 2, c.MaxID() - 1, c.MaxID()}
	for i := range uint64(10000) {
		ids = append(ids, i)
	}
	for _, id := range ids {
		s, err := c.Encode(id)
		if err != nil {
			t.Fatalf("Encode(%d): %v", id, err)
		}
		if len(s) != c.Length() {
			t.Fatalf("Encode(%d) = %q, len %d, want %d", id, s, len(s), c.Length())
		}
		if got, ok := c.Decode(s); !ok || got != id {
			t.Fatalf("Decode(%q) = %d, %v, want %d", s, got, ok, id)
		}
	}
	if _, err := c.Encode(c.MaxID() + 1); err != ErrOutOfRange {
		t.Fatalf("Encode(MaxID+1) err %v, want ErrOutOfRange", err)
	}
}

func TestDecodeInvalid(t *testing.T) {
	c := MustNew(testAlphabet, 6, 4, testKey)
	s, _ := c.Encode(123456)
	other, _ := c.Encode(123457)
	last := strings.IndexByte(testAlphabet, s[len(s)-1])
	invalid := []string{
		"",
		s[:len(s)-1],
		s + "a",
		// tamper the signature
		s[:len(s)-1] + string(testAlphabet[(last+1)%len(testAlphabet)]),
		// valid ID part with another ID's signature
		s[:6] + other[6:],
	}
	for _, v := range invalid {
		if id, ok := c.Decode(v); ok {
			t.Fatalf("%q should be invalid, decoded %d", v, id)
		}
	}
	// Same alphabet but different key must reject the code.
	k2 := bytes.Repeat([]byte("x"), 32)
	if _, ok := MustNew(testAlphabet, 6, 4, k2).Decode(s); ok {
		t.Fatalf("decoded with another key")
	}
}

func TestToken(t *testing.T) {
	seen := make(map[string]bool)
	for range 1000 {
		s, err := Token(22)
		if err != nil {
			t.Fatal(err)
		}
		if len(s) != 22 || strings.Trim(s, Base62) != "" {
			t.Fatalf("invalid token %q", s)
		}
		if seen[s] {
			t.Fatalf("duplicated token %q", s)
		}
		seen[s] = true
	}
	if _, err := Token(0); err == nil {
		t.Fatal("Token(0) should fail")
	}
	if _, err := TokenFrom("a/b", 8); err == nil {
		t.Fatal("TokenFrom with unsafe alphabet should fail")
	}
	if s, err := TokenFrom("ab", 100); err != nil || strings.Trim(s, "ab") != "" {
		t.Fatalf("TokenFrom(ab) = %q, %v", s, err)
	}
}

func BenchmarkEncode(b *testing.B) {
	c := MustNew(testAlphabet, 6, 4, testKey)
	for i := range b.N {
		c.Encode(uint64(i) % c.MaxID())
	}
}

func BenchmarkDecode(b *testing.B) {
	c := MustNew(testAlphabet, 6, 4, testKey)
	s, _ := c.Encode(123456)
	for range b.N {
		c.Decode(s)
	}
}

func BenchmarkToken(b *testing.B) {
	for range b.N {
		Token(22)
	}
}
