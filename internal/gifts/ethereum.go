package gifts

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"regexp"
	"slices"
	"strings"
)

// datasets are the names of the networks like Ethereum in the Portal:
// https://docs.sqd.dev/en/data/evm
var datasets = map[string]string{
	"ethereum": "ethereum-mainnet",
	"base":     "base-mainnet",
	"arbitrum": "arbitrum-one",
	"polygon":  "polygon-mainnet",
	"bnb":      "binance-mainnet",
}

// transfer is the first topic of each payment with a token: keccak256("Transfer(address,address,uint256)").
const transfer = "0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef"

type object = map[string]any

func yes(names ...string) map[string]bool {
	out := map[string]bool{}
	for _, n := range names {
		out[n] = true
	}
	return out
}

// ethereumQuery asks for the payments with tokens to our address. If we want ETH, it also asks
// for the direct payments, and for those that come out of a contract, like a smart wallet.
func ethereumQuery(s search) object {
	query := object{
		"type": "evm",
		"fields": object{
			"block":       yes("number", "timestamp"),
			"transaction": yes("transactionIndex", "hash", "from", "to", "value", "status"),
			"log":         yes("transactionIndex", "transactionHash", "address", "topics", "data"),
			"trace":       yes("transactionIndex", "traceAddress", "type", "error", "callCallType", "callFrom", "callTo", "callValue"),
		},
	}
	if list := s.contracts(); len(list) > 0 {
		query["logs"] = []object{{"address": list, "topic0": []string{transfer}, "topic2": []string{topic(s.Address)}, "transaction": true}}
	}
	if slices.Contains(s.Coins, "eth") {
		query["transactions"] = []object{{"to": []string{s.Address}}}
		query["traces"] = []object{{"type": []string{"call"}, "callTo": []string{s.Address}, "transaction": true, "parents": true}}
	}
	return query
}

// topic writes an address with 32 bytes, as the logs have it.
func topic(address string) string { return "0x" + strings.Repeat("0", 24) + address[2:] }

type ethereumBlock struct {
	Header struct {
		Time int64 `json:"timestamp"`
	} `json:"header"`
	Transactions []ethereumTransaction `json:"transactions"`
	Logs         []struct {
		Index    *int     `json:"transactionIndex"`
		ID       string   `json:"transactionHash"`
		Contract string   `json:"address"`
		Topics   []string `json:"topics"`
		Data     string   `json:"data"`
	} `json:"logs"`
	Traces []ethereumTrace `json:"traces"`
}

type ethereumTransaction struct {
	Index  *int    `json:"transactionIndex"`
	ID     string  `json:"hash"`
	From   string  `json:"from"`
	To     *string `json:"to"` // a new contract has none
	Value  string  `json:"value"`
	Status *int    `json:"status"` // 1 is good
}

// An ethereumTrace is a call inside a transaction. Its place [0, 2] is the third call of the first one.
type ethereumTrace struct {
	Index  *int    `json:"transactionIndex"`
	Place  *[]int  `json:"traceAddress"`
	Type   string  `json:"type"`
	Error  *string `json:"error"`
	Action struct {
		Type  string `json:"callType"`
		From  string `json:"from"`
		To    string `json:"to"`
		Value string `json:"value"` // some kinds of calls have none
	} `json:"action"`
}

func readEthereum(line []byte, s search) ([]Gift, error) {
	var block ethereumBlock
	if err := json.Unmarshal(line, &block); err != nil {
		return nil, err
	}
	// Without its transaction, nothing can be a gift. If we sent the transaction ourselves, for
	// example to change one coin into another, it isn't one either.
	all := map[int]ethereumTransaction{}
	for _, t := range block.Transactions {
		if t.Index == nil || t.Status == nil || t.From == "" {
			return nil, errors.New("a transaction isn't complete")
		}
		all[*t.Index] = t
	}
	transaction := func(index *int) (t ethereumTransaction, good bool, err error) {
		if index != nil {
			t, good = all[*index]
		}
		if !good {
			return t, false, errors.New("a payment without its transaction")
		}
		return t, *t.Status == 1 && !s.own[t.From], nil
	}

	var paid []payment
	for _, l := range block.Logs {
		t, good, err := transaction(l.Index)
		if err != nil {
			return nil, err
		}
		coin, ok := s.coinOf(l.Contract)
		if !ok || len(l.Topics) != 3 || l.Topics[0] != transfer || l.Topics[2] != topic(s.Address) || l.ID != t.ID ||
			!strings.HasPrefix(l.Topics[1], topic("0x")) {
			return nil, errors.New("a payment with another token, or to somebody else")
		}
		value, err := hexNumber(l.Data)
		if err != nil {
			return nil, err
		}
		from := "0x" + l.Topics[1][len(topic("0x")):]
		if good && !s.own[from] {
			paid = append(paid, payment{t.ID, coin, from, value, ""})
		}
	}
	if !slices.Contains(s.Coins, "eth") {
		return s.gifts(paid, block.Header.Time)
	}
	for _, t := range block.Transactions {
		if t.To == nil || *t.To != s.Address {
			continue
		}
		value, err := hexNumber(t.Value)
		if err != nil {
			return nil, err
		}
		if _, good, _ := transaction(t.Index); good && value.Sign() > 0 {
			paid = append(paid, payment{t.ID, "eth", t.From, value, ""})
		}
	}
	for _, c := range block.Traces {
		if c.Index == nil || c.Place == nil {
			return nil, errors.New("a call isn't complete")
		}
		// The direct payment is there too, with an empty place. We have it already.
		if len(*c.Place) == 0 || c.Type != "call" || c.Action.Type != "call" || c.Action.To != s.Address {
			continue
		}
		t, good, err := transaction(c.Index)
		if err != nil {
			return nil, err
		}
		value, err := hexNumber(c.Action.Value)
		if err != nil {
			return nil, err
		}
		if !good || value.Sign() == 0 || s.own[c.Action.From] {
			continue
		}
		worked, err := c.worked(block.Traces)
		if err != nil {
			return nil, err
		}
		if worked {
			paid = append(paid, payment{t.ID, "eth", c.Action.From, value, ""})
		}
	}
	return s.gifts(paid, block.Header.Time)
}

// worked says whether neither this call nor one around it failed. If one of them fails, the money
// goes back, also when the transaction itself is good.
func (c ethereumTrace) worked(all []ethereumTrace) (bool, error) {
	if c.Error != nil {
		return false, nil
	}
	for i := range *c.Place {
		at := slices.IndexFunc(all, func(o ethereumTrace) bool {
			return o.Index != nil && *o.Index == *c.Index && o.Place != nil && slices.Equal(*o.Place, (*c.Place)[:i])
		})
		if at < 0 {
			return false, errors.New("a call without the ones around it")
		}
		if all[at].Error != nil {
			return false, nil
		}
	}
	return true, nil
}

var hexDigits = regexp.MustCompile(`^0x[0-9a-f]{1,64}$`)

// hexNumber reads a number like "0x5f5e100".
func hexNumber(text string) (*big.Int, error) {
	n, ok := new(big.Int), hexDigits.MatchString(text)
	if ok {
		n, ok = n.SetString(text[2:], 16)
	}
	if !ok {
		return nil, fmt.Errorf("a payment has a wrong amount: %.100q", text)
	}
	return n, nil
}
