package main

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/ultradevx/oopsdex/internal/check"
	payments "github.com/ultradevx/oopsdex/internal/gifts"
	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/news"
	"github.com/ultradevx/oopsdex/internal/packages"
)

//go:embed pages
var pageFiles embed.FS

//go:embed static
var staticFiles embed.FS

// site is everything the website shows.
type site struct {
	files    fs.FS  // the repository
	URL      string // where the website will be, with / at the end
	Errors   []entry
	Checks   []entry
	Updates  []updatePage     // what changes without an error, see updates.go
	Malware  []kindOfMalware  // every family, see malware.go
	Names    []family         // names that antivirus programs give to many things, see handbook/names
	guides   []guide          // help in steps, see guides.go
	topics   []handbook.Topic // what Oopsie knows, for the page oopsie/
	words    handbook.Words
	Version  string            // the newest release, if we asked GitHub
	People   []person          // everybody who helped, if we asked GitHub
	Tasks    []task            // the open tasks that ask for help, if we asked GitHub
	News     *news.News        // if we asked for them
	Teas     []tea             // the gifts, the newest first, if we asked the networks
	gifts    *payments.Gifts   // the same with what the next search needs
	Today    string            // the day of the build, like 2026-12-17
	Changed  string            // the day of the newest change in the handbook, if we asked Git
	Feed     bool              // whether there is a feed of the newest entries, see handbookFeed
	pictures map[string][]byte // of these people
	made     map[string]string // who made each commit
	program  map[string][]byte // what the page check/ runs, see buildProgram
	checks   []handbook.Check
	changed  map[string]time.Time // when each file of the handbook changed the last time, if we asked Git

	languages []*locale // English is the first one
}

// OpenTasks are the tasks of a kind that nobody works on yet, of these sizes, the newest
// first. The page contribute/ lists them.
func (s *site) OpenTasks(kind string, sizes ...string) []task {
	var list []task
	for _, t := range s.Tasks {
		if t.Kind == kind && !t.Taken && (len(sizes) == 0 || slices.Contains(sizes, t.Size)) {
			list = append(list, t)
		}
	}
	return s.calm(list)
}

// calm takes "New" away if a third or more of the open tasks are new: then it says nothing,
// and only makes the list loud.
func (s *site) calm(list []task) []task {
	open, fresh := 0, 0
	for _, t := range s.Tasks {
		if !t.Taken {
			open++
			if t.New {
				fresh++
			}
		}
	}
	if fresh*3 < open {
		return list
	}
	for i := range list {
		list[i].New = false
	}
	return list
}

// Board is every open task for the page contribute/: the code first, from easy to expert, then
// the security checks and the errors. Inside each group, the newest first.
func (s *site) Board() []task {
	group := func(t task) int {
		switch {
		case t.Kind == "code" && t.Level == "easy":
			return 0
		case t.Kind == "fix":
			return 1
		case t.Kind == "example":
			return 2
		case t.Kind == "code" && t.Level == "medium":
			return 3
		case t.Kind == "code" && t.Level == "hard":
			return 4
		case t.Kind == "code":
			return 5
		case t.Kind == "check":
			return 6
		}
		return 7
	}
	var list []task
	for _, t := range s.Tasks {
		if !t.Taken {
			list = append(list, t)
		}
	}
	slices.SortStableFunc(list, func(a, b task) int { return group(a) - group(b) })
	return s.calm(list)
}

// Few are the first of a list, so that a long one doesn't fill the page.
func (s *site) Few(list []task, most int) []task { return list[:min(len(list), most)] }

// TakenTasks says how many tasks somebody works on now.
func (s *site) TakenTasks() int {
	n := 0
	for _, t := range s.Tasks {
		if t.Taken {
			n++
		}
	}
	return n
}

// entry is the page of one error or one security check.
type entry struct {
	Path      string // like "errors/php/laravel/missing-app-key"
	Title     string
	Message   string // the part of an error that is always the same
	Example   string
	WhyTitle  string // "Cause" or "Risk"
	Why       template.HTML
	Fix       template.HTML
	Unsafe    []string // code that a security check finds
	Safe      []string
	Examples  []string // the files of a security check in examples/security/
	Links     []string
	Tests     []handbook.Test // what ran on a real app
	StepsRan  int             // how many steps of the fix ran in these tests
	Steps     int             // how many steps the fix has
	Summary   string          // for search engines
	Near      []entry
	Author    *person   // who added it, if we asked GitHub
	Added     time.Time // when, if we asked Git
	Changed   time.Time // the last time, if we asked Git
	matchText []string
	search    searchItem
}

// searchItem is what the search in bot/search.js needs to know about an entry.
type searchItem struct {
	ID     string   `json:"id"`
	Title  string   `json:"title"`
	Labels string   `json:"labels"`
	Match  []string `json:"match"`
	Found  []string `json:"found"`
	Why    string   `json:"why"`
	Fix    string   `json:"fix"`
}

// folder is one of the folders of an entry, like Laravel, with the list of its entries.
type folder struct{ Name, Link string }

// Folders are the folders of an entry. The list has a part for each language and framework.
func (e entry) Folders() []folder {
	parts := strings.Split(e.Path, "/")
	out := []folder{{map[bool]string{true: "Security", false: "Errors"}[e.IsCheck()], parts[0] + "/"}}
	for i, name := range parts[1 : len(parts)-1] {
		id := strings.Join(parts[1:min(i, 1)+2], "/")
		out = append(out, folder{handbook.FolderName(name), parts[0] + "/#" + id})
	}
	return out
}

// Labels are the names of an entry's folders, like PHP and Laravel.
func (e entry) Labels() []string {
	var out []string
	parts := strings.Split(e.Path, "/")
	for _, folder := range parts[1 : len(parts)-1] {
		out = append(out, handbook.FolderName(folder))
	}
	return out
}

// language is the folder of an entry in errors/ or security/, like "php".
func language(e entry) string { return strings.Split(e.Path, "/")[1] }

// IsCheck says whether it is a security check.
func (e entry) IsCheck() bool { return strings.HasPrefix(e.Path, "security/") }

func load(files fs.FS, url string) (*site, error) {
	errs, err := handbook.LoadErrors(files)
	if err != nil {
		return nil, err
	}
	checks, err := handbook.LoadChecks(files)
	if err != nil {
		return nil, err
	}
	changes, err := handbook.LoadChanges(files)
	if err != nil {
		return nil, err
	}
	families, err := handbook.LoadFamilies(files)
	if err != nil {
		return nil, err
	}
	guides, err := handbook.LoadGuides(files)
	if err != nil {
		return nil, err
	}
	signs, err := handbook.LoadSigns(files)
	if err != nil {
		return nil, err
	}
	topics, err := handbook.LoadTopics(files)
	if err != nil {
		return nil, err
	}
	words, err := handbook.LoadWords(files)
	if err != nil {
		return nil, err
	}
	s := &site{files: files, URL: url, checks: checks, topics: topics, words: words, Updates: loadUpdates(changes), guides: loadGuides(guides)}
	if s.Malware, err = malwarePages(families, s.guides, signs); err != nil {
		return nil, err
	}
	if s.Names, err = namePages(files, s.guides); err != nil {
		return nil, err
	}
	if s.languages, err = loadLanguages(languageFiles); err != nil {
		return nil, err
	}
	for _, l := range s.languages {
		flag := "static/flags/" + l.ID + ".svg"
		if _, err := staticFiles.ReadFile(flag); err != nil {
			return nil, fmt.Errorf("the menu needs a flag for %s: website/%s. See CONTRIBUTING.md", l.Name, flag)
		}
	}
	for _, e := range errs {
		p := entry{Path: "errors/" + e.ID, Title: e.Title, Example: e.Examples[0], WhyTitle: "Cause",
			Why: markdown(e.Cause), Links: e.Links, Summary: summary(e.Cause)}
		p.addFix(e.Fix, e.Tests)
		for _, pattern := range e.Patterns {
			p.matchText = append(p.matchText, pattern.String())
		}
		p.Message = message(p.matchText, p.Example)
		p.search = searchItem{p.Path, p.Title, strings.Join(p.Labels(), " / "), p.matchText, e.Examples, e.Cause, e.Fix}
		s.Errors = append(s.Errors, p)
	}
	for _, c := range checks {
		p := entry{Path: c.ID, Title: c.Title, Example: c.Unsafe[0], WhyTitle: "Risk", Why: markdown(c.Risk),
			Unsafe: c.Unsafe, Safe: c.Safe, Links: c.Links, Summary: summary(c.Risk)}
		p.addFix(c.Fix, c.Tests)
		p.matchText = []string{} // a check for YAML has no patterns, but the search needs a list
		for _, pattern := range c.Patterns {
			p.matchText = append(p.matchText, pattern.String())
		}
		p.search = searchItem{p.Path, p.Title, "Security / " + strings.Join(p.Labels(), " / "), p.matchText, c.Unsafe, c.Risk, c.Fix}
		s.Checks = append(s.Checks, p)
	}
	addNear(s.Errors)
	addNear(s.Checks)
	return s, s.addExamples()
}

// addExamples finds the files that show each security check at work.
func (s *site) addExamples() error {
	const dir = "examples/security"
	return fs.WalkDir(s.files, dir, func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		file := strings.TrimPrefix(name, dir+"/")
		if c := check.ExampleFor(file, s.checks); c != nil {
			i := slices.IndexFunc(s.Checks, func(e entry) bool { return e.Path == c.ID })
			s.Checks[i].Examples = append(s.Checks[i].Examples, file)
		}
		return nil
	})
}

// ExampleName is the short name of an example: "sql-injection.py", or with its folders if the
// check reads a special file name, "config/app.php".
func (e entry) ExampleName(file string) string {
	if name, ok := strings.CutPrefix(file, strings.TrimPrefix(e.Path, "security/")+"/"); ok {
		return name
	}
	return path.Base(file)
}

// message returns what the patterns find in the example, without the parts around it
// that are different for everybody.
func message(patterns []string, example string) string {
	for _, p := range patterns {
		if m := regexp.MustCompile(p).FindString(example); m != "" {
			return strings.TrimRight(m, " :[('\"")
		}
	}
	return example
}

// addFix writes the fix with what ran on a real app.
func (e *entry) addFix(fix string, tests []handbook.Test) {
	e.Fix = markdown(handbook.WithLabels(fix, tests))
	e.Tests, e.StepsRan, e.Steps = tests, len(handbook.StepsRan(tests)), handbook.StepCount(fix)
}

// summary makes one line of plain text for search engines, which show about 160 characters.
func summary(text string) string {
	words := strings.Fields(strings.ReplaceAll(text, "`", ""))
	out := ""
	for _, w := range words {
		if len(out)+len(w) > 155 {
			return out + " …"
		}
		out = strings.TrimSpace(out + " " + w)
	}
	return out
}

// page is what a template gets.
type page struct {
	Site        *site
	Language    *locale
	Path        string // where the page is in its language, like "errors/"; empty for the start page
	Root        string // the way from there to the main folder of the website, like "../"
	Home        string // the way to the start page in the same language
	Translated  bool   // whether the other languages have it too
	URL         string // its full address
	Title       string
	SearchTitle string // the title for search engines, if it is another one
	Description string
	Groups      []group
	Entry       entry
	Systems     []system
	Apps        []appFile
	Hint        string // example words for the search in a list
	News        *newsPage
	Update      *updatePage
	Kind        *kindOfMalware
	Family      *familyPage
	Guide       *guide
	Above       []folder // the pages above this one, for a page without an Entry
	Source      []string // the files of the handbook that it comes from
	Policy      string   // what the browser allows the page to do; empty for pagePolicy
	Script      string   // the page's own script, like "check/report.js"
	Uses        string   // another script with texts that this one uses
}

// ChatWindow says whether the chat can open over this page.
func (p page) ChatWindow() bool { return strings.HasSuffix(p.Policy, chatWindow) }

// Texts are the translations for the scripts of the page.
func (p page) Texts() (template.JS, error) {
	if p.Language.ID == "en" {
		return "", nil
	}
	var sources [][]byte
	for _, name := range strings.Fields("page.js pages.js " + p.Script + " " + p.Uses) {
		data, err := staticFiles.ReadFile("static/" + name)
		if err != nil {
			return "", err
		}
		sources = append(sources, data)
	}
	return p.Language.scriptTexts(sources...)
}

// Menu are the languages in the menu at the top. A page that is only in English leads to the start page of the others, so
// that the menu is the same on every page.
func (p page) Menu() []languageLink {
	if p.Translated {
		return p.Languages()
	}
	var list []languageLink
	for _, l := range p.Site.languages {
		list = append(list, languageLink{l, p.Root + l.Folder(), p.Site.URL + l.Folder(), l == p.Language})
	}
	return list
}

// OnlyEnglish is above that menu. Nobody has to translate it, because no translated page has it.
func (p page) OnlyEnglish() string {
	if p.Translated {
		return ""
	}
	return "This page is only in English. These open the first page:"
}

// Languages are all languages of the page. Most pages are only in English.
func (p page) Languages() []languageLink {
	if !p.Translated {
		return nil
	}
	var list []languageLink
	for _, l := range p.Site.languages {
		list = append(list, languageLink{l, p.Root + l.Folder() + p.Path, p.Site.URL + l.Folder() + p.Path, l == p.Language})
	}
	return list
}

type languageLink struct {
	*locale
	Link, URL string
	Current   bool
}

// In says whether the page belongs to a part of the website, like "errors/".
func (p page) In(part string) bool { return strings.HasPrefix(p.Path, part) }

// Code and Lists say what the page check/ can read.
func (p page) Code() string  { return p.names(check.Languages(p.Site.checks)) }
func (p page) Lists() string { return p.names(packages.Formats) }

// names makes a list of names fit for every language: "Go, Java and PHP" is "Go, Java, PHP".
func (p page) names(list string) string {
	if p.Language.ID == "en" {
		return list
	}
	return strings.ReplaceAll(list, " and ", ", ")
}

// Folders are the pages above this one, which its first line shows.
func (p page) Folders() []folder {
	if p.Entry.Path != "" {
		return p.Entry.Folders()
	}
	return p.Above
}

// SearchData describes a page for search engines, see https://schema.org: the
// path at the top, and the text as an article. The template writes it as JSON.
func (p page) SearchData() any {
	type object = map[string]any
	var path []object
	add := func(name, link string) {
		path = append(path, object{"@type": "ListItem", "position": len(path) + 1, "name": name, "item": p.Site.URL + link})
	}
	for _, f := range p.Folders() {
		add(f.Name, f.Link)
	}
	title, kind, picture := p.Title, "Article", p.Site.URL+"preview.png"
	if p.Entry.Path != "" {
		title, kind, picture = p.Entry.Title, "TechArticle", p.URL+"share.png"
	}
	add(title, p.Path)
	return object{"@context": "https://schema.org", "@graph": []object{
		{"@type": "BreadcrumbList", "itemListElement": path},
		{"@type": kind, "headline": title, "description": p.Description, "url": p.URL,
			"image": picture, "inLanguage": "en"},
	}}
}

const notFound = "This page doesn't exist"

// build returns every file of the website.
func (s *site) build() (map[string][]byte, error) {
	files := map[string][]byte{}
	var addresses []string
	add := func(name, template string, p page) error {
		if p.Language == nil {
			p.Language = s.languages[0]
		}
		p.Site, p.URL = s, s.URL+p.Language.Folder()+p.Path
		if p.Policy == "" {
			p.Policy = pagePolicy
		}
		up := func(folders string) string { return cmp.Or(strings.Repeat("../", strings.Count(folders, "/")), "./") }
		p.Home = cmp.Or(p.Root, up(p.Path))
		p.Root = cmp.Or(p.Root, up(p.Language.Folder()+p.Path))
		if name != "404.html" {
			addresses = append(addresses, p.URL)
		}
		data, err := render(template, p)
		files[p.Language.Folder()+name] = data
		return err
	}

	feed, err := s.handbookFeed()
	if err != nil {
		return nil, err
	}
	if s.Feed = feed != nil; s.Feed {
		files["feed.xml"] = feed
	}
	var newest *newsPage
	if s.News != nil {
		sum, err := s.News.Sum(s.Today)
		if err != nil {
			return nil, err
		}
		newest = &newsPage{sum, s.News.Checked.UTC().Format("2 January at 15:04 UTC")}
		if files["news.json"], err = json.Marshal(s.News); err != nil {
			return nil, err
		}
		if files["news/feed.xml"], err = s.newsFeed(sum); err != nil {
			return nil, err
		}
	}
	if s.gifts != nil {
		if files["gifts.json"], err = json.Marshal(s.gifts); err != nil {
			return nil, err
		}
	}
	for _, l := range s.languages {
		translated := func(name, template string, p page) error {
			p.Language, p.Translated = l, true
			return add(name, template, p)
		}
		err = errors.Join(err,
			translated("index.html", "start.html", page{Policy: startPolicy, Script: "check/log.js", Title: l.text("Oopsdex: free malware check for Windows, macOS and Linux"), Groups: groups(s.Errors), Systems: systems, Apps: appFiles,
				Description: l.text("A free app that looks for malware in your programs and downloads, checks your code, and explains what it finds in simple words. For Windows, macOS and Linux. Or paste an error and see how to fix it.")}),
			translated("errors/index.html", "list.html", page{Path: "errors/", Title: l.text("All errors"), Groups: groups(s.Errors), Hint: "module, port",
				Description: l.text("{1} errors, explained in simple words: the cause and the fix.", len(s.Errors))}),
			translated("security/index.html", "list.html", page{Path: "security/", Title: l.text("All security checks"), Groups: groups(s.Checks), Hint: "SQL, HTML",
				Description: l.text("{1} security problems in code: the risk, and how to write it safely.", len(s.Checks))}),
			translated("install/index.html", "install.html", page{Path: "install/", Title: l.text("Install Oopsdex"), Systems: systems, Apps: appFiles,
				Description: l.text("Download the Oopsdex app for Windows, macOS or Linux, or add it to your terminal, VS Code and AI tool. Free and open source.")}),
			translated("contribute/index.html", "contribute.html", page{Path: "contribute/", Title: l.text("Help build Oopsdex"),
				Description: l.text("Open tasks for your first pull request, bigger ones, and errors that you solved: what to do, where to start, and how we help.")}),
			translated("support/index.html", "support.html", page{Path: "support/", Title: l.text("Support Oopsdex"),
				Description: l.text("How to help Oopsdex: a star, a friend, a report, a translation or a task.")}),
			donate(translated, l),
			translated("share/index.html", "share.html", page{Path: "share/", Title: l.text("Share a log without its secrets"), Policy: sharePolicy, Script: "check/share.js",
				Description: l.text("Paste a log and hide its passwords, keys, tokens, email addresses and public IP addresses before you share it. It stays in your browser.")}),
			translated("check/index.html", "check.html", page{Path: "check/", Title: l.text("Check your project for security problems"), Policy: checkPolicy, Script: "check/report.js",
				Description: l.text("Open a folder, a ZIP or a lock file and see passwords, risky code and packages with known problems. Your code stays on your device.")}),
		)
	}
	err = errors.Join(err,
		add("news/index.html", "news.html", page{Path: "news/", Title: "News", News: newest,
			Description: "New versions and security problems of the languages and frameworks that you use, and which version fixes them."}),
		add("malware/index.html", "malware.html", page{Path: "malware/", Title: "Malware, in simple words", SearchTitle: "List of malware: what each one does, in simple words", Hint: "Lumma, Akira",
			Description: fmt.Sprintf("%d families of malware that have a name: what each one does, the signs of it, and what to do now.", s.FamilyCount())}),
		add("privacy/index.html", "privacy.html", page{Path: "privacy/", Title: "Privacy policy", SearchTitle: "Privacy policy: we never collect your data",
			Description: "We never collect your data: no accounts, no telemetry, no tracking. Here is what the website, the program, the online MCP server and our Discord bot do, and how you can check it yourself."}),
		add("hacked/index.html", "hacked.html", page{Path: "hacked/", Title: "Is my computer hacked?", SearchTitle: "Is my computer hacked? The signs, and what to do now",
			Description: "How to tell if your laptop or PC is hacked: strong signs, harmless signs, how to check Windows and Mac, and what to do first. Free, in simple words."}),
		add("help/index.html", "help.html", page{Path: "help/", Title: "Get help with Oopsdex", SearchTitle: "Get help with Oopsdex: ask a question or report a problem",
			Description: "Where to ask a question, how to report a problem, and what to do if Oopsdex doesn't answer in Claude or in another AI tool."}),
		add("oopsie/index.html", "oopsie.html", page{Path: "oopsie/", Title: "Ask Oopsie", SearchTitle: "Ask Oopsie: help with a hacked computer, a scam or an error", Policy: oopsiePolicy, Script: "oopsie.js",
			Description: "Were you hacked? Is a message a scam? What does this error mean? Oopsie answers in simple words, and brings your message to our support."}),
		// GitHub shows it for every wrong address, so it needs full links.
		add("404.html", "missing.html", page{Root: s.URL, Title: notFound}),
	)
	for _, e := range append(append([]entry{}, s.Errors...), s.Checks...) {
		err = errors.Join(err, add(e.Path+"/index.html", "entry.html",
			page{Path: e.Path + "/", Title: shareTitle(e), SearchTitle: pageTitle(e), Description: e.Summary, Entry: e}))
	}
	for _, p := range s.updatePages() {
		err = errors.Join(err, add(p.Path+"index.html", "update.html", p))
	}
	changed := map[string]time.Time{}
	for _, p := range slices.Concat(s.malwareKindPages(), s.sharedNamePages(), s.guidePages()) {
		name := "guide.html"
		switch {
		case p.Kind != nil:
			name = "kind.html"
		case p.Family != nil:
			name = "family.html"
		case p.Guide == nil:
			name = "guides.html"
		}
		err = errors.Join(err, add(p.Path+"index.html", name, p))
		for _, file := range p.Source {
			if t := s.changed["handbook/"+file+".md"]; t.After(changed[s.URL+p.Path]) {
				changed[s.URL+p.Path] = t
			}
		}
	}
	if err != nil {
		return nil, err
	}

	for _, e := range append(append([]entry{}, s.Errors...), s.Checks...) {
		changed[s.URL+e.Path+"/"] = e.Changed
	}
	files["sitemap.xml"] = sitemap(addresses, changed)
	files["robots.txt"] = []byte("User-agent: *\nAllow: /\n\nSitemap: " + s.URL + "sitemap.xml\n")
	if files["search.json"], err = s.searchData(); err != nil {
		return nil, err
	}
	if files["oopsie.json"], err = s.oopsieData(); err != nil {
		return nil, err
	}
	// The search, the rules for a name, the teas and the chat are the ones that our Discord bot uses.
	for name, from := range map[string]string{"search.js": "bot/search.js", "names.js": "bot/names.js", "cups.js": "bot/cups.js", "match.js": "bot/match.js", "face.js": "app/internal/page/static/face.js", "face.css": "app/internal/page/static/face.css", "hide.js": "bot/hide.js", "logo.svg": "docs/logo.svg",
		"dashboard.png": "docs/dashboard.png"} {
		if files[name], err = fs.ReadFile(s.files, from); err != nil {
			return nil, err
		}
	}
	if files["check/data.json"], err = s.checkData(); err != nil {
		return nil, err
	}
	if files["check/cause.json"], err = s.causeData(); err != nil {
		return nil, err
	}
	data, err := s.openData()
	if err != nil {
		return nil, err
	}
	maps.Copy(files, data)
	cards, err := s.shareCards()
	if err != nil {
		return nil, err
	}
	maps.Copy(files, cards)
	maps.Copy(files, s.pictures)
	maps.Copy(files, s.program)
	err = fs.WalkDir(staticFiles, "static", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		files[strings.TrimPrefix(name, "static/")], err = staticFiles.ReadFile(name)
		return err
	})
	addVersion(files)
	return files, err
}

// shareTitle is the title of an entry when somebody shares its page: the message of the
// error, because people know it.
func shareTitle(e entry) string {
	if e.Message != "" && len(e.Message) <= 90 && !strings.HasPrefix(e.Path, "errors/http/") {
		return e.Message
	}
	return e.Title
}

// pageTitle is the title that search engines show for an entry. People search for the
// message of an error, often with the name of the framework, and they want the fix.
func pageTitle(e entry) string {
	if strings.HasPrefix(e.Path, "security/") {
		return e.Title + ": the risk and the fix"
	}
	title := strings.Trim(shareTitle(e), " .:,;")
	// The message can end in the middle of a sentence, like "directive is not allowed here in".
	for _, word := range []string{" in", " from", " for", " of", " at", " to", " with", " on"} {
		title = strings.TrimSuffix(title, word)
	}
	folder := path.Base(path.Dir(e.Path))
	if name := handbook.FolderName(folder); folder != "http" && !strings.Contains(strings.ToLower(title), strings.ToLower(name)) {
		title += " (" + name + ")"
	}
	return title + ": how to fix it"
}

// addVersion lets the pages ask for "style.css?v=1a2b3c4d" instead of "style.css". Browsers
// keep files for a while, and the new name stops them from mixing a new page with old files.
func addVersion(files map[string][]byte) {
	kept := []string{"style.css", "look.js", "page.js", "texts.js", "search.js", "search.json", "donate.js", "tea.js", "teas.js", "names.js", "cups.js", "oopsie.js", "oopsie.json", "match.js", "hide.js", "face.js", "face.css", "check/report.js", "check/share.js", "check/worker.js", "check/run.js",
		"check/files.js", "check/program.js", "check/log.js", "check/data.json", "check/cause.json", "check/program.wasm.gz", "check/wasm_exec.js"}
	hash := sha256.New()
	for _, name := range kept {
		hash.Write(files[name])
	}
	version := fmt.Sprintf("?v=%x", hash.Sum(nil)[:4])
	var names []string
	for _, name := range kept {
		names = append(names, path.Base(name)+`"`, path.Base(name)+version+`"`)
	}
	add := strings.NewReplacer(names...)
	for name, data := range files {
		ours := path.Ext(name) == ".js" && name != "check/wasm_exec.js"
		if ours || path.Ext(name) == ".html" {
			files[name] = []byte(add.Replace(string(data)))
		}
	}
}

// sitemap lists all pages for search engines, with the time of the last change if we know it. scripts/tell compares it
// with the last one, so it needs more than the day.
func sitemap(addresses []string, changed map[string]time.Time) []byte {
	var out bytes.Buffer
	out.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n" +
		`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" xmlns:image="http://www.google.com/schemas/sitemap-image/1.1">` + "\n")
	for i, a := range addresses {
		var day string
		if t := changed[a]; !t.IsZero() {
			day = "<lastmod>" + t.UTC().Format(time.RFC3339) + "</lastmod>"
		}
		a = template.HTMLEscapeString(a)
		var logo string
		if i == 0 { // the home page
			logo = "<image:image><image:loc>" + a + "oopsdex-logo.png</image:loc></image:image>"
		}
		fmt.Fprintf(&out, "<url><loc>%s</loc>%s%s</url>\n", a, day, logo)
	}
	out.WriteString("</urlset>\n")
	return out.Bytes()
}

// searchData is every error and security check, for the search.
func (s *site) searchData() ([]byte, error) {
	var out struct {
		Errors []searchItem `json:"errors"`
		Checks []searchItem `json:"checks"`
		// Only names, for a search with a few words. A pasted error is never about them.
		Malware []searchItem `json:"malware"`
	}
	out.Malware = s.malwareSearch()
	for _, e := range s.Errors {
		out.Errors = append(out.Errors, e.search)
	}
	for _, u := range s.Updates {
		out.Errors = append(out.Errors, u.search())
	}
	for _, c := range s.Checks {
		out.Checks = append(out.Checks, c.search)
	}
	return json.Marshal(out)
}

// oopsieData is what Oopsie knows, for the chat. bot/match.js reads it.
func (s *site) oopsieData() ([]byte, error) {
	type topic struct {
		ID     string   `json:"id"`
		Title  string   `json:"title"`
		Asks   []string `json:"asks"`
		Urgent bool     `json:"urgent,omitempty"`
		First  bool     `json:"first,omitempty"`
		Small  bool     `json:"small,omitempty"`
		Do     []string `json:"do,omitempty"`
		Page   string   `json:"page,omitempty"`
		Answer string   `json:"answer"`
		Others []string `json:"others,omitempty"`
	}
	var out struct {
		Topics []topic        `json:"topics"`
		Words  handbook.Words `json:"words"`
	}
	for _, t := range s.topics {
		one := topic{t.ID, t.Title, t.Asks, t.Urgent, t.First, t.Small, nil, t.Page, t.Answer, t.Others}
		if slices.Contains(t.Do, "mail") {
			one.Do = []string{"mail"} // the only one that a website can do
		}
		out.Topics = append(out.Topics, one)
	}
	out.Words = s.words
	return json.Marshal(out)
}

var functions = template.FuncMap{
	// before and after are the parts of an example around the message.
	"before":   func(e entry) string { b, _, _ := strings.Cut(e.Example, e.Message); return b },
	"after":    func(e entry) string { _, a, _ := strings.Cut(e.Example, e.Message); return a },
	"logo":     logo,
	"anchor":   anchor,
	"facts":    facts,
	"website":  handbook.Website,
	"next":     func(i int) int { return i + 1 }, // people count from 1
	"together": together,
	// oopsdex:ignore: inline escapes the text, and only adds <code>
	"inline": func(text string) template.HTML { return template.HTML(inline(text)) },
	"linked": linked,
	// oopsdex:ignore: codeBlock escapes it too
	"code":      func(text string) template.HTML { return template.HTML(codeBlock(text)) },
	"date":      date,
	"checksums": func() string { return newest + "checksums.txt" },
	"newest":    func() string { return newest },
	"short":     func(link string) string { return strings.TrimSuffix(strings.TrimPrefix(link, "https://"), "/") },
	"join":      strings.Join,
}

func render(name string, p page) ([]byte, error) {
	t := template.New("").Funcs(functions).Funcs(p.Language.functions())
	parts := []string{"layout.html", "icons.html"}
	if !p.Translated {
		parts = append(parts, "parts.html") // nobody has to translate these
	}
	for _, file := range append(parts, name) {
		source, err := pageFiles.ReadFile("pages/" + file)
		if err != nil {
			return nil, err
		}
		if _, err := t.New(file).Parse(p.Language.template(string(source))); err != nil {
			return nil, err
		}
	}
	var buf bytes.Buffer
	err := t.ExecuteTemplate(&buf, "layout.html", p)
	return buf.Bytes(), err
}
