package redact

import "testing"

func TestCardsAndIBANs(t *testing.T) {
	_, checks := load(t)
	for _, tt := range []struct{ in, want string }{
		// test card numbers that Stripe publishes
		{"card 4242424242424242 declined", "card [card] declined"},
		{"card 4111 1111 1111 1111 declined", "card [card] declined"},
		{"card 5555-5555-5555-4444", "card [card]"},
		{"amex 3782 822463 10005.", "amex [card]."},
		{`{"number":"6011111111111117","exp":"12/30"}`, `{"number":"[card]","exp":"12/30"}`},
		{"diners=36227206271667 jcb=3566002020360505", "diners=[card] jcb=[card]"},
		{"mastercard 2223003122003222", "mastercard [card]"},
		{"card 4242 4242 4242 4242 12/30 123", "card [card] 12/30 123"},
		{"card 4242-4242-4242-4242-123", "card 4242-4242-4242-4242-123"},
		// published example IBANs
		{"pay to DE89370400440532013000 now", "pay to [iban] now"},
		{"IBAN: GB82 WEST 1234 5698 7654 32", "IBAN: [iban]"},
		{"NL91-ABNA-0417-1643-00", "[iban]"},
		{"BE68 5390 0754 7034 PLEASE", "[iban] PLEASE"},
		{`"iban":"FR1420041010050500013M02606"`, `"iban":"[iban]"`},
		// long numbers that must stay
		{"order 4242424242424241 failed", "order 4242424242424241 failed"},
		{"at 1700000000006 ms", "at 1700000000006 ms"},
		{"phone +49 30 1234567890", "phone +49 30 1234567890"},
		{"id req_4242424242424242", "id req_4242424242424242"},
		{"took 0.4242424242424242 s", "took 0.4242424242424242 s"},
		{"trace 4242424242424242-9f3a", "trace 4242424242424242-9f3a"},
		{"mixed 4242 4242-4242 4242", "mixed 4242 4242-4242 4242"},
		{"== 20261223142922 CreateUsers: migrating ==", "== 20261223142922 CreateUsers: migrating =="},
		{"zeros 0000000000000000", "zeros 0000000000000000"},
		{"DE89370400440532013001", "DE89370400440532013001"},
		{"XX89370400440532013000", "XX89370400440532013000"},
		{"DE89  3704 0044 0532 0130 00", "DE89  3704 0044 0532 0130 00"},
		{"REFDE89370400440532013000X", "REFDE89370400440532013000X"},
	} {
		if got := New(checks).Line(tt.in); got != tt.want {
			t.Errorf("Line(%q)\n got %q\nwant %q", tt.in, got, tt.want)
		}
	}
	// A secret stays hidden as a whole when it only starts like a card number or an IBAN.
	for _, name := range []string{"access_token=", "password=", "password: ", "api_key="} {
		for _, start := range []string{"4242424242424242", "DE89370400440532013000"} {
			for _, rest := range []string{"|9f8e7d6c5b4a", "!abc"} {
				if got, want := New(checks).Line(name+start+rest+" ok"), name+"[hidden] ok"; got != want {
					t.Errorf("Line(%q) = %q, want %q", name+start+rest+" ok", got, want)
				}
			}
		}
	}
	r := New(checks)
	r.Line("4242424242424242 and 4111111111111111 to DE89370400440532013000")
	if want := "Hid 2 card numbers and 1 IBAN. Read it before you share it: Oopsdex can miss secrets that it doesn't know."; r.Summary() != want {
		t.Errorf("Summary() = %q, want %q", r.Summary(), want)
	}
}
