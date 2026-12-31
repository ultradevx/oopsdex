package gifts

import (
	"os"
	"testing"
	"time"
)

// busy are public addresses of big exchanges, which get payments all the time. Our own ones can't
// show whether the sources still answer in the same way, because they are often quiet.
var busy = []Wallet{
	{"bitcoin", "bc1qm34lsc65zpw79lxes69zkqmk6ee3ewf0j77s3h", []string{"btc"}},
	{"ethereum", "0x28c6c06298d514db089934071355e5743bf21d60", []string{"eth", "usdt", "usdc"}},
	{"base", "0x3304e22ddaa22bcdc5fca2269b418046ae7b566a", []string{"eth", "usdc"}},
	{"arbitrum", "0xb38e8c17e38363af6ebdcb3dae12e0243582891d", []string{"eth", "usdt", "usdc"}},
	{"polygon", "0xe7804c37c13166ff0b37f5ae0bb07a3aebb6e245", []string{"usdt", "usdc"}},
	{"bnb", "0x8894e0a0c962cb723c1976a4421c95949be2d4e3", []string{"usdt", "usdc"}},
	{"solana", "5tzFkiKscXHK5ZXCGbXZxdw7gTjjD1mBwuoFbhUvuAi9", []string{"sol", "usdt", "usdc"}},
	{"tron", "TMuA6YqfCeX8EhbfYEg5y2S4DqzSJireY9", []string{"usdt"}},
}

// TestOnline asks the real sources. Only .github/workflows/gifts.yml does that.
func TestOnline(t *testing.T) {
	if os.Getenv("OOPSDEX_ONLINE") == "" {
		t.Skip("only with OOPSDEX_ONLINE=1")
	}
	for _, w := range busy {
		t.Run(w.Network, func(t *testing.T) {
			t.Parallel()
			now := time.Now()
			since := now.Add(-20 * time.Minute)
			if w.Network == "bitcoin" {
				since = now.Add(-24 * time.Hour)
			}
			// The first address isn't there, like before our first build.
			g, warnings := Find("https://oopsdex.ultradevx.dev/no-gifts.json", []Wallet{w}, since, now)
			for _, err := range warnings {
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
				t.Log("no payment at all: maybe the address isn't busy any more")
			}
		})
	}
}
