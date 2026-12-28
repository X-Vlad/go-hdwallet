package networks

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	btcaddr "github.com/btcsuite/btcd/address/v2"
	"github.com/btcsuite/btcd/btcutil/v2/hdkeychain"
	"github.com/btcsuite/btcd/chaincfg/v2"
	"github.com/X-Vlad/go-hdwallet"
	"github.com/X-Vlad/go-hdwallet/encoding"
)

// ZcashGenerator generates Zcash (ZEC) transparent wallets
// Path: m/44'/133'/0'/0/index
type ZcashGenerator struct{}

// NewZcashGenerator creates a new Zcash generator
func NewZcashGenerator() *ZcashGenerator {
	return &ZcashGenerator{}
}

// Network returns the network identifier
func (g *ZcashGenerator) Network() string {
	return "zec"
}

// CoinType returns the BIP44 coin type (133 for ZEC)
func (g *ZcashGenerator) CoinType() uint32 {
	return 133
}

// Generate creates a Zcash transparent wallet at the specified index
func (g *ZcashGenerator) Generate(seed []byte, index uint32) (*hdwallet.WalletInfo, error) {
	path := fmt.Sprintf("m/44'/133'/0'/0/%d", index)

	masterKey, err := hdkeychain.NewMaster(seed, &chaincfg.MainNetParams)
	if err != nil {
		return nil, fmt.Errorf("failed to create master key: %w", err)
	}

	// Derive m/44'/133'/0'/0/index
	purpose, err := masterKey.Derive(hdkeychain.HardenedKeyStart + 44)
	if err != nil {
		return nil, fmt.Errorf("failed to derive purpose: %w", err)
	}

	coinType, err := purpose.Derive(hdkeychain.HardenedKeyStart + 133)
	if err != nil {
		return nil, fmt.Errorf("failed to derive coin type: %w", err)
	}

	account, err := coinType.Derive(hdkeychain.HardenedKeyStart + 0)
	if err != nil {
		return nil, fmt.Errorf("failed to derive account: %w", err)
	}

	change, err := account.Derive(0)
	if err != nil {
		return nil, fmt.Errorf("failed to derive change: %w", err)
	}

	addressKey, err := change.Derive(index)
	if err != nil {
		return nil, fmt.Errorf("failed to derive address: %w", err)
	}

	privKey, err := addressKey.ECPrivKey()
	if err != nil {
		return nil, fmt.Errorf("failed to get private key: %w", err)
	}

	pubKey, err := addressKey.ECPubKey()
	if err != nil {
		return nil, fmt.Errorf("failed to get public key: %w", err)
	}

	// Zcash transparent address: 2-byte version prefix (0x1CB8) + RIPEMD160(SHA256(pubkey))
	pubKeyHash := btcaddr.Hash160(pubKey.SerializeCompressed())
	address := zcashBase58CheckEncode([]byte{0x1C, 0xB8}, pubKeyHash)

	return &hdwallet.WalletInfo{
		Coin:       "Zcash",
		Network:    "zec",
		Address:    address,
		PrivateKey: hex.EncodeToString(privKey.Serialize()),
		PublicKey:  hex.EncodeToString(pubKey.SerializeCompressed()),
		Path:       path,
		Version:    "transparent",
	}, nil
}

// zcashBase58CheckEncode encodes with Zcash's 2-byte version prefix
func zcashBase58CheckEncode(version []byte, payload []byte) string {
	data := make([]byte, len(version)+len(payload))
	copy(data, version)
	copy(data[len(version):], payload)

	hash1 := sha256.Sum256(data)
	hash2 := sha256.Sum256(hash1[:])
	checksum := hash2[:4]

	data = append(data, checksum...)
	return encoding.Base58Encode(data)
}

// Zcash returns a Zcash transparent address generator
func Zcash() *ZcashGenerator {
	return NewZcashGenerator()
}

// ZEC is an alias for Zcash
func ZEC() *ZcashGenerator {
	return NewZcashGenerator()
}
