package guard

import (
	"slices"
	"testing"
)

func TestJudgeHosts(t *testing.T) {
	const normal = "# Copyright\r\n127.0.0.1 localhost\r\n::1 localhost ip6-localhost\r\n" +
		"0.0.0.0 ads.example tracker.example\r\n127.0.0.1 telemetry.microsoft.com\r\n" +
		"192.168.1.10 nas.example.com\r\n10.0.0.2 db.internal shop\r\n203.0.113.9 printer.local myhost\r\n" +
		"100.64.0.5 vpn.example.com\r\nfe80::1 router.example.com\r\n172.17.0.1 host.docker.internal # Docker\r\nbroken\r\n"
	if found := judgeHosts("hosts", normal); len(found) != 0 {
		for _, f := range found {
			t.Error("a normal line is warned about:", f.Setting.Text)
		}
	}
	found := judgeHosts("hosts", "\ufeff0.0.0.0 Definitionupdates.Microsoft.com\n\n203.0.113.24\twww.example.com example.com # moved\n")
	var got []string
	for _, f := range found {
		got = append(got, f.Name()+" "+f.Setting.Text)
		if f.Why == "" || f.Do == "" {
			t.Error("no explanation")
		}
	}
	want := []string{"definitionupdates.microsoft.com 0.0.0.0 Definitionupdates.Microsoft.com",
		"www.example.com 203.0.113.24 www.example.com example.com"}
	if !slices.Equal(got, want) || found[0].Setting.Line != 1 || found[1].Setting.Line != 3 {
		t.Errorf("got %q", got)
	}
	// --trust holds until the line changes.
	again := judgeHosts("hosts", "203.0.113.24 www.example.com example.com\n")
	changed := judgeHosts("hosts", "203.0.113.25 www.example.com example.com\n")
	if again[0].key() != found[1].key() || changed[0].key() == found[1].key() {
		t.Error("the key doesn't follow the line")
	}
}

// The registry can say that the file is on another computer, and Windows would connect to it.
func TestHostsOnAnotherComputer(t *testing.T) {
	const file = `\\203.0.113.24\share\hosts`
	if found, unread := hostsFindings(file); len(found) != 0 || !slices.Equal(unread, []string{file}) {
		t.Errorf("got %v, unread %q", found, unread)
	}
}
