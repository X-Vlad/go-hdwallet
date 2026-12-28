package networks

import (
	"encoding/hex"
	"fmt"

	"filippo.io/edwards25519"
	"github.com/X-Vlad/go-hdwallet"
	"github.com/X-Vlad/go-hdwallet/encoding"
	"golang.org/x/crypto/sha3"
)

// MoneroGenerator generates Monero (XMR) wallets
// Uses SLIP-0010 Ed25519 derivation with Monero-specific key conversion
// Path: m/44'/128'/index' (SLIP-0010 Ed25519), compatible with Trezor.
// Ledger and Cake Wallet derive Monero keys differently and give other addresses.
type MoneroGenerator struct{}

// NewMoneroGenerator creates a new Monero generator
func NewMoneroGenerator() *MoneroGenerator {
	return &MoneroGenerator{}
}

// Network returns the network identifier
func (g *MoneroGenerator) Network() string {
	return "xmr"
}

// CoinType returns the BIP44 coin type (128 for XMR)
func (g *MoneroGenerator) CoinType() uint32 {
	return 128
}

// Generate creates a Monero wallet at the specified index
// Path: m/44'/128'/index'
// Monero derives spend key from BIP39 seed, then view key from spend key
func (g *MoneroGenerator) Generate(seed []byte, index uint32) (*hdwallet.WalletInfo, error) {
	path := fmt.Sprintf("m/44'/128'/%d'", index)

	// Derive private spend key using SLIP-0010 for Ed25519
	derivedKey, err := deriveSLIP0010Ed25519(seed, []uint32{44, 128, index})
	if err != nil {
		return nil, fmt.Errorf("failed to derive key: %w", err)
	}

	// Reduce the derived key to a valid Ed25519 scalar (Monero private spend key)
	privateSpendKey, err := scReduce32(derivedKey)
	if err != nil {
		return nil, fmt.Errorf("failed to reduce spend key: %w", err)
	}

	// Derive private view key: Keccak256(private_spend_key) reduced to scalar
	viewKeyHash := keccak256(privateSpendKey[:])
	privateViewKey, err := scReduce32(viewKeyHash)
	if err != nil {
		return nil, fmt.Errorf("failed to reduce view key: %w", err)
	}

	// Derive public keys from private keys using Ed25519 base point multiplication
	publicSpendKey, err := edwardsScalarBaseMult(privateSpendKey)
	if err != nil {
		return nil, fmt.Errorf("failed to compute public spend key: %w", err)
	}
	publicViewKey, err := edwardsScalarBaseMult(privateViewKey)
	if err != nil {
		return nil, fmt.Errorf("failed to compute public view key: %w", err)
	}

	// Generate Monero address: network_byte + public_spend_key + public_view_key + checksum
	address := moneroEncodeAddress(0x12, publicSpendKey[:], publicViewKey[:])

	return &hdwallet.WalletInfo{
		Coin:       "Monero",
		Network:    "xmr",
		Address:    address,
		PrivateKey: hex.EncodeToString(privateSpendKey[:]),
		PublicKey:  hex.EncodeToString(publicSpendKey[:]),
		Path:       path,
		Version:    fmt.Sprintf("view_key:%s", hex.EncodeToString(privateViewKey[:])),
	}, nil
}

// scReduce32 reduces a 32-byte value modulo the Ed25519 group order l
// l = 2^252 + 27742317777372353535851937790883648493
// Uses filippo.io/edwards25519 SetUniformBytes with zero-padded 64-byte input
func scReduce32(key []byte) ([32]byte, error) {
	var wide [64]byte
	copy(wide[:32], key[:32])
	// High 32 bytes are zero, so SetUniformBytes computes key mod l

	scalar, err := edwards25519.NewScalar().SetUniformBytes(wide[:])
	if err != nil {
		return [32]byte{}, fmt.Errorf("scReduce32 failed: %w", err)
	}

	var result [32]byte
	copy(result[:], scalar.Bytes())
	return result, nil
}

// edwardsScalarBaseMult computes scalar * G on the Ed25519 curve
// where G is the Ed25519 basepoint. Returns the 32-byte compressed point.
func edwardsScalarBaseMult(scalar [32]byte) ([32]byte, error) {
	s, err := edwards25519.NewScalar().SetCanonicalBytes(scalar[:])
	if err != nil {
		return [32]byte{}, fmt.Errorf("invalid scalar: %w", err)
	}

	point := edwards25519.NewIdentityPoint().ScalarBaseMult(s)

	var result [32]byte
	copy(result[:], point.Bytes())
	return result, nil
}

// keccak256 computes Keccak-256 hash (original Keccak, NOT NIST SHA3-256)
// Monero uses the pre-NIST Keccak-256 variant
func keccak256(data []byte) []byte {
	h := sha3.NewLegacyKeccak256()
	h.Write(data)
	return h.Sum(nil)
}

// moneroEncodeAddress encodes a Monero address
func moneroEncodeAddress(netByte byte, publicSpendKey, publicViewKey []byte) string {
	data := make([]byte, 1+32+32)
	data[0] = netByte
	copy(data[1:33], publicSpendKey)
	copy(data[33:65], publicViewKey)

	// Monero uses Keccak-256 for address checksum (first 4 bytes)
	hash := keccak256(data)
	checksum := hash[:4]

	data = append(data, checksum...)

	// Monero Base58: encode in 8-byte blocks
	return moneroBase58Encode(data)
}

// moneroBase58Encode encodes data using Monero's block-based Base58
func moneroBase58Encode(data []byte) string {
	// Monero encodes in blocks of 8 bytes -> 11 chars, last block may be smaller
	fullBlocks := len(data) / 8
	lastBlockSize := len(data) % 8

	var result string
	for i := 0; i < fullBlocks; i++ {
		block := data[i*8 : (i+1)*8]
		encoded := encoding.Base58Encode(block)
		// Pad to 11 characters
		for len(encoded) < 11 {
			encoded = "1" + encoded
		}
		result += encoded
	}

	if lastBlockSize > 0 {
		block := data[fullBlocks*8:]
		encoded := encoding.Base58Encode(block)
		// Last block encoding sizes
		expectedLen := map[int]int{1: 2, 2: 3, 3: 5, 4: 6, 5: 7, 6: 9, 7: 10}
		if padLen, ok := expectedLen[lastBlockSize]; ok {
			for len(encoded) < padLen {
				encoded = "1" + encoded
			}
		}
		result += encoded
	}

	return result
}

// Monero returns a Monero (XMR) generator
func Monero() *MoneroGenerator {
	return NewMoneroGenerator()
}

// XMR is an alias for Monero
func XMR() *MoneroGenerator {
	return NewMoneroGenerator()
}
