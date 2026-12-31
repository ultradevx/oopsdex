package gifts

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/url"
	"strconv"
	"time"
)

const tronPage = 200 // the most that TronGrid gives at once

// readTron reads the payments with USDT from the oldest to the newest. next is the time of the
// newest one in milliseconds. The search starts an hour before that, because we already know
// those payments, and none that TronGrid wrote down late is lost.
func readTron(ctx context.Context, r *reader, s search) (out []Gift, next int64, err error) {
	contract := s.contracts()[0]
	first := s.since.UnixMilli()
	if s.next > 0 {
		first = max(first, s.next-time.Hour.Milliseconds())
	}
	for range pages {
		question := url.Values{"only_confirmed": {"true"}, "only_to": {"true"}, "contract_address": {contract},
			"limit": {strconv.Itoa(tronPage)}, "order_by": {"block_timestamp,asc"}, "min_timestamp": {strconv.FormatInt(first, 10)}}
		data, err := r.get(ctx, "v1/accounts/"+s.Address+"/transactions/trc20?"+question.Encode())
		if err != nil {
			return out, next, err
		}
		var answer struct {
			Success bool `json:"success"`
			List    *[]struct {
				ID    string `json:"transaction_id"`
				Token struct {
					Contract string `json:"address"`
					Decimals int    `json:"decimals"`
				} `json:"token_info"`
				Time  int64  `json:"block_timestamp"`
				From  string `json:"from"`
				To    string `json:"to"`
				Type  string `json:"type"`
				Value string `json:"value"`
			} `json:"data"`
		}
		if err := json.Unmarshal(data, &answer); err != nil {
			return out, next, err
		}
		if !answer.Success || answer.List == nil {
			return out, next, fmt.Errorf("no list: %s", short(data))
		}
		last := first
		var found []Gift
		for _, p := range *answer.List {
			if p.Time < last {
				return out, next, errors.New("the payments have a wrong order")
			}
			last = p.Time
			coin, ok := s.coinOf(p.Token.Contract)
			if !ok || p.To != s.Address || p.Token.Decimals != tokens[s.Network][coin].decimals {
				return out, next, errors.New("a payment with another token, or to somebody else")
			}
			if p.Type != "Transfer" || s.own[p.From] {
				continue // an "Approval" only allows a payment
			}
			value, err := number(p.Value)
			if err != nil {
				return out, next, err
			}
			gifts, err := s.gifts([]payment{{p.ID, coin, p.From, value, ""}}, p.Time/1000)
			if err != nil {
				return out, next, err
			}
			found = append(found, gifts...)
		}
		out = append(out, found...)
		if len(*answer.List) > 0 {
			next = last
		}
		if len(*answer.List) < tronPage {
			return out, next, nil
		}
		if last == first {
			return out, next, errors.New("too many payments at once")
		}
		first = last // the next page has this moment once more, and add leaves out what is there twice
	}
	return out, next, nil // the next search goes on here
}

// number reads a number in full, never as a float.
func number(text string) (*big.Int, error) {
	n, ok := new(big.Int), text != "" && len(text) <= 80
	for _, c := range text {
		ok = ok && c >= '0' && c <= '9'
	}
	if ok {
		n, ok = n.SetString(text, 10)
	}
	if !ok {
		return nil, fmt.Errorf("a payment has a wrong amount: %.100q", text)
	}
	return n, nil
}
