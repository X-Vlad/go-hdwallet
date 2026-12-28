package networks

import (
	"github.com/btcsuite/btcd/chaincfg/v2"
	"github.com/X-Vlad/go-hdwallet"
)

// Dash mainnet parameters
var DashMainnet = BitcoinParams{
	Name:       "Dash",
	Network:    "dash",
	HDCoinType: 5,
	Params: &chaincfg.Params{
		Name:             "dash-mainnet",
		Net:              0xbf0c6bbd,
		PubKeyHashAddrID: 0x4c, // X addresses
		ScriptHashAddrID: 0x10, // 7 addresses
		PrivateKeyID:     0xcc,
		HDPrivateKeyID:   [4]byte{0x04, 0x88, 0xad, 0xe4},
		HDPublicKeyID:    [4]byte{0x04, 0x88, 0xb2, 0x1e},
	},
	SegwitSupported: false,
}

// Dash returns a Dash generator (BIP44, legacy addresses starting with X)
// Path: m/44'/5'/0'/0/index
func Dash() *BitcoinGenerator {
	return NewBitcoinGenerator(DashMainnet, hdwallet.Legacy)
}

// DASH is an alias for Dash
func DASH() *BitcoinGenerator {
	return Dash()
}
