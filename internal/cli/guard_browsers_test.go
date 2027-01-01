package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/ultradevx/oopsdex/internal/guard"
)

// The whole way through the command, with a made-up home folder. It is a question, so the exit code stays 0.
func TestGuardBrowserExtensions(t *testing.T) {
	shop, home := t.TempDir(), t.TempDir()
	browser := map[string]string{"windows": "AppData/Local/Google/Chrome/User Data", "darwin": "Library/Application Support/Google/Chrome"}[runtime.GOOS]
	if browser == "" {
		browser = ".config/google-chrome"
	}
	writeIn(t, home, browser+"/Default/Preferences", `{"account_info":[{"email":"sara@shop.example"}],"extensions":{"settings":{
		"aaa":{"location":4,"path":"pdf","manifest":{"name":"Quick PDF","version":"1.2.0","permissions":["<all_urls>"]}},
		"bbb":{"location":7,"path":"bbb/3","manifest":{"name":"Shop Helper","version":"3.0.0"}},
		"ccc":{"location":1,"from_webstore":true,"path":"ccc/1","manifest":{"name":"From the store","version":"1.0.0"}}}}}`)
	writeIn(t, home, browser+"/Profile 1/Preferences", `{"extensions": broken`)
	computer := &Computer{Home: home, Known: filepath.Join(home, "guard.json"), Starts: func() ([]guard.Start, []string) { return nil, nil }}
	run := func(args ...string) (int, string) {
		var out, errOut bytes.Buffer
		app := App{Handbook: os.DirFS("../.."), Computer: computer, Stdin: strings.NewReader(""), Stdout: &out, Stderr: &errOut}
		return app.Run(append([]string{"guard", shop}, args...)), out.String()
	}

	code, out := run()
	if code != exitOK {
		t.Errorf("exit code %d", code)
	}
	for _, want := range []string{"or a policy installed them. Do you know them?", "   Quick PDF 1.2.0 (Chrome, profile Default), may read all websites\n      from the folder ",
		"   Shop Helper 3.0.0 (Chrome, profile Default)\n      installed by a policy", "couldn't read these files of browser extensions:\n   " + filepath.Join(home, filepath.FromSlash(browser), "Profile 1", "Preferences")} {
		if !strings.Contains(out, want) {
			t.Errorf("%q is missing in:\n%s", want, out)
		}
	}
	if strings.Contains(out, "From the store") || strings.Contains(out, "sara@") {
		t.Errorf("too much is shown:\n%s", out)
	}

	code, out = run("--json")
	var got struct {
		Browsers []map[string]any `json:"browser_extensions"`
		NotRead  []string         `json:"browser_files_not_read"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil || code != exitOK || len(got.Browsers) != 2 || len(got.NotRead) != 1 {
		t.Fatalf("--json: exit code %d, %v\n%s", code, err, out)
	}
	first := got.Browsers[0]
	for field, want := range map[string]any{"id": "aaa", "name": "Quick PDF", "version": "1.2.0", "browser": "Chrome", "profile": "Default", "how": "folder", "may_read_all_websites": true} {
		if first[field] != want {
			t.Errorf("--json: %s is %v, want %v", field, first[field], want)
		}
	}
}
