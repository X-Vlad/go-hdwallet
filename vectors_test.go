package hdwallet_test

import (
	"encoding/hex"
	"errors"
	"strings"
	"testing"

	"github.com/X-Vlad/go-bip39"
	"github.com/X-Vlad/go-bip39/wordlists"
	"github.com/X-Vlad/go-hdwallet"
	"github.com/X-Vlad/go-hdwallet/encoding"
	"github.com/X-Vlad/go-hdwallet/networks"
	"golang.org/x/text/unicode/norm"
)

type customFunc func(string) (*networks.CustomPathGenerator, error)

// Published addresses, not values copied from this library's own output.
func TestKnownAddresses(t *testing.T) {
	const (
		// SEP-0005 test 1
		stellarMnemonic = "illness spike retreat truth genius clock brain pass fit cave bargain toe"
		// Sui SDK test vector
		suiMnemonic = "film crazy soon outside stand loop subway crumble thrive popular green nuclear struggle pistol arm wife phrase warfare march wheat nephew ask sunny firm"
		// Aptos SDK test vector
		aptosMnemonic = "shoot island position soft burden budget tooth cruel issue economy destroy above"
	)

	tests := []struct {
		name     string
		mnemonic string
		gen      hdwallet.Generator
		custom   customFunc
		path     string
		address  string
		private  string
	}{
		{"btc legacy", testMnemonic, networks.BitcoinLegacy(), networks.BitcoinCustomPath, "m/44'/0'/0'/0/0", "1LqBGSKuX5yYUonjxT5qGfpUsXKYYWeabA", ""},
		{"btc segwit", testMnemonic, networks.Bitcoin(), networks.BitcoinCustomPath, "m/84'/0'/0'/0/0", "bc1qcr8te4kr609gcawutmrza0j4xv80jy8z306fyu", ""},
		{"btc compat", testMnemonic, networks.BitcoinSegWitCompat(), networks.BitcoinCustomPath, "m/49'/0'/0'/0/0", "37VucYSaXLCAsxYyAPfbSi9eh4iEcbShgf", ""},
		{"btc taproot", testMnemonic, networks.BitcoinTaproot(), networks.BitcoinCustomPath, "m/86'/0'/0'/0/0", "bc1p5cyxnuxmeuwuvkwfem96lqzszd02n6xdcjrs20cac6yqjjwudpxqkedrcr", ""},
		{"ltc segwit", testMnemonic, networks.Litecoin(), networks.LitecoinCustomPath, "m/84'/2'/0'/0/0", "ltc1qjmxnz78nmc8nq77wuxh25n2es7rzm5c2rkk4wh", ""},
		{"ltc legacy", testMnemonic, networks.LitecoinLegacy(), networks.LitecoinCustomPath, "m/44'/2'/0'/0/0", "LUWPbpM43E2p7ZSh8cyTBEkvpHmr3cB8Ez", ""},
		{"ltc compat", testMnemonic, networks.LitecoinSegWitCompat(), networks.LitecoinCustomPath, "m/49'/2'/0'/0/0", "M7wtsL7wSHDBJVMWWhtQfTMSYYkyooAAXM", ""},
		{"doge", testMnemonic, networks.Dogecoin(), networks.DogecoinCustomPath, "m/44'/3'/0'/0/0", "DBus3bamQjgJULBJtYXpEzDWQRwF5iwxgC", ""},
		{"dash", testMnemonic, networks.Dash(), networks.DashCustomPath, "m/44'/5'/0'/0/0", "XoJA8qE3N2Y3jMLEtZ3vcN42qseZ8LvFf5", ""},
		{"zcash", testMnemonic, networks.Zcash(), networks.ZcashCustomPath, "m/44'/133'/0'/0/0", "t1XVXWCvpMgBvUaed4XDqWtgQgJSu1Ghz7F", ""},
		{"bch", testMnemonic, networks.BitcoinCash(), networks.BitcoinCashCustomPath, "m/44'/145'/0'/0/0", "bitcoincash:qqyx49mu0kkn9ftfj6hje6g2wfer34yfnq5tahq3q6", ""},
		{"eth", testMnemonic, networks.Ethereum(), networks.EthereumCustomPath, "m/44'/60'/0'/0/0", "0x9858EfFD232B4033E47d90003D41EC34EcaEda94", ""},
		{"tron", testMnemonic, networks.Tron(), networks.TronCustomPath, "m/44'/195'/0'/0/0", "TUEZSdKsoDHQMeZwihtdoBiN46zxhGWYdH", ""},
		{"xrp", testMnemonic, networks.Ripple(), networks.RippleCustomPath, "m/44'/144'/0'/0/0", "rHsMGQEkVNJmpGWs8XUBoTBiAAbwxZN5v3", ""},
		{"cosmos", testMnemonic, networks.Cosmos(), networks.CosmosCustomPath, "m/44'/118'/0'/0/0", "cosmos19rl4cm2hmr8afy4kldpxz3fka4jguq0auqdal4", ""},
		{"solana phantom", testMnemonic, networks.Solana(), networks.SolanaCustomPath, "m/44'/501'/0'/0'", "HAgk14JpMQLgt6rVgv7cBQFJWFto5Dqxi472uT3DKpqk", ""},
		{"solana trust", testMnemonic, networks.SolanaTrustWallet(), networks.SolanaCustomPath, "m/44'/501'/0'", "GjJyeC1r2RgkuoCWMyPYkCWSGSGLcz266EaAkLA27AhL", ""},
		{"stellar", stellarMnemonic, networks.Stellar(), networks.StellarCustomPath, "m/44'/148'/0'", "GDRXE2BQUC3AZNPVFSCEZ76NJ3WWL25FYFK6RGZGIEKWE4SOOHSUJUJ6", "SBGWSG6BTNCKCOB3DIFBGCVMUPQFYPA2G4O34RMTB343OYPXU5DJDVMN"},
		{"sui", suiMnemonic, networks.SUI(), networks.SUICustomPath, "m/44'/784'/0'/0'/0'", "0xa2d14fad60c56049ecf75246a481934691214ce413e6a8ae2fe6834c173a6133", ""},
		{"aptos", aptosMnemonic, networks.Aptos(), networks.AptosCustomPath, "m/44'/637'/0'/0'/0'", "0x07968dab936c1bad187c60ce4082f307d030d780e91e694ae03aef16aba73f30", "5d996aa76b3212142792d9130796cd2e11e3c445a93118c08414df4f66bc60ec"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w, err := hdwallet.NewFromMnemonic(tc.mnemonic)
			if err != nil {
				t.Fatal(err)
			}
			custom, err := tc.custom(tc.path)
			if err != nil {
				t.Fatal(err)
			}
			for _, gen := range []hdwallet.Generator{tc.gen, custom} {
				info, err := w.Generate(gen, 0)
				if err != nil {
					t.Fatal(err)
				}
				if info.Address != tc.address {
					t.Errorf("%T address = %s, want %s", gen, info.Address, tc.address)
				}
				if info.Path != tc.path {
					t.Errorf("%T path = %s, want %s", gen, info.Path, tc.path)
				}
				if tc.private != "" && info.PrivateKey != tc.private {
					t.Errorf("%T private key mismatch", gen)
				}
			}
		})
	}
}

// Addresses from Trust Wallet Core, CoinAddressDerivationTests.swift
func TestTrustWalletVectors(t *testing.T) {
	w, err := hdwallet.NewFromMnemonic("shoot island position soft burden budget tooth cruel issue economy destroy above")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		gen     hdwallet.Generator
		address string
	}{
		{networks.Bitcoin(), "bc1quvuarfksewfeuevuc6tn0kfyptgjvwsvrprk9d"},
		{networks.Litecoin(), "ltc1qhd8fxxp2dx3vsmpac43z6ev0kllm4n53t5sk0u"},
		{networks.Dogecoin(), "DJRFZNg8jkUtjcpo2zJd92FUAzwRjitw6f"},
		{networks.Dash(), "XqHiz8EXYbTAtBEYs4pWTHh7ipEDQcNQeT"},
		{networks.Zcash(), "t1YYnByMzdGhQv3W3rnjHMrJs6HH4Y231gy"},
		{networks.BitcoinCash(), "bitcoincash:qpzl3jxkzgvfd9flnd26leud5duv795fnv7vuaha70"},
		{networks.Tron(), "TQ5NMqJjhpQGK7YJbESKtNCo86PJ89ujio"},
		{networks.Ripple(), "rPwE3gChNKtZ1mhH3Ko8YFGqKmGRWLWXV3"},
		{networks.Cosmos(), "cosmos142j9u5eaduzd7faumygud6ruhdwme98qsy2ekn"},
		{networks.SolanaTrustWallet(), "2bUBiBNZyD29gP1oV6de7nxowMLoDBtopMMTGgMvjG5m"},
		{networks.Stellar(), "GA3H6I4C5XUBYGVB66KXR27JV5KS3APSTKRUWOIXZ5MVWZKVTLXWKZ2P"},
		{networks.PolkadotTrustWallet(), "13nN6BGAoJwd7Nw1XxeBCx5YcBXuYnL94Mh7i3xBprqVSsFk"},
		{networks.Kusama(), "G9xV2EatmrjRC1FLPexc3ddqNRRzCsAdURU8RFiAAJX6ppY"},
		{networks.TONTrustWallet(), "UQDgEMqToTacHic7SnvnPFmvceG5auFkCcAw0mSCvzvKUaT4"},
		{networks.Aptos(), "0x07968dab936c1bad187c60ce4082f307d030d780e91e694ae03aef16aba73f30"},
		{networks.SUI(), "0xada112cfb90b44ba889cc5d39ac2bf46281e4a91f7919c693bcd9b8323e81ed2"},
	} {
		info, err := w.Generate(tc.gen, 0)
		if err != nil {
			t.Fatal(err)
		}
		if info.Address != tc.address {
			t.Errorf("%s = %s, want %s", tc.gen.Network(), info.Address, tc.address)
		}
	}
}

// Addresses from trezor-firmware, tests/device_tests/monero/test_getaddress.py
func TestMoneroTrezorVectors(t *testing.T) {
	w, err := hdwallet.NewFromMnemonic("alcohol woman abuse must during monitor noble actual mixed trade anger aisle")
	if err != nil {
		t.Fatal(err)
	}
	wallets, err := w.GenerateMultiple(networks.Monero(), 3)
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []string{
		"4Ahp23WfMrMFK3wYL2hLWQFGt87ZTeRkufS6JoQZu6MEFDokAQeGWmu9MA3GFq1yVLSJQbKJqVAn9F9DLYGpRzRAEXqAXKM",
		"44iAazhoAkv5a5RqLNVyh82a1n3ceNggmN4Ho7bUBJ14WkEVR8uFTe9f7v5rNnJ2kEbVXxfXiRzsD5Jtc6NvBi4D6WNHPie",
		"47ejhmbZ4wHUhXaqA4b7PN667oPMkokf4ZkNdWrMSPy9TNaLVr7vLqVUQHh2MnmaAEiyrvLsX8xUf99q3j1iAeMV8YvSFcH",
	} {
		if wallets[i].Address != want {
			t.Errorf("index %d = %s, want %s", i, wallets[i].Address, want)
		}
	}
}

// Keys from the subkey README and the Substrate / polkadot.js development accounts
func TestPolkadotNativeVectors(t *testing.T) {
	const devPhrase = "bottom drive obey lake curtain smoke basket hold race lonely fit walk"
	for _, tc := range []struct{ mnemonic, password, path, public, secret string }{
		{"hotel forest jar hover kite book view eight stuff angle legend defense", "", "", "fec70cfbf1977c6965b5af10a4534a6a35d548eb14580594d0bc543286892515", "a05c75731970cc7868a2fb7cb577353cd5b31f62dccced92c441acd8fee0c92d"},
		{"soup lyrics media market way crouch elevator put moon useful question wide", "extra_secret", "", "f6a233c3e1de1a2ae0486100b460b3ce3d7231ddfe9dadabbd35ab968c70905d", "e7cfd179d6537a676cb94bac3b5c5c9cb1550e846ac4541040d077dfbac2e7fd"},
		{devPhrase, "", "//Alice", "d43593c715fdd31c61141abd04a99fd6822c8558854ccde39a5684e7a56da27d", ""},
		{devPhrase, "", "//Alice//stash", "be5ddb1579b72e84524fc29e78609e3caf42e85aa118ebfe0b0ad404b5bdd25f", ""},
		{devPhrase, "", "//Bob", "8eaf04151687736326c9fea17e25fc5287613693c912909cb226aa4794f26a48", ""},
	} {
		w, err := hdwallet.NewFromMnemonicWithPassword(tc.mnemonic, tc.password)
		if err != nil {
			t.Fatal(err)
		}
		gen, err := networks.PolkadotNativeCustomPath(tc.path)
		if err != nil {
			t.Fatal(err)
		}
		info, err := w.Generate(gen, 0)
		if err != nil {
			t.Fatal(err)
		}
		if info.PublicKey != tc.public || info.Path != tc.path {
			t.Errorf("%q: public key %s at %q, want %s", tc.path, info.PublicKey, info.Path, tc.public)
		}
		if tc.secret != "" && info.PrivateKey != tc.secret {
			t.Errorf("%q: secret seed mismatch", tc.path)
		}
	}
}

func TestPolkadotNative(t *testing.T) {
	w, err := hdwallet.NewFromMnemonic(testMnemonic)
	if err != nil {
		t.Fatal(err)
	}
	wallets, err := w.GenerateMultiple(networks.PolkadotNative(), 3)
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []string{"", "//1", "//2"} {
		if wallets[i].Path != want {
			t.Errorf("index %d path = %q, want %q", i, wallets[i].Path, want)
		}
	}
	trust, err := w.Generate(networks.Polkadot(), 0)
	if err != nil {
		t.Fatal(err)
	}
	if trust.Address == wallets[0].Address || wallets[0].Address == wallets[1].Address {
		t.Error("addresses must differ")
	}

	// the passphrase must reach mnemonic-based generators
	withPassword, err := hdwallet.NewFromMnemonicWithPassword(testMnemonic, "pw")
	if err != nil {
		t.Fatal(err)
	}
	other, err := withPassword.Generate(networks.PolkadotNative(), 0)
	if err != nil {
		t.Fatal(err)
	}
	if other.Address == wallets[0].Address {
		t.Error("passphrase is ignored")
	}

	if _, err := networks.PolkadotNative().Generate(w.Seed(), 0); err == nil {
		t.Error("expected error when only the seed is given")
	}
	for _, p := range []string{"Alice", "/Alice", "//", "//Alice/soft", "//Alice///password", "//" + strings.Repeat("x", 64)} {
		if _, err := networks.PolkadotNativeCustomPath(p); err == nil {
			t.Errorf("path %q accepted", p)
		}
	}
}

// A custom path at index N must give the same wallet as the standard generator at N.
func TestCustomPathIndex(t *testing.T) {
	w, err := hdwallet.NewFromMnemonic(testMnemonic)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		gen    hdwallet.Generator
		custom customFunc
		path   string
	}{
		{networks.Bitcoin(), networks.BitcoinCustomPath, "m/84'/0'/0'/0/0"},
		{networks.BitcoinTaproot(), networks.BitcoinCustomPath, "m/86'/0'/0'/0/0"},
		{networks.Litecoin(), networks.LitecoinCustomPath, "m/84'/2'/0'/0/0"},
		{networks.Dogecoin(), networks.DogecoinCustomPath, "m/44'/3'/0'/0/0"},
		{networks.Dash(), networks.DashCustomPath, "m/44'/5'/0'/0/0"},
		{networks.Zcash(), networks.ZcashCustomPath, "m/44'/133'/0'/0/0"},
		{networks.BitcoinCash(), networks.BitcoinCashCustomPath, "m/44'/145'/0'/0/0"},
		{networks.Ethereum(), networks.EthereumCustomPath, "m/44'/60'/0'/0/0"},
		{networks.Tron(), networks.TronCustomPath, "m/44'/195'/0'/0/0"},
		{networks.Ripple(), networks.RippleCustomPath, "m/44'/144'/0'/0/0"},
		{networks.ATOM(), networks.CosmosCustomPath, "m/44'/118'/0'/0/0"},
		{networks.Solana(), networks.SolanaCustomPath, "m/44'/501'/0'/0'"},
		{networks.SolanaTrustWallet(), networks.SolanaCustomPath, "m/44'/501'/0'"},
		{networks.Stellar(), networks.StellarCustomPath, "m/44'/148'/0'"},
		{networks.Polkadot(), networks.PolkadotCustomPath, "m/44'/354'/0'/0'/0'"},
		{networks.SUI(), networks.SUICustomPath, "m/44'/784'/0'/0'/0'"},
		{networks.APT(), networks.AptosCustomPath, "m/44'/637'/0'/0'/0'"},
	} {
		custom, err := tc.custom(tc.path)
		if err != nil {
			t.Fatal(err)
		}
		got, err := w.GenerateMultiple(custom, 4)
		if err != nil {
			t.Fatal(err)
		}
		want, err := w.GenerateMultiple(tc.gen, 4)
		if err != nil {
			t.Fatal(err)
		}
		for i := range want {
			if got[i].Address != want[i].Address || got[i].Path != want[i].Path {
				t.Errorf("%s index %d = %s (%s), want %s (%s)", tc.path, i, got[i].Address, got[i].Path, want[i].Address, want[i].Path)
			}
		}
	}

	for path, want := range map[string]string{
		"m/44'/60'/0'/0/5":  "m/44'/60'/0'/0/7",
		"m/44'/60'/0'/0":    "m/44'/60'/0'/2",
		"m/44'/60'/1'/0/0'": "m/44'/60'/1'/2/0'",
		"m/44'":             "m/46'",
	} {
		gen, err := networks.EthereumCustomPath(path)
		if err != nil {
			t.Fatal(err)
		}
		info, err := w.Generate(gen, 2)
		if err != nil {
			t.Fatal(err)
		}
		if info.Path != want {
			t.Errorf("%s at index 2 = %s, want %s", path, info.Path, want)
		}
	}
	for _, path := range []string{"m/", "m/44'/60'/0'/0/2147483647"} {
		gen, err := networks.EthereumCustomPath(path)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Generate(gen, 1); err == nil {
			t.Errorf("%s: expected error for index 1", path)
		}
	}
	if _, err := networks.AptosCustomPath("m/44'/637'/0'/0/0"); err == nil {
		t.Error("expected error for non-hardened Aptos path")
	}
}

func TestMnemonicErrors(t *testing.T) {
	for _, m := range []string{" " + testMnemonic, testMnemonic + " ", testMnemonic + "\n", strings.Replace(testMnemonic, " ", "  ", 1), strings.Replace(testMnemonic, " ", "\t", 1), strings.Replace(testMnemonic, " ", "\u00a0", 1)} {
		if _, err := hdwallet.NewFromMnemonic(m); !errors.Is(err, hdwallet.ErrMnemonicWhitespace) {
			t.Errorf("%q: error = %v, want ErrMnemonicWhitespace", m, err)
		}
	}
	for _, m := range []string{"", "abandon", testMnemonic + " about", strings.Replace(testMnemonic, "about", "abandon", 1), strings.Replace(testMnemonic, "about", "secretword", 1), strings.ToUpper(testMnemonic)} {
		_, err := hdwallet.NewFromMnemonic(m)
		if !errors.Is(err, hdwallet.ErrInvalidMnemonic) {
			t.Errorf("%q: error = %v, want ErrInvalidMnemonic", m, err)
		} else if strings.Contains(err.Error(), "secretword") {
			t.Errorf("error exposes a word of the phrase: %v", err)
		}
	}
}

func TestIndexOutOfRange(t *testing.T) {
	w, err := hdwallet.NewFromMnemonic(testMnemonic)
	if err != nil {
		t.Fatal(err)
	}
	for _, gen := range []hdwallet.Generator{networks.Ethereum(), networks.Solana()} {
		if _, err := w.Generate(gen, hdwallet.MaxIndex); err != nil {
			t.Errorf("%s: max index rejected: %v", gen.Network(), err)
		}
		if _, err := w.Generate(gen, hdwallet.MaxIndex+1); err == nil {
			t.Errorf("%s: expected error for index 2^31", gen.Network())
		}
	}
}

func TestParseDerivationPathRejects(t *testing.T) {
	for _, p := range []string{"m/2147483648'/0", "m/44'/2147483648", "m/44'//0", "m//44'", "m/-1", "m/'"} {
		if c, err := hdwallet.ParseDerivationPath(p); err == nil {
			t.Errorf("%s accepted as %s", p, hdwallet.PathToString(c))
		}
	}
	for _, p := range []string{"m/44'/0'/", "m/2147483647'", "m/44h/0H"} {
		if _, err := hdwallet.ParseDerivationPath(p); err != nil {
			t.Errorf("%s rejected: %v", p, err)
		}
	}
}

func TestSegWitPathOnNonSegWitChain(t *testing.T) {
	w, err := hdwallet.NewFromMnemonic(testMnemonic)
	if err != nil {
		t.Fatal(err)
	}
	for _, custom := range []customFunc{networks.DogecoinCustomPath, networks.DashCustomPath} {
		for _, p := range []string{"m/49'/3'/0'/0/0", "m/86'/3'/0'/0/0"} {
			gen, err := custom(p)
			if err != nil {
				t.Fatal(err)
			}
			if info, err := w.Generate(gen, 0); err == nil {
				t.Errorf("%s %s produced %s", gen.Network(), p, info.Address)
			}
		}
	}
}

func TestEncodingVectors(t *testing.T) {
	alice, _ := hex.DecodeString("d43593c715fdd31c61141abd04a99fd6822c8558854ccde39a5684e7a56da27d")
	for prefix, want := range map[byte]string{
		networks.SubstrateSS58Prefix: "5GrwvaEF5zXb26Fz9rcQpDWS57CtERHpNehXCPcNoHGKutQY",
		networks.PolkadotSS58Prefix:  "15oF4uVJwmo4TdGW7VfQxNLavjCXviqxT9S1MgbjMNHr6Sp5",
	} {
		if got, err := encoding.SS58Encode(alice, prefix); err != nil || got != want {
			t.Errorf("SS58Encode(%d) = %s, %v, want %s", prefix, got, err, want)
		}
	}
	if _, err := encoding.SS58Encode(alice, 64); err == nil {
		t.Error("SS58Encode: expected error for two-byte prefix")
	}

	hash, _ := hex.DecodeString("f5bf48b397dae70be82b3cca4793f8eb2b6cdac9")
	want := "bitcoincash:qr6m7j9njldwwzlg9v7v53unlr4jkmx6eylep8ekg2"
	if got, err := encoding.EncodeCashAddr("bitcoincash", encoding.CashAddrTypeP2PKH, hash); err != nil || got != want {
		t.Errorf("EncodeCashAddr = %s, %v, want %s", got, err, want)
	}
}

func TestDecodersReportErrors(t *testing.T) {
	if _, err := encoding.Base58Decode("0OIl"); err == nil {
		t.Error("Base58Decode: expected error for invalid characters")
	}
	if _, _, err := encoding.Base58CheckDecode("1LqBGSKuX5yYUonjxT5qGfpUsXKYYWeabA"); err != nil {
		t.Errorf("Base58CheckDecode: valid address rejected: %v", err)
	}
	for _, s := range []string{"1LqBGSKuX5yYUonjxT5qGfpUsXKYYWeabB", "11", ""} {
		if _, _, err := encoding.Base58CheckDecode(s); err == nil {
			t.Errorf("Base58CheckDecode(%q): expected error", s)
		}
	}
	if _, _, _, err := encoding.DecodeCashAddr("bitcoincash:qq"); err == nil {
		t.Error("DecodeCashAddr: expected error for short address")
	}
}

// Expected seed is from Python: hashlib.pbkdf2_hmac over the NFKD passphrase
func TestPassphraseIsNormalized(t *testing.T) {
	const want = "b303cfefcdd10167a1935bd7313f9281edd3cb128e37c66bbbdc4812f8fca4af4f8613c850b40a0a03d6b16c2fdfdd2fe68bf94447a3bd6865de0b589dc70402"
	for _, password := range []string{
		"Пароль: \u0439од и \u0451лка, caf\u00e9 \u212b",
		"Пароль: \u0438\u0306од и \u0435\u0308лка, cafe\u0301 A\u030a",
	} {
		w, err := hdwallet.NewFromMnemonicWithPassword(testMnemonic, password)
		if err != nil {
			t.Fatal(err)
		}
		if got := hex.EncodeToString(w.Seed()); got != want {
			t.Errorf("%+q: seed %s, want %s", password, got, want)
		}
	}
}

// BIP39 vectors for Japanese (github.com/bip32JP), the passphrase is not in NFKD
func TestJapaneseVectors(t *testing.T) {
	english := bip39.GetWordList()
	bip39.SetWordList(wordlists.Japanese)
	defer bip39.SetWordList(english)

	for _, tc := range []struct{ mnemonic, seed string }{
		{"あいこくしん あいこくしん あいこくしん あいこくしん あいこくしん あいこくしん あいこくしん あいこくしん あいこくしん あいこくしん あいこくしん あおぞら", "a262d6fb6122ecf45be09c50492b31f92e9beb7d9a845987a02cefda57a15f9c467a17872029a9e92299b5cbdf306e3a0ee620245cbd508959b6cb7ca637bd55"},
		{"うちゅう ふそく ひしょ がちょう うけもつ めいそう みかん そざい いばる うけとる さんま さこつ おうさま ぱんつ しひょう めした たはつ いちぶ つうじょう てさぎょう きつね みすえる いりぐち かめれおん", "346b7321d8c04f6f37b49fdf062a2fddc8e1bf8f1d33171b65074531ec546d1d3469974beccb1a09263440fc92e1042580a557fdce314e27ee4eabb25fa5e5fe"},
	} {
		// the vectors use the ideographic space, the wallet asks for a plain one
		w, err := hdwallet.NewFromMnemonicWithPassword(norm.NFKD.String(tc.mnemonic), "㍍ガバヴァぱばぐゞちぢ十人十色")
		if err != nil {
			t.Fatal(err)
		}
		if got := hex.EncodeToString(w.Seed()); got != tc.seed {
			t.Errorf("seed %s, want %s", got, tc.seed)
		}
	}
}

// polkadot.js normalizes the passphrase to NFC. The expected key is from Python: hashlib.pbkdf2_hmac over the entropy
func TestPolkadotNativePassphraseIsNFC(t *testing.T) {
	for password, want := range map[string]string{
		"\u0439":       "2af48dced655f993d7a36c8669f0e55ef0b6a4f417063452550a1c5bda5d2030",
		"\u0438\u0306": "2af48dced655f993d7a36c8669f0e55ef0b6a4f417063452550a1c5bda5d2030",
	} {
		w, err := hdwallet.NewFromMnemonicWithPassword(testMnemonic, password)
		if err != nil {
			t.Fatal(err)
		}
		info, err := w.Generate(networks.PolkadotNative(), 0)
		if err != nil {
			t.Fatal(err)
		}
		if info.PrivateKey != want {
			t.Errorf("%+q: secret seed %s, want %s", password, info.PrivateKey, want)
		}
	}
}
