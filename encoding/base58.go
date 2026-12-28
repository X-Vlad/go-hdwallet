// Package encoding provides various encoding utilities for cryptocurrency addresses
package encoding

import (
	"crypto/sha256"
	"fmt"
	"math/big"
)

const base58Alphabet = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"

// Base58Encode encodes a byte slice to a Base58 string
func Base58Encode(input []byte) string {
	if len(input) == 0 {
		return ""
	}

	// Count leading zeros
	leadingZeros := 0
	for _, b := range input {
		if b != 0 {
			break
		}
		leadingZeros++
	}

	// Convert to big integer
	x := new(big.Int).SetBytes(input)

	// Encode
	base := big.NewInt(58)
	zero := big.NewInt(0)
	mod := new(big.Int)

	var result []byte
	for x.Cmp(zero) > 0 {
		x.DivMod(x, base, mod)
		result = append(result, base58Alphabet[mod.Int64()])
	}

	// Add leading '1's for each leading zero byte
	for i := 0; i < leadingZeros; i++ {
		result = append(result, base58Alphabet[0])
	}

	// Reverse the result
	for i, j := 0, len(result)-1; i < j; i, j = i+1, j-1 {
		result[i], result[j] = result[j], result[i]
	}

	return string(result)
}

// Base58Decode decodes a Base58 string to a byte slice
func Base58Decode(input string) ([]byte, error) {
	if len(input) == 0 {
		return nil, nil
	}

	// Build alphabet index map
	alphabetMap := make(map[rune]int64)
	for i, c := range base58Alphabet {
		alphabetMap[c] = int64(i)
	}

	// Count leading '1's
	leadingOnes := 0
	for _, c := range input {
		if c != '1' {
			break
		}
		leadingOnes++
	}

	// Decode
	result := big.NewInt(0)
	base := big.NewInt(58)

	for _, c := range input {
		val, ok := alphabetMap[c]
		if !ok {
			return nil, fmt.Errorf("invalid base58 character: %q", c)
		}
		result.Mul(result, base)
		result.Add(result, big.NewInt(val))
	}

	// Convert to bytes
	decoded := result.Bytes()

	// Add leading zero bytes
	output := make([]byte, leadingOnes+len(decoded))
	copy(output[leadingOnes:], decoded)

	return output, nil
}

// Base58CheckEncode encodes with a 4-byte checksum (used in Bitcoin addresses)
func Base58CheckEncode(version byte, payload []byte) string {
	// Version + payload
	data := make([]byte, 1+len(payload))
	data[0] = version
	copy(data[1:], payload)

	// Double SHA256 for checksum
	hash1 := sha256.Sum256(data)
	hash2 := sha256.Sum256(hash1[:])
	checksum := hash2[:4]

	// Append checksum
	data = append(data, checksum...)

	return Base58Encode(data)
}

// Base58CheckDecode decodes and verifies the checksum
func Base58CheckDecode(input string) (version byte, payload []byte, err error) {
	decoded, err := Base58Decode(input)
	if err != nil {
		return 0, nil, err
	}

	if len(decoded) < 5 {
		return 0, nil, fmt.Errorf("decoded data too short: %d bytes", len(decoded))
	}

	// Split into version, payload, and checksum
	version = decoded[0]
	payload = decoded[1 : len(decoded)-4]
	checksum := decoded[len(decoded)-4:]

	// Verify checksum
	data := decoded[:len(decoded)-4]
	hash1 := sha256.Sum256(data)
	hash2 := sha256.Sum256(hash1[:])
	expectedChecksum := hash2[:4]

	for i := 0; i < 4; i++ {
		if checksum[i] != expectedChecksum[i] {
			return 0, nil, fmt.Errorf("invalid checksum")
		}
	}

	return version, payload, nil
}
