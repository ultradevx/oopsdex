package guard

import (
	"maps"
	"net/netip"
	"slices"
	"testing"
)

// cache is an answer like the one of Get-DnsClientCache, with made-up names.
const cache = `[{"Entry":"www.shop.example","Data":"203.0.113.12"},
{"Entry":"www.shop.example","Data":"a1.cdn.example"},
{"Entry":"Images.Shop.Example.","Data":"203.0.113.12"},
{"Entry":"www.shop.example","Data":"203.0.113.12"},
{"Entry":"db.shop.example","Data":"2001:db8::5"},
{"Entry":"visited.example","Data":"203.0.113.99"},
{"Entry":"bad name\u001b[31m.example","Data":"203.0.113.12"},
{"Entry":"12.113.0.203.in-addr.arpa","Data":"203.0.113.12"},
{"Entry":"empty.example","Data":null}]`

func TestNames(t *testing.T) {
	records, err := parseDNSCache([]byte(cache))
	if err != nil {
		t.Fatal(err)
	}
	records = append(records, parseHosts("# mine\r\n203.0.113.7 nas nas.home # the box\n0.0.0.0 ads.example\n127.0.0.1 localhost\nbroken\n")...)
	ask := []netip.Addr{netip.MustParseAddr("203.0.113.12"), netip.MustParseAddr("2001:db8::5"),
		netip.MustParseAddr("::ffff:203.0.113.7"), netip.MustParseAddr("203.0.113.50")}
	want := map[netip.Addr][]string{
		ask[0]: {"images.shop.example", "www.shop.example"},
		ask[1]: {"db.shop.example"},
		ask[2]: {"nas", "nas.home"},
	}
	if got := namesFor(ask, records); !maps.EqualFunc(got, want, slices.Equal[[]string]) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestParseDNSCache(t *testing.T) {
	for data, want := range map[string]int{
		"": 0, "\ufeff\r\n": 0, `{"Entry":"a.example","Data":"203.0.113.1"}`: 1, "[]": 0,
	} {
		if got, err := parseDNSCache([]byte(data)); err != nil || len(got) != want {
			t.Errorf("%q: got %v, %v", data, got, err)
		}
	}
	if _, err := parseDNSCache([]byte("Get-DnsClientCache : not found")); err == nil {
		t.Error("an error message was read as a cache")
	}
}
