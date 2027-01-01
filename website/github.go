package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// person is somebody who helped to build Oopsdex.
type person struct {
	Name    string // on GitHub
	Picture string // the file on our website, like "people/ana.jpg"
	commits int
}

// github is where the newest version and the contributors come from.
type github struct {
	api   string // like https://api.github.com/repos/ultradevx/oopsdex
	token string // optional. GitHub answers more questions with one.
}

func (g github) get(url string, auth bool) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	if auth && g.token != "" {
		req.Header.Set("Authorization", "Bearer "+g.token)
	}
	client := http.Client{Timeout: 30 * time.Second}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", url, res.Status)
	}
	return io.ReadAll(res.Body)
}

func (g github) ask(path string, answer any) error {
	data, err := g.get(g.api+path, true)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, answer)
}

// version is the newest release, like v1.2.3.
func (g github) version() (string, error) {
	var release struct {
		Name string `json:"tag_name"`
	}
	err := g.ask("/releases/latest", &release)
	return release.Name, err
}

var (
	userName = regexp.MustCompile(`^[A-Za-z0-9-]+$`) // it becomes the name of a file
	endings  = map[string]string{"image/jpeg": ".jpg", "image/png": ".png", "image/gif": ".gif", "image/webp": ".webp"}
)

// builders are all people with a commit, the most active first.
type builders struct {
	People   []person
	Made     map[string]string // the name for each commit
	Pictures map[string][]byte // they go on our own website, so GitHub doesn't see who visits it
}

// people finds everybody with a commit.
func (g github) people() (builders, error) {
	var people []person
	made := map[string]string{} // the name for each commit
	from := map[string]string{} // the address of each picture
	index := map[string]int{}
	const size = 100 // the most that GitHub allows
	for page := 1; ; page++ {
		var commits []struct {
			ID     string `json:"sha"`
			Author *struct {
				Login     string `json:"login"`
				Type      string `json:"type"`
				AvatarURL string `json:"avatar_url"`
			} `json:"author"`
		}
		if err := g.ask(fmt.Sprintf("/commits?per_page=%d&page=%d", size, page), &commits); err != nil {
			return builders{}, err
		}
		for _, c := range commits {
			// There is no author when GitHub doesn't know the email address.
			if c.Author == nil || c.Author.Type != "User" || !userName.MatchString(c.Author.Login) {
				continue
			}
			name := c.Author.Login
			if _, ok := index[name]; !ok {
				index[name] = len(people)
				people = append(people, person{Name: name})
				from[name] = c.Author.AvatarURL
			}
			people[index[name]].commits++
			made[c.ID] = name
		}
		if len(commits) < size {
			break
		}
	}
	sort.SliceStable(people, func(i, j int) bool { return people[i].commits > people[j].commits })

	files := map[string][]byte{}
	for i := range people {
		p := &people[i]
		data, err := g.get(from[p.Name]+"&s=160", false)
		if err != nil {
			return builders{}, err
		}
		ending, ok := endings[http.DetectContentType(data)]
		if !ok {
			return builders{}, fmt.Errorf("the picture of %s has an unknown type", p.Name)
		}
		p.Picture = "people/" + p.Name + ending
		files[p.Picture] = data
	}
	return builders{people, made, files}, nil
}

// task is an open task on GitHub that somebody can take, for the page contribute/.
type task struct {
	Number int
	Title  string // without "Small task: ", "Add error: " or "Add an example: " in front
	Link   string
	Size   string // small, medium, big or expert, or empty for an entry of the handbook
	Kind   string // code, error, check, example, fix or translation
	Know   string // what you should know, from the task, like "Go, a little."
	Taken  bool   // somebody works on it

	Level  string   // easy, medium, hard or expert, for the filter
	Skills []string // go, web, tests, tools or nocode, for the words at the task
	Why    string   // one sentence about what it is: why it matters, the error, or the risky code
	New    bool     // opened in the last week

	Created  time.Time
	Author   string // the GitHub name of who opened it
	Comments int    // somebody may already be interested
}

// kindNames and levelNames are the words for the kinds and levels below.
var (
	kindNames  = map[string]string{"error": "Add an error", "check": "Security check", "example": "Add an example", "fix": "Add a fix", "translation": "Translate the website"}
	levelNames = map[string]string{"easy": "Easy", "medium": "Medium", "hard": "Hard", "expert": "Expert"}
)

// skillNames are the words for each skill.
var skillNames = map[string]string{"go": "Go", "web": "Website", "tests": "Test apps", "tools": "Tools", "nocode": "No Go needed"}

// levels turn the size of a task into how hard it is. An error is one small Markdown file,
// a security check a pattern with examples. An example or a fix for a check is one small
// file or a few lines. An expert task needs deep knowledge, and a week
// or more.
var levels = map[string]string{"small": "easy", "medium": "medium", "big": "hard", "expert": "expert", "error": "easy", "check": "medium", "example": "easy", "fix": "easy", "translation": "easy"}

// kinds are the starts of a title that say what somebody adds.
var kinds = map[string]string{"error": "error", "security check": "check", "an example": "example", "a Fix it button": "fix"}

var (
	taskSize = regexp.MustCompile(`^(Small|Medium|Big|Expert) task: *`)
	taskKind = regexp.MustCompile(`^Add (error|security check|an example|a Fix it button): *`)
	taskKnow = regexp.MustCompile(`\*\*You should know:\*\* *([^\n]+)`)
	taskWhy  = regexp.MustCompile(`(?s)## Why\s+(.+?)(?:\n\s*\n|$)`)
	taskCode = regexp.MustCompile("(?s)```[a-z]*\\n\\s*([^\\n]+)")
	taskRisk = regexp.MustCompile(`yet: \*\*([^*]+)\*\*`)
	mdLink   = regexp.MustCompile(`\[([^\]]+)\]\([^)]*\)`)
)

// plain turns a bit of Markdown into text: [pre-commit](https://...) becomes pre-commit.
func plain(markdown string) string {
	return strings.NewReplacer("`", "", "**", "").Replace(mdLink.ReplaceAllString(markdown, "$1"))
}

// tasks finds the open tasks that ask for help, the newest first.
func (g github) tasks() ([]task, error) {
	var tasks []task
	for page := 1; ; page++ {
		var list []struct {
			Number    int
			Title     string
			URL       string `json:"html_url"`
			Body      string
			Created   time.Time  `json:"created_at"`
			Assignees []struct{} `json:"assignees"`
			User      struct{ Login string }
			Comments  int
			Labels    []struct{ Name string }
			Pull      *struct{} `json:"pull_request"`
		}
		if err := g.ask(fmt.Sprintf("/issues?state=open&labels=help%%20wanted&per_page=100&page=%d", page), &list); err != nil {
			return nil, err
		}
		for _, i := range list {
			if i.Pull != nil {
				continue // GitHub lists pull requests as issues too
			}
			t := task{Number: i.Number, Title: i.Title, Link: i.URL, Kind: "code", Taken: len(i.Assignees) > 0,
				Created: i.Created, Author: i.User.Login, Comments: i.Comments}
			if m := taskSize.FindStringSubmatch(t.Title); m != nil {
				t.Size, t.Title = strings.ToLower(m[1]), t.Title[len(m[0]):]
			} else if m := taskKind.FindStringSubmatch(t.Title); m != nil {
				t.Kind, t.Title = kinds[m[1]], t.Title[len(m[0]):]
			}
			if t.Kind != "error" {
				t.Title = upperFirst(t.Title) // an error is a message, so it stays as it is
			}
			if m := taskKnow.FindStringSubmatch(i.Body); m != nil {
				t.Know = plain(strings.TrimSpace(m[1]))
			}
			var labels []string
			for _, l := range i.Labels {
				labels = append(labels, l.Name)
				switch {
				case l.Name == "new error" && t.Kind == "code":
					t.Kind = "error"
				case l.Name == "new security check" && t.Kind == "code":
					t.Kind = "check"
				case l.Name == "translation":
					t.Kind = "translation"
				}
			}
			t.Level = levels[t.Size]
			if t.Kind != "code" {
				t.Level = levels[t.Kind]
			}
			if t.Level == "" {
				// A task with another title still needs a level, or no filter finds it.
				t.Level = "medium"
				if slices.Contains(labels, "good first issue") {
					t.Level = "easy"
				}
			}
			t.Skills = skillsOf(t, labels)
			t.Why = whyOf(t.Kind, i.Body)
			t.New = !i.Created.IsZero() && time.Since(i.Created) < 7*24*time.Hour
			tasks = append(tasks, t)
		}
		if len(list) < 100 {
			return tasks, nil
		}
	}
}

// upperFirst starts a title with a big letter, but not with the name of a command.
func upperFirst(title string) string {
	first, _, _ := strings.Cut(title, " ")
	if first == "oopsdex" || first == "eval" || title == "" {
		return title
	}
	r, size := utf8.DecodeRuneInString(title)
	return string(unicode.ToUpper(r)) + title[size:]
}

// skillsOf says what somebody needs to know for a task, from its labels and its text.
func skillsOf(t task, labels []string) []string {
	have := map[string]bool{}
	for _, l := range labels {
		switch l {
		case "go":
			have["go"] = true
		case "website", "accessibility":
			have["web"] = true
		case "test app":
			have["tests"] = true
		case "integration", "packaging":
			have["tools"] = true
		case "documentation":
			have["nocode"] = true
		}
	}
	know := strings.ToLower(t.Know)
	if t.Kind != "code" || strings.Contains(know, "no go needed") || strings.Contains(know, "go isn't needed") {
		have["nocode"], have["go"] = true, false
	}
	if len(have) == 0 && regexp.MustCompile(`\bGo\b`).MatchString(t.Know) {
		have["go"] = true
	}
	var skills []string
	for _, s := range []string{"go", "web", "tests", "tools", "nocode"} {
		if have[s] {
			skills = append(skills, s)
		}
	}
	return skills
}

// whyOf finds one sentence that says what a task is about: the start of "Why" for code, the
// message for an error, the risk for a security check, and the line of code for an example or
// a fix.
func whyOf(kind, body string) string {
	var text string
	switch kind {
	case "error", "example", "fix":
		if m := taskCode.FindStringSubmatch(body); m != nil {
			text = m[1]
		}
	case "check":
		if m := taskRisk.FindStringSubmatch(body); m != nil {
			text = m[1]
		}
	default:
		if m := taskWhy.FindStringSubmatch(body); m != nil {
			text = strings.Join(strings.Fields(plain(m[1])), " ")
			// The first sentence is enough. One that ends inside of quotes isn't the end.
			for i := range text {
				if strings.HasPrefix(text[i:], ". ") && strings.Count(text[:i], `"`)%2 == 0 {
					text = text[:i+1]
					break
				}
			}
		}
	}
	text = strings.TrimSpace(text)
	if r := []rune(text); len(r) > 160 {
		text = string(r[:157]) + "..."
	}
	return text
}

// addOnline adds what isn't in the repository.
func (s *site) addOnline() (err error) {
	g := github{"https://api.github.com/repos/ultradevx/oopsdex", os.Getenv("GH_TOKEN")}
	m := readMemory(savedGitHub)
	if err := s.askGitHub(g, m, time.Now()); err != nil {
		return err
	}
	if err := m.save(savedGitHub); err != nil {
		return err
	}
	added, err := addedBy()
	if err != nil {
		return err
	}
	s.addAuthors(added, s.made)
	s.addTimes(added)
	changed, err := changedAt()
	if err != nil {
		return err
	}
	s.addChangeTimes(changed)
	s.addTeas()
	return s.addNews()
}

// askGitHub adds the newest version, the people and the open tasks.
func (s *site) askGitHub(g github, m memory, now time.Time) (err error) {
	if s.Version, err = orLast(m, "The newest version", now, g.version); err != nil {
		return err
	}
	all, err := orLast(m, "The list of people", now, g.people)
	if err != nil {
		return err
	}
	s.People, s.made, s.pictures = all.People, all.Made, all.Pictures
	s.Tasks, err = orLast(m, "The list of tasks", now, g.tasks)
	return err
}

// commit is what we need to know about the commit that added a file.
type commit struct {
	ID   string
	Time time.Time // when it was merged
}

// addTimes says when each entry was added.
func (s *site) addTimes(added map[string]commit) {
	for _, list := range [][]entry{s.Errors, s.Checks} {
		for i := range list {
			list[i].Added = added["handbook/"+list[i].Path+".md"].Time
		}
	}
}

func git(args ...string) (string, error) {
	out, err := exec.Command("git", args...).Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w", args[0], err)
	}
	return strings.TrimSpace(string(out)), nil
}

// allCommits gives an error if Git has only the newest commits. Then it would look like one person
// had added everything, on one day.
func allCommits() error {
	short, err := git("rev-parse", "--is-shallow-repository")
	if err == nil && short == "true" {
		err = errors.New("to know who changed an entry and when, the website needs all commits: git fetch --unshallow")
	}
	return err
}

// addChangeTimes says when each entry changed the last time.
func (s *site) addChangeTimes(changed map[string]time.Time) {
	s.changed = changed
	for _, list := range [][]entry{s.Errors, s.Checks} {
		for i := range list {
			list[i].Changed = changed["handbook/"+list[i].Path+".md"]
		}
	}
}

// changedAt returns when each file of the handbook changed the last time.
func changedAt() (map[string]time.Time, error) {
	if err := allCommits(); err != nil {
		return nil, err
	}
	log, err := git("log", "--format=commit %cI", "--name-only", "--", "handbook")
	if err != nil {
		return nil, err
	}
	changed := map[string]time.Time{}
	var last time.Time
	for _, line := range strings.Split(log, "\n") {
		if text, ok := strings.CutPrefix(line, "commit "); ok {
			if last, err = time.Parse(time.RFC3339, text); err != nil {
				return nil, err
			}
		} else if _, seen := changed[line]; line != "" && !seen {
			changed[line] = last // the newest one is the first
		}
	}
	return changed, nil
}

// addedBy returns the commit that added each file of the handbook. A file that only got another
// name isn't new, so it has none.
func addedBy() (map[string]commit, error) {
	if err := allCommits(); err != nil {
		return nil, err
	}
	log, err := git("log", "--diff-filter=A", "--format=commit %H %cI", "--name-only", "--", "handbook")
	if err != nil {
		return nil, err
	}
	added := map[string]commit{}
	var last commit
	for _, line := range strings.Split(log, "\n") {
		if text, ok := strings.CutPrefix(line, "commit "); ok {
			id, at, _ := strings.Cut(text, " ")
			day, err := time.Parse(time.RFC3339, at)
			if err != nil {
				return nil, err
			}
			last = commit{id, day}
		} else if line != "" {
			added[line] = last // the oldest one is the last
		}
	}
	return added, nil
}

// addAuthors shows on each page who added it.
func (s *site) addAuthors(added map[string]commit, made map[string]string) {
	people := map[string]*person{}
	for i := range s.People {
		people[s.People[i].Name] = &s.People[i]
	}
	for _, list := range [][]entry{s.Errors, s.Checks} {
		for i := range list {
			list[i].Author = people[made[added["handbook/"+list[i].Path+".md"].ID]]
		}
	}
}
