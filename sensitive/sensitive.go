// Package sensitive encrypts, indexes and masks personal sensitive data,
// such as ID card numbers, real names, phone numbers and emails.
//
// Ciphertext layout (base64 raw url encoded):
//
//	keyID (1) + nonce (12) + AES-256-GCM(plaintext, aad = kind) + tag (16)
//
// keyID enables key rotation: new data is always encrypted with the current
// key, while data encrypted with any registered key can still be decrypted.
// kind is bound as additional data, so a ciphertext of one kind cannot be
// decrypted as another kind.
//
// Since encryption is randomized, use Index (a keyed HMAC blind index) for
// equality lookups, e.g. store it in an indexed column to find user by phone.
package sensitive

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strings"
	"unicode/utf8"
)

// Kind is the type of sensitive data.
type Kind uint8

const (
	KindIDCard Kind = iota + 1
	KindName
	KindPhone
	KindEmail
)

const (
	keySize   = 32 // AES-256
	nonceSize = 12
	tagSize   = 16
	overhead  = 1 + nonceSize + tagSize
)

var (
	ErrInvalidKey        = errors.New("sensitive: key must be 32 bytes")
	ErrInvalidIndexKey   = errors.New("sensitive: index key must be at least 32 bytes")
	ErrCurrentKeyMissing = errors.New("sensitive: current key id not registered")
	ErrInvalidData       = errors.New("sensitive: invalid ciphertext")
	ErrUnknownKey        = errors.New("sensitive: unknown key id")
)

var enc = base64.RawURLEncoding

// Default keys, randomly generated for demo and testing only. They are public in
// the source code, so data encrypted with them is NOT protected.
// Changing or removing a key makes data encrypted (or indexed) with it unrecoverable.
// For production, load keys from a secret manager and call New.
var (
	defaultKeys = map[byte]string{
		1: "dd66d6b12041bca9ae77a6846468387f2ee8dab1b55cd60391f7e8437ed5321f",
	}
	defaultKeyID    byte = 1
	defaultIndexKey      = "d3b4a7a6480b77876dd214efe40194c0bba9971633e49478f26cc22634352f28"
)

var std = mustDefault()

func mustDefault() *Cipher {
	keys := make(map[byte][]byte, len(defaultKeys))
	for id, k := range defaultKeys {
		b, err := hex.DecodeString(k)
		if err != nil {
			panic("sensitive: " + err.Error())
		}
		keys[id] = b
	}
	idx, err := hex.DecodeString(defaultIndexKey)
	if err != nil {
		panic("sensitive: " + err.Error())
	}
	c, err := New(keys, defaultKeyID, idx)
	if err != nil {
		panic(err)
	}
	return c
}

// Cipher encrypts and decrypts sensitive data. It is safe for concurrent use.
type Cipher struct {
	aeads    [256]cipher.AEAD
	current  byte
	indexKey []byte
}

// New creates a Cipher.
// keys maps key id to a 32-byte AES key, current is the key id used for encryption,
// indexKey is the HMAC key used by Index and should be independent of encryption keys.
func New(keys map[byte][]byte, current byte, indexKey []byte) (*Cipher, error) {
	if len(indexKey) < keySize {
		return nil, ErrInvalidIndexKey
	}
	c := &Cipher{current: current, indexKey: append([]byte(nil), indexKey...)}
	for id, k := range keys {
		if len(k) != keySize {
			return nil, ErrInvalidKey
		}
		block, err := aes.NewCipher(k)
		if err != nil {
			return nil, err
		}
		aead, err := cipher.NewGCM(block)
		if err != nil {
			return nil, err
		}
		c.aeads[id] = aead
	}
	if c.aeads[current] == nil {
		return nil, ErrCurrentKeyMissing
	}
	return c, nil
}

// Encrypt normalizes and encrypts plaintext of the given kind.
// An empty plaintext yields an empty result.
func (c *Cipher) Encrypt(kind Kind, plaintext string) (string, error) {
	plaintext = Normalize(kind, plaintext)
	if plaintext == "" {
		return "", nil
	}
	raw := make([]byte, 1+nonceSize, overhead+len(plaintext))
	raw[0] = c.current
	if _, err := rand.Read(raw[1:]); err != nil {
		return "", err
	}
	raw = c.aeads[c.current].Seal(raw, raw[1:1+nonceSize], []byte(plaintext), []byte{byte(kind)})
	return enc.EncodeToString(raw), nil
}

// Decrypt decrypts ciphertext produced by Encrypt with the same kind.
// An empty ciphertext yields an empty result.
func (c *Cipher) Decrypt(kind Kind, ciphertext string) (string, error) {
	if ciphertext == "" {
		return "", nil
	}
	raw, err := enc.DecodeString(ciphertext)
	if err != nil || len(raw) <= overhead {
		return "", ErrInvalidData
	}
	aead := c.aeads[raw[0]]
	if aead == nil {
		return "", ErrUnknownKey
	}
	nonce, data := raw[1:1+nonceSize], raw[1+nonceSize:]
	// Decrypt in place to avoid an extra allocation.
	plain, err := aead.Open(data[:0], nonce, data, []byte{byte(kind)})
	if err != nil {
		return "", ErrInvalidData
	}
	return string(plain), nil
}

// Index returns a deterministic blind index of normalized plaintext for equality lookups.
// It cannot be reversed, and an empty plaintext yields an empty result.
func (c *Cipher) Index(kind Kind, plaintext string) string {
	plaintext = Normalize(kind, plaintext)
	if plaintext == "" {
		return ""
	}
	h := hmac.New(sha256.New, c.indexKey)
	h.Write([]byte{byte(kind)})
	h.Write([]byte(plaintext))
	return enc.EncodeToString(h.Sum(nil))
}

// NeedRotate reports whether ciphertext was not encrypted with the current key.
func (c *Cipher) NeedRotate(ciphertext string) bool {
	if ciphertext == "" {
		return false
	}
	// The first 2 base64 chars fully cover the key id byte.
	head, err := enc.DecodeString(ciphertext[:min(len(ciphertext), 4)])
	return err != nil || len(head) == 0 || head[0] != c.current
}

// Encrypt encrypts plaintext with the default Cipher.
func Encrypt(kind Kind, plaintext string) (string, error) { return std.Encrypt(kind, plaintext) }

// Decrypt decrypts ciphertext with the default Cipher.
func Decrypt(kind Kind, ciphertext string) (string, error) { return std.Decrypt(kind, ciphertext) }

// Index returns the blind index with the default Cipher.
func Index(kind Kind, plaintext string) string { return std.Index(kind, plaintext) }

// Normalize canonicalizes plaintext so that equal values share the same index:
// spaces are trimmed, ID card "x" is upper-cased, email is lower-cased,
// and spaces or dashes inside phone numbers are removed.
func Normalize(kind Kind, s string) string {
	s = strings.TrimSpace(s)
	switch kind {
	case KindIDCard:
		return strings.ToUpper(s)
	case KindEmail:
		return strings.ToLower(s)
	case KindPhone:
		if strings.ContainsAny(s, " -") {
			return strings.NewReplacer(" ", "", "-", "").Replace(s)
		}
	}
	return s
}

// Mask masks s for display according to kind:
//
//	KindIDCard: 110101199003071234 -> 110***********1234
//	KindName:   张三 -> 张*, 张三丰 -> 张*丰
//	KindPhone:  13812345678 -> 138****5678
//	KindEmail:  zhangsan@example.com -> z***@example.com
func Mask(kind Kind, s string) string {
	s = strings.TrimSpace(s)
	switch kind {
	case KindIDCard:
		return maskMiddle(s, 3, 4)
	case KindName:
		if utf8.RuneCountInString(s) == 2 {
			return maskMiddle(s, 1, 0)
		}
		return maskMiddle(s, 1, 1)
	case KindPhone:
		return maskMiddle(s, 3, 4)
	case KindEmail:
		at := strings.LastIndexByte(s, '@')
		if at <= 0 {
			return maskMiddle(s, 1, 0)
		}
		// Fixed-length mask hides the length of the local part.
		_, size := utf8.DecodeRuneInString(s)
		return s[:size] + "***" + s[at:]
	}
	return s
}

// MaskIDCard masks an ID card number for display.
func MaskIDCard(s string) string { return Mask(KindIDCard, s) }

// MaskName masks a real name for display.
func MaskName(s string) string { return Mask(KindName, s) }

// MaskPhone masks a phone number for display.
func MaskPhone(s string) string { return Mask(KindPhone, s) }

// MaskEmail masks an email for display.
func MaskEmail(s string) string { return Mask(KindEmail, s) }

// maskMiddle keeps head and tail runes and replaces the rest with '*'.
// If s is too short, only the first rune is kept.
func maskMiddle(s string, head, tail int) string {
	n := utf8.RuneCountInString(s)
	if n == 0 {
		return ""
	}
	if n <= head+tail {
		head, tail = min(1, n-1), 0
	}
	var b strings.Builder
	b.Grow(len(s))
	i := 0
	for _, r := range s {
		if i < head || i >= n-tail {
			b.WriteRune(r)
		} else {
			b.WriteByte('*')
		}
		i++
	}
	return b.String()
}
