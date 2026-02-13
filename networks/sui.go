package networks

import (
	"crypto/ed25519"
	"encoding/hex"
	"fmt"

	"golang.org/x/crypto/blake2b"

	"github.com/X-Vlad/go-hdwallet"
)

// SUIGenerator generates SUI wallets
// Path: m/44'/784'/index'/0'/0' (SLIP-0010 Ed25519, all hardened)
type SUIGenerator struct{}

// NewSUIGenerator creates a new SUI generator
func NewSUIGenerator() *SUIGenerator {
	return &SUIGenerator{}
}

// Network returns the network identifier
func (g *SUIGenerator) Network() string {
	return "sui"
}

// CoinType returns the BIP44 coin type (784 for SUI)
func (g *SUIGenerator) CoinType() uint32 {
	return 784
}

// Generate creates a SUI wallet at the specified index
// Path: m/44'/784'/index'/0'/0' (SLIP-0010 Ed25519)
func (g *SUIGenerator) Generate(seed []byte, index uint32) (*hdwallet.WalletInfo, error) {
	path := fmt.Sprintf("m/44'/784'/%d'/0'/0'", index)

	// Derive private key using SLIP-0010 for Ed25519
	privateKey, err := deriveSLIP0010Ed25519(seed, []uint32{44, 784, index, 0, 0})
	if err != nil {
		return nil, fmt.Errorf("failed to derive key: %w", err)
	}

	edPrivKey := ed25519.NewKeyFromSeed(privateKey)
	edPubKey := edPrivKey.Public().(ed25519.PublicKey)

	// SUI address: 0x + hex(blake2b-256(0x00 || pubkey))
	// Flag byte 0x00 = Ed25519 signature scheme
	flaggedKey := make([]byte, 1+len(edPubKey))
	flaggedKey[0] = 0x00 // Ed25519 flag
	copy(flaggedKey[1:], edPubKey)

	hash := blake2b.Sum256(flaggedKey)
	address := "0x" + hex.EncodeToString(hash[:])

	return &hdwallet.WalletInfo{
		Coin:       "Sui",
		Network:    "sui",
		Address:    address,
		PrivateKey: hex.EncodeToString(privateKey),
		PublicKey:  hex.EncodeToString(edPubKey),
		Path:       path,
	}, nil
}

// SUI returns a SUI generator
func SUI() *SUIGenerator {
	return NewSUIGenerator()
}
