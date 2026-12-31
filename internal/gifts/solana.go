package gifts

import (
	"encoding/json"
	"errors"
	"math/big"
	"regexp"
	"slices"
)

// solanaQuery asks for each transaction that changes how much we have. Tokens aren't at our address
// itself, but in accounts that belong to it, so the owner of the account counts.
func solanaQuery(s search) object {
	query := object{
		"type": "solana",
		"fields": object{
			"block":        yes("number", "timestamp"),
			"transaction":  yes("transactionIndex", "signatures", "accountKeys", "numRequiredSignatures", "err"),
			"balance":      yes("transactionIndex", "account", "pre", "post"),
			"tokenBalance": yes("transactionIndex", "account", "preMint", "postMint", "preOwner", "postOwner", "preAmount", "postAmount", "postDecimals"),
		},
	}
	if list := s.contracts(); len(list) > 0 {
		query["tokenBalances"] = []object{{"postOwner": []string{s.Address}, "postMint": list, "transaction": true}}
	}
	if slices.Contains(s.Coins, "sol") {
		query["balances"] = []object{{"account": []string{s.Address}, "transaction": true}}
	}
	return query
}

type solanaBlock struct {
	Header struct {
		Time int64 `json:"timestamp"`
	} `json:"header"`
	Transactions []solanaTransaction `json:"transactions"`
	Balances     []solanaBalance     `json:"balances"`
	Tokens       []solanaToken       `json:"tokenBalances"`
}

type solanaBalance struct {
	Index   *int    `json:"transactionIndex"`
	Account string  `json:"account"`
	Before  integer `json:"pre"`
	After   integer `json:"post"`
}

type solanaToken struct {
	Index       *int     `json:"transactionIndex"`
	MintBefore  string   `json:"preMint"` // a new account has nothing before
	Mint        string   `json:"postMint"`
	OwnerBefore string   `json:"preOwner"`
	Owner       string   `json:"postOwner"`
	Before      *integer `json:"preAmount"`
	After       *integer `json:"postAmount"`
	Decimals    *int     `json:"postDecimals"`
}

type solanaTransaction struct {
	Index    *int            `json:"transactionIndex"`
	IDs      []string        `json:"signatures"`
	Accounts []string        `json:"accountKeys"` // those who sign it come first
	Signers  int             `json:"numRequiredSignatures"`
	Error    json.RawMessage `json:"err"` // null is good
}

// from is the only one who signed the transaction. If more people signed it, we can't be sure whose
// money it is.
func (t solanaTransaction) from() string {
	if t.Signers == 1 {
		return t.Accounts[0]
	}
	return ""
}

// codeOf is how a code of our bot looks. The QR code of the page donate/ has it as the "reference" of
// Solana Pay: a wallet that knows this standard writes it into the payment, next to the accounts. So we
// see whose QR code it was, also when somebody changed the amount. It has 32 bytes, like every address
// there, but nobody owns it.
const codeOf = `^tea` + base58 + `{40}$`

var codes = regexp.MustCompile(codeOf)

func (t solanaTransaction) code() string {
	if i := slices.IndexFunc(t.Accounts[t.Signers:], codes.MatchString); i >= 0 {
		return t.Accounts[t.Signers+i]
	}
	return ""
}

func readSolana(line []byte, s search) ([]Gift, error) {
	var block solanaBlock
	if err := json.Unmarshal(line, &block); err != nil {
		return nil, err
	}
	return block.gifts(s)
}

// gifts reads a block of the Portal, or a transaction of the RPC, see history.block.
func (block solanaBlock) gifts(s search) ([]Gift, error) {
	all := map[int]solanaTransaction{}
	for _, t := range block.Transactions {
		if t.Index == nil || len(t.IDs) == 0 || t.Signers < 1 || len(t.Accounts) < t.Signers || t.Error == nil {
			return nil, errors.New("a transaction isn't complete")
		}
		all[*t.Index] = t
	}
	var paid []payment
	add := func(index *int, coin string, before, after integer) error {
		var t solanaTransaction
		ok := false
		if index != nil {
			t, ok = all[*index]
		}
		if !ok {
			return errors.New("a payment without its transaction")
		}
		// What we signed ourselves is no gift, for example when we change one coin into another.
		own := slices.ContainsFunc(t.Accounts[:t.Signers], func(a string) bool { return s.own[a] })
		if string(t.Error) != "null" || own {
			return nil
		}
		was, err := number(string(before))
		if err != nil {
			return err
		}
		is, err := number(string(after))
		if err != nil {
			return err
		}
		paid = append(paid, payment{t.IDs[0], coin, t.from(), new(big.Int).Sub(is, was), t.code()})
		return nil
	}
	for _, b := range block.Balances {
		if b.Account != s.Address || !slices.Contains(s.Coins, "sol") {
			return nil, errors.New("a payment to somebody else")
		}
		if err := add(b.Index, "sol", b.Before, b.After); err != nil {
			return nil, err
		}
	}
	for _, b := range block.Tokens {
		coin, ok := s.coinOf(b.Mint)
		if !ok || b.Owner != s.Address || b.After == nil || b.Decimals == nil || *b.Decimals != tokens[s.Network][coin].decimals {
			return nil, errors.New("a payment with another token, or to somebody else")
		}
		before := integer("0")
		if b.Before != nil {
			if before = *b.Before; b.MintBefore != b.Mint {
				return nil, errors.New("an account changed its token")
			}
			if b.OwnerBefore != s.Address {
				continue // somebody gave us a whole account. That is no normal payment
			}
		}
		if err := add(b.Index, coin, before, *b.After); err != nil {
			return nil, err
		}
	}
	return s.gifts(paid, block.Header.Time)
}
