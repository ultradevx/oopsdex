package gifts

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"time"
)

const (
	blocks = 3  // so many blocks later, a payment with Bitcoin counts as final
	pages  = 20 // so many pages of the newest payments, at most
)

type bitcoinPayment struct {
	ID     string `json:"txid"`
	Inputs []struct {
		New  bool           `json:"is_coinbase"` // new coins for a miner have no sender
		From *bitcoinOutput `json:"prevout"`
	} `json:"vin"`
	Outputs []bitcoinOutput `json:"vout"`
	Status  struct {
		Confirmed bool  `json:"confirmed"`
		Height    int64 `json:"block_height"`
		Time      int64 `json:"block_time"`
	} `json:"status"`
}

type bitcoinOutput struct {
	Address string `json:"scriptpubkey_address"` // some have none
	Value   *int64 `json:"value"`
}

// readBitcoin reads the payments from the newest to the last one that we know. next is the first
// block that isn't final yet.
func readBitcoin(ctx context.Context, r *reader, s search) ([]Gift, int64, error) {
	data, err := r.get(ctx, "blocks/tip/height")
	if err != nil {
		return nil, 0, err
	}
	newest, err := strconv.ParseInt(strings.TrimSpace(string(data)), 10, 64)
	if err != nil || newest <= blocks {
		return nil, 0, fmt.Errorf("the newest block has no number: %s", short(data))
	}
	next := newest - blocks + 2 // the newest block itself is the first one that confirms a payment

	var out []Gift
	path := "address/" + s.Address + "/txs/chain"
	last := int64(0)
	for page := 0; ; page++ {
		if page == pages {
			return nil, 0, errors.New("too many payments at once")
		}
		data, err := r.get(ctx, path)
		if err != nil {
			return nil, 0, err
		}
		var list []bitcoinPayment
		if err := json.Unmarshal(data, &list); err != nil {
			return nil, 0, err
		}
		for _, p := range list {
			if !p.Status.Confirmed || p.Status.Height <= 0 || last > 0 && p.Status.Height > last {
				return nil, 0, errors.New("the payments have a wrong order")
			}
			last = p.Status.Height
			// The time of a block can be up to two hours wrong.
			if last < s.next || time.Unix(p.Status.Time, 0).Before(s.since.Add(-3*time.Hour)) {
				return out, next, nil
			}
			if last >= next {
				continue
			}
			paid, err := p.payments(s)
			if err != nil {
				return nil, 0, err
			}
			gifts, err := s.gifts(paid, p.Status.Time)
			if err != nil {
				return nil, 0, err
			}
			out = append(out, gifts...)
		}
		if len(list) == 0 {
			return out, next, nil
		}
		path = "address/" + s.Address + "/txs/chain/" + list[len(list)-1].ID
	}
}

// payments are what we got. When we send something, the change comes back to us: that is no gift.
func (p bitcoinPayment) payments(s search) ([]payment, error) {
	if len(p.Inputs) == 0 {
		return nil, errors.New("a payment without a sender")
	}
	for _, in := range p.Inputs {
		if in.From == nil && !in.New {
			return nil, errors.New("a payment without a sender")
		}
		if in.From != nil && s.own[in.From.Address] {
			return nil, nil
		}
	}
	from := ""
	if first := p.Inputs[0].From; first != nil {
		from = first.Address
	}
	var out []payment
	for _, o := range p.Outputs {
		if o.Value == nil || *o.Value < 0 {
			return nil, errors.New("a payment without an amount")
		}
		if o.Address == s.Address {
			out = append(out, payment{p.ID, "btc", from, big.NewInt(*o.Value), ""})
		}
	}
	if len(out) == 0 {
		return nil, errors.New("a payment to somebody else")
	}
	return out, nil
}
