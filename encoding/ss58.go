package encoding

import (
	"fmt"

	"golang.org/x/crypto/blake2b"
)

// SS58 encoding for Substrate-based chains (Polkadot, Kusama, etc.)

var ss58Prefix = []byte("SS58PRE")

// SS58Encode encodes a public key with a network prefix to SS58 format
func SS58Encode(publicKey []byte, network byte) (string, error) {
	if len(publicKey) != 32 {
		return "", fmt.Errorf("public key must be 32 bytes, got %d", len(publicKey))
	}

	// Prefixes from 64 up use a two-byte form that is not implemented here
	if network > 63 {
		return "", fmt.Errorf("unsupported SS58 network prefix: %d (max 63)", network)
	}

	// Payload: network byte + public key
	payload := make([]byte, 1+len(publicKey))
	payload[0] = network
	copy(payload[1:], publicKey)

	// Checksum: blake2b-512 of "SS58PRE" + payload, take first 2 bytes
	hasher, err := blake2b.New512(nil)
	if err != nil {
		return "", fmt.Errorf("failed to create blake2b hasher: %w", err)
	}
	hasher.Write(ss58Prefix)
	hasher.Write(payload)
	checksum := hasher.Sum(nil)[:2]

	// Result: base58(payload + checksum)
	data := append(payload, checksum...)
	return Base58Encode(data), nil
}

// SS58Decode decodes an SS58 address to network prefix and public key
func SS58Decode(address string) (network byte, publicKey []byte, err error) {
	decoded, err := Base58Decode(address)
	if err != nil {
		return 0, nil, fmt.Errorf("failed to decode base58: %w", err)
	}

	if len(decoded) < 35 {
		return 0, nil, fmt.Errorf("decoded data too short: %d bytes", len(decoded))
	}

	network = decoded[0]
	publicKey = decoded[1 : len(decoded)-2]
	checksum := decoded[len(decoded)-2:]

	// Verify checksum
	hasher, err := blake2b.New512(nil)
	if err != nil {
		return 0, nil, fmt.Errorf("failed to create blake2b hasher: %w", err)
	}
	hasher.Write(ss58Prefix)
	hasher.Write(decoded[:len(decoded)-2])
	expectedChecksum := hasher.Sum(nil)[:2]

	if checksum[0] != expectedChecksum[0] || checksum[1] != expectedChecksum[1] {
		return 0, nil, fmt.Errorf("invalid checksum")
	}

	return network, publicKey, nil
}
