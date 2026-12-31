package guard

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestBrowserExtensions(t *testing.T) {
	home := t.TempDir()
	loaded := filepath.Join(home, "pdf")
	quoted, _ := json.Marshal(loaded)
	chrome := ".config/google-chrome/"
	put := func(name, text string) {
		file := filepath.Join(home, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// The private files of a profile are there too, and must never be opened.
	for _, private := range []string{"Cookies", "Login Data", "History"} {
		put(chrome+"Default/"+private, "secret")
	}
	put(chrome+"Default/Preferences", `{"account_info":[{"email":"sara@shop.example","full_name":"Sara"}],"extensions":{"settings":{
		"aaa":{"location":1,"from_webstore":true,"path":"aaa/1","manifest":{"name":"Blocker","permissions":["<all_urls>"]}},
		"bbb":{"location":5,"path":"x","manifest":{"name":"Part of the browser"}},
		"ccc":{"location":7,"from_webstore":true,"path":"ccc/3","manifest":{"name":"Shop Helper","version":"3.0.0"}},
		"ddd":{"location":1,"path":"ddd/1","manifest":{"name":"Added","content_scripts":[{"matches":["https://*/*"]}]}},
		"gone":{"state":0}}}}`)
	put(chrome+"Default/Secure Preferences", `{"extensions":{"settings":{"eee":{"location":4,"path":`+string(quoted)+`,"active_permissions":{"explicit_host":["*://*/*"]}}}}}`)
	put("pdf/manifest.json", `{"name":"__MSG_extName__","version":"1.2.0","default_locale":"en"}`)
	put("pdf/_locales/en/messages.json", `{"extName":{"message":"Quick PDF"}}`)
	put(".config/microsoft-edge/Profile 2/Secure Preferences", `{"extensions":{"settings":{
		"fff":{"location":1,"path":"f/1","manifest":{"name":"From the store of Edge","update_url":"https://edge.microsoft.com/extensionwebstorebase/v1/crx"}}}}}`)
	put(".config/BraveSoftware/Brave-Browser/Default/Preferences", `{"extensions": broken`)

	var opened []string
	real := readBrowserFile
	defer func() { readBrowserFile = real }()
	readBrowserFile = func(name string) ([]byte, error) {
		opened = append(opened, filepath.Base(name))
		return real(name)
	}

	list, unread := BrowserExtensions(home, "linux")
	var got []string
	for _, e := range list {
		all := ""
		if e.AllWebsites {
			all = " all"
		}
		got = append(got, e.Browser+" "+e.Profile+" "+e.Name+" "+e.How+all)
	}
	want := []string{"Chrome Default Shop Helper policy", "Chrome Default Added not_from_store all", "Chrome Default Quick PDF folder all"}
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	if len(unread) != 1 || !strings.Contains(unread[0], "Brave") {
		t.Errorf("unread: %q", unread)
	}
	for _, name := range opened {
		if !slices.Contains([]string{"Preferences", "Secure Preferences", "manifest.json", "messages.json"}, name) {
			t.Errorf("it opened %s", name)
		}
	}
	if out, _ := json.Marshal([]any{list, unread}); strings.Contains(string(out), "sara@") || strings.Contains(string(out), "Sara") {
		t.Errorf("private things are in the result: %s", out)
	}
}
