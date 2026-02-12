package networks

import (
	"crypto/ed25519"
	"encoding/binary"
	"encoding/hex"
	"fmt"

	"github.com/X-Vlad/go-hdwallet"
	"github.com/X-Vlad/go-hdwallet/encoding"
)

// StellarGenerator generates Stellar Lumens (XLM) wallets
// Path: m/44'/148'/index' (SLIP-0010 Ed25519, all hardened)
type StellarGenerator struct{}

// NewStellarGenerator creates a new Stellar generator
func NewStellarGenerator() *StellarGenerator {
	return &StellarGenerator{}
}

// Network returns the network identifier
func (g *StellarGenerator) Network() string {
	return "xlm"
}

// CoinType returns the BIP44 coin type (148 for XLM)
func (g *StellarGenerator) CoinType() uint32 {
	return 148
}

// Generate creates a Stellar wallet at the specified index
// Path: m/44'/148'/index' (SEP-0005 standard)
func (g *StellarGenerator) Generate(seed []byte, index uint32) (*hdwallet.WalletInfo, error) {
	path := fmt.Sprintf("m/44'/148'/%d'", index)

	// Derive private key using SLIP-0010 for Ed25519
	privateKey, err := deriveSLIP0010Ed25519(seed, []uint32{44, 148, index})
	if err != nil {
		return nil, fmt.Errorf("failed to derive key: %w", err)
	}

	edPrivKey := ed25519.NewKeyFromSeed(privateKey)
	edPubKey := edPrivKey.Public().(ed25519.PublicKey)

	// Stellar address: StrKey encoding with version byte 0x30 (G... for public key)
	address, err := stellarEncodeAddress(edPubKey)
	if err != nil {
		return nil, fmt.Errorf("failed to encode address: %w", err)
	}

	// Stellar secret key: StrKey encoding with version byte 0xC0 (S... for seed)
	secret, err := stellarEncodeSecret(privateKey)
	if err != nil {
		return nil, fmt.Errorf("failed to encode secret: %w", err)
	}

	return &hdwallet.WalletInfo{
		Coin:       "Stellar",
		Network:    "xlm",
		Address:    address,
		PrivateKey: secret,
		PublicKey:  hex.EncodeToString(edPubKey),
		Path:       path,
	}, nil
}

// stellarEncodeAddress encodes a Stellar public key to G... format
func stellarEncodeAddress(publicKey []byte) (string, error) {
	if len(publicKey) != 32 {
		return "", fmt.Errorf("invalid public key length: %d", len(publicKey))
	}

	// Version byte for Ed25519 public key: 6 << 3 = 48 (0x30)
	payload := make([]byte, 1+32)
	payload[0] = 6 << 3 // AccountID version byte
	copy(payload[1:], publicKey)

	// CRC16-XMODEM checksum
	checksum := encoding.CRC16XMODEM(payload)
	checksumBytes := make([]byte, 2)
	binary.LittleEndian.PutUint16(checksumBytes, checksum)

	data := append(payload, checksumBytes...)
	return encoding.Base32StdEncode(data), nil
}

// stellarEncodeSecret encodes a Stellar seed to S... format
func stellarEncodeSecret(seed []byte) (string, error) {
	if len(seed) != 32 {
		return "", fmt.Errorf("invalid seed length: %d", len(seed))
	}

	// Version byte for Ed25519 seed: 18 << 3 = 144 (0x90)
	payload := make([]byte, 1+32)
	payload[0] = 18 << 3 // Seed version byte
	copy(payload[1:], seed)

	// CRC16-XMODEM checksum
	checksum := encoding.CRC16XMODEM(payload)
	checksumBytes := make([]byte, 2)
	binary.LittleEndian.PutUint16(checksumBytes, checksum)

	data := append(payload, checksumBytes...)
	return encoding.Base32StdEncode(data), nil
}

// Stellar returns a Stellar Lumens (XLM) generator
func Stellar() *StellarGenerator {
	return NewStellarGenerator()
}

// XLM is an alias for Stellar
func XLM() *StellarGenerator {
	return NewStellarGenerator()
}
