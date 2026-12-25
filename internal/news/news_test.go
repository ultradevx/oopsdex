package news

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestProducts(t *testing.T) {
	names := map[string]bool{}
	for _, p := range Products {
		if names[p.Name] || p.Versions == "" || len(p.Reported) == 0 {
			t.Errorf("%s is there twice or not complete", p.Name)
		}
		names[p.Name] = true
		if _, err := os.Stat(filepath.Join("../../website/logos", p.Logo+".svg")); err != nil {
			t.Errorf("%s: %v", p.Name, err)
		}
	}
}

// TestReported uses real names from the CVE list.
func TestReported(t *testing.T) {
	for name, want := range map[string]string{
		"PHP Group|PHP":                        "PHP",
		"laravel|framework":                    "Laravel",
		"nodejs|node":                          "Node.js",
		"vercel|next.js":                       "Next.js",
		"Python Software Foundation|CPython":   "Python",
		"Go standard library|net/http":         "Go",
		"Spring|Spring Boot":                   "Spring Boot",
		"Microsoft|.NET 10.0 runtime":          ".NET",
		"Microsoft|ASP.NET Core 8.0":           ".NET",
		"Meta|react-server-dom-webpack":        "React",
		"spiral|framework":                     "",
		"laravel|telescope":                    "",
		"whcmark|laravel-angular-cms":          "",
		"Google|AngularJS":                     "",
		"MongoDB|PHP Driver":                   "",
		"PHPCRM|PHP HR":                        "",
		"npm|node-semver":                      "",
		"Spring|Spring Tools for Eclipse":      "",
		"Microsoft|.NET 10.0 installed on Mac": "",
		"Apache|Apache Camel":                  "",
		"xGo standard library|net/http":        "",
	} {
		vendor, product, _ := strings.Cut(name, "|")
		got := ""
		if p := reported(vendor, product); p != nil {
			got = p.Name
		}
		if got != want {
			t.Errorf("%s: got %q, want %q", name, got, want)
		}
	}
}

func TestReadRange(t *testing.T) {
	for _, test := range []struct {
		version, before, last string
		want                  []Range
	}{
		{"8.4.0", "8.4.29", "", []Range{{"8.4.0", "8.4.29", false}}},
		{"8.0.0", "", "8.12.2", []Range{{"8.0.0", "8.12.2", true}}},
		{">= 15.0.0, < 15.5.29", "", "", []Range{{"15.0.0", "15.5.29", false}}},
		{"< 12.74.0", "", "", []Range{{"", "12.74.0", false}}},
		{"<= 19.2.25", "", "", []Range{{"", "19.2.25", true}}},
		{"= 3.1.0", "", "", []Range{{"3.1.0", "3.1.0", true}}},
		{"8u511", "", "", []Range{{"8u511", "8u511", true}}},
		{"2.0", "*", "", []Range{{From: "2.0"}}},
		{"n/a", "", "", nil},
		{"0", "", "", nil},
		{"unspecified", "unspecified", "", nil},
	} {
		if got := readRange(test.version, test.before, test.last); !reflect.DeepEqual(got, test.want) {
			t.Errorf("%s %s %s: got %v, want %v", test.version, test.before, test.last, got, test.want)
		}
	}
}

func TestCompare(t *testing.T) {
	for _, pair := range [][2]string{{"8.4.9", "8.4.29"}, {"8.4", "8.4.1"}, {"8u511", "11"}, {"v1.9", "1.10"}, {"9.7.4", "26.10"}} {
		if compare(pair[0], pair[1]) >= 0 || compare(pair[1], pair[0]) <= 0 {
			t.Errorf("%s must be older than %s", pair[0], pair[1])
		}
	}
	if compare("8.5", "8.5.0") != 0 {
		t.Error("8.5 and 8.5.0 are the same")
	}
}

func TestAdvise(t *testing.T) {
	n := &News{Versions: map[string][]Line{"PHP": {
		{Name: "8.5", Latest: "8.5.14"}, {Name: "8.4", Latest: "8.4.29"}, {Name: "8.0", Latest: "8.0.30", Ends: "2023-11-26"},
	}}}
	for _, test := range []struct {
		name         string
		affected     []Range
		update, open string
		ok           bool
	}{
		{"both fixed", []Range{{"8.5.0", "8.5.14", false}, {"8.4.0", "8.4.29", false}}, "8.5.14 8.4.29", "", true},
		{"only one had it", []Range{{"8.5.0", "8.5.12", false}}, "8.5.14", "", true},
		{"not fixed", []Range{{"8.4.0", "8.5.14", true}}, "", "8.5.14 8.4.29", true},
		{"fixed in a version that isn't out", []Range{{"8.5.0", "8.5.15", false}}, "", "8.5.14", true},
		{"no end", []Range{{"8.4.0", "", false}}, "", "8.5.14 8.4.29", true},
		{"only the newer line has the fix", []Range{{"0", "8.5.0", false}}, "8.5.14", "", true},
		{"only an old line had it", []Range{{"8.0.0", "8.0.31", false}}, "", "", false},
		{"the record says nothing", nil, "", "", true},
	} {
		a, ok := n.Advise(Problem{Product: "PHP", Affected: test.affected}, "2026-12-17")
		if strings.Join(a.Update, " ") != test.update || strings.Join(a.Open, " ") != test.open || ok != test.ok {
			t.Errorf("%s: got %+v %v", test.name, a, ok)
		}
	}
	a := Advice{Update: []string{"8.4.29"}}
	a.Join(Advice{Update: []string{"8.10.1", "8.4.29"}})
	if got := strings.Join(a.Update, " "); got != "8.10.1 8.4.29" {
		t.Errorf("got %s, want each version once and the newest first", got)
	}
}

func cve(id, state, published, vendor, product, title string) string {
	return fmt.Sprintf(`{"cveMetadata":{"cveId":%q,"state":%q,"datePublished":"%sT10:00:00Z"},"containers":{
		"cna":{"title":%q,"affected":[{"vendor":%q,"product":%q,"versions":[{"version":"8.5.0","lessThan":"8.5.14","status":"affected"},{"version":"9","status":"unaffected"}]}],
			"metrics":[{"other":{"type":"text"}},{"cvssV3_1":{"baseSeverity":"HIGH"}}]},
		"adp":[{"metrics":[{"cvssV4_0":{"baseSeverity":"LOW"}}]}]}}`, id, state, published, title, vendor, product)
}

func packed(t *testing.T, records ...string) []byte {
	t.Helper()
	var out bytes.Buffer
	z := zip.NewWriter(&out)
	for i, r := range records {
		w, err := z.Create(fmt.Sprintf("deltaCves/CVE-2026-%d.json", i))
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprint(w, r)
	}
	z.Close()
	return out.Bytes()
}

// web answers like all sources. Without a file, the answer is "not found". A nil means that
// the source has a problem.
type web map[string][]byte

func (w web) ServeHTTP(res http.ResponseWriter, req *http.Request) {
	data, ok := w[req.URL.Path]
	switch {
	case !ok:
		http.NotFound(res, req)
	case data == nil:
		http.Error(res, "broken", http.StatusBadGateway)
	default:
		res.Write(data)
	}
}

func (w web) find(t *testing.T, now string) (*News, []error, error) {
	t.Helper()
	server := httptest.NewServer(w)
	defer server.Close()
	at, err := time.Parse("2006-01-02 15:04", now)
	if err != nil {
		t.Fatal(err)
	}
	a := server.URL
	return find(nil, a+"/news.json", at, cveList{a + "/cve/", server.Client()},
		sources{a + "/end/", a + "/new/", a + "/npm/", a + "/flutter", server.Client()})
}

const php = `---
title: PHP
releases:
  - releaseCycle: "8.5"
    releaseDate: 2025-11-20
    eol: 2029-12-31 # four years
    latest: "8.5.13"
    latestReleaseDate: 2026-12-01
  - releaseCycle: "8.4"
    releaseDate: 2024-11-21
    eol: 2028-12-31
    latest: "8.4.28"
    latestReleaseDate: 2026-12-01
  - releaseCycle: "5.6"
    releaseDate: 2014-08-28
    eol: true
    latest: "5.6.40"
    latestReleaseDate: 2019-01-10
---
- releaseCycle: "this is only text"
`

func endOfDay(date string) string {
	return "/cve/cve_" + date + "_at_end_of_day/" + date + "_delta_CVEs_at_end_of_day.zip"
}

func hourly(date, hour string) string {
	return "/cve/cve_" + date + "_" + hour + "00Z/" + date + "_delta_CVEs_at_" + hour + "00Z.zip"
}

func ids(n *News) string {
	var out []string
	for _, p := range n.Problems {
		out = append(out, strings.TrimPrefix(p.ID, "CVE-2026-")+" "+p.Title)
	}
	return strings.Join(out, ", ")
}

func TestFind(t *testing.T) {
	w := web{
		"/end/php.md":              []byte(php),
		"/new/php.json":            []byte(`{"versions":{"8.5.14":{"date":"2026-12-17"},"8.6.0":{"date":"2026-12-16"},"8.7.0RC1":{"date":"2026-12-16"},"9.0.0":{"date":"2027-01-01"},"1000.0.0":{"date":"2026-12-01"}}}`),
		hourly("2026-12-17", "10"): packed(t, cve("CVE-2026-10001", "PUBLISHED", "2026-12-17", "PHP Group", "PHP", "one"), cve("CVE-2026-10002", "PUBLISHED", "2026-12-17", "Other", "PHP tools", "no news"), "broken"),
		hourly("2026-12-17", "09"): packed(t, cve("CVE-2026-10009", "PUBLISHED", "2026-12-17", "PHP Group", "PHP", "from an older file")),
	}
	for d := 16; d <= 46; d++ { // the last 30 days
		date := time.Date(2026, 11, d, 0, 0, 0, 0, time.UTC).Format("2006-01-02")
		w[endOfDay(date)] = packed(t)
	}
	w[endOfDay("2026-12-02")] = packed(t, cve("CVE-2026-10003", "PUBLISHED", "2026-12-02", "laravel", "framework", "two"), cve("CVE-2026-10004", "PUBLISHED", "2026-01-02", "PHP Group", "PHP", "too old"))

	n, _, err := w.find(t, "2026-12-17 11:20")
	if err != nil {
		t.Fatal(err)
	}
	if got := ids(n); got != "10001 one, 10003 two" {
		t.Errorf("the first time, got %s", got)
	}
	want := Problem{"CVE-2026-10001", "PHP", "2026-12-17", "one", "high", []Range{{"8.5.0", "8.5.14", false}}}
	if !reflect.DeepEqual(n.Problems[0], want) {
		t.Errorf("got  %+v\nwant %+v", n.Problems[0], want)
	}
	lines := []Line{
		{Name: "8.6", Started: "2026-12-16", Latest: "8.6.0", Updated: "2026-12-16"},
		{Name: "8.5", Started: "2025-11-20", Latest: "8.5.14", Updated: "2026-12-17", Ends: "2029-12-31"},
		{Name: "8.4", Started: "2024-11-21", Latest: "8.4.28", Updated: "2026-12-01", Ends: "2028-12-31"},
		{Name: "5.6", Started: "2014-08-28", Latest: "5.6.40", Updated: "2019-01-10", Ended: true},
	}
	if !reflect.DeepEqual(n.Versions["PHP"], lines) {
		t.Errorf("got  %+v\nwant %+v", n.Versions["PHP"], lines)
	}

	// Shortly after midnight: there is no file for the new day, and the one of yesterday
	// has more than before. One problem has a new title, another one is withdrawn.
	next := web{
		"/news.json":           marshal(t, n),
		endOfDay("2026-12-16"): packed(t),
		endOfDay("2026-12-17"): packed(t, cve("CVE-2026-10001", "PUBLISHED", "2026-12-17", "PHP Group", "PHP", "better title"),
			cve("CVE-2026-10003", "REJECTED", "2026-12-02", "", "", ""), cve("CVE-2026-10005", "PUBLISHED", "2026-12-17", "PHP Group", "PHP", "late")),
		"/end/php.md": nil,
	}
	n, warnings, err := next.find(t, "2026-12-18 00:17")
	if err != nil {
		t.Fatal(err)
	}
	if got := ids(n); got != "10001 better title, 10005 late" {
		t.Errorf("after midnight, got %s", got)
	}
	if !reflect.DeepEqual(n.Versions["PHP"], lines) || len(warnings) == 0 {
		t.Error("without the source, the old versions must stay, with a warning")
	}

	// An hour later: the file of yesterday is ready only now. The CVE list can't be reached
	// for today, so the next search must start there again.
	last := web{
		"/news.json":               marshal(t, n),
		endOfDay("2026-12-17"):     packed(t, cve("CVE-2026-10006", "PUBLISHED", "2026-12-17", "PHP Group", "PHP", "last hour")),
		hourly("2026-12-18", "01"): nil,
	}
	n, _, err = last.find(t, "2026-12-18 01:17")
	if err != nil {
		t.Fatal(err)
	}
	if got := ids(n); got != "10001 better title, 10005 late, 10006 last hour" {
		t.Errorf("an hour later, got %s", got)
	}
	if got := n.Checked.Format("2006-01-02 15:04"); got != "2026-12-18 00:00" {
		t.Errorf("it was checked until %s, want the start of the missing day", got)
	}

	if n, _, err := (web{}).find(t, "2026-12-18 01:17"); err == nil {
		t.Errorf("got %+v without any source", n)
	}
}

func marshal(t *testing.T, n *News) []byte {
	t.Helper()
	data, err := json.Marshal(n)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestOtherSources(t *testing.T) {
	now := time.Date(2026, 12, 17, 0, 0, 0, 0, time.UTC)
	npm := `{"time":{"created":"2020-01-01T00:00:00Z","7.0.0":"2025-06-24T00:00:00Z","7.3.8":"2026-11-30T00:00:00Z","6.0.0":"2024-11-26T00:00:00Z",
		"6.1.0":"2025-02-05T00:00:00Z","8.0.0":"2026-03-12T00:00:00Z","8.4.6":"2026-12-10T00:00:00Z","9.0.0-beta.1":"2026-12-11T00:00:00Z"}}`
	got, err := readNPM([]byte(npm), now)
	want := []Line{
		{Name: "8", Started: "2026-03-12", Latest: "8.4.6", Updated: "2026-12-10"},
		{Name: "7", Started: "2025-06-24", Latest: "7.3.8", Updated: "2026-11-30"},
		{Name: "6", Started: "2024-11-26", Latest: "6.1.0", Updated: "2025-02-05", Ended: true},
	}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("npm: got %+v %v", got, err)
	}

	flutter := `{"releases":[{"version":"3.51.0-0.1.pre","channel":"beta","release_date":"2026-12-12T00:00:00Z"},
		{"version":"3.50.4","channel":"stable","release_date":"2026-12-11T00:00:00Z"},{"version":"3.50.0","channel":"stable","release_date":"2026-11-11T00:00:00Z"}]}`
	got, err = readFlutter([]byte(flutter), now)
	want = []Line{{Name: "3.50", Started: "2026-11-11", Latest: "3.50.4", Updated: "2026-12-11"}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("Flutter: got %+v %v", got, err)
	}
}

func TestShort(t *testing.T) {
	got := short("a\n b  " + strings.Repeat("wörter ", 40))
	if !strings.HasPrefix(got, "a b wörter") || !strings.HasSuffix(got, "wörter …") || len([]rune(got)) > 142 {
		t.Errorf("got %q", got)
	}
}
