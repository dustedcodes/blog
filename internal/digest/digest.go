// Package digest computes deterministic SHA-256 fingerprints of ordered string fields.
package digest

import (
	"crypto/sha256"
	"encoding/hex"
	"strconv"
)

// Fields returns the lowercase hex SHA-256 digest of fields.
//
// Each field is framed as its decimal byte length, a colon, and its bytes (a netstring
// without the trailing comma) before hashing. The framing is prefix-free, so distinct
// field lists never share an encoding: ("ab", "c"), ("a", "bc"), ("abc") and ("abc", "")
// all produce different digests. SHA-256 is FIPS 140-approved.
func Fields(fields ...string) string {
	h := sha256.New()
	var lenBuf [20]byte // fits any int64 in decimal
	for _, f := range fields {
		h.Write(strconv.AppendInt(lenBuf[:0], int64(len(f)), 10))
		h.Write([]byte{':'})
		h.Write([]byte(f))
	}
	return hex.EncodeToString(h.Sum(nil))
}
