package guard

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

func TestAntivirusGuide(t *testing.T) {
	guides, err := handbook.LoadGuides(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	for systems, want := range map[string]string{
		"windows": "guides/windows/antivirus", "macos": "guides/macos/scanner", "ubuntu debian linux": "guides/debian/antivirus", "arch linux": "guides/linux/antivirus", "": "",
	} {
		got := ""
		if g := antivirusGuide(guides, strings.Fields(systems)); g != nil {
			got = g.ID
		}
		if got != want {
			t.Errorf("%s: got %q, want %q", systems, got, want)
		}
	}
	check := Check{ID: "antivirus", Guide: handbook.FindGuide(guides, "guides/macos/antivirus")}
	if g := check.ScannerGuide(guides); g == nil || g.ID != "guides/macos/scanner" {
		t.Errorf("macOS can't be asked about a file, so it needs one more guide: %+v", g)
	}
	check.Guide = handbook.FindGuide(guides, "guides/windows/antivirus")
	if g := check.ScannerGuide(guides); g != nil {
		t.Errorf("one guide is enough on Windows: %+v", g)
	}
}

// Without an antivirus program, somebody needs the steps to get one. If it only left something out, these don't help.
func TestNoAntivirus(t *testing.T) {
	guides := []handbook.Guide{}
	for _, name := range []string{"windows", "macos", "linux"} {
		guides = append(guides, handbook.Guide{ID: "guides/" + name + "/antivirus"})
	}
	here := AntivirusGuide(guides)
	if here == nil {
		t.Skip("the handbook has nothing for this system")
	}
	none := Scan{Problem: "There is none.", NoAntivirus: true}
	for _, c := range []struct {
		name string
		scan func(file string) Scan
		want bool
	}{
		{"none", func(string) Scan { return none }, true},
		{"it found nothing", testAnswer, false},
		{"it is too slow", func(string) Scan { return Scan{By: "Test", Problem: "Too slow."} }, false},
		{"it only left one out", func(file string) Scan {
			if strings.HasSuffix(file, "a.exe") {
				return none
			}
			return testAnswer(file)
		}, false},
	} {
		s, o := scanExample(t)
		s.many = func(_ context.Context, q questions) {
			for _, it := range q.items {
				q.answer(it, c.scan(it.file))
			}
		}
		r, err := s.place(context.Background(), folderExample(t, map[string]string{"a.exe": "MZ", "b.exe": "MZ"}), o)
		if err != nil {
			t.Fatal(err)
		}
		if g := r.AntivirusGuide(guides); r.NoAntivirus != c.want || (g == here) != c.want {
			t.Errorf("%s: %v %+v", c.name, r.NoAntivirus, g)
		}
		if g := (Program{Scan: c.scan("b.exe")}).AntivirusGuide(guides); (g == here) != c.want {
			t.Errorf("%s, one file: %+v", c.name, g)
		}
	}
}
