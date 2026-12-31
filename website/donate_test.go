package main

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/big"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// The addresses that people send money to, once more. If this test fails and you didn't want to
// change an address, somebody else did: don't merge it, and ask the owner of Oopsdex.
var trusted = map[string]string{
	"bitcoin":  "bc1pc5zwwn6hna0wfe34m56gr77y5ww0hmdn9vt49kl0s0dpzfrl23ks3q4dgf",
	"ethereum": "0xa99daea41a930b3bc5ca6846b8c79a12cfb799a5",
	"solana":   "DVR8Wcfn3scPsPriXoZqadn3KU76WSdzQezAojXAgdcE",
	"tron":     "TFXz9hV2fpSLMAeroogTn6ShrgNkNWAVgS",
}

// Public examples from the documentation of these networks. Never send anything there.
var examples = []wallet{
	{"bitcoin", "Bitcoin", "bc1qar0srrr7xfkvy5l643lydnw9re59gtzzwf5mdq"},
	{"ethereum", "Ethereum, BNB Chain", "0x5aAeb6053F3E94C9b9A09f33669435E7Ef1BeAed"},
	{"solana", "Solana", "TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA"},
	{"tron", "Tron", "TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t"},
}

func TestAddresses(t *testing.T) {
	for _, w := range wallets {
		if want, ok := trusted[w.ID]; !ok || w.Address != want {
			t.Errorf("%s has the address %q, and this test knows %q. Did the owner of Oopsdex change it?", w.ID, w.Address, want)
		}
		if err := checkAddress(w); w.Address != "" && err != nil {
			t.Errorf("%s: %v", w.ID, err)
		}
	}
	for _, w := range examples {
		if err := checkAddress(w); err != nil {
			t.Errorf("%s: %v", w.ID, err)
		}
		// One wrong letter. Addresses of Solana have nothing to find that, and Ethereum
		// hides it in capital letters. So always compare them.
		if w.ID == "bitcoin" || w.ID == "tron" {
			w.Address = w.Address[:9] + "2" + w.Address[10:]
			if checkAddress(w) == nil {
				t.Errorf("%s: %s has a wrong letter, but the test doesn't find it", w.ID, w.Address)
			}
		}
	}
}

var ethereumAddress = regexp.MustCompile(`^0x[0-9a-fA-F]{40}$`)

// checkAddress finds an address of another network, and most typing mistakes.
func checkAddress(w wallet) error {
	switch w.ID {
	case "ethereum":
		if !ethereumAddress.MatchString(w.Address) {
			return fmt.Errorf("%q isn't an address", w.Address)
		}
		return nil
	case "solana":
		if data, err := base58(w.Address); err != nil || len(data) != 32 {
			return fmt.Errorf("%q isn't an address: %d bytes, %v", w.Address, len(data), err)
		}
		return nil
	case "bitcoin":
		if strings.HasPrefix(w.Address, "bc1") {
			return bech32(w.Address)
		}
	}
	data, err := base58(w.Address)
	if err != nil || len(data) != 25 || (w.ID == "tron") != (data[0] == 0x41) {
		return fmt.Errorf("%q isn't an address: %d bytes, %v", w.Address, len(data), err)
	}
	sum := sha256.Sum256(data[:21])
	if sum = sha256.Sum256(sum[:]); string(sum[:4]) != string(data[21:]) {
		return fmt.Errorf("%q has a wrong letter", w.Address)
	}
	return nil
}

func base58(text string) ([]byte, error) {
	n := new(big.Int)
	for _, r := range text {
		i := strings.IndexRune("123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz", r)
		if i < 0 {
			return nil, fmt.Errorf("it can't have the letter %q", r)
		}
		n.Add(n.Mul(n, big.NewInt(58)), big.NewInt(int64(i)))
	}
	zeros := len(text) - len(strings.TrimLeft(text, "1"))
	return append(make([]byte, zeros), n.Bytes()...), nil
}

// bech32 checks the last six letters of an address like bc1q… or bc1p…, which come from all others.
func bech32(text string) error {
	sum := 1
	values := []int{3, 3, 0, 2, 3} // "bc"
	for _, r := range text[3:] {
		i := strings.IndexRune("qpzry9x8gf2tvdw0s3jn54khce6mua7l", r)
		if i < 0 {
			return fmt.Errorf("%q can't have the letter %q", text, r)
		}
		values = append(values, i)
	}
	for _, v := range values {
		top := sum >> 25
		sum = sum&0x1ffffff<<5 ^ v
		for i, g := range []int{0x3b6a57b2, 0x26508e6d, 0x1ea119fa, 0x3d4233dd, 0x2a1462b3} {
			if top>>i&1 == 1 {
				sum ^= g
			}
		}
	}
	want := 1
	if text[3] != 'q' { // the newer addresses, like bc1p…
		want = 0x2bc830a3
	}
	if sum != want {
		return fmt.Errorf("%q has a wrong letter", text)
	}
	return nil
}

// TestShort looks at the short addresses: six letters at both ends, without those that all have.
func TestShort(t *testing.T) {
	for i, want := range []string{"bc1qar0srr…wf5mdq", "0x5aAeb6…1BeAed", "Tokenk…3VQ5DA", "TR7NHqj…gjLj6t"} {
		if got := examples[i].Short(); got != want {
			t.Errorf("%s is %s, want %s", examples[i].Address, got, want)
		}
	}
}

// TestQR compares our QR codes with those of another program, the package qrcode for Python.
func TestQR(t *testing.T) {
	for text, want := range map[string]string{
		"A":                     "1d4143e96ac06624",
		examples[0].Address:     "75033021a3969441",
		strings.Repeat("x", 62): "93b8f2cce9ff066b",
	} {
		code, err := qr(text)
		if err != nil {
			t.Fatal(err)
		}
		var rows [qrSize]uint64
		for _, part := range strings.Split(strings.TrimSuffix(code, "z"), "z") {
			var column, row, length int
			if _, err := fmt.Sscanf(part, "M%d %dh%d", &column, &row, &length); err != nil {
				t.Fatal(part, err)
			}
			for i := range length {
				rows[row] |= 1 << (qrSize - 1 - column - i)
			}
		}
		var all []string
		for _, row := range rows {
			all = append(all, fmt.Sprintf("%09x", row))
		}
		sum := sha256.Sum256([]byte(strings.Join(all, ",")))
		if got := hex.EncodeToString(sum[:8]); got != want {
			t.Errorf("the QR code of %q is another one: %s, not %s", text, got, want)
		}
	}
	for _, text := range []string{"", strings.Repeat("x", 63)} {
		if _, err := qr(text); err == nil {
			t.Errorf("a QR code can't have %d letters", len(text))
		}
	}
}

var hiddenPay = regexp.MustCompile(`data-pay="[^>]* hidden>`)

// TestDonatePage builds the page with addresses, with only one, and with none.
func TestDonatePage(t *testing.T) {
	before := wallets
	t.Cleanup(func() { wallets = before })

	wallets = examples
	_, files := buildSite(t)
	for _, folder := range []string{"", "ckb/"} {
		page := strings.ReplaceAll(string(files[folder+"donate/index.html"]), "\r\n", "\n") // Git on Windows changes the line ends
		for _, w := range examples {
			code, err := qr(w.Address)
			if err != nil {
				t.Fatal(err)
			}
			for _, part := range []string{`d="` + code + `"`, "<span>" + strings.Join(w.Parts(), "</span><span>") + "</span>", w.Address + "</code></li>", ">" + w.Short() + "</b>"} {
				if strings.Count(page, part) != 1 {
					t.Errorf("%sdonate/ doesn't have the address of %s exactly once: %q", folder, w.ID, part)
				}
			}
		}
		for _, c := range coins {
			for _, n := range c.Networks {
				if !strings.Contains(page, fmt.Sprintf(`data-pay="%s %s" data-wallet="%s"`, c.ID, n.ID, n.Wallet)) {
					t.Errorf("%sdonate/ has no %s on %s", folder, c.Short, n.Name)
				}
				// With one of these two, a wallet can fill in the amount. The wrong one could send the money away.
				token, chain := "", ""
				if c.Stable() && n.ID == "solana" {
					token = fmt.Sprintf(` data-token="%s"`, map[string]string{"usdt": "Es9vMFrzaCERmJfrF4H2FYD4KCoNkY11McCe8BenwNYB", "usdc": "EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v"}[c.ID])
				}
				if c.ID == "eth" {
					chain = fmt.Sprintf(` data-chain="%d"`, map[string]int{"ethereum": 1, "base": 8453, "arbitrum": 42161}[n.ID])
				}
				// The page pay/ can only ask for these. Bitcoin, Solana and Tron work in other ways.
				asks := ""
				if n.Wallet == "ethereum" {
					asks = fmt.Sprintf(` data-decimals="%d"`, map[bool]int{true: 18, false: 6}[c.ID == "eth" || n.ID == "bnb"])
				}
				low := ""
				if n.LowFee {
					low = " data-low"
				}
				// In the OKX exchange, these networks have another name.
				okx := map[string]string{"bnb": "BNB Smart Chain", "arbitrum": "Arbitrum One", "arbitrum usdt": "Arbitrum One (USDT0)", "polygon usdt": "Polygon (USDT0)"}
				called := cmp.Or(okx[n.ID+" "+c.ID], okx[n.ID])
				if called != "" {
					called = fmt.Sprintf(` data-okx="%s"`, called)
				}
				if want := fmt.Sprintf(`data-pay="%s %s" data-wallet="%s" data-name="%s"%s%s%s%s%s`, c.ID, n.ID, n.Wallet, n.Name, low, token, chain, called, asks); !strings.Contains(page, want+">") && !strings.Contains(page, want+" hidden>") {
					t.Errorf("%sdonate/ has other links for %s on %s, not %s", folder, c.Short, n.Name, want)
				}
				if files["coins/"+n.Icon+".svg"] == nil || files["coins/"+c.ID+".svg"] == nil {
					t.Errorf("%s on %s has no picture", c.Short, n.Name)
				}
			}
		}
		if n := strings.Count(page, "data-pay=") - len(hiddenPay.FindAllString(page, -1)); n != 1 {
			t.Errorf("%sdonate/ shows %d addresses at first, not one", folder, n)
		}
	}
	if !strings.Contains(string(files["support/index.html"]), "donate/") {
		t.Error("support/ doesn't lead to donate/")
	}

	// The page chooses the first network for people who don't know them.
	for _, c := range coins {
		cheap := slices.ContainsFunc(c.Networks, func(n network) bool { return n.LowFee })
		if cheap && !c.Networks[0].LowFee {
			t.Errorf("%s starts with %s, and other networks cost less", c.Short, c.Networks[0].Name)
		}
	}

	wallets = examples[2:3]
	g := newGifts(wallets)
	if len(g.Coins) != 3 || g.First != "usdt" || len(g.Coins[1].Networks) != 1 {
		t.Errorf("with only Solana, the page has %+v", g)
	}

	wallets = nil
	_, files = buildSite(t)
	if files["donate/index.html"] != nil || strings.Contains(string(files["support/index.html"]), "donate/") {
		t.Error("without an address, nobody should see donate/")
	}
}
