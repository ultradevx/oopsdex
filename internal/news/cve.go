package news

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path"
	"regexp"
	"strings"
	"time"
)

// Problem is a security problem in one product, from the official list of all known ones,
// https://github.com/CVEProject/cvelistV5.
type Problem struct {
	ID       string  `json:"id"` // like CVE-2026-150691
	Product  string  `json:"product"`
	Day      string  `json:"day"` // when it was published, like 2026-12-17
	Title    string  `json:"title"`
	Severity string  `json:"severity"` // critical, high, medium, low, or empty
	Affected []Range `json:"affected"`
}

// Link leads to the official page of the problem.
func (p Problem) Link() string { return "https://www.cve.org/CVERecord?id=" + p.ID }

// Range is a part of all versions: from From until To. The version To itself is only in it
// if Last is true. An empty To means every newer version too.
type Range struct {
	From string `json:"from,omitempty"`
	To   string `json:"to,omitempty"`
	Last bool   `json:"last,omitempty"`
}

// record is the part of a CVE file that we need.
type record struct {
	Meta struct {
		ID        string `json:"cveId"`
		State     string `json:"state"`
		Published string `json:"datePublished"`
	} `json:"cveMetadata"`
	Containers struct {
		CNA struct {
			Title        string `json:"title"`
			Descriptions []struct {
				Lang  string `json:"lang"`
				Value string `json:"value"`
			} `json:"descriptions"`
			Affected []affected `json:"affected"`
			Metrics  []metric   `json:"metrics"`
		} `json:"cna"`
		ADP []struct {
			Metrics []metric `json:"metrics"`
		} `json:"adp"`
	} `json:"containers"`
}

type affected struct {
	Vendor   string `json:"vendor"`
	Product  string `json:"product"`
	Versions []struct {
		Version         string `json:"version"`
		Status          string `json:"status"`
		LessThan        string `json:"lessThan"`
		LessThanOrEqual string `json:"lessThanOrEqual"`
	} `json:"versions"`
}

// metric has the scores of different systems, like cvssV3_1 and cvssV4_0. Others have
// another shape, so they are read later.
type metric map[string]json.RawMessage

func severity(lists ...[]metric) string {
	for _, list := range lists {
		for _, system := range []string{"cvssV4_0", "cvssV3_1", "cvssV3_0"} {
			for _, m := range list {
				var score struct {
					Severity string `json:"baseSeverity"`
				}
				if json.Unmarshal(m[system], &score) == nil && score.Severity != "" && score.Severity != "NONE" {
					return strings.ToLower(score.Severity)
				}
			}
		}
	}
	return ""
}

// readRecord returns the problems in a CVE file, one for each of our products. A withdrawn
// one comes back without a product.
func readRecord(data []byte) ([]Problem, error) {
	var r record
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, err
	}
	if !cveID.MatchString(r.Meta.ID) {
		return nil, fmt.Errorf("%q is no CVE number", r.Meta.ID)
	}
	if r.Meta.State != "PUBLISHED" {
		return []Problem{{ID: r.Meta.ID}}, nil
	}
	cna := r.Containers.CNA
	var out []Problem
	for _, a := range cna.Affected {
		product := reported(a.Vendor, a.Product)
		if product == nil {
			continue
		}
		i := 0
		for i < len(out) && out[i].Product != product.Name {
			i++
		}
		if i == len(out) {
			p := Problem{ID: r.Meta.ID, Product: product.Name, Title: cna.Title}
			p.Day, _, _ = strings.Cut(r.Meta.Published, "T")
			if !day.MatchString(p.Day) {
				return nil, fmt.Errorf("%s has no date", r.Meta.ID)
			}
			for _, d := range cna.Descriptions {
				if p.Title == "" && strings.HasPrefix(d.Lang, "en") {
					p.Title = d.Value
				}
			}
			p.Title = short(p.Title)
			lists := [][]metric{cna.Metrics}
			for _, adp := range r.Containers.ADP {
				lists = append(lists, adp.Metrics)
			}
			p.Severity = severity(lists...)
			out = append(out, p)
		}
		for _, v := range a.Versions {
			if v.Status == "affected" {
				out[i].Affected = append(out[i].Affected, readRange(v.Version, v.LessThan, v.LessThanOrEqual)...)
			}
		}
	}
	return out, nil
}

var cveID = regexp.MustCompile(`^CVE-\d{4}-\d{4,}$`)

// short keeps the start of a long text.
func short(text string) string {
	text = strings.Join(strings.Fields(text), " ")
	const most = 140
	if letters := []rune(text); len(letters) > most {
		cut := string(letters[:most])
		if i := strings.LastIndex(cut, " "); i > 0 {
			cut = cut[:i]
		}
		return cut + " …"
	}
	return text
}

// condition is one part of ">= 15.0.0, < 15.5.29". Many records write versions this way.
var condition = regexp.MustCompile(`(>=|<=|<|>|=)\s*v?(\d[\w.+-]*)`)

func readRange(version, lessThan, lessThanOrEqual string) []Range {
	if parts := condition.FindAllStringSubmatch(version, -1); parts != nil {
		var r Range
		for _, p := range parts {
			switch p[1] {
			case ">=", ">":
				r.From = p[2]
			case "<":
				r.To, r.Last = p[2], false
			case "<=":
				r.To, r.Last = p[2], true
			case "=":
				r = Range{p[2], p[2], true}
			}
		}
		return []Range{r}
	}
	from := version
	if len(numbers(from)) == 0 {
		from = "" // like "n/a" or "unspecified"
	}
	to, last := lessThan, false
	if lessThanOrEqual != "" {
		to, last = lessThanOrEqual, true
	}
	switch {
	case to == "*":
		return []Range{{From: from}}
	case len(numbers(to)) > 0:
		return []Range{{from, to, last}}
	case from != "" && from != "0":
		return []Range{{from, from, true}} // only this version
	}
	return nil
}

// cveList downloads the changes of single days.
type cveList struct {
	address string // of the releases, with / at the end
	client  *http.Client
}

const cveAddress = "https://github.com/CVEProject/cvelistV5/releases/download/"

// day returns the problems in our products that were new or changed on this day (UTC). There
// is a file for each hour with everything since midnight, and one for the whole day.
func (l cveList) day(date, now time.Time) ([]Problem, error) {
	name := date.Format("2006-01-02")
	names := []string{fmt.Sprintf("cve_%s_at_end_of_day/%s_delta_CVEs_at_end_of_day.zip", name, name)}
	for hour := 23; hour >= 0; hour-- {
		if !date.Add(time.Duration(hour) * time.Hour).After(now) {
			names = append(names, fmt.Sprintf("cve_%s_%02d00Z/%s_delta_CVEs_at_%02d00Z.zip", name, hour, name, hour))
		}
	}
	for _, name := range names {
		data, err := get(l.client, l.address+name)
		if err == errNotThere {
			continue
		}
		if err != nil {
			return nil, err
		}
		return readZIP(data)
	}
	return nil, errNotThere
}

func readZIP(data []byte) ([]Problem, error) {
	files, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, err
	}
	var out []Problem
	for _, f := range files.File {
		if name := path.Base(f.Name); !strings.HasPrefix(name, "CVE-") || !strings.HasSuffix(name, ".json") {
			continue
		}
		file, err := f.Open()
		if err != nil {
			return nil, err
		}
		text, err := io.ReadAll(io.LimitReader(file, 10<<20))
		file.Close()
		if err != nil {
			return nil, err
		}
		// One strange record must not stop the news about all others.
		if problems, err := readRecord(text); err == nil {
			out = append(out, problems...)
		}
	}
	return out, nil
}
