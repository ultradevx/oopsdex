package news

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

// Address is where our website has the newest news.
const Address = "https://ultradevx.github.io/oopsdex/news.json"

// Load gets the news from the website. It sends nothing about the user.
func Load(address string) (*News, error) {
	data, err := get(&http.Client{Timeout: 30 * time.Second}, address)
	if err != nil {
		return nil, fmt.Errorf("can't get the security news from our website, so the versions weren't compared: %w", err)
	}
	n := &News{}
	if err := json.Unmarshal(data, n); err != nil || len(n.Versions) == 0 {
		return nil, errors.New("the security news on our website can't be read, so the versions weren't compared")
	}
	return n, nil
}

// Compared is what the news say about a version that somebody uses.
type Compared struct {
	Problems []Problem // the ones that it has, of the last 30 days
	Update   string    // the version to update to, or empty if there is none
	Ended    bool      // it gets no fixes any more
	Ends     string    // the day when that happens or happened, if it is known
	Latest   string    // the newest version of its line, if that is newer
}

// Compare looks up a version, like 8.4.20 of PHP. If it is only a line, like 8.4, the problems
// aren't known, because that can be any version of it. ok is false if the news don't know it.
func (n *News) Compare(product, version, today string) (c Compared, ok bool) {
	lines := n.Versions[product] // the newest first
	mine := -1
	for i, l := range lines {
		// 8.4.20 belongs to 8.4. If there is a line 8 too, the longer one is right.
		if inLine(version, l.Name) && (mine < 0 || len(numbers(l.Name)) > len(numbers(lines[mine].Name))) {
			mine = i
		}
	}
	if mine < 0 {
		return c, false
	}
	line := lines[mine]
	c.Ended, c.Ends = !line.Supported(today), line.Ends
	if len(numbers(version)) >= len(numbers(line.Latest)) {
		for _, p := range n.Problems {
			if p.Product == product && p.in(version) {
				c.Problems = append(c.Problems, p)
			}
		}
		if compare(version, line.Latest) < 0 {
			c.Latest = line.Latest
		}
	}
	// The smallest step that helps: the newest version of this line, or else of a newer one.
	for i := mine; i >= 0; i-- {
		l := lines[i]
		if l.Supported(today) && compare(l.Latest, version) >= 0 && !anyIn(c.Problems, l.Latest) {
			c.Update = l.Latest
			break
		}
	}
	// Of some, like Rust, only the newest version ever gets fixes. Then an older one is normal.
	supported := 0
	for _, l := range lines {
		if l.Supported(today) {
			supported++
		}
	}
	if c.Ended && supported < 2 && len(c.Problems) == 0 {
		c.Ended, c.Latest = false, c.Update
	}
	return c, true
}

func inLine(version, line string) bool {
	v, l := numbers(version), numbers(line)
	if len(l) == 0 || len(v) < len(l) {
		return false
	}
	for i := range l {
		if v[i] != l[i] {
			return false
		}
	}
	return true
}

// in says whether a version has the problem.
func (p Problem) in(version string) bool {
	for _, r := range p.Affected {
		if compare(version, r.From) < 0 {
			continue
		}
		if r.To == "" || compare(version, r.To) < 0 || r.Last && compare(version, r.To) == 0 {
			return true
		}
	}
	return false
}

func anyIn(problems []Problem, version string) bool {
	for _, p := range problems {
		if p.in(version) {
			return true
		}
	}
	return false
}
