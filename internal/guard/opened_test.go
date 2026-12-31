package guard

import (
	"os"
	"testing"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

func TestOpenedGuide(t *testing.T) {
	book := os.DirFS("../..")
	guides, err := handbook.LoadGuides(book)
	if err != nil {
		t.Fatal(err)
	}
	families, err := handbook.LoadFamilies(book)
	if err != nil {
		t.Fatal(err)
	}
	found := func(names ...string) Program {
		p := Program{Scan: Scan{By: defenderName, Looked: true, Found: true}}
		for _, name := range names {
			p.Scan.Threats = append(p.Scan.Threats, Threat{Name: name})
		}
		return p
	}
	for _, c := range []struct {
		name string
		p    Program
		want string
	}{
		{"a known family", found("Trojan:Win32/LummaStealer.CCJB!MTB"), "guides/opened/stealer"},
		{"only the kind", found("Ransom:Win32/Zzunknown.A"), "guides/opened/ransomware"},
		{"the most urgent one", found("Trojan:Win32/CoinMiner.A", "Ransom:Win32/Zzunknown.A"), "guides/opened/ransomware"},
		{"nobody knows the kind", found("Trojan:Win32/Wacatac.B!ml"), "guides/opened/other"},
		{"no name at all", found(), "guides/opened/other"},
		{"only a warning", Program{Warnings: []Warning{{ID: "double-name"}}}, ""},
		{"nothing found", Program{Scan: Scan{Looked: true}}, ""},
	} {
		got := ""
		if g := c.p.OpenedGuide(families, guides); g != nil {
			got = g.ID
		}
		if got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}
