package packages

import (
	"archive/zip"
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

// zipped makes a ZIP file like the ones of OSV.dev, with a file for each record.
func zipped(t *testing.T, records ...string) []byte {
	t.Helper()
	var out bytes.Buffer
	w := zip.NewWriter(&out)
	for i, r := range records {
		f, err := w.Create(fmt.Sprintf("GHSA-%d.json", i))
		if err != nil {
			t.Fatal(err)
		}
		f.Write([]byte(r))
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

// downloads plays the place where OSV.dev and Packagist offer everything they know.
type downloads struct {
	files map[string][]byte // address → content
	from  time.Time
	asked []string
}

func (d *downloads) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	d.asked = append(d.asked, r.Method+" "+r.URL.String())
	data, ok := d.files[r.URL.String()]
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	if !d.from.IsZero() {
		w.Header().Set("Last-Modified", d.from.UTC().Format(http.TimeFormat))
	}
	w.Write(data)
}

// save downloads the problems of these ecosystems into a file.
func (d *downloads) save(t *testing.T, file string, ecosystems ...string) error {
	t.Helper()
	server := httptest.NewServer(d)
	defer server.Close()
	return DownloadOffline(Sources{Packagist: server.URL, Downloads: server.URL}, file, ecosystems, func(string) {})
}

func offline(t *testing.T, file string) *Offline {
	t.Helper()
	o, err := OpenOffline(file)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { o.Close() })
	return o
}

// TestOfflineIsTheSame gives the same records to both ways.
func TestOfflineIsTheSame(t *testing.T) {
	lodash := []string{osvRecord("GHSA-low", ``, "LOW", "npm", "lodash", "0", "4.17.19"), osvRecord("GHSA-high", `"CVE-1"`, "HIGH", "npm", "lodash", "4.0.0", "4.17.21")}
	later := osvRecord("GHSA-later", ``, "LOW", "npm", "lodash", "4.17.20", "4.17.22") // not in the installed version
	django := []string{osvRecord("GHSA-critical", `"CVE-2"`, "CRITICAL", "PyPI", "Django", "3.2", "3.2.13"), osvRecord("PYSEC-1", `"CVE-2", "GHSA-critical"`, "", "PyPI", "Django", "3.2", "3.2.13")}
	twig := osvRecord("GHSA-twig", `"CVE-3"`, "HIGH", "Packagist", "twig/twig", "1.0.0", "1.44.8")
	const php = `{"advisories": {"twig/twig": [{"advisoryId": "PKSA-1", "title": "Sandbox", "cve": "CVE-3", "affectedVersions": ">=1.0.0,<1.44.8", "severity": "high", "link": "https://example.com", "sources": []},
		{"advisoryId": "PKSA-2", "title": "New", "affectedVersions": ">=1.0.0,<1.44.9", "severity": "low", "link": "https://example.com", "sources": []}], "other/one": []}}`
	online := &lists{
		osv: map[string]string{
			"npm lodash 4.17.15":        strings.Join(lodash, ","),
			"npm lodash 4.17.21":        later,
			"PyPI django 3.2.0":         strings.Join(django, ","),
			"Packagist twig/twig 1.0.0": twig,
		},
		packagist: strings.TrimSuffix(strings.TrimPrefix(php, `{"advisories": `), "}"),
	}
	list := []Package{
		{Ecosystem: "npm", Name: "fine", Version: "1.0.0"},
		{Ecosystem: "npm", Name: "lodash", Version: "4.17.15"},
		{Ecosystem: "PyPI", Name: "django", Version: "3.2.0"},
		{Ecosystem: "Packagist", Name: "twig/twig", Version: "1.0.0"},
	}
	want, err := online.ask(t, list...)
	if err != nil {
		t.Fatal(err)
	}
	if len(want) != 3 || want[1].UpdateTo != "4.17.22" && want[0].UpdateTo != "4.17.22" && want[2].UpdateTo != "4.17.22" {
		t.Fatalf("the test needs a suggestion with a later problem, got %+v", want)
	}

	d := &downloads{files: map[string][]byte{
		"/npm/all.zip":       zipped(t, append(lodash, later, `{"id": "GHSA-x", "withdrawn": "2026-01-01T00:00:00Z", "affected": [{"package": {"name": "fine", "ecosystem": "npm"}, "versions": ["1.0.0"]}]}`)...),
		"/PyPI/all.zip":      zipped(t, django...),
		"/Packagist/all.zip": zipped(t, twig),
		"/api/security-advisories/?updatedSince=0": []byte(php),
	}}
	file := filepath.Join(t.TempDir(), "problems.zip")
	if err := d.save(t, file, "npm", "PyPI", "Packagist"); err != nil {
		t.Fatal(err)
	}
	got, err := offline(t, file).Ask(list)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("error %v\n got %+v\nwant %+v", err, got, want)
	}
	if slices.ContainsFunc(d.asked, func(a string) bool { return !strings.HasPrefix(a, "GET /") || strings.Contains(a, "lodash") }) {
		t.Errorf("it should only download, but asked %q", d.asked)
	}
}

func TestOfflineVersions(t *testing.T) {
	const ranges = `{"id": "GHSA-1", "affected": [{"package": {"name": %q, "ecosystem": %q}, "versions": [%s], "ranges": [%s]}]}`
	events := func(kind, list string) string { return fmt.Sprintf(`{"type": %q, "events": [%s]}`, kind, list) }
	for _, tt := range []struct {
		name     string
		p        Package
		versions string
		ranges   string
		want     bool
	}{
		{"in the list", Package{Ecosystem: "npm", Name: "a", Version: "1.0.0"}, `"0.9.0", "1.0.0"`, "", true},
		{"not in the list", Package{Ecosystem: "npm", Name: "a", Version: "1.0.1"}, `"0.9.0", "1.0.0"`, "", false},
		{"in a range", Package{Ecosystem: "npm", Name: "a", Version: "1.5.0"}, "", events("SEMVER", `{"introduced": "1.0.0"}, {"fixed": "2.0.0"}`), true},
		{"the fix", Package{Ecosystem: "npm", Name: "a", Version: "2.0.0"}, "", events("SEMVER", `{"introduced": "1.0.0"}, {"fixed": "2.0.0"}`), false},
		{"in the second range", Package{Ecosystem: "npm", Name: "a", Version: "3.1.0"}, "", events("SEMVER", `{"introduced": "0"}, {"fixed": "2.0.0"}, {"introduced": "3.0.0"}, {"last_affected": "3.1.0"}`), true},
		{"before the first version", Package{Ecosystem: "npm", Name: "a", Version: "0.0.0-beta.1"}, "", events("SEMVER", `{"introduced": "0"}`), true},
		{"Go has a v", Package{Ecosystem: "Go", Name: "a.com/b", Version: "v1.2.0"}, "", events("SEMVER", `{"introduced": "0"}, {"fixed": "1.2.1"}`), true},
		{"Go, in the list", Package{Ecosystem: "Go", Name: "a.com/b", Version: "v1.2.0"}, `"1.2.0"`, "", true},
		{"a short version in the list", Package{Ecosystem: "crates.io", Name: "a", Version: "0.20.0"}, `"0.20"`, "", true},
		{"a longer version in the list", Package{Ecosystem: "PyPI", Name: "a", Version: "1.0"}, `"1.0.0"`, "", true},
		{"another word", Package{Ecosystem: "npm", Name: "a", Version: "1.0.0-foo"}, `"1.0.0-bar", "1.0.0", "1.0.0.1"`, "", false},
		{"only commits", Package{Ecosystem: "PyPI", Name: "foo-bar", Version: "1.0"}, "", events("GIT", `{"introduced": "0"}`), false},
	} {
		name := tt.p.Name
		record := fmt.Sprintf(ranges, name, tt.p.Ecosystem, tt.versions, tt.ranges)
		d := &downloads{files: map[string][]byte{"/" + tt.p.Ecosystem + "/all.zip": zipped(t, record)}}
		file := filepath.Join(t.TempDir(), "problems.zip")
		if err := d.save(t, file, tt.p.Ecosystem); err != nil {
			t.Fatal(err)
		}
		got, err := offline(t, file).Ask([]Package{tt.p})
		if err != nil || (len(got) == 1) != tt.want {
			t.Errorf("%s: got %+v, error %v", tt.name, got, err)
		}
	}
}

func TestOfflineAge(t *testing.T) {
	now := time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)
	npm := []Package{{Ecosystem: "npm", Name: "a", Version: "1.0.0"}}
	for days, want := range map[int]bool{0: false, 6: false, 8: true} {
		d := &downloads{from: now.AddDate(0, 0, -days), files: map[string][]byte{"/npm/all.zip": zipped(t, "{}")}}
		file := filepath.Join(t.TempDir(), "problems.zip")
		if err := d.save(t, file, "npm"); err != nil {
			t.Fatal(err)
		}
		if from, old := offline(t, file).Old(npm, now); old != want || !from.Equal(now.AddDate(0, 0, -days)) {
			t.Errorf("%d days: old is %v, from %v", days, old, from)
		}
	}
}

func TestOfflineMistakes(t *testing.T) {
	folder := t.TempDir()
	file := filepath.Join(folder, "problems.zip")
	good := zipped(t, "{}")
	d := &downloads{files: map[string][]byte{"/npm/all.zip": good}}
	if err := d.save(t, file, "npm"); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}

	// A download that fails must not harm the old file, or leave something behind.
	for name, data := range map[string][]byte{"cut off": good[:len(good)-30], "a web page": []byte("<html>"), "empty": zipped(t), "missing": nil} {
		d := &downloads{files: map[string][]byte{"/npm/all.zip": data}}
		if data == nil {
			d.files = nil
		}
		if err := d.save(t, file, "npm"); err == nil || !strings.Contains(err.Error(), "try again") {
			t.Errorf("%s: got error %v", name, err)
		}
		if now, _ := os.ReadFile(file); !bytes.Equal(now, before) {
			t.Errorf("%s: the old file is another one now", name)
		}
	}
	if files, _ := os.ReadDir(folder); len(files) != 1 {
		t.Errorf("a file was left behind: %v", files)
	}

	// Not checked is never fine.
	if _, err := offline(t, file).Ask([]Package{{Ecosystem: "PyPI", Name: "a", Version: "1"}}); err == nil || !strings.Contains(err.Error(), "no known problems of PyPI") {
		t.Errorf("another ecosystem: got error %v", err)
	}
	broken := &downloads{files: map[string][]byte{"/npm/all.zip": zipped(t, `{"affected": [{"package": {"name": "a"`)}}
	if err := broken.save(t, filepath.Join(folder, "broken.zip"), "npm"); err != nil {
		t.Fatal(err)
	}
	if _, err := offline(t, filepath.Join(folder, "broken.zip")).Ask([]Package{{Ecosystem: "npm", Name: "a", Version: "1"}}); err == nil || !strings.Contains(err.Error(), "damaged") {
		t.Errorf("a broken record: got error %v", err)
	}
	os.WriteFile(filepath.Join(folder, "text.zip"), []byte("text"), 0o644)
	for name, want := range map[string]string{"nope.zip": "--download-db", "text.zip": "damaged"} {
		if _, err := OpenOffline(filepath.Join(folder, name)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got error %v", name, err)
		}
	}
	if len(Ecosystems()) != 5 {
		t.Errorf("got the ecosystems %v", Ecosystems())
	}
}
