package networks

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"github.com/X-Vlad/go-bip32"
	"github.com/X-Vlad/go-hdwallet"
	"github.com/X-Vlad/go-hdwallet/encoding"
	"github.com/btcsuite/btcd/btcec/v2"
	"github.com/ethereum/go-ethereum/crypto"
)

// TronGenerator generates Tron wallets
type TronGenerator struct{}

// NewTronGenerator creates a new Tron generator
func NewTronGenerator() *TronGenerator {
	return &TronGenerator{}
}

// Network returns the network identifier
func (g *TronGenerator) Network() string {
	return "tron"
}

// CoinType returns the BIP44 coin type (195 for Tron)
func (g *TronGenerator) CoinType() uint32 {
	return 195
}

// Generate creates a Tron wallet at the specified index
func (g *TronGenerator) Generate(seed []byte, index uint32) (*hdwallet.WalletInfo, error) {
	// BIP44 path: m/44'/195'/0'/0/index
	path := fmt.Sprintf("m/44'/195'/0'/0/%d", index)

	// Create master key
	masterKey, err := bip32.NewMasterKey(seed)
	if err != nil {
		return nil, fmt.Errorf("failed to create master key: %w", err)
	}

	// Derive path
	key, err := g.deriveKey(masterKey, index)
	if err != nil {
		return nil, err
	}

	// Get private key
	privKey, _ := btcec.PrivKeyFromBytes(key.Key)

	// Get public key
	pubKey := privKey.PubKey()

	// Generate Tron address
	address, err := g.publicKeyToAddress(pubKey)
	if err != nil {
		return nil, err
	}

	return &hdwallet.WalletInfo{
		Coin:       "Tron",
		Network:    "tron",
		Address:    address,
		PrivateKey: hex.EncodeToString(privKey.Serialize()),
		PublicKey:  hex.EncodeToString(pubKey.SerializeCompressed()),
		Path:       path,
	}, nil
}

// deriveKey derives a key for Tron at the given index
func (g *TronGenerator) deriveKey(masterKey *bip32.Key, index uint32) (*bip32.Key, error) {
	// m/44'
	purpose, err := masterKey.NewChildKey(bip32.FirstHardenedChild + 44)
	if err != nil {
		return nil, fmt.Errorf("failed to derive purpose: %w", err)
	}

	// m/44'/195'
	coinType, err := purpose.NewChildKey(bip32.FirstHardenedChild + 195)
	if err != nil {
		return nil, fmt.Errorf("failed to derive coin type: %w", err)
	}

	// m/44'/195'/0'
	account, err := coinType.NewChildKey(bip32.FirstHardenedChild)
	if err != nil {
		return nil, fmt.Errorf("failed to derive account: %w", err)
	}

	// m/44'/195'/0'/0
	change, err := account.NewChildKey(0)
	if err != nil {
		return nil, fmt.Errorf("failed to derive change: %w", err)
	}

	// m/44'/195'/0'/0/index
	addressKey, err := change.NewChildKey(index)
	if err != nil {
		return nil, fmt.Errorf("failed to derive address: %w", err)
	}

	return addressKey, nil
}

// publicKeyToAddress converts a public key to a Tron address
func (g *TronGenerator) publicKeyToAddress(pubKey *btcec.PublicKey) (string, error) {
	// 1. Get uncompressed public key bytes (without 0x04 prefix)
	pubKeyBytes := pubKey.SerializeUncompressed()

	// 2. Keccak256 hash of the public key (skip first byte which is 0x04)
	hash := crypto.Keccak256(pubKeyBytes[1:])

	// 3. Take last 20 bytes (Ethereum-style address)
	ethAddress := hash[12:]

	// 4. Add Tron prefix (0x41 for mainnet)
	tronAddress := append([]byte{0x41}, ethAddress...)

	// 5. Calculate checksum (double SHA256)
	hash1 := sha256.Sum256(tronAddress)
	hash2 := sha256.Sum256(hash1[:])
	checksum := hash2[:4]

	// 6. Append checksum
	addressWithChecksum := append(tronAddress, checksum...)

	// 7. Base58 encode
	return encoding.Base58Encode(addressWithChecksum), nil
}

// Tron returns a Tron generator
func Tron() *TronGenerator {
	return NewTronGenerator()
}
