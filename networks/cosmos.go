package networks

import (
	"encoding/hex"
	"fmt"

	"github.com/X-Vlad/go-hdwallet"
	"github.com/X-Vlad/go-hdwallet/encoding"
	btcaddr "github.com/btcsuite/btcd/address/v2"
	"github.com/btcsuite/btcd/btcutil/v2/hdkeychain"
	"github.com/btcsuite/btcd/chaincfg/v2"
)

// CosmosHRP is the bech32 prefix of Cosmos Hub account addresses
const CosmosHRP = "cosmos"

// CosmosGenerator generates Cosmos Hub (ATOM) wallets
// Path: m/44'/118'/0'/0/index
type CosmosGenerator struct{}

// NewCosmosGenerator creates a new Cosmos Hub generator
func NewCosmosGenerator() *CosmosGenerator {
	return &CosmosGenerator{}
}

// Network returns the network identifier
func (g *CosmosGenerator) Network() string {
	return "atom"
}

// CoinType returns the BIP44 coin type (118 for ATOM)
func (g *CosmosGenerator) CoinType() uint32 {
	return 118
}

// Generate creates a Cosmos Hub wallet at the specified index
// Path: m/44'/118'/0'/0/index (Keplr, Cosmostation, Trust Wallet, Ledger compatible)
func (g *CosmosGenerator) Generate(seed []byte, index uint32) (*hdwallet.WalletInfo, error) {
	return deriveCosmos(seed, []hdwallet.PathComponent{
		{Index: 44, Hardened: true},
		{Index: 118, Hardened: true},
		{Index: 0, Hardened: true},
		{Index: 0},
		{Index: index},
	})
}

func deriveCosmos(seed []byte, components []hdwallet.PathComponent) (*hdwallet.WalletInfo, error) {
	key, err := hdkeychain.NewMaster(seed, &chaincfg.MainNetParams)
	if err != nil {
		return nil, fmt.Errorf("failed to create master key: %w", err)
	}

	for _, comp := range components {
		key, err = key.Derive(comp.Value())
		if err != nil {
			return nil, fmt.Errorf("failed to derive key: %w", err)
		}
	}

	privKey, err := key.ECPrivKey()
	if err != nil {
		return nil, fmt.Errorf("failed to get private key: %w", err)
	}
	pubKey := privKey.PubKey().SerializeCompressed()

	// Cosmos address: bech32(hrp, RIPEMD160(SHA256(compressed pubkey)))
	data, err := encoding.ConvertBits(btcaddr.Hash160(pubKey), 8, 5, true)
	if err != nil {
		return nil, fmt.Errorf("failed to convert bits: %w", err)
	}
	address, err := encoding.Bech32Encode(CosmosHRP, data)
	if err != nil {
		return nil, fmt.Errorf("failed to encode address: %w", err)
	}

	return &hdwallet.WalletInfo{
		Coin:       "Cosmos Hub",
		Network:    "atom",
		Address:    address,
		PrivateKey: hex.EncodeToString(privKey.Serialize()),
		PublicKey:  hex.EncodeToString(pubKey),
		Path:       hdwallet.PathToString(components),
	}, nil
}

// Cosmos returns a Cosmos Hub (ATOM) generator
func Cosmos() *CosmosGenerator {
	return NewCosmosGenerator()
}

// ATOM is an alias for Cosmos
func ATOM() *CosmosGenerator {
	return NewCosmosGenerator()
}
