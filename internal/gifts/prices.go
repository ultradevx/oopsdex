package gifts

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

// prices says what a coin was worth on a day, without a key:
// https://docs.cdp.coinbase.com/coinbase-app/track-apis/prices. Our bot asks it too (bot/amount.js).
const prices = "https://api.coinbase.com/v2/prices/"

// Stable says whether a coin is always worth about one dollar.
func Stable(coin string) bool { return coin == "usdt" || coin == "usdc" }

// Value writes down how many dollars each gift was worth on its day, so that it never changes later. A gift without a
// price stays like it is, and the next build tries it again.
func (g *Gifts) Value() error {
	return g.value(&reader{address: prices, pause: time.Second, again: 3 * time.Second, most: 10 * time.Second, tries: 2})
}

func (g *Gifts) value(from *reader) error {
	ctx, stop := context.WithTimeout(context.Background(), time.Minute)
	defer stop()
	known := map[string]float64{} // many gifts can come on one day
	var problems []error
	for i := range g.List {
		one := &g.List[i]
		if one.Dollars > 0 || Stable(one.Coin) {
			continue
		}
		amount, err := strconv.ParseFloat(one.Amount, 64)
		if err != nil {
			continue
		}
		path := strings.ToUpper(one.Coin) + "-USD/spot?date=" + one.Time.UTC().Format(time.DateOnly)
		price, ok := known[path]
		if !ok {
			if price, err = priceFrom(ctx, from, path); err != nil {
				problems = append(problems, fmt.Errorf("the price of %s: %w", one.Coin, err))
			}
			known[path] = price // also if there is none, so it asks only once
		}
		one.Dollars = math.Round(amount*price*100) / 100
	}
	return errors.Join(problems...)
}

func priceFrom(ctx context.Context, from *reader, path string) (float64, error) {
	data, err := from.get(ctx, path)
	if err != nil {
		return 0, err
	}
	var answer struct{ Data struct{ Amount string } }
	if err := json.Unmarshal(data, &answer); err != nil {
		return 0, err
	}
	price, err := strconv.ParseFloat(answer.Data.Amount, 64)
	if err != nil || !(price > 0 && price < 1e8) {
		return 0, fmt.Errorf("%.40q isn't a price", answer.Data.Amount)
	}
	return price, nil
}
