package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

const testKey = "0123456789abcdef-Test"

func TestTell(t *testing.T) {
	status, online := http.StatusAccepted, true
	var got []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/"+testKey+".txt" && online:
			fmt.Fprint(w, testKey)
		case r.Method == http.MethodPost && r.URL.Path == "/indexnow":
			var body struct {
				Host, Key string
				URLList   []string `json:"urlList"`
			}
			data, _ := io.ReadAll(r.Body)
			if err := json.Unmarshal(data, &body); err != nil || body.Key != testKey || body.Host != r.Host || r.Header.Get("Content-Type") != "application/json; charset=utf-8" {
				t.Errorf("wrong message: %s, %v", data, err)
			}
			got = append(got, body.URLList...)
			w.WriteHeader(status)
			fmt.Fprint(w, "the key is "+testKey)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	dir := t.TempDir()
	sitemap, memory := filepath.Join(dir, "sitemap.xml"), filepath.Join(dir, "told.json")
	now := time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC)
	// run tells them about these pages. Each one is "a/ 2026-03-09T10:00:00Z", or only "a/".
	run := func(pages ...string) ([]string, error) {
		t.Helper()
		out := `<?xml version="1.0" encoding="UTF-8"?><urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" xmlns:image="http://www.google.com/schemas/sitemap-image/1.1">`
		for _, p := range pages {
			path, day, _ := strings.Cut(p, " ")
			if day != "" {
				day = "<lastmod>" + day + "</lastmod>"
			}
			out += "<url><loc>" + server.URL + "/" + path + "</loc>" + day + "<image:image><image:loc>x</image:loc></image:image></url>"
		}
		if err := os.WriteFile(sitemap, []byte(out+"</urlset>"), 0o644); err != nil {
			t.Fatal(err)
		}
		got = nil
		err := teller{key: testKey, engine: server.URL + "/indexnow", client: server.Client()}.tell(sitemap, memory, now)
		for i := range got {
			got[i] = strings.TrimPrefix(got[i], server.URL+"/")
		}
		return got, err
	}
	const old, new1, new2 = " 2026-01-01T10:00:00Z", " 2026-03-09T10:00:00Z", " 2026-03-09T11:00:00Z"
	for _, step := range []struct {
		name         string
		pages, want  []string
		status       int
		offline, bad bool
	}{
		{name: "the first time, only what is fresh", pages: []string{"", "a/" + old, "b/" + new1}, want: []string{"b/"}},
		{name: "nothing changed", pages: []string{"", "a/" + old, "b/" + new1}},
		{name: "it says no, so nothing is remembered", pages: []string{"", "a/" + new1, "b/" + new1}, want: []string{"a/"}, status: http.StatusTooManyRequests, bad: true},
		{name: "the key isn't online", pages: []string{"", "a/" + new1, "b/" + new1}, offline: true, bad: true},
		{name: "new, changed on the same day, and gone", pages: []string{"", "b/" + new2, "c/", "d/" + old}, want: []string{"a/", "b/", "c/", "d/"}, status: http.StatusOK},
		{name: "an empty sitemap is a mistake", bad: true},
		{name: "and changes nothing", pages: []string{"", "b/" + new2, "c/", "d/" + old}},
	} {
		if status, online = step.status, !step.offline; status == 0 {
			status = http.StatusAccepted
		}
		pages, err := run(step.pages...)
		if !slices.Equal(pages, step.want) || (err != nil) != step.bad {
			t.Errorf("%s: got %q, %v", step.name, pages, err)
		}
		if err != nil && strings.Contains(err.Error(), testKey) {
			t.Errorf("%s: the log shows the key: %v", step.name, err)
		}
	}
}

func TestKeys(t *testing.T) {
	for key, want := range map[string]bool{testKey: true, "short": false, "../../0123456789abcdef": false, "0123456789 abcdef": false, strings.Repeat("a", 129): false} {
		if goodKey.MatchString(key) != want {
			t.Errorf("%q: want %v", key, want)
		}
	}
}
