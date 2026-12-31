package main

import (
	"cmp"
	"fmt"
	"math"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	payments "github.com/ultradevx/oopsdex/internal/gifts"
)

// A tea is a gift that somebody sent to one of the wallets. The page donate/ thanks for it.
type tea struct{ payments.Gift }

// names are the names of people who asked us to show them, by the ID of their payment: the
// transaction ID, exactly like in gifts.json on the website.
// Without a name, the page shows the short address. Never add one that nobody asked for. Most names
// come from the page itself and are in gifts.json, see addTeas. These ones here win.
var names = map[string]string{}

// ours are payments that aren't gifts, by the same ID, for example when we move our own money. The
// page doesn't show them, and our bot doesn't ask about them. They stay in gifts.json with a mark, because
// everybody can see each payment anyway.
var ours = map[string]bool{}

// lastGifts is where the gifts of the last build are. The next one continues from there. website.yml
// keeps a copy in savedGifts.
const (
	lastGifts  = "https://oopsdex.com/gifts.json"
	savedGifts = "gifts.json"
	botTeas    = "https://mcp.oopsdex.com/teas" // our bot keeps the names too, see bot/thanks.js
)

// firstDay is the day when the page donate/ went online. What came before that is no gift.
var firstDay = time.Date(2026, time.December, 31, 0, 0, 0, 0, time.UTC)

// addTeas looks for new gifts. If that doesn't work, the page has only the old ones: the thank-you
// list is no reason to stop a build.
//
// A name comes from our bot (bot/tea.js), after the owner of Oopsdex said yes: website.yml passes
// the payment, its name and the time of that answer on. Each build also asks the bot for all names, so a
// name isn't lost if one of the two forgets it.
func (s *site) addTeas() {
	found, warnings := payments.Find(lastGifts, savedGifts, giftWallets(), firstDay, time.Now())
	if id := strings.TrimSpace(os.Getenv("TEA_PAYMENT")); id != "" {
		at := time.Now() // if somebody starts it on GitHub
		if n, err := strconv.ParseInt(os.Getenv("TEA_TIME"), 10, 64); err == nil {
			at = time.Unix(n, 0)
		}
		if err := found.SetName(id, strings.TrimSpace(os.Getenv("TEA_NAME")), at); err != nil {
			warnings = append(warnings, err)
		}
	}
	if err := found.Repair(botTeas); err != nil {
		warnings = append(warnings, fmt.Errorf("the names of our bot: %w", err))
	}
	for _, w := range warnings {
		fmt.Fprintln(os.Stderr, "Warning: the list of gifts is not complete:", w)
	}
	s.setTeas(found)
}

func (s *site) setTeas(found *payments.Gifts) {
	s.gifts, s.Teas = found, nil
	for i := range found.List {
		g := &found.List[i]
		g.Fixed, g.Ours = names[g.ID], ours[g.ID]      // for our bot
		if t := (tea{*g}); t.Unit() != "" && !g.Ours { // we could stop taking a coin one day
			s.Teas = append(s.Teas, t)
		}
	}
}

// Checked is when this build looked for gifts, in seconds, or 0 if it didn't. static/teas.js compares it with
// the list of our bot.
func (s *site) Checked() int64 {
	if s.gifts == nil || s.gifts.Checked.IsZero() {
		return 0
	}
	return s.gifts.Checked.Unix()
}

// giftWallets are our addresses on each network, with the coins that the page donate/ offers there.
func giftWallets() []payments.Wallet {
	var list []payments.Wallet
	g := newGifts(wallets)
	for _, c := range g.Coins {
		for _, n := range c.Networks {
			i := slices.IndexFunc(list, func(w payments.Wallet) bool { return w.Network == n.ID })
			if i < 0 {
				w := g.Wallets[slices.IndexFunc(g.Wallets, func(w wallet) bool { return w.ID == n.Wallet })]
				i, list = len(list), append(list, payments.Wallet{Network: n.ID, Address: w.Address})
			}
			list[i].Coins = append(list[i].Coins, c.ID)
		}
	}
	return list
}

// Name is empty if we don't know it.
func (t tea) Name() string { return cmp.Or(t.Fixed, t.Gift.Name) }

var transactionID = regexp.MustCompile(`^(0x)?[0-9A-Za-z]{64,88}$`)

// Link is where everybody can see that this payment is real. It is empty for a network that we don't know.
func (t tea) Link() string {
	if payments.Explorers[t.Network] == "" || !transactionID.MatchString(t.ID) {
		return ""
	}
	return payments.Explorers[t.Network] + t.ID
}

// Short is the start and the end of the address, like wallet apps show it.
func (t tea) Short() string {
	if len(t.From) < 12 {
		return t.From
	}
	return t.From[:5] + "\u2026" + t.From[len(t.From)-4:]
}

// dollars is the amount of a coin that is always worth one dollar, or 0 for the others.
func (t tea) dollars() float64 {
	if !(coin{ID: t.Coin}).Stable() {
		return 0
	}
	n, _ := strconv.ParseFloat(t.Amount, 64)
	return n
}

// Much is the amount. For one dollar, our bot asks for something like 0.9931 to know whose payment it
// is, and nobody needs to see that here.
func (t tea) Much() string {
	if strings.Contains(t.Amount, ".") && t.dollars() > 0 {
		return strings.TrimSuffix(strings.TrimRight(fmt.Sprintf("%.2f", math.Ceil(t.dollars()*100-1e-6)/100), "0"), ".")
	}
	return t.Amount
}

// Cup is the drawing of the largest tea that this gift can buy.
func (t tea) Cup() string {
	cup := "cup"
	for _, d := range (giftPage{}).Drinks() {
		if price, _ := strconv.ParseFloat(d.Price, 64); t.dollars() > price-0.01 {
			cup = d.Cup
		}
	}
	return cup
}

// Unit is like "USDC".
func (t tea) Unit() string {
	for _, c := range coins {
		if c.ID == t.Coin {
			return c.Short
		}
	}
	return ""
}

// On is the name of the network, if the coin has more than one.
func (t tea) On() string {
	for _, c := range coins {
		if c.ID != t.Coin || len(c.Networks) == 1 {
			continue
		}
		for _, n := range c.Networks {
			if n.ID == t.Network {
				return n.Name
			}
		}
	}
	return ""
}
