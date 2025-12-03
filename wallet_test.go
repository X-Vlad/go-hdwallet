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
