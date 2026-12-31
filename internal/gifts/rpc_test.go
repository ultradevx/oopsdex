package gifts

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

const (
	usdtAccount = "UsdtAccount11111111111111111111111111111111"
	usdcAccount = "UsdcAccount11111111111111111111111111111111"
	oldAccount  = "Csed111111111111111111111111111111111111111" // we closed this one
)

// result is an answer of the RPC.
func result(text string) string { return `{"jsonrpc":"2.0","result":` + text + `,"id":1}` }

func accountsOf(slot int, contract string, list ...string) string {
	var out []string
	for _, a := range list {
		out = append(out, fmt.Sprintf(`{"pubkey":"%s","account":{"data":{"parsed":{"info":{"mint":"%s","owner":"%s"}}}}}`, a, contract, ourSolana))
	}
	return result(fmt.Sprintf(`{"context":{"slot":%d},"value":[%s]}`, slot, strings.Join(out, ",")))
}

// solanaID makes the ID of a transaction from one letter.
func solanaID(letter string) string { return strings.Repeat(letter, 87) }

func entry(letter string, slot int, problem string) string {
	return fmt.Sprintf(`{"signature":"%s","slot":%d,"blockTime":%d,"err":%s,"memo":null,"confirmationStatus":"finalized"}`, solanaID(letter), slot, noon, problem)
}

func entries(list ...string) string { return result("[" + strings.Join(list, ",") + "]") }

func tokenAt(index int, mint, owner, units string) string {
	return fmt.Sprintf(`{"accountIndex":%d,"mint":"%s","owner":"%s","uiTokenAmount":{"amount":"%s","decimals":6}}`, index, mint, owner, units)
}

// rpcTx is a transaction of a friend. Its accounts are the friend, our address, our account for USDT, the
// one that we closed, and what more has. The lists are the tokens before and after.
func rpcTx(letter string, slot int, sol string, before, after []string, more ...string) string {
	keys := []string{solanaFriend, ourSolana, usdtAccount, oldAccount}
	keys = append(keys, more...)
	was, is := make([]string, len(keys)), make([]string, len(keys))
	var all []string
	for i, k := range keys {
		all = append(all, fmt.Sprintf(`{"pubkey":"%s","signer":%t,"source":"transaction","writable":true}`, k, i == 0))
		was[i], is[i] = "5", "5"
	}
	for _, token := range after { // before, a new account isn't there, and has no SOL
		var one rpcToken
		_ = json.Unmarshal([]byte(token), &one)
		if !slices.ContainsFunc(before, func(b string) bool { return strings.HasPrefix(b, fmt.Sprintf(`{"accountIndex":%d,`, *one.Index)) }) {
			was[*one.Index] = "0"
		}
	}
	is[1] = sol
	return result(fmt.Sprintf(`{"slot":%d,"blockTime":%d,"version":0,"meta":{"err":null,"preBalances":[%s],"postBalances":[%s],"preTokenBalances":[%s],"postTokenBalances":[%s]},"transaction":{"signatures":["%s"],"message":{"accountKeys":[%s]}}}`,
		slot, noon, strings.Join(was, ","), strings.Join(is, ","), strings.Join(before, ","), strings.Join(after, ","), solanaID(letter), strings.Join(all, ",")))
}

// questions are what the server was asked, like "getSlot".
func questions(asked []string) string {
	var out []string
	for _, a := range asked {
		var q struct{ Method string }
		_ = json.Unmarshal([]byte(strings.TrimPrefix(a, "/")), &q)
		out = append(out, strings.TrimPrefix(q.Method, "get"))
	}
	return strings.Join(out, " ")
}

func TestRPC(t *testing.T) {
	usdt, usdc := tokens["solana"]["usdt"].contract, tokens["solana"]["usdc"].contract
	const slot = 1032 // everything until 1000 is sure
	newest := result(fmt.Sprint(slot))
	code := "tea" + strings.Repeat("7", 40)
	ten := func(letter string, slot int) string {
		return rpcTx(letter, slot, "5", []string{tokenAt(2, usdt, ourSolana, "1000000")}, []string{tokenAt(2, usdt, ourSolana, "11000000")})
	}
	good, usdtList := ten("A", 900), accountsOf(slot, usdt, usdtAccount)
	from := " from " + solanaFriend
	one := []string{newest, usdtList, entries(entry("A", 900, "null"), entry("Z", 400, "null"))}
	with := func(old, new string) []string {
		if !strings.Contains(good, old) {
			t.Fatalf("the transaction has no %s", old)
		}
		return append(slices.Clone(one), strings.Replace(good, old, new, 1))
	}

	for _, test := range []struct {
		name, coin string
		start      int64
		answers    []string
		want       string
		after      int64
		problem    string
	}{
		{"USDT", "usdt", 500, append(slices.Clone(one), good), "10 usdt" + from, 1001, ""},
		{"no account yet", "usdc", 500, []string{newest, accountsOf(slot, usdc)}, "", 1001, ""},
		{"a new account without a balance before", "usdc", 500, []string{newest, accountsOf(slot, usdc, usdcAccount), entries(entry("B", 1010, "null")),
			rpcTx("B", 1010, "5", nil, []string{tokenAt(4, usdc, ourSolana, "2500000")}, usdcAccount)}, "2.5 usdc" + from, 1001, ""},
		{"a new account that somebody sent SOL to before", "usdc", 500, []string{newest, accountsOf(slot, usdc, usdcAccount), entries(entry("B", 1010, "null")),
			strings.Replace(rpcTx("B", 1010, "5", nil, []string{tokenAt(4, usdc, ourSolana, "2500000")}, usdcAccount), `"preBalances":[5,5,5,5,0]`, `"preBalances":[5,5,5,5,1]`, 1), entries(), result("0")}, "2.5 usdc" + from, 1001, ""},
		{"SOL", "sol", 500, []string{newest, entries(entry("C", 700, "null"), entry("Z", 499, "null")), rpcTx("C", 700, "50000005", nil, nil)}, "0.05 sol" + from, 1001, ""},
		{"our QR code", "sol", 500, []string{newest, entries(entry("C", 700, "null"), entry("Z", 499, "null")), rpcTx("C", 700, "50000005", nil, nil, code)}, "0.05 sol" + from + " with " + code, 1001, ""},
		{"a transaction that failed", "usdt", 500, []string{newest, usdtList, entries(entry("A", 900, `{"InstructionError":[0,"Custom"]}`), entry("Z", 400, "null"))}, "", 1001, ""},
		{"it failed, and only the transaction says so", "usdt", 500, with(`"err":null`, `"err":{"InstructionError":[0,"Custom"]}`), "", 1001, ""},
		{"we signed it", "usdt", 500, with(`"`+solanaFriend+`"`, `"`+ourTron+`"`), "", 1001, ""},
		{"a foreign token", "usdt", 500, append(slices.Clone(one), rpcTx("A", 900, "5", nil, []string{tokenAt(2, solanaFriend, ourSolana, "10000000")})), "", 1001, ""},
		{"the account of somebody else", "usdt", 500, append(slices.Clone(one), rpcTx("A", 900, "5", nil, []string{tokenAt(2, usdt, solanaFriend, "10000000")})), "", 1001, ""},
		{"a whole account", "usdt", 500, append(slices.Clone(one), rpcTx("A", 900, "5", []string{tokenAt(2, usdt, solanaFriend, "10000000")}, []string{tokenAt(2, usdt, ourSolana, "10000000")})), "", 1001, ""},
		{"too small", "usdt", 500, append(slices.Clone(one), rpcTx("A", 900, "5", nil, []string{tokenAt(2, usdt, ourSolana, "79999")})), "", 1001, ""},
		{"two accounts in one transaction", "usdt", 500, append(slices.Clone(one), rpcTx("A", 900, "5", nil, []string{tokenAt(2, usdt, ourSolana, "1000000"), tokenAt(3, usdt, ourSolana, "2000000")})), "3 usdt" + from, 1001, ""},
		{"nothing new", "usdt", 1001, []string{newest, usdtList, entries(entry("A", 900, "null"))}, "", 1001, ""},
		{"the Portal knew more", "usdt", 1030, []string{newest, usdtList, entries(entry("A", 1031, "null"), entry("Z", 400, "null")), ten("A", 1031)}, "10 usdt" + from, 1030, ""},
		{"two pages", "usdt", 500, []string{newest, usdtList, entries(entry("B", 950, "null")), ten("B", 950), entries(entry("A", 900, "null")), good, entries(), result("500")}, "10 usdt" + from + ", 10 usdt" + from, 1001, ""},

		// The first time, only the time of the payments says where to stop.
		{"the first time", "usdt", 0, []string{newest, usdtList, entries(entry("A", 900, "null"), strings.Replace(entry("Z", 400, "null"), fmt.Sprint(noon), fmt.Sprint(since.Unix()-1), 1)), good}, "10 usdt" + from, 1001, ""},
		{"the first time, and the server keeps some days", "usdt", 0, []string{newest, usdtList, entries(entry("A", 900, "null")), good, entries(), result("300"), result(fmt.Sprint(since.Unix() - 1))}, "10 usdt" + from, 1001, ""},
		{"the first time, and the server keeps too little", "usdt", 0, []string{newest, usdtList, entries(entry("A", 900, "null")), good, entries(), result("300"), result(fmt.Sprint(noon))}, "10 usdt" + from, 0, "nothing before slot 300"},
		{"the server forgot where we start", "usdt", 500, []string{newest, usdtList, entries(entry("A", 900, "null")), good, entries(), result("501")}, "10 usdt" + from, 500, "nothing before slot 501"},

		// A problem in the middle: what is done stays, and the next search starts with the rest.
		{"too many questions in the middle", "usdt", 500, []string{newest, usdtList, entries(entry("B", 950, "null"), entry("A", 900, "null"), entry("Z", 400, "null")), good, "status 429"}, "10 usdt" + from, 950, "429"},
		{"too many questions", "usdt", 500, []string{"status 429"}, "", 500, "429"},
		{"the server refuses us", "usdt", 500, []string{"status 403"}, "", 500, "403"},
		{"the second page is missing", "usdt", 500, []string{newest, usdtList, entries(entry("B", 950, "null")), ten("B", 950), "status 429"}, "10 usdt" + from, 500, "429"},
		{"it doesn't know the transaction", "usdt", 500, append(slices.Clone(one), result("null")), "", 900, "without a result"},
		{"a new version", "usdt", 500, append(slices.Clone(one), `{"jsonrpc":"2.0","error":{"code":-32015,"message":"Transaction version (2) is not supported"},"id":1}`), "", 900, "-32015"},
		{"the server is behind", "usdt", 500, []string{newest, `{"jsonrpc":"2.0","error":{"code":-32016,"message":"Minimum context slot has not been reached"},"id":1}`}, "", 500, "-32016"},
		{"the accounts are old", "usdt", 500, []string{newest, accountsOf(999, usdt, usdtAccount)}, "", 500, "isn't complete"},

		{"no slot", "usdt", 500, []string{result("0")}, "", 500, "no number"},
		{"something else", "usdt", 500, []string{"<html>"}, "", 500, "invalid"},
		{"an empty answer", "usdt", 500, []string{"{}"}, "", 500, "without a result"},
		{"accounts with another token", "usdt", 500, []string{newest, accountsOf(slot, usdc, usdcAccount)}, "", 500, "another token"},
		{"accounts of somebody else", "usdt", 500, []string{newest, strings.Replace(usdtList, ourSolana, solanaFriend, 1)}, "", 500, "somebody else"},
		{"a history in a wrong order", "usdt", 500, []string{newest, usdtList, entries(entry("A", 900, "null"), entry("B", 901, "null"))}, "", 500, "wrong order"},
		{"a history that isn't final", "usdt", 500, []string{newest, usdtList, strings.Replace(one[2], "finalized", "confirmed", 1)}, "", 500, "isn't complete"},
		{"a history without a word about whether it failed", "usdt", 500, []string{newest, usdtList, strings.Replace(one[2], `"err":null,`, "", 1)}, "", 500, "isn't complete"},
		{"another transaction", "usdt", 500, append(slices.Clone(one), ten("B", 900)), "", 900, "isn't complete"},
		{"another slot", "usdt", 500, append(slices.Clone(one), ten("A", 901)), "", 900, "isn't complete"},
		{"no time", "usdt", 500, with(fmt.Sprintf(`"blockTime":%d`, noon), `"blockTime":null`), "", 900, "isn't complete"},
		{"a wrong time", "usdt", 500, with(fmt.Sprintf(`"blockTime":%d`, noon), `"blockTime":5`), "", 900, "wrong time"},
		{"no word about whether it failed", "usdt", 500, with(`"err":null,`, ""), "", 900, "isn't complete"},
		{"no tokens", "usdt", 500, with(`"postTokenBalances"`, `"other"`), "", 900, "isn't complete"},
		{"a token without an owner", "usdt", 500, with(`"owner":"`+ourSolana+`",`, ""), "", 900, "isn't complete"},
		{"other decimals", "usdt", 500, append(slices.Clone(one), strings.ReplaceAll(good, `"decimals":6`, `"decimals":9`)), "", 900, "another token"},
		{"not a number", "usdt", 500, with(`"11000000"`, `"1.1e7"`), "", 900, "wrong amount"},
		{"a balance is missing", "usdt", 500, with(`"preBalances":[5,`, `"preBalances":[`), "", 900, "isn't complete"},
		{"the second one signed it", "usdt", 500, with(`"signer":true`, `"signer":false`), "", 900, "isn't complete"},
	} {
		s := searchFor("solana", ourSolana, test.coin)
		s.next = test.start
		r, asked := ask(t, test.answers...)
		r.tries, r.leave = 2, true
		list, next, err := readRPC(context.Background(), r, s)
		keep(test.name, "rpc", s, test.answers, list, next, err)
		check(t, test.name, list, err, test.want, test.problem)
		if next != test.after {
			t.Errorf("%s: the next search starts with slot %d, want %d", test.name, next, test.after)
		}
		if len(*asked) != len(test.answers) {
			t.Errorf("%s: it asked %s", test.name, questions(*asked))
		}
	}
}

// TestRPCRecorded has the real answers for the first tea that somebody paid with USDT, with the address of
// somebody else as the sender.
func TestRPCRecorded(t *testing.T) {
	data, err := os.ReadFile("testdata/solana.json")
	if err != nil {
		t.Fatal(err)
	}
	var lines []json.RawMessage
	if err := json.Unmarshal(data, &lines); err != nil {
		t.Fatal(err)
	}
	var answers []string
	for _, l := range lines {
		answers = append(answers, string(l))
	}
	const wallet = "DVR8Wcfn3scPsPriXoZqadn3KU76WSdzQezAojXAgdcE" // like in website/donate.go
	s := searchFor("solana", wallet, "usdt")
	s.next = 487992136
	r, asked := ask(t, answers...)
	list, next, err := readRPC(context.Background(), r, s)
	keep("the first tea", "rpc", s, answers, list, next, err)
	check(t, "the first tea", list, err, "2.493594 usdt from "+solanaFriend, "")
	if len(list) != 1 || !list[0].Time.Equal(time.Date(2026, 12, 31, 21, 45, 9, 0, time.UTC)) || next != 488352358-behind+1 {
		t.Errorf("got %+v, and the next search starts with slot %d", list, next)
	}
	// Nobody gets anything but our address, and what the same server said about it.
	for _, q := range *asked {
		if strings.Contains(q, solanaFriend) {
			t.Errorf("the question has the address of somebody else: %s", q)
		}
	}
	for i, want := range []string{`"params":[{"commitment":"finalized"}]`, `{"mint":"` + tokens["solana"]["usdt"].contract + `"}`, `{"commitment":"finalized","limit":1,"minContextSlot":488352326}`, `"maxSupportedTransactionVersion":1`} {
		if !strings.Contains((*asked)[i], want) {
			t.Errorf("question %d has no %s: %s", i+1, want, (*asked)[i])
		}
	}
}

// TestRPCAll reads all coins at once, like the website does. We closed an account after a payment, so only
// the history of our own address knows it.
func TestRPCAll(t *testing.T) {
	usdt, usdc := tokens["solana"]["usdt"].contract, tokens["solana"]["usdc"].contract
	s := searchFor("solana", ourSolana, "sol", "usdt", "usdc")
	s.next = 500
	closed := strings.Replace(rpcTx("D", 800, "5", []string{tokenAt(3, usdc, ourSolana, "7000000")}, nil), solanaFriend, ourTron, 1) // one of our addresses
	paid := rpcTx("C", 600, "5", nil, []string{tokenAt(3, usdc, ourSolana, "7000000")})
	both := rpcTx("A", 900, "50000005", nil, []string{tokenAt(2, usdt, ourSolana, "3000000")})
	start := []string{result("1032"), accountsOf(1032, usdt, usdtAccount), accountsOf(1032, usdc),
		entries(entry("A", 900, "null"), entry("D", 800, "null"), entry("Z", 400, "null")), // of our address
		entries(entry("B", 950, "null"), entry("A", 900, "null"), entry("Z", 400, "null")), // of our account for USDT
	}
	second := rpcTx("B", 950, "5", []string{tokenAt(2, usdt, ourSolana, "1")}, []string{tokenAt(2, usdt, ourSolana, "4000001")})
	third := rpcTx("E", 940, "5", []string{tokenAt(2, usdt, ourSolana, "1")}, []string{tokenAt(2, usdt, ourSolana, "5000001")})
	old := entries(entry("D", 800, "null"), entry("C", 600, "null"), entry("Y", 300, "null"))
	const first = "0.05 sol from " + solanaFriend + ", 3 usdt from " + solanaFriend
	for _, test := range []struct {
		name    string
		answers []string
		want    string
		after   int64
		problem string
	}{
		{"all", append(slices.Clone(start), both, closed, old, paid, second), first + ", 7 usdc from " + solanaFriend + ", 4 usdt from " + solanaFriend, 1001, ""},
		// Until we know all accounts, there is no progress: a payment could be missing.
		{"the closed account is missing", append(slices.Clone(start), both, "status 429"), first, 500, "429"},
		{"its history is missing", append(slices.Clone(start), both, closed, "status 429"), first, 500, "429"},
		{"its payment is missing", append(slices.Clone(start), both, closed, old, "status 429"), first, 600, "429"},
		{"the last one is missing", append(slices.Clone(start), both, closed, old, paid, "status 429"), first + ", 7 usdc from " + solanaFriend, 950, "429"},
		// The history of our address has the payment that made the account. There are more after it.
		{"a new account with three payments", []string{result("1032"), accountsOf(1032, usdt, usdtAccount), accountsOf(1032, usdc),
			entries(entry("A", 900, "null")), both, entries(entry("Z", 400, "null")),
			entries(entry("B", 950, "null")), second, entries(entry("E", 940, "null")), third, entries(entry("A", 900, "null"))},
			first + ", 4 usdt from " + solanaFriend + ", 5 usdt from " + solanaFriend, 1001, ""},
	} {
		r, _ := ask(t, test.answers...)
		r.leave = true
		list, next, err := readRPC(context.Background(), r, s)
		check(t, test.name, list, err, test.want, test.problem)
		if next != test.after {
			t.Errorf("%s: the next search starts with slot %d, want %d", test.name, next, test.after)
		}
	}
}

// TestRPCMost has more transactions than one search reads.
func TestRPCMost(t *testing.T) {
	const letters = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"
	name := func(i int) string { return letters[i%58:i%58+1] + letters[i/58:i/58+1] }
	s := searchFor("solana", ourSolana, "sol")
	s.next = 500
	var list, all []string
	for i := range rpcMost + 5 {
		id := strings.Repeat(name(i), 40)
		list = append([]string{strings.Replace(entry("A", 510+i, "null"), solanaID("A"), id, 1)}, list...)
		all = append(all, strings.Replace(rpcTx("A", 510+i, "50000005", nil, nil), solanaID("A"), id, 1))
	}
	page := entries(append(list, entry("Z", 400, "null"))...)
	r, _ := ask(t, append([]string{result("1032"), page}, all[:rpcMost]...)...)
	got, next, err := readRPC(context.Background(), r, s)
	if err != nil || len(got) != rpcMost || next != 510+rpcMost {
		t.Fatalf("got %d gifts, next is %d: %v", len(got), next, err)
	}
	s.next = next
	r, _ = ask(t, append([]string{result("1032"), page}, all[rpcMost:]...)...)
	if got, next, err = readRPC(context.Background(), r, s); err != nil || len(got) != 5 || next != 1001 {
		t.Errorf("the next search got %d gifts, next is %d: %v", len(got), next, err)
	}
}

// TestSourceChange stops one source in the middle, in both directions. No payment may be missing.
func TestSourceChange(t *testing.T) {
	usdt := tokens["solana"]["usdt"].contract
	s := searchFor("solana", ourSolana, "usdt")
	s.next = 500
	tx := func(letter string, slot int) string {
		return rpcTx(letter, slot, "5", nil, []string{tokenAt(2, usdt, ourSolana, "10000000")})
	}
	inPortal := func(letter string, slot int) string {
		return block(slot, noon, fmt.Sprintf(`,"transactions":[{"transactionIndex":7,"signatures":["%s"],"accountKeys":["%s"],"numRequiredSignatures":1,"err":null}],"tokenBalances":[{"transactionIndex":7,"account":"%s","postMint":"%s","postOwner":"%s","postDecimals":6,"postAmount":"10000000"}]`,
			solanaID(letter), solanaFriend, usdtAccount, usdt, ourSolana))
	}
	ids := func(list []Gift) string {
		g := &Gifts{}
		g.add(list)
		var out []string
		for _, one := range g.List {
			out = append(out, one.ID[:1])
		}
		return strings.Join(out, "")
	}
	history := []string{result("1032"), accountsOf(1032, usdt, usdtAccount), entries(entry("C", 950, "null"), entry("B", 900, "null"), entry("A", 800, "null"), entry("Z", 400, "null"))}

	// From the RPC to the Portal, in one search. The Portal starts with the payment that was missing.
	rpc, _ := ask(t, append(slices.Clone(history), tx("A", 800), "status 429")...)
	rpc.leave = true
	portal, asked := ask(t, `{"number":1040}`, inPortal("B", 900)+"\n"+block(920, noon, ""), "status 529", inPortal("C", 950)+"\n"+block(1040, noon, ""))
	list, next, err := sources{rpc: rpc, portal: portal}.search(context.Background(), s)
	if ids(list) != "ABC" || next != 1041 || err != nil {
		t.Errorf("got %s, next is %d: %v", ids(list), next, err)
	}
	if !strings.Contains((*asked)[1], `"fromBlock":900,`) || len(*asked) != 4 {
		t.Errorf("the Portal was asked %s", *asked)
	}

	// Then the Portal stops too. The next search has only the RPC, and starts where the Portal stopped.
	rpc, _ = ask(t, "status 403")
	portal, _ = ask(t, `{"number":1040}`, inPortal("A", 800)+"\n"+block(850, noon, ""), "status 529", "status 529")
	portal.tries = 2
	list, next, err = sources{rpc: rpc, portal: portal}.search(context.Background(), s)
	if ids(list) != "A" || next != 851 || err == nil || !strings.Contains(err.Error(), "403") || !strings.Contains(err.Error(), "529") {
		t.Errorf("after a problem of both, got %s, next is %d: %v", ids(list), next, err)
	}
	s.next = next
	rpc, _ = ask(t, append(slices.Clone(history), tx("B", 900), tx("C", 950))...)
	list, next, err = sources{rpc: rpc}.search(context.Background(), s)
	if ids(list) != "BC" || next != 1001 || err != nil {
		t.Errorf("the next search got %s, next is %d: %v", ids(list), next, err)
	}

	// Without a start, nothing is done yet.
	s.next = 0
	rpc, _ = ask(t, "status 429")
	rpc.leave = true
	portal, _ = ask(t, "status 529")
	portal.tries = 1
	if list, next, err = (sources{rpc: rpc, portal: portal}).search(context.Background(), s); len(list) != 0 || next != 0 || err == nil {
		t.Errorf("with nothing at all, got %v, next is %d: %v", list, next, err)
	}
}
