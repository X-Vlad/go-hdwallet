package hdwallet_test

import (
	"strings"
	"testing"

	"github.com/X-Vlad/go-hdwallet"
	"github.com/X-Vlad/go-hdwallet/encoding"
	"github.com/X-Vlad/go-hdwallet/networks"
)

// Test mnemonic from BIP39 test vectors
const testMnemonic = "abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon about"

func TestNewFromMnemonic(t *testing.T) {
	wallet, err := hdwallet.NewFromMnemonic(testMnemonic)
	if err != nil {
		t.Fatalf("Failed to create wallet: %v", err)
	}

	if wallet.Mnemonic() != testMnemonic {
		t.Errorf("Mnemonic mismatch")
	}

	if len(wallet.Seed()) != 64 {
		t.Errorf("Expected 64-byte seed, got %d bytes", len(wallet.Seed()))
	}
}

func TestNewFromMnemonicInvalid(t *testing.T) {
	_, err := hdwallet.NewFromMnemonic("invalid mnemonic phrase")
	if err == nil {
		t.Error("Expected error for invalid mnemonic")
	}
}

func TestNewRandom(t *testing.T) {
	testCases := []int{12, 15, 18, 21, 24}

	for _, wordCount := range testCases {
		wallet, err := hdwallet.NewRandom(wordCount)
		if err != nil {
			t.Errorf("Failed to create %d-word wallet: %v", wordCount, err)
			continue
		}

		words := len(strings.Fields(wallet.Mnemonic()))
		if words != wordCount {
			t.Errorf("Expected %d words, got %d", wordCount, words)
		}
	}
}

func TestNewRandomInvalidWordCount(t *testing.T) {
	invalidCounts := []int{10, 13, 25, 0, -1}

	for _, count := range invalidCounts {
		_, err := hdwallet.NewRandom(count)
		if err == nil {
			t.Errorf("Expected error for word count %d", count)
		}
	}
}

// Test Bitcoin address generation with known test vectors
func TestBitcoinSegWit(t *testing.T) {
	wallet, err := hdwallet.NewFromMnemonic(testMnemonic)
	if err != nil {
		t.Fatalf("Failed to create wallet: %v", err)
	}

	info, err := wallet.Generate(networks.Bitcoin(), 0)
	if err != nil {
		t.Fatalf("Failed to generate Bitcoin wallet: %v", err)
	}

	// Known address for test mnemonic at m/84'/0'/0'/0/0
	// This should match: bc1qcr8te4kr609gcawutmrza0j4xv80jy8z306fyu
	expectedAddress := "bc1qcr8te4kr609gcawutmrza0j4xv80jy8z306fyu"

	if info.Address != expectedAddress {
		t.Errorf("Bitcoin SegWit address mismatch:\n  got:  %s\n  want: %s", info.Address, expectedAddress)
	}

	if info.Path != "m/84'/0'/0'/0/0" {
		t.Errorf("Path mismatch: got %s", info.Path)
	}
}

func TestBitcoinLegacy(t *testing.T) {
	wallet, err := hdwallet.NewFromMnemonic(testMnemonic)
	if err != nil {
		t.Fatalf("Failed to create wallet: %v", err)
	}

	info, err := wallet.Generate(networks.BitcoinLegacy(), 0)
	if err != nil {
		t.Fatalf("Failed to generate Bitcoin Legacy wallet: %v", err)
	}

	// Known address for test mnemonic at m/44'/0'/0'/0/0
	expectedAddress := "1LqBGSKuX5yYUonjxT5qGfpUsXKYYWeabA"

	if info.Address != expectedAddress {
		t.Errorf("Bitcoin Legacy address mismatch:\n  got:  %s\n  want: %s", info.Address, expectedAddress)
	}

	if info.Path != "m/44'/0'/0'/0/0" {
		t.Errorf("Path mismatch: got %s", info.Path)
	}
}

func TestEthereum(t *testing.T) {
	wallet, err := hdwallet.NewFromMnemonic(testMnemonic)
	if err != nil {
		t.Fatalf("Failed to create wallet: %v", err)
	}

	info, err := wallet.Generate(networks.Ethereum(), 0)
	if err != nil {
		t.Fatalf("Failed to generate Ethereum wallet: %v", err)
	}

	// Ethereum addresses start with 0x and are 42 characters
	if len(info.Address) != 42 {
		t.Errorf("Invalid Ethereum address length: %d", len(info.Address))
	}

	if info.Address[:2] != "0x" {
		t.Errorf("Ethereum address should start with 0x: %s", info.Address)
	}

	// Private key should be 32 bytes (64 hex chars)
	if len(info.PrivateKey) != 64 {
		t.Errorf("Ethereum private key should be 64 hex chars, got %d", len(info.PrivateKey))
	}

	// Path should be correct
	if info.Path != "m/44'/60'/0'/0/0" {
		t.Errorf("Path mismatch: got %s", info.Path)
	}
}

func TestTron(t *testing.T) {
	wallet, err := hdwallet.NewFromMnemonic(testMnemonic)
	if err != nil {
		t.Fatalf("Failed to create wallet: %v", err)
	}

	info, err := wallet.Generate(networks.Tron(), 0)
	if err != nil {
		t.Fatalf("Failed to generate Tron wallet: %v", err)
	}

	// Tron addresses start with 'T'
	if len(info.Address) == 0 || info.Address[0] != 'T' {
		t.Errorf("Invalid Tron address format: %s", info.Address)
	}

	// Should be 34 characters (Base58Check encoded)
	if len(info.Address) != 34 {
		t.Errorf("Tron address length should be 34, got %d", len(info.Address))
	}
}

func TestSolana(t *testing.T) {
	wallet, err := hdwallet.NewFromMnemonic(testMnemonic)
	if err != nil {
		t.Fatalf("Failed to create wallet: %v", err)
	}

	info, err := wallet.Generate(networks.Solana(), 0)
	if err != nil {
		t.Fatalf("Failed to generate Solana wallet: %v", err)
	}

	// Solana addresses are 32-44 characters (Base58 encoded 32-byte public key)
	if len(info.Address) < 32 || len(info.Address) > 44 {
		t.Errorf("Invalid Solana address length: %d", len(info.Address))
	}

	// Public key should be 32 bytes (64 hex chars)
	if len(info.PublicKey) != 64 {
		t.Errorf("Solana public key should be 64 hex chars, got %d", len(info.PublicKey))
	}
}

func TestDogecoin(t *testing.T) {
	wallet, err := hdwallet.NewFromMnemonic(testMnemonic)
	if err != nil {
		t.Fatalf("Failed to create wallet: %v", err)
	}

	info, err := wallet.Generate(networks.Dogecoin(), 0)
	if err != nil {
		t.Fatalf("Failed to generate Dogecoin wallet: %v", err)
	}

	// Dogecoin addresses start with 'D'
	if len(info.Address) == 0 || info.Address[0] != 'D' {
		t.Errorf("Invalid Dogecoin address format: %s", info.Address)
	}
}

func TestLitecoin(t *testing.T) {
	wallet, err := hdwallet.NewFromMnemonic(testMnemonic)
	if err != nil {
		t.Fatalf("Failed to create wallet: %v", err)
	}

	info, err := wallet.Generate(networks.Litecoin(), 0)
	if err != nil {
		t.Fatalf("Failed to generate Litecoin wallet: %v", err)
	}

	// Litecoin SegWit addresses start with 'ltc1'
	if len(info.Address) < 4 || info.Address[:4] != "ltc1" {
		t.Errorf("Invalid Litecoin SegWit address format: %s", info.Address)
	}
}

func TestBitcoinCash(t *testing.T) {
	wallet, err := hdwallet.NewFromMnemonic(testMnemonic)
	if err != nil {
		t.Fatalf("Failed to create wallet: %v", err)
	}

	info, err := wallet.Generate(networks.BitcoinCash(), 0)
	if err != nil {
		t.Fatalf("Failed to generate Bitcoin Cash wallet: %v", err)
	}

	// BCH CashAddr should start with 'bitcoincash:'
	if len(info.Address) < 12 || info.Address[:12] != "bitcoincash:" {
		t.Errorf("Invalid Bitcoin Cash CashAddr format: %s", info.Address)
	}
}

func TestTONTrustWallet(t *testing.T) {
	wallet, err := hdwallet.NewFromMnemonic(testMnemonic)
	if err != nil {
		t.Fatalf("Failed to create wallet: %v", err)
	}

	info, err := wallet.Generate(networks.TONTrustWallet(), 0)
	if err != nil {
		t.Fatalf("Failed to generate TON Trust Wallet: %v", err)
	}

	// TON addresses start with EQ or UQ
	if len(info.Address) < 2 {
		t.Errorf("Invalid TON address: %s", info.Address)
	}

	prefix := info.Address[:2]
	if prefix != "EQ" && prefix != "UQ" {
		t.Errorf("TON address should start with EQ or UQ, got: %s", info.Address)
	}

	// Should use BIP39 path
	if info.Path != "m/44'/607'/0'" {
		t.Errorf("Path mismatch: got %s, want m/44'/607'/0'", info.Path)
	}

	// Version should indicate bip39
	if !strings.Contains(info.Version, "bip39") {
		t.Errorf("Version should contain 'bip39': %s", info.Version)
	}
}

func TestTONNative(t *testing.T) {
	tonGen := networks.TON()
	
	// Generate new wallet
	info, mnemonic, err := tonGen.GenerateNew()
	if err != nil {
		t.Fatalf("Failed to generate TON native wallet: %v", err)
	}

	// Check address format
	if len(info.Address) < 2 {
		t.Errorf("Invalid TON address: %s", info.Address)
	}

	// Check mnemonic is 24 words
	words := strings.Fields(mnemonic)
	if len(words) != 24 {
		t.Errorf("TON mnemonic should be 24 words, got %d", len(words))
	}

	// Test import
	imported, err := tonGen.GenerateFromTONMnemonic(mnemonic)
	if err != nil {
		t.Fatalf("Failed to import TON mnemonic: %v", err)
	}

	// Addresses should match
	if info.Address != imported.Address {
		t.Errorf("Imported address mismatch: got %s, want %s", imported.Address, info.Address)
	}
}

func TestGenerateMultiple(t *testing.T) {
	wallet, err := hdwallet.NewFromMnemonic(testMnemonic)
	if err != nil {
		t.Fatalf("Failed to create wallet: %v", err)
	}

	wallets, err := wallet.GenerateMultiple(networks.Bitcoin(), 5)
	if err != nil {
		t.Fatalf("Failed to generate multiple wallets: %v", err)
	}

	if len(wallets) != 5 {
		t.Errorf("Expected 5 wallets, got %d", len(wallets))
	}

	// Check all addresses are unique
	addresses := make(map[string]bool)
	for _, w := range wallets {
		if addresses[w.Address] {
			t.Errorf("Duplicate address found: %s", w.Address)
		}
		addresses[w.Address] = true
	}
}

// Test Base58 encoding/decoding
func TestBase58(t *testing.T) {
	testCases := []struct {
		decoded []byte
		encoded string
	}{
		{[]byte{}, ""},
		{[]byte{0}, "1"},
		{[]byte{0, 0, 0}, "111"},
		{[]byte{0x00, 0x01, 0x02}, "15T"},
	}

	for _, tc := range testCases {
		encoded := encoding.Base58Encode(tc.decoded)
		if encoded != tc.encoded {
			t.Errorf("Base58Encode(%v) = %s, want %s", tc.decoded, encoded, tc.encoded)
		}

		decoded, err := encoding.Base58Decode(tc.encoded)
		if err != nil {
			t.Errorf("Base58Decode(%s) error: %v", tc.encoded, err)
			continue
		}

		if len(decoded) != len(tc.decoded) {
			t.Errorf("Base58Decode(%s) length = %d, want %d", tc.encoded, len(decoded), len(tc.decoded))
		}
	}
}

// Test CashAddr encoding
func TestCashAddr(t *testing.T) {
	// Test vector from Bitcoin Cash specification
	pubKeyHash := []byte{
		0x01, 0x09, 0x66, 0x77, 0x60, 0x06, 0x95, 0x3D,
		0x55, 0x67, 0x43, 0x9E, 0x5E, 0x39, 0xF8, 0x6A,
		0x0D, 0x27, 0x3B, 0xEE,
	}

	addr, err := encoding.EncodeCashAddr("bitcoincash", encoding.CashAddrTypeP2PKH, pubKeyHash)
	if err != nil {
		t.Fatalf("EncodeCashAddr error: %v", err)
	}

	if addr[:12] != "bitcoincash:" {
		t.Errorf("CashAddr should start with 'bitcoincash:', got %s", addr)
	}

	// Decode and verify
	prefix, addrType, hash, err := encoding.DecodeCashAddr(addr)
	if err != nil {
		t.Fatalf("DecodeCashAddr error: %v", err)
	}

	if prefix != "bitcoincash" {
		t.Errorf("Decoded prefix = %s, want bitcoincash", prefix)
	}

	if addrType != encoding.CashAddrTypeP2PKH {
		t.Errorf("Decoded type = %d, want %d", addrType, encoding.CashAddrTypeP2PKH)
	}

	if len(hash) != len(pubKeyHash) {
		t.Errorf("Decoded hash length = %d, want %d", len(hash), len(pubKeyHash))
	}
}

// ============================================================================
// Custom Path Tests
// ============================================================================

func TestParseDerivationPath(t *testing.T) {
	testCases := []struct {
		path     string
		expected []hdwallet.PathComponent
		wantErr  bool
	}{
		{
			path: "m/44'/60'/0'/0/0",
			expected: []hdwallet.PathComponent{
				{Index: 44, Hardened: true},
				{Index: 60, Hardened: true},
				{Index: 0, Hardened: true},
				{Index: 0, Hardened: false},
				{Index: 0, Hardened: false},
			},
		},
		{
			path: "m/84'/0'/0'/0/5",
			expected: []hdwallet.PathComponent{
				{Index: 84, Hardened: true},
				{Index: 0, Hardened: true},
				{Index: 0, Hardened: true},
				{Index: 0, Hardened: false},
				{Index: 5, Hardened: false},
			},
		},
		{
			path: "m/44'/501'/0'",
			expected: []hdwallet.PathComponent{
				{Index: 44, Hardened: true},
				{Index: 501, Hardened: true},
				{Index: 0, Hardened: true},
			},
		},
		{
			path:    "invalid",
			wantErr: true,
		},
		{
			path:    "44'/0'/0'",
			wantErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.path, func(t *testing.T) {
			components, err := hdwallet.ParseDerivationPath(tc.path)
			
			if tc.wantErr {
				if err == nil {
					t.Errorf("Expected error for path %s", tc.path)
				}
				return
			}
			
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}
			
			if len(components) != len(tc.expected) {
				t.Fatalf("Expected %d components, got %d", len(tc.expected), len(components))
			}
			
			for i, exp := range tc.expected {
				if components[i].Index != exp.Index {
					t.Errorf("Component %d: expected index %d, got %d", i, exp.Index, components[i].Index)
				}
				if components[i].Hardened != exp.Hardened {
					t.Errorf("Component %d: expected hardened=%v, got %v", i, exp.Hardened, components[i].Hardened)
				}
			}
		})
	}
}

func TestPathToString(t *testing.T) {
	components := []hdwallet.PathComponent{
		{Index: 44, Hardened: true},
		{Index: 60, Hardened: true},
		{Index: 0, Hardened: true},
		{Index: 0, Hardened: false},
		{Index: 0, Hardened: false},
	}
	
	result := hdwallet.PathToString(components)
	expected := "m/44'/60'/0'/0/0"
	
	if result != expected {
		t.Errorf("PathToString = %s, want %s", result, expected)
	}
}

func TestBitcoinCustomPath(t *testing.T) {
	wallet, err := hdwallet.NewFromMnemonic(testMnemonic)
	if err != nil {
		t.Fatalf("Failed to create wallet: %v", err)
	}

	// Test custom legacy path
	gen, err := networks.BitcoinCustomPath("m/44'/0'/0'/0/0")
	if err != nil {
		t.Fatalf("Failed to create custom generator: %v", err)
	}

	w, err := wallet.Generate(gen, 0)
	if err != nil {
		t.Fatalf("Failed to generate wallet: %v", err)
	}

	if !strings.HasPrefix(w.Address, "1") {
		t.Errorf("Expected legacy address starting with 1, got %s", w.Address)
	}

	if w.Path != "m/44'/0'/0'/0/0" {
		t.Errorf("Expected path m/44'/0'/0'/0/0, got %s", w.Path)
	}
}

func TestEthereumCustomPath(t *testing.T) {
	wallet, err := hdwallet.NewFromMnemonic(testMnemonic)
	if err != nil {
		t.Fatalf("Failed to create wallet: %v", err)
	}

	gen, err := networks.EthereumCustomPath("m/44'/60'/0'/0/0")
	if err != nil {
		t.Fatalf("Failed to create custom generator: %v", err)
	}

	w, err := wallet.Generate(gen, 0)
	if err != nil {
		t.Fatalf("Failed to generate wallet: %v", err)
	}

	if !strings.HasPrefix(w.Address, "0x") {
		t.Errorf("Expected Ethereum address starting with 0x, got %s", w.Address)
	}
}

func TestSolanaCustomPath(t *testing.T) {
	wallet, err := hdwallet.NewFromMnemonic(testMnemonic)
	if err != nil {
		t.Fatalf("Failed to create wallet: %v", err)
	}

	// Valid hardened path
	gen, err := networks.SolanaCustomPath("m/44'/501'/0'/0'")
	if err != nil {
		t.Fatalf("Failed to create custom generator: %v", err)
	}

	w, err := wallet.Generate(gen, 0)
	if err != nil {
		t.Fatalf("Failed to generate wallet: %v", err)
	}

	if len(w.Address) < 32 {
		t.Errorf("Solana address too short: %s", w.Address)
	}

	// Invalid non-hardened path should fail
	_, err = networks.SolanaCustomPath("m/44'/501'/0/0")
	if err == nil {
		t.Error("Expected error for non-hardened Solana path")
	}
}

func TestTronCustomPath(t *testing.T) {
	wallet, err := hdwallet.NewFromMnemonic(testMnemonic)
	if err != nil {
		t.Fatalf("Failed to create wallet: %v", err)
	}

	gen, err := networks.TronCustomPath("m/44'/195'/0'/0/0")
	if err != nil {
		t.Fatalf("Failed to create custom generator: %v", err)
	}

	w, err := wallet.Generate(gen, 0)
	if err != nil {
		t.Fatalf("Failed to generate wallet: %v", err)
	}

	if !strings.HasPrefix(w.Address, "T") {
		t.Errorf("Expected Tron address starting with T, got %s", w.Address)
	}
}

// ============================================================================
// Bitcoin Taproot Tests
// ============================================================================

func TestBitcoinTaproot(t *testing.T) {
	wallet, err := hdwallet.NewFromMnemonic(testMnemonic)
	if err != nil {
		t.Fatalf("Failed to create wallet: %v", err)
	}

	info, err := wallet.Generate(networks.BitcoinTaproot(), 0)
	if err != nil {
		t.Fatalf("Failed to generate Bitcoin Taproot wallet: %v", err)
	}

	// Taproot addresses start with bc1p
	if !strings.HasPrefix(info.Address, "bc1p") {
		t.Errorf("Bitcoin Taproot address should start with bc1p, got: %s", info.Address)
	}

	if info.Path != "m/86'/0'/0'/0/0" {
		t.Errorf("Path mismatch: got %s, want m/86'/0'/0'/0/0", info.Path)
	}

	if info.Version != "taproot" {
		t.Errorf("Version should be 'taproot', got: %s", info.Version)
	}
}

func TestBitcoinSegWitCompat(t *testing.T) {
	wallet, err := hdwallet.NewFromMnemonic(testMnemonic)
	if err != nil {
		t.Fatalf("Failed to create wallet: %v", err)
	}

	info, err := wallet.Generate(networks.BitcoinSegWitCompat(), 0)
	if err != nil {
		t.Fatalf("Failed to generate Bitcoin SegWit-compat wallet: %v", err)
	}

	// SegWit-compat addresses start with 3
	if !strings.HasPrefix(info.Address, "3") {
		t.Errorf("Bitcoin SegWit-compat address should start with 3, got: %s", info.Address)
	}

	if info.Path != "m/49'/0'/0'/0/0" {
		t.Errorf("Path mismatch: got %s, want m/49'/0'/0'/0/0", info.Path)
	}
}

func TestLitecoinSegWitCompat(t *testing.T) {
	wallet, err := hdwallet.NewFromMnemonic(testMnemonic)
	if err != nil {
		t.Fatalf("Failed to create wallet: %v", err)
	}

	info, err := wallet.Generate(networks.LitecoinSegWitCompat(), 0)
	if err != nil {
		t.Fatalf("Failed to generate Litecoin SegWit-compat wallet: %v", err)
	}

	// Litecoin SegWit-compat addresses start with M
	if !strings.HasPrefix(info.Address, "M") {
		t.Errorf("Litecoin SegWit-compat address should start with M, got: %s", info.Address)
	}

	if info.Path != "m/49'/2'/0'/0/0" {
		t.Errorf("Path mismatch: got %s, want m/49'/2'/0'/0/0", info.Path)
	}
}

// ============================================================================
// New Chain Tests
// ============================================================================

func TestRipple(t *testing.T) {
	wallet, err := hdwallet.NewFromMnemonic(testMnemonic)
	if err != nil {
		t.Fatalf("Failed to create wallet: %v", err)
	}

	info, err := wallet.Generate(networks.Ripple(), 0)
	if err != nil {
		t.Fatalf("Failed to generate Ripple wallet: %v", err)
	}

	// XRP addresses start with 'r'
	if len(info.Address) == 0 || info.Address[0] != 'r' {
		t.Errorf("Ripple address should start with 'r', got: %s", info.Address)
	}

	// XRP addresses are typically 25-35 characters
	if len(info.Address) < 25 || len(info.Address) > 35 {
		t.Errorf("Invalid Ripple address length: %d (%s)", len(info.Address), info.Address)
	}

	if info.Path != "m/44'/144'/0'/0/0" {
		t.Errorf("Path mismatch: got %s, want m/44'/144'/0'/0/0", info.Path)
	}

	if info.Network != "xrp" {
		t.Errorf("Network should be 'xrp', got: %s", info.Network)
	}
}

func TestDash(t *testing.T) {
	wallet, err := hdwallet.NewFromMnemonic(testMnemonic)
	if err != nil {
		t.Fatalf("Failed to create wallet: %v", err)
	}

	info, err := wallet.Generate(networks.Dash(), 0)
	if err != nil {
		t.Fatalf("Failed to generate Dash wallet: %v", err)
	}

	// Dash addresses start with 'X'
	if len(info.Address) == 0 || info.Address[0] != 'X' {
		t.Errorf("Dash address should start with 'X', got: %s", info.Address)
	}

	if info.Path != "m/44'/5'/0'/0/0" {
		t.Errorf("Path mismatch: got %s, want m/44'/5'/0'/0/0", info.Path)
	}

	if info.Network != "dash" {
		t.Errorf("Network should be 'dash', got: %s", info.Network)
	}
}

func TestZcash(t *testing.T) {
	wallet, err := hdwallet.NewFromMnemonic(testMnemonic)
	if err != nil {
		t.Fatalf("Failed to create wallet: %v", err)
	}

	info, err := wallet.Generate(networks.Zcash(), 0)
	if err != nil {
		t.Fatalf("Failed to generate Zcash wallet: %v", err)
	}

	// Zcash transparent addresses start with 't1'
	if !strings.HasPrefix(info.Address, "t1") {
		t.Errorf("Zcash transparent address should start with 't1', got: %s", info.Address)
	}

	if info.Path != "m/44'/133'/0'/0/0" {
		t.Errorf("Path mismatch: got %s, want m/44'/133'/0'/0/0", info.Path)
	}

	if info.Network != "zec" {
		t.Errorf("Network should be 'zec', got: %s", info.Network)
	}

	if info.Version != "transparent" {
		t.Errorf("Version should be 'transparent', got: %s", info.Version)
	}
}

func TestStellar(t *testing.T) {
	wallet, err := hdwallet.NewFromMnemonic(testMnemonic)
	if err != nil {
		t.Fatalf("Failed to create wallet: %v", err)
	}

	info, err := wallet.Generate(networks.Stellar(), 0)
	if err != nil {
		t.Fatalf("Failed to generate Stellar wallet: %v", err)
	}

	// Stellar addresses start with 'G'
	if len(info.Address) == 0 || info.Address[0] != 'G' {
		t.Errorf("Stellar address should start with 'G', got: %s", info.Address)
	}

	// Stellar addresses are 56 characters
	if len(info.Address) != 56 {
		t.Errorf("Stellar address should be 56 chars, got %d: %s", len(info.Address), info.Address)
	}

	// Secret key starts with 'S'
	if len(info.PrivateKey) == 0 || info.PrivateKey[0] != 'S' {
		t.Errorf("Stellar secret should start with 'S', got: %s", info.PrivateKey)
	}

	if info.Path != "m/44'/148'/0'" {
		t.Errorf("Path mismatch: got %s, want m/44'/148'/0'", info.Path)
	}

	if info.Network != "xlm" {
		t.Errorf("Network should be 'xlm', got: %s", info.Network)
	}
}

func TestPolkadot(t *testing.T) {
	wallet, err := hdwallet.NewFromMnemonic(testMnemonic)
	if err != nil {
		t.Fatalf("Failed to create wallet: %v", err)
	}

	info, err := wallet.Generate(networks.Polkadot(), 0)
	if err != nil {
		t.Fatalf("Failed to generate Polkadot wallet: %v", err)
	}

	// Polkadot addresses start with '1' (SS58 prefix 0)
	if len(info.Address) == 0 || info.Address[0] != '1' {
		t.Errorf("Polkadot address should start with '1', got: %s", info.Address)
	}

	// Polkadot addresses are typically 47-48 characters
	if len(info.Address) < 46 || len(info.Address) > 50 {
		t.Errorf("Invalid Polkadot address length: %d (%s)", len(info.Address), info.Address)
	}

	if info.Path != "m/44'/354'/0'/0'/0'" {
		t.Errorf("Path mismatch: got %s, want m/44'/354'/0'/0'/0'", info.Path)
	}

	if info.Network != "dot" {
		t.Errorf("Network should be 'dot', got: %s", info.Network)
	}

	// Public key should be 32 bytes (64 hex chars)
	if len(info.PublicKey) != 64 {
		t.Errorf("Polkadot public key should be 64 hex chars, got %d", len(info.PublicKey))
	}
}

func TestSUI(t *testing.T) {
	wallet, err := hdwallet.NewFromMnemonic(testMnemonic)
	if err != nil {
		t.Fatalf("Failed to create wallet: %v", err)
	}

	info, err := wallet.Generate(networks.SUI(), 0)
	if err != nil {
		t.Fatalf("Failed to generate SUI wallet: %v", err)
	}

	// SUI addresses start with '0x'
	if !strings.HasPrefix(info.Address, "0x") {
		t.Errorf("SUI address should start with '0x', got: %s", info.Address)
	}

	// SUI addresses are 66 chars (0x + 64 hex chars = 32 bytes)
	if len(info.Address) != 66 {
		t.Errorf("SUI address should be 66 chars, got %d: %s", len(info.Address), info.Address)
	}

	if info.Path != "m/44'/784'/0'/0'/0'" {
		t.Errorf("Path mismatch: got %s, want m/44'/784'/0'/0'/0'", info.Path)
	}

	if info.Network != "sui" {
		t.Errorf("Network should be 'sui', got: %s", info.Network)
	}

	// Public key should be 32 bytes (64 hex chars)
	if len(info.PublicKey) != 64 {
		t.Errorf("SUI public key should be 64 hex chars, got %d", len(info.PublicKey))
	}
}

func TestMonero(t *testing.T) {
	wallet, err := hdwallet.NewFromMnemonic(testMnemonic)
	if err != nil {
		t.Fatalf("Failed to create wallet: %v", err)
	}

	info, err := wallet.Generate(networks.Monero(), 0)
	if err != nil {
		t.Fatalf("Failed to generate Monero wallet: %v", err)
	}

	// Monero addresses start with '4' (mainnet)
	if len(info.Address) == 0 || info.Address[0] != '4' {
		t.Errorf("Monero address should start with '4', got: %s", info.Address)
	}

	// Monero addresses are 95 characters
	if len(info.Address) != 95 {
		t.Errorf("Monero address should be 95 chars, got %d: %s", len(info.Address), info.Address)
	}

	if info.Path != "m/44'/128'/0'" {
		t.Errorf("Path mismatch: got %s, want m/44'/128'/0'", info.Path)
	}

	if info.Network != "xmr" {
		t.Errorf("Network should be 'xmr', got: %s", info.Network)
	}

	// Version should contain view key
	if !strings.HasPrefix(info.Version, "view_key:") {
		t.Errorf("Version should contain view_key, got: %s", info.Version)
	}
}

// ============================================================================
// Multiple Address Generation for New Chains
// ============================================================================

func TestGenerateMultipleNewChains(t *testing.T) {
	wallet, err := hdwallet.NewFromMnemonic(testMnemonic)
	if err != nil {
		t.Fatalf("Failed to create wallet: %v", err)
	}

	generators := []struct {
		name string
		gen  hdwallet.Generator
	}{
		{"Ripple", networks.Ripple()},
		{"Dash", networks.Dash()},
		{"Zcash", networks.Zcash()},
		{"Stellar", networks.Stellar()},
		{"Polkadot", networks.Polkadot()},
		{"SUI", networks.SUI()},
		{"Monero", networks.Monero()},
		{"BitcoinTaproot", networks.BitcoinTaproot()},
	}

	for _, g := range generators {
		t.Run(g.name, func(t *testing.T) {
			wallets, err := wallet.GenerateMultiple(g.gen, 3)
			if err != nil {
				t.Fatalf("Failed to generate multiple %s wallets: %v", g.name, err)
			}

			if len(wallets) != 3 {
				t.Errorf("Expected 3 wallets, got %d", len(wallets))
			}

			// Check all addresses are unique
			addresses := make(map[string]bool)
			for _, w := range wallets {
				if addresses[w.Address] {
					t.Errorf("Duplicate %s address found: %s", g.name, w.Address)
				}
				addresses[w.Address] = true
			}
		})
	}
}

// ============================================================================
// Custom Path Tests for New Chains
// ============================================================================

func TestRippleCustomPath(t *testing.T) {
	wallet, err := hdwallet.NewFromMnemonic(testMnemonic)
	if err != nil {
		t.Fatalf("Failed to create wallet: %v", err)
	}

	gen, err := networks.RippleCustomPath("m/44'/144'/0'/0/0")
	if err != nil {
		t.Fatalf("Failed to create custom generator: %v", err)
	}

	w, err := wallet.Generate(gen, 0)
	if err != nil {
		t.Fatalf("Failed to generate wallet: %v", err)
	}

	if w.Address[0] != 'r' {
		t.Errorf("Expected Ripple address starting with r, got %s", w.Address)
	}
}

func TestDashCustomPath(t *testing.T) {
	wallet, err := hdwallet.NewFromMnemonic(testMnemonic)
	if err != nil {
		t.Fatalf("Failed to create wallet: %v", err)
	}

	gen, err := networks.DashCustomPath("m/44'/5'/0'/0/0")
	if err != nil {
		t.Fatalf("Failed to create custom generator: %v", err)
	}

	w, err := wallet.Generate(gen, 0)
	if err != nil {
		t.Fatalf("Failed to generate wallet: %v", err)
	}

	if len(w.Address) == 0 {
		t.Error("Dash custom path returned empty address")
	}
}

func TestZcashCustomPath(t *testing.T) {
	wallet, err := hdwallet.NewFromMnemonic(testMnemonic)
	if err != nil {
		t.Fatalf("Failed to create wallet: %v", err)
	}

	gen, err := networks.ZcashCustomPath("m/44'/133'/0'/0/0")
	if err != nil {
		t.Fatalf("Failed to create custom generator: %v", err)
	}

	w, err := wallet.Generate(gen, 0)
	if err != nil {
		t.Fatalf("Failed to generate wallet: %v", err)
	}

	if !strings.HasPrefix(w.Address, "t1") {
		t.Errorf("Expected Zcash address starting with t1, got %s", w.Address)
	}
}

func TestStellarCustomPath(t *testing.T) {
	wallet, err := hdwallet.NewFromMnemonic(testMnemonic)
	if err != nil {
		t.Fatalf("Failed to create wallet: %v", err)
	}

	gen, err := networks.StellarCustomPath("m/44'/148'/0'")
	if err != nil {
		t.Fatalf("Failed to create custom generator: %v", err)
	}

	w, err := wallet.Generate(gen, 0)
	if err != nil {
		t.Fatalf("Failed to generate wallet: %v", err)
	}

	if w.Address[0] != 'G' {
		t.Errorf("Expected Stellar address starting with G, got %s", w.Address)
	}

	// Non-hardened path should fail
	_, err = networks.StellarCustomPath("m/44'/148'/0")
	if err == nil {
		t.Error("Expected error for non-hardened Stellar path")
	}
}

func TestPolkadotCustomPath(t *testing.T) {
	wallet, err := hdwallet.NewFromMnemonic(testMnemonic)
	if err != nil {
		t.Fatalf("Failed to create wallet: %v", err)
	}

	gen, err := networks.PolkadotCustomPath("m/44'/354'/0'/0'/0'")
	if err != nil {
		t.Fatalf("Failed to create custom generator: %v", err)
	}

	w, err := wallet.Generate(gen, 0)
	if err != nil {
		t.Fatalf("Failed to generate wallet: %v", err)
	}

	if w.Address[0] != '1' {
		t.Errorf("Expected Polkadot address starting with 1, got %s", w.Address)
	}

	// Non-hardened path should fail
	_, err = networks.PolkadotCustomPath("m/44'/354'/0")
	if err == nil {
		t.Error("Expected error for non-hardened Polkadot path")
	}
}

func TestSUICustomPath(t *testing.T) {
	wallet, err := hdwallet.NewFromMnemonic(testMnemonic)
	if err != nil {
		t.Fatalf("Failed to create wallet: %v", err)
	}

	gen, err := networks.SUICustomPath("m/44'/784'/0'/0'/0'")
	if err != nil {
		t.Fatalf("Failed to create custom generator: %v", err)
	}

	w, err := wallet.Generate(gen, 0)
	if err != nil {
		t.Fatalf("Failed to generate wallet: %v", err)
	}

	if !strings.HasPrefix(w.Address, "0x") {
		t.Errorf("Expected SUI address starting with 0x, got %s", w.Address)
	}

	// Non-hardened path should fail
	_, err = networks.SUICustomPath("m/44'/784'/0")
	if err == nil {
		t.Error("Expected error for non-hardened SUI path")
	}
}

func TestBitcoinCashCustomPath(t *testing.T) {
	wallet, err := hdwallet.NewFromMnemonic(testMnemonic)
	if err != nil {
		t.Fatalf("Failed to create wallet: %v", err)
	}

	gen, err := networks.BitcoinCashCustomPath("m/44'/145'/0'/0/0")
	if err != nil {
		t.Fatalf("Failed to create custom generator: %v", err)
	}

	w, err := wallet.Generate(gen, 0)
	if err != nil {
		t.Fatalf("Failed to generate wallet: %v", err)
	}

	if !strings.HasPrefix(w.Address, "bitcoincash:") {
		t.Errorf("Expected BCH CashAddr format, got %s", w.Address)
	}
}

func TestBitcoinTaprootCustomPath(t *testing.T) {
	wallet, err := hdwallet.NewFromMnemonic(testMnemonic)
	if err != nil {
		t.Fatalf("Failed to create wallet: %v", err)
	}

	gen, err := networks.BitcoinCustomPath("m/86'/0'/0'/0/0")
	if err != nil {
		t.Fatalf("Failed to create custom generator: %v", err)
	}

	w, err := wallet.Generate(gen, 0)
	if err != nil {
		t.Fatalf("Failed to generate wallet: %v", err)
	}

	if !strings.HasPrefix(w.Address, "bc1p") {
		t.Errorf("Expected Taproot address starting with bc1p, got %s", w.Address)
	}

	if w.Version != "taproot" {
		t.Errorf("Expected version 'taproot', got %s", w.Version)
	}
}

// ============================================================================
// SS58 Encoding Tests
// ============================================================================

func TestSS58Encode(t *testing.T) {
	// Test with a known public key
	wallet, err := hdwallet.NewFromMnemonic(testMnemonic)
	if err != nil {
		t.Fatalf("Failed to create wallet: %v", err)
	}

	info, err := wallet.Generate(networks.Polkadot(), 0)
	if err != nil {
		t.Fatalf("Failed to generate Polkadot wallet: %v", err)
	}

	// Verify address is not empty and starts with expected prefix
	if len(info.Address) == 0 {
		t.Error("SS58 encoded address is empty")
	}

	// Verify roundtrip
	network, pubKey, err := encoding.SS58Decode(info.Address)
	if err != nil {
		t.Fatalf("SS58Decode error: %v", err)
	}

	if network != 0 {
		t.Errorf("Expected network prefix 0, got %d", network)
	}

	if len(pubKey) != 32 {
		t.Errorf("Expected 32-byte public key, got %d bytes", len(pubKey))
	}
}
