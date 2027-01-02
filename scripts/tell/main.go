// Tell says to Bing and other search engines which pages of the website are new, changed or gone, so they don't
// have to find it out themselves. It uses IndexNow: https://www.indexnow.org/documentation. Google doesn't take part.
//
//	go run ./scripts/tell key <folder>                   writes the file that shows that the website is ours
//	go run ./scripts/tell <sitemap.xml> <told.json>      tells them what changed since the last time, which is in the
//	                                                     second file. website.yml runs both
//
// The key is in INDEXNOW_KEY: 16 to 128 letters, numbers or "-". Nobody else should know it. Without it, nothing happens.
package main

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

const (
	most  = 10_000             // so many pages fit into one message
	fresh = 7 * 24 * time.Hour // without a memory, only what changed in this time is news
)

var goodKey = regexp.MustCompile(`^[A-Za-z0-9-]{16,128}$`)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "Usage: go run ./scripts/tell key <folder>, or go run ./scripts/tell <sitemap.xml> <told.json>")
		os.Exit(2)
	}
	key := strings.TrimSpace(os.Getenv("INDEXNOW_KEY"))
	if key == "" {
		fmt.Println("There is no INDEXNOW_KEY, so no search engine is told.")
		return
	}
	err := errors.New("INDEXNOW_KEY must have 16 to 128 letters, numbers or -")
	if goodKey.MatchString(key) {
		if os.Args[1] == "key" {
			err = os.WriteFile(filepath.Join(os.Args[2], key+".txt"), []byte(key), 0o644)
		} else {
			t := teller{key: key, engine: "https://api.indexnow.org/indexnow", client: &http.Client{Timeout: 30 * time.Second}, wait: 20 * time.Second}
			err = t.tell(os.Args[1], os.Args[2], time.Now())
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "::error::"+err.Error())
		os.Exit(1)
	}
}

type teller struct {
	key, engine string
	client      *http.Client
	wait        time.Duration // until it looks for our key again
}

func (t teller) tell(sitemap, memory string, now time.Time) error {
	pages, err := read(sitemap)
	if err != nil {
		return err
	}
	var told map[string]string
	data, err := os.ReadFile(memory)
	if err == nil {
		err = json.Unmarshal(data, &told)
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	news := changes(told, pages, now)
	if len(news) > 0 {
		home, err := url.Parse(news[0])
		if err != nil {
			return err
		}
		if err := t.ready(home.Scheme + "://" + home.Host + "/" + t.key + ".txt"); err != nil {
			return err
		}
		for part := range slices.Chunk(news, most) {
			if err := t.send(home.Host, part); err != nil {
				return err
			}
		}
	}
	fmt.Printf("Told the search engines about %d of %d pages.\n", len(news), len(pages))
	for _, page := range news[:min(len(news), 50)] {
		fmt.Println(" ", page)
	}
	// Only now. If something failed, the next run tells it again.
	if data, err = json.Marshal(pages); err != nil {
		return err
	}
	return os.WriteFile(memory, data, 0o644)
}

// read gives each page of a sitemap, and when it changed. That is "" for a page that doesn't say it.
func read(sitemap string) (map[string]string, error) {
	data, err := os.ReadFile(sitemap)
	if err != nil {
		return nil, err
	}
	var list struct {
		Pages []struct {
			Loc     string `xml:"loc"`
			Lastmod string `xml:"lastmod"`
		} `xml:"url"`
	}
	if err := xml.Unmarshal(data, &list); err != nil {
		return nil, err
	}
	pages := map[string]string{}
	for _, p := range list.Pages {
		pages[p.Loc] = p.Lastmod
	}
	if len(pages) == 0 {
		return nil, errors.New("the sitemap has no pages") // and not: all of them are gone
	}
	return pages, nil
}

// changes are the pages that are new, changed or gone, in the order of their names.
func changes(told, pages map[string]string, now time.Time) []string {
	var out []string
	for page, day := range pages {
		before, known := told[page]
		if told == nil {
			changed, err := time.Parse(time.RFC3339, day)
			if err == nil && now.Sub(changed) < fresh {
				out = append(out, page)
			}
		} else if !known || before != day {
			out = append(out, page)
		}
	}
	for page := range maps.Keys(told) {
		if _, still := pages[page]; !still {
			out = append(out, page)
		}
	}
	slices.Sort(out)
	return out
}

// ready waits until the file with our key is online, because the search engines look for it.
func (t teller) ready(address string) error {
	for try := 0; ; try++ {
		text, status, err := t.ask(http.MethodGet, address, nil)
		if err == nil && status == http.StatusOK && strings.TrimSpace(text) == t.key {
			return nil
		}
		if try == 5 {
			return fmt.Errorf("the file with our key isn't online (status %d)", status) // never its address
		}
		time.Sleep(t.wait)
	}
}

func (t teller) send(host string, pages []string) error {
	body, err := json.Marshal(map[string]any{"host": host, "key": t.key, "urlList": pages})
	if err != nil {
		return err
	}
	text, status, err := t.ask(http.MethodPost, t.engine, body)
	if err != nil {
		return err
	}
	if status != http.StatusOK && status != http.StatusAccepted {
		return fmt.Errorf("IndexNow answers with status %d: %s", status, strings.ReplaceAll(text, t.key, "***"))
	}
	return nil
}

func (t teller) ask(method, address string, body []byte) (string, int, error) {
	request, err := http.NewRequest(method, address, bytes.NewReader(body))
	if err != nil {
		return "", 0, err
	}
	if body != nil {
		request.Header.Set("Content-Type", "application/json; charset=utf-8")
	}
	response, err := t.client.Do(request)
	if err != nil {
		return "", 0, err
	}
	defer response.Body.Close()
	data, err := io.ReadAll(io.LimitReader(response.Body, 1000))
	return string(data), response.StatusCode, err
}
