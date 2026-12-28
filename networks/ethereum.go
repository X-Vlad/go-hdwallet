package networks

import (
	"crypto/ecdsa"
	"encoding/hex"
	"fmt"

	"github.com/btcsuite/btcd/btcutil/v2/hdkeychain"
	"github.com/btcsuite/btcd/chaincfg/v2"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/X-Vlad/go-hdwallet"
)

// EVMNetwork represents an EVM-compatible network
type EVMNetwork struct {
	Name    string
	Network string
	ChainID int64
}

// Common EVM networks
var (
	EthereumMainnet = EVMNetwork{Name: "Ethereum", Network: "eth", ChainID: 1}
	Polygon         = EVMNetwork{Name: "Polygon", Network: "polygon", ChainID: 137}
	BSC             = EVMNetwork{Name: "BNB Smart Chain", Network: "bsc", ChainID: 56}
	Arbitrum        = EVMNetwork{Name: "Arbitrum One", Network: "arbitrum", ChainID: 42161}
	Optimism        = EVMNetwork{Name: "Optimism", Network: "optimism", ChainID: 10}
	Avalanche       = EVMNetwork{Name: "Avalanche C-Chain", Network: "avax", ChainID: 43114}
	Fantom          = EVMNetwork{Name: "Fantom", Network: "ftm", ChainID: 250}
	Base            = EVMNetwork{Name: "Base", Network: "base", ChainID: 8453}
)

// EthereumGenerator generates Ethereum/EVM wallets
type EthereumGenerator struct {
	network EVMNetwork
}

// NewEthereumGenerator creates a new Ethereum generator
func NewEthereumGenerator(network EVMNetwork) *EthereumGenerator {
	return &EthereumGenerator{
		network: network,
	}
}

// Network returns the network identifier
func (g *EthereumGenerator) Network() string {
	return g.network.Network
}

// CoinType returns the BIP44 coin type (60 for Ethereum)
func (g *EthereumGenerator) CoinType() uint32 {
	return 60
}

// Generate creates an Ethereum wallet at the specified index
func (g *EthereumGenerator) Generate(seed []byte, index uint32) (*hdwallet.WalletInfo, error) {
	// BIP44 path: m/44'/60'/0'/0/index
	path := fmt.Sprintf("m/44'/60'/0'/0/%d", index)

	// Create master key using Bitcoin params (Ethereum uses same secp256k1 curve)
	masterKey, err := hdkeychain.NewMaster(seed, &chaincfg.MainNetParams)
	if err != nil {
		return nil, fmt.Errorf("failed to create master key: %w", err)
	}

	// Derive path: m/44'/60'/0'/0/index
	// m/44'
	purpose, err := masterKey.Derive(hdkeychain.HardenedKeyStart + 44)
	if err != nil {
		return nil, fmt.Errorf("failed to derive purpose: %w", err)
	}

	// m/44'/60'
	coinType, err := purpose.Derive(hdkeychain.HardenedKeyStart + 60)
	if err != nil {
		return nil, fmt.Errorf("failed to derive coin type: %w", err)
	}

	// m/44'/60'/0'
	account, err := coinType.Derive(hdkeychain.HardenedKeyStart + 0)
	if err != nil {
		return nil, fmt.Errorf("failed to derive account: %w", err)
	}

	// m/44'/60'/0'/0
	change, err := account.Derive(0)
	if err != nil {
		return nil, fmt.Errorf("failed to derive change: %w", err)
	}

	// m/44'/60'/0'/0/index
	addressKey, err := change.Derive(index)
	if err != nil {
		return nil, fmt.Errorf("failed to derive address: %w", err)
	}

	// Get private key bytes
	privKey, err := addressKey.ECPrivKey()
	if err != nil {
		return nil, fmt.Errorf("failed to get private key: %w", err)
	}

	// Convert to ECDSA private key for Ethereum
	privateKeyBytes := privKey.Serialize()
	privateKey, err := crypto.ToECDSA(privateKeyBytes)
	if err != nil {
		return nil, fmt.Errorf("failed to convert to ECDSA: %w", err)
	}

	// Get public key
	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		return nil, fmt.Errorf("failed to cast public key to ECDSA")
	}

	// Get Ethereum address
	address := crypto.PubkeyToAddress(*publicKeyECDSA)

	return &hdwallet.WalletInfo{
		Coin:       g.network.Name,
		Network:    g.network.Network,
		Address:    address.Hex(),
		PrivateKey: hex.EncodeToString(crypto.FromECDSA(privateKey)),
		PublicKey:  hex.EncodeToString(crypto.FromECDSAPub(publicKeyECDSA)),
		Path:       path,
	}, nil
}

// Convenience functions

// Ethereum returns an Ethereum mainnet generator
func Ethereum() *EthereumGenerator {
	return NewEthereumGenerator(EthereumMainnet)
}

// EVM returns a generator for any EVM-compatible network
// The generated address is the same for all EVM networks
func EVM(network EVMNetwork) *EthereumGenerator {
	return NewEthereumGenerator(network)
}
