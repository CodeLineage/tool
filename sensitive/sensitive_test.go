package sensitive

import (
	"bytes"
	"testing"
)

func TestEncryptDecrypt(t *testing.T) {
	cases := []struct {
		kind  Kind
		in    string
		plain string
	}{
		{KindIDCard, "11010119900307123x", "11010119900307123X"},
		{KindName, "张三丰", "张三丰"},
		{KindPhone, "138-1234 5678", "13812345678"},
		{KindEmail, " ZhangSan@Example.com ", "zhangsan@example.com"},
	}
	for _, c := range cases {
		e1, err := Encrypt(c.kind, c.in)
		if err != nil {
			t.Fatal(err)
		}
		e2, _ := Encrypt(c.kind, c.in)
		if e1 == e2 {
			t.Errorf("ciphertext should be randomized: %s", e1)
		}
		got, err := Decrypt(c.kind, e1)
		if err != nil || got != c.plain {
			t.Errorf("Decrypt(%q) = %q, %v; want %q", e1, got, err, c.plain)
		}
		if Index(c.kind, c.in) != Index(c.kind, c.plain) {
			t.Errorf("Index should be stable after normalization: %q", c.in)
		}
	}
}

func TestEmpty(t *testing.T) {
	if s, err := Encrypt(KindPhone, " "); s != "" || err != nil {
		t.Errorf("Encrypt empty = %q, %v", s, err)
	}
	if s, err := Decrypt(KindPhone, ""); s != "" || err != nil {
		t.Errorf("Decrypt empty = %q, %v", s, err)
	}
	if s := Index(KindPhone, ""); s != "" {
		t.Errorf("Index empty = %q", s)
	}
}

func TestDecryptInvalid(t *testing.T) {
	e, _ := Encrypt(KindPhone, "13812345678")

	if _, err := Decrypt(KindEmail, e); err != ErrInvalidData {
		t.Errorf("cross kind decrypt err = %v", err)
	}
	b := []byte(e)
	b[len(b)-1] ^= 1
	if _, err := Decrypt(KindPhone, string(b)); err == nil {
		t.Error("tampered ciphertext should fail")
	}
	for _, s := range []string{"!!!", "AQ", e[:20]} {
		if _, err := Decrypt(KindPhone, s); err == nil {
			t.Errorf("Decrypt(%q) should fail", s)
		}
	}
	if Index(KindPhone, "13812345678") == Index(KindName, "13812345678") {
		t.Error("Index should differ between kinds")
	}
}

func TestKeyRotation(t *testing.T) {
	k1, k2, idx := bytes.Repeat([]byte{1}, 32), bytes.Repeat([]byte{2}, 32), bytes.Repeat([]byte{9}, 32)
	old, err := New(map[byte][]byte{1: k1}, 1, idx)
	if err != nil {
		t.Fatal(err)
	}
	cur, err := New(map[byte][]byte{1: k1, 2: k2}, 2, idx)
	if err != nil {
		t.Fatal(err)
	}

	e, _ := old.Encrypt(KindIDCard, "110101199003071234")
	if !cur.NeedRotate(e) || old.NeedRotate(e) {
		t.Error("NeedRotate mismatch")
	}
	got, err := cur.Decrypt(KindIDCard, e)
	if err != nil || got != "110101199003071234" {
		t.Errorf("decrypt with old key = %q, %v", got, err)
	}
	e2, _ := cur.Encrypt(KindIDCard, got)
	if cur.NeedRotate(e2) {
		t.Error("new ciphertext should use current key")
	}
	if _, err := old.Decrypt(KindIDCard, e2); err != ErrUnknownKey {
		t.Errorf("unknown key err = %v", err)
	}

	if _, err := New(map[byte][]byte{1: k1}, 2, idx); err != ErrCurrentKeyMissing {
		t.Errorf("missing current key err = %v", err)
	}
	if _, err := New(map[byte][]byte{1: k1[:16]}, 1, idx); err != ErrInvalidKey {
		t.Errorf("short key err = %v", err)
	}
	if _, err := New(map[byte][]byte{1: k1}, 1, idx[:8]); err != ErrInvalidIndexKey {
		t.Errorf("short index key err = %v", err)
	}
}

func TestMask(t *testing.T) {
	cases := []struct {
		kind Kind
		in   string
		want string
	}{
		{KindIDCard, "110101199003071234", "110***********1234"},
		{KindName, "张", "*"},
		{KindName, "张三", "张*"},
		{KindName, "张三丰", "张*丰"},
		{KindName, "欧阳娜娜", "欧**娜"},
		{KindPhone, "13812345678", "138****5678"},
		{KindPhone, "123", "1**"},
		{KindEmail, "zhangsan@example.com", "z***@example.com"},
		{KindEmail, "a@b.com", "a***@b.com"},
		{KindEmail, "invalid", "i******"},
		{KindPhone, "", ""},
	}
	for _, c := range cases {
		if got := Mask(c.kind, c.in); got != c.want {
			t.Errorf("Mask(%d, %q) = %q, want %q", c.kind, c.in, got, c.want)
		}
	}
}

func BenchmarkEncrypt(b *testing.B) {
	for range b.N {
		_, _ = Encrypt(KindPhone, "13812345678")
	}
}

func BenchmarkDecrypt(b *testing.B) {
	e, _ := Encrypt(KindPhone, "13812345678")
	b.ResetTimer()
	for range b.N {
		_, _ = Decrypt(KindPhone, e)
	}
}

func BenchmarkIndex(b *testing.B) {
	for range b.N {
		_ = Index(KindPhone, "13812345678")
	}
}
