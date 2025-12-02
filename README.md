# HDWallet

<div align="center">

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)
![License](https://img.shields.io/badge/License-MIT-green.svg)
![Status](https://img.shields.io/badge/Status-Beta-yellow.svg)

**Multi-chain HD Wallet Library for Go**

[English](#english) • [Русский](#русский)

</div>

---

<a name="english"></a>
## 🇬🇧 English

### Overview

HDWallet is a Go library for generating hierarchical deterministic (HD) wallets across multiple cryptocurrency networks. It implements BIP32, BIP39, BIP44, BIP49, BIP84, and SLIP-0010 standards to provide consistent wallet generation from a single mnemonic phrase.

### Features

- 🔐 **BIP39 Mnemonic** — 12/15/18/21/24 word phrases
- 🔑 **Multiple Address Types** — Legacy, SegWit, Native SegWit
- ⛓️ **Multi-Chain Support** — Bitcoin, Ethereum, Solana, TON, and more
- 🧪 **Test Vectors** — Verified against known test vectors
- 📦 **Zero CGO** — Pure Go implementation
- 🏗️ **Modular Design** — Easy to extend with new networks

### Supported Networks

| Network | Coin Type | Address Types | Standards |
|---------|-----------|---------------|-----------|
| Bitcoin | 0 | Legacy (1...), SegWit (3...), Native SegWit (bc1...) | BIP44/49/84 |
| Litecoin | 2 | Legacy (L...), Native SegWit (ltc1...) | BIP44/84 |
| Dogecoin | 3 | Legacy (D...) | BIP44 |
| Bitcoin Cash | 145 | CashAddr (bitcoincash:q...) | BIP44 |
| Ethereum | 60 | 0x... (works on all EVM chains) | BIP44 |
| Tron | 195 | T... | BIP44 |
| Solana | 501 | Base58 | SLIP-0010 |
| TON | 607 | EQ.../UQ... (v3r2, v4r2, v5r1) | Native |

### Installation

```bash
go get github.com/X-Vlad/hdwallet
```

### Quick Start

```go
package main

import (
    "fmt"
    "log"

    "github.com/X-Vlad/hdwallet"
    "github.com/X-Vlad/hdwallet/networks"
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
}
```

### Detailed Usage

#### Creating a Wallet

```go
// From existing mnemonic
wallet, err := hdwallet.NewFromMnemonic("your twelve word mnemonic phrase here")

// From mnemonic with passphrase (BIP39)
wallet, err := hdwallet.NewFromMnemonicWithPassword("mnemonic", "passphrase")

// Generate new random wallet
wallet, err := hdwallet.NewRandom(12)  // 12-word mnemonic
wallet, err := hdwallet.NewRandom(24)  // 24-word mnemonic

// Access mnemonic and seed
mnemonic := wallet.Mnemonic()
seed := wallet.Seed()
```

#### Bitcoin Addresses

```go
// Native SegWit (bc1q...) - recommended
btcSegwit, _ := wallet.Generate(networks.Bitcoin(), 0)

// Legacy (1...) 
btcLegacy, _ := wallet.Generate(networks.BitcoinLegacy(), 0)

// Wrapped SegWit (3...)
gen := networks.NewBitcoinGenerator(networks.BitcoinMainnet, hdwallet.SegWitCompat)
btcWrapped, _ := wallet.Generate(gen, 0)

// Testnet
gen := networks.NewBitcoinGenerator(networks.BitcoinTestnet, hdwallet.SegWit)
btcTestnet, _ := wallet.Generate(gen, 0)
```

#### Litecoin & Dogecoin

```go
// Litecoin SegWit (ltc1...)
ltc, _ := wallet.Generate(networks.Litecoin(), 0)

// Litecoin Legacy (L...)
ltcLegacy, _ := wallet.Generate(networks.LitecoinLegacy(), 0)

// Dogecoin (D...)
doge, _ := wallet.Generate(networks.Dogecoin(), 0)
```

#### Bitcoin Cash

```go
// CashAddr format (bitcoincash:q...)
bch, _ := wallet.Generate(networks.BitcoinCash(), 0)

// Legacy address is stored in Version field
fmt.Printf("CashAddr: %s\n", bch.Address)
fmt.Printf("Legacy: %s\n", bch.Version)
```

#### Ethereum & EVM Chains

```go
// Ethereum mainnet
eth, _ := wallet.Generate(networks.Ethereum(), 0)

// Same address works on all EVM chains:
// - Polygon, BSC, Arbitrum, Optimism, Avalanche, Fantom, Base, etc.

// Or explicitly specify network for metadata
polygon, _ := wallet.Generate(networks.EVM(networks.Polygon), 0)
bsc, _ := wallet.Generate(networks.EVM(networks.BSC), 0)
```

#### Solana

⚠️ **Important:** Trust Wallet and Phantom use **different derivation paths**!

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

#### TON

TON supports **two different mnemonic systems**:

| Type | Words | Compatible Wallets |
|------|-------|-------------------|
| Native TON | 24 | Tonkeeper, Tonhub, MyTonWallet |
| BIP39 + SLIP-0010 | 12/24 | Trust Wallet, Ledger |

```go
// ============================================
// Option 1: Trust Wallet / Ledger (BIP39)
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

⚠️ **Important:** Native TON mnemonic is NOT the same as BIP39! You need to store them separately if using Tonkeeper.

#### Tron

```go
tron, _ := wallet.Generate(networks.Tron(), 0)
fmt.Printf("Address: %s\n", tron.Address)  // T...
```

#### Multiple Addresses

```go
// Generate first 10 Bitcoin addresses
wallets, err := wallet.GenerateMultiple(networks.Bitcoin(), 10)
for i, w := range wallets {
    fmt.Printf("[%d] %s\n", i, w.Address)
}
```

### WalletInfo Structure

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

### Custom Derivation Paths

You can use custom derivation paths for any supported network:

```go
// Bitcoin with custom path
btcGen, err := networks.BitcoinCustomPath("m/44'/0'/0'/0/5")
if err != nil {
    log.Fatal(err)
}
btcWallet, _ := wallet.Generate(btcGen, 0) // index is ignored when using custom path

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
```

Available custom path functions:
- `BitcoinCustomPath(path string)` - Bitcoin with any BIP32/44/49/84 path
- `LitecoinCustomPath(path string)` - Litecoin
- `DogecoinCustomPath(path string)` - Dogecoin  
- `EthereumCustomPath(path string)` - Ethereum and EVM chains
- `SolanaCustomPath(path string)` - Solana (all components must be hardened)
- `TronCustomPath(path string)` - Tron

⚠️ **Note:** For Solana, all path components must be hardened (ending with `'`) due to Ed25519 requirements.

### Derivation Paths

| Network | Address Type | Path |
|---------|--------------|------|
| Bitcoin | Legacy | m/44'/0'/0'/0/index |
| Bitcoin | SegWit (wrapped) | m/49'/0'/0'/0/index |
| Bitcoin | SegWit (native) | m/84'/0'/0'/0/index |
| Litecoin | Legacy | m/44'/2'/0'/0/index |
| Litecoin | SegWit | m/84'/2'/0'/0/index |
| Dogecoin | Legacy | m/44'/3'/0'/0/index |
| Bitcoin Cash | CashAddr | m/44'/145'/0'/0/index |
| Ethereum | Standard | m/44'/60'/0'/0/index |
| Tron | Standard | m/44'/195'/0'/0/index |
| Solana | Phantom/Solflare | m/44'/501'/index'/0' |
| Solana | Trust Wallet | m/44'/501'/index' |
| TON | Trust Wallet (BIP39) | m/44'/607'/index' |
| TON | Native (Tonkeeper) | ton-native |

### Testing

```bash
go test ./...

# With coverage
go test -cover ./...

# Verbose
go test -v ./...
```

### Security Considerations

⚠️ **Important Security Notes:**

1. **Never share your mnemonic phrase** — Anyone with access to it can steal your funds
2. **Use secure random generation** — The `NewRandom()` function uses `crypto/rand`
3. **Clear sensitive data** — Zero out private keys and seeds when done
4. **Test with small amounts first** — Always verify addresses before sending large amounts
5. **Use hardware wallets for large amounts** — This library is for development and testing

### Dependencies

- `github.com/btcsuite/btcd` — Bitcoin primitives
- `github.com/ethereum/go-ethereum` — Ethereum crypto
- `github.com/tyler-smith/go-bip32` — BIP32 implementation
- `github.com/tyler-smith/go-bip39` — BIP39 mnemonic
- `github.com/xssnick/tonutils-go` — TON wallet support
- `golang.org/x/crypto` — Cryptographic primitives

---

<a name="русский"></a>
## 🇷🇺 Русский

### Обзор

HDWallet — это Go библиотека для генерации иерархически детерминированных (HD) кошельков для множества криптовалютных сетей. Реализует стандарты BIP32, BIP39, BIP44, BIP49, BIP84 и SLIP-0010 для обеспечения единообразной генерации кошельков из одной мнемонической фразы.

### Возможности

- 🔐 **BIP39 Мнемоника** — фразы из 12/15/18/21/24 слов
- 🔑 **Разные типы адресов** — Legacy, SegWit, Native SegWit
- ⛓️ **Мультичейн** — Bitcoin, Ethereum, Solana, TON и другие
- 🧪 **Тестовые векторы** — проверено на известных тест-векторах
- 📦 **Без CGO** — чистая Go реализация
- 🏗️ **Модульный дизайн** — легко расширять новыми сетями

### Поддерживаемые сети

| Сеть | Coin Type | Типы адресов | Стандарты |
|------|-----------|--------------|-----------|
| Bitcoin | 0 | Legacy (1...), SegWit (3...), Native SegWit (bc1...) | BIP44/49/84 |
| Litecoin | 2 | Legacy (L...), Native SegWit (ltc1...) | BIP44/84 |
| Dogecoin | 3 | Legacy (D...) | BIP44 |
| Bitcoin Cash | 145 | CashAddr (bitcoincash:q...) | BIP44 |
| Ethereum | 60 | 0x... (работает на всех EVM сетях) | BIP44 |
| Tron | 195 | T... | BIP44 |
| Solana | 501 | Base58 | SLIP-0010 |
| TON | 607 | EQ.../UQ... (v3r2, v4r2, v5r1) | Native |

### Установка

```bash
go get github.com/X-Vlad/hdwallet
```

### Быстрый старт

```go
package main

import (
    "fmt"
    "log"

    "github.com/X-Vlad/hdwallet"
    "github.com/X-Vlad/hdwallet/networks"
)

func main() {
    // Создаём кошелёк из мнемоники
    wallet, err := hdwallet.NewFromMnemonic(
        "abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon about",
    )
    if err != nil {
        log.Fatal(err)
    }

    // Генерируем Bitcoin SegWit адрес
    btc, _ := wallet.Generate(networks.Bitcoin(), 0)
    fmt.Printf("BTC: %s\n", btc.Address)

    // Генерируем Ethereum адрес (работает на всех EVM сетях)
    eth, _ := wallet.Generate(networks.Ethereum(), 0)
    fmt.Printf("ETH: %s\n", eth.Address)

    // Генерируем Solana адрес
    sol, _ := wallet.Generate(networks.Solana(), 0)
    fmt.Printf("SOL: %s\n", sol.Address)
}
```

### Подробное использование

#### Создание кошелька

```go
// Из существующей мнемоники
wallet, err := hdwallet.NewFromMnemonic("ваша мнемоника из двенадцати слов")

// Из мнемоники с паролем (BIP39)
wallet, err := hdwallet.NewFromMnemonicWithPassword("мнемоника", "пароль")

// Генерация нового случайного кошелька
wallet, err := hdwallet.NewRandom(12)  // 12 слов
wallet, err := hdwallet.NewRandom(24)  // 24 слова

// Доступ к мнемонике и seed
mnemonic := wallet.Mnemonic()
seed := wallet.Seed()
```

#### Bitcoin адреса

```go
// Native SegWit (bc1q...) — рекомендуется
btcSegwit, _ := wallet.Generate(networks.Bitcoin(), 0)

// Legacy (1...) 
btcLegacy, _ := wallet.Generate(networks.BitcoinLegacy(), 0)

// Wrapped SegWit (3...)
gen := networks.NewBitcoinGenerator(networks.BitcoinMainnet, hdwallet.SegWitCompat)
btcWrapped, _ := wallet.Generate(gen, 0)

// Testnet
gen := networks.NewBitcoinGenerator(networks.BitcoinTestnet, hdwallet.SegWit)
btcTestnet, _ := wallet.Generate(gen, 0)
```

#### Litecoin и Dogecoin

```go
// Litecoin SegWit (ltc1...)
ltc, _ := wallet.Generate(networks.Litecoin(), 0)

// Litecoin Legacy (L...)
ltcLegacy, _ := wallet.Generate(networks.LitecoinLegacy(), 0)

// Dogecoin (D...)
doge, _ := wallet.Generate(networks.Dogecoin(), 0)
```

#### Bitcoin Cash

```go
// Формат CashAddr (bitcoincash:q...)
bch, _ := wallet.Generate(networks.BitcoinCash(), 0)

// Legacy адрес хранится в поле Version
fmt.Printf("CashAddr: %s\n", bch.Address)
fmt.Printf("Legacy: %s\n", bch.Version)
```

#### Ethereum и EVM сети

```go
// Ethereum mainnet
eth, _ := wallet.Generate(networks.Ethereum(), 0)

// Один и тот же адрес работает на всех EVM сетях:
// - Polygon, BSC, Arbitrum, Optimism, Avalanche, Fantom, Base и др.

// Или явно указать сеть для метаданных
polygon, _ := wallet.Generate(networks.EVM(networks.Polygon), 0)
bsc, _ := wallet.Generate(networks.EVM(networks.BSC), 0)
```

#### Solana

⚠️ **Важно:** Trust Wallet и Phantom используют **разные пути деривации**!

| Кошелёк | Путь | Функция |
|---------|------|---------|
| Phantom, Solflare, Ledger | `m/44'/501'/0'/0'` | `networks.Solana()` |
| Trust Wallet | `m/44'/501'/0'` | `networks.SolanaTrustWallet()` |

```go
// Phantom / Solflare / Ledger (4-уровневый путь)
solPhantom, _ := wallet.Generate(networks.Solana(), 0)

// Trust Wallet (3-уровневый путь - ДРУГОЙ АДРЕС!)
solTrust, _ := wallet.Generate(networks.SolanaTrustWallet(), 0)
```

#### TON

TON поддерживает **две разные системы мнемоник**:

| Тип | Слов | Совместимые кошельки |
|-----|------|---------------------|
| Native TON | 24 | Tonkeeper, Tonhub, MyTonWallet |
| BIP39 + SLIP-0010 | 12/24 | Trust Wallet, Ledger |

```go
// ============================================
// Вариант 1: Trust Wallet / Ledger (BIP39)
// Использует ТУ ЖЕ мнемонику что и BTC, ETH, SOL
// ============================================
tonTrust, _ := wallet.Generate(networks.TONTrustWallet(), 0)
fmt.Printf("Адрес: %s\n", tonTrust.Address)

// С конкретной версией
tonTrustV5, _ := wallet.Generate(networks.TONBip39(networks.TONV5R1), 0)

// ============================================
// Вариант 2: Tonkeeper / Native (отдельная мнемоника!)
// Генерирует свою 24-словную мнемонику
// ============================================
tonGen := networks.TON()  // v4r2 по умолчанию

// Генерация НОВОГО кошелька с нативной мнемоникой
tonWallet, tonMnemonic, _ := tonGen.GenerateNew()
fmt.Printf("Адрес: %s\n", tonWallet.Address)
fmt.Printf("TON Мнемоника (сохраните отдельно!): %s\n", tonMnemonic)

// Импорт существующей мнемоники Tonkeeper
tonWallet, _ := tonGen.GenerateFromTONMnemonic("word1 word2 ... word24")

// Разные версии
tonV5 := networks.TONV5()
tonV5Wallet, mnemonic, _ := tonV5.GenerateNew()
```

⚠️ **Важно:** Нативная TON мнемоника НЕ совпадает с BIP39! Храните их отдельно если используете Tonkeeper.

#### Tron

```go
tron, _ := wallet.Generate(networks.Tron(), 0)
fmt.Printf("Адрес: %s\n", tron.Address)  // T...
```

#### Множественные адреса

```go
// Генерация первых 10 Bitcoin адресов
wallets, err := wallet.GenerateMultiple(networks.Bitcoin(), 10)
for i, w := range wallets {
    fmt.Printf("[%d] %s\n", i, w.Address)
}
```

### Структура WalletInfo

```go
type WalletInfo struct {
    Coin       string `json:"coin"`            // "Bitcoin", "Ethereum" и т.д.
    Network    string `json:"network"`         // "btc", "eth" и т.д.
    Address    string `json:"address"`         // Адрес кошелька
    PrivateKey string `json:"private_key"`     // Приватный ключ в hex
    PublicKey  string `json:"public_key"`      // Публичный ключ в hex
    WIF        string `json:"wif,omitempty"`   // WIF (только Bitcoin-like)
    Path       string `json:"derivation_path"` // напр. "m/84'/0'/0'/0/0"
    Version    string `json:"version,omitempty"` // Версия или доп. инфо
}
```

### Кастомные пути деривации

Можно использовать произвольные пути деривации для любой поддерживаемой сети:

```go
// Bitcoin с кастомным путём
btcGen, err := networks.BitcoinCustomPath("m/44'/0'/0'/0/5")
if err != nil {
    log.Fatal(err)
}
btcWallet, _ := wallet.Generate(btcGen, 0) // index игнорируется при кастомном пути

// Ethereum - доступ к разным аккаунтам
ethGen, _ := networks.EthereumCustomPath("m/44'/60'/1'/0/0") // второй аккаунт
ethWallet, _ := wallet.Generate(ethGen, 0)

// Solana - кастомный путь (все компоненты должны быть hardened!)
solGen, _ := networks.SolanaCustomPath("m/44'/501'/1'/0'") // второй аккаунт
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
```

Доступные функции:
- `BitcoinCustomPath(path string)` - Bitcoin с любым BIP32/44/49/84 путём
- `LitecoinCustomPath(path string)` - Litecoin
- `DogecoinCustomPath(path string)` - Dogecoin  
- `EthereumCustomPath(path string)` - Ethereum и EVM сети
- `SolanaCustomPath(path string)` - Solana (все компоненты должны быть hardened)
- `TronCustomPath(path string)` - Tron

⚠️ **Важно:** Для Solana все компоненты пути должны быть hardened (заканчиваться на `'`) из-за требований Ed25519.

### Пути деривации

| Сеть | Тип адреса | Путь |
|------|------------|------|
| Bitcoin | Legacy | m/44'/0'/0'/0/index |
| Bitcoin | SegWit (wrapped) | m/49'/0'/0'/0/index |
| Bitcoin | SegWit (native) | m/84'/0'/0'/0/index |
| Litecoin | Legacy | m/44'/2'/0'/0/index |
| Litecoin | SegWit | m/84'/2'/0'/0/index |
| Dogecoin | Legacy | m/44'/3'/0'/0/index |
| Bitcoin Cash | CashAddr | m/44'/145'/0'/0/index |
| Ethereum | Standard | m/44'/60'/0'/0/index |
| Tron | Standard | m/44'/195'/0'/0/index |
| Solana | Phantom/Solflare | m/44'/501'/index'/0' |
| Solana | Trust Wallet | m/44'/501'/index' |
| TON | Trust Wallet (BIP39) | m/44'/607'/index' |
| TON | Native (Tonkeeper) | ton-native |

### Тестирование

```bash
go test ./...

# С покрытием
go test -cover ./...

# Подробный вывод
go test -v ./...
```

### Безопасность

⚠️ **Важные замечания по безопасности:**

1. **Никогда не делитесь мнемоникой** — любой, кто её увидит, может украсть ваши средства
2. **Используйте безопасную генерацию** — функция `NewRandom()` использует `crypto/rand`
3. **Очищайте чувствительные данные** — обнуляйте приватные ключи и seed после использования
4. **Сначала тестируйте на малых суммах** — всегда проверяйте адреса перед отправкой больших сумм
5. **Используйте аппаратные кошельки для больших сумм** — эта библиотека для разработки и тестирования

### Зависимости

- `github.com/btcsuite/btcd` — Bitcoin примитивы
- `github.com/ethereum/go-ethereum` — Ethereum крипто
- `github.com/tyler-smith/go-bip32` — Реализация BIP32
- `github.com/tyler-smith/go-bip39` — BIP39 мнемоника
- `github.com/xssnick/tonutils-go` — Поддержка TON кошельков
- `golang.org/x/crypto` — Криптографические примитивы

---

## License

MIT License. See [LICENSE](LICENSE) for details.

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## Donate

If this project was helpful, you can support development:

| Network | Address |
|---------|---------|
| **BTC** | `bc1q3l4jcnplvcmvqh26pfh3qdkrw4flqevemsfed8` |
| **ETH, BSC, Polygon** | `0x49999CD2B8F7Bc9309e5929a79799eA55a17e6Ce` |
| **Tron** | `TDxyjiittx9zzkHd25wmM12mvutTKBhZKS` |
| **Solana** | `ahiiQWz9eRLpFRpEFSPf7See7J46YBFhMgsADNmGRgt` |
| **TON** | `UQCfsCHBWq3_kD0D_mkfetuwIgACoSJ8YsYTZPKKkMprDlLD` |

## Disclaimer

This software is provided "as is", without warranty of any kind. Use at your own risk. Always verify generated addresses before sending real funds.
