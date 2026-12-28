package networks

import (
	"crypto/sha512"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"

	"github.com/ChainSafe/go-schnorrkel"
	"github.com/X-Vlad/go-bip39"
	"github.com/X-Vlad/go-hdwallet"
	"github.com/X-Vlad/go-hdwallet/encoding"
	"golang.org/x/crypto/blake2b"
	"golang.org/x/crypto/pbkdf2"
)

// PolkadotNativeGenerator generates sr25519 wallets the way polkadot.js, SubWallet and subkey do.
// Index 0 is the account of the phrase itself (empty path), index N is the hard derivation "//N".
//
// Substrate derives keys from the mnemonic entropy, not from the BIP39 seed,
// so this generator works through HDWallet.Generate and not from a bare seed.
type PolkadotNativeGenerator struct {
	ss58Prefix byte
	name       string
	network    string
	coinType   uint32
	path       string
}

// Network returns the network identifier
func (g *PolkadotNativeGenerator) Network() string {
	return g.network
}

// CoinType returns the BIP44 coin type (354 for DOT, 434 for KSM)
func (g *PolkadotNativeGenerator) CoinType() uint32 {
	return g.coinType
}

// Generate always fails: the BIP39 seed is not enough, see GenerateFromMnemonic
func (g *PolkadotNativeGenerator) Generate(seed []byte, index uint32) (*hdwallet.WalletInfo, error) {
	return nil, fmt.Errorf("%s native wallets need the mnemonic: use HDWallet.Generate or GenerateFromMnemonic", g.name)
}

// GenerateFromMnemonic creates an sr25519 wallet. PrivateKey is the 32-byte secret seed
// that polkadot.js and subkey accept as a raw seed. The password is hashed as is: unlike BIP39,
// Substrate does not normalize it, so normalizing here would open a different wallet than polkadot.js.
func (g *PolkadotNativeGenerator) GenerateFromMnemonic(mnemonic, password string, index uint32) (*hdwallet.WalletInfo, error) {
	path := g.path
	if index > 0 {
		path += fmt.Sprintf("//%d", index)
	}
	junctions, err := parseSubstratePath(path)
	if err != nil {
		return nil, err
	}

	entropy, err := bip39.EntropyFromMnemonic(mnemonic)
	if err != nil {
		return nil, fmt.Errorf("invalid mnemonic: %w", err)
	}

	var raw [32]byte
	copy(raw[:], pbkdf2.Key(entropy, []byte("mnemonic"+password), 2048, 64, sha512.New))
	secret, err := schnorrkel.NewMiniSecretKeyFromRaw(raw)
	if err != nil {
		return nil, fmt.Errorf("failed to create secret key: %w", err)
	}
	for _, chainCode := range junctions {
		secret, _, err = secret.HardDeriveMiniSecretKey(nil, chainCode)
		if err != nil {
			return nil, fmt.Errorf("failed to derive key: %w", err)
		}
	}

	pubKey, err := secret.ExpandEd25519().Public()
	if err != nil {
		return nil, fmt.Errorf("failed to get public key: %w", err)
	}
	pubBytes := pubKey.Encode()

	address, err := encoding.SS58Encode(pubBytes[:], g.ss58Prefix)
	if err != nil {
		return nil, fmt.Errorf("failed to encode SS58 address: %w", err)
	}

	secretBytes := secret.Encode()
	return &hdwallet.WalletInfo{
		Coin:       g.name,
		Network:    g.network,
		Address:    address,
		PrivateKey: hex.EncodeToString(secretBytes[:]),
		PublicKey:  hex.EncodeToString(pubBytes[:]),
		Path:       path,
		Version:    "sr25519",
	}, nil
}

// parseSubstratePath turns "//1//stash" into chain codes. Only hard junctions are
// supported: a soft one ("/x") has no secret seed to export.
func parseSubstratePath(path string) ([][32]byte, error) {
	if path == "" {
		return nil, nil
	}
	if !strings.HasPrefix(path, "//") {
		return nil, fmt.Errorf("substrate path must start with '//': %q", path)
	}

	var junctions [][32]byte
	for _, part := range strings.Split(path[2:], "//") {
		if part == "" || strings.Contains(part, "/") {
			return nil, fmt.Errorf("invalid substrate path %q: only hard junctions like '//0' or '//name' are supported", path)
		}

		// SCALE: numbers are u64 little-endian, strings are length-prefixed
		var data []byte
		if n, err := strconv.ParseUint(part, 10, 64); err == nil {
			data = binary.LittleEndian.AppendUint64(nil, n)
		} else if len(part) < 64 {
			data = append([]byte{byte(len(part) << 2)}, part...)
		} else {
			return nil, fmt.Errorf("substrate path junction is too long: %d bytes (max 63)", len(part))
		}

		var chainCode [32]byte
		if len(data) > len(chainCode) {
			chainCode = blake2b.Sum256(data)
		} else {
			copy(chainCode[:], data)
		}
		junctions = append(junctions, chainCode)
	}
	return junctions, nil
}

// PolkadotNative returns an sr25519 Polkadot generator (polkadot.js, SubWallet).
// Its addresses differ from Polkadot(), which is ed25519 for Trust Wallet.
func PolkadotNative() *PolkadotNativeGenerator {
	return &PolkadotNativeGenerator{
		ss58Prefix: PolkadotSS58Prefix,
		name:       "Polkadot",
		network:    "dot",
		coinType:   354,
	}
}

// KusamaNative returns an sr25519 Kusama generator (polkadot.js, SubWallet)
func KusamaNative() *PolkadotNativeGenerator {
	return &PolkadotNativeGenerator{
		ss58Prefix: KusamaSS58Prefix,
		name:       "Kusama",
		network:    "ksm",
		coinType:   434,
	}
}

// PolkadotNativeCustomPath returns an sr25519 Polkadot generator with a substrate path
// such as "//polkadot" or "//1//stash". Index N > 0 appends "//N".
func PolkadotNativeCustomPath(path string) (*PolkadotNativeGenerator, error) {
	if _, err := parseSubstratePath(path); err != nil {
		return nil, err
	}
	g := PolkadotNative()
	g.path = path
	return g, nil
}
