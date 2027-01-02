package scam

import (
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

// All of these messages are invented, and not one is from a real person. Nothing opens the addresses.
func TestMessages(t *testing.T) {
	signs := load(t)
	for want, list := range map[string][]string{
		LevelScam: {
			"Hello, this is PayPal. Your account was locked because of a strange login. You have 24 hours, or your money is lost.\n\nConfirm here: paypal.com.login-help.top/id\n\nThen send us the code that you get by SMS.",
			"USPS: Your package is on hold because of an incomplete address. Update it here: https://usps-tracking.example.top/a",
			"DHL: your parcel could not be delivered. Pay a small fee of 1.99: https://bit.ly/3example",
			"Hi Mum, this is my new number, I dropped my phone. Can you send me 300 dollars today? I will explain later.",
			"Congratulations! You have won a new iPhone. Claim your prize: http://203.0.113.9/win",
			"I hacked your computer and recorded you with your webcam. Send 900 dollars in Bitcoin to this address, or I send it to all your contacts.",
			"Your Netflix payment failed. Update your payment details: netflix-billing.example.com",
			"Security alert from Microsoft: your computer has been infected. Call now: +1 555 0100",
			"Hey, are you free? I am in a meeting. Can you buy 5 Steam cards and send me the codes?",
			"Earn $300 per day from home, no experience needed. Text me on WhatsApp.",
			"This is your bank. Somebody is stealing your money. Please transfer your money to a safe account. Don't tell anyone.",
			"Hi, I sent my code to you by mistake. Can you forward the code to me please?",
			"Your wallet must be updated. Validate your wallet and enter your seed phrase.",
			"Your Instagram page has a copyright violation and will be deleted. Appeal here: instagram-help.example.net",
			"https://paypaI.com/login",
			"https://www.paypal.com@example.net/login",
			"Look at this: https://xn--pple-43d.com/id",
			"Log in here: <a href=\"https://login.example.net/x\">https://www.paypal.com</a>",
			"Please pay here: www.paypal.com <https://pay.example.net/x>",
			"The invoice is the same, but our bank details have changed. Please pay today.",
		},
		LevelCareful: {
			"Hi dad, this is my new number. Call me.",
			"Look at these pictures: https://bit.ly/3example",
			"Your account has been suspended.",
			"My new page: https://ana.pages.dev",
		},
		LevelNone: {
			"Your parcel arrives tomorrow between 10:00 and 14:00. You don't need to do anything.",
			"Your code is 482913. Don't share this code with anyone.",
			"Your PayPal receipt: you paid 12.00 to Example Books. https://www.paypal.com/activity",
			"Your order from Amazon has been shipped. Track it: https://www.amazon.de/gp/css/order-history",
			"Hi, are we still meeting on Friday at 6? I booked a table.",
			"Mum, can you call me when you are home?",
			"The meeting is here: https://meet.google.com/abc-defg-hij",
			"I read this about Amazon today: https://www.example.com/news/amazon",
			"Happy birthday! I hope you got a gift card for the book shop.",
			"Please read the file notes.txt and the page example.org/docs before the class.",
			"Dear parents, the school is closed on Monday. Best regards, the school.",
			"We answer within 24 hours. Your ticket is 4821.",
			"Your Netflix membership: new price from May. Read more on https://help.netflix.com",
			"Call me.It is important to eat well.",
			"Your doctor's appointment is on 4 May at 9:30. Call us if you can't come.",
			"The new router is at http://192.168.1.1/ and the password is on its back.",
			"Write to ana@example.com or to the office at office@example.org.",
			"I watched the video of pineapple.com and it was funny.",
		},
	} {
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
	for text, want := range map[string]Link{
		"paypal.com.login-help.top/id":              {"paypal.com.", "login-help.top", "/id", true, "PayPal", false},
		"https://www.amazon.co.uk/x":                {"www.", "amazon.co.uk", "/x", false, "", false},
		"https://amazon.co.uk.example.com/":         {"amazon.co.uk.", "example.com", "/", true, "Amazon", false},
		"https://www.paypal.com@example.net/a":      {"www.paypal.com@", "example.net", "/a", true, "", false},
		"https://paypal-login.pages.dev":            {"", "paypal-login.pages.dev", "", true, "PayPal", false},
		"https://xn--pple-43d.com/id":               {"", "аpple.com", "/id", true, "Apple", false},
		"Write to help@paypal-help.example.com":     {"help@paypal-help.", "example.com", "", true, "PayPal", true},
		"https://rnicrosoft.com":                    {"", "rnicrosoft.com", "", true, "Microsoft", false},
		"https://netfllx.com":                       {"", "netfllx.com", "", true, "Netflix", false},
		"https://arnazon.com":                       {"", "arnazon.com", "", true, "Amazon", false},
		"https://g00gle.com":                        {"", "g00gle.com", "", true, "Google", false},
		"https://3405803800/a":                      {"", "3405803800", "/a", true, "", false},
		"https://finance.example.com/apply/discard": {"finance.", "example.com", "/apply/discard", false, "", false},
	} {
		r := Look(text, signs)
		if len(r.Links) != 1 || r.Links[0] != want {
			t.Errorf("%s: got %+v, want %+v", text, r.Links, want)
		}
	}
	for _, site := range []string{"paypal.com", "amazon.de", "google.com.tr", "dhl.de", "t.me", "wa.me", "microsoftonline.com", "ebay.co.uk"} {
		if r := Look("https://login."+site+"/a", signs); r.Level != LevelNone {
			t.Errorf("%s is the real one: %+v", site, r.Signs)
		}
	}
	for _, site := range []string{"amazon.top", "google.tk", "paypal.support", "appleid.top", "discord-nitro.gift", "steamcommunlty.com"} {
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
	for text, want := range map[string]bool{
		"سڵاو، ئەمە ژمارەی نوێی منە":                                        true,
		"تم إيقاف حسابك، اضغط هنا":                                          true,
		"Merhaba, kargonuz teslim edilemedi, lütfen adresinizi güncelleyin": true,
		"Hello, can you call me when you have time?":                        false,
		"https://example.com":                                               false,
	} {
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
