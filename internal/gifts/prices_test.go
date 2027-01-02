package gifts

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"
)

func TestValue(t *testing.T) {
	var asked []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = append(asked, r.URL.String())
		switch r.URL.Path {
		case "/SOL-USD/spot":
			_, _ = w.Write([]byte(`{"data":{"amount":"64.5","base":"SOL","currency":"USD"}}`))
		case "/BTC-USD/spot":
			_, _ = w.Write([]byte(`{"data":{"amount":"-1"}}`))
		default:
			http.Error(w, "no", http.StatusNotFound)
		}
	}))
	defer server.Close()
	day := time.Date(2027, 1, 1, 0, 34, 0, 0, time.UTC)
	g := &Gifts{List: []Gift{
		{Coin: "sol", Amount: "0.038766", Time: day},
		{Coin: "sol", Amount: "1", Time: day.Add(time.Hour)},
		{Coin: "usdt", Amount: "2.493594", Time: day},
		{Coin: "eth", Amount: "0.002", Time: day, Dollars: 7}, // it has a value already
		{Coin: "btc", Amount: "0.001", Time: day},
		{Coin: "eth", Amount: "0.1", Time: day},
	}}
	if err := g.value(&reader{address: server.URL + "/", again: time.Millisecond, most: 5 * time.Second, tries: 1}); err == nil {
		t.Error("nobody hears that two prices are missing")
	}
	var got []float64
	for _, one := range g.List {
		got = append(got, one.Dollars)
	}
	if want := []float64{2.5, 64.5, 0, 7, 0, 0}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if want := []string{"/SOL-USD/spot?date=2027-01-01", "/BTC-USD/spot?date=2027-01-01", "/ETH-USD/spot?date=2027-01-01"}; !slices.Equal(asked, want) {
		t.Errorf("asked %q, want %q", asked, want)
	}
}
