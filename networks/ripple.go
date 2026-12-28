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

// RippleGenerator generates Ripple (XRP) wallets
// Path: m/44'/144'/0'/0/index
type RippleGenerator struct{}

// NewRippleGenerator creates a new Ripple generator
func NewRippleGenerator() *RippleGenerator {
	return &RippleGenerator{}
}

// Network returns the network identifier
func (g *RippleGenerator) Network() string {
	return "xrp"
}

// CoinType returns the BIP44 coin type (144 for XRP)
func (g *RippleGenerator) CoinType() uint32 {
	return 144
}

// Generate creates a Ripple wallet at the specified index
func (g *RippleGenerator) Generate(seed []byte, index uint32) (*hdwallet.WalletInfo, error) {
	path := fmt.Sprintf("m/44'/144'/0'/0/%d", index)

	masterKey, err := hdkeychain.NewMaster(seed, &chaincfg.MainNetParams)
	if err != nil {
		return nil, fmt.Errorf("failed to create master key: %w", err)
	}

	// Derive m/44'/144'/0'/0/index
	purpose, err := masterKey.Derive(hdkeychain.HardenedKeyStart + 44)
	if err != nil {
		return nil, fmt.Errorf("failed to derive purpose: %w", err)
	}

	coinType, err := purpose.Derive(hdkeychain.HardenedKeyStart + 144)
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

	// XRP address: RIPEMD160(SHA256(pubkey)) with XRP Base58Check encoding
	pubKeyHash := btcaddr.Hash160(pubKey.SerializeCompressed())
	address := rippleBase58CheckEncode(0x00, pubKeyHash)

	return &hdwallet.WalletInfo{
		Coin:       "Ripple",
		Network:    "xrp",
		Address:    address,
		PrivateKey: hex.EncodeToString(privKey.Serialize()),
		PublicKey:  hex.EncodeToString(pubKey.SerializeCompressed()),
		Path:       path,
	}, nil
}

// Ripple uses a different Base58 alphabet than Bitcoin
const rippleAlphabet = "rpshnaf39wBUDNEGHJKLM4PQRST7VWXYZ2bcdeCg65jkm8oFqi1tuvAxyz"

// rippleBase58CheckEncode encodes with Ripple's Base58Check (different alphabet)
func rippleBase58CheckEncode(version byte, payload []byte) string {
	data := make([]byte, 1+len(payload))
	data[0] = version
	copy(data[1:], payload)

	hash1 := sha256.Sum256(data)
	hash2 := sha256.Sum256(hash1[:])
	checksum := hash2[:4]

	data = append(data, checksum...)

	// Encode using standard Base58 then translate to Ripple alphabet
	encoded := encoding.Base58Encode(data)

	// Bitcoin alphabet -> Ripple alphabet mapping
	btcAlphabet := "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"
	result := make([]byte, len(encoded))
	for i, c := range encoded {
		for j, bc := range btcAlphabet {
			if c == bc {
				result[i] = rippleAlphabet[j]
				break
			}
		}
	}

	return string(result)
}

// Ripple returns a Ripple (XRP) generator
func Ripple() *RippleGenerator {
	return NewRippleGenerator()
}

// XRP is an alias for Ripple
func XRP() *RippleGenerator {
	return NewRippleGenerator()
}
