package handbook

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"
)

// threatNames reads testdata/threats.json. bot/bot.test.js reads it too, because bot/malware.js has to find the same. "" means
// that the name can mean too many things.
func threatNames(t *testing.T) (all struct {
	One     map[string]map[string]string // in groups, like "ClamAV"
	Several map[string]string            // for FamiliesFor
}) {
	t.Helper()
	data, err := os.ReadFile("testdata/threats.json")
	if err == nil {
		err = json.Unmarshal(data, &all)
	}
	if err != nil || len(all.One) < 5 || len(all.Several) == 0 {
		t.Fatal(err, "or there are no names")
	}
	return all
}

func TestFamilyFor(t *testing.T) {
	families, err := LoadFamilies(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	for group, list := range threatNames(t).One {
		for threat, want := range list {
			got := ""
			if f := FamilyFor(families, threat); f != nil {
				got = f.Title
			}
			if got != want {
				t.Errorf("%s: %s: got %q, want %q", group, threat, got, want)
			}
		}
	}
}

func TestFamiliesFor(t *testing.T) {
	families, err := LoadFamilies(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	for threat, want := range threatNames(t).Several {
		var got []string
		for _, f := range FamiliesFor(families, threat) {
			got = append(got, f.Title)
		}
		if strings.Join(got, ", ") != want {
			t.Errorf("%s: got %q, want %q", threat, got, want)
		}
	}
}

// TestFamilyForNeverAnother tries the names of all families in the shape of Microsoft: each one finds
// its own family or none.
func TestFamilyForNeverAnother(t *testing.T) {
	families, err := LoadFamilies(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	found := 0
	for i := range families {
		f := &families[i]
		system := map[string]string{"Windows": "Win32", "macOS": "MacOS", "Linux": "Linux", "Android": "AndroidOS", "iOS": "iOS"}[f.Systems[0]]
		if system == "" {
			system = "Win32"
		}
		for _, name := range f.names() {
			got := FamilyFor(families, "Trojan:"+system+"/"+strings.ReplaceAll(name, " ", "")+".A!MTB")
			if got == nil {
				continue
			}
			found++
			if got != f && !slices.ContainsFunc(got.names(), func(n string) bool { return shortName(n) == shortName(name) }) {
				t.Errorf("%s of %s gives %s", name, f.Title, got.Title)
			}
		}
	}
	if found < 800 {
		t.Errorf("only %d names find their family", found)
	}
}

// TestNamesAreNoFamily checks that nobody reads "this is Wacatac" about a file: the name says nothing about it.
func TestNamesAreNoFamily(t *testing.T) {
	families, err := LoadFamilies(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	names, err := LoadNames(os.DirFS("../.."))
	if err != nil || len(names) == 0 {
		t.Fatal(err, "or there are no names")
	}
	for _, n := range names {
		for _, threat := range n.Defender {
			if f := FamilyFor(families, threat); f != nil {
				t.Errorf("%s is the family %s", threat, f.Title)
			}
		}
	}
	for _, f := range families {
		for _, threat := range f.Defender {
			if got := FamilyFor(families, threat); got == nil || got.ID != f.ID {
				t.Errorf("%s isn't found as %s", threat, f.Title)
			}
		}
	}
}
