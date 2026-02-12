// Package hdwallet provides hierarchical deterministic wallet generation
// for multiple cryptocurrency networks including Bitcoin, Ethereum, Solana, TON, and more.
package hdwallet

import (
	"fmt"

	"github.com/X-Vlad/go-bip39"
)

// AddressType defines the type of address to generate
type AddressType int

const (
	// Legacy - BIP44 P2PKH addresses (1... for BTC)
	Legacy AddressType = iota
	// SegWit - BIP84 P2WPKH native segwit addresses (bc1q... for BTC)
	SegWit
	// SegWitCompat - BIP49 P2SH-P2WPKH wrapped segwit addresses (3... for BTC)
	SegWitCompat
	// Taproot - BIP86 P2TR taproot addresses (bc1p... for BTC)
	Taproot
)

// WalletInfo contains all information about a generated wallet
type WalletInfo struct {
	Coin       string `json:"coin"`
	Network    string `json:"network"`
	Address    string `json:"address"`
	PrivateKey string `json:"private_key"`
	PublicKey  string `json:"public_key"`
	WIF        string `json:"wif,omitempty"`
	Path       string `json:"derivation_path"`
	Version    string `json:"version,omitempty"`
}

// Generator is the interface that all network generators must implement
type Generator interface {
	// Generate creates a wallet at the specified index
	Generate(seed []byte, index uint32) (*WalletInfo, error)
	// Network returns the network identifier (e.g., "btc", "eth")
	Network() string
	// CoinType returns the BIP44 coin type number
	CoinType() uint32
}

// HDWallet is the main wallet manager
type HDWallet struct {
	mnemonic string
	seed     []byte
}

// NewFromMnemonic creates a new HDWallet from an existing mnemonic phrase
func NewFromMnemonic(mnemonic string) (*HDWallet, error) {
	return NewFromMnemonicWithPassword(mnemonic, "")
}

// NewFromMnemonicWithPassword creates a new HDWallet with a passphrase
func NewFromMnemonicWithPassword(mnemonic, password string) (*HDWallet, error) {
	if !bip39.IsMnemonicValid(mnemonic) {
		return nil, fmt.Errorf("invalid mnemonic phrase")
	}

	seed := bip39.NewSeed(mnemonic, password)

	return &HDWallet{
		mnemonic: mnemonic,
		seed:     seed,
	}, nil
}

// NewRandom generates a new random HDWallet with the specified word count
// wordCount should be 12, 15, 18, 21, or 24
func NewRandom(wordCount int) (*HDWallet, error) {
	var bitSize int
	switch wordCount {
	case 12:
		bitSize = 128
	case 15:
		bitSize = 160
	case 18:
		bitSize = 192
	case 21:
		bitSize = 224
	case 24:
		bitSize = 256
	default:
		return nil, fmt.Errorf("invalid word count: %d (must be 12, 15, 18, 21, or 24)", wordCount)
	}

	entropy, err := bip39.NewEntropy(bitSize)
	if err != nil {
		return nil, fmt.Errorf("failed to generate entropy: %w", err)
	}

	mnemonic, err := bip39.NewMnemonic(entropy)
	if err != nil {
		return nil, fmt.Errorf("failed to generate mnemonic: %w", err)
	}

	return NewFromMnemonic(mnemonic)
}

// Mnemonic returns the mnemonic phrase
func (w *HDWallet) Mnemonic() string {
	return w.mnemonic
}

// Seed returns the seed bytes
func (w *HDWallet) Seed() []byte {
	return w.seed
}

// Generate creates a wallet using the provided generator
func (w *HDWallet) Generate(gen Generator, index uint32) (*WalletInfo, error) {
	return gen.Generate(w.seed, index)
}

// GenerateMultiple creates multiple wallets for a given generator
func (w *HDWallet) GenerateMultiple(gen Generator, count uint32) ([]*WalletInfo, error) {
	wallets := make([]*WalletInfo, count)
	for i := uint32(0); i < count; i++ {
		wallet, err := gen.Generate(w.seed, i)
		if err != nil {
			return nil, fmt.Errorf("failed to generate wallet at index %d: %w", i, err)
		}
		wallets[i] = wallet
	}
	return wallets, nil
}
