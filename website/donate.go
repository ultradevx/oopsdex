package main

import (
	"slices"

	payments "github.com/ultradevx/oopsdex/internal/gifts"
	"github.com/ultradevx/oopsdex/internal/qr"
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

// Short is what people compare at first: six letters from both ends. Those that all addresses of a kind
// have at the start don't count. With fewer letters, a wrong address that looks the same is easy to make.
func (w wallet) Short() string {
	start := 6 + map[string]int{"bitcoin": len("bc1p"), "ethereum": len("0x"), "tron": len("T")}[w.ID]
	return w.Address[:start] + "…" + w.Address[len(w.Address)-6:]
}

// QR is the path of the QR code.
func (w wallet) QR() (string, error) { return qr.Path(w.Address) }

// A network carries coins. The same coin on another network is lost, so people have to choose it.
type network struct {
	ID, Name string
	Standard string // how wallet apps call it, like "TRC-20"
	Icon     string // in static/coins/
	Wallet   string
	LowFee   bool // sending costs only some cents
}

// Explorer is the public page of the network. The ID of a payment comes after it.
func (n network) Explorer() string { return payments.Explorers[n.ID] }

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

// giftPage has the wallets and coins of the page donate/. It only exists if there is an address.
type giftPage struct {
	Wallets []wallet
	Coins   []coin
	First   string // the coin that the page shows at first
}

func newGifts(wallets []wallet) giftPage {
	var g giftPage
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

// Least is the smallest amount that somebody can type, in dollars. OKX sends no USDT below 2, and an exact amount
// is up to one cent below the dollars, so 2 dollars aren't enough. Our bot would also take less (bot/amount.js).
func (giftPage) Least() string { return "2.50" }

// Drinks are the choices. The first one is chosen at first.
func (giftPage) Drinks() []payments.Drink { return payments.Drinks }

// Gifts is for the pages.
func (*site) Gifts() giftPage { return newGifts(wallets) }

// donate adds the page donate/, if there is an address.
func donate(translated func(name, template string, p page) error, l *locale) error {
	if len(newGifts(wallets).Coins) == 0 {
		return nil
	}
	return translated("donate/index.html", "donate.html", page{Path: "donate/", Title: l.text("Donate to Oopsdex"), Script: "donate.js", Uses: "tea.js teas.js", Policy: donatePolicy,
		Description: l.text("Oopsdex is free. If it helped you, give something back with Bitcoin, Ethereum, Solana, USDT or USDC.")})
}
