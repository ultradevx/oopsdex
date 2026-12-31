package guard

import (
	"os"
	"strings"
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

func TestReportOpened(t *testing.T) {
	book := os.DirFS("../..")
	guides, err := handbook.LoadGuides(book)
	if err != nil {
		t.Fatal(err)
	}
	found := func(part PartID, name string) Found {
		p := Program{Scan: Scan{By: defenderName, Looked: true, Found: name != ""}, Warnings: []Warning{{Title: "Strange"}}}
		if name != "" {
			p.Scan.Threats = []Threat{{Name: name}}
		}
		p.Name = string(part)
		return Found{Parts: []PartID{part}, Program: &p}
	}
	start := Start{Name: "Update"}
	for _, c := range []struct {
		name string
		list []Found
		want string
	}{
		{"nothing", nil, ""},
		{"only warnings", []Found{found(PartRunning, ""), {Parts: []PartID{PartStarts}, Starts: []Start{start}, Reasons: []Finding{{Start: &start}}}}, ""},
		{"each guide once", []Found{found(PartDownloads, "Ransom:Win32/Zzunknown.A"), found(PartDesktop, "Ransom:Win32/Zzunknown.B")}, "ransomware (downloads+desktop)"},
		{"the most urgent one first", []Found{found(PartDownloads, "Trojan:Win32/Wacatac.B!ml"), found(PartDownloads, "Trojan:Win32/CoinMiner.A"), found(PartDownloads, "Ransom:Win32/Zzunknown.A")}, "ransomware (downloads) miner (downloads) other (downloads)"},
		{"what runs comes before that", []Found{found(PartDownloads, "Ransom:Win32/Zzunknown.A"), found(PartRunning, "Trojan:Win32/CoinMiner.A"), found(PartStarts, "Worm:Win32/Zzunknown.A")}, "worm! (starts) miner! (running) ransomware (downloads)"},
		{"a miner that runs, and another one", []Found{found(PartDownloads, "Trojan:Win32/CoinMiner.A"), found(PartRunning, "Trojan:Win32/CoinMiner.A")}, "miner! (running) miner (downloads)"},
	} {
		var got []string
		for _, o := range (Report{Findings: c.list}).Opened(nil, guides) {
			name := o.Guide.About()
			if o.Ran {
				name += "!"
			}
			got = append(got, name+" ("+strings.Join(o.Names, "+")+")")
		}
		if strings.Join(got, " ") != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}

	kept := Kept{Result: Malware, Threats: []string{"Trojan:Win32/Wacatac.B!ml", "Ransom:Win32/Zzunknown.A"}}
	if g := kept.OpenedGuide(nil, guides); g == nil || g.About() != "ransomware" {
		t.Errorf("in the quarantine: %+v", g)
	}
	kept.Result = Look
	if g := kept.OpenedGuide(nil, guides); g != nil {
		t.Errorf("nobody knows that it is malware: %+v", g)
	}
}
