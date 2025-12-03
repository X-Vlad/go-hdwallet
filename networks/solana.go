package networks

import (
	"crypto/ed25519"
	"crypto/hmac"
	"crypto/sha512"
	"encoding/binary"
	"encoding/hex"
	"fmt"

	"github.com/X-Vlad/go-hdwallet"
	"github.com/X-Vlad/go-hdwallet/encoding"
)

// ============================================================================
// Solana Phantom/Solflare Generator (m/44'/501'/0'/0')
// ============================================================================

// SolanaGenerator generates Solana wallets compatible with Phantom, Solflare, Ledger
// Path: m/44'/501'/account'/0'
type SolanaGenerator struct{}

// NewSolanaGenerator creates a new Solana generator (Phantom compatible)
func NewSolanaGenerator() *SolanaGenerator {
	return &SolanaGenerator{}
}

// Network returns the network identifier
func (g *SolanaGenerator) Network() string {
	return "solana"
}

// CoinType returns the BIP44 coin type (501 for Solana)
func (g *SolanaGenerator) CoinType() uint32 {
	return 501
}

// Generate creates a Solana wallet at the specified index
// Path: m/44'/501'/index'/0' (Phantom, Solflare, Ledger compatible)
func (g *SolanaGenerator) Generate(seed []byte, index uint32) (*hdwallet.WalletInfo, error) {
	path := fmt.Sprintf("m/44'/501'/%d'/0'", index)

	// 4-level path: purpose / coin_type / account / change
	privateKey, err := deriveSolanaKey(seed, []uint32{44, 501, index, 0})
	if err != nil {
		return nil, err
	}

	edPrivKey := ed25519.NewKeyFromSeed(privateKey)
	edPubKey := edPrivKey.Public().(ed25519.PublicKey)

	address := encoding.Base58Encode(edPubKey)

	return &hdwallet.WalletInfo{
		Coin:       "Solana",
		Network:    "solana",
		Address:    address,
		PrivateKey: hex.EncodeToString(privateKey),
		PublicKey:  hex.EncodeToString(edPubKey),
		Path:       path,
		Version:    "phantom/solflare",
	}, nil
}

// ============================================================================
// Solana Trust Wallet Generator (m/44'/501'/0')
// ============================================================================

// SolanaTrustWalletGenerator generates Solana wallets compatible with Trust Wallet
// Path: m/44'/501'/account' (3 levels, no change level)
type SolanaTrustWalletGenerator struct{}

// NewSolanaTrustWalletGenerator creates a new Solana generator (Trust Wallet compatible)
func NewSolanaTrustWalletGenerator() *SolanaTrustWalletGenerator {
	return &SolanaTrustWalletGenerator{}
}

// Network returns the network identifier
func (g *SolanaTrustWalletGenerator) Network() string {
	return "solana"
}

// CoinType returns the BIP44 coin type
func (g *SolanaTrustWalletGenerator) CoinType() uint32 {
	return 501
}

// Generate creates a Solana wallet at the specified index
// Path: m/44'/501'/index' (Trust Wallet compatible - 3 levels only!)
func (g *SolanaTrustWalletGenerator) Generate(seed []byte, index uint32) (*hdwallet.WalletInfo, error) {
	path := fmt.Sprintf("m/44'/501'/%d'", index)

	// 3-level path: purpose / coin_type / account (NO change level!)
	privateKey, err := deriveSolanaKey(seed, []uint32{44, 501, index})
	if err != nil {
		return nil, err
	}

	edPrivKey := ed25519.NewKeyFromSeed(privateKey)
	edPubKey := edPrivKey.Public().(ed25519.PublicKey)

	address := encoding.Base58Encode(edPubKey)

	return &hdwallet.WalletInfo{
		Coin:       "Solana",
		Network:    "solana",
		Address:    address,
		PrivateKey: hex.EncodeToString(privateKey),
		PublicKey:  hex.EncodeToString(edPubKey),
		Path:       path,
		Version:    "trust-wallet",
	}, nil
}

// ============================================================================
// Helper functions
// ============================================================================

// deriveSolanaKey implements SLIP-0010 key derivation for Ed25519
func deriveSolanaKey(seed []byte, path []uint32) ([]byte, error) {
	mac := hmac.New(sha512.New, []byte("ed25519 seed"))
	mac.Write(seed)
	I := mac.Sum(nil)

	key := I[:32]
	chainCode := I[32:]

	for _, childIndex := range path {
		// All Ed25519 derivations must be hardened
		hardenedIndex := childIndex + 0x80000000

		data := make([]byte, 37)
		data[0] = 0x00
		copy(data[1:33], key)
		binary.BigEndian.PutUint32(data[33:], hardenedIndex)

		mac = hmac.New(sha512.New, chainCode)
		mac.Write(data)
		I = mac.Sum(nil)

		key = I[:32]
		chainCode = I[32:]
	}

	return key, nil
}

// ============================================================================
// Convenience functions
// ============================================================================

// Solana returns a Solana generator (Phantom/Solflare compatible)
// Path: m/44'/501'/0'/0'
func Solana() *SolanaGenerator {
	return NewSolanaGenerator()
}

// SolanaPhantom is an alias for Solana() - Phantom compatible
func SolanaPhantom() *SolanaGenerator {
	return NewSolanaGenerator()
}

// SolanaTrustWallet returns a Trust Wallet compatible Solana generator
// Path: m/44'/501'/0' (different from Phantom!)
func SolanaTrustWallet() *SolanaTrustWalletGenerator {
	return NewSolanaTrustWalletGenerator()
}
