// Package news finds new versions and new security problems of the languages and frameworks
// that Oopsdex knows. The website shows them, see website/news.go, and the most important ones
// are told in our Discord server, see tell.go.
//
// Nothing is saved in the repository: website.yml keeps the last News for the next search.
package news

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"sync"
	"time"
)

// keep is for how many days a security problem stays in the news.
const keep = 30

// News is everything that we know.
type News struct {
	Checked  time.Time         `json:"checked"` // the last time that the CVE list was read
	Problems []Problem         `json:"problems"`
	Versions map[string][]Line `json:"versions"` // of each product, the newest line first
	// Told is what our Discord server knows already, and since which day. It is nil before the
	// first time.
	Told     map[string]string `json:"told"`
	Messages []string          `json:"-"` // for Discord, new since the last time
}

// Find continues from the last news, and adds what is new since then. Without them, it starts
// with the ones on the website. If a source can't be reached, it returns the news without it, and says so in warnings.
func Find(last []byte, published string, now time.Time) (n *News, warnings []error, err error) {
	client := &http.Client{Timeout: 3 * time.Minute}
	return find(last, published, now, cveList{cveAddress, client}, sources{
		endOfLife: "https://raw.githubusercontent.com/endoflife-date/endoflife.date/master/products/",
		newest:    "https://raw.githubusercontent.com/endoflife-date/release-data/main/releases/",
		npm:       "https://registry.npmjs.org/",
		flutter:   "https://storage.googleapis.com/flutter_infra_release/releases/releases_linux.json",
		client:    client,
	})
}

func find(last []byte, published string, now time.Time, list cveList, from sources) (*News, []error, error) {
	now = now.UTC()
	first := now.AddDate(0, 0, -keep)
	n := &News{}
	var warnings []error
	var err error
	if last == nil {
		last, err = get(list.client, published)
	}
	if err == nil {
		err = json.Unmarshal(last, n)
	}
	if err != nil {
		*n = News{}
		if err != errNotThere { // the first time, there is nothing yet
			warnings = append(warnings, fmt.Errorf("the last news: %w", err))
		}
	}
	known := map[string]bool{}
	for _, p := range n.Problems {
		known[p.ID+" "+p.Product] = true
	}
	if n.Checked.Before(first) {
		n.Checked = first
	}

	problems, checked, err := newProblems(list, n.Checked, now)
	if err != nil {
		warnings = append(warnings, fmt.Errorf("the CVE list: %w", err))
	}
	n.add(problems, first.Format("2006-01-02"))
	n.Checked = checked

	old := n.Versions
	n.Versions = map[string][]Line{}
	lines := make([][]Line, len(Products))
	errs := make([]error, len(Products))
	atOnce(6, len(Products), func(i int) { lines[i], errs[i] = from.lines(Products[i].Versions, now) })
	for i, p := range Products {
		if errs[i] != nil {
			warnings = append(warnings, errs[i])
			lines[i] = old[p.Name]
		}
		if lines[i] != nil {
			n.Versions[p.Name] = lines[i]
		}
	}
	if len(n.Versions) == 0 {
		return nil, warnings, errors.New("no news: none of the sources can be reached")
	}
	n.Messages = n.tell(known, now)
	return n, warnings, nil
}

// newProblems reads every day from since until now, the oldest first. It starts one day
// earlier, because the last file of a day comes some time after midnight. If a day can't be
// read, it stops there, so that the next search starts with this day again.
func newProblems(list cveList, since, now time.Time) (out []Problem, checked time.Time, err error) {
	today := now.Truncate(24 * time.Hour)
	var days []time.Time
	for d := since.UTC().Truncate(24*time.Hour).AddDate(0, 0, -1); !d.After(today); d = d.AddDate(0, 0, 1) {
		days = append(days, d)
	}
	problems := make([][]Problem, len(days))
	errs := make([]error, len(days))
	atOnce(4, len(days), func(i int) { problems[i], errs[i] = list.day(days[i], now) })
	for i := range days {
		// Shortly after midnight, there is no file for the new day yet.
		if errs[i] == errNotThere && days[i].Equal(today) {
			break
		}
		if errs[i] != nil {
			return out, days[i], fmt.Errorf("%s: %w", days[i].Format("2006-01-02"), errs[i])
		}
		out = append(out, problems[i]...)
	}
	return out, now, nil
}

// add puts new problems into the news. A changed one replaces the old one, a withdrawn one
// disappears, and those from before the day first aren't news any more.
func (n *News) add(problems []Problem, first string) {
	for _, p := range problems {
		n.Problems = slices.DeleteFunc(n.Problems, func(old Problem) bool {
			return old.ID == p.ID && (p.Product == "" || old.Product == p.Product)
		})
		if p.Product != "" {
			n.Problems = append(n.Problems, p)
		}
	}
	n.Problems = slices.DeleteFunc(n.Problems, func(p Problem) bool { return p.Day < first })
	slices.SortFunc(n.Problems, func(a, b Problem) int {
		return cmp.Or(cmp.Compare(b.Day, a.Day), cmp.Compare(a.Product, b.Product), cmp.Compare(a.ID, b.ID))
	})
}

// atOnce runs work for 0 to count-1, but never more than most of them at the same time.
func atOnce(most, count int, work func(int)) {
	var wait sync.WaitGroup
	limit := make(chan bool, most)
	for i := range count {
		wait.Add(1)
		go func() {
			defer wait.Done()
			limit <- true
			work(i)
			<-limit
		}()
	}
	wait.Wait()
}

var errNotThere = errors.New("the file doesn't exist")

func get(client *http.Client, address string) ([]byte, error) {
	res, err := client.Get(address)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusNotFound {
		return nil, errNotThere
	}
	if res.StatusCode != http.StatusOK {
		return nil, errors.New(res.Status)
	}
	return io.ReadAll(io.LimitReader(res.Body, 200<<20))
}
