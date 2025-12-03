package networks

import (
	"crypto/ed25519"
	"encoding/hex"
	"fmt"

	"github.com/btcsuite/btcd/btcutil"
	"github.com/btcsuite/btcd/btcutil/hdkeychain"
	"github.com/btcsuite/btcd/chaincfg"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/X-Vlad/go-hdwallet"
	"github.com/X-Vlad/go-hdwallet/encoding"
)

// ============================================================================
// Custom Path Generator - Universal
// ============================================================================

// CustomPathGenerator allows generating wallets with arbitrary derivation paths
type CustomPathGenerator struct {
	network    string
	coin       string
	coinType   uint32
	path       string
	components []hdwallet.PathComponent
	genFunc    func(seed []byte, components []hdwallet.PathComponent) (*hdwallet.WalletInfo, error)
}

// Network returns the network identifier
func (g *CustomPathGenerator) Network() string {
	return g.network
}

// CoinType returns the BIP44 coin type
func (g *CustomPathGenerator) CoinType() uint32 {
	return g.coinType
}

// Generate creates a wallet using the custom path
func (g *CustomPathGenerator) Generate(seed []byte, index uint32) (*hdwallet.WalletInfo, error) {
	return g.genFunc(seed, g.components)
}

// ============================================================================
// Bitcoin with Custom Path
// ============================================================================

// BitcoinCustomPath creates a Bitcoin generator with custom derivation path
// Example paths:
//   - "m/44'/0'/0'/0/0" - Legacy
//   - "m/49'/0'/0'/0/0" - SegWit wrapped
//   - "m/84'/0'/0'/0/0" - SegWit native
//   - "m/86'/0'/0'/0/0" - Taproot
func BitcoinCustomPath(path string) (*CustomPathGenerator, error) {
	components, err := hdwallet.ParseDerivationPath(path)
	if err != nil {
		return nil, fmt.Errorf("invalid path: %w", err)
	}
	
	return &CustomPathGenerator{
		network:    "btc",
		coin:       "Bitcoin",
		coinType:   0,
		path:       path,
		components: components,
		genFunc: func(seed []byte, comps []hdwallet.PathComponent) (*hdwallet.WalletInfo, error) {
			return deriveBitcoinCustom(seed, comps, &chaincfg.MainNetParams, "Bitcoin")
		},
	}, nil
}

// LitecoinCustomPath creates a Litecoin generator with custom derivation path
func LitecoinCustomPath(path string) (*CustomPathGenerator, error) {
	components, err := hdwallet.ParseDerivationPath(path)
	if err != nil {
		return nil, fmt.Errorf("invalid path: %w", err)
	}
	
	ltcParams := &chaincfg.Params{
		Name:                    "litecoin-mainnet",
		PubKeyHashAddrID:        0x30,
		ScriptHashAddrID:        0x32,
		PrivateKeyID:            0xb0,
		Bech32HRPSegwit:         "ltc",
		HDPrivateKeyID:          [4]byte{0x04, 0x88, 0xad, 0xe4},
		HDPublicKeyID:           [4]byte{0x04, 0x88, 0xb2, 0x1e},
	}
	
	return &CustomPathGenerator{
		network:    "ltc",
		coin:       "Litecoin",
		coinType:   2,
		path:       path,
		components: components,
		genFunc: func(seed []byte, comps []hdwallet.PathComponent) (*hdwallet.WalletInfo, error) {
			return deriveBitcoinCustom(seed, comps, ltcParams, "Litecoin")
		},
	}, nil
}

// DogecoinCustomPath creates a Dogecoin generator with custom derivation path
func DogecoinCustomPath(path string) (*CustomPathGenerator, error) {
	components, err := hdwallet.ParseDerivationPath(path)
	if err != nil {
		return nil, fmt.Errorf("invalid path: %w", err)
	}
	
	dogeParams := &chaincfg.Params{
		Name:             "dogecoin-mainnet",
		PubKeyHashAddrID: 0x1e,
		ScriptHashAddrID: 0x16,
		PrivateKeyID:     0x9e,
		HDPrivateKeyID:   [4]byte{0x02, 0xfa, 0xc3, 0x98},
		HDPublicKeyID:    [4]byte{0x02, 0xfa, 0xca, 0xfd},
	}
	
	return &CustomPathGenerator{
		network:    "doge",
		coin:       "Dogecoin",
		coinType:   3,
		path:       path,
		components: components,
		genFunc: func(seed []byte, comps []hdwallet.PathComponent) (*hdwallet.WalletInfo, error) {
			return deriveBitcoinCustom(seed, comps, dogeParams, "Dogecoin")
		},
	}, nil
}

func deriveBitcoinCustom(seed []byte, components []hdwallet.PathComponent, params *chaincfg.Params, coinName string) (*hdwallet.WalletInfo, error) {
	masterKey, err := hdkeychain.NewMaster(seed, params)
	if err != nil {
		return nil, fmt.Errorf("failed to create master key: %w", err)
	}
	
	key := masterKey
	for _, comp := range components {
		if comp.Hardened {
			key, err = key.Derive(hdkeychain.HardenedKeyStart + comp.Index)
		} else {
			key, err = key.Derive(comp.Index)
		}
		if err != nil {
			return nil, fmt.Errorf("failed to derive key: %w", err)
		}
	}
	
	privKey, err := key.ECPrivKey()
	if err != nil {
		return nil, err
	}
	
	pubKey, err := key.ECPubKey()
	if err != nil {
		return nil, err
	}
	
	// Determine address type based on path purpose
	var address string
	var version string
	
	if len(components) > 0 {
		switch components[0].Index {
		case 84: // Native SegWit
			if params.Bech32HRPSegwit != "" {
				witnessProg := btcutil.Hash160(pubKey.SerializeCompressed())
				addr, err := btcutil.NewAddressWitnessPubKeyHash(witnessProg, params)
				if err == nil {
					address = addr.EncodeAddress()
					version = "segwit-native"
				}
			}
		case 49: // SegWit wrapped
			version = "segwit-wrapped"
		case 86: // Taproot
			version = "taproot"
		}
	}
	
	// Fallback to legacy address
	if address == "" {
		pubKeyHash := btcutil.Hash160(pubKey.SerializeCompressed())
		addr, err := btcutil.NewAddressPubKeyHash(pubKeyHash, params)
		if err != nil {
			return nil, err
		}
		address = addr.EncodeAddress()
		if version == "" {
			version = "legacy"
		}
	}
	
	return &hdwallet.WalletInfo{
		Coin:       coinName,
		Network:    params.Name,
		Address:    address,
		PrivateKey: hex.EncodeToString(privKey.Serialize()),
		PublicKey:  hex.EncodeToString(pubKey.SerializeCompressed()),
		Path:       hdwallet.PathToString(components),
		Version:    version,
	}, nil
}

// ============================================================================
// Ethereum with Custom Path
// ============================================================================

// EthereumCustomPath creates an Ethereum generator with custom derivation path
// Example paths:
//   - "m/44'/60'/0'/0/0" - Standard (MetaMask default)
//   - "m/44'/60'/0'/0/1" - Second address
//   - "m/44'/60'/1'/0/0" - Second account
func EthereumCustomPath(path string) (*CustomPathGenerator, error) {
	components, err := hdwallet.ParseDerivationPath(path)
	if err != nil {
		return nil, fmt.Errorf("invalid path: %w", err)
	}
	
	return &CustomPathGenerator{
		network:    "eth",
		coin:       "Ethereum",
		coinType:   60,
		path:       path,
		components: components,
		genFunc:    deriveEthereumCustom,
	}, nil
}

func deriveEthereumCustom(seed []byte, components []hdwallet.PathComponent) (*hdwallet.WalletInfo, error) {
	masterKey, err := hdkeychain.NewMaster(seed, &chaincfg.MainNetParams)
	if err != nil {
		return nil, fmt.Errorf("failed to create master key: %w", err)
	}
	
	key := masterKey
	for _, comp := range components {
		if comp.Hardened {
			key, err = key.Derive(hdkeychain.HardenedKeyStart + comp.Index)
		} else {
			key, err = key.Derive(comp.Index)
		}
		if err != nil {
			return nil, fmt.Errorf("failed to derive key: %w", err)
		}
	}
	
	privKey, err := key.ECPrivKey()
	if err != nil {
		return nil, err
	}
	
	privateKeyECDSA := privKey.ToECDSA()
	publicKeyECDSA := &privateKeyECDSA.PublicKey
	address := crypto.PubkeyToAddress(*publicKeyECDSA)
	
	return &hdwallet.WalletInfo{
		Coin:       "Ethereum",
		Network:    "eth",
		Address:    address.Hex(),
		PrivateKey: hex.EncodeToString(crypto.FromECDSA(privateKeyECDSA)),
		PublicKey:  hex.EncodeToString(crypto.FromECDSAPub(publicKeyECDSA)),
		Path:       hdwallet.PathToString(components),
	}, nil
}

// ============================================================================
// Solana with Custom Path
// ============================================================================

// SolanaCustomPath creates a Solana generator with custom derivation path
// Example paths:
//   - "m/44'/501'/0'/0'" - Phantom/Solflare standard
//   - "m/44'/501'/0'"    - Trust Wallet
//   - "m/44'/501'/1'/0'" - Second account (Phantom)
// Note: All Solana path components must be hardened (Ed25519 requirement)
func SolanaCustomPath(path string) (*CustomPathGenerator, error) {
	components, err := hdwallet.ParseDerivationPath(path)
	if err != nil {
		return nil, fmt.Errorf("invalid path: %w", err)
	}
	
	// Validate that all components are hardened (Ed25519 requirement)
	for i, comp := range components {
		if !comp.Hardened {
			return nil, fmt.Errorf("Solana path component %d must be hardened (Ed25519 requirement)", i)
		}
	}
	
	return &CustomPathGenerator{
		network:    "solana",
		coin:       "Solana",
		coinType:   501,
		path:       path,
		components: components,
		genFunc:    deriveSolanaCustom,
	}, nil
}

func deriveSolanaCustom(seed []byte, components []hdwallet.PathComponent) (*hdwallet.WalletInfo, error) {
	indexes := make([]uint32, len(components))
	for i, c := range components {
		indexes[i] = c.Index
	}
	
	privateKey, err := deriveSolanaKey(seed, indexes)
	if err != nil {
		return nil, err
	}
	
	edPrivKey := ed25519.NewKeyFromSeed(privateKey)
	edPubKey := edPrivKey.Public().(ed25519.PublicKey)
	
	address := encoding.Base58Encode(edPubKey)
	
	return &hdwallet.WalletInfo{
		Coin:       "Solana",
		Network:    "solana",
		Address:    address,
		PrivateKey: hex.EncodeToString(privateKey),
		PublicKey:  hex.EncodeToString(edPubKey),
		Path:       hdwallet.PathToString(components),
	}, nil
}

// ============================================================================
// Tron with Custom Path
// ============================================================================

// TronCustomPath creates a Tron generator with custom derivation path
// Example paths:
//   - "m/44'/195'/0'/0/0" - Standard
func TronCustomPath(path string) (*CustomPathGenerator, error) {
	components, err := hdwallet.ParseDerivationPath(path)
	if err != nil {
		return nil, fmt.Errorf("invalid path: %w", err)
	}
	
	return &CustomPathGenerator{
		network:    "tron",
		coin:       "Tron",
		coinType:   195,
		path:       path,
		components: components,
		genFunc:    deriveTronCustom,
	}, nil
}

func deriveTronCustom(seed []byte, components []hdwallet.PathComponent) (*hdwallet.WalletInfo, error) {
	masterKey, err := hdkeychain.NewMaster(seed, &chaincfg.MainNetParams)
	if err != nil {
		return nil, fmt.Errorf("failed to create master key: %w", err)
	}
	
	key := masterKey
	for _, comp := range components {
		if comp.Hardened {
			key, err = key.Derive(hdkeychain.HardenedKeyStart + comp.Index)
		} else {
			key, err = key.Derive(comp.Index)
		}
		if err != nil {
			return nil, fmt.Errorf("failed to derive key: %w", err)
		}
	}
	
	privKey, err := key.ECPrivKey()
	if err != nil {
		return nil, err
	}
	
	privateKeyECDSA := privKey.ToECDSA()
	publicKeyECDSA := &privateKeyECDSA.PublicKey
	
	// Tron address = 0x41 + keccak256(pubkey)[12:]
	pubBytes := crypto.FromECDSAPub(publicKeyECDSA)
	hash := crypto.Keccak256(pubBytes[1:])[12:]
	
	address := encoding.Base58CheckEncode(0x41, hash)
	
	return &hdwallet.WalletInfo{
		Coin:       "Tron",
		Network:    "tron",
		Address:    address,
		PrivateKey: hex.EncodeToString(crypto.FromECDSA(privateKeyECDSA)),
		PublicKey:  hex.EncodeToString(pubBytes),
		Path:       hdwallet.PathToString(components),
	}, nil
}
