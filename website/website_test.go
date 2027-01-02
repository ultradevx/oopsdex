package main

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"html"
	"image/png"
	"io"
	"io/fs"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

const testURL = "https://example.com/oopsdex/"

func buildSite(t *testing.T) (*site, map[string][]byte) {
	t.Helper()
	s, err := load(os.DirFS(".."), testURL)
	if err != nil {
		t.Fatal(err)
	}
	files, err := s.build()
	if err != nil {
		t.Fatal(err)
	}
	return s, files
}

var (
	link = regexp.MustCompile(`(?:href|src)="([^"]+)"`)
	id   = regexp.MustCompile(` id="([^"]+)"`)
)

// TestLinks checks that every link inside the website leads to a page that exists.
func TestLinks(t *testing.T) {
	_, files := buildSite(t)
	for name, data := range files {
		if path.Ext(name) != ".html" {
			continue
		}
		for _, m := range link.FindAllStringSubmatch(string(data), -1) {
			target, anchor, _ := strings.Cut(m[1], "#")
			target, _, _ = strings.Cut(target, "?") // like "?v=1a2b3c4d" or "?find=laravel"
			file, ours := strings.CutPrefix(target, testURL)
			switch {
			case ours:
			case strings.HasPrefix(target, "https://"), target == "mailto:support@oopsdex.com": // our only one
				continue
			case target == "":
				file = name
			case name == "404.html":
				t.Errorf("404.html needs full links, not %s", m[1])
				continue
			default:
				file = path.Join(path.Dir(name), target)
			}
			if target == testURL || strings.HasSuffix(target, "/") {
				file = path.Join(file, "index.html")
			}
			page, ok := files[file]
			if !ok {
				t.Errorf("%s links to %s, which doesn't exist", name, m[1])
				continue
			}
			if anchor != "" && !strings.Contains(string(page), ` id="`+anchor+`"`) {
				t.Errorf("%s links to %s, but the page has no such part", name, m[1])
			}
		}
		seen := map[string]bool{}
		for _, m := range id.FindAllStringSubmatch(string(data), -1) {
			if seen[m[1]] {
				t.Errorf("%s has the id %q twice", name, m[1])
			}
			seen[m[1]] = true
		}
	}
}

// TestEntries checks that every handbook entry has a page and a good title.
func TestEntries(t *testing.T) {
	s, files := buildSite(t)
	for _, name := range []string{"data/oopsdex.json", "data/oopsdex.json.sha256", "data/oopsdex.schema.json"} {
		if len(files[name]) == 0 {
			t.Errorf("the website has no %s, the data for other tools", name)
		}
	}
	titles := map[string]string{}
	for _, e := range append(append([]entry{}, s.Errors...), s.Checks...) {
		page := string(files[e.Path+"/index.html"])
		if !strings.Contains(page, "<h1>") || !strings.Contains(page, "<h2>Fix</h2>") {
			t.Errorf("%s has no complete page", e.Path)
		}
		title := page[strings.Index(page, "<title>"):strings.Index(page, "</title>")]
		if other, ok := titles[title]; ok {
			t.Errorf("%s and %s have the same title: %s", e.Path, other, title)
		}
		titles[title] = e.Path
		if !strings.Contains(e.Example, e.Message) {
			t.Errorf("%s: the message isn't part of the example", e.Path)
		}
		for _, html := range []string{string(e.Why), string(e.Fix)} {
			checkTags(t, e.Path, html)
			if strings.Contains(html, "`") {
				t.Errorf("%s: a ` is left in %s", e.Path, html)
			}
		}
	}
}

// TestExampleLinks checks that every security check links its example files, and that they exist.
func TestExampleLinks(t *testing.T) {
	const start = `<a href="https://github.com/ultradevx/oopsdex/blob/main/`
	s, files := buildSite(t)
	for _, c := range s.Checks {
		page := string(files[c.Path+"/index.html"])
		if len(c.Examples) == 0 {
			t.Errorf("%s has no example. Add a file to examples/%s", c.Path, path.Dir(c.Path))
		}
		for _, file := range c.Examples {
			if !strings.Contains(page, start+"examples/security/"+file+`">`+c.ExampleName(file)+"</a>") {
				t.Errorf("%s doesn't link to its example %s", c.Path, file)
			}
			if _, err := fs.Stat(s.files, "examples/security/"+file); err != nil {
				t.Error(err)
			}
		}
	}
	for _, e := range s.Errors {
		if strings.Contains(string(files[e.Path+"/index.html"]), "examples/security/") {
			t.Errorf("%s is an error, and errors have no example file", e.Path)
		}
	}
	names := func(id string) (names []string) {
		for _, c := range s.Checks {
			if c.Path == id {
				for _, file := range c.Examples {
					names = append(names, c.ExampleName(file))
				}
			}
		}
		return names
	}
	if got := names("security/python/sql-injection"); !slices.Contains(got, "sql-injection.py") || !slices.Contains(got, "sql-injection.fastapi.py") {
		t.Errorf("a check with two examples links %q", got)
	}
	if got := names("security/php/laravel/debug-mode-on"); !slices.Equal(got, []string{"config/app.php"}) {
		t.Errorf("a check for a special file name links %q", got)
	}
}

// TestSearchData checks what search engines read about the entries, on every page of one.
func TestSearchData(t *testing.T) {
	const start, end = `<script type="application/ld+json">`, "</script>"
	type item struct {
		Type     string `json:"@type"`
		Position int
		Name     string
		Item     string
	}
	s, files := buildSite(t)
	entries := map[string]bool{}
	for _, e := range append(append([]entry{}, s.Errors...), s.Checks...) {
		entries[e.Path+"/index.html"] = true
	}
	for name, data := range files {
		_, rest, ok := strings.Cut(string(data), start)
		if path.Ext(name) != ".html" || !ok || name == "index.html" { // TestSearchEngines looks at the home page
			continue
		}
		text, _, _ := strings.Cut(rest, end)
		if !entries[name] { // it only says which picture is ours, see TestSharedLinks
			if !json.Valid([]byte(text)) {
				t.Errorf("%s: a search engine can't read %s", name, text)
			}
			continue
		}
		var got struct {
			Context string `json:"@context"`
			Graph   []struct {
				item
				Items                                         []item `json:"itemListElement"`
				Headline, Description, URL, Image, InLanguage string
			} `json:"@graph"`
		}
		if err := json.Unmarshal([]byte(text), &got); err != nil || got.Context != "https://schema.org" || len(got.Graph) != 2 {
			t.Errorf("%s: %v in %s", name, err, text)
			continue
		}
		crumbs, article := got.Graph[0].Items, got.Graph[1]
		for i, c := range crumbs {
			if c.Type != "ListItem" || c.Position != i+1 || c.Name == "" || !strings.HasPrefix(c.Item, testURL) {
				t.Errorf("%s: part %d of the path is %+v", name, i+1, c)
			}
		}
		page := testURL + strings.TrimSuffix(name, "index.html")
		if last := crumbs[len(crumbs)-1]; last.Item != page || last.Name != article.Headline || article.URL != page || article.Description == "" {
			t.Errorf("%s: the path ends with %+v, and the article is %+v", name, last, article)
		}
	}

	for _, e := range append(append([]entry{}, s.Errors...), s.Checks...) {
		if !strings.Contains(string(files[e.Path+"/index.html"]), start) {
			t.Errorf("%s has no data for search engines", e.Path)
		}
	}
	page := string(files["errors/php/laravel/missing-app-key/index.html"])
	for _, want := range []string{`"BreadcrumbList"`, `"TechArticle"`, `"headline":"Laravel has no application key"`,
		`"item":"https://example.com/oopsdex/errors/#php/laravel","name":"Laravel","position":3`} {
		if !strings.Contains(strings.ReplaceAll(page, `\/`, "/"), want) {
			t.Errorf("the page of the missing key has no %s", want)
		}
	}
}

// checkTags checks that every tag is closed in the right order.
func checkTags(t *testing.T, name, html string) {
	t.Helper()
	dec := xml.NewDecoder(strings.NewReader("<all>" + html + "</all>"))
	for {
		if _, err := dec.Token(); err == io.EOF {
			return
		} else if err != nil {
			t.Errorf("%s: %v in %s", name, err, html)
			return
		}
	}
}

// TestSitemap checks that search engines find every page, and only pages that exist.
func TestSitemap(t *testing.T) {
	_, files := buildSite(t)
	var list struct {
		URLs []string `xml:"url>loc"`
	}
	if err := xml.Unmarshal(files["sitemap.xml"], &list); err != nil {
		t.Fatal(err)
	}
	pages := map[string]bool{}
	for name := range files {
		if path.Base(name) == "index.html" {
			pages[testURL+strings.TrimSuffix(name, "index.html")] = true
		}
	}
	for _, u := range list.URLs {
		if !pages[u] {
			t.Errorf("%s is in the sitemap twice or doesn't exist", u)
		}
		delete(pages, u)
	}
	for u := range pages {
		t.Errorf("%s is missing in the sitemap", u)
	}
}

// TestSearchEngines checks that Google finds our logo, our name and the list of pages.
func TestSearchEngines(t *testing.T) {
	_, files := buildSite(t)
	home := string(files["index.html"])
	for _, name := range []string{"favicon.ico", "icon.png", "logo.svg", "apple-touch-icon.png"} {
		if len(files[name]) == 0 || !strings.Contains(home, `href="./`+name+`"`) {
			t.Errorf("%s is missing", name)
		}
	}
	logo := testURL + "oopsdex-logo.png"
	if !strings.Contains(strings.ReplaceAll(home, `\/`, "/"), `"@type": "WebSite", "name": "Oopsdex", "url": "`+testURL+`", "image": "`+logo+`"}`) {
		t.Error("the home page doesn't say the name of the website and its logo")
	}
	if !strings.Contains(string(files["sitemap.xml"]), "<url><loc>"+testURL+"</loc><image:image><image:loc>"+logo+"</image:loc>") {
		t.Error("the sitemap doesn't have the logo")
	}
	// Google shows small pictures blurry.
	if c, err := png.DecodeConfig(bytes.NewReader(files["oopsdex-logo.png"])); err != nil || c.Width < 1200 || c.Width != c.Height {
		t.Errorf("the big logo is %d x %d: %v", c.Width, c.Height, err)
	}
	if !strings.Contains(string(files["robots.txt"]), "Sitemap: "+testURL+"sitemap.xml\n") {
		t.Errorf("robots.txt: %s", files["robots.txt"])
	}
}

// TestSharedLinks checks what other websites show for a link to ours.
func TestSharedLinks(t *testing.T) {
	_, files := buildSite(t)
	page := string(files["errors/php/laravel/missing-app-key/index.html"])
	for _, want := range []string{
		`property="og:title" content="No application encryption key has been specified"`,
		`property="og:url" content="` + testURL + `errors/php/laravel/missing-app-key/"`,
		`property="og:image" content="` + testURL + `errors/php/laravel/missing-app-key/share.png"`,
		`property="og:image:alt" content="Oopsie, a face with raised eyebrows, next to the words: `,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the page has no %s", want)
		}
	}
	for _, name := range []string{"preview.png", "google.png", "errors/php/laravel/missing-app-key/share.png"} {
		if len(files[name]) == 0 {
			t.Errorf("%s is missing", name)
		}
	}
	if !strings.Contains(string(files["index.html"]), `property="og:image" content="`+testURL+`preview.png"`) {
		t.Error("the start page must keep the picture of the website")
	}
	// Google chooses its own picture of a page if nothing says which one is ours.
	for name, picture := range map[string]bool{"index.html": true, "install/index.html": true, "errors/php/laravel/missing-app-key/index.html": false} {
		page := strings.ReplaceAll(string(files[name]), `\/`, "/")
		if !strings.Contains(page, `name="robots" content="max-image-preview:large"`) {
			t.Errorf("%s doesn't allow a large picture", name)
		}
		if strings.Contains(page, `"primaryImageOfPage": {"@type": "ImageObject", "url": "`+testURL+`google.png"`) != picture {
			t.Errorf("%s has the wrong picture for Google", name)
		}
	}
	if strings.Contains(string(files["404.html"]), "og:") {
		t.Error("404.html must not look like a page to share")
	}
}

// TestFileVersion checks that a new version of the website never uses files that a browser kept
// from the old one.
func TestFileVersion(t *testing.T) {
	_, files := buildSite(t)
	_, rest, _ := strings.Cut(string(files["index.html"]), "style.css?v=")
	version, _, _ := strings.Cut(rest, `"`)
	if len(version) != 8 {
		t.Fatalf("the start page asks for style.css with the version %q", version)
	}
	for name, data := range files {
		var want []string
		switch {
		case path.Ext(name) == ".html":
			want = []string{"style.css", "look.js", "page.js"}
		case name == "page.js":
			want = []string{"search.js", "search.json", "log.js"}
		case name == "check/report.js":
			want = []string{"files.js", "program.js"}
		case name == "check/log.js":
			want = []string{"program.js", "texts.js"}
		case name == "check/program.js":
			want = []string{"worker.js"}
		case name == "check/worker.js":
			want = []string{"files.js", "run.js", "data.json", "cause.json", "program.wasm.gz"}
		case name == "check/run.js":
			want = []string{"files.js", "wasm_exec.js"}
		}
		for _, file := range want {
			if !strings.Contains(string(data), file+"?v="+version+`"`) {
				t.Errorf("%s asks for %s without the version", name, file)
			}
		}
	}

	// The search goes through every list. A check for YAML has no patterns, but its list must be there.
	if strings.Contains(string(files["search.json"]), ":null") {
		t.Error("search.json has null in place of a list")
	}

	files["style.css"] = append(files["style.css"], "body { color: red }"...)
	files["index.html"] = []byte(`<link href="style.css">`)
	addVersion(files)
	if strings.Contains(string(files["index.html"]), version) {
		t.Error("the version stays the same after a change")
	}
}

// TestLists checks that every language and every entry can be reached from a list, and
// that the menu shows where the reader is.
func TestLists(t *testing.T) {
	s, files := buildSite(t)
	for name, entries := range map[string][]entry{"errors": s.Errors, "security": s.Checks} {
		page := string(files[name+"/index.html"])
		for _, g := range groups(entries) {
			sum := 0
			for _, part := range append([]group{g}, g.Parts...) {
				link := fmt.Sprintf(`<span>%s</span> <b>%d</b></a>`, part.Title, len(part.Entries))
				if part.ID != g.ID && (!strings.Contains(page, link) || !strings.Contains(page, ` id="`+part.ID+`"`)) {
					t.Errorf("%s: %s is missing", name, part.ID)
				}
			}
			for _, part := range g.Parts {
				sum += len(part.Entries)
			}
			link := fmt.Sprintf(`<span>%s</span> <b>%d</b></a>`, g.Title, len(g.Entries))
			if !strings.Contains(page, link) || !strings.Contains(page, `<section id="`+g.ID+`">`) || sum != len(g.Entries) {
				t.Errorf("%s: the language %s is missing, or not all of its entries are there", name, g.Title)
			}
		}
		for _, e := range entries {
			if !strings.Contains(page, `<li><a href="../`+e.Path+`/">`) {
				t.Errorf("%s: no link to %s", name, e.Path)
			}
		}
		for _, p := range []string{name + "/", entries[0].Path + "/"} {
			if html := string(files[p+"index.html"]); !strings.Contains(html, name+`/" aria-current="page">`) || strings.Count(html, `aria-current="page"`) != 1 {
				t.Errorf("%s: the menu doesn't show that this page belongs to %s", p, name)
			}
		}
	}
}

// TestLogos checks that every logo can be used, and that a folder without one gets a neutral one.
func TestLogos(t *testing.T) {
	files, err := logoFiles.ReadDir("logos")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if logo(strings.TrimSuffix(f.Name(), ".svg")) == "" {
			t.Errorf("logos/%s: the first tags must be <svg …><title>…</title>", f.Name())
		}
	}
	if got := logo("a-new-folder"); got == "" || got != logo("other") {
		t.Errorf("a folder without a logo got %q", got)
	}
}

// TestDownloads checks that the install page offers every file that a release has.
func TestDownloads(t *testing.T) {
	s, _ := buildSite(t)
	s.Version = "v9.8.7"
	files, err := s.build()
	if err != nil {
		t.Fatal(err)
	}
	page := string(files["install/index.html"])
	if !strings.Contains(page, s.Version) {
		t.Error("the page doesn't show the version")
	}
	script, err := os.ReadFile("../scripts/build-release.sh")
	if err != nil {
		t.Fatal(err)
	}
	built := regexp.MustCompile(`(windows|darwin|linux)/(amd64|arm64)`).FindAllStringSubmatch(string(script), -1)
	if len(built) == 0 {
		t.Fatal("can't find the systems in build-release.sh")
	}
	for _, b := range built {
		file := "oopsdex_" + b[1] + "_" + b[2]
		if b[1] == "windows" {
			file += ".exe"
		}
		if !strings.Contains(page, `href="`+newest+file+`"`) {
			t.Errorf("there is no button for %s", file)
		}
	}
	// Another user of the computer could take a fixed name in /tmp first.
	if start := `tmp=$(mktemp) &amp;&amp; curl -fL -o &#34;$tmp&#34; `; strings.Count(page, start) != 4 || strings.Contains(page, "/tmp/") {
		t.Error("the commands for macOS and Linux must download to a new file")
	}
	// The files for ARM have no place in the list of most people, but each one needs a link.
	for _, file := range []string{"Oopsdex-setup-arm64.exe", "oopsdex-app-arm64.deb", "oopsdex-app-arm64.rpm"} {
		if !strings.Contains(page, `href="`+newest+file+`"`) {
			t.Errorf("there is no link for %s", file)
		}
		names, err := os.ReadFile("../scripts/app-files.sh")
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Contains(strings.Fields(string(names)), file) {
			t.Errorf("a release has no file %s", file)
		}
	}
	for _, app := range appFiles {
		for _, name := range []string{"index.html", "install/index.html"} {
			if !strings.Contains(string(files[name]), `<a class="button" id="get-`+app.ID+`" aria-labelledby="get-`+app.ID+` for-`+app.ID+`" href="`+app.URL()+`">`) {
				t.Errorf("%s has no button for %s", name, app.File)
			}
		}
		// page.js takes this one on a computer with an ARM chip.
		if arm := app.ArmURL(); len(arm) > 1 && !strings.Contains(string(files["index.html"]), ` data-arm="`+arm+`"`) {
			t.Errorf("the start page doesn't know %s", arm)
		}
		if !slices.ContainsFunc(systems, func(s system) bool { return s.ID == app.System }) {
			t.Errorf("%s is for %q, which isn't a system", app.File, app.System)
		}
	}
	// page.js and style.css know the systems by their names.
	for _, system := range systems {
		if !strings.Contains(string(files["index.html"]), `<p class="get" data-system="`+system.ID+`"`) {
			t.Errorf("the start page has no buttons for %s", system.Name)
		}
		for _, name := range []string{"page.js", "style.css"} {
			if !strings.Contains(string(files[name]), `"`+system.ID+`"`) {
				t.Errorf("%s doesn't know %s", name, system.ID)
			}
		}
	}
}

// TestScript checks that the pages have every part that page.js asks for by its name.
func TestScript(t *testing.T) {
	_, files := buildSite(t)
	var pages strings.Builder
	for name, data := range files {
		if path.Ext(name) == ".html" {
			pages.Write(data)
		}
	}
	names := regexp.MustCompile(`getElementById\("([^"]+)"\)`).FindAllStringSubmatch(string(files["page.js"]), -1)
	if len(names) < 5 {
		t.Fatalf("found only %d names in page.js", len(names))
	}
	for _, m := range names {
		if !strings.Contains(pages.String(), ` id="`+m[1]+`"`) {
			t.Errorf("page.js asks for %q, but no page has it", m[1])
		}
	}
}

// TestLooks checks that the dark look is the same for a dark computer and for somebody who chose it, and
// that the light one has the same names. Otherwise a color is missing in one of them, and nobody notices.
func TestLooks(t *testing.T) {
	_, files := buildSite(t)
	style := string(files["style.css"])
	colors := func(start string) string {
		_, rest, ok := strings.Cut(style, start)
		list, _, _ := strings.Cut(rest, "}")
		if !ok {
			t.Fatalf("style.css has no %s", start)
		}
		return strings.Join(strings.Fields(regexp.MustCompile(`(?s)/\*.*?\*/`).ReplaceAllString(list, "")), " ")
	}
	names := func(list string) []string {
		found := regexp.MustCompile(`--[a-z-]+:`).FindAllString(list, -1)
		slices.Sort(found)
		return found
	}
	light, computer, chosen := colors("\n:root {"), colors(`:root:not([data-look="light"]) {`), colors("\n:root[data-look=\"dark\"] {")
	if computer != chosen {
		t.Errorf("the two lists of the dark look are different:\n%s\n%s", computer, chosen)
	}
	if got, want := names(chosen), names(light); len(want) < 20 || !slices.Equal(got, want) {
		t.Errorf("the dark look has %v, and the light one %v", got, want)
	}

	// The script has to run before the first picture of the page, so it can't be a module.
	for name, data := range files {
		if path.Ext(name) != ".html" {
			continue
		}
		page := string(data)
		script := regexp.MustCompile(`<script src="[^"]*look\.js\?v=[0-9a-f]+"></script>`).FindStringIndex(page)
		if script == nil || script[0] < strings.Index(page, `<meta name="color-scheme"`) || script[0] > strings.Index(page, "<body") {
			t.Errorf("%s must ask for look.js in its head, after the colors for the browser", name)
		}
		if strings.Count(page, `class="treats" href="`) != 1 {
			t.Errorf("%s needs the button for the tea at the top", name)
		}
	}
}

// TestNear checks the entries at the end of a page. They must help somebody with a similar error.
func TestNear(t *testing.T) {
	s, files := buildSite(t)
	for _, e := range append(append([]entry{}, s.Errors...), s.Checks...) {
		for _, n := range e.Near {
			if n.Path == e.Path || n.IsCheck() != e.IsCheck() {
				t.Errorf("%s leads to %s", e.Path, n.Path)
			}
		}
	}
	page := string(files["errors/docker/port-already-allocated/index.html"])
	_, near, _ := strings.Cut(page, "Not your error?")
	// Which one it is changes with every new Docker error, because those are similar too.
	if !strings.Contains(near, "/address-already-in-use/") && !strings.Contains(near, "/port-already-in-use/") {
		t.Error("the Docker error about a port doesn't lead to one about a busy port in another language")
	}
}

// TestSearch checks that the search at the top is on every page, and that a page has at most one larger one.
func TestSearch(t *testing.T) {
	_, files := buildSite(t)
	for name, data := range files {
		if path.Ext(name) != ".html" {
			continue
		}
		count := func(id string) int { return strings.Count(string(data), ` id="`+id+`"`) }
		if n := count("quick"); n != 1 {
			t.Errorf("%s has %d searches at the top, want 1", name, n)
		}
		if n := count("find") + count("text"); n > 1 {
			t.Errorf("%s has %d large searches", name, n)
		}
	}
}

func TestMarkdown(t *testing.T) {
	code := func(s string) string { return `<div class="code"><pre><code>` + s + "</code></pre></div>\n" }
	for _, tt := range []struct{ name, in, want string }{
		{"lines are joined", "One\ntwo.\n\nThree.", "<p>One two.</p>\n<p>Three.</p>\n"},
		{"code", "Use `a` and `b`.", "<p>Use <code>a</code> and <code>b</code>.</p>\n"},
		{"command at the end", "Run it: `go test`", "<p>Run it:</p>\n" + code("go test")},
		{"command on the next line", "Run it:\n`go test`", "<p>Run it:</p>\n" + code("go test")},
		{"names are not commands", "`cv2`: `opencv-python`", "<p><code>cv2</code>: <code>opencv-python</code></p>\n"},
		{"bold", "**Careful:** it deletes `**/*.js` in **this** and **that one**.", "<p><strong>Careful:</strong> it deletes <code>**/*.js</code> in <strong>this</strong> and <strong>that one</strong>.</p>\n"},
		{"stars stay stars", "2 ** 3 ** 4, and ** a **.", "<p>2 ** 3 ** 4, and ** a **.</p>\n"},
		{"HTML in bold stays text", "**<b onclick=x>**", "<p><strong>&lt;b onclick=x&gt;</strong></p>\n"},
		{"HTML stays text", "A <script> & `<b>`.", "<p>A &lt;script&gt; &amp; <code>&lt;b&gt;</code>.</p>\n"},
		{"list in a list", "1. One:\n   - a\n   - b\n2. Two\n   lines\n\nEnd.",
			"<ol><li><p>One:</p>\n<ul><li><p>a</p>\n</li>\n<li><p>b</p>\n</li></ul>\n</li>\n<li><p>Two lines</p>\n</li></ol>\n<p>End.</p>\n"},
		{"block in a list", "1. One\n   ```sh\n   a\n     b\n   ```\n2. Two",
			"<ol><li><p>One</p>\n" + code("a\n  b") + "</li>\n<li><p>Two</p>\n</li></ol>\n"},
	} {
		got := string(markdown(tt.in))
		if got != tt.want {
			t.Errorf("%s:\n got %q\nwant %q", tt.name, got, tt.want)
		}
		checkTags(t, tt.name, got)
	}
}

// withTests is the repository with another handbook/tested.json.
type withTests struct {
	fs.FS
	tests string
}

func (f withTests) Open(name string) (fs.File, error) {
	if name == handbook.TestsFile {
		return fstest.MapFS{name: {Data: []byte(f.tests)}}.Open(name)
	}
	return f.FS.Open(name)
}

// TestLabels checks what the pages say about the tests of a fix.
func TestLabels(t *testing.T) {
	const mixed, whole, none = "errors/js/node/openssl-unsupported", "security/python/eval", "errors/js/npm/eresolve"
	repo := os.DirFS("..")
	errs, err := handbook.LoadErrors(repo)
	if err != nil {
		t.Fatal(err)
	}
	fix := errs[slices.IndexFunc(errs, func(e handbook.Entry) bool { return "errors/"+e.ID == mixed })].Fix
	_, second, _ := strings.Cut(fix, "\n2. ")
	second, _, _ = strings.Cut(second, "\n3. ")
	s, err := load(withTests{repo, fmt.Sprintf(`{"js/node/openssl-unsupported": [{"steps": [2], "date": "2026-12-30", "with": ["Node.js 22.24.0", "a<b 1.0"], "mark": %q,
		"row": {"program": "Node.js", "works": ["18.0.0", "22.24.0"], "fails": ["17.9.1"]}}],
		"security/python/eval": [{"date": "2026-12-29", "with": ["Python 3.15.3"]}]}`, handbook.Mark("2. "+second))}, testURL)
	if err != nil {
		t.Fatal(err)
	}
	const evidence = `<a href="https://github.com/ultradevx/oopsdex/blob/main/labs/evidence/`
	pages := map[string]string{}
	for _, e := range slices.Concat(s.Errors, s.Checks) {
		if e.Path != mixed && e.Path != whole && e.Path != none {
			continue
		}
		data, err := render("entry.html", page{Site: s, Language: s.languages[0], Path: e.Path + "/", Root: "../", Home: "../", Title: e.Title, Entry: e})
		if err != nil {
			t.Fatal(err)
		}
		checkTags(t, e.Path, string(e.Fix))
		// Without the drawings, the text says it all.
		pages[e.Path] = regexp.MustCompile(`<svg.*?</svg>`).ReplaceAllString(string(data), "")
		if strings.Contains(e.search.Fix, "ested") {
			t.Errorf("the search finds the labels of %s: %s", e.Path, e.search.Fix)
		}
	}
	for path, wants := range map[string][]string{
		mixed: {
			`<code>npm install -D webpack@4.47</code></pre></div>` + "\n" + `<p class="ran">Fixed it on Linux on 30 Dec 2026, with Node.js 22.24.0, a&lt;b 1.0</p>` + "\n" +
				`<p class="ran"><span>Works with Node.js 18.0.0 and 22.24.0. <span class="fails">&#160;Doesn&#39;t work with 17.9.1.</span></span></p>` + "\n</li>",
			// Below the list with the systems, and not a part of its last item.
			"</li></ul>\n" + `<p class="not-ran">Not tested yet</p>` + "\n</li></ol>\n<p>The last way",
			`<span>1 of 3 steps ran on a real app. ` + evidence + `js/node/openssl-unsupported.md">See the test</a></span>`,
		},
		whole: {
			`<p class="ran">A part of this fix ran on Linux on 29 Dec 2026, with Python 3.15.3</p>`,
			`<span>A part of this fix ran on a real app. ` + evidence + `security/python/eval.md">See the test</a></span>`,
		},
		none: {
			`<p class="not-ran">Not tested on a real app yet</p>`,
			`<p>Not tested on a real app yet. <a href="https://github.com/ultradevx/oopsdex/blob/main/labs/README.md">Add a test</a></p>`,
		},
	} {
		for _, want := range wants {
			if !strings.Contains(pages[path], want) {
				t.Errorf("the page of %s has no\n%s\nin\n%s", path, want, pages[path])
			}
		}
	}
	if n := strings.Count(pages[mixed], `class="not-ran"`); n != 2 {
		t.Errorf("%s has %d steps without a test, want 2", mixed, n)
	}
}

// TestCheckPolicy is strict on purpose. The page check/ gets the code of other people, and this
// rule blocks requests to other websites. If you must change it, explain why in the pull request.
func TestCheckPolicy(t *testing.T) {
	_, files := buildSite(t)
	page := html.UnescapeString(string(files["check/index.html"]))
	policy := `<meta http-equiv="Content-Security-Policy" content="default-src 'none'; script-src 'self' 'wasm-unsafe-eval'; ` +
		`worker-src blob:; connect-src 'self' https://api.osv.dev https://packagist.org; ` +
		`style-src 'self'; img-src 'self'; media-src 'self'; font-src 'self'; base-uri 'none'; form-action 'none'">`
	before, _, ok := strings.Cut(page, policy)
	if !ok {
		t.Fatalf("the page doesn't have this rule:\n%s", policy)
	}
	for _, tag := range []string{"<script", "<link", "<img", "<body"} {
		if strings.Contains(before, tag) {
			t.Errorf("there is a %s before the rule, so it doesn't count for that", tag)
		}
	}
}

// TestPagePolicy checks that no page can send something to another website. The start page and the
// pages check/ and share/ have their own rule, because they also start a program. Only the page
// donate/ can send a name to our bot, and read the thank-you list there.
func TestPagePolicy(t *testing.T) {
	s, files := buildSite(t)
	home := map[string]bool{}
	for _, l := range s.languages {
		home[l.Folder()+"index.html"] = true
	}
	if strings.Contains(startPolicy, "http") || !strings.Contains(startPolicy, "connect-src 'self';") {
		t.Errorf("the start page can reach other websites: %s", startPolicy)
	}
	const bot = "https://mcp.oopsdex.com/tea"
	if strings.Replace(donatePolicy, " "+bot+" "+bot+"/look "+bot+"s", "", 1) != pagePolicy || !strings.Contains(string(files["tea.js"]), `"`+bot+`"`) ||
		!strings.Contains(string(files["teas.js"]), `"`+botTeas+`"`) || botTeas != bot+"s" {
		t.Errorf("donate/ must have the same rule as other pages, only with the address of our bot: %s", donatePolicy)
	}
	const server = "https://mcp.oopsdex.com/"
	if strings.Replace(oopsiePolicy, " "+server+"ask "+server+"mail", "", 1)+chatWindow != pagePolicy || !strings.Contains(string(files["oopsie.js"]), `"`+server+`ask"`) || !strings.Contains(string(files["oopsie.js"]), `"`+server+`mail"`) {
		t.Errorf("oopsie/ must have the same rule as other pages, only with the two addresses of our chat: %s", oopsiePolicy)
	}
	if strings.Contains(checkPolicy+sharePolicy+oopsiePolicy, "frame-src") {
		t.Error("check/ and share/ get the code and the logs of people, so the chat must not open in them")
	}
	const start = `<meta http-equiv="Content-Security-Policy" content="`
	for name, data := range files {
		if path.Ext(name) != ".html" {
			continue
		}
		want := pagePolicy
		switch { // also in the other languages, like es/check/
		case strings.HasSuffix(name, "check/index.html"):
			want = checkPolicy
		case strings.HasSuffix(name, "share/index.html"):
			want = sharePolicy
		case strings.HasSuffix(name, "donate/index.html"):
			want = donatePolicy
		case name == "oopsie/index.html":
			want = oopsiePolicy
		case home[name]:
			want = startPolicy
		}
		page := html.UnescapeString(string(data))
		before, _, ok := strings.Cut(page, start+want+`">`)
		if !ok || strings.Count(page, "Content-Security-Policy") != 1 {
			t.Errorf("%s doesn't have exactly this rule: %s", name, want)
		}
		for _, tag := range []string{"<script", "<link", "<img", "<body"} {
			if strings.Contains(before, tag) {
				t.Errorf("%s has a %s before the rule, so it doesn't count for that", name, tag)
			}
		}
		if button := strings.Contains(page, `oopsie/" data-window>`); button != strings.Contains(want, chatWindow) {
			t.Errorf("%s: the chat opens in a window: %v, but its rule says something else", name, button)
		}
		// The rule blocks these, so they would do nothing.
		for _, m := range blocked.FindAllString(string(data), -1) {
			t.Errorf("%s has %q, which its rule blocks. Put it into style.css or page.js", name, m)
		}
	}
}

var blocked = regexp.MustCompile(`<script(?:>| type="module">)|<style|<[^>]* (?:style|on[a-z]+)="`)

// TestTopicPages checks that each answer of Oopsie leads to a page that is there.
func TestTopicPages(t *testing.T) {
	s, files := buildSite(t)
	if len(s.topics) == 0 || len(files["oopsie.json"]) == 0 {
		t.Fatal("Oopsie knows nothing")
	}
	for _, topic := range s.topics {
		if topic.Page != "" && len(files[topic.Page+"index.html"]) == 0 {
			t.Errorf("handbook/%s.md: our website has no page %s", topic.ID, topic.Page)
		}
	}
}

// TestCheckPage checks that the page knows every security check, and that the example works.
func TestCheckPage(t *testing.T) {
	s, files := buildSite(t)
	page := string(files["check/index.html"])
	var data struct{ Handbook, Example map[string]string }
	if err := json.Unmarshal(files["check/data.json"], &data); err != nil {
		t.Fatal(err)
	}
	for _, c := range s.Checks {
		if !strings.Contains(page, `<template id="`+c.Path+`"`) {
			t.Errorf("the page doesn't explain %s", c.Path)
		}
		if data.Handbook["handbook/"+c.Path+".md"] == "" {
			t.Errorf("the program in the browser doesn't get %s", c.Path)
		}
	}
	for name, text := range data.Example {
		if strings.Contains(text, "{security/") {
			t.Errorf("%s in the example asks for a check that doesn't exist:\n%s", name, text)
		}
	}
	// The scripts of the page ask for each other by these names.
	for _, name := range []string{"report.js", "worker.js", "run.js", "files.js", "program.js", "log.js", "data.json", "cause.json"} {
		if len(files["check/"+name]) == 0 {
			t.Errorf("check/%s is missing", name)
		}
	}
}

func TestSitemapLastChange(t *testing.T) {
	day := time.Date(2026, 3, 4, 23, 0, 0, 0, time.UTC)
	got := string(sitemap([]string{"https://example.com/", "https://example.com/a/"},
		map[string]time.Time{"https://example.com/a/": day}))
	if !strings.Contains(got, "<url><loc>https://example.com/a/</loc><lastmod>2026-03-04T23:00:00Z</lastmod></url>") {
		t.Error("a page with a known day has no lastmod:", got)
	}
	if strings.Count(got, "<lastmod>") != 1 {
		t.Error("a page without a known day must have no lastmod:", got)
	}
}

// TestHelpPage checks the page that Claude's directory and our plugin lead to, if somebody needs help.
func TestHelpPage(t *testing.T) {
	_, files := buildSite(t)
	page := string(files["help/index.html"])
	for _, want := range []string{"<h1>Get help with Oopsdex</h1>", `href="https://discord.gg/KgAMnmDbje"`, `href="mailto:support@oopsdex.com"`, "/security/advisories/new", "https://mcp.oopsdex.com/mcp", `href="../privacy/"`, `href="../install/#ai"`} {
		if !strings.Contains(page, want) {
			t.Errorf("help/ has no %s", want)
		}
	}
	if !strings.Contains(string(files["sitemap.xml"]), "/help/</loc>") || !strings.Contains(string(files["ar/index.html"]), `href="../help/"`) {
		t.Error("nothing leads to help/")
	}
	plugin, err := os.ReadFile("../packaging/claude/.claude-plugin/plugin.json")
	if err != nil || !strings.Contains(string(plugin), `"supportUrl": "https://oopsdex.com/help/"`) {
		t.Error("the plugin for Claude doesn't lead to help/", err)
	}
}

// TestHackedPage checks the page for somebody who searches "is my computer hacked". It has the same answers as the app.
func TestHackedPage(t *testing.T) {
	_, files := buildSite(t)
	html := string(files["hacked/index.html"])
	if !strings.Contains(html, "<title>Is my computer hacked? The signs, and what to do now | Oopsdex</title>") || !strings.Contains(html, "<h1>Is my computer hacked?</h1>") {
		t.Error("hacked/ doesn't have the words that people search")
	}
	app, err := os.ReadFile("../app/internal/page/static/hacked.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, h := range (page{}).Happened() {
		if files[h.Path+"index.html"] == nil || !strings.Contains(html, `<a href="../`+h.Path+`">`+h.Says) {
			t.Errorf("%q leads to no guide", h.Says)
		}
		if !strings.Contains(string(app), `"`+h.Says+`"`) {
			t.Errorf("the app has other words than %q", h.Says)
		}
	}
	for about := range guideSearch {
		if files["guides/opened/"+about+"/index.html"] == nil {
			t.Errorf("there is a title for the guide %s, but no such guide", about)
		}
	}
	if !strings.Contains(string(files["sitemap.xml"]), "/hacked/</loc>") || !strings.Contains(string(files["index.html"]), `hacked/">Is my computer hacked?</a>`) {
		t.Error("nothing leads to hacked/")
	}
}
