package encoding

import (
	"encoding/base32"
	"strings"
)

// Base32StdEncode encodes bytes to standard Base32 (no padding) - used by Stellar
func Base32StdEncode(data []byte) string {
	return strings.TrimRight(base32.StdEncoding.EncodeToString(data), "=")
}

// Base32StdDecode decodes standard Base32 string (handles missing padding)
func Base32StdDecode(s string) ([]byte, error) {
	// Add padding if needed
	if m := len(s) % 8; m != 0 {
		s += strings.Repeat("=", 8-m)
	}
	return base32.StdEncoding.DecodeString(s)
}
