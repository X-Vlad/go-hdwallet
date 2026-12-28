package networks

import (
	"crypto/ed25519"
	"encoding/hex"
	"fmt"

	"github.com/X-Vlad/go-hdwallet"
	"github.com/X-Vlad/go-hdwallet/encoding"
)

// SS58 network prefixes
const (
	PolkadotSS58Prefix byte = 0  // Polkadot mainnet
	KusamaSS58Prefix   byte = 2  // Kusama
	SubstrateSS58Prefix byte = 42 // Generic Substrate
)

// PolkadotGenerator generates Polkadot (DOT) wallets
// Path: m/44'/354'/index'/0'/0' (SLIP-0010 Ed25519, all hardened)
type PolkadotGenerator struct {
	ss58Prefix byte
	name       string
	network    string
	coinType   uint32
}

// NewPolkadotGenerator creates a new Polkadot generator
func NewPolkadotGenerator() *PolkadotGenerator {
	return &PolkadotGenerator{
		ss58Prefix: PolkadotSS58Prefix,
		name:       "Polkadot",
		network:    "dot",
		coinType:   354,
	}
}

// NewKusamaGenerator creates a new Kusama generator
func NewKusamaGenerator() *PolkadotGenerator {
	return &PolkadotGenerator{
		ss58Prefix: KusamaSS58Prefix,
		name:       "Kusama",
		network:    "ksm",
		coinType:   434,
	}
}

// Network returns the network identifier
func (g *PolkadotGenerator) Network() string {
	return g.network
}

// CoinType returns the BIP44 coin type (354 for DOT)
func (g *PolkadotGenerator) CoinType() uint32 {
	return g.coinType
}

// Generate creates a Polkadot wallet at the specified index
// Path: m/44'/354'/index'/0'/0' (all hardened for Ed25519)
func (g *PolkadotGenerator) Generate(seed []byte, index uint32) (*hdwallet.WalletInfo, error) {
	path := fmt.Sprintf("m/44'/%d'/%d'/0'/0'", g.coinType, index)

	// Derive private key using SLIP-0010 for Ed25519
	privateKey, err := deriveSLIP0010Ed25519(seed, []uint32{44, g.coinType, index, 0, 0})
	if err != nil {
		return nil, fmt.Errorf("failed to derive key: %w", err)
	}

	edPrivKey := ed25519.NewKeyFromSeed(privateKey)
	edPubKey := edPrivKey.Public().(ed25519.PublicKey)

	// Encode address using SS58
	address, err := encoding.SS58Encode(edPubKey, g.ss58Prefix)
	if err != nil {
		return nil, fmt.Errorf("failed to encode SS58 address: %w", err)
	}

	return &hdwallet.WalletInfo{
		Coin:       g.name,
		Network:    g.network,
		Address:    address,
		PrivateKey: hex.EncodeToString(privateKey),
		PublicKey:  hex.EncodeToString(edPubKey),
		Path:       path,
	}, nil
}

// Polkadot returns an ed25519 Polkadot (DOT) generator, compatible with Trust Wallet.
// For polkadot.js and SubWallet accounts use PolkadotNative.
func Polkadot() *PolkadotGenerator {
	return NewPolkadotGenerator()
}

// PolkadotTrustWallet is an alias for Polkadot
func PolkadotTrustWallet() *PolkadotGenerator {
	return NewPolkadotGenerator()
}

// DOT is an alias for Polkadot
func DOT() *PolkadotGenerator {
	return NewPolkadotGenerator()
}

// Kusama returns an ed25519 Kusama (KSM) generator, compatible with Trust Wallet
func Kusama() *PolkadotGenerator {
	return NewKusamaGenerator()
}
