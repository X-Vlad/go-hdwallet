package encoding

import (
	"fmt"
	"strings"
)

// CashAddr encoding for Bitcoin Cash
// Based on the specification: https://github.com/bitcoincashorg/bitcoincash.org/blob/master/spec/cashaddr.md

const cashAddrCharset = "qpzry9x8gf2tvdw0s3jn54khce6mua7l"

// CashAddrType represents the type of CashAddr
type CashAddrType byte

const (
	CashAddrTypeP2PKH CashAddrType = 0
	CashAddrTypeP2SH  CashAddrType = 1
)

// polymod calculates the BCH checksum
func polymod(values []byte) uint64 {
	c := uint64(1)
	for _, v := range values {
		c0 := c >> 35
		c = ((c & 0x07ffffffff) << 5) ^ uint64(v)
		if c0&0x01 != 0 {
			c ^= 0x98f2bc8e61
		}
		if c0&0x02 != 0 {
			c ^= 0x79b76d99e2
		}
		if c0&0x04 != 0 {
			c ^= 0xf33e5fb3c4
		}
		if c0&0x08 != 0 {
			c ^= 0xae2eabe2a8
		}
		if c0&0x10 != 0 {
			c ^= 0x1e4f43e470
		}
	}
	return c ^ 1
}

// prefixExpand expands the prefix for checksum calculation
func prefixExpand(prefix string) []byte {
	result := make([]byte, len(prefix)+1)
	for i, c := range prefix {
		result[i] = byte(c) & 0x1f
	}
	result[len(prefix)] = 0
	return result
}

// convertBits converts between bit groups
func convertBits(data []byte, fromBits, toBits int, pad bool) ([]byte, error) {
	acc := 0
	bits := 0
	var result []byte
	maxv := (1 << toBits) - 1

	for _, value := range data {
		acc = (acc << fromBits) | int(value)
		bits += fromBits
		for bits >= toBits {
			bits -= toBits
			result = append(result, byte((acc>>bits)&maxv))
		}
	}

	if pad {
		if bits > 0 {
			result = append(result, byte((acc<<(toBits-bits))&maxv))
		}
	} else if bits >= fromBits || ((acc<<(toBits-bits))&maxv) != 0 {
		return nil, fmt.Errorf("invalid bit conversion")
	}

	return result, nil
}

// EncodeCashAddr encodes a hash to CashAddr format
func EncodeCashAddr(prefix string, addrType CashAddrType, hash []byte) (string, error) {
	// Determine version byte based on hash length and type
	var versionByte byte
	switch len(hash) {
	case 20:
		versionByte = byte(addrType) << 3 // 0 for P2PKH, 8 for P2SH
	case 24:
		versionByte = byte(addrType)<<3 | 1
	case 28:
		versionByte = byte(addrType)<<3 | 2
	case 32:
		versionByte = byte(addrType)<<3 | 3
	case 40:
		versionByte = byte(addrType)<<3 | 4
	case 48:
		versionByte = byte(addrType)<<3 | 5
	case 56:
		versionByte = byte(addrType)<<3 | 6
	case 64:
		versionByte = byte(addrType)<<3 | 7
	default:
		return "", fmt.Errorf("invalid hash length: %d", len(hash))
	}

	// Create payload: version byte + hash
	payload := append([]byte{versionByte}, hash...)

	// Convert to 5-bit groups
	payload5bit, err := convertBits(payload, 8, 5, true)
	if err != nil {
		return "", fmt.Errorf("failed to convert bits: %w", err)
	}

	// Calculate checksum
	prefixData := prefixExpand(prefix)
	checksumInput := append(prefixData, payload5bit...)
	checksumInput = append(checksumInput, []byte{0, 0, 0, 0, 0, 0, 0, 0}...)
	checksumValue := polymod(checksumInput)

	// Create checksum bytes
	checksum := make([]byte, 8)
	for i := 0; i < 8; i++ {
		checksum[i] = byte((checksumValue >> (5 * (7 - i))) & 0x1f)
	}

	// Combine payload and checksum
	combined := append(payload5bit, checksum...)

	// Encode to string
	var result strings.Builder
	result.WriteString(prefix)
	result.WriteByte(':')
	for _, b := range combined {
		result.WriteByte(cashAddrCharset[b])
	}

	return result.String(), nil
}

// DecodeCashAddr decodes a CashAddr to its components
func DecodeCashAddr(address string) (prefix string, addrType CashAddrType, hash []byte, err error) {
	// Find the separator
	colonPos := strings.LastIndex(address, ":")
	if colonPos == -1 {
		// Try with default prefix
		prefix = "bitcoincash"
	} else {
		prefix = strings.ToLower(address[:colonPos])
		address = address[colonPos+1:]
	}

	address = strings.ToLower(address)

	// Decode characters
	data := make([]byte, len(address))
	for i, c := range address {
		idx := strings.IndexRune(cashAddrCharset, c)
		if idx == -1 {
			return "", 0, nil, fmt.Errorf("invalid character: %c", c)
		}
		data[i] = byte(idx)
	}

	// The checksum alone is 8 characters
	if len(data) < 8 {
		return "", 0, nil, fmt.Errorf("address too short")
	}

	// Verify checksum
	prefixData := prefixExpand(prefix)
	checksumInput := append(prefixData, data...)
	if polymod(checksumInput) != 0 {
		return "", 0, nil, fmt.Errorf("invalid checksum")
	}

	// Remove checksum (last 8 bytes)
	payload5bit := data[:len(data)-8]

	// Convert from 5-bit to 8-bit
	payload, err := convertBits(payload5bit, 5, 8, false)
	if err != nil {
		return "", 0, nil, fmt.Errorf("failed to convert bits: %w", err)
	}

	if len(payload) == 0 {
		return "", 0, nil, fmt.Errorf("empty payload")
	}

	// Extract version and hash
	versionByte := payload[0]
	hash = payload[1:]

	// Determine address type
	addrType = CashAddrType((versionByte >> 3) & 0x0f)

	return prefix, addrType, hash, nil
}
