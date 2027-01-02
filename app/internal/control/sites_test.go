package control

import (
	"strings"
	"testing"
	"testing/synctest"
)

func TestReadSite(t *testing.T) {
	for text, want := range map[string]string{
		"youtube.com": "youtube.com", " YouTube.com. ": "youtube.com", "www.youtube.com": "youtube.com", "m.youtube.com": "m.youtube.com",
		"https://www.youtube.com/watch?v=1#t": "youtube.com", "http://example.co.uk:8080/a": "example.co.uk", "youtube.com?x": "youtube.com",
		"https://paypal.com@evil.top/login": "evil.top", "xn--mnchen-3ya.de": "xn--mnchen-3ya.de",
	} {
		if got, ok := ReadSite(text); !ok || got != want {
			t.Errorf("%q is %q, %v", text, got, ok)
		}
	}
	for _, text := range []string{"", "youtube", "localhost", "com", ".com", "a..com", "-a.com", "a-.com", "1.2.3.4", "[::1]", "::1", "münchen.de", "a_b.com", "a.1", "*.youtube.com", "www.com", "a b.com", "a.com\n1.1.1.1 b.com", "a.com#x y\x00", strings.Repeat("a", 64) + ".com"} {
		if got, ok := ReadSite(text); ok && text != "a.com#x y\x00" {
			t.Errorf("%q is %q", text, got)
		}
	}
}

// TestHostsStays has the lines of others. They must come back byte by byte.
func TestHostsStays(t *testing.T) {
	for _, hosts := range []string{
		"", "# a comment\r\n127.0.0.1 localhost\r\n", "127.0.0.1 my.test\n\n\t::1  other # Oopsdex blocks nothing here\n",
		"0.0.0.0 ads.example.com\r\n1.2.3.4 youtube.com # mine\r\n", "\ufeff10.0.0.1 nas.lan\r\n",
	} {
		one := withSite(hosts, "youtube.com", true)
		two := withSite(one, "example.com", true)
		if !strings.HasPrefix(two, hosts) {
			t.Errorf("something before our lines is different: %q", two)
		}
		if sites, whole := blockedSites(two); len(sites) != 2 || !whole["youtube.com"] || !whole["example.com"] {
			t.Errorf("%v %v", sites, whole)
		}
		if again := withSite(two, "example.com", true); again != two {
			t.Errorf("a second time changes something: %q", again)
		}
		if back := withSite(withSite(two, "youtube.com", false), "example.com", false); back != hosts {
			t.Errorf("%q came back as %q", hosts, back)
		}
	}
	if got := withSite("127.0.0.1 a", "example.com", true); !strings.HasPrefix(got, "127.0.0.1 a\r\n0.0.0.0 example.com ") {
		t.Errorf("the last line had no end: %q", got)
	}
}

func TestNames(t *testing.T) {
	for site := range more {
		for _, name := range namesOf(site) {
			if !validSite(strings.TrimPrefix(name, "www.")) {
				t.Errorf("%s has the name %q", site, name)
			}
		}
		if protectedSite(site) {
			t.Errorf("nobody can block %s", site)
		}
	}
	for site, want := range map[string]bool{"update.microsoft.com": true, "a.windowsupdate.com": true, "login.live.com": true, "github.com": true, "microsoft.com": false, "notgithub.com": false, "example.com": false} {
		if protectedSite(site) != want {
			t.Errorf("%s: not %v", site, want)
		}
	}
}

func TestWebsites(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		computer := newPretend()
		computer.hosts = "127.0.0.1 my.test\r\n"
		before := computer.hosts
		r := newRoom(t, computer)
		sites := func() []SiteView {
			v, err := r.Firewall()
			if err != nil {
				t.Fatal(err)
			}
			return v.Sites
		}
		ok(t, r.BlockSites("https://www.youtube.com/watch?v=1, youtube.com\nexample.com"))
		if s := sites(); len(s) != 2 || s[0].Site != "example.com" || s[1].Site != "youtube.com" || s[1].Mark != "ok" || r.questions != 1 {
			t.Fatalf("%+v, and %d questions", s, r.questions)
		}
		for _, line := range []string{"0.0.0.0 youtu.be # Oopsdex blocks youtube.com\r\n", ":: m.example.com # Oopsdex blocks example.com\r\n"} {
			if !strings.Contains(computer.hosts, line) {
				t.Errorf("without %q", line)
			}
		}

		// Another program takes a line away.
		computer.hosts = strings.Replace(computer.hosts, "0.0.0.0 youtu.be # Oopsdex blocks youtube.com\r\n", "", 1)
		if s := sites(); !s[1].Again || s[1].Mark != "bad" {
			t.Errorf("%+v", s[1])
		}
		ok(t, r.BlockSites("youtube.com"))
		if s := sites(); s[1].Again {
			t.Errorf("%+v", s[1])
		}
		ok(t, r.AllowSite("youtube.com"))
		ok(t, r.AllowSite("example.com"))
		if computer.hosts != before || len(sites()) != 0 || len(r.problems) > 0 {
			t.Errorf("%q %v", computer.hosts, r.problems)
		}

		// What isn't possible never gets to the question of Windows.
		asked := r.questions
		for _, text := range []string{"", " , ", "youtube", "example.com update.microsoft.com", "oopsdex.com", strings.Repeat("a", 500)} {
			if err := r.BlockSites(text); err == nil {
				t.Errorf("it takes %q", text)
			}
		}
		computer.facts.Company = "this computer belongs to a school"
		if r.BlockSites("youtube.com") == nil {
			t.Error("it changes the computer of a school")
		}
		if v, _ := r.Firewall(); v.NoSites == "" {
			t.Error("the page doesn't say why")
		}
		if computer.facts.Company = ""; r.questions != asked || computer.hosts != before {
			t.Error("something happened")
		}

		// A protection of the computer puts the old file back at once.
		computer.ignores = true
		r.BlockSites("youtube.com")
		synctest.Wait()
		if len(r.problems) != 1 || !strings.Contains(r.problems[0], "still like before") {
			t.Errorf("%v", r.problems)
		}
		computer.fails = "Hosts"
		if v, err := r.Firewall(); err != nil || v.NoSites == "" || v.Sites == nil {
			t.Errorf("without the file, there is no page: %+v %v", v, err)
		}
	})
}

// TestSilentFirewall checks that an error of the firewall is no reason to lose the websites: they don't need it.
func TestSilentFirewall(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		computer := newPretend()
		r := newRoom(t, computer)
		computer.silent = 1
		if v, err := r.Firewall(); err != nil || v.Silent || len(v.Networks) != 3 {
			t.Errorf("it doesn't ask again: %+v %v", v, err)
		}
		computer.silent = 1000
		ok(t, r.BlockSites("youtube.com"))
		v, err := r.Firewall()
		if err != nil || !v.Silent || v.NoSites != "" || len(v.Sites) != 1 || v.Locked == "" || !strings.Contains(v.Title, "doesn't answer") {
			t.Errorf("got %+v %v", v, err)
		}
		ok(t, r.AllowSite("youtube.com"))
	})
}
