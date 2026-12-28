package networks

import (
	"crypto/ed25519"
	"encoding/hex"
	"fmt"

	"github.com/X-Vlad/go-hdwallet"
	"golang.org/x/crypto/sha3"
)

// aptosEd25519Scheme is the single-signer Ed25519 authentication key suffix
const aptosEd25519Scheme = 0x00

// AptosGenerator generates Aptos (APT) wallets
// Path: m/44'/637'/index'/0'/0' (SLIP-0010 Ed25519, all hardened)
type AptosGenerator struct{}

// NewAptosGenerator creates a new Aptos generator
func NewAptosGenerator() *AptosGenerator {
	return &AptosGenerator{}
}

// Network returns the network identifier
func (g *AptosGenerator) Network() string {
	return "apt"
}

// CoinType returns the BIP44 coin type (637 for APT)
func (g *AptosGenerator) CoinType() uint32 {
	return 637
}

// Generate creates an Aptos wallet at the specified index
// Path: m/44'/637'/index'/0'/0' (legacy Ed25519 account, as in Petra)
func (g *AptosGenerator) Generate(seed []byte, index uint32) (*hdwallet.WalletInfo, error) {
	return deriveAptos(seed, []hdwallet.PathComponent{
		{Index: 44, Hardened: true},
		{Index: 637, Hardened: true},
		{Index: index, Hardened: true},
		{Index: 0, Hardened: true},
		{Index: 0, Hardened: true},
	})
}

func deriveAptos(seed []byte, components []hdwallet.PathComponent) (*hdwallet.WalletInfo, error) {
	privateKey, err := deriveSLIP0010Ed25519(seed, hdwallet.PathToIndexes(components))
	if err != nil {
		return nil, fmt.Errorf("failed to derive key: %w", err)
	}

	edPubKey := ed25519.NewKeyFromSeed(privateKey).Public().(ed25519.PublicKey)

	// Aptos address: 0x + hex(sha3-256(pubkey || scheme)), always all 64 hex chars
	preimage := make([]byte, 0, len(edPubKey)+1)
	preimage = append(preimage, edPubKey...)
	preimage = append(preimage, aptosEd25519Scheme)
	authKey := sha3.Sum256(preimage)

	return &hdwallet.WalletInfo{
		Coin:       "Aptos",
		Network:    "apt",
		Address:    "0x" + hex.EncodeToString(authKey[:]),
		PrivateKey: hex.EncodeToString(privateKey),
		PublicKey:  hex.EncodeToString(edPubKey),
		Path:       hdwallet.PathToString(components),
	}, nil
}

// Aptos returns an Aptos (APT) generator
func Aptos() *AptosGenerator {
	return NewAptosGenerator()
}

// APT is an alias for Aptos
func APT() *AptosGenerator {
	return NewAptosGenerator()
}
