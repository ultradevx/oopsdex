package gifts

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
)

const (
	// The public server is many computers, and one can know a bit less than the next one. So a search only
	// asks computers that know everything until so many slots before the newest one, some seconds ago, and
	// only counts as complete until there. The next search reads the rest again, and add leaves out what is
	// there twice.
	behind = 32

	rpcPage = 1000 // the most that getSignaturesForAddress gives at once
	rpcMost = 60   // transactions in one search. The next one goes on from there
)

// readRPC reads the payments with Solana's own JSON-RPC: https://solana.com/docs/rpc/http. The Portal
// looks through all blocks. This one knows the history of each address, so some questions are enough for
// many days. Tokens aren't at our address, but in accounts that belong to it, and each has its own history.
//
// next means the same as for the Portal: every slot before it is done. So each source can go on where the
// other one stopped. After an error, the gifts are right too, and no payment before next is missing.
func readRPC(ctx context.Context, r *reader, s search) (out []Gift, next int64, err error) {
	var newest int64
	if err := r.call(ctx, &newest, "getSlot", object{"commitment": "finalized"}); err != nil {
		return nil, s.next, err
	}
	if newest <= behind {
		return nil, s.next, errors.New("the newest slot has no number")
	}
	h := &history{reader: r, search: s, end: newest - behind, done: map[string]bool{}, made: map[string]string{}, closed: map[string]bool{}}

	var wallet, rest []rpcEntry
	var accounts []string
	for _, contract := range s.contracts() {
		list, err := h.accounts(ctx, contract)
		if err != nil {
			return nil, s.next, err
		}
		accounts = append(accounts, list...)
	}
	if slices.Contains(s.Coins, "sol") {
		if wallet, err = h.list(ctx, s.Address, false); err != nil {
			return h.out, s.next, err
		}
	}
	for _, a := range accounts {
		list, err := h.list(ctx, a, true)
		if err != nil {
			return h.out, s.next, err
		}
		rest = append(rest, list...)
	}
	if len(s.contracts()) == 0 {
		wallet, rest = nil, wallet
	}

	// We could have closed an account after a payment, and maybe there is a new one at the same address now.
	// Only its owner can close it, so the transaction is in the history of our address, and says which account
	// it was. Before we know that, nothing is complete.
	for _, e := range wallet {
		if err := h.read(ctx, e); err != nil {
			return h.out, s.next, err
		}
	}
	for a := range h.closed {
		list, err := h.list(ctx, a, false)
		if err != nil {
			return h.out, s.next, err
		}
		rest = append(rest, list...)
	}

	// From the oldest to the newest, so that everything before a problem is done.
	slices.SortStableFunc(rest, func(a, b rpcEntry) int { return cmp.Compare(a.Slot, b.Slot) })
	next = max(s.next, h.end+1)
	for _, e := range rest {
		if err := h.read(ctx, e); err != nil {
			if err == errMore {
				err = nil // like for the Portal, the next search goes on here
			}
			return h.out, max(s.next, min(next, e.Slot)), err
		}
	}
	return h.out, next, nil
}

// A history is one search with the RPC.
type history struct {
	*reader
	search
	end    int64             // the last slot that every answer must know
	whole  bool              // the server has everything since the start of the search
	done   map[string]bool   // the transactions that we read
	made   map[string]string // our new accounts, and which of them made it
	closed map[string]bool   // our accounts that one of them closed
	out    []Gift
}

// An rpcEntry is a transaction in the history of an address.
type rpcEntry struct {
	ID    string          `json:"signature"`
	Slot  int64           `json:"slot"`
	Time  *int64          `json:"blockTime"` // null if the server doesn't know it
	Error json.RawMessage `json:"err"`       // null is good
	State string          `json:"confirmationStatus"`
}

var errMore = errors.New("too many payments at once")

// accounts finds our accounts for one token. Mostly, that is one, or none before the first payment:
// https://solana.com/docs/rpc/http/gettokenaccountsbyowner
func (h *history) accounts(ctx context.Context, contract string) ([]string, error) {
	var answer struct {
		Context struct {
			Slot int64 `json:"slot"`
		} `json:"context"`
		List *[]struct {
			Address string `json:"pubkey"`
			Account struct {
				Data struct {
					Parsed struct {
						Info struct {
							Mint  string `json:"mint"`
							Owner string `json:"owner"`
						} `json:"info"`
					} `json:"parsed"`
				} `json:"data"`
			} `json:"account"`
		} `json:"value"`
	}
	err := h.call(ctx, &answer, "getTokenAccountsByOwner", h.Address, object{"mint": contract},
		object{"encoding": "jsonParsed", "commitment": "finalized", "minContextSlot": h.end})
	if err != nil {
		return nil, err
	}
	if answer.List == nil || answer.Context.Slot < h.end {
		return nil, errors.New("the list of our accounts isn't complete")
	}
	var out []string
	for _, a := range *answer.List {
		if info := a.Account.Data.Parsed.Info; info.Mint != contract || info.Owner != h.Address || !addresses["solana"].MatchString(a.Address) {
			return nil, errors.New("an account with another token, or of somebody else")
		}
		out = append(out, a.Address)
	}
	return out, nil
}

// list reads the history of an address, from the newest transaction back to where the search starts. It
// can't use "until", because that needs a transaction, and next is a slot. Failed transactions are no
// gifts, so it leaves them out: https://solana.com/docs/rpc/http/getsignaturesforaddress
//
// A server is fast as long as a page gets full. When the history ends before that, it looks through its old
// storage, and that takes five seconds or more. So the first pages are very small. Mostly, one transaction
// is enough to see that nothing is new. And the first payment with a token makes the account for it: then
// nothing was before, and nobody has to look for it. untilMade allows that.
func (h *history) list(ctx context.Context, address string, untilMade bool) (out []rpcEntry, err error) {
	question := object{"commitment": "finalized", "minContextSlot": h.end}
	last := int64(math.MaxInt64)
	for page := range pages {
		question["limit"] = min(1<<max(page-1, 0), rpcPage)
		var list []rpcEntry
		if err := h.call(ctx, &list, "getSignaturesForAddress", address, question); err != nil {
			return nil, err
		}
		for _, e := range list {
			if !ids["solana"].MatchString(e.ID) || e.Slot <= 0 || e.Error == nil || e.State != "finalized" {
				return nil, errors.New("a transaction in the history isn't complete")
			}
			if e.Slot > last {
				return nil, errors.New("the history has a wrong order")
			}
			last = e.Slot
			if e.Slot < h.next || e.Time != nil && *e.Time < h.since.Unix() {
				return out, nil
			}
			if string(e.Error) == "null" {
				out = append(out, e)
			}
		}
		// A page can have less than the limit, so only an empty one is the end.
		if len(list) == 0 {
			return out, h.complete(ctx)
		}
		oldest := list[len(list)-1]
		if page < 3 && string(oldest.Error) == "null" {
			if err := h.read(ctx, oldest); err != nil {
				return nil, err
			}
			if untilMade && h.made[address] == oldest.ID {
				return out, nil
			}
		}
		question["before"] = oldest.ID
	}
	return nil, errMore
}

// complete makes sure that a history ends because there was nothing before, and not because this server
// forgot it. Many keep only the last days: https://solana.com/docs/rpc/http/getfirstavailableblock
func (h *history) complete(ctx context.Context) error {
	if h.whole {
		return nil
	}
	first := int64(-1)
	if err := h.call(ctx, &first, "getFirstAvailableBlock"); err != nil {
		return err
	}
	switch {
	case first < 0:
		return errors.New("the first slot has no number")
	case first > 0 && h.next == 0:
		var unix int64
		if err := h.call(ctx, &unix, "getBlockTime", first); err != nil {
			return err
		}
		h.whole = unix > 0 && unix < h.since.Unix()
	default:
		h.whole = first <= h.next
	}
	if !h.whole {
		return fmt.Errorf("this server knows nothing before slot %d", first)
	}
	return nil
}

type rpcTransaction struct {
	Slot int64  `json:"slot"`
	Time *int64 `json:"blockTime"`
	Meta *struct {
		Error        json.RawMessage `json:"err"`
		Before       []integer       `json:"preBalances"` // of SOL, in the order of the accounts
		After        []integer       `json:"postBalances"`
		TokensBefore *[]rpcToken     `json:"preTokenBalances"` // a new account isn't there
		TokensAfter  *[]rpcToken     `json:"postTokenBalances"`
	} `json:"meta"`
	Transaction struct {
		IDs     []string `json:"signatures"`
		Message struct {
			Accounts []struct {
				Address string `json:"pubkey"`
				Signer  bool   `json:"signer"`
			} `json:"accountKeys"`
		} `json:"message"`
	} `json:"transaction"`
}

type rpcToken struct {
	Index  *int   `json:"accountIndex"`
	Mint   string `json:"mint"`
	Owner  string `json:"owner"`
	Amount struct {
		Units    *integer `json:"amount"`
		Decimals *int     `json:"decimals"`
	} `json:"uiTokenAmount"`
}

// read asks for one transaction, and puts its gifts into h.out. It writes it like the Portal does, so that
// both follow the same rules in solanaBlock.gifts: https://solana.com/docs/rpc/http/gettransaction
func (h *history) read(ctx context.Context, e rpcEntry) error {
	if h.done[e.ID] {
		return nil
	}
	if len(h.done) == rpcMost {
		return errMore
	}
	var t rpcTransaction
	// Since September 2026, there are transactions with version 1 too, and without this number, the answer
	// is only an error: https://solana.com/upgrades/larger-transaction-sizes
	err := h.call(ctx, &t, "getTransaction", e.ID, object{"commitment": "finalized", "encoding": "jsonParsed", "maxSupportedTransactionVersion": 1})
	if err != nil {
		return err
	}
	block, err := h.block(t, e)
	if err == nil {
		var gifts []Gift
		gifts, err = block.gifts(h.search)
		h.out = append(h.out, gifts...)
	}
	if err != nil {
		return fmt.Errorf("slot %d: %w", e.Slot, err)
	}
	h.done[e.ID] = true
	return nil
}

func (h *history) block(t rpcTransaction, e rpcEntry) (b solanaBlock, err error) {
	m, all := t.Meta, t.Transaction.Message.Accounts
	if t.Slot != e.Slot || t.Time == nil || len(t.Transaction.IDs) == 0 || t.Transaction.IDs[0] != e.ID || m == nil || m.TokensBefore == nil || m.TokensAfter == nil ||
		len(m.Before) != len(all) || len(m.After) != len(all) {
		return b, errors.New("a transaction isn't complete")
	}
	b.Header.Time = *t.Time
	index := 0
	one := solanaTransaction{Index: &index, IDs: t.Transaction.IDs, Error: m.Error}
	for i, a := range all {
		if a.Signer {
			if one.Signers++; one.Signers != i+1 {
				return b, errors.New("those who sign a transaction don't come first")
			}
		}
		one.Accounts = append(one.Accounts, a.Address)
		if a.Address == h.Address && slices.Contains(h.Coins, "sol") {
			b.Balances = append(b.Balances, solanaBalance{&index, a.Address, m.Before[i], m.After[i]})
		}
	}
	b.Transactions = []solanaTransaction{one}

	before, after := map[int]rpcToken{}, map[int]bool{}
	for i, list := range [][]rpcToken{*m.TokensBefore, *m.TokensAfter} {
		for _, p := range list {
			if p.Index == nil || *p.Index < 0 || *p.Index >= len(all) || p.Mint == "" || p.Owner == "" || p.Amount.Units == nil {
				return b, errors.New("a token isn't complete")
			}
			if i == 0 {
				before[*p.Index] = p
				continue
			}
			// Like in solanaQuery: only our tokens, in our accounts.
			if !h.isOurs(p) {
				continue
			}
			was, old := before[*p.Index]
			after[*p.Index] = true
			if !old && string(m.Error) == "null" && m.Before[*p.Index] == "0" {
				h.made[all[*p.Index].Address] = e.ID
			}
			b.Tokens = append(b.Tokens, solanaToken{&index, was.Mint, p.Mint, was.Owner, p.Owner, was.Amount.Units, p.Amount.Units, p.Amount.Decimals})
		}
	}
	for i, p := range before {
		if h.isOurs(p) && !after[i] && string(m.Error) == "null" {
			h.closed[all[i].Address] = true
		}
	}
	return b, nil
}

func (h *history) isOurs(p rpcToken) bool {
	_, ok := h.coinOf(p.Mint)
	return ok && p.Owner == h.Address
}

// call asks a JSON-RPC: https://www.jsonrpc.org/specification
func (r *reader) call(ctx context.Context, answer any, method string, params ...any) error {
	question, err := json.Marshal(object{"jsonrpc": "2.0", "id": 1, "method": method, "params": append([]any{}, params...)})
	if err != nil {
		return err
	}
	data, err := r.ask(ctx, "", question)
	if err != nil {
		return fmt.Errorf("%s: %w", method, err)
	}
	var all struct {
		Result json.RawMessage `json:"result"`
		Error  *struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(data, &all); err != nil {
		return fmt.Errorf("%s: %w: %s", method, err, short(data))
	}
	if all.Error != nil {
		return fmt.Errorf("%s: error %d: %s", method, all.Error.Code, short([]byte(all.Error.Message)))
	}
	if len(all.Result) == 0 || string(all.Result) == "null" {
		return fmt.Errorf("%s: an answer without a result", method)
	}
	if err := json.Unmarshal(all.Result, answer); err != nil {
		return fmt.Errorf("%s: %w: %s", method, err, short(all.Result))
	}
	return nil
}
