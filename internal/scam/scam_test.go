package scam

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

func load(t testing.TB) []handbook.Scam {
	t.Helper()
	signs, err := handbook.LoadScams(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	return signs
}

// tests reads testdata/messages.json. bot/bot.test.js reads it too, because bot/scam.js has to find the same.
func tests(t testing.TB) (all struct {
	Messages map[string][]string
	Exam     struct{ Scams, Fine []string }
	Links    map[string]Link
	Real     []string
	Fake     []string
	Foreign  map[string]bool
	Slow     []string
}) {
	t.Helper()
	data, err := os.ReadFile("testdata/messages.json")
	if err == nil {
		err = json.Unmarshal(data, &all)
	}
	if err != nil || len(all.Messages) != 3 {
		t.Fatal(err, "or there are no messages")
	}
	return all
}

// All of these messages are invented, and not one is from a real person. Nothing opens the addresses.
func TestMessages(t *testing.T) {
	signs := load(t)
	for want, list := range tests(t).Messages {
		for _, text := range list {
			if r := Look(text, signs); r.Level != want {
				t.Errorf("want %s, got %s: %s\n  %+v\n  %+v", want, r.Level, text, r.Signs, r.Links)
			}
		}
	}
}

// TestHandbook checks that the messages in the handbook without one sign have no other strong one either.
func TestHandbook(t *testing.T) {
	signs := load(t)
	for _, s := range signs {
		for _, text := range s.Fine {
			if r := Look(text, signs); r.Level == LevelScam {
				t.Errorf("%s: %s is a scam for %v", s.ID, text, r.Signs)
			}
		}
	}
}

func TestLinks(t *testing.T) {
	signs := load(t)
	all := tests(t)
	for text, want := range all.Links {
		r := Look(text, signs)
		if len(r.Links) != 1 || r.Links[0] != want {
			t.Errorf("%s: got %+v, want %+v", text, r.Links, want)
		}
	}
	for _, site := range all.Real {
		if r := Look("https://login."+site+"/a", signs); r.Level != LevelNone {
			t.Errorf("%s is the real one: %+v", site, r.Signs)
		}
	}
	for _, site := range all.Fake {
		if r := Look("https://"+site+"/a", signs); r.Level != LevelScam {
			t.Errorf("%s isn't the real one: %+v", site, r)
		}
	}
}

// TestParts checks that the parts are the whole message, and that each sign is somewhere.
func TestParts(t *testing.T) {
	signs := load(t)
	text := "Hello, this is PayPal. Act now: paypal.com.login-help.top/id\u200b, and send us the code that you get."
	r := Look(text, signs)
	var all strings.Builder
	used := map[int]bool{}
	for _, p := range r.Text {
		all.WriteString(p.Text)
		for _, n := range p.Signs {
			used[n] = true
		}
	}
	if all.String() != strings.ReplaceAll(text, "\u200b", "") || len(used) != len(r.Signs) || len(r.Signs) < 3 {
		t.Errorf("got %q with %v of %d signs", all.String(), used, len(r.Signs))
	}
	if !strings.HasPrefix(r.Check, "Open PayPal yourself") {
		t.Errorf("the advice is %q", r.Check)
	}
}

func TestForeign(t *testing.T) {
	signs := load(t)
	for text, want := range tests(t).Foreign {
		if got := Look(text, signs).Foreign; got != want {
			t.Errorf("%s: %v", text, got)
		}
	}
	// Its links count in every language.
	if r := Look("حسابك موقوف: https://paypal-login.example.com", signs); r.Level != LevelScam || !r.Foreign {
		t.Errorf("got %+v", r)
	}
}

func FuzzLook(f *testing.F) {
	signs := load(f)
	for _, s := range []string{"https://a@b.top:80/x?y", "xn--pple-43d.com/", "[a.com](https://b.top)", "\u200bhttps://", "a@b.cc", "https://[::1]:80/", "https://%41.com"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, text string) {
		r := Look(text, signs)
		for _, p := range r.Text {
			for _, n := range p.Signs {
				_ = r.Signs[n]
			}
		}
	})
}
