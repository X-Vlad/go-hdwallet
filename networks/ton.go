package networks

import (
	"crypto/ed25519"
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/X-Vlad/go-hdwallet"
	"github.com/xssnick/tonutils-go/ton/wallet"
)

// TONWalletVersion represents the version of TON wallet contract
type TONWalletVersion string

const (
	TONV3R2 TONWalletVersion = "v3r2"
	TONV4R2 TONWalletVersion = "v4r2"
	TONV5R1 TONWalletVersion = "v5r1"
)

// TONMnemonicType represents the type of mnemonic used
type TONMnemonicType string

const (
	// TONMnemonicNative - native TON 24-word mnemonic (Tonkeeper, Tonhub, MyTonWallet)
	TONMnemonicNative TONMnemonicType = "native"
	// TONMnemonicBIP39 - standard BIP39 mnemonic with SLIP-0010 derivation (Trust Wallet)
	TONMnemonicBIP39 TONMnemonicType = "bip39"
)

// ============================================================================
// TON BIP39 Generator (Trust Wallet compatible)
// ============================================================================

// TONBip39Generator generates TON wallets from BIP39 mnemonic using SLIP-0010
// Compatible with Trust Wallet. Ledger uses another path (m/44'/607'/0'/0'/0'/0') and gives another address
type TONBip39Generator struct {
	version TONWalletVersion
}

// NewTONBip39Generator creates a new TON generator for BIP39 mnemonics
func NewTONBip39Generator(version TONWalletVersion) *TONBip39Generator {
	return &TONBip39Generator{
		version: version,
	}
}

// Network returns the network identifier
func (g *TONBip39Generator) Network() string {
	return "ton"
}

// CoinType returns the BIP44 coin type (607 for TON)
func (g *TONBip39Generator) CoinType() uint32 {
	return 607
}

// Generate creates a TON wallet from BIP39 seed using SLIP-0010 derivation
// Path: m/44'/607'/0' (standard for Trust Wallet)
// This is compatible with Trust Wallet and other BIP39-based TON wallets
func (g *TONBip39Generator) Generate(seed []byte, index uint32) (*hdwallet.WalletInfo, error) {
	// Trust Wallet uses: m/44'/607'/0' for first account
	// Some wallets use: m/44'/607'/index'
	path := fmt.Sprintf("m/44'/607'/%d'", index)

	// Derive private key using SLIP-0010
	privateKey, err := deriveSLIP0010Ed25519(seed, []uint32{44, 607, index})
	if err != nil {
		return nil, fmt.Errorf("failed to derive key: %w", err)
	}

	// Create Ed25519 key pair
	edPrivKey := ed25519.NewKeyFromSeed(privateKey)

	// Create TON wallet from private key
	var w *wallet.Wallet

	switch g.version {
	case TONV3R2:
		w, err = wallet.FromPrivateKey(nil, edPrivKey, wallet.V3R2)
	case TONV4R2:
		w, err = wallet.FromPrivateKey(nil, edPrivKey, wallet.V4R2)
	case TONV5R1:
		config := wallet.ConfigV5R1Final{
			NetworkGlobalID: -239, // Mainnet
			Workchain:       0,
		}
		w, err = wallet.FromPrivateKey(nil, edPrivKey, config)
	default:
		return nil, fmt.Errorf("unsupported wallet version: %s", g.version)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to create wallet: %w", err)
	}

	addr := w.WalletAddress()
	pubKey := edPrivKey.Public().(ed25519.PublicKey)

	return &hdwallet.WalletInfo{
		Coin:       "TON",
		Network:    "ton",
		Address:    addr.String(),
		PrivateKey: hex.EncodeToString(privateKey),
		PublicKey:  hex.EncodeToString(pubKey),
		Path:       path,
		Version:    string(g.version) + " (bip39)",
	}, nil
}

// ============================================================================
// TON Native Generator (Tonkeeper compatible)
// ============================================================================

// TONNativeGenerator uses TON's native mnemonic system
// Compatible with: Tonkeeper, Tonhub, MyTonWallet, TON official wallets
type TONNativeGenerator struct {
	version TONWalletVersion
}

// NewTONNativeGenerator creates a generator that uses TON's native approach
func NewTONNativeGenerator(version TONWalletVersion) *TONNativeGenerator {
	return &TONNativeGenerator{
		version: version,
	}
}

// Network returns the network identifier
func (g *TONNativeGenerator) Network() string {
	return "ton"
}

// CoinType returns the BIP44 coin type
func (g *TONNativeGenerator) CoinType() uint32 {
	return 607
}

// Generate is not supported for TON native - use GenerateNew or GenerateFromTONMnemonic
func (g *TONNativeGenerator) Generate(seed []byte, index uint32) (*hdwallet.WalletInfo, error) {
	return nil, fmt.Errorf("TON native wallets require their own mnemonic. Use GenerateNew() or GenerateFromTONMnemonic()")
}

// GenerateNew creates a new TON wallet with a fresh native mnemonic (24 words)
func (g *TONNativeGenerator) GenerateNew() (*hdwallet.WalletInfo, string, error) {
	words := wallet.NewSeed()
	return g.generateFromWords(words)
}

// GenerateFromTONMnemonic creates a TON wallet from an existing TON mnemonic (24 words)
func (g *TONNativeGenerator) GenerateFromTONMnemonic(mnemonic string) (*hdwallet.WalletInfo, error) {
	words := strings.Fields(mnemonic)
	if len(words) != 24 {
		return nil, fmt.Errorf("TON native mnemonic must be 24 words, got %d", len(words))
	}

	info, _, err := g.generateFromWords(words)
	return info, err
}

// generateFromWords creates wallet from word slice
func (g *TONNativeGenerator) generateFromWords(words []string) (*hdwallet.WalletInfo, string, error) {
	var w *wallet.Wallet
	var err error

	switch g.version {
	case TONV3R2:
		w, err = wallet.FromSeedWithOptions(nil, words, wallet.V3R2)
	case TONV4R2:
		w, err = wallet.FromSeedWithOptions(nil, words, wallet.V4R2)
	case TONV5R1:
		config := wallet.ConfigV5R1Final{
			NetworkGlobalID: -239, // Mainnet
			Workchain:       0,
		}
		w, err = wallet.FromSeedWithOptions(nil, words, config)
	default:
		return nil, "", fmt.Errorf("unsupported wallet version: %s", g.version)
	}

	if err != nil {
		return nil, "", fmt.Errorf("failed to create wallet: %w", err)
	}

	addr := w.WalletAddress()
	mnemonic := strings.Join(words, " ")

	privKey := w.PrivateKey()

	return &hdwallet.WalletInfo{
		Coin:       "TON",
		Network:    "ton",
		Address:    addr.String(),
		PrivateKey: hex.EncodeToString(privKey.Seed()),
		PublicKey:  hex.EncodeToString(privKey.Public().(ed25519.PublicKey)),
		Path:       "ton-native",
		Version:    string(g.version),
	}, mnemonic, nil
}

// ============================================================================
// Helper functions
// ============================================================================

// deriveSLIP0010Ed25519 implements SLIP-0010 key derivation for Ed25519
func deriveSLIP0010Ed25519(seed []byte, path []uint32) ([]byte, error) {
	// Master key generation
	mac := hmac.New(sha512.New, []byte("ed25519 seed"))
	mac.Write(seed)
	I := mac.Sum(nil)

	key := I[:32]
	chainCode := I[32:]

	// Child key derivation (all hardened for Ed25519)
	for _, childIndex := range path {
		hardenedIndex := childIndex + 0x80000000

		data := make([]byte, 37)
		data[0] = 0x00
		copy(data[1:33], key)
		data[33] = byte(hardenedIndex >> 24)
		data[34] = byte(hardenedIndex >> 16)
		data[35] = byte(hardenedIndex >> 8)
		data[36] = byte(hardenedIndex)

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

// TON returns a TON v4r2 native generator (Tonkeeper compatible)
// Use this for: Tonkeeper, Tonhub, MyTonWallet
func TON() *TONNativeGenerator {
	return NewTONNativeGenerator(TONV4R2)
}

// TONV5 returns a TON v5r1 native generator
func TONV5() *TONNativeGenerator {
	return NewTONNativeGenerator(TONV5R1)
}

// TONWithVersion returns a TON native generator with specified version
func TONWithVersion(version TONWalletVersion) *TONNativeGenerator {
	return NewTONNativeGenerator(version)
}

// TONTrustWallet returns a TON generator compatible with Trust Wallet (BIP39)
// Use this for: Trust Wallet (Ledger uses another path)
func TONTrustWallet() *TONBip39Generator {
	return NewTONBip39Generator(TONV4R2)
}

// TONTrustWalletV5 returns a TON v5 generator compatible with Trust Wallet
func TONTrustWalletV5() *TONBip39Generator {
	return NewTONBip39Generator(TONV5R1)
}

// TONBip39 returns a TON generator using BIP39 mnemonic with SLIP-0010
// This is an alias for TONTrustWallet
func TONBip39(version TONWalletVersion) *TONBip39Generator {
	return NewTONBip39Generator(version)
}
