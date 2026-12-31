package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	payments "github.com/ultradevx/oopsdex/internal/gifts"
)

// TestGiftWallets checks that each coin on the page donate/ also gets into the thank-you list.
func TestGiftWallets(t *testing.T) {
	list := giftWallets()
	n := 0
	for _, w := range list {
		for _, c := range w.Coins {
			n++
			if !payments.Knows(w.Network, c) {
				t.Errorf("%s on %s has no source in internal/gifts", c, w.Network)
			}
		}
		if i := slices.IndexFunc(wallets, func(one wallet) bool { return one.Address == w.Address }); i < 0 {
			t.Errorf("%s has an unknown address: %s", w.Network, w.Address)
		}
	}
	want := 0
	for _, c := range coins {
		want += len(c.Networks)
	}
	if n != want || len(list) != 8 {
		t.Errorf("got %d coins on %d networks, want %d: %+v", n, len(list), want, list)
	}
}

// TestThanksPage builds the page without gifts, and with some.
func TestThanksPage(t *testing.T) {
	before := names
	t.Cleanup(func() { names, ours = before, map[string]bool{} })
	ours = map[string]bool{"our-own": true}
	names = map[string]string{"with-a-name": "Sara <3"}

	s, files := buildSite(t)
	if page := string(files["donate/index.html"]); !strings.Contains(page, "Nobody bought a tea yet") || strings.Contains(page, `class="teas"`) || strings.Contains(page, `id="pages"`) {
		t.Error("without a gift, the page must say it")
	}
	if files["gifts.json"] != nil {
		t.Error("without -online, there must be no gifts.json")
	}
	s.setTeas(&payments.Gifts{List: []payments.Gift{}, Next: map[string]int64{"tron": 5}})
	empty, err := s.build()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(empty["donate/index.html"]), "Nobody bought a tea yet") || string(empty["gifts.json"]) != `{"gifts":[],"next":{"tron":5}}` {
		t.Errorf("before the first gift, gifts.json is %s", empty["gifts.json"])
	}

	day := time.Date(2025, 12, 25, 23, 30, 0, 0, time.UTC)
	found := &payments.Gifts{Next: map[string]int64{"tron": 6}, List: []payments.Gift{
		{ID: "with-a-name", Coin: "usdc", Network: "solana", Amount: "10", From: "7xKXtg2CW87d97TXJSDpbD5jBkheTqA83TZRuJosgAsU", Time: day, Name: "Not this one"},
		{ID: "0x" + strings.Repeat("a1", 32), Coin: "eth", Network: "base", Amount: "0.002", From: "0x3f00000000000000000000000000000000a91c", Time: day},
		{ID: "c", Coin: "btc", Network: "bitcoin", Amount: "0.0001", Time: day},
		{ID: "d", Coin: "doge", Network: "dogecoin", Amount: "5", From: "a coin that we don't take any more", Time: day},
		{ID: "our-own", Coin: "sol", Network: "solana", Amount: "77", Time: day},
		{ID: "e", Coin: "usdt", Network: "tron", Amount: "25", From: "<script>alert(1)</script>", Time: day},
		{ID: "f", Coin: "sol", Network: "solana", Amount: "0.5", From: "7xKXtg2CW87d97TXJSDpbD5jBkheTqA83TZRuJosgAsU", Time: day, Name: "سارا"},
	}}
	s.setTeas(found)
	files, err = s.build()
	if err != nil {
		t.Fatal(err)
	}
	for folder, want := range map[string][]string{
		"": {"5 teas so far.",
			`<b class="who" dir="auto">Sara &lt;3</b>`, "25 December 2025, Solana<", "10 <small>USDC</small>",
			`<b class="who" translate="no" dir="ltr">0x3f0…a91c</b>`, `25 December 2025, Base <a href="https://basescan.org/tx/0x` + strings.Repeat("a1", 32) + `" rel="noopener">See the payment</a><`, "0.002 <small>ETH</small>",
			`<b class="who">Somebody</b>`, "25 December 2025<", "0.0001 <small>BTC</small>",
			"&lt;scri…ipt&gt;</b>", "25 December 2025, Tron<", "25 <small>USDT</small>",
			`<b class="who" dir="auto">سارا</b>`, "0.5 <small>SOL</small>",
			`<nav class="pages" id="pages" aria-label="More teas" hidden>`},
		"tr/": {"Şu ana kadar 5 çay.", "Sara &lt;3", ">Biri</b>"},
	} {
		page := string(files[folder+"donate/index.html"])
		_, rest, _ := strings.Cut(page, `id="thanks"`)
		for _, part := range want { // in this order
			_, after, ok := strings.Cut(rest, part)
			if !ok {
				t.Fatalf("%sdonate/ has no %q, or not in this place:\n%s", folder, part, rest[:min(len(rest), 3000)])
			}
			rest = after
		}
		for _, not := range []string{"Nobody bought", "7xKXtg2CW87d97TXJSDpbD5jBkheTqA83TZRuJosgAsU", "alert(1)", "any more", "77 <", "Not this one"} {
			if strings.Contains(page, not) {
				t.Errorf("%sdonate/ has %q", folder, not)
			}
		}
		if n := strings.Count(page, "<svg class=\"cup\""); n != 5 {
			t.Errorf("%sdonate/ shows %d gifts, want 5", folder, n)
		}
	}
	// The next build needs everything, also what the page doesn't show.
	var saved payments.Gifts
	if err := json.Unmarshal(files["gifts.json"], &saved); err != nil || len(saved.List) != 7 || saved.Next["tron"] != 6 || saved.List[0] != found.List[0] {
		t.Errorf("gifts.json isn't complete: %v %s", err, files["gifts.json"])
	}
}

// TestExplorers checks that each network has a page for its payments, and that nothing else gets into such a link.
func TestExplorers(t *testing.T) {
	id := strings.Repeat("a1", 32)
	for _, w := range giftWallets() {
		one := tea{payments.Gift{Network: w.Network, ID: "0x" + id}}
		if link := one.Link(); !strings.HasPrefix(link, "https://") || !strings.HasSuffix(link, "/0x"+id) {
			t.Errorf("a payment on %s has the link %q", w.Network, link)
		}
	}
	for _, one := range []payments.Gift{{Network: "solana", ID: "with-a-name"}, {Network: "solana", ID: id + "?a=b"}, {Network: "solana", ID: "../" + id}, {Network: "dogecoin", ID: id}} {
		if link := (tea{one}).Link(); link != "" {
			t.Errorf("%q on %s has the link %q", one.ID, one.Network, link)
		}
	}
}

// TestNames finds a name that can never show up, because its key isn't a transaction ID.
func TestCups(t *testing.T) {
	for _, test := range [][4]string{
		{"usdt", "0.0931", "0.1", "cup"}, {"usdt", "0.2", "0.2", "cup"}, {"usdt", "0.9", "0.9", "cup"}, {"usdt", "0.9931", "1", "cup"}, {"usdt", "2.4931", "2.5", "cup"}, {"usdt", "4.9931", "5", "tray"}, {"usdt", "6.9931", "7", "tray"}, {"usdt", "7.4931", "7.5", "mug"}, {"usdt", "9.9931", "10", "teapot"}, {"usdt", "0.2401", "0.25", "cup"}, {"usdt", "0.29", "0.29", "cup"}, {"usdt", "0.98", "0.98", "cup"}, {"usdc", "3", "3", "cup"},
		{"usdc", "4.9901", "5", "tray"}, {"usdt", "10", "10", "teapot"}, {"usdt", "12.4941", "12.5", "teapot"}, {"btc", "0.000012", "0.000012", "cup"}, {"sol", "7", "7", "cup"},
	} {
		if got := (tea{payments.Gift{Coin: test[0], Amount: test[1]}}); got.Much() != test[2] || got.Cup() != test[3] {
			t.Errorf("%s %s is %s with the drawing %q, want %s with %q", test[1], test[0], got.Much(), got.Cup(), test[2], test[3])
		}
	}
}

func TestNames(t *testing.T) {
	id := regexp.MustCompile(`^(0x[0-9a-f]{64}|[0-9a-f]{64}|[1-9A-HJ-NP-Za-km-z]{64,88})$`)
	for key, name := range names {
		if !id.MatchString(key) || strings.TrimSpace(name) == "" {
			t.Errorf("%q for %q isn't right: use the transaction ID from gifts.json", key, name)
		}
	}
	for key := range ours {
		if !id.MatchString(key) {
			t.Errorf("%q isn't a transaction ID", key)
		}
	}
}

// TestPageLinks checks that the texts of static/pages.js are translated on the page that uses it.
func TestPageLinks(t *testing.T) {
	_, files := buildSite(t)
	source, err := os.ReadFile("static/pages.js")
	if err != nil {
		t.Fatal(err)
	}
	texts := scriptText.FindAllSubmatch(source, -1)
	if len(texts) != 3 {
		t.Fatalf("pages.js has %d texts", len(texts))
	}
	for _, m := range texts {
		for _, page := range []string{"tr/donate/index.html", "tr/contribute/index.html"} {
			if !strings.Contains(string(files[page]), fmt.Sprintf(`"%s":`, m[1])) {
				t.Errorf("%s has no translation of %q", page, m[1])
			}
		}
	}
}

// roundTrip answers requests without the internet.
type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// TestNameOfBuild starts a build like our bot does, with a payment and its name.
func TestNameOfBuild(t *testing.T) {
	before := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = before })
	http.DefaultTransport = roundTrip(func(r *http.Request) (*http.Response, error) {
		w := httptest.NewRecorder()
		if r.URL.String() == lastGifts {
			fmt.Fprint(w, `{"gifts":[{"id":"a","coin":"sol","network":"solana","amount":"1","name":"Ana"},{"id":"b","coin":"sol","network":"solana","amount":"2"}],"next":{}}`)
		} else {
			w.WriteHeader(http.StatusForbidden) // the networks don't matter here
		}
		return w.Result(), nil
	})
	for _, test := range []struct{ id, name, want string }{
		{"", "", "Ana, "},
		{"", "Sara", "Ana, "},
		{"b", " Sara ", "Ana, Sara"},
		{"a", "", ", "}, // the owner took it away
		{"b", "evil.com", "Ana, "},
		{"b", "$(id)", "Ana, "},
		{"c", "Sara", "Ana, "},
	} {
		t.Setenv("TEA_PAYMENT", test.id)
		t.Setenv("TEA_NAME", test.name)
		var s site
		s.addTeas()
		if len(s.Teas) != 2 || s.Teas[0].Name()+", "+s.Teas[1].Name() != test.want {
			t.Errorf("%q for %q gives %+v", test.name, test.id, s.Teas)
		}
	}
}

// TestCoinsOfBot compares the coins of the page with those that our bot takes a name for.
func TestCoinsOfBot(t *testing.T) {
	data, err := os.ReadFile("../bot/tea.js")
	if err != nil {
		t.Fatal(err)
	}
	bot := string(data)
	n := 0
	for _, c := range coins {
		var ids []string
		for _, one := range c.Networks {
			ids = append(ids, one.ID)
			if !strings.Contains(bot, fmt.Sprintf(" %s: %q,", one.ID, one.Name)) {
				t.Errorf("bot/tea.js has no network %s with the name %q", one.ID, one.Name)
			}
		}
		if line := fmt.Sprintf("  %s: [\"%s\"],\n", c.ID, strings.Join(ids, `", "`)); !strings.Contains(strings.ReplaceAll(bot, "\r\n", "\n"), line) {
			t.Errorf("bot/tea.js needs this line:\n%s", line)
		}
		n++
	}
	if got := len(regexp.MustCompile(`(?m)^  \w+: \["`).FindAllString(bot, -1)); got != n {
		t.Errorf("bot/tea.js has %d coins, and the page has %d", got, n)
	}

	// The bot has to take every amount that the page allows, and both have the same last digits for one person.
	amounts, err := os.ReadFile("../bot/amount.js")
	if err != nil {
		t.Fatal(err)
	}
	page, err := os.ReadFile("static/donate.js")
	if err != nil {
		t.Fatal(err)
	}
	least, _ := strconv.ParseFloat(giftPage{}.Least(), 64)
	if found := regexp.MustCompile(`const LEAST = (\d+), `).FindStringSubmatch(string(amounts)); found == nil {
		t.Error("bot/amount.js has no LEAST")
	} else if cents, _ := strconv.Atoi(found[1]); float64(cents) > least*100 || least <= 2 {
		t.Errorf("the page allows $%s, but the bot only takes %d cents or more, and OKX more than 2 dollars", giftPage{}.Least(), cents)
	}
	digits := regexp.MustCompile(`const DIGITS = \{[^}]+\};`)
	if in, out := digits.FindString(string(amounts)), digits.FindString(string(page)); in == "" || in != out {
		t.Errorf("bot/amount.js has %q, and donate.js has %q", in, out)
	}

	if data, err = os.ReadFile("../bot/payments.js"); err != nil {
		t.Fatal(err)
	}
	for _, w := range wallets {
		if !strings.Contains(string(data), fmt.Sprintf("\n  %s: %q,", w.ID, w.Address)) {
			t.Errorf("bot/payments.js has another address for %s", w.Name)
		}
	}
}
