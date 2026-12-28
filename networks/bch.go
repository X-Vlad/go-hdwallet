package networks

import (
	"encoding/hex"
	"fmt"

	btcaddr "github.com/btcsuite/btcd/address/v2"
	"github.com/btcsuite/btcd/btcutil/v2"
	"github.com/btcsuite/btcd/btcutil/v2/hdkeychain"
	"github.com/btcsuite/btcd/chaincfg/v2"
	"github.com/X-Vlad/go-hdwallet"
	"github.com/X-Vlad/go-hdwallet/encoding"
)

// BitcoinCashParams holds BCH-specific parameters
var BitcoinCashParams = &chaincfg.Params{
	Name:             "bitcoincash-mainnet",
	Net:              0xe8f3e1e3,
	PubKeyHashAddrID: 0x00,
	ScriptHashAddrID: 0x05,
	PrivateKeyID:     0x80,
	HDPrivateKeyID:   [4]byte{0x04, 0x88, 0xad, 0xe4},
	HDPublicKeyID:    [4]byte{0x04, 0x88, 0xb2, 0x1e},
}

// BitcoinCashGenerator generates Bitcoin Cash wallets with CashAddr format
type BitcoinCashGenerator struct {
	prefix string // "bitcoincash" for mainnet, "bchtest" for testnet
}

// NewBitcoinCashGenerator creates a new BCH generator
func NewBitcoinCashGenerator() *BitcoinCashGenerator {
	return &BitcoinCashGenerator{
		prefix: "bitcoincash",
	}
}

// Network returns the network identifier
func (g *BitcoinCashGenerator) Network() string {
	return "bch"
}

// CoinType returns the BIP44 coin type (145 for BCH)
func (g *BitcoinCashGenerator) CoinType() uint32 {
	return 145
}

// Generate creates a BCH wallet at the specified index
func (g *BitcoinCashGenerator) Generate(seed []byte, index uint32) (*hdwallet.WalletInfo, error) {
	// BIP44 path: m/44'/145'/0'/0/index
	path := fmt.Sprintf("m/44'/145'/0'/0/%d", index)

	// Create master key
	masterKey, err := hdkeychain.NewMaster(seed, BitcoinCashParams)
	if err != nil {
		return nil, fmt.Errorf("failed to create master key: %w", err)
	}

	// Derive path
	key, err := g.deriveKey(masterKey, index)
	if err != nil {
		return nil, err
	}

	privKey, err := key.ECPrivKey()
	if err != nil {
		return nil, fmt.Errorf("failed to get private key: %w", err)
	}

	pubKey, err := key.ECPubKey()
	if err != nil {
		return nil, fmt.Errorf("failed to get public key: %w", err)
	}

	// Generate public key hash
	pubKeyHash := btcaddr.Hash160(pubKey.SerializeCompressed())

	// Generate CashAddr format address
	cashAddr, err := encoding.EncodeCashAddr(g.prefix, encoding.CashAddrTypeP2PKH, pubKeyHash)
	if err != nil {
		return nil, fmt.Errorf("failed to encode CashAddr: %w", err)
	}

	// Also generate legacy address for reference
	legacyAddr, err := btcaddr.NewAddressPubKeyHash(pubKeyHash, BitcoinCashParams)
	if err != nil {
		return nil, fmt.Errorf("failed to create legacy address: %w", err)
	}

	// WIF
	wif, err := btcutil.NewWIF(privKey, BitcoinCashParams, true)
	if err != nil {
		return nil, fmt.Errorf("failed to create WIF: %w", err)
	}

	return &hdwallet.WalletInfo{
		Coin:       "Bitcoin Cash",
		Network:    "bch",
		Address:    cashAddr,
		PrivateKey: hex.EncodeToString(privKey.Serialize()),
		PublicKey:  hex.EncodeToString(pubKey.SerializeCompressed()),
		WIF:        wif.String(),
		Path:       path,
		Version:    fmt.Sprintf("legacy:%s", legacyAddr.EncodeAddress()),
	}, nil
}

// deriveKey derives a key for BCH at the given index
func (g *BitcoinCashGenerator) deriveKey(masterKey *hdkeychain.ExtendedKey, index uint32) (*hdkeychain.ExtendedKey, error) {
	// m/44'
	purpose, err := masterKey.Derive(hdkeychain.HardenedKeyStart + 44)
	if err != nil {
		return nil, fmt.Errorf("failed to derive purpose: %w", err)
	}

	// m/44'/145'
	coinType, err := purpose.Derive(hdkeychain.HardenedKeyStart + 145)
	if err != nil {
		return nil, fmt.Errorf("failed to derive coin type: %w", err)
	}

	// m/44'/145'/0'
	account, err := coinType.Derive(hdkeychain.HardenedKeyStart + 0)
	if err != nil {
		return nil, fmt.Errorf("failed to derive account: %w", err)
	}

	// m/44'/145'/0'/0
	change, err := account.Derive(0)
	if err != nil {
		return nil, fmt.Errorf("failed to derive change: %w", err)
	}

	// m/44'/145'/0'/0/index
	addressKey, err := change.Derive(index)
	if err != nil {
		return nil, fmt.Errorf("failed to derive address: %w", err)
	}

	return addressKey, nil
}

// BitcoinCash returns a Bitcoin Cash generator
func BitcoinCash() *BitcoinCashGenerator {
	return NewBitcoinCashGenerator()
}
