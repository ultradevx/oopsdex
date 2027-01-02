package gifts

import (
	"context"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

// busy are public addresses that get payments all the time: exchanges, a mining pool, and contracts
// where people change coins. Our own ones can't show whether the sources still answer in the same
// way, because they are often quiet. enough is how far the test looks back.
var busy = []struct {
	name   string
	enough time.Duration
	Wallet
}{
	{"an exchange", 7 * 24 * time.Hour, Wallet{"bitcoin", "34xp4vRoCGJym3xR7yCVPFHoCNxv4Twseo", []string{"btc"}}},
	{"wrapped ETH", 25 * time.Minute, Wallet{"ethereum", "0xc02aaa39b223fe8d0a0e5c4f27ead9083c756cc2", []string{"eth"}}},
	{"wrapped ETH", 30 * time.Minute, Wallet{"arbitrum", "0x82af49447d8a07e3bd95bd0d56f35241523fbab1", []string{"eth"}}},
	{"Uniswap, USDC", 2 * time.Hour, Wallet{"ethereum", "0x88e6a0c2ddd26feeb64f039a2c41296fcb3f5640", []string{"eth", "usdt", "usdc"}}},
	{"Uniswap, USDT", 2 * time.Hour, Wallet{"ethereum", "0x11b815efb8f581194ae79006d24e0d814b7697f6", []string{"eth", "usdt", "usdc"}}},
	{"Uniswap, USDC", 30 * time.Minute, Wallet{"base", "0xd0b53d9277642d899df5c87a3966a349a798f224", []string{"eth", "usdc"}}},
	{"Uniswap, USDC", 2 * time.Hour, Wallet{"arbitrum", "0xc6962004f452be9203591991d15f6b388e09e8d0", []string{"eth", "usdt", "usdc"}}},
	{"Uniswap, USDT", 2 * time.Hour, Wallet{"arbitrum", "0x641c00a822e8b671738d32a431a4fb6074e5c79d", []string{"eth", "usdt", "usdc"}}},
	{"Uniswap, USDC", 2 * time.Hour, Wallet{"polygon", "0xa4d8c89f0c20efbe54cba9e7e7a7e509056228d9", []string{"usdt", "usdc"}}},
	{"PancakeSwap, USDT", 30 * time.Minute, Wallet{"bnb", "0x16b9a82891338f9ba80e2d6970fdda79d1eb0dae", []string{"usdt", "usdc"}}},
	{"Raydium", 30 * time.Second, Wallet{"solana", "5Q544fKrFoe6tsEbD7S8EmxGTJYAKtTVhAW5Q5pge4j1", []string{"sol", "usdt", "usdc"}}},
	{"Jito", 2 * time.Minute, Wallet{"solana", "96gYZGLnJYVFmbjzopPSU6QiEV5fGqZNyN9nmNhvrZU5", []string{"sol", "usdt", "usdc"}}},
	{"Tether", 60 * 24 * time.Hour, Wallet{"tron", "TKHuVq1oKVruCGLvqVexFs6dawKv6fQgFs", []string{"usdt"}}},
	{"an exchange", 60 * 24 * time.Hour, Wallet{"tron", "TNXoiAJ3dct8Fjg4M9fkLFh9S2v9TXc32G", []string{"usdt"}}},
}

// TestOnline asks the real sources. Only .github/workflows/gifts.yml does that.
func TestOnline(t *testing.T) {
	if os.Getenv("OOPSDEX_ONLINE") == "" {
		t.Skip("only with OOPSDEX_ONLINE=1")
	}
	for _, b := range busy {
		t.Run(b.Network+" "+b.name, func(t *testing.T) { // one after the other, because the sources count our questions
			time.Sleep(6 * time.Second)
			w, now := b.Wallet, time.Now()
			since := now.Add(-b.enough)
			// The first address isn't there, like before our first build.
			from := online("https://oopsdex.com/no-gifts.json", "")
			if w.Network == "solana" { // these addresses have too many payments for the RPC, so this is the Portal
				from.rpc = &reader{address: "http://127.0.0.1:1", most: time.Second, tries: 1}
			}
			ctx, stop := context.WithTimeout(t.Context(), allTime)
			defer stop()
			g, warnings := find(ctx, []Wallet{w}, since.UTC(), now.UTC(), from)
			for _, err := range warnings {
				if text := err.Error(); strings.Contains(text, ": 429 ") || strings.Contains(text, ": 5") {
					t.Skip("the source is busy, which says nothing about its answers:", err)
				}
				t.Error(err)
			}
			seen := map[string]int{}
			for i, one := range g.List {
				seen[one.Coin]++
				if i < 4 {
					t.Logf("%s %s from %q at %s, %s", one.Amount, one.Coin, one.From, one.Time.Format(time.RFC3339), one.ID)
				}
			}
			t.Logf("%s: %v, next %d", w.Network, seen, g.Next[w.Network])
			if len(g.List) == 0 {
				t.Error("no payment at all: maybe this address isn't busy any more")
			}
		})
	}
}

// TestOnlineRPC looks for the first tea that somebody paid with USDT, in both sources for Solana. It stays
// there forever, and a search reads the oldest ones first, so it always finds it.
func TestOnlineRPC(t *testing.T) {
	if os.Getenv("OOPSDEX_ONLINE") == "" {
		t.Skip("only with OOPSDEX_ONLINE=1")
	}
	const before = 488348000
	w := Wallet{"solana", "DVR8Wcfn3scPsPriXoZqadn3KU76WSdzQezAojXAgdcE", []string{"usdt"}} // like in website/donate.go
	s := search{w, before, time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC), time.Now(), map[string]bool{w.Address: true}}
	for _, name := range []string{"RPC", "Portal"} {
		t.Run(name, func(t *testing.T) {
			ctx, stop := context.WithTimeout(t.Context(), time.Minute)
			defer stop()
			from := online("", "")
			var list []Gift
			var next int64
			var err error
			if name == "RPC" {
				list, next, err = readRPC(ctx, from.rpc, s)
			} else {
				list, next, err = readPortal(ctx, from.portal, "solana-mainnet", s, solanaQuery(s), readSolana)
			}
			i := slices.IndexFunc(list, func(g Gift) bool { return strings.HasPrefix(g.ID, "33f8Wkde3q") })
			if i < 0 && err != nil && (strings.Contains(err.Error(), ": 429 ") || strings.Contains(err.Error(), ": 5")) {
				t.Skip("the source is busy, which says nothing about its answers:", err)
			}
			if i < 0 || next <= before {
				t.Fatalf("got %d gifts, next is %d: %v", len(list), next, err)
			}
			first := list[i]
			if first.Units != "2493594" || first.Coin != "usdt" || first.Time.Unix() != 1798753509 || first.From == "" {
				t.Errorf("the first tea is %s %s at %s, %.10s", first.Units, first.Coin, first.Time, first.ID)
			}
			t.Logf("%d gifts, next is %d: %v", len(list), next, err)
		})
	}
}
