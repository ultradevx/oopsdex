package main

import (
	"fmt"
	"slices"
)

// A wallet is a public address for gifts. Whoever changes one gets all the money, so compare each
// letter with the owner of Oopsdex first. donate_test.go has the same addresses once more: a change
// in only one place fails.
type wallet struct {
	ID      string
	Name    string // its networks
	Address string // while it is empty, nobody sees its coins
}

var wallets = []wallet{
	{"bitcoin", "Bitcoin", "bc1pc5zwwn6hna0wfe34m56gr77y5ww0hmdn9vt49kl0s0dpzfrl23ks3q4dgf"},
	{"ethereum", "Ethereum, BNB Chain, Base, Arbitrum, Polygon", "0xa99daea41a930b3bc5ca6846b8c79a12cfb799a5"}, // the others have the same addresses
	{"solana", "Solana", "DVR8Wcfn3scPsPriXoZqadn3KU76WSdzQezAojXAgdcE"},
	{"tron", "Tron", "TFXz9hV2fpSLMAeroogTn6ShrgNkNWAVgS"},
}

// Parts is the address in groups of four, because people compare that more easily.
func (w wallet) Parts() []string {
	var parts []string
	for part := range slices.Chunk([]byte(w.Address), 4) {
		parts = append(parts, string(part))
	}
	return parts
}

// QR is the path of the QR code.
func (w wallet) QR() (string, error) { return qr(w.Address) }

// A network carries coins. The same coin on another network is lost, so people have to choose it.
type network struct {
	ID, Name string
	Standard string // how wallet apps call it, like "TRC-20"
	Icon     string // in static/coins/
	Wallet   string
	LowFee   bool // sending costs only some cents
}

var (
	bitcoin  = network{"bitcoin", "Bitcoin", "", "btc", "bitcoin", false}
	ethereum = network{"ethereum", "Ethereum", "ERC-20", "eth", "ethereum", false}
	bnbChain = network{"bnb", "BNB Chain", "BEP-20", "bnb", "ethereum", true}
	solana   = network{"solana", "Solana", "", "sol", "solana", true}
	// These three have the same addresses as Ethereum too.
	base     = network{"base", "Base", "", "base", "ethereum", true}
	arbitrum = network{"arbitrum", "Arbitrum", "", "arbitrum", "ethereum", true}
	polygon  = network{"polygon", "Polygon", "", "polygon", "ethereum", true}
	tron     = network{"tron", "Tron", "TRC-20", "trx", "tron", false}
)

// A coin is what people can give, and its networks. The first one is chosen at first, so it has a
// low fee, if the coin has such a network.
type coin struct {
	ID, Short, Name string
	Networks        []network
}

var coins = []coin{
	{"btc", "BTC", "Bitcoin", []network{bitcoin}},
	{"eth", "ETH", "Ethereum", []network{base, arbitrum, ethereum}},
	{"sol", "SOL", "Solana", []network{solana}},
	{"usdt", "USDT", "Tether", []network{solana, tron, bnbChain, ethereum, arbitrum, polygon}},
	{"usdc", "USDC", "USD Coin", []network{solana, base, bnbChain, ethereum, arbitrum, polygon}},
}

// gifts are the wallets and coins of the page donate/. It only exists if there is an address.
type gifts struct {
	Wallets []wallet
	Coins   []coin
	First   string // the coin that the page shows at first
}

func newGifts(wallets []wallet) gifts {
	var g gifts
	for _, w := range wallets {
		if w.Address != "" {
			g.Wallets = append(g.Wallets, w)
		}
	}
	for _, c := range coins {
		c.Networks = slices.DeleteFunc(slices.Clone(c.Networks), func(n network) bool {
			return !slices.ContainsFunc(g.Wallets, func(w wallet) bool { return w.ID == n.Wallet })
		})
		if len(c.Networks) == 0 {
			continue
		}
		g.Coins = append(g.Coins, c)
		if g.First == "" || c.ID == "usdt" { // most people have it, and its price is always the same
			g.First = c.ID
		}
	}
	return g
}

// Stable says that one coin is always worth about one dollar.
func (c coin) Stable() bool { return c.ID == "usdt" || c.ID == "usdc" }

// A set is a number of teas that people can choose. They can also type another amount.
type set struct{ Teas int }

const teaPrice = 25 // cents, and nobody can give less

// Price is in dollars, like "0.75".
func (s set) Price() string { return fmt.Sprintf("%.2f", float64(s.Teas*teaPrice)/100) }

// Sets are the choices, and the second one is chosen at first.
func (gifts) Sets() []set { return []set{{1}, {3}, {5}} }

// Gifts is for the pages.
func (*site) Gifts() gifts { return newGifts(wallets) }

// donate adds the page donate/, if there is an address.
func donate(translated func(name, template string, p page) error, l *locale) error {
	if len(newGifts(wallets).Coins) == 0 {
		return nil
	}
	return translated("donate/index.html", "donate.html", page{Path: "donate/", Title: l.text("Donate to Oopsdex"), Script: "donate.js", Uses: "tea.js", Policy: donatePolicy,
		Description: l.text("Oopsdex is free. If it helped you, give something back with Bitcoin, Ethereum, Solana, USDT or USDC.")})
}
