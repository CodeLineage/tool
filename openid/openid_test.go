package openid

import (
	"math"
	"strings"
	"testing"
)

func TestAlphabets(t *testing.T) {
	seen := make(map[string]bool)
	for i, a := range defaultAlphabets {
		if len(a) != len(Charset) {
			t.Fatalf("alphabet %d: length %d, want %d", i, len(a), len(Charset))
		}
		for _, c := range Charset {
			if strings.Count(a, string(c)) != 1 {
				t.Fatalf("alphabet %d: char %q must appear exactly once", i, c)
			}
		}
		if seen[a] {
			t.Fatalf("alphabet %d: duplicated", i)
		}
		seen[a] = true
	}
}

func TestOpenID(t *testing.T) {
	cases := [][3]int64{
		{1, 1, 1},
		{1000001, 100, 0},
		{math.MaxUint32, math.MaxInt64, 0},
		{math.MaxUint32, math.MaxInt64, math.MaxInt64},
	}
	for _, c := range cases {
		cpID, pid, auid := uint32(c[0]), c[1], c[2]
		o := GetOpenID(cpID, pid, auid)
		if len(o) != OpenIDLength {
			t.Fatalf("%v: %q length %d", c, o, len(o))
		}
		if gc, gp, ga := ParseOpenID(o); gc != cpID || gp != pid || ga != auid {
			t.Fatalf("%v: %q parsed %d, %d, %d", c, o, gc, gp, ga)
		}
		if !VerifyOpenID(o, pid, auid) || VerifyOpenID(o, pid, auid+1) {
			t.Fatalf("%v: verify mismatch", c)
		}
		if want := auid != 0; VerifyOpenIDAndCPID(o, cpID) != want {
			t.Fatalf("%v: VerifyOpenIDAndCPID want %v", c, want)
		}
		if VerifyOpenIDAndCPID(o, cpID+1) {
			t.Fatalf("%v: verify with wrong cpID should fail", c)
		}
	}
	for i, j := int64(1), uint32(1000001); i <= 10000; i, j = i+1, j+1 {
		if gc, gp, ga := ParseOpenID(GetOpenID(j, i, i*2)); gc != j || gp != i || ga != i*2 {
			t.Fatalf("cpID %d, passportID %d parsed %d, %d, %d", j, i, gc, gp, ga)
		}
	}
}

func TestInvalid(t *testing.T) {
	o := GetOpenID(1000001, 100, 200)
	invalid := []string{
		"",
		"wxu",
		"wxu" + strings.Repeat("a", 37),
		strings.Replace(o, "wxu", "wxc", 1),
		o[:len(o)-1],
		o + "a",
		// tamper the last char
		o[:len(o)-1] + string(defaultAlphabets[0][(strings.IndexByte(defaultAlphabets[0], o[len(o)-1])+1)%64]),
		// unknown seq char
		"wxu" + "~" + o[4:],
	}
	for _, s := range invalid {
		if c, p, a := ParseOpenID(s); c != 0 || p != 0 || a != 0 {
			t.Fatalf("%q should be invalid, parsed %d, %d, %d", s, c, p, a)
		}
	}
}

func TestNew(t *testing.T) {
	c, err := New(defaultAlphabets[:2], "ab")
	if err != nil {
		t.Fatal(err)
	}
	o := c.GetOpenID(1000001, 100, 200)
	if gc, gp, ga := c.ParseOpenID(o); gc != 1000001 || gp != 100 || ga != 200 {
		t.Fatalf("%q parsed %d, %d, %d", o, gc, gp, ga)
	}
	if _, p, _ := ParseOpenID(o); p != 0 {
		t.Fatalf("%q should not be parsed by the default Coder", o)
	}

	bad := []struct {
		alphabets []string
		seqChars  string
	}{
		{nil, "ab"},
		{defaultAlphabets[:3], "abc"},
		{defaultAlphabets[:2], "a"},
		{defaultAlphabets[:2], "aa"},
		{[]string{defaultAlphabets[0], Charset[1:] + "b"}, "ab"},
		{[]string{defaultAlphabets[0], "abc"}, "ab"},
	}
	for i, b := range bad {
		if _, err := New(b.alphabets, b.seqChars); err == nil {
			t.Fatalf("case %d: want error", i)
		}
	}
}

func BenchmarkGetOpenID(b *testing.B) {
	for i := range b.N {
		GetOpenID(1000001, int64(i), int64(i))
	}
}

func BenchmarkParseOpenID(b *testing.B) {
	o := GetOpenID(1000001, 123456789, 987654321)
	for range b.N {
		ParseOpenID(o)
	}
}
