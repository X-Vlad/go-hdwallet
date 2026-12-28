# go-hdwallet

<div align="center">

![Go Version](https://img.shields.io/badge/Go-1.26+-00ADD8?style=flat&logo=go)
![License](https://img.shields.io/badge/License-MIT-green.svg)
![Status](https://img.shields.io/badge/Status-Stable-brightgreen.svg)
[![Go Reference](https://pkg.go.dev/badge/github.com/X-Vlad/go-hdwallet.svg)](https://pkg.go.dev/github.com/X-Vlad/go-hdwallet)

**Multi-chain HD Wallet Library for Go**

</div>

---

## Overview

HDWallet is a Go library for generating hierarchical deterministic (HD) wallets across multiple cryptocurrency networks. It implements BIP32, BIP39, BIP44, BIP49, BIP84, BIP86, and SLIP-0010 standards to provide consistent wallet generation from a single mnemonic phrase.

## Features

- **BIP39 Mnemonic** — 12/15/18/21/24 word phrases
- **Multiple Address Types** — Legacy, SegWit, Native SegWit, Taproot
- **17 Blockchains** — Bitcoin, Ethereum, Solana, TON, Polkadot, Ripple, Monero, and more
- **Test Vectors** — Verified against known test vectors
- **Zero CGO** — Pure Go implementation
- **Modular Design** — Easy to extend with new networks
- **Custom Derivation Paths** — Full support for arbitrary BIP32 paths

## Supported Networks

| Network | Coin Type | Address Types | Standards |
|---------|-----------|---------------|-----------|
| Bitcoin | 0 | Legacy (1...), SegWit (3...), Native SegWit (bc1q...), Taproot (bc1p...) | BIP44/49/84/86 |
| Litecoin | 2 | Legacy (L...), SegWit (ltc1...), SegWit-compat (M...) | BIP44/49/84 |
| Dogecoin | 3 | Legacy (D...) | BIP44 |
| Dash | 5 | Legacy (X...) | BIP44 |
| Cosmos Hub (ATOM) | 118 | cosmos1... (bech32) | BIP44 |
| Zcash | 133 | Transparent (t1...) | BIP44 |
| Ripple (XRP) | 144 | r... (Ripple Base58) | BIP44 |
| Bitcoin Cash | 145 | CashAddr (bitcoincash:q...) | BIP44 |
| Stellar (XLM) | 148 | G... (StrKey) | SLIP-0010 |
| Monero (XMR) | 128 | 4... (Block Base58) | SLIP-0010 |
| Ethereum | 60 | 0x... (works on all EVM chains) | BIP44 |
| Tron | 195 | T... | BIP44 |
| Polkadot (DOT) | 354 | 1... (SS58), ed25519 or sr25519 | SLIP-0010 / Substrate |
| Solana | 501 | Base58 | SLIP-0010 |
| TON | 607 | EQ.../UQ... (v3r2, v4r2, v5r1) | Native / SLIP-0010 |
| Aptos (APT) | 637 | 0x... (sha3-256) | SLIP-0010 |
| SUI | 784 | 0x... (blake2b-256) | SLIP-0010 |

**EVM-compatible chains:** Polygon, BSC, Arbitrum, Optimism, Avalanche, Fantom, Base (same address as Ethereum)

## Installation

```bash
go get github.com/X-Vlad/go-hdwallet
```

## Quick Start

```go
package main

import (
    "fmt"
    "log"

    "github.com/X-Vlad/go-hdwallet"
    "github.com/X-Vlad/go-hdwallet/networks"
)

func main() {
    // Create wallet from mnemonic
    wallet, err := hdwallet.NewFromMnemonic(
        "abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon about",
    )
    if err != nil {
        log.Fatal(err)
    }

    // Generate Bitcoin SegWit address
    btc, _ := wallet.Generate(networks.Bitcoin(), 0)
    fmt.Printf("BTC: %s\n", btc.Address)

    // Generate Ethereum address (works on all EVM chains)
    eth, _ := wallet.Generate(networks.Ethereum(), 0)
    fmt.Printf("ETH: %s\n", eth.Address)

    // Generate Solana address
    sol, _ := wallet.Generate(networks.Solana(), 0)
    fmt.Printf("SOL: %s\n", sol.Address)

    // Generate Polkadot address
    dot, _ := wallet.Generate(networks.Polkadot(), 0)
    fmt.Printf("DOT: %s\n", dot.Address)

    // Generate Ripple address
    xrp, _ := wallet.Generate(networks.Ripple(), 0)
    fmt.Printf("XRP: %s\n", xrp.Address)
}
```

## Detailed Usage

### Creating a Wallet

```go
// From existing mnemonic
wallet, err := hdwallet.NewFromMnemonic("your twelve word mnemonic phrase here")

// From mnemonic with passphrase (BIP39)
// Normalized to NFKD as the standard requires, so "й" and "é" work the same as in other wallets
// (v1.2.0 and older did not do it and give other addresses for such passphrases)
wallet, err := hdwallet.NewFromMnemonicWithPassword("mnemonic", "passphrase")

// Generate new random wallet
wallet, err := hdwallet.NewRandom(12)  // 12-word mnemonic
wallet, err := hdwallet.NewRandom(24)  // 24-word mnemonic

// Extra whitespace, a wrong word or a bad checksum is an error
_, err = hdwallet.NewFromMnemonic(" abandon abandon ...")
errors.Is(err, hdwallet.ErrMnemonicWhitespace) // extra spaces, tabs or line breaks
errors.Is(err, hdwallet.ErrInvalidMnemonic)    // word count, unknown word, checksum

// Access mnemonic and seed
mnemonic := wallet.Mnemonic()
seed := wallet.Seed()
```

### Bitcoin Addresses

```go
// Native SegWit (bc1q...) - BIP84, recommended
btcSegwit, _ := wallet.Generate(networks.Bitcoin(), 0)

// Legacy (1...) - BIP44
btcLegacy, _ := wallet.Generate(networks.BitcoinLegacy(), 0)

// Wrapped SegWit (3...) - BIP49
btcWrapped, _ := wallet.Generate(networks.BitcoinSegWitCompat(), 0)

// Taproot (bc1p...) - BIP86
btcTaproot, _ := wallet.Generate(networks.BitcoinTaproot(), 0)

// Testnet
gen := networks.NewBitcoinGenerator(networks.BitcoinTestnet, hdwallet.SegWit)
btcTestnet, _ := wallet.Generate(gen, 0)
```

### Litecoin & Dogecoin

```go
// Litecoin SegWit (ltc1...)
ltc, _ := wallet.Generate(networks.Litecoin(), 0)

// Litecoin Legacy (L...)
ltcLegacy, _ := wallet.Generate(networks.LitecoinLegacy(), 0)

// Litecoin SegWit-compat (M...)
ltcCompat, _ := wallet.Generate(networks.LitecoinSegWitCompat(), 0)

// Dogecoin (D...)
doge, _ := wallet.Generate(networks.Dogecoin(), 0)
```

### Bitcoin Cash

```go
// CashAddr format (bitcoincash:q...)
bch, _ := wallet.Generate(networks.BitcoinCash(), 0)

// Legacy address is stored in Version field
fmt.Printf("CashAddr: %s\n", bch.Address)
fmt.Printf("Legacy: %s\n", bch.Version)
```

### Ethereum & EVM Chains

```go
// Ethereum mainnet
eth, _ := wallet.Generate(networks.Ethereum(), 0)

// Same address works on all EVM chains:
// - Polygon, BSC, Arbitrum, Optimism, Avalanche, Fantom, Base, etc.

// Or explicitly specify network for metadata
polygon, _ := wallet.Generate(networks.EVM(networks.Polygon), 0)
bsc, _ := wallet.Generate(networks.EVM(networks.BSC), 0)
```

### Solana

**Important:** Trust Wallet and Phantom use **different derivation paths**!

| Wallet | Path | Function |
|--------|------|----------|
| Phantom, Solflare, Ledger | `m/44'/501'/0'/0'` | `networks.Solana()` |
| Trust Wallet | `m/44'/501'/0'` | `networks.SolanaTrustWallet()` |

```go
// Phantom / Solflare / Ledger (4-level path)
solPhantom, _ := wallet.Generate(networks.Solana(), 0)

// Trust Wallet (3-level path - DIFFERENT ADDRESS!)
solTrust, _ := wallet.Generate(networks.SolanaTrustWallet(), 0)
```

### TON

TON supports **two different mnemonic systems**:

| Type | Words | Compatible Wallets |
|------|-------|-------------------|
| Native TON | 24 | Tonkeeper, Tonhub, MyTonWallet |
| BIP39 + SLIP-0010 | 12/24 | Trust Wallet |

```go
// ============================================
// Option 1: Trust Wallet (BIP39)
// Uses the SAME mnemonic as BTC, ETH, SOL, etc.
// ============================================
tonTrust, _ := wallet.Generate(networks.TONTrustWallet(), 0)
fmt.Printf("Address: %s\n", tonTrust.Address)

// With specific version
tonTrustV5, _ := wallet.Generate(networks.TONBip39(networks.TONV5R1), 0)

// ============================================
// Option 2: Tonkeeper / Native (separate mnemonic!)
// Generates its own 24-word mnemonic
// ============================================
tonGen := networks.TON()  // v4r2 by default

// Generate NEW wallet with native mnemonic
tonWallet, tonMnemonic, _ := tonGen.GenerateNew()
fmt.Printf("Address: %s\n", tonWallet.Address)
fmt.Printf("TON Mnemonic (save separately!): %s\n", tonMnemonic)

// Import existing Tonkeeper mnemonic
tonWallet, _ := tonGen.GenerateFromTONMnemonic("word1 word2 ... word24")

// Different versions
tonV5 := networks.TONV5()
tonV5Wallet, mnemonic, _ := tonV5.GenerateNew()
```

**Important:** Native TON mnemonic is NOT the same as BIP39! You need to store them separately if using Tonkeeper.

### Ripple (XRP)

```go
xrp, _ := wallet.Generate(networks.Ripple(), 0)
fmt.Printf("Address: %s\n", xrp.Address) // r...
```

### Dash

```go
dash, _ := wallet.Generate(networks.Dash(), 0)
fmt.Printf("Address: %s\n", dash.Address) // X...
```

### Zcash

```go
zec, _ := wallet.Generate(networks.Zcash(), 0)
fmt.Printf("Address: %s\n", zec.Address) // t1...
```

### Stellar Lumens (XLM)

```go
xlm, _ := wallet.Generate(networks.Stellar(), 0)
fmt.Printf("Address: %s\n", xlm.Address)     // G...
fmt.Printf("Secret: %s\n", xlm.PrivateKey)   // S...
```

### Polkadot (DOT)

**Important:** the same phrase gives **different addresses** in Trust Wallet and in Polkadot-native wallets!

| Wallet | Keys | Function |
|--------|------|----------|
| polkadot.js, SubWallet, subkey | sr25519 | `networks.PolkadotNative()` |
| Trust Wallet | ed25519, `m/44'/354'/0'/0'/0'` | `networks.Polkadot()` / `networks.PolkadotTrustWallet()` |

```go
// polkadot.js / SubWallet: index 0 is the phrase itself, index N is "//N"
dot, _ := wallet.Generate(networks.PolkadotNative(), 0)

// With a derivation path (hard junctions only)
dotGen, _ := networks.PolkadotNativeCustomPath("//polkadot")
dotCustom, _ := wallet.Generate(dotGen, 0)

// Trust Wallet
dotTrust, _ := wallet.Generate(networks.PolkadotTrustWallet(), 0)

// Kusama
ksm, _ := wallet.Generate(networks.KusamaNative(), 0)  // polkadot.js, SubWallet
ksmTrust, _ := wallet.Generate(networks.Kusama(), 0)   // Trust Wallet
```

Native keys come from the mnemonic, not from the BIP39 seed, so call them through `wallet.Generate`.

### SUI

```go
sui, _ := wallet.Generate(networks.SUI(), 0)
fmt.Printf("Address: %s\n", sui.Address) // 0x...
```

### Cosmos Hub (ATOM)

```go
atom, _ := wallet.Generate(networks.Cosmos(), 0)
fmt.Printf("Address: %s\n", atom.Address) // cosmos1...
```

### Aptos (APT)

```go
apt, _ := wallet.Generate(networks.Aptos(), 0)
fmt.Printf("Address: %s\n", apt.Address) // 0x...
```

### Monero (XMR)

```go
xmr, _ := wallet.Generate(networks.Monero(), 0)
fmt.Printf("Address: %s\n", xmr.Address)   // 4...
fmt.Printf("View Key: %s\n", xmr.Version)  // view_key:...
```

Matches Trezor (`m/44'/128'/index'`). Ledger, Cake Wallet and the native 25-word seed derive keys differently and give other addresses.

### Tron

```go
tron, _ := wallet.Generate(networks.Tron(), 0)
fmt.Printf("Address: %s\n", tron.Address)  // T...
```

### Multiple Addresses

```go
// Generate first 10 Bitcoin addresses
wallets, err := wallet.GenerateMultiple(networks.Bitcoin(), 10)
for i, w := range wallets {
    fmt.Printf("[%d] %s\n", i, w.Address)
}
```

## WalletInfo Structure

```go
type WalletInfo struct {
    Coin       string `json:"coin"`            // "Bitcoin", "Ethereum", etc.
    Network    string `json:"network"`         // "btc", "eth", etc.
    Address    string `json:"address"`         // The wallet address
    PrivateKey string `json:"private_key"`     // Hex-encoded private key
    PublicKey  string `json:"public_key"`      // Hex-encoded public key
    WIF        string `json:"wif,omitempty"`   // WIF (Bitcoin-like only)
    Path       string `json:"derivation_path"` // e.g., "m/84'/0'/0'/0/0"
    Version    string `json:"version,omitempty"` // Wallet version or extra info
}
```

## Custom Derivation Paths

You can use custom derivation paths for most supported networks. Index 0 is the path exactly as given,
index N adds N to the last non-hardened component (`m/44'/60'/0'/0/N`). If every component is hardened,
it moves the account (`m/44'/501'/N'/0'`), so `GenerateMultiple` works with custom paths too:

```go
// Bitcoin with custom path (all address types auto-detected)
btcGen, _ := networks.BitcoinCustomPath("m/86'/0'/0'/0/0")  // Taproot
btcWallet, _ := wallet.Generate(btcGen, 0)

// Ethereum - access different accounts
ethGen, _ := networks.EthereumCustomPath("m/44'/60'/1'/0/0") // second account
ethWallet, _ := wallet.Generate(ethGen, 0)

// Solana - custom path (all components must be hardened!)
solGen, _ := networks.SolanaCustomPath("m/44'/501'/1'/0'") // second account
solWallet, _ := wallet.Generate(solGen, 0)

// Litecoin
ltcGen, _ := networks.LitecoinCustomPath("m/84'/2'/0'/0/0")
ltcWallet, _ := wallet.Generate(ltcGen, 0)

// Dogecoin
dogeGen, _ := networks.DogecoinCustomPath("m/44'/3'/0'/0/0")
dogeWallet, _ := wallet.Generate(dogeGen, 0)

// Tron
tronGen, _ := networks.TronCustomPath("m/44'/195'/0'/0/0")
tronWallet, _ := wallet.Generate(tronGen, 0)

// Bitcoin Cash
bchGen, _ := networks.BitcoinCashCustomPath("m/44'/145'/0'/0/0")
bchWallet, _ := wallet.Generate(bchGen, 0)

// Ripple
xrpGen, _ := networks.RippleCustomPath("m/44'/144'/0'/0/0")
xrpWallet, _ := wallet.Generate(xrpGen, 0)

// Dash
dashGen, _ := networks.DashCustomPath("m/44'/5'/0'/0/0")
dashWallet, _ := wallet.Generate(dashGen, 0)

// Zcash
zecGen, _ := networks.ZcashCustomPath("m/44'/133'/0'/0/0")
zecWallet, _ := wallet.Generate(zecGen, 0)

// Stellar (all hardened)
xlmGen, _ := networks.StellarCustomPath("m/44'/148'/0'")
xlmWallet, _ := wallet.Generate(xlmGen, 0)

// Polkadot (all hardened)
dotGen, _ := networks.PolkadotCustomPath("m/44'/354'/0'/0'/0'")
dotWallet, _ := wallet.Generate(dotGen, 0)

// SUI (all hardened)
suiGen, _ := networks.SUICustomPath("m/44'/784'/0'/0'/0'")
suiWallet, _ := wallet.Generate(suiGen, 0)

// Cosmos Hub
atomGen, _ := networks.CosmosCustomPath("m/44'/118'/0'/0/0")
atomWallet, _ := wallet.Generate(atomGen, 0)

// Aptos (all hardened)
aptGen, _ := networks.AptosCustomPath("m/44'/637'/0'/0'/0'")
aptWallet, _ := wallet.Generate(aptGen, 0)
```

**Note:** For Ed25519 chains (Solana, Stellar, Polkadot, SUI, Aptos), all path components must be hardened (end with `'`).

## Derivation Paths

| Network | Address Type | Path |
|---------|--------------|------|
| Bitcoin | Legacy | m/44'/0'/0'/0/index |
| Bitcoin | SegWit (wrapped) | m/49'/0'/0'/0/index |
| Bitcoin | SegWit (native) | m/84'/0'/0'/0/index |
| Bitcoin | Taproot | m/86'/0'/0'/0/index |
| Litecoin | Legacy | m/44'/2'/0'/0/index |
| Litecoin | SegWit (wrapped) | m/49'/2'/0'/0/index |
| Litecoin | SegWit | m/84'/2'/0'/0/index |
| Dogecoin | Legacy | m/44'/3'/0'/0/index |
| Dash | Legacy | m/44'/5'/0'/0/index |
| Monero | Trezor | m/44'/128'/index' |
| Cosmos Hub | Standard | m/44'/118'/0'/0/index |
| Zcash | Transparent | m/44'/133'/0'/0/index |
| Ripple | Standard | m/44'/144'/0'/0/index |
| Bitcoin Cash | CashAddr | m/44'/145'/0'/0/index |
| Stellar | Standard | m/44'/148'/index' |
| Ethereum | Standard | m/44'/60'/0'/0/index |
| Tron | Standard | m/44'/195'/0'/0/index |
| Polkadot | Trust Wallet | m/44'/354'/index'/0'/0' |
| Polkadot | Native (polkadot.js) | empty for index 0, then //index |
| Solana | Phantom/Solflare | m/44'/501'/index'/0' |
| Solana | Trust Wallet | m/44'/501'/index' |
| TON | Trust Wallet (BIP39) | m/44'/607'/index' |
| TON | Native (Tonkeeper) | ton-native |
| Aptos | Standard | m/44'/637'/index'/0'/0' |
| SUI | Standard | m/44'/784'/index'/0'/0' |

## Testing

```bash
go test ./...

# With coverage
go test -cover ./...

# Verbose output
go test -v ./...
```

## Security

**Important security notes:**

1. **Never share your mnemonic** — anyone who sees it can steal your funds
2. **Use secure generation** — `NewRandom()` uses `crypto/rand`
3. **Clear sensitive data** — zero out private keys and seed after use
4. **Test with small amounts first** — always verify addresses before sending large amounts
5. **Use hardware wallets for large amounts** — this library is for development and testing

## Dependencies

- `github.com/btcsuite/btcd` — Bitcoin primitives
- `github.com/ethereum/go-ethereum` — Ethereum crypto
- `github.com/X-Vlad/go-bip32` — BIP32 implementation
- `github.com/X-Vlad/go-bip39` — BIP39 mnemonic
- `github.com/ChainSafe/go-schnorrkel` - sr25519 for Polkadot
- `github.com/xssnick/tonutils-go` — TON wallet support
- `golang.org/x/crypto` — Cryptographic primitives (blake2b, etc.)

## License

MIT License. See [LICENSE](LICENSE) for details.

## Credits

- [go-bip32](https://github.com/X-Vlad/go-bip32) — BIP32 implementation (based on tyler-smith/go-bip32)
- [go-bip39](https://github.com/X-Vlad/go-bip39) — BIP39 mnemonic (based on tyler-smith/go-bip39)

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## Donate

If this project was helpful, you can support development:

| Network | Address |
|---------|---------|
| **BTC** | `bc1q3l4jcnplvcmvqh26pfh3qdkrw4flqevemsfed8` |
| **ETH, BSC, ... (EVM)** | `0x49999CD2B8F7Bc9309e5929a79799eA55a17e6Ce` |
| **Tron** | `TDxyjiittx9zzkHd25wmM12mvutTKBhZKS` |
| **Solana** | `ahiiQWz9eRLpFRpEFSPf7See7J46YBFhMgsADNmGRgt` |
| **TON** | `UQCfsCHBWq3_kD0D_mkfetuwIgACoSJ8YsYTZPKKkMprDlLD` |

## Disclaimer

This software is provided "as is", without warranty of any kind. Use at your own risk. Always verify generated addresses before sending real funds.
