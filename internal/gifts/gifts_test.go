package gifts

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// The addresses are public examples from the documentation of the networks, or made up. The answers
// are written like the documentation of each source describes them. None of them is a real one,
// because the tests never go online.
const (
	ourBitcoin  = "bc1qar0srrr7xfkvy5l643lydnw9re59gtzzwf5mdq"
	ourEthereum = "0x5aAeb6053F3E94C9b9A09f33669435E7Ef1BeAed"
	ourSolana   = "TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA"
	ourTron     = "TJRabPrwbZy45sbavfcjinPJC18kjpRTv8"

	friend       = "0x00000000000000000000000000000000000000f1"
	router       = "0x00000000000000000000000000000000000000f2"
	solanaFriend = "7xKXtg2CW87d97TXJSDpbD5jBkheTqA83TZRuJosgAsU"
	tronFriend   = "TQ5sTronFriendAddress1111111111111"
)

var (
	since = time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	now   = since.Add(48 * time.Hour)
	noon  = since.Add(12 * time.Hour).Unix()

	us = strings.ToLower(ourEthereum)
)

func searchFor(network, address string, coins ...string) search {
	own := map[string]bool{ourBitcoin: true, us: true, ourSolana: true, ourTron: true}
	return search{Wallet{network, plain(network, address), coins}, 0, since, now, own}
}

func hash(n int) string { return fmt.Sprintf("0x%064x", n) }

func TestAmount(t *testing.T) {
	for _, test := range []struct {
		units    string
		decimals int
		want     string
	}{
		{"10000000", 6, "10"},
		{"1", 6, "0.000001"},
		{"12345670", 6, "12.34567"},
		{"1999999999", 9, "1.999999"}, // cut, not 2
		{"50000000", 9, "0.05"},
		{"1234", 8, "0.000012"},
		{"100000000", 8, "1"},
		{"300000000000000", 18, "0.0003"},
		{"123456789012345678901234567890", 18, "123456789012.345678"}, // a float has no place for this one
		{"9007199254740993", 6, "9007199254.740993"},
		{"0", 18, "0"},
	} {
		n, _ := new(big.Int).SetString(test.units, 10)
		if got := amount(n, test.decimals); got != test.want {
			t.Errorf("%s with %d decimals: got %s, want %s", test.units, test.decimals, got, test.want)
		}
	}
}

func TestTokens(t *testing.T) {
	seen := map[string]bool{}
	for network, coins := range tokens {
		for coin, token := range coins {
			if least[coin] == 0 || token.decimals < 6 {
				t.Errorf("%s on %s isn't complete", coin, network)
			}
			if token.contract == "" {
				continue
			}
			if !addresses[kind(network)].MatchString(token.contract) {
				t.Errorf("%s on %s has a wrong contract: %s", coin, network, token.contract)
			}
			if seen[network+token.contract] {
				t.Errorf("%s on %s has the contract of another coin", coin, network)
			}
			seen[network+token.contract] = true
			if (token.decimals == 18) != (network == "bnb") {
				t.Errorf("%s on %s has %d decimals", coin, network, token.decimals)
			}
		}
	}
	for coin, want := range map[string]string{"btc": "0.000001", "eth": "0.00001", "sol": "0.0002", "usdc": "0.08", "usdt": "0.08"} {
		for _, coins := range tokens {
			if token, ok := coins[coin]; ok {
				if got := amount(smallest(coin, token.decimals), token.decimals); got != want {
					t.Errorf("the smallest gift with %s is %s, want %s", coin, got, want)
				}
			}
		}
	}
	if Knows("tron", "usdc") || Knows("moon", "btc") || !Knows("base", "eth") {
		t.Error("Knows is wrong")
	}
}

// ethereumLog is a payment with a token inside a block.
func ethereumLog(index int, contract, from, to, amount string) string {
	return fmt.Sprintf(`{"transactionIndex":%d,"transactionHash":"%s","address":"%s","topics":["%s","%s","%s"],"data":"%s"}`,
		index, hash(index), contract, transfer, topic(from), topic(to), amount)
}

func ethereumTx(index int, from, to, value string, status int) string {
	return fmt.Sprintf(`{"transactionIndex":%d,"hash":"%s","from":"%s","to":"%s","value":"%s","status":%d}`, index, hash(index), from, to, value, status)
}

func call(index int, place, kind, from, to, value, more string) string {
	return fmt.Sprintf(`{"transactionIndex":%d,"traceAddress":%s,"type":"call","action":{"callType":"%s","from":"%s","to":"%s","value":"%s"}%s}`,
		index, place, kind, from, to, value, more)
}

func block(number int, unix int64, more string) string {
	return fmt.Sprintf(`{"header":{"number":%d,"timestamp":%d}%s}`, number, unix, more)
}

func units(n int64, decimals int) string {
	return "0x" + fmt.Sprintf("%064x", new(big.Int).Mul(big.NewInt(n), power(decimals)))
}

func short1(list []Gift) string {
	var out []string
	for _, g := range list {
		code := ""
		if g.Code != "" {
			code = " with " + g.Code
		}
		out = append(out, g.Amount+" "+g.Coin+" from "+g.From+code)
	}
	return strings.Join(out, ", ")
}

func TestEthereum(t *testing.T) {
	usdc, usdt := tokens["ethereum"]["usdc"].contract, tokens["ethereum"]["usdt"].contract
	const eth = "0x2386f26fc10000" // 0.01
	paid := ethereumTx(1, friend, usdc, "0x0", 1)
	for _, test := range []struct{ name, block, want, problem string }{
		{"a token", `,"transactions":[` + paid + `],"logs":[` + ethereumLog(1, usdc, friend, us, units(10, 6)) + `]`, "10 usdc from " + friend, ""},
		{"a fake token with the same name", `,"transactions":[` + paid + `],"logs":[` + ethereumLog(1, router, friend, us, units(10_000, 6)) + `]`, "", "another token"},
		{"the coin of another network", `,"transactions":[` + paid + `],"logs":[` + ethereumLog(1, tokens["bnb"]["usdt"].contract, friend, us, units(10, 18)) + `]`, "", "another token"},
		{"a token to somebody else", `,"transactions":[` + paid + `],"logs":[` + ethereumLog(1, usdc, friend, router, units(10, 6)) + `]`, "", "somebody else"},
		{"too small", `,"transactions":[` + paid + `],"logs":[` + ethereumLog(1, usdc, friend, us, "0x"+strings.Repeat("0", 59)+"1387f") + `]`, "", ""},
		{"zero", `,"transactions":[` + paid + `],"logs":[` + ethereumLog(1, usdc, friend, us, units(0, 6)) + `]`, "", ""},
		{"a strange amount", `,"transactions":[` + paid + `],"logs":[` + ethereumLog(1, usdc, friend, us, "0x") + `]`, "", "wrong amount"},
		{"from us", `,"transactions":[` + paid + `],"logs":[` + ethereumLog(1, usdc, us, us, units(10, 6)) + `]`, "", ""},
		{"we changed ETH into USDC", `,"transactions":[` + ethereumTx(1, us, router, eth, 1) + `],"logs":[` + ethereumLog(1, usdc, router, us, units(10, 6)) + `]`, "", ""},
		{"new coins from another network", `,"transactions":[` + paid + `],"logs":[` + ethereumLog(1, usdc, nobody, us, units(10, 6)) + `]`, "10 usdc from ", ""},
		{"twice in one transaction", `,"transactions":[` + paid + `],"logs":[` + ethereumLog(1, usdc, friend, us, units(1, 6)) + "," + ethereumLog(1, usdc, friend, us, units(2, 6)) + `]`, "3 usdc from " + friend, ""},
		{"two coins in one transaction", `,"transactions":[` + paid + `],"logs":[` + ethereumLog(1, usdc, friend, us, units(1, 6)) + "," + ethereumLog(1, usdt, friend, us, units(2, 6)) + `]`, "1 usdc from " + friend + ", 2 usdt from " + friend, ""},
		{"no transaction", `,"logs":[` + ethereumLog(1, usdc, friend, us, units(10, 6)) + `]`, "", "without its transaction"},
		{"ETH", `,"transactions":[` + ethereumTx(1, friend, us, eth, 1) + `]`, "0.01 eth from " + friend, ""},
		{"ETH that failed", `,"transactions":[` + ethereumTx(1, friend, us, eth, 0) + `]`, "", ""},
		{"no word about whether it failed", `,"transactions":[{"transactionIndex":1,"hash":"` + hash(1) + `","from":"` + friend + `","to":"` + us + `","value":"` + eth + `"}]`, "", "isn't complete"},
		{"too little ETH", `,"transactions":[` + ethereumTx(1, friend, us, "0x1", 1) + `]`, "", ""},
		{"the direct payment is also a call", `,"transactions":[` + ethereumTx(1, friend, us, eth, 1) + `],"traces":[` + call(1, "[]", "call", friend, us, eth, "") + `]`, "0.01 eth from " + friend, ""},
		{"ETH from a smart wallet", `,"transactions":[` + ethereumTx(1, friend, router, "0x0", 1) + `],"traces":[` +
			call(1, "[]", "call", friend, router, "0x0", "") + "," + call(1, "[0]", "call", router, us, eth, "") + `]`, "0.01 eth from " + router, ""},
		{"the call around it failed", `,"transactions":[` + ethereumTx(1, friend, router, "0x0", 1) + `],"traces":[` +
			call(1, "[]", "call", friend, router, "0x0", "") + "," + call(1, "[0]", "call", router, router, "0x0", `,"error":"Reverted"`) + "," + call(1, "[0,3]", "call", router, us, eth, "") + `]`, "", ""},
		{"the calls around it are missing", `,"transactions":[` + ethereumTx(1, friend, router, "0x0", 1) + `],"traces":[` + call(1, "[0,3]", "call", router, us, eth, "") + `]`, "", "around it"},
		{"a call that moves nothing", `,"transactions":[` + ethereumTx(1, friend, router, "0x0", 1) + `],"traces":[` + call(1, "[0]", "delegatecall", router, us, eth, "") + `]`, "", ""},
		{"an empty block", "", "", ""},
	} {
		s, line := searchFor("ethereum", ourEthereum, "eth", "usdt", "usdc"), block(100, noon, test.block)
		list, err := readEthereum([]byte(line), s)
		keep(test.name, "ethereum", s, []string{line}, list, 0, err)
		check(t, test.name, list, err, test.want, test.problem)
	}

	// The same number is much less on BNB Chain, because the coins have 18 decimals there.
	usdt = tokens["bnb"]["usdt"].contract
	paid = ethereumTx(1, friend, usdt, "0x0", 1)
	s := searchFor("bnb", ourEthereum, "usdt", "usdc")
	line := block(100, noon, `,"transactions":[`+paid+`],"logs":[`+ethereumLog(1, usdt, friend, us, units(25, 18))+`]`)
	list, err := readEthereum([]byte(line), s)
	keep("BNB Chain", "ethereum", s, []string{line}, list, 0, err)
	check(t, "BNB Chain", list, err, "25 usdt from "+friend, "")
	list, err = readEthereum([]byte(block(100, noon, `,"transactions":[`+paid+`],"logs":[`+ethereumLog(1, usdt, friend, us, units(25, 6))+`]`)), s)
	check(t, "BNB Chain with 6 decimals", list, err, "", "")

	for name, unix := range map[string]int64{"in milliseconds": noon * 1000, "none": 0, "in the future": now.Add(24 * time.Hour).Unix()} {
		s, line := searchFor("ethereum", ourEthereum, "eth"), block(100, unix, `,"transactions":[`+ethereumTx(1, friend, us, eth, 1)+`]`)
		list, err = readEthereum([]byte(line), s)
		keep("a time "+name, "ethereum", s, []string{line}, list, 0, err)
		check(t, "a time "+name, list, err, "", "wrong time")
	}
	list, err = readEthereum([]byte(block(100, since.Unix()-1, `,"transactions":[`+ethereumTx(1, friend, us, eth, 1)+`]`)), searchFor("ethereum", ourEthereum, "eth"))
	check(t, "before the first day", list, err, "", "")
}

func check(t *testing.T, name string, list []Gift, err error, want, problem string) {
	t.Helper()
	if got := short1(list); got != want {
		t.Errorf("%s: got %q, want %q", name, got, want)
	}
	if problem == "" && err != nil || problem != "" && (err == nil || !strings.Contains(err.Error(), problem)) {
		t.Errorf("%s: the problem is %v, want %q", name, err, problem)
	}
}

func TestSolana(t *testing.T) {
	usdc := tokens["solana"]["usdc"].contract
	id := strings.Repeat("5", 87)
	tx := func(signers, problem string) string {
		return fmt.Sprintf(`"transactions":[{"transactionIndex":7,"signatures":["%s"],"accountKeys":["%s","%s","%s"],"numRequiredSignatures":%s,"err":%s}]`,
			id, solanaFriend, usdc, ourSolana, signers, problem)
	}
	good := tx("1", "null")
	code := "tea" + strings.Repeat("7", 40)
	coded := func(code string) string {
		return strings.Replace(good, ourSolana+`"]`, ourSolana+`","`+code+`"]`, 1)
	}
	sol := func(before, after string) string {
		return fmt.Sprintf(`"balances":[{"transactionIndex":7,"account":"%s","pre":%s,"post":%s}]`, ourSolana, before, after)
	}
	token := func(mint, owner, more string) string {
		return fmt.Sprintf(`"tokenBalances":[{"transactionIndex":7,"account":"%s","postMint":"%s","postOwner":"%s","postDecimals":6%s}]`, usdc, mint, owner, more)
	}
	before := func(owner, amount string) string {
		return fmt.Sprintf(`,"preMint":"%s","preOwner":"%s","preAmount":"%s"`, usdc, owner, amount)
	}
	for _, test := range []struct{ name, block, want, problem string }{
		{"SOL", good + "," + sol(`"1000"`, `"50001000"`), "0.05 sol from " + solanaFriend, ""},
		{"SOL with plain numbers", good + "," + sol(`1000`, `50001000`), "0.05 sol from " + solanaFriend, ""},
		{"too little SOL", good + "," + sol(`"0"`, `"199999"`), "", ""},
		{"less SOL than before", good + "," + sol(`"50001000"`, `"1000"`), "", ""},
		{"SOL that failed", tx("1", `{"InstructionError":[0,"Custom"]}`) + "," + sol(`"0"`, `"50000000"`), "", ""},
		{"no word about whether it failed", strings.Replace(good, `,"err":null`, "", 1) + "," + sol(`"0"`, `"50000000"`), "", "isn't complete"},
		{"two people signed it", tx("2", "null") + "," + sol(`"0"`, `"50000000"`), "0.05 sol from ", ""},
		{"we signed it", tx("3", "null") + "," + sol(`"0"`, `"50000000"`), "", ""},
		{"a token in a new account", good + "," + token(usdc, ourSolana, `,"postAmount":"10000000"`), "10 usdc from " + solanaFriend, ""},
		{"a token", good + "," + token(usdc, ourSolana, before(ourSolana, "10000000")+`,"postAmount":"12500000"`), "2.5 usdc from " + solanaFriend, ""},
		{"a fake token", good + "," + token(solanaFriend, ourSolana, `,"postAmount":"10000000"`), "", "another token"},
		{"a token of somebody else", good + "," + token(usdc, solanaFriend, `,"postAmount":"10000000"`), "", "somebody else"},
		{"a whole account", good + "," + token(usdc, ourSolana, before(solanaFriend, "10000000")+`,"postAmount":"10000000"`), "", ""},
		{"no amount", good + "," + token(usdc, ourSolana, ""), "", "somebody else"},
		{"no transaction", token(usdc, ourSolana, `,"postAmount":"10000000"`), "", "without its transaction"},
		{"not a number", good + "," + sol(`"0"`, `"5e9"`), "", "wrong amount"},
		{"our QR code", coded(code) + "," + token(usdc, ourSolana, `,"postAmount":"10000001"`), "10.000001 usdc from " + solanaFriend + " with " + code, ""},
		{"a code that isn't ours", coded(code[:42]) + "," + token(usdc, ourSolana, `,"postAmount":"10000000"`), "10 usdc from " + solanaFriend, ""},
		{"all decimals", good + "," + sol(`"0"`, `"8131720"`), "0.008131 sol from " + solanaFriend, ""},
	} {
		s, line := searchFor("solana", ourSolana, "sol", "usdt", "usdc"), block(100, noon, ","+test.block)
		list, err := readSolana([]byte(line), s)
		keep(test.name, "solana", s, []string{line}, list, 0, err)
		check(t, test.name, list, err, test.want, test.problem)
		if test.name == "all decimals" && (len(list) != 1 || list[0].Units != "8131720") {
			t.Errorf("our bot needs all decimals: %+v", list)
		}
	}
}

// ask starts a server with these answers, one after the other, and returns a reader for it, and
// what it was asked.
func ask(t *testing.T, answers ...string) (*reader, *[]string) {
	t.Helper()
	var asked []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if asked = append(asked, r.URL.String()+string(body)); len(asked) > len(answers) {
			w.WriteHeader(http.StatusTeapot)
			return
		}
		if status := 0; strings.HasPrefix(answers[len(asked)-1], "status ") {
			fmt.Sscanf(answers[len(asked)-1], "status %d", &status)
			w.WriteHeader(status)
			return
		}
		io.WriteString(w, answers[len(asked)-1])
	}))
	t.Cleanup(server.Close)
	return &reader{address: server.URL + "/", again: time.Millisecond, most: 5 * time.Second}, &asked
}

func bitcoinTx(id int, height int, from, to string, amount int64) string {
	return fmt.Sprintf(`{"txid":"%064x","vin":[{"is_coinbase":false,"prevout":{"scriptpubkey_address":"%s","value":99999999}},{"is_coinbase":false,"prevout":{"scriptpubkey_address":"bc1qsecond","value":5}}],
		"vout":[{"scriptpubkey_type":"op_return","value":0},{"scriptpubkey_address":"%s","value":%d},{"scriptpubkey_address":"bc1qchange","value":7}],
		"status":{"confirmed":true,"block_height":%d,"block_time":%d}}`, id, from, to, amount, height, noon)
}

func TestBitcoin(t *testing.T) {
	const sender = "bc1qw508d6qejxtdg4y5r3zarvary0c5xw7kv8f3t4"
	s := searchFor("bitcoin", ourBitcoin, "btc")
	page := "[" + strings.Join([]string{
		bitcoinTx(9, 999, sender, ourBitcoin, 20_000), // only two blocks have it
		bitcoinTx(8, 998, sender, ourBitcoin, 12_345), // 0.00012345
		bitcoinTx(7, 990, ourBitcoin, ourBitcoin, 50_000),
		bitcoinTx(6, 980, sender, ourBitcoin, 99),
		bitcoinTx(5, 970, "<b>", ourBitcoin, 100),
	}, ",") + "]"
	r, asked := ask(t, "1000\n", page, "[]")
	list, next, err := readBitcoin(context.Background(), r, s)
	keep("Bitcoin", "bitcoin", s, []string{"1000\n", page, "[]"}, list, next, err)
	check(t, "Bitcoin", list, err, "0.000123 btc from "+sender+", 0.000001 btc from ", "")
	if next != 999 {
		t.Errorf("the next search starts with block %d", next)
	}
	if want := fmt.Sprintf("/address/%s/txs/chain/%064x", ourBitcoin, 5); (*asked)[2] != want {
		t.Errorf("the second page is %s, want %s", (*asked)[2], want)
	}

	s.next = 990 // from here on, everything is known
	r, _ = ask(t, "1000", page)
	list, next, err = readBitcoin(context.Background(), r, s)
	keep("only new payments", "bitcoin", s, []string{"1000", page}, list, next, err)
	check(t, "only new payments", list, err, "0.000123 btc from "+sender, "")

	s.next = 0
	for name, test := range map[string][3]string{
		"no number":     {"<html>", "", "no number"},
		"no list":       {"1000", `{"error":"x"}`, "cannot unmarshal"},
		"not confirmed": {"1000", strings.Replace(page, `"confirmed":true`, `"confirmed":false`, 1), "wrong order"},
		"wrong order":   {"1000", "[" + bitcoinTx(1, 900, sender, ourBitcoin, 5000) + "," + bitcoinTx(2, 901, sender, ourBitcoin, 5000) + "]", "wrong order"},
		"somebody else": {"1000", "[" + bitcoinTx(1, 900, sender, sender, 5000) + "]", "somebody else"},
		"no sender":     {"1000", `[{"txid":"1","vin":[],"vout":[],"status":{"confirmed":true,"block_height":900,"block_time":` + fmt.Sprint(noon) + `}}]`, "without a sender"},
	} {
		r, _ := ask(t, test[0], test[1])
		list, next, err := readBitcoin(context.Background(), r, s)
		keep(name, "bitcoin", s, test[:2], list, next, err)
		check(t, name, list, err, "", test[2])
	}
}

func tronTx(id int, unix int64, contract, from, to, kind, value string) string {
	return fmt.Sprintf(`{"transaction_id":"%064x","token_info":{"symbol":"USDT","address":"%s","decimals":6,"name":"Tether USD"},"block_timestamp":%d,"from":"%s","to":"%s","type":"%s","value":"%s"}`,
		id, contract, unix*1000, from, to, kind, value)
}

func tronPageOf(list ...string) string {
	return `{"data":[` + strings.Join(list, ",") + `],"success":true,"meta":{"page_size":` + fmt.Sprint(len(list)) + `}}`
}

func TestTron(t *testing.T) {
	usdt := tokens["tron"]["usdt"].contract
	s := searchFor("tron", ourTron, "usdt")
	page := tronPageOf(
		tronTx(1, noon, usdt, tronFriend, ourTron, "Transfer", "25000000"),
		tronTx(2, noon+1, usdt, tronFriend, ourTron, "Approval", "25000000"),
		tronTx(3, noon+2, usdt, tronFriend, ourTron, "Transfer", "1"),
		tronTx(4, noon+3, usdt, ourTron, ourTron, "Transfer", "25000000"),
	)
	r, asked := ask(t, page)
	list, next, err := readTron(context.Background(), r, s)
	keep("Tron", "tron", s, []string{page}, list, next, err)
	check(t, "Tron", list, err, "25 usdt from "+tronFriend, "")
	if next != (noon+3)*1000 {
		t.Errorf("the next search starts at %d", next)
	}
	for _, want := range []string{"/v1/accounts/" + ourTron + "/transactions/trc20?", "only_confirmed=true", "only_to=true", "contract_address=" + usdt, fmt.Sprint("min_timestamp=", since.UnixMilli())} {
		if !strings.Contains((*asked)[0], want) {
			t.Errorf("the question has no %s: %s", want, (*asked)[0])
		}
	}

	for name, test := range map[string][2]string{
		"a fake token":       {tronPageOf(tronTx(1, noon, tronFriend, tronFriend, ourTron, "Transfer", "25000000")), "another token"},
		"somebody else":      {tronPageOf(tronTx(1, noon, usdt, tronFriend, tronFriend, "Transfer", "25000000")), "somebody else"},
		"18 decimals":        {strings.Replace(tronPageOf(tronTx(1, noon, usdt, tronFriend, ourTron, "Transfer", "25000000")), `"decimals":6`, `"decimals":18`, 1), "another token"},
		"not a number":       {tronPageOf(tronTx(1, noon, usdt, tronFriend, ourTron, "Transfer", "-25000000")), "wrong amount"},
		"a wrong order":      {tronPageOf(tronTx(1, noon, usdt, tronFriend, ourTron, "Transfer", "1"), tronTx(2, noon-1, usdt, tronFriend, ourTron, "Transfer", "1")), "wrong order"},
		"a wrong id":         {strings.Replace(tronPageOf(tronTx(1, noon, usdt, tronFriend, ourTron, "Transfer", "25000000")), `"transaction_id":"0`, `"transaction_id":"<`, 1), "wrong id"},
		"an error":           {`{"success":false,"error":"no"}`, "no list"},
		"nothing we know":    {`{"success":true}`, "no list"},
		"something else":     {`<html>`, "invalid"},
		"the source refuses": {"status 403", "403"},
	} {
		r, _ := ask(t, test[0])
		list, next, err := readTron(context.Background(), r, s)
		keep(name, "tron", s, test[:1], list, next, err)
		check(t, name, list, err, "", test[1])
	}

	// A full page: the next one starts with the time of its last payment.
	var full []string
	for i := range tronPage {
		full = append(full, tronTx(i, noon+int64(i), usdt, tronFriend, ourTron, "Transfer", "1000000"))
	}
	r, asked = ask(t, tronPageOf(full...), tronPageOf(full[tronPage-1], tronTx(tronPage, noon+1000, usdt, tronFriend, ourTron, "Transfer", "2000000")))
	s.next = (noon + 3600) * 1000
	list, next, err = readTron(context.Background(), r, s)
	if err != nil || len(list) != tronPage+2 || next != (noon+1000)*1000 {
		t.Errorf("two pages have %d payments until %d: %v", len(list), next, err)
	}
	for i, from := range []int64{noon, noon + tronPage - 1} {
		if want := fmt.Sprint("min_timestamp=", from*1000); !strings.Contains((*asked)[i], want) {
			t.Errorf("page %d must have %s: %s", i+1, want, (*asked)[i])
		}
	}
	g := &Gifts{}
	if g.add(list); len(g.List) != tronPage {
		t.Errorf("the list has %d gifts, so one is there twice or missing", len(g.List))
	}
}

func TestPortal(t *testing.T) {
	s := searchFor("ethereum", ourEthereum, "eth", "usdt", "usdc")
	gift := func(number, index int) string {
		return block(number, noon, `,"transactions":[`+ethereumTx(index, friend, us, "0x2386f26fc10000", 1)+`]`)
	}
	read := func(answers ...string) ([]Gift, int64, error, []string) {
		r, asked := ask(t, answers...)
		list, next, err := readPortal(context.Background(), r, "ethereum-mainnet", s, ethereumQuery(s), readEthereum)
		keep("the Portal", "portal", s, answers, list, next, err)
		return list, next, err, *asked
	}

	// The first time, with an answer that ends early.
	list, next, err, asked := read(`{"block_number":100}`, `{"number":200,"hash":"0x1"}`, gift(120, 1)+"\n"+block(150, noon, "")+"\n", gift(170, 2)+"\n"+block(200, noon, ""))
	if err != nil || len(list) != 2 || next != 201 {
		t.Errorf("got %d gifts, next is %d: %v", len(list), next, err)
	}
	if want := fmt.Sprintf("/ethereum-mainnet/timestamps/%d/block", since.Unix()); asked[0] != want || asked[1] != "/ethereum-mainnet/finalized-head" {
		t.Errorf("the first questions are %s, want %s", asked[:2], want)
	}
	for i, from := range []int{100, 151} {
		path, body, _ := strings.Cut(asked[2+i], "{")
		var query struct {
			Type  string `json:"type"`
			First int    `json:"fromBlock"`
			Last  int    `json:"toBlock"`
			Logs  []struct {
				Address, Topic0, Topic2 []string
				Transaction             bool
			}
			Transactions, Traces []map[string]any
		}
		if err := json.Unmarshal([]byte("{"+body), &query); err != nil {
			t.Fatal(err)
		}
		if path != "/ethereum-mainnet/finalized-stream" || query.Type != "evm" || query.First != from || query.Last != 200 || len(query.Transactions) != 1 || len(query.Traces) != 1 ||
			len(query.Logs) != 1 || len(query.Logs[0].Address) != 2 || query.Logs[0].Topic2[0] != "0x0000000000000000000000005aaeb6053f3e94c9b9a09f33669435e7ef1beaed" {
			t.Errorf("question %d is wrong: %s", i+1, asked[2+i])
		}
	}
	if q := ethereumQuery(searchFor("bnb", ourEthereum, "usdt")); q["traces"] != nil || q["transactions"] != nil {
		t.Error("BNB Chain has no ETH, so its question must be small")
	}

	if _, next, err, _ = read("status 404"); err == nil || next != 0 {
		t.Errorf("a network that the portal doesn't have must give a warning: %d, %v", next, err)
	}

	s.next = 150
	list, next, err, _ = read(`{"number":149}`)
	if err != nil || len(list) != 0 || next != 150 {
		t.Errorf("without a new block, got %v, %d, %v", list, next, err)
	}
	list, next, err, _ = read(`{"number":200}`, "status 204")
	if err != nil || len(list) != 0 || next != 150 {
		t.Errorf("with nothing new, got %v, %d, %v", list, next, err)
	}
	// The second answer is wrong: what was in the first one stays.
	list, next, err, _ = read(`{"number":200}`, gift(160, 1), "status 400")
	if err == nil || len(list) != 1 || next != 161 {
		t.Errorf("after a problem, got %v, %d, %v", list, next, err)
	}
	// A busy source gets another try.
	list, next, err, _ = read("status 503", `{"number":200}`, "status 429", gift(200, 1))
	if err != nil || len(list) != 1 || next != 201 {
		t.Errorf("with a busy source, got %v, %d, %v", list, next, err)
	}
	for name, answer := range map[string]string{
		"an old block":        gift(149, 1),
		"a block too new":     gift(201, 1),
		"the same twice":      gift(160, 1) + "\n" + gift(160, 1),
		"no block":            "\n",
		"half a block":        gift(160, 1)[:50],
		"something different": "<html>",
	} {
		list, next, err, _ = read(`{"number":200}`, answer)
		if err == nil || len(list) != 0 || next != 150 {
			t.Errorf("%s: got %v, %d, %v", name, list, next, err)
		}
	}
	for _, answer := range []string{"null", "{}", "[]"} {
		if _, next, err, _ = read(answer); err == nil || next != 150 {
			t.Errorf("the newest block is %s: got %d, %v", answer, next, err)
		}
	}
}

// TestFind reads all networks at once, first when everything works, and then when nothing does.
func TestFind(t *testing.T) {
	var lock sync.Mutex
	published, broken := "", false
	saved := filepath.Join(t.TempDir(), "gifts.json")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		lock.Lock()
		defer lock.Unlock()
		if r.Header.Get("User-Agent") != "oopsdex-website" {
			t.Errorf("%s has the user agent %q", r.URL, r.Header.Get("User-Agent"))
		}
		part := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		switch {
		case part[0] == "gifts.json" && published == "":
			http.NotFound(w, r)
		case part[0] == "gifts.json":
			io.WriteString(w, published)
		case broken && part[0] == "portal":
			w.WriteHeader(http.StatusInternalServerError)
		case broken || part[0] == "mempool": // the other source for Bitcoin has to help
			io.WriteString(w, "<html>")
		case part[0] == "portal" && part[2] == "timestamps":
			io.WriteString(w, `{"block_number":100}`)
		case part[0] == "portal" && part[2] == "finalized-head":
			io.WriteString(w, `{"number":200}`)
		case part[0] == "portal" && part[1] == "solana-mainnet":
			io.WriteString(w, block(200, noon+1, fmt.Sprintf(`,"transactions":[{"transactionIndex":7,"signatures":["%s"],"accountKeys":["%s"],"numRequiredSignatures":1,"err":null}],"balances":[{"transactionIndex":7,"account":"%s","pre":"0","post":"50000000"}]`,
				strings.Repeat("5", 87), solanaFriend, ourSolana)))
		case part[0] == "portal":
			io.WriteString(w, block(200, noon+2, `,"transactions":[`+ethereumTx(1, friend, us, "0x2386f26fc10000", 1)+`]`))
		case part[0] == "tron":
			io.WriteString(w, tronPageOf(tronTx(1, noon+3, tokens["tron"]["usdt"].contract, tronFriend, ourTron, "Transfer", "25000000")))
		case strings.HasSuffix(r.URL.Path, "height"):
			io.WriteString(w, "1000")
		case part[len(part)-1] == "chain":
			io.WriteString(w, "["+bitcoinTx(1, 900, "3P14159f73E4gFr7JterCCQh9QjiTjiZrG", ourBitcoin, 10_000)+"]")
		default:
			io.WriteString(w, "[]")
		}
	}))
	defer server.Close()
	source := func(path string) *reader {
		return &reader{address: server.URL + path, again: time.Millisecond, most: 5 * time.Second}
	}
	wallets := []Wallet{{"bitcoin", ourBitcoin, []string{"btc"}}, {"ethereum", ourEthereum, []string{"eth", "usdc"}}, {"base", ourEthereum, []string{"eth"}},
		{"solana", ourSolana, []string{"sol", "usdt"}}, {"tron", ourTron, []string{"usdt"}}}
	run := func() (*Gifts, []error) {
		return find(context.Background(), wallets, since, now, sources{saved, source("/gifts.json"), source("/rpc"), source("/portal/"), source("/tron/"), source("/mempool/"), source("/blockstream/")})
	}

	g, warnings := run()
	if len(warnings) > 0 {
		t.Fatal(warnings)
	}
	const want = "25 usdt tron, 0.01 eth base, 0.01 eth ethereum, 0.05 sol solana, 0.0001 btc bitcoin" // the newest first
	line := func(g *Gifts) string {
		var out []string
		for _, one := range g.List {
			out = append(out, one.Amount+" "+one.Coin+" "+one.Network)
			if one.Time.Location() != time.UTC || one.From == "" {
				t.Errorf("a gift isn't complete: %+v", one)
			}
		}
		return strings.Join(out, ", ")
	}
	if line(g) != want {
		t.Errorf("got  %s\nwant %s", line(g), want)
	}

	save := func(g *Gifts) string {
		data, err := json.Marshal(g)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	published = save(g)
	if g, warnings = run(); save(g) != published || len(warnings) > 0 {
		t.Errorf("without new payments, the list must stay the same: %s, %v", save(g), warnings)
	}
	g.Next = map[string]int64{} // now it reads the same payments once more
	published = save(g)
	if g, warnings = run(); line(g) != want || len(warnings) > 0 {
		t.Errorf("a payment is there twice: %s, %v", line(g), warnings)
	}
	published = save(g)

	broken = true
	g, warnings = run()
	if save(g) != published || len(warnings) != len(wallets) {
		t.Errorf("when no source works, the old gifts must stay: %s\n%v", save(g), warnings)
	}

	broken, published = false, "<html>"
	g, warnings = run()
	if line(g) != want || len(warnings) != 1 || !strings.Contains(warnings[0].Error(), "the last gifts") {
		t.Errorf("without the last gifts, the search starts again: %s, %v", line(g), warnings)
	}

	// The networks don't know the names, so the file of the last build has to help.
	if err := g.SetName(g.List[0].ID, "Sara", now); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(saved, []byte(save(g)), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, published = range []string{"<html>", ""} {
		if g, warnings = run(); line(g) != want || g.List[0].Name != "Sara" || len(warnings) != strings.Count(published, "html") {
			t.Errorf("the name is lost when the website answers %q: %s, %v", published, save(g), warnings)
		}
	}
	if err := os.Remove(saved); err != nil {
		t.Fatal(err)
	}
	// And the next builds keep it, also when they read the same payment again.
	g.Next = map[string]int64{}
	published = save(g)
	if g, warnings = run(); line(g) != want || g.List[0].Name != "Sara" || len(warnings) > 0 {
		t.Errorf("the next build doesn't keep the name: %s, %v", save(g), warnings)
	}
	published = strings.Replace(save(g), "Sara", "evil.com", 1)
	if g, _ = run(); g.List[0].Name != "" {
		t.Errorf("the list can't have the name %q", g.List[0].Name)
	}
	published = "<html>"

	wallets = []Wallet{{"moon", ourTron, []string{"usdt"}}}
	if g, warnings = run(); len(g.List) != 0 || len(warnings) != 2 {
		t.Errorf("an unknown network gives %v, %v", g.List, warnings)
	}
}

// TestNames has the same examples as the test of bot/names.js.
func TestNames(t *testing.T) {
	data, err := os.ReadFile("testdata/names.json")
	if err != nil {
		t.Fatal(err)
	}
	var names struct{ Good, Bad []string }
	if err := json.Unmarshal(data, &names); err != nil || len(names.Good) < 10 || len(names.Bad) < 10 {
		t.Fatal("the examples aren't complete:", err)
	}
	for _, name := range names.Good {
		if !fits(name) {
			t.Errorf("%q must be allowed", name)
		}
	}
	for _, name := range names.Bad {
		if fits(name) {
			t.Errorf("%q must not be allowed", name)
		}
	}

	g := &Gifts{List: []Gift{{ID: "a"}, {ID: "b"}}}
	for _, step := range []struct{ id, name, want string }{
		{"b", "Sara", "Sara"}, {"b", "evil.com", "Sara"}, {"c", "Ana", "Sara"}, {"b", "سارا", "سارا"}, {"b", "", ""},
	} {
		err := g.SetName(step.id, step.name, now)
		if g.List[1].Name != step.want || g.List[0].Name != "" || (err == nil) != (step.name == step.want) {
			t.Errorf("after %+v, the list has %+v, %v", step, g.List, err)
		}
	}
}

// TestSetNameLate has a build that starts late: a newer answer of the owner stays.
func TestSetNameLate(t *testing.T) {
	g := &Gifts{List: []Gift{{ID: "a"}}}
	for _, step := range []struct {
		name  string
		after time.Duration
		want  string
	}{{"Sara", 10, "Sara"}, {"", 30, ""}, {"Sara", 10, ""}, {"Ana", 30, "Ana"}, {"Tom", 40, "Tom"}} {
		if err := g.SetName("a", step.name, now.Add(step.after*time.Second)); err != nil || g.List[0].Name != step.want {
			t.Errorf("after %+v, the name is %q, %v", step, g.List[0].Name, err)
		}
	}
}

// TestRepair has a list that lost its names, and one that has other names than our bot. The test of the bot
// checks that its answers look like this file.
func TestRepair(t *testing.T) {
	answer, err := os.ReadFile("testdata/teas.json")
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.Write(answer) }))
	defer server.Close()
	names := func(g *Gifts) string {
		var all []string
		for _, one := range g.List {
			all = append(all, one.Name)
		}
		return strings.Join(all, ",")
	}
	at := time.Unix(1798790000, 0).UTC()

	lost := &Gifts{List: []Gift{{ID: "sara"}, {ID: "tom"}, {ID: "ana"}, {ID: "zoe"}, {ID: "max"}, {ID: "kim"}, {ID: "nobody"}}}
	if err := lost.Repair(server.URL); err == nil || strings.Contains(err.Error(), "evil") || names(lost) != "Sara,Tom,,Zoe,,Kim," || !lost.List[0].Named.Equal(at) || !lost.List[1].Named.IsZero() {
		t.Errorf("a list without names gets %q, %v", names(lost), err)
	}
	other := &Gifts{List: []Gift{
		{ID: "sara", Name: "Sara", Named: at},
		{ID: "tom", Named: at},                              // somebody took it away
		{ID: "ana", Name: "Ana", Named: at.Add(-time.Hour)}, // an old copy
		{ID: "zoe", Name: "Zoe K.", Named: at.Add(time.Hour)},
		{ID: "kim", Name: "The oldest names have no time"},
	}}
	if err := other.Repair(server.URL); err != nil || names(other) != "Sara,,,Zoe K.,Kim" {
		t.Errorf("the newest names are %q, %v", names(other), err)
	}
	// The next one still knows that somebody took a name away.
	data, err := json.Marshal(other)
	if err != nil {
		t.Fatal(err)
	}
	if again, err := parse([]byte(strings.Replace(string(data), `"next":null`, `"next":{}`, 1))); err != nil || !again.List[2].Named.Equal(at) || again.List[2].Name != "" {
		t.Errorf("the file is %s, %v", data, err)
	}

	for _, broken := range []string{"<html>", "{}", `{"names":5}`} {
		answer = []byte(broken)
		if err := other.Repair(server.URL); err == nil || names(other) != "Sara,,,Zoe K.,Kim" {
			t.Errorf("%s gives %q, %v", broken, names(other), err)
		}
	}
	// A list that can't show a name says nothing about whether somebody took it away.
	g, err := parse([]byte(`{"gifts":[{"id":"a","name":"evil.com","named":"2027-01-01T00:00:00Z"}],"next":{}}`))
	if err != nil || g.List[0].Name != "" || !g.List[0].Named.IsZero() {
		t.Errorf("got %+v, %v", g, err)
	}
}

func TestMost(t *testing.T) {
	g := &Gifts{}
	var list []Gift
	for i := range most + 20 {
		list = append(list, Gift{ID: hash(i), Coin: "eth", Network: "base", Time: since.Add(time.Duration(i) * time.Minute)})
	}
	g.add(list)
	if len(g.List) != most || g.List[0].ID != hash(most+19) || !slices.IsSortedFunc(g.List, func(a, b Gift) int { return b.Time.Compare(a.Time) }) {
		t.Errorf("the list has %d gifts, and the first one is %s", len(g.List), g.List[0].ID)
	}
}

// TestSlow has a source that never answers. The build must not wait for it.
func TestSlow(t *testing.T) {
	stop := make(chan bool)
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { <-stop }))
	defer server.Close()
	defer close(stop)
	slow := func() *reader { return &reader{address: server.URL, again: time.Minute, most: 20 * time.Millisecond} }
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	start := time.Now()
	g, warnings := find(ctx, []Wallet{{"tron", ourTron, []string{"usdt"}}}, since, now, sources{last: slow(), tron: slow()})
	if len(g.List) != 0 || len(warnings) != 2 || time.Since(start) > 10*time.Second {
		t.Errorf("after %s, got %v and %v", time.Since(start), g.List, warnings)
	}
}
