package networks

import (
	"crypto/ed25519"
	"encoding/hex"
	"fmt"

	"github.com/btcsuite/btcd/btcec/v2/schnorr"
	btcaddr "github.com/btcsuite/btcd/address/v2"
	"github.com/btcsuite/btcd/btcutil/v2/hdkeychain"
	"github.com/btcsuite/btcd/chaincfg/v2"
	"github.com/btcsuite/btcd/txscript/v2"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/X-Vlad/go-hdwallet"
	"github.com/X-Vlad/go-hdwallet/encoding"
	"golang.org/x/crypto/blake2b"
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

// Generate creates a wallet at the custom path moved forward by index.
// Index 0 is the path exactly as given.
func (g *CustomPathGenerator) Generate(seed []byte, index uint32) (*hdwallet.WalletInfo, error) {
	components, err := offsetPath(g.components, index)
	if err != nil {
		return nil, err
	}
	return g.genFunc(seed, components)
}

// offsetPath adds index to the last non-hardened component (m/44'/60'/0'/0/i).
// If all are hardened it moves the account, the third one (m/44'/501'/i'/0'),
// or the last one in shorter paths. This matches the standard generators.
func offsetPath(components []hdwallet.PathComponent, index uint32) ([]hdwallet.PathComponent, error) {
	if index == 0 {
		return components, nil
	}
	if len(components) == 0 {
		return nil, fmt.Errorf("cannot apply index %d to an empty path", index)
	}

	pos := len(components) - 1
	if pos > 2 {
		pos = 2
	}
	for i, comp := range components {
		if !comp.Hardened {
			pos = i
		}
	}

	moved := append([]hdwallet.PathComponent(nil), components...)
	if index > hdwallet.MaxIndex-moved[pos].Index {
		return nil, fmt.Errorf("index %d is out of range for path %s", index, hdwallet.PathToString(components))
	}
	moved[pos].Index += index
	return moved, nil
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
	
	// Wrapped SegWit and Taproot outputs are not safe on chains without SegWit
	if len(components) > 0 && params.Bech32HRPSegwit == "" {
		if p := components[0].Index; p == 49 || p == 86 {
			return nil, fmt.Errorf("purpose %d' is not supported for %s: the chain has no SegWit", p, coinName)
		}
	}

	// Determine address type based on path purpose
	var address string
	var version string

	if len(components) > 0 {
		switch components[0].Index {
		case 84: // Native SegWit
			if params.Bech32HRPSegwit != "" {
				witnessProg := btcaddr.Hash160(pubKey.SerializeCompressed())
				addr, err := btcaddr.NewAddressWitnessPubKeyHash(witnessProg, params)
				if err == nil {
					address = addr.EncodeAddress()
					version = "segwit-native"
				}
			}
		case 49: // SegWit wrapped
			witnessProg := btcaddr.Hash160(pubKey.SerializeCompressed())
			witnessScript := make([]byte, 22)
			witnessScript[0] = 0x00
			witnessScript[1] = 0x14
			copy(witnessScript[2:], witnessProg)
			scriptHash := btcaddr.Hash160(witnessScript)
			addr, err := btcaddr.NewAddressScriptHashFromHash(scriptHash, params)
			if err == nil {
				address = addr.EncodeAddress()
				version = "segwit-wrapped"
			}
		case 86: // Taproot
			taprootKey := txscript.ComputeTaprootKeyNoScript(pubKey)
			addr, err := btcaddr.NewAddressTaproot(schnorr.SerializePubKey(taprootKey), params)
			if err == nil {
				address = addr.EncodeAddress()
				version = "taproot"
			}
		}
	}

	// Fallback to legacy address
	if address == "" {
		pubKeyHash := btcaddr.Hash160(pubKey.SerializeCompressed())
		addr, err := btcaddr.NewAddressPubKeyHash(pubKeyHash, params)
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

// ============================================================================
// Dash with Custom Path
// ============================================================================

// DashCustomPath creates a Dash generator with custom derivation path
func DashCustomPath(path string) (*CustomPathGenerator, error) {
	components, err := hdwallet.ParseDerivationPath(path)
	if err != nil {
		return nil, fmt.Errorf("invalid path: %w", err)
	}

	return &CustomPathGenerator{
		network:    "dash",
		coin:       "Dash",
		coinType:   5,
		path:       path,
		components: components,
		genFunc: func(seed []byte, comps []hdwallet.PathComponent) (*hdwallet.WalletInfo, error) {
			return deriveBitcoinCustom(seed, comps, DashMainnet.Params, "Dash")
		},
	}, nil
}

// ============================================================================
// Zcash with Custom Path
// ============================================================================

// ZcashCustomPath creates a Zcash generator with custom derivation path
func ZcashCustomPath(path string) (*CustomPathGenerator, error) {
	components, err := hdwallet.ParseDerivationPath(path)
	if err != nil {
		return nil, fmt.Errorf("invalid path: %w", err)
	}

	return &CustomPathGenerator{
		network:    "zec",
		coin:       "Zcash",
		coinType:   133,
		path:       path,
		components: components,
		genFunc:    deriveZcashCustom,
	}, nil
}

func deriveZcashCustom(seed []byte, components []hdwallet.PathComponent) (*hdwallet.WalletInfo, error) {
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

	pubKey, err := key.ECPubKey()
	if err != nil {
		return nil, err
	}

	pubKeyHash := btcaddr.Hash160(pubKey.SerializeCompressed())
	address := zcashBase58CheckEncode([]byte{0x1C, 0xB8}, pubKeyHash)

	return &hdwallet.WalletInfo{
		Coin:       "Zcash",
		Network:    "zec",
		Address:    address,
		PrivateKey: hex.EncodeToString(privKey.Serialize()),
		PublicKey:  hex.EncodeToString(pubKey.SerializeCompressed()),
		Path:       hdwallet.PathToString(components),
		Version:    "transparent",
	}, nil
}

// ============================================================================
// Ripple with Custom Path
// ============================================================================

// RippleCustomPath creates a Ripple generator with custom derivation path
func RippleCustomPath(path string) (*CustomPathGenerator, error) {
	components, err := hdwallet.ParseDerivationPath(path)
	if err != nil {
		return nil, fmt.Errorf("invalid path: %w", err)
	}

	return &CustomPathGenerator{
		network:    "xrp",
		coin:       "Ripple",
		coinType:   144,
		path:       path,
		components: components,
		genFunc:    deriveRippleCustom,
	}, nil
}

func deriveRippleCustom(seed []byte, components []hdwallet.PathComponent) (*hdwallet.WalletInfo, error) {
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

	pubKey, err := key.ECPubKey()
	if err != nil {
		return nil, err
	}

	pubKeyHash := btcaddr.Hash160(pubKey.SerializeCompressed())
	address := rippleBase58CheckEncode(0x00, pubKeyHash)

	return &hdwallet.WalletInfo{
		Coin:       "Ripple",
		Network:    "xrp",
		Address:    address,
		PrivateKey: hex.EncodeToString(privKey.Serialize()),
		PublicKey:  hex.EncodeToString(pubKey.SerializeCompressed()),
		Path:       hdwallet.PathToString(components),
	}, nil
}

// ============================================================================
// Stellar with Custom Path
// ============================================================================

// StellarCustomPath creates a Stellar generator with custom derivation path
// Note: All Stellar path components must be hardened (Ed25519 requirement)
func StellarCustomPath(path string) (*CustomPathGenerator, error) {
	components, err := hdwallet.ParseDerivationPath(path)
	if err != nil {
		return nil, fmt.Errorf("invalid path: %w", err)
	}

	for i, comp := range components {
		if !comp.Hardened {
			return nil, fmt.Errorf("Stellar path component %d must be hardened (Ed25519 requirement)", i)
		}
	}

	return &CustomPathGenerator{
		network:    "xlm",
		coin:       "Stellar",
		coinType:   148,
		path:       path,
		components: components,
		genFunc:    deriveStellarCustom,
	}, nil
}

func deriveStellarCustom(seed []byte, components []hdwallet.PathComponent) (*hdwallet.WalletInfo, error) {
	indexes := make([]uint32, len(components))
	for i, c := range components {
		indexes[i] = c.Index
	}

	privateKey, err := deriveSLIP0010Ed25519(seed, indexes)
	if err != nil {
		return nil, err
	}

	edPrivKey := ed25519.NewKeyFromSeed(privateKey)
	edPubKey := edPrivKey.Public().(ed25519.PublicKey)

	address, err := stellarEncodeAddress(edPubKey)
	if err != nil {
		return nil, err
	}

	secret, err := stellarEncodeSecret(privateKey)
	if err != nil {
		return nil, err
	}

	return &hdwallet.WalletInfo{
		Coin:       "Stellar",
		Network:    "xlm",
		Address:    address,
		PrivateKey: secret,
		PublicKey:  hex.EncodeToString(edPubKey),
		Path:       hdwallet.PathToString(components),
	}, nil
}

// ============================================================================
// Polkadot with Custom Path
// ============================================================================

// PolkadotCustomPath creates a Polkadot generator with custom derivation path
// Note: All Polkadot path components must be hardened (Ed25519 requirement)
func PolkadotCustomPath(path string) (*CustomPathGenerator, error) {
	components, err := hdwallet.ParseDerivationPath(path)
	if err != nil {
		return nil, fmt.Errorf("invalid path: %w", err)
	}

	for i, comp := range components {
		if !comp.Hardened {
			return nil, fmt.Errorf("Polkadot path component %d must be hardened (Ed25519 requirement)", i)
		}
	}

	return &CustomPathGenerator{
		network:    "dot",
		coin:       "Polkadot",
		coinType:   354,
		path:       path,
		components: components,
		genFunc:    derivePolkadotCustom,
	}, nil
}

func derivePolkadotCustom(seed []byte, components []hdwallet.PathComponent) (*hdwallet.WalletInfo, error) {
	indexes := make([]uint32, len(components))
	for i, c := range components {
		indexes[i] = c.Index
	}

	privateKey, err := deriveSLIP0010Ed25519(seed, indexes)
	if err != nil {
		return nil, err
	}

	edPrivKey := ed25519.NewKeyFromSeed(privateKey)
	edPubKey := edPrivKey.Public().(ed25519.PublicKey)

	address, err := encoding.SS58Encode(edPubKey, PolkadotSS58Prefix)
	if err != nil {
		return nil, err
	}

	return &hdwallet.WalletInfo{
		Coin:       "Polkadot",
		Network:    "dot",
		Address:    address,
		PrivateKey: hex.EncodeToString(privateKey),
		PublicKey:  hex.EncodeToString(edPubKey),
		Path:       hdwallet.PathToString(components),
	}, nil
}

// ============================================================================
// SUI with Custom Path
// ============================================================================

// SUICustomPath creates a SUI generator with custom derivation path
// Note: All SUI path components must be hardened (Ed25519 requirement)
func SUICustomPath(path string) (*CustomPathGenerator, error) {
	components, err := hdwallet.ParseDerivationPath(path)
	if err != nil {
		return nil, fmt.Errorf("invalid path: %w", err)
	}

	for i, comp := range components {
		if !comp.Hardened {
			return nil, fmt.Errorf("SUI path component %d must be hardened (Ed25519 requirement)", i)
		}
	}

	return &CustomPathGenerator{
		network:    "sui",
		coin:       "Sui",
		coinType:   784,
		path:       path,
		components: components,
		genFunc:    deriveSUICustom,
	}, nil
}

func deriveSUICustom(seed []byte, components []hdwallet.PathComponent) (*hdwallet.WalletInfo, error) {
	indexes := make([]uint32, len(components))
	for i, c := range components {
		indexes[i] = c.Index
	}

	privateKey, err := deriveSLIP0010Ed25519(seed, indexes)
	if err != nil {
		return nil, err
	}

	edPrivKey := ed25519.NewKeyFromSeed(privateKey)
	edPubKey := edPrivKey.Public().(ed25519.PublicKey)

	// SUI address: 0x + hex(blake2b-256(0x00 || pubkey))
	flaggedKey := make([]byte, 1+len(edPubKey))
	flaggedKey[0] = 0x00
	copy(flaggedKey[1:], edPubKey)

	hash := blake2b.Sum256(flaggedKey)
	address := "0x" + hex.EncodeToString(hash[:])

	return &hdwallet.WalletInfo{
		Coin:       "Sui",
		Network:    "sui",
		Address:    address,
		PrivateKey: hex.EncodeToString(privateKey),
		PublicKey:  hex.EncodeToString(edPubKey),
		Path:       hdwallet.PathToString(components),
	}, nil
}

// ============================================================================
// Bitcoin Cash with Custom Path
// ============================================================================

// BitcoinCashCustomPath creates a Bitcoin Cash generator with custom derivation path
func BitcoinCashCustomPath(path string) (*CustomPathGenerator, error) {
	components, err := hdwallet.ParseDerivationPath(path)
	if err != nil {
		return nil, fmt.Errorf("invalid path: %w", err)
	}

	return &CustomPathGenerator{
		network:    "bch",
		coin:       "Bitcoin Cash",
		coinType:   145,
		path:       path,
		components: components,
		genFunc:    deriveBitcoinCashCustom,
	}, nil
}

func deriveBitcoinCashCustom(seed []byte, components []hdwallet.PathComponent) (*hdwallet.WalletInfo, error) {
	masterKey, err := hdkeychain.NewMaster(seed, BitcoinCashParams)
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

	pubKeyHash := btcaddr.Hash160(pubKey.SerializeCompressed())
	cashAddr, err := encoding.EncodeCashAddr("bitcoincash", encoding.CashAddrTypeP2PKH, pubKeyHash)
	if err != nil {
		return nil, err
	}

	return &hdwallet.WalletInfo{
		Coin:       "Bitcoin Cash",
		Network:    "bch",
		Address:    cashAddr,
		PrivateKey: hex.EncodeToString(privKey.Serialize()),
		PublicKey:  hex.EncodeToString(pubKey.SerializeCompressed()),
		Path:       hdwallet.PathToString(components),
	}, nil
}

// ============================================================================
// Cosmos Hub with Custom Path
// ============================================================================

// CosmosCustomPath creates a Cosmos Hub generator with custom derivation path
func CosmosCustomPath(path string) (*CustomPathGenerator, error) {
	components, err := hdwallet.ParseDerivationPath(path)
	if err != nil {
		return nil, fmt.Errorf("invalid path: %w", err)
	}

	return &CustomPathGenerator{
		network:    "atom",
		coin:       "Cosmos Hub",
		coinType:   118,
		path:       path,
		components: components,
		genFunc:    deriveCosmos,
	}, nil
}

// ============================================================================
// Aptos with Custom Path
// ============================================================================

// AptosCustomPath creates an Aptos generator with custom derivation path
// Note: All Aptos path components must be hardened (Ed25519 requirement)
func AptosCustomPath(path string) (*CustomPathGenerator, error) {
	components, err := hdwallet.ParseDerivationPath(path)
	if err != nil {
		return nil, fmt.Errorf("invalid path: %w", err)
	}

	for i, comp := range components {
		if !comp.Hardened {
			return nil, fmt.Errorf("Aptos path component %d must be hardened (Ed25519 requirement)", i)
		}
	}

	return &CustomPathGenerator{
		network:    "apt",
		coin:       "Aptos",
		coinType:   637,
		path:       path,
		components: components,
		genFunc:    deriveAptos,
	}, nil
}
