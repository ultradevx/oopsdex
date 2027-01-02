package scams

import (
	"strings"
	"testing"

	files "github.com/ultradevx/oopsdex/handbook"
	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/scam"
)

func TestLook(t *testing.T) {
	signs, err := handbook.LoadScams(files.Files)
	if err != nil || len(signs) == 0 {
		t.Fatal("the app has no signs of a scam", err)
	}
	v, err := Look("  This is PayPal. Confirm here: paypal.com.login-help.top/id ", signs)
	if err != nil || v.Level != scam.LevelScam || len(v.Signs) == 0 || len(v.Links) != 1 || v.Links[0].Site != "login-help.top" || v.Links[0].Not != "PayPal" {
		t.Errorf("got %+v, %v", v, err)
	}
	used := 0
	for _, p := range v.Text {
		for _, n := range p.Signs {
			if n < 1 || n > len(v.Signs) {
				t.Errorf("%q has the sign %d of %d", p.Text, n, len(v.Signs))
			}
			used++
		}
	}
	if used == 0 {
		t.Error("no part of the message has a number")
	}
	for _, text := range []string{" \n", strings.Repeat("a", scam.Most+1)} {
		if _, err := Look(text, signs); err == nil {
			t.Errorf("%d letters are no message", len(text))
		}
	}
}
