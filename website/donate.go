package main

import (
	"cmp"
	"slices"

	"github.com/ultradevx/oopsdex/internal/gifts"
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
func (w wallet) QR() (string, error) { return qr(w.Address) }

// A network carries coins. The same coin on another network is lost, so people have to choose it.
type network struct {
	ID, Name string
	Standard string // how wallet apps call it, like "TRC-20"
	Icon     string // in static/coins/
	Wallet   string
	LowFee   bool // sending costs only some cents
	Chain    int  // the number of a network like Ethereum, from https://chainid.network
}

// Token is the address of a coin on Solana that isn't SOL. Only there, a link to pay needs it (qr.js).
func (n network) Token(coin string) string {
	if n.Wallet != "solana" {
		return ""
	}
	return gifts.Contract(n.ID, coin)
}

// OKX is the name of the network in the OKX exchange, if people could think that it's another one:
// https://www.okx.com/en-us/fees/withdrawal-info. For BNB Chain:
// https://www.okx.com/en-us/help/how-do-i-select-the-correct-network-for-my-crypto-withdrawals-and-deposits
func (n network) OKX(coin string) string {
	name := map[string]string{"bnb": "BNB Smart Chain", "arbitrum": "Arbitrum One"}[n.ID]
	if coin == "usdt" && (n.ID == "arbitrum" || n.ID == "polygon") {
		return cmp.Or(name, n.Name) + " (USDT0)"
	}
	return name
}

// ChainOf is only for ETH itself. With it, a link says "this many ETH", so it must never be there for a
// token like USDT.
func (n network) ChainOf(coin string) int {
	if coin != "eth" || gifts.Contract(n.ID, coin) != "" {
		return 0
	}
	return n.Chain
}

var (
	bitcoin  = network{"bitcoin", "Bitcoin", "", "btc", "bitcoin", false, 0}
	ethereum = network{"ethereum", "Ethereum", "ERC-20", "eth", "ethereum", false, 1}
	bnbChain = network{"bnb", "BNB Chain", "BEP-20", "bnb", "ethereum", true, 56}
	solana   = network{"solana", "Solana", "", "sol", "solana", true, 0}
	// These three have the same addresses as Ethereum too.
	base     = network{"base", "Base", "", "base", "ethereum", true, 8453}
	arbitrum = network{"arbitrum", "Arbitrum", "", "arbitrum", "ethereum", true, 42161}
	polygon  = network{"polygon", "Polygon", "", "polygon", "ethereum", true, 137}
	tron     = network{"tron", "Tron", "TRC-20", "trx", "tron", false, 0}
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

// Asks returns the decimals of a coin that the page pay/ can ask a wallet for, or 0.
func (g giftPage) Asks(c coin, n network) int {
	for _, p := range newPayPage(g.Wallets).Payments {
		if p.Coin.ID == c.ID && p.Network.ID == n.ID {
			return p.Decimals()
		}
	}
	return 0
}

// Stable says that one coin is always worth about one dollar.
func (c coin) Stable() bool { return c.ID == "usdt" || c.ID == "usdc" }

// A drink is one of the teas to choose. People can also type another amount.
type drink struct {
	Price string // in dollars
	Cup   string // the names are in donate.html, for the translations
}

// Least is the smallest amount that somebody can type, in dollars. Our bot has it too (bot/amount.js).
func (giftPage) Least() string { return "0.10" }

// Drinks are the choices. The second one is chosen at first.
func (giftPage) Drinks() []drink {
	return []drink{{"0.25", "cup"}, {"1", "tray"}, {"3", "mug"}, {"5", "teapot"}}
}

// Gifts is for the pages.
func (*site) Gifts() giftPage { return newGifts(wallets) }

// donate adds the page donate/, if there is an address.
func donate(translated func(name, template string, p page) error, l *locale) error {
	if len(newGifts(wallets).Coins) == 0 {
		return nil
	}
	return translated("donate/index.html", "donate.html", page{Path: "donate/", Title: l.text("Donate to Oopsdex"), Script: "donate.js", Uses: "tea.js", Policy: donatePolicy,
		Description: l.text("Oopsdex is free. If it helped you, give something back with Bitcoin, Ethereum, Solana, USDT or USDC.")})
}
