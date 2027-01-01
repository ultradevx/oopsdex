package guard

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestFirefoxExtensions(t *testing.T) {
	home := t.TempDir()
	put := func(name, text string) {
		file := filepath.Join(home, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	addon := func(id, more string) string {
		return `{"id":"` + id + `","version":"1.0","type":"extension","location":"app-profile","path":"/p/` + id + `.xpi","defaultLocale":{"name":"Name of ` + id + `"},"userPermissions":null,"installTelemetryInfo":null,"sourceURI":null,"signedState":2` + more + `}`
	}
	const store = `,"sourceURI":"https://addons.mozilla.org/firefox/downloads/file/1/a.xpi"`
	list := []string{
		addon("store", store+`,"installTelemetryInfo":{"source":"amo","method":"amWebAPI"},"userPermissions":{"origins":["<all_urls>"]}`),
		addon("file", `,"sourceURI":"file:///home/sara/a.xpi","userPermissions":{"permissions":["tabs"],"origins":["*://*/*"]}`),
		addon("policy", store+`,"installTelemetryInfo":{"source":"enterprise-policy"}`),
		addon("program", store+`,"foreignInstall":true`),
		addon("nearly", `,"sourceURI":"https://addons.mozilla.org.example.com/a.xpi"`),
		addon("plain", `,"sourceURI":"http://addons.mozilla.org/a.xpi"`),
		addon("nobody", ``),
		addon("builtin", `,"location":"app-builtin-addons"`), addon("mozilla", `,"signedState":4`), addon("theme", `,"type":"theme"`),
		`{"id":"unsigned","type":"extension","location":"app-profile"}`,
	}
	put(".mozilla/firefox/abc.default-release/extensions.json", `{"schemaVersion":37,"addons":[`+strings.Join(list, ",")+`]}`)
	put(".mozilla/firefox/profiles.ini", "[Profile0]")
	put(".mozilla/firefox/Crash Reports/x", "")
	for _, private := range []string{"cookies.sqlite", "logins.json", "key4.db", "places.sqlite", "prefs.js", "signedInUser.json"} {
		put(".mozilla/firefox/abc.default-release/"+private, "secret")
	}
	put("snap/firefox/common/.mozilla/firefox/x.default/extensions.json", `{"addons":[{"id":5},`+addon("other", "")+`]}`)
	put(".config/mozilla/firefox/y.default/extensions.json", `{"addons": sara@shop.example`)
	put(".var/app/org.mozilla.firefox/.mozilla/firefox/z.default/extensions.json", `{}`)

	var opened []string
	real := readBrowserFile
	defer func() { readBrowserFile = real }()
	readBrowserFile = func(name string) ([]byte, error) {
		opened = append(opened, filepath.Base(name))
		return real(name)
	}
	found, unread := BrowserExtensions(home, "linux")
	var got []string
	for _, e := range found {
		got = append(got, fmt.Sprint(e.Browser, " ", e.Profile, " ", e.Name, " ", e.How, " ", e.AllWebsites))
	}
	want := []string{
		"Firefox abc.default-release Name of file not_from_store true", "Firefox abc.default-release Name of policy policy false", "Firefox abc.default-release Name of program not_from_store false",
		"Firefox abc.default-release Name of nearly not_from_store false", "Firefox abc.default-release Name of plain not_from_store false", "Firefox abc.default-release Name of nobody not_from_store false",
		"Firefox abc.default-release unsigned not_from_store false", "Firefox x.default Name of other not_from_store false",
	}
	if !slices.Equal(got, want) {
		t.Errorf("got\n%s", strings.Join(got, "\n"))
	}
	if len(unread) != 3 {
		t.Errorf("unread: %q", unread)
	}
	if slices.ContainsFunc(opened, func(name string) bool { return name != firefoxFile }) {
		t.Errorf("it opened %q", opened)
	}
	if out, _ := json.Marshal([]any{found, unread}); strings.Contains(string(out), "sara@") {
		t.Errorf("private things are in the result: %s", out)
	}
}

func TestFirefoxFolders(t *testing.T) {
	for folder, system := range map[string]string{"AppData/Roaming/Mozilla/Firefox/Profiles": "windows", "AppData/Local/Packages/Mozilla.Firefox_n80bbvh6b1yt2/LocalCache/Roaming/Mozilla/Firefox/Profiles": "windows",
		"Library/Application Support/Firefox/Profiles": "darwin"} {
		home := t.TempDir()
		profile := filepath.Join(home, filepath.FromSlash(folder), "a.default")
		if err := os.MkdirAll(profile, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(profile, firefoxFile), []byte(`{"addons":[{"id":"a","type":"extension"}]}`), 0o644); err != nil {
			t.Fatal(err)
		}
		if list, unread := BrowserExtensions(home, system); len(list) != 1 || len(unread) != 0 {
			t.Errorf("%s: got %v, %q", system, list, unread)
		}
	}
}
