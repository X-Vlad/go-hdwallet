package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/X-Vlad/go-hdwallet"
	"github.com/X-Vlad/go-hdwallet/networks"
)

func main() {
	// CLI flags
	mnemonicFlag := flag.String("mnemonic", "", "Use existing mnemonic phrase")
	newFlag := flag.Bool("new", false, "Generate new random wallet")
	wordsFlag := flag.Int("words", 12, "Number of words for new mnemonic (12, 15, 18, 21, 24)")
	jsonFlag := flag.Bool("json", false, "Output only JSON")
	indexFlag := flag.Uint("index", 0, "Address index to generate")
	flag.Parse()

	var mnemonic string
	var wallet *hdwallet.HDWallet
	var err error

	// Determine mnemonic source
	if *mnemonicFlag != "" {
		mnemonic = *mnemonicFlag
	} else if *newFlag {
		wallet, err = hdwallet.NewRandom(*wordsFlag)
		if err != nil {
			log.Fatalf("Failed to generate wallet: %v", err)
		}
		mnemonic = wallet.Mnemonic()
	} else {
		// Default test mnemonic
		mnemonic = "abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon about"
		if !*jsonFlag {
			fmt.Fprintln(os.Stderr, "⚠️  Using test mnemonic. Use -new for real wallet or -mnemonic \"your phrase\"")
			fmt.Fprintln(os.Stderr)
		}
	}

	if wallet == nil {
		wallet, err = hdwallet.NewFromMnemonic(mnemonic)
		if err != nil {
			log.Fatalf("Failed to create wallet: %v", err)
		}
	}

	index := uint32(*indexFlag)
	results := make(map[string]*hdwallet.WalletInfo)

	// Generate all wallets
	generators := []struct {
		name string
		key  string
		gen  hdwallet.Generator
	}{
		// Bitcoin variants
		{"🔶 BITCOIN (Native SegWit)", "btc_segwit", networks.Bitcoin()},
		{"🔶 BITCOIN (Legacy)", "btc_legacy", networks.BitcoinLegacy()},
		{"🔶 BITCOIN (SegWit-compat)", "btc_segwit_compat", networks.BitcoinSegWitCompat()},
		{"🔶 BITCOIN (Taproot)", "btc_taproot", networks.BitcoinTaproot()},
		// Litecoin variants
		{"🔷 LITECOIN (SegWit)", "ltc_segwit", networks.Litecoin()},
		{"🔷 LITECOIN (Legacy)", "ltc_legacy", networks.LitecoinLegacy()},
		{"🔷 LITECOIN (SegWit-compat)", "ltc_segwit_compat", networks.LitecoinSegWitCompat()},
		// Other Bitcoin-like
		{"🐕 DOGECOIN", "doge", networks.Dogecoin()},
		{"💰 BITCOIN CASH", "bch", networks.BitcoinCash()},
		{"⚡ DASH", "dash", networks.Dash()},
		{"🛡️  ZCASH", "zec", networks.Zcash()},
		// Smart contract chains
		{"💎 ETHEREUM", "eth", networks.Ethereum()},
		{"🔺 TRON", "tron", networks.Tron()},
		{"⚛️  COSMOS HUB", "atom", networks.Cosmos()},
		// Ed25519 chains
		{"☀️  SOLANA (Phantom/Solflare)", "solana_phantom", networks.Solana()},
		{"☀️  SOLANA (Trust Wallet)", "solana_trust", networks.SolanaTrustWallet()},
		{"⭐ STELLAR", "xlm", networks.Stellar()},
		{"🟣 POLKADOT (Trust Wallet, ed25519)", "dot", networks.Polkadot()},
		{"🟣 POLKADOT (polkadot.js, sr25519)", "dot_native", networks.PolkadotNative()},
		{"🔵 SUI", "sui", networks.SUI()},
		{"🅰️  APTOS", "apt", networks.Aptos()},
		// Other
		{"🌊 RIPPLE", "xrp", networks.Ripple()},
		{"🔒 MONERO", "xmr", networks.Monero()},
	}

	if !*jsonFlag {
		fmt.Println(strings.Repeat("=", 80))
		fmt.Println("🔑 HD WALLET GENERATOR - Multi-chain Support")
		fmt.Println(strings.Repeat("=", 80))
		fmt.Println()
		fmt.Printf("📝 Mnemonic: %s\n", mnemonic)
		fmt.Printf("📍 Index: %d\n\n", index)
	}

	for _, g := range generators {
		w, err := wallet.Generate(g.gen, index)
		if err != nil {
			if !*jsonFlag {
				fmt.Printf("%s\n   ❌ Error: %v\n\n", g.name, err)
			}
			continue
		}
		results[g.key] = w
		if !*jsonFlag {
			fmt.Println(g.name)
			printWallet(w)
		}
	}

	// TON Trust Wallet compatible (BIP39 + SLIP-0010)
	if !*jsonFlag {
		fmt.Println("💎 TON (Trust Wallet / BIP39)")
	}
	tonTrust, err := wallet.Generate(networks.TONTrustWallet(), index)
	if err != nil {
		if !*jsonFlag {
			fmt.Printf("   ❌ Error: %v\n\n", err)
		}
	} else {
		results["ton_trustwallet"] = tonTrust
		if !*jsonFlag {
			printWallet(tonTrust)
			fmt.Println("   💡 Compatible with Trust Wallet (uses same BIP39 mnemonic)")
			fmt.Println()
		}
	}

	// TON Native (Tonkeeper compatible - separate mnemonic!)
	if !*jsonFlag {
		fmt.Println("💎 TON (Tonkeeper / Native)")
		fmt.Println("   ⚠️  Native TON requires separate 24-word mnemonic!")
		fmt.Println("   Use: tonGen := networks.TON()")
		fmt.Println("        wallet, mnemonic, _ := tonGen.GenerateNew()")
		fmt.Println()
	}

	// JSON output
	if *jsonFlag {
		output := map[string]interface{}{
			"mnemonic": mnemonic,
			"index":    index,
			"wallets":  results,
		}
		jsonData, _ := json.MarshalIndent(output, "", "  ")
		fmt.Println(string(jsonData))
	} else {
		fmt.Println(strings.Repeat("=", 80))
		fmt.Println("📄 JSON OUTPUT")
		fmt.Println(strings.Repeat("=", 80))
		jsonData, _ := json.MarshalIndent(results, "", "  ")
		fmt.Println(string(jsonData))
		fmt.Println()
		fmt.Println(strings.Repeat("=", 80))
		fmt.Println("Usage:")
		fmt.Println("  -new              Generate new random wallet")
		fmt.Println("  -words N          Number of words (12, 15, 18, 21, 24)")
		fmt.Println("  -mnemonic \"...\"   Use existing mnemonic")
		fmt.Println("  -index N          Address index (default 0)")
		fmt.Println("  -json             Output only JSON")
		fmt.Println(strings.Repeat("=", 80))
	}
}

func printWallet(w *hdwallet.WalletInfo) {
	fmt.Printf("   Address: %s\n", w.Address)
	fmt.Printf("   Path: %s\n", w.Path)
	if w.Version != "" {
		fmt.Printf("   Version: %s\n", w.Version)
	}
	fmt.Println()
}
