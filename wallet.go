// Package hdwallet provides hierarchical deterministic wallet generation
// for multiple cryptocurrency networks including Bitcoin, Ethereum, Solana, TON, and more.
package hdwallet

import (
	"errors"
	"fmt"
	"strings"

	"github.com/X-Vlad/go-bip39"
	"golang.org/x/text/unicode/norm"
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

// MnemonicGenerator is implemented by generators that need the mnemonic itself
// and not the BIP39 seed. HDWallet.Generate uses it when it is available.
// The password comes as typed, not normalized.
type MnemonicGenerator interface {
	Generator
	GenerateFromMnemonic(mnemonic, password string, index uint32) (*WalletInfo, error)
}

var (
	// ErrInvalidMnemonic is returned for a wrong word count, an unknown word or a bad checksum
	ErrInvalidMnemonic = errors.New("invalid mnemonic phrase")
	// ErrMnemonicWhitespace is returned when words are not separated by exactly one space
	ErrMnemonicWhitespace = errors.New("mnemonic phrase has extra whitespace: separate words with single spaces, with none at the start or end")
)

// HDWallet is the main wallet manager
type HDWallet struct {
	mnemonic string
	password string
	seed     []byte
}

// NewFromMnemonic creates a new HDWallet from an existing mnemonic phrase
func NewFromMnemonic(mnemonic string) (*HDWallet, error) {
	return NewFromMnemonicWithPassword(mnemonic, "")
}

// NewFromMnemonicWithPassword creates a new HDWallet with a passphrase.
// It is normalized to NFKD as BIP39 requires, so "й" typed as one or two code points opens the same wallet.
// Any passphrase is valid and opens its own wallet, a typo is not an error.
func NewFromMnemonicWithPassword(mnemonic, password string) (*HDWallet, error) {
	if err := validateMnemonic(mnemonic); err != nil {
		return nil, err
	}

	// go-bip39 hashes the strings as is
	seed := bip39.NewSeed(norm.NFKD.String(mnemonic), norm.NFKD.String(password))

	return &HDWallet{
		mnemonic: mnemonic,
		password: password,
		seed:     seed,
	}, nil
}

// validateMnemonic never puts the words themselves in the error, it may end up in logs
func validateMnemonic(mnemonic string) error {
	words := strings.Fields(mnemonic)
	switch len(words) {
	case 12, 15, 18, 21, 24:
	default:
		return fmt.Errorf("%w: got %d words, must be 12, 15, 18, 21, or 24", ErrInvalidMnemonic, len(words))
	}
	for i, word := range words {
		if _, ok := bip39.GetWordIndex(word); !ok {
			return fmt.Errorf("%w: word %d is not in the word list", ErrInvalidMnemonic, i+1)
		}
	}
	// the seed is hashed from the raw string, so extra whitespace would open another wallet
	if mnemonic != strings.Join(words, " ") {
		return ErrMnemonicWhitespace
	}
	if !bip39.IsMnemonicValid(mnemonic) {
		return fmt.Errorf("%w: checksum does not match, check the words and their order", ErrInvalidMnemonic)
	}
	return nil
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
	if index > MaxIndex {
		return nil, fmt.Errorf("index %d is out of range (max %d)", index, MaxIndex)
	}
	if mg, ok := gen.(MnemonicGenerator); ok {
		return mg.GenerateFromMnemonic(w.mnemonic, w.password, index)
	}
	return gen.Generate(w.seed, index)
}

// GenerateMultiple creates multiple wallets for a given generator
func (w *HDWallet) GenerateMultiple(gen Generator, count uint32) ([]*WalletInfo, error) {
	wallets := make([]*WalletInfo, count)
	for i := uint32(0); i < count; i++ {
		wallet, err := w.Generate(gen, i)
		if err != nil {
			return nil, fmt.Errorf("failed to generate wallet at index %d: %w", i, err)
		}
		wallets[i] = wallet
	}
	return wallets, nil
}
