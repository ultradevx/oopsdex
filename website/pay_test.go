package main

import (
	"fmt"
	"html"
	"maps"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// Where the page pay/ lets a wallet send money, once more. A wrong contract, or a wrong number of decimals,
// costs people their money. So compare each letter with the pages in internal/gifts/coins.go before you
// change one.
var knownPayments = map[string]string{
	"ethereum-eth":  `data-chain="1" data-token="" data-decimals="18"`,
	"ethereum-usdt": `data-chain="1" data-token="0xdac17f958d2ee523a2206206994597c13d831ec7" data-decimals="6"`,
	"ethereum-usdc": `data-chain="1" data-token="0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48" data-decimals="6"`,
	"base-eth":      `data-chain="8453" data-token="" data-decimals="18"`,
	"base-usdc":     `data-chain="8453" data-token="0x833589fcd6edb6e08f4c7c32d4f71b54bda02913" data-decimals="6"`,
	"arbitrum-eth":  `data-chain="42161" data-token="" data-decimals="18"`,
	"arbitrum-usdt": `data-chain="42161" data-token="0xfd086bc7cd5c481dcc9c85ebe478a1c0b69fcbb9" data-decimals="6"`,
	"arbitrum-usdc": `data-chain="42161" data-token="0xaf88d065e77c8cc2239327c5edb3a432268e5831" data-decimals="6"`,
	"polygon-usdt":  `data-chain="137" data-token="0xc2132d05d31c914a87c6611c10748aeb04b58e8f" data-decimals="6"`,
	"polygon-usdc":  `data-chain="137" data-token="0x3c499c542cef5e3811e1192ce70d8cc03d5c3359" data-decimals="6"`,
	"bnb-usdt":      `data-chain="56" data-token="0x55d398326f99059ff775485246999027b3197955" data-decimals="18"`,
	"bnb-usdc":      `data-chain="56" data-token="0x8ac76a51cc950d9822d68b83fe1ad97b32cd580d" data-decimals="18"`,
}

var (
	asks      = regexp.MustCompile(`<p class="coin" data-pay="([^"]+)" data-coin="([^"]+)" data-short="[^"]+" data-network="[^"]+" (data-chain="[^"]*" data-token="[^"]*" data-decimals="[^"]*") hidden>`)
	methods   = regexp.MustCompile(`"([a-z]+_\w+)"`)
	forbidden = regexp.MustCompile(`localStorage|sessionStorage|indexedDB|cookie|fetch\(|XMLHttpRequest|WebSocket|sendBeacon|parseFloat|Math\.`)
)

// TestPayPage checks what the page can ask a wallet for, and that only its link leads to it.
func TestPayPage(t *testing.T) {
	s, files := buildSite(t)
	for _, l := range s.languages {
		name := l.Folder() + "pay/index.html"
		page := string(files[name])
		got := map[string]string{}
		for _, m := range asks.FindAllStringSubmatch(page, -1) {
			got[m[1]] = m[3]
			if !strings.HasSuffix(m[1], "-"+m[2]) {
				t.Errorf("%s: %s is about %s", name, m[1], m[2])
			}
		}
		if !maps.Equal(got, knownPayments) || strings.Count(page, "data-pay=") != len(knownPayments) {
			t.Errorf("%s asks for other payments than this test knows:\n%v", name, got)
		}
		to := trusted["ethereum"]
		if parts := "<span>" + strings.Join(wallet{Address: to}.Parts(), "</span><span>") + "</span></code>"; strings.Count(page, parts) != 1 {
			t.Errorf("%s doesn't have our address exactly once", name)
		}
		if want := fmt.Sprintf(">%s…%s</b>", to[:8], to[36:]); strings.Count(page, want) != 1 {
			t.Errorf("%s doesn't have the short address %s", name, want)
		}
		if !strings.Contains(page, `<meta name="robots" content="noindex">`) || strings.Contains(string(files["sitemap.xml"]), l.Folder()+"pay/") {
			t.Errorf("search engines must not find %s", name)
		}
		if !strings.Contains(html.UnescapeString(page), `content="`+pagePolicy+`"`) {
			t.Errorf("%s doesn't have the strict rule of the other pages", name)
		}
	}
	for name, data := range files {
		if strings.HasSuffix(name, ".html") && !strings.HasSuffix(name, "pay/index.html") && strings.Contains(string(data), `pay/"`) {
			t.Errorf("%s has a link to pay/, which does nothing without a coin and an amount", name)
		}
	}

	// Money needs whole numbers, and the page must not keep or send anything. The browser test calls each of these methods.
	scripts := string(files["pay.js"]) + string(files["wallet.js"])
	var used []string
	for _, m := range methods.FindAllStringSubmatch(scripts, -1) {
		used = append(used, m[1])
	}
	slices.Sort(used)
	if want := []string{"eth_chainId", "eth_requestAccounts", "eth_sendTransaction", "wallet_switchEthereumChain"}; !slices.Equal(used, want) {
		t.Errorf("the page asks the wallet for %v, not only once for each of %v", used, want)
	}
	if m := forbidden.FindString(scripts); m != "" {
		t.Errorf("the scripts of pay/ use %s", m)
	}
}

// TestPayPageWithoutAddress checks that the page is gone together with the address.
func TestPayPageWithoutAddress(t *testing.T) {
	before := wallets
	t.Cleanup(func() { wallets = before })
	wallets = examples[2:] // Solana and Tron
	if _, files := buildSite(t); files["pay/index.html"] != nil {
		t.Error("without an address for these networks, there must be no page pay/")
	}
}
