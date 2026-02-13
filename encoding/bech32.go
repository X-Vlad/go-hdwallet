package encoding

import (
	"fmt"
	"strings"
)

// Bech32 encoding for SegWit addresses and other uses
// Based on BIP173 specification

const bech32Charset = "qpzry9x8gf2tvdw0s3jn54khce6mua7l"

// Bech32Encode encodes data with a human-readable part into a bech32 string
func Bech32Encode(hrp string, data []byte) (string, error) {
	values := make([]byte, len(data))
	copy(values, data)

	checksum := bech32CreateChecksum(hrp, values)
	combined := append(values, checksum...)

	var result strings.Builder
	result.WriteString(hrp)
	result.WriteByte('1')
	for _, v := range combined {
		if int(v) >= len(bech32Charset) {
			return "", fmt.Errorf("invalid data value: %d", v)
		}
		result.WriteByte(bech32Charset[v])
	}

	return result.String(), nil
}

// Bech32Decode decodes a bech32 string into hrp and data
func Bech32Decode(bech string) (string, []byte, error) {
	bech = strings.ToLower(bech)

	pos := strings.LastIndex(bech, "1")
	if pos < 1 || pos+7 > len(bech) {
		return "", nil, fmt.Errorf("invalid bech32 string")
	}

	hrp := bech[:pos]
	dataStr := bech[pos+1:]

	data := make([]byte, len(dataStr))
	for i, c := range dataStr {
		idx := strings.IndexRune(bech32Charset, c)
		if idx == -1 {
			return "", nil, fmt.Errorf("invalid character: %c", c)
		}
		data[i] = byte(idx)
	}

	if !bech32VerifyChecksum(hrp, data) {
		return "", nil, fmt.Errorf("invalid checksum")
	}

	return hrp, data[:len(data)-6], nil
}

func bech32Polymod(values []byte) uint32 {
	gen := []uint32{0x3b6a57b2, 0x26508e6d, 0x1ea119fa, 0x3d4233dd, 0x2a1462b3}
	chk := uint32(1)
	for _, v := range values {
		b := chk >> 25
		chk = ((chk & 0x1ffffff) << 5) ^ uint32(v)
		for i := 0; i < 5; i++ {
			if (b>>uint(i))&1 == 1 {
				chk ^= gen[i]
			}
		}
	}
	return chk
}

func bech32HRPExpand(hrp string) []byte {
	result := make([]byte, len(hrp)*2+1)
	for i, c := range hrp {
		result[i] = byte(c >> 5)
	}
	result[len(hrp)] = 0
	for i, c := range hrp {
		result[len(hrp)+1+i] = byte(c & 0x1f)
	}
	return result
}

func bech32VerifyChecksum(hrp string, data []byte) bool {
	values := append(bech32HRPExpand(hrp), data...)
	return bech32Polymod(values) == 1
}

func bech32CreateChecksum(hrp string, data []byte) []byte {
	values := append(bech32HRPExpand(hrp), data...)
	values = append(values, []byte{0, 0, 0, 0, 0, 0}...)
	polymod := bech32Polymod(values) ^ 1
	checksum := make([]byte, 6)
	for i := 0; i < 6; i++ {
		checksum[i] = byte((polymod >> (5 * (5 - i))) & 0x1f)
	}
	return checksum
}

// ConvertBits converts data between bit groups (exported version)
func ConvertBits(data []byte, fromBits, toBits int, pad bool) ([]byte, error) {
	return convertBits(data, fromBits, toBits, pad)
}
