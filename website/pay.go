package main

import "github.com/ultradevx/oopsdex/internal/gifts"

// The page pay/ opens in the browser of a wallet app, like OKX, and asks the wallet for one payment. For USDT
// and USDC on a network like Ethereum, no QR code can do that (static/qr.js). Its link only says which
// coin, which network and how much. Where the money goes is always from here, and never from the link.

// A payment is one coin on one network that the page can ask for.
type payment struct {
	Coin    coin
	Network network
}

// ID is how the link calls it, like "polygon-usdt".
func (p payment) ID() string { return p.Network.ID + "-" + p.Coin.ID }

// Token is the contract of the coin, or nothing for ETH.
func (p payment) Token() string { return gifts.Contract(p.Network.ID, p.Coin.ID) }

func (p payment) Decimals() int { return gifts.Decimals(p.Network.ID, p.Coin.ID) }

// payPage has only the networks like Ethereum. They all have the same address, and work in the same way.
type payPage struct {
	To       wallet
	Payments []payment
}

// Ends is the start and the end of the address, which people compare at first.
func (p payPage) Ends() string { return p.To.Address[:8] + "…" + p.To.Address[len(p.To.Address)-6:] }

func newPayPage(wallets []wallet) payPage {
	var page payPage
	for _, w := range wallets {
		if w.ID == "ethereum" {
			page.To = w
		}
	}
	for _, c := range newGifts(wallets).Coins {
		for _, n := range c.Networks {
			if n.Wallet == "ethereum" {
				page.Payments = append(page.Payments, payment{c, n})
			}
		}
	}
	return page
}

// Pay is for the page.
func (*site) Pay() payPage { return newPayPage(wallets) }

// pay adds the page pay/, if there is an address. It has no description, so no search engine shows it:
// without the link from donate/, it can't do anything.
func pay(translated func(name, template string, p page) error, l *locale) error {
	if len(newPayPage(wallets).Payments) == 0 {
		return nil
	}
	return translated("pay/index.html", "pay.html", page{Path: "pay/", Title: l.text("Buy Oopsie a tea"), Script: "pay.js", Uses: "wallet.js"})
}
