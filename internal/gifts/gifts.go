// Package gifts finds the gifts that people sent to the public addresses of Oopsdex. The page
// donate/ of the website thanks for them, see website/thanks.go.
//
// It works like internal/news: nothing is saved in the repository. The gifts are published as
// gifts.json on the website, and the next search continues from there. It only reads public
// lists of payments, and none of them needs an account or a key.
package gifts

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"os"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
)

const (
	most    = 200             // gifts in the list. Older ones leave it
	allTime = 4 * time.Minute // for all sources together. Mostly, it is over in 20 seconds
)

// Gift is one payment.
type Gift struct {
	ID      string    `json:"id"`      // of the transaction, on its network
	Coin    string    `json:"coin"`    // like "usdc"
	Network string    `json:"network"` // like "solana"
	Amount  string    `json:"amount"`  // like "10" or "0.05"
	From    string    `json:"from"`    // the address of the sender, or empty if it isn't clear
	Time    time.Time `json:"time"`
	Name    string    `json:"name,omitempty"` // only if the person asked for it, see SetName

	// What it was worth on that day, see Value. It is 0 for a coin that is always worth one dollar, and if nobody knows it yet.
	Dollars float64 `json:"dollars,omitempty"`

	// When the name changed the last time, also if it went away. So an old copy never wins over a newer one.
	Named time.Time `json:"named,omitzero"`

	// Both are for our bot, which looks whose payment it is (bot/queue.js). The amount above has no more
	// than 6 decimals, and this one has all of them.
	Units string `json:"units,omitempty"` // in the smallest unit of the coin
	Code  string `json:"code,omitempty"`  // of the QR code that somebody scanned, see codeOf

	// Both come from the lists in website/thanks.go, again in each build. Our bot needs them to show the same.
	Fixed string `json:"fixed,omitempty"` // a name that wins over the one above
	Ours  bool   `json:"ours,omitempty"`  // this is no gift, and nobody shows it
}

// Gifts is everything that we know.
type Gifts struct {
	List []Gift           `json:"gifts"` // the newest first
	Next map[string]int64 `json:"next"`  // where to go on in each network: a block, or a time for Tron

	// When this build looked. The page and our bot compare it, so that the newer list wins.
	Checked time.Time `json:"checked,omitzero"`
}

// Wallet is one of our addresses on one network, and the coins that the page offers there.
type Wallet struct {
	Network, Address string
	Coins            []string
}

// Find reads the gifts that were published last, and adds what is new since then. If a source
// can't be reached or says something unexpected, its old gifts stay, the next search tries the
// same part again, and warnings say so. Payments before the day since aren't gifts.
//
// saved is a file with the gifts of the last build, for a moment when the website doesn't answer:
// the networks still have all payments, but nobody else has the names.
func Find(published, saved string, wallets []Wallet, since, now time.Time) (*Gifts, []error) {
	ctx, stop := context.WithTimeout(context.Background(), allTime)
	defer stop()
	return find(ctx, wallets, since.UTC(), now.UTC(), online(published, saved))
}

// online are the real sources.
func online(published, saved string) sources {
	source := func(address string, pause, most time.Duration) *reader {
		return &reader{address: address, pause: pause, again: 8 * time.Second, most: most}
	}
	// It allows 20 questions in 10 seconds. When it is overloaded, the next try often works.
	portal := source("https://portal.sqd.dev/datasets/", time.Second, 25*time.Second)
	portal.again, portal.tries = 3*time.Second, 5
	// It allows 10 to 40 questions of the same kind in 10 seconds, and the Portal helps when it is busy.
	rpc := source("https://api.mainnet-beta.solana.com", 1500*time.Millisecond, 25*time.Second)
	rpc.again, rpc.tries, rpc.leave = 3*time.Second, 2, true
	return sources{
		saved:   saved,
		last:    source(published, 0, 10*time.Second),
		rpc:     rpc,
		portal:  portal,
		tron:    source("https://api.trongrid.io/", time.Second, 10*time.Second),
		bitcoin: source("https://mempool.space/api/", time.Second, 10*time.Second),
		more:    source("https://blockstream.info/api/", time.Second, 10*time.Second),
	}
}

// sources say where the payments come from. Their documentation:
//
//   - last: our own website
//   - rpc: https://solana.com/docs/rpc/http, for Solana, with the limits in
//     https://solana.com/docs/references/clusters
//   - portal: https://docs.sqd.dev/en/portal/overview, for all networks like Ethereum, and for Solana
//     when the RPC doesn't work
//   - tron: https://developers.tron.network/reference/get-trc20-transaction-info-by-account-address
//   - bitcoin: https://mempool.space/docs/api/rest, and more is the same by Blockstream:
//     https://github.com/Blockstream/esplora/blob/master/API.md
type sources struct {
	saved                                  string
	last, rpc, portal, tron, bitcoin, more *reader
}

// A search is what a source needs to know.
type search struct {
	Wallet
	next       int64           // where the last search ended. 0 the first time
	since, now time.Time       // payments before since or after now can't be gifts
	own        map[string]bool // all of our addresses
}

func find(ctx context.Context, wallets []Wallet, since, now time.Time, from sources) (*Gifts, []error) {
	var warnings []error
	g, err := load(ctx, from.last, from.saved)
	if err != nil {
		// All payments are public, so without the file, the search can start from the first day again.
		warnings = append(warnings, fmt.Errorf("the last gifts: %w", err))
	}

	own := map[string]bool{}
	for _, w := range wallets {
		own[plain(w.Network, w.Address)] = true
	}
	found := make([][]Gift, len(wallets))
	next := make([]int64, len(wallets))
	errs := make([]error, len(wallets))
	var searches sync.WaitGroup
	for i, w := range wallets {
		w.Address = plain(w.Network, w.Address)
		searches.Go(func() {
			found[i], next[i], errs[i] = from.search(ctx, search{w, g.Next[w.Network], since, now, own})
		})
	}
	searches.Wait()
	g.Checked = now.Truncate(time.Second)
	for i, w := range wallets {
		// Also after an error, everything before it is right.
		g.add(found[i])
		if next[i] > g.Next[w.Network] {
			g.Next[w.Network] = next[i]
		}
		if errs[i] != nil {
			warnings = append(warnings, fmt.Errorf("%s: %w", w.Network, errs[i]))
		}
	}
	return g, warnings
}

// load reads the gifts that are on the website now, or those in the file saved. The first time,
// there is nothing yet.
func load(ctx context.Context, r *reader, saved string) (*Gifts, error) {
	data, err := r.get(ctx, "")
	if err == nil {
		var g *Gifts
		if g, err = parse(data); err == nil {
			return g, nil
		}
	}
	if err == errNotThere {
		err = nil
	}
	if data, missing := os.ReadFile(saved); missing == nil {
		if g, broken := parse(data); broken == nil {
			return g, err
		}
	}
	return &Gifts{List: []Gift{}, Next: map[string]int64{}}, err
}

func parse(data []byte) (*Gifts, error) {
	var g Gifts
	if err := json.Unmarshal(data, &g); err != nil {
		return nil, err
	}
	if g.List == nil || g.Next == nil {
		return nil, errors.New("the file isn't complete")
	}
	for i := range g.List {
		if name := g.List[i].Name; name != "" && !fits(name) {
			g.List[i].Name, g.List[i].Named = "", time.Time{} // nobody took it away, so our bot may still know it
		}
	}
	return &g, nil
}

func (from sources) search(ctx context.Context, s search) ([]Gift, int64, error) {
	for _, c := range s.Coins {
		if !Knows(s.Network, c) {
			return nil, 0, fmt.Errorf("no source for %s", c)
		}
	}
	switch s.Network {
	case "bitcoin":
		list, next, err := readBitcoin(ctx, from.bitcoin, s)
		if err != nil {
			var second error
			if list, next, second = readBitcoin(ctx, from.more, s); second != nil {
				return nil, 0, errors.Join(err, second)
			}
		}
		return list, next, nil
	case "tron":
		return readTron(ctx, from.tron, s)
	case "solana":
		list, next, err := readRPC(ctx, from.rpc, s)
		if err == nil {
			return list, next, nil
		}
		s.next = next // the Portal goes on where the RPC stopped
		more, after, second := readPortal(ctx, from.portal, "solana-mainnet", s, solanaQuery(s), readSolana)
		if second != nil {
			second = errors.Join(err, second)
		}
		return append(list, more...), max(next, after), second
	}
	return readPortal(ctx, from.portal, datasets[s.Network], s, ethereumQuery(s), readEthereum)
}

// add puts new gifts into the list. One that is already there stays as it is.
func (g *Gifts) add(list []Gift) {
	for _, n := range list {
		same := func(old Gift) bool { return old.Network == n.Network && old.ID == n.ID && old.Coin == n.Coin }
		if !slices.ContainsFunc(g.List, same) {
			g.List = append(g.List, n)
		}
	}
	slices.SortStableFunc(g.List, func(a, b Gift) int {
		return cmp.Or(b.Time.Compare(a.Time), cmp.Compare(a.Network, b.Network), cmp.Compare(a.ID, b.ID), cmp.Compare(a.Coin, b.Coin))
	})
	g.List = g.List[:min(len(g.List), most)]
}

// A payment is what a source found. One transaction can pay the same coin several times, for
// example to two accounts of the same wallet: that is one gift.
type payment struct {
	id, coin, from string
	amount         *big.Int // in the smallest unit of the coin
	code           string
}

// sum adds the payments of the same transaction and coin. The first one says who sent it.
func sum(list []payment) []payment {
	var out []payment
	for _, p := range list {
		i := slices.IndexFunc(out, func(o payment) bool { return o.id == p.id && o.coin == p.coin })
		if i < 0 {
			p.amount = new(big.Int).Set(p.amount)
			out = append(out, p)
			continue
		}
		out[i].amount.Add(out[i].amount, p.amount)
	}
	return out
}

// gifts checks the payments of one moment. Very small ones aren't gifts, but mostly spam.
func (s search) gifts(list []payment, unix int64) ([]Gift, error) {
	list = sum(list)
	if len(list) == 0 {
		return nil, nil
	}
	at := time.Unix(unix, 0).UTC()
	// The clocks of the networks are a bit different. A time in milliseconds is found here too.
	if at.After(s.now.Add(2*time.Hour)) || at.Before(s.since.AddDate(-1, 0, 0)) {
		return nil, fmt.Errorf("a payment has a wrong time: %d", unix)
	}
	if at.Before(s.since) {
		return nil, nil
	}
	var out []Gift
	for _, p := range list {
		if !ids[kind(s.Network)].MatchString(p.id) {
			return nil, fmt.Errorf("a transaction has a wrong id: %.100q", p.id)
		}
		decimals := tokens[s.Network][p.coin].decimals
		if p.amount.Cmp(smallest(p.coin, decimals)) < 0 {
			continue
		}
		if !addresses[kind(s.Network)].MatchString(p.from) || p.from == nobody {
			p.from = ""
		}
		out = append(out, Gift{ID: p.id, Coin: p.coin, Network: s.Network, Amount: amount(p.amount, decimals), From: p.from, Time: at,
			Units: p.amount.String(), Code: p.code})
	}
	return out, nil
}

// amount writes a number of the smallest units as coins, with at most 6 decimals. It cuts the
// others, so that the page never shows more than somebody sent.
func amount(n *big.Int, decimals int) string {
	whole, rest := new(big.Int).QuoRem(n, power(decimals), new(big.Int))
	part := fmt.Sprintf("%0*s", decimals, rest)
	part = strings.TrimRight(part[:min(len(part), 6)], "0")
	if part == "" {
		return whole.String()
	}
	return whole.String() + "." + part
}

func power(n int) *big.Int { return new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(n)), nil) }

// kind is how the addresses of a network look: all networks like Ethereum have the same ones.
func kind(network string) string {
	if datasets[network] != "" {
		return "ethereum"
	}
	return network
}

const base58 = `[1-9A-HJ-NP-Za-km-z]`

var (
	addresses = map[string]*regexp.Regexp{
		"bitcoin":  regexp.MustCompile(`^(bc1[02-9ac-hj-np-z]{11,71}|[13]` + base58 + `{25,34})$`),
		"ethereum": regexp.MustCompile(`^0x[0-9a-f]{40}$`),
		"solana":   regexp.MustCompile(`^` + base58 + `{32,44}$`),
		"tron":     regexp.MustCompile(`^T` + base58 + `{33}$`),
	}
	ids = map[string]*regexp.Regexp{
		"bitcoin":  regexp.MustCompile(`^[0-9a-f]{64}$`),
		"ethereum": regexp.MustCompile(`^0x[0-9a-f]{64}$`),
		"solana":   regexp.MustCompile(`^` + base58 + `{64,88}$`),
		"tron":     regexp.MustCompile(`^[0-9a-f]{64}$`),
	}
)

// nobody sends new coins, for example when somebody moves them here from another network.
const nobody = "0x0000000000000000000000000000000000000000"

// plain writes an address of Ethereum in small letters, because capital letters mean the same there.
func plain(network, address string) string {
	if kind(network) == "ethereum" {
		return strings.ToLower(address)
	}
	return address
}
