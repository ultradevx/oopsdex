package gifts

import (
	"bytes"
	"cmp"
	"encoding/json"
	"maps"
	"os"
	"slices"
	"testing"
	"time"
)

// Our bot reads the same sources in JavaScript (bot/payments.js). So the tests of this package write
// down what each source said and what we found in it, and bot/bot.test.js must find the same.
type kept struct {
	Name    string   `json:"name"`
	Kind    string   `json:"kind"`
	Network string   `json:"network"`
	Address string   `json:"address"`
	Coins   []string `json:"coins"`
	Next    int64    `json:"next"` // where the search started
	Answers []string `json:"answers"`
	Gifts   []Gift   `json:"gifts"`
	After   int64    `json:"after"` // where the next one starts
	Problem bool     `json:"problem"`
}

var answersKept []kept

func keep(name, kind string, s search, answers []string, list []Gift, next int64, err error) {
	answersKept = append(answersKept, kept{name, kind, s.Network, s.Address, s.Coins, s.next, answers, append([]Gift{}, list...), next, err != nil})
}

func TestAnswersForBot(t *testing.T) {
	answersKept = nil
	TestEthereum(t)
	TestSolana(t)
	TestBitcoin(t)
	TestTron(t)
	TestPortal(t)
	TestRPC(t)
	TestRPCRecorded(t)
	// Some of these tests go through a map, which has no order.
	slices.SortFunc(answersKept, func(a, b kept) int {
		return cmp.Or(cmp.Compare(a.Kind, b.Kind), cmp.Compare(a.Name, b.Name), slices.Compare(a.Answers, b.Answers))
	})
	data, err := json.Marshal(struct {
		Since time.Time `json:"since"`
		Now   time.Time `json:"now"`
		Own   []string  `json:"own"`
		Cases []kept    `json:"cases"`
	}{since, now, slices.Sorted(maps.Keys(searchFor("tron", ourTron).own)), answersKept})
	if err != nil {
		t.Fatal(err)
	}
	data = append(bytes.ReplaceAll(data, []byte(`{"name":`), []byte("\n"+`{"name":`)), '\n')
	const file = "testdata/answers.json"
	if os.Getenv("OOPSDEX_WRITE") != "" {
		if err := os.WriteFile(file, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if old, err := os.ReadFile(file); err != nil || !bytes.Equal(bytes.ReplaceAll(old, []byte("\r\n"), []byte("\n")), data) {
		t.Error("testdata/answers.json is old, and the tests of our bot need it. Run: OOPSDEX_WRITE=1 go test ./internal/gifts")
	}
}
