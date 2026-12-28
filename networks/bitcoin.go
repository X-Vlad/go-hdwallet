// Package networks provides wallet generators for different cryptocurrency networks
package networks

import (
	"encoding/hex"
	"fmt"

	"github.com/btcsuite/btcd/btcec/v2/schnorr"
	btcaddr "github.com/btcsuite/btcd/address/v2"
	"github.com/btcsuite/btcd/btcutil/v2"
	"github.com/btcsuite/btcd/btcutil/v2/hdkeychain"
	"github.com/btcsuite/btcd/chaincfg/v2"
	"github.com/btcsuite/btcd/txscript/v2"
	"github.com/X-Vlad/go-hdwallet"
)

// BitcoinParams holds network-specific parameters
type BitcoinParams struct {
	Name            string
	Network         string
	Params          *chaincfg.Params
	HDCoinType      uint32
	SegwitSupported bool
}

// Predefined network parameters
var (
	// Bitcoin mainnet
	BitcoinMainnet = BitcoinParams{
		Name:            "Bitcoin",
		Network:         "btc",
		Params:          &chaincfg.MainNetParams,
		HDCoinType:      0,
		SegwitSupported: true,
	}

	// Bitcoin testnet
	BitcoinTestnet = BitcoinParams{
		Name:            "Bitcoin Testnet",
		Network:         "btc-testnet",
		Params:          &chaincfg.TestNet3Params,
		HDCoinType:      1,
		SegwitSupported: true,
	}

	// Litecoin mainnet
	LitecoinMainnet = BitcoinParams{
		Name:       "Litecoin",
		Network:    "ltc",
		HDCoinType: 2,
		Params: &chaincfg.Params{
			Name:                    "litecoin-mainnet",
			Net:                     0xdbb6c0fb,
			PubKeyHashAddrID:        0x30, // L addresses
			ScriptHashAddrID:        0x32, // M addresses
			PrivateKeyID:            0xb0,
			WitnessPubKeyHashAddrID: 0x06,
			WitnessScriptHashAddrID: 0x0a,
			Bech32HRPSegwit:         "ltc",
			HDPrivateKeyID:          [4]byte{0x04, 0x88, 0xad, 0xe4},
			HDPublicKeyID:           [4]byte{0x04, 0x88, 0xb2, 0x1e},
		},
		SegwitSupported: true,
	}

	// Dogecoin mainnet
	DogecoinMainnet = BitcoinParams{
		Name:       "Dogecoin",
		Network:    "doge",
		HDCoinType: 3,
		Params: &chaincfg.Params{
			Name:             "dogecoin-mainnet",
			Net:              0xc0c0c0c0,
			PubKeyHashAddrID: 0x1e, // D addresses
			ScriptHashAddrID: 0x16,
			PrivateKeyID:     0x9e,
			HDPrivateKeyID:   [4]byte{0x02, 0xfa, 0xc3, 0x98},
			HDPublicKeyID:    [4]byte{0x02, 0xfa, 0xca, 0xfd},
		},
		SegwitSupported: false,
	}
)

// BitcoinGenerator generates Bitcoin-like wallets
type BitcoinGenerator struct {
	params      BitcoinParams
	addressType hdwallet.AddressType
}

// NewBitcoinGenerator creates a new Bitcoin generator
func NewBitcoinGenerator(params BitcoinParams, addrType hdwallet.AddressType) *BitcoinGenerator {
	return &BitcoinGenerator{
		params:      params,
		addressType: addrType,
	}
}

// Network returns the network identifier
func (g *BitcoinGenerator) Network() string {
	return g.params.Network
}

// CoinType returns the BIP44 coin type
func (g *BitcoinGenerator) CoinType() uint32 {
	return g.params.HDCoinType
}

// Generate creates a wallet at the specified index
func (g *BitcoinGenerator) Generate(seed []byte, index uint32) (*hdwallet.WalletInfo, error) {
	switch g.addressType {
	case hdwallet.SegWit:
		if !g.params.SegwitSupported {
			return nil, fmt.Errorf("SegWit not supported for %s", g.params.Name)
		}
		return g.generateSegWit(seed, index)
	case hdwallet.SegWitCompat:
		if !g.params.SegwitSupported {
			return nil, fmt.Errorf("SegWit not supported for %s", g.params.Name)
		}
		return g.generateSegWitCompat(seed, index)
	case hdwallet.Taproot:
		if !g.params.SegwitSupported {
			return nil, fmt.Errorf("taproot not supported for %s", g.params.Name)
		}
		return g.generateTaproot(seed, index)
	default:
		return g.generateLegacy(seed, index)
	}
}

// generateLegacy generates a BIP44 P2PKH legacy address
func (g *BitcoinGenerator) generateLegacy(seed []byte, index uint32) (*hdwallet.WalletInfo, error) {
	// BIP44 path: m/44'/coin'/0'/0/index
	path := fmt.Sprintf("m/44'/%d'/0'/0/%d", g.params.HDCoinType, index)

	key, err := g.deriveKey(seed, 44, index)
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

	// Generate P2PKH address
	pubKeyHash := btcaddr.Hash160(pubKey.SerializeCompressed())
	address, err := btcaddr.NewAddressPubKeyHash(pubKeyHash, g.params.Params)
	if err != nil {
		return nil, fmt.Errorf("failed to create address: %w", err)
	}

	// WIF
	wif, err := btcutil.NewWIF(privKey, g.params.Params, true)
	if err != nil {
		return nil, fmt.Errorf("failed to create WIF: %w", err)
	}

	return &hdwallet.WalletInfo{
		Coin:       g.params.Name,
		Network:    g.params.Network,
		Address:    address.EncodeAddress(),
		PrivateKey: hex.EncodeToString(privKey.Serialize()),
		PublicKey:  hex.EncodeToString(pubKey.SerializeCompressed()),
		WIF:        wif.String(),
		Path:       path,
	}, nil
}

// generateSegWit generates a BIP84 P2WPKH native SegWit address
func (g *BitcoinGenerator) generateSegWit(seed []byte, index uint32) (*hdwallet.WalletInfo, error) {
	// BIP84 path: m/84'/coin'/0'/0/index
	path := fmt.Sprintf("m/84'/%d'/0'/0/%d", g.params.HDCoinType, index)

	key, err := g.deriveKey(seed, 84, index)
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

	// Generate P2WPKH address
	witnessProg := btcaddr.Hash160(pubKey.SerializeCompressed())
	address, err := btcaddr.NewAddressWitnessPubKeyHash(witnessProg, g.params.Params)
	if err != nil {
		return nil, fmt.Errorf("failed to create address: %w", err)
	}

	// WIF
	wif, err := btcutil.NewWIF(privKey, g.params.Params, true)
	if err != nil {
		return nil, fmt.Errorf("failed to create WIF: %w", err)
	}

	return &hdwallet.WalletInfo{
		Coin:       g.params.Name,
		Network:    g.params.Network,
		Address:    address.EncodeAddress(),
		PrivateKey: hex.EncodeToString(privKey.Serialize()),
		PublicKey:  hex.EncodeToString(pubKey.SerializeCompressed()),
		WIF:        wif.String(),
		Path:       path,
	}, nil
}

// generateSegWitCompat generates a BIP49 P2SH-P2WPKH wrapped SegWit address
func (g *BitcoinGenerator) generateSegWitCompat(seed []byte, index uint32) (*hdwallet.WalletInfo, error) {
	// BIP49 path: m/49'/coin'/0'/0/index
	path := fmt.Sprintf("m/49'/%d'/0'/0/%d", g.params.HDCoinType, index)

	key, err := g.deriveKey(seed, 49, index)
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

	// Generate P2SH-P2WPKH address
	// First create witness program
	witnessProg := btcaddr.Hash160(pubKey.SerializeCompressed())
	
	// Create witness script: OP_0 <20-byte-key-hash>
	witnessScript := make([]byte, 22)
	witnessScript[0] = 0x00 // OP_0
	witnessScript[1] = 0x14 // Push 20 bytes
	copy(witnessScript[2:], witnessProg)
	
	// Hash the witness script for P2SH
	scriptHash := btcaddr.Hash160(witnessScript)
	address, err := btcaddr.NewAddressScriptHashFromHash(scriptHash, g.params.Params)
	if err != nil {
		return nil, fmt.Errorf("failed to create address: %w", err)
	}

	// WIF
	wif, err := btcutil.NewWIF(privKey, g.params.Params, true)
	if err != nil {
		return nil, fmt.Errorf("failed to create WIF: %w", err)
	}

	return &hdwallet.WalletInfo{
		Coin:       g.params.Name,
		Network:    g.params.Network,
		Address:    address.EncodeAddress(),
		PrivateKey: hex.EncodeToString(privKey.Serialize()),
		PublicKey:  hex.EncodeToString(pubKey.SerializeCompressed()),
		WIF:        wif.String(),
		Path:       path,
	}, nil
}

// generateTaproot generates a BIP86 P2TR taproot address
func (g *BitcoinGenerator) generateTaproot(seed []byte, index uint32) (*hdwallet.WalletInfo, error) {
	// BIP86 path: m/86'/coin'/0'/0/index
	path := fmt.Sprintf("m/86'/%d'/0'/0/%d", g.params.HDCoinType, index)

	key, err := g.deriveKey(seed, 86, index)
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

	// Generate Taproot address (P2TR) using tweaked public key
	taprootKey := txscript.ComputeTaprootKeyNoScript(pubKey)
	address, err := btcaddr.NewAddressTaproot(schnorr.SerializePubKey(taprootKey), g.params.Params)
	if err != nil {
		return nil, fmt.Errorf("failed to create taproot address: %w", err)
	}

	// WIF
	wif, err := btcutil.NewWIF(privKey, g.params.Params, true)
	if err != nil {
		return nil, fmt.Errorf("failed to create WIF: %w", err)
	}

	return &hdwallet.WalletInfo{
		Coin:       g.params.Name,
		Network:    g.params.Network,
		Address:    address.EncodeAddress(),
		PrivateKey: hex.EncodeToString(privKey.Serialize()),
		PublicKey:  hex.EncodeToString(pubKey.SerializeCompressed()),
		WIF:        wif.String(),
		Path:       path,
		Version:    "taproot",
	}, nil
}

// deriveKey derives a key at the given path
func (g *BitcoinGenerator) deriveKey(seed []byte, purpose, index uint32) (*hdkeychain.ExtendedKey, error) {
	masterKey, err := hdkeychain.NewMaster(seed, g.params.Params)
	if err != nil {
		return nil, fmt.Errorf("failed to create master key: %w", err)
	}

	// m/purpose'
	purposeKey, err := masterKey.Derive(hdkeychain.HardenedKeyStart + purpose)
	if err != nil {
		return nil, fmt.Errorf("failed to derive purpose: %w", err)
	}

	// m/purpose'/coin'
	coinKey, err := purposeKey.Derive(hdkeychain.HardenedKeyStart + g.params.HDCoinType)
	if err != nil {
		return nil, fmt.Errorf("failed to derive coin type: %w", err)
	}

	// m/purpose'/coin'/0'
	accountKey, err := coinKey.Derive(hdkeychain.HardenedKeyStart + 0)
	if err != nil {
		return nil, fmt.Errorf("failed to derive account: %w", err)
	}

	// m/purpose'/coin'/0'/0
	changeKey, err := accountKey.Derive(0)
	if err != nil {
		return nil, fmt.Errorf("failed to derive change: %w", err)
	}

	// m/purpose'/coin'/0'/0/index
	addressKey, err := changeKey.Derive(index)
	if err != nil {
		return nil, fmt.Errorf("failed to derive address: %w", err)
	}

	return addressKey, nil
}

// Convenience functions for common use cases

// Bitcoin returns a Bitcoin SegWit generator
func Bitcoin() *BitcoinGenerator {
	return NewBitcoinGenerator(BitcoinMainnet, hdwallet.SegWit)
}

// BitcoinLegacy returns a Bitcoin Legacy generator
func BitcoinLegacy() *BitcoinGenerator {
	return NewBitcoinGenerator(BitcoinMainnet, hdwallet.Legacy)
}

// Litecoin returns a Litecoin SegWit generator
func Litecoin() *BitcoinGenerator {
	return NewBitcoinGenerator(LitecoinMainnet, hdwallet.SegWit)
}

// LitecoinLegacy returns a Litecoin Legacy generator
func LitecoinLegacy() *BitcoinGenerator {
	return NewBitcoinGenerator(LitecoinMainnet, hdwallet.Legacy)
}

// BitcoinSegWitCompat returns a Bitcoin SegWit-compatible (P2SH-P2WPKH) generator
func BitcoinSegWitCompat() *BitcoinGenerator {
	return NewBitcoinGenerator(BitcoinMainnet, hdwallet.SegWitCompat)
}

// BitcoinTaproot returns a Bitcoin Taproot (P2TR) generator
func BitcoinTaproot() *BitcoinGenerator {
	return NewBitcoinGenerator(BitcoinMainnet, hdwallet.Taproot)
}

// LitecoinSegWitCompat returns a Litecoin SegWit-compatible (P2SH-P2WPKH) generator
func LitecoinSegWitCompat() *BitcoinGenerator {
	return NewBitcoinGenerator(LitecoinMainnet, hdwallet.SegWitCompat)
}

// Dogecoin returns a Dogecoin generator (legacy only)
func Dogecoin() *BitcoinGenerator {
	return NewBitcoinGenerator(DogecoinMainnet, hdwallet.Legacy)
}
