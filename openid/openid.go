// Package openid generates and parses user OpenID based on sqids.
//
// Layout:
//
//	OpenID = "wxu" + seqChar + sqids(seq, cpID, passportID, appUserID)   // 40 chars
//
// seq selects one of the shuffled alphabets, and seqChar is its marker.
package openid

import (
	"github.com/sqids/sqids-go"
)

const (
	openIDPrefix = "wxu"

	OpenIDLength = 40

	// prefix (3) + seqChar (1)
	headerLength    = len(openIDPrefix) + 1
	openidMinLength = OpenIDLength - headerLength
)

var (
	// alphabets acts as the salt pool: each item must be a permutation of
	// [a-zA-Z0-9_-]. The count must be 2^N and must not exceed len(seqChars).
	// Changing any of them invalidates all IDs generated before.
	alphabets = []string{
		"Ii54wEP3uKTfzFmr9CtRlSZOq_VA76yxJa2oXMe-k81pDLsWdgBQ0cHhnvNGjbYU",
		"KXlS-Ch8WeOE1td2AsYijLyHP0MqmFnwvRQgcJ45_GUupVTN9IBxDzroZa76f3bk",
		"xBSEjRHdJnmk1vL_MoAyVWP8iQUKTaIl3zNe-Y65qb0Fg4uG2frtwpcZ7XC9hDOs",
		"JbILiBtqQXOyNlHgGUKk5e9ZuE08F3VM6cm17WdDTjxpwnAr-ozaRSshCfY4P_2v",
		"x804UQfFEjr3PeqS7zVvuJT1piYgcLtl6KasMGy5d2HORnXbCDNokBhW_-ZwAIm9",
		"g_mKNvnM3Ip74cryhqFCfU6J5X8OlPaZozxQdwABjekDSV-HEtRYb10iGT92uWsL",
		"25MfS-e1oCU6awAZQRPGXun9bqFD0tTzpiYklyvKOm_djrEBVhJxIs8W34HL7Ncg",
		"x9vPDmkig7e6yQ3WbjEpaYCt2cqnhrMX8TBU1NGIJKHo_zdR5Lful4ZVs0SF-wOA",
	}

	// seqChars maps seq index to its marker char; must contain unique chars.
	seqChars = "fMs7oPD0x9jVlRy48vbCuN5LgXYpUhBJkZcITQFritSemWzdKOn3H2Eq1Gaw6A"

	seqMask = uint64(len(alphabets) - 1)
	seqMap  = make(map[byte]uint64, len(alphabets))

	coders []*sqids.Sqids
)

func init() {
	n := len(alphabets)
	if n == 0 || n&(n-1) != 0 || n > len(seqChars) {
		panic("openid: alphabets count must be 2^N and not exceed len(seqChars)")
	}

	coders = make([]*sqids.Sqids, n)
	for i, a := range alphabets {
		// A nil blocklist disables re-encoding, which keeps outputs stable.
		s, err := sqids.New(sqids.Options{Alphabet: a, MinLength: uint8(openidMinLength)})
		if err != nil {
			panic("openid: " + err.Error())
		}
		coders[i] = s
		seqMap[seqChars[i]] = uint64(i)
	}
}

// GetOpenID generates user OpenID on a CP app, length is fixed to OpenIDLength.
func GetOpenID(cpID uint32, passportID, appUserID int64) string {
	seq := uint64(passportID) & seqMask
	// Encode only fails when blocklist regeneration is exhausted,
	// which cannot happen since the blocklist is disabled.
	id, _ := coders[seq].Encode([]uint64{seq, uint64(cpID), uint64(passportID), uint64(appUserID)})
	return openIDPrefix + seqChars[seq:seq+1] + id
}

// ParseOpenID parses OpenID into cpID, passportID and appUserID, all values are 0 if invalid.
func ParseOpenID(openID string) (cpID uint32, passportID, appUserID int64) {
	if len(openID) != OpenIDLength || openID[:len(openIDPrefix)] != openIDPrefix {
		return
	}
	seq, ok := seqMap[openID[len(openIDPrefix)]]
	if !ok {
		return
	}
	body := openID[headerLength:]
	coder := coders[seq]
	nums := coder.Decode(body)
	if len(nums) != 4 || nums[0] != seq || nums[1] > uint64(^uint32(0)) {
		return
	}
	// Re-encode to reject non-canonical or overflowed inputs.
	if id, err := coder.Encode(nums); err != nil || id != body {
		return
	}
	return uint32(nums[1]), int64(nums[2]), int64(nums[3])
}

// VerifyOpenID reports whether openID belongs to passportID and appUserID.
func VerifyOpenID(openID string, passportID, appUserID int64) bool {
	_, pid, auid := ParseOpenID(openID)
	return pid != 0 && pid == passportID && auid == appUserID
}

// VerifyOpenIDAndCPID reports whether openID is valid and belongs to cpID.
func VerifyOpenIDAndCPID(openID string, cpID uint32) bool {
	id, pid, auid := ParseOpenID(openID)
	if id == 0 || pid == 0 || auid == 0 {
		return false
	}
	return id == cpID
}
