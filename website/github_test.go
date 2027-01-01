package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

// fakeGitHub answers like GitHub, with 102 commits on two pages.
func fakeGitHub(t *testing.T) github {
	t.Helper()
	const png = "\x89PNG\r\n\x1a\n"
	mux := http.NewServeMux()
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	author := func(name, kind string) string {
		return fmt.Sprintf(`{"sha":"commit of %s","author":{"login":%q,"type":%q,"avatar_url":"%s/picture?v=4"}}`, name, name, kind, server.URL)
	}
	mux.HandleFunc("/api/releases/latest", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer secret" {
			t.Error("the question to GitHub has no token")
		}
		fmt.Fprint(w, `{"tag_name":"v9.8.7"}`)
	})
	mux.HandleFunc("/api/commits", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("page") == "1" {
			first := []string{author("ana", "User"), `{"author":null}`, author("helper[bot]", "Bot"), author("../evil", "User")}
			fmt.Fprint(w, "["+strings.Join(first, ",")+strings.Repeat(","+author("ben", "User"), 96)+"]")
			return
		}
		fmt.Fprint(w, "["+author("ana", "User")+","+author("Cem", "User")+"]")
	})
	mux.HandleFunc("/api/issues", func(w http.ResponseWriter, r *http.Request) {
		if q := r.URL.Query(); q.Get("labels") != "help wanted" || q.Get("state") != "open" {
			t.Errorf("it must only ask for open tasks that want help: %s", r.URL.RawQuery)
		}
		fmt.Fprint(w, `[
			{"number": 10, "title": "Expert task: a language server", "html_url": "https://github.com/x/10", "body": "**You should know:** Go, and the Language Server Protocol.", "labels": [{"name": "go"}]},
			{"number": 9, "title": "Small task: oopsdex redact --keep", "html_url": "https://github.com/x/9", "created_at": "2025-03-04T21:30:00Z", "user": {"login": "ana"}, "comments": 2, "body": "**Size:** small. **You should know:** Go, a little.\n\n## Why\n\nSometimes the IP is the clue. Then people keep it.\n\n## What", "labels": [{"name": "go"}]},
			{"number": 8, "title": "Medium task: a Docker image", "html_url": "https://github.com/x/8", "body": "**You should know:** [Docker](https://docker.com) and `+"`compose.yml`"+`.", "labels": [{"name": "packaging"}]},
			{"number": 7, "title": "Small task: taken <b>", "html_url": "https://github.com/x/7", "body": "", "assignees": [{"login": "ana"}], "labels": []},
			{"number": 6, "title": "Add error: Could not resolve host", "html_url": "https://github.com/x/6", "body": "This error is missing:\n\n`+"```"+`\nfatal: Could not resolve host: github.com\n`+"```"+`", "labels": [{"name": "new error"}]},
			{"number": 5, "title": "Add security check: A token in localStorage", "html_url": "https://github.com/x/5", "body": "`+"`oopsdex check`"+` doesn't find this problem yet: **A token is in localStorage.**", "labels": [{"name": "new security check"}]},
			{"number": 14, "title": "Add an example: a shell command in Echo", "html_url": "https://github.com/x/14", "body": "One example.\n\n`+"```go"+`\nexec.Command(\"sh\", \"-c\", cmd)\n`+"```"+`", "labels": [{"name": "good first issue"}]},
			{"number": 13, "title": "Add a Fix it button: Go checks the certificate again", "html_url": "https://github.com/x/13", "body": "`+"```"+`\nInsecureSkipVerify: true\n`+"```"+`", "labels": []},
			{"number": 12, "title": "another kind of title", "html_url": "https://github.com/x/12", "body": "## Why\n\nIt says \"is a file. Stop\" today. Bad.", "labels": [{"name": "good first issue"}]},
			{"number": 15, "title": "Translate the website into German (Deutsch)", "html_url": "https://github.com/x/15", "body": "## Why\n\nMany people read German better. Help them.", "labels": [{"name": "good first issue"}, {"name": "translation"}, {"name": "website"}]},
			{"number": 4, "title": "Add a feature", "html_url": "https://github.com/x/4", "body": "", "labels": [], "pull_request": {}}]`)
	})
	mux.HandleFunc("/picture", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			t.Error("the token must not go to the server of the pictures")
		}
		fmt.Fprint(w, png)
	})
	return github{server.URL + "/api", "secret"}
}

func TestPeople(t *testing.T) {
	g := fakeGitHub(t)
	all, err := g.people()
	if err != nil {
		t.Fatal(err)
	}
	people, made, files := all.People, all.Made, all.Pictures
	var names []string
	for _, p := range people {
		names = append(names, p.Name)
	}
	if got := strings.Join(names, " "); got != "ben ana Cem" {
		t.Errorf("got %q, want the most active first, without bots and wrong names", got)
	}

	s, err := load(os.DirFS(".."), testURL)
	if err != nil {
		t.Fatal(err)
	}
	s.People, s.pictures = people, files
	s.addAuthors(map[string]commit{
		"handbook/" + s.Errors[0].Path + ".md": {ID: "commit of ana"},
		"handbook/" + s.Errors[1].Path + ".md": {ID: "commit of helper[bot]"},
	}, made)
	built, err := s.build()
	if err != nil {
		t.Fatal(err)
	}
	page := string(built["index.html"])
	for _, want := range []string{`href="https://github.com/ana"`, `src="./people/ana.png"`} {
		if !strings.Contains(page, want) {
			t.Errorf("the start page has no %s", want)
		}
	}
	for i, want := range []bool{true, false, false} { // ana, a bot, and nobody
		page := string(built[s.Errors[i].Path+"/index.html"])
		if strings.Contains(page, `Added by <a href="https://github.com/ana">`) != want || strings.Contains(page, "Added by") != want {
			t.Errorf("%s: it should say who added it: %v", s.Errors[i].Path, want)
		}
	}
	if len(built["people/ana.png"]) == 0 {
		t.Error("the picture isn't on our website")
	}
}

func TestVersion(t *testing.T) {
	if got, err := fakeGitHub(t).version(); got != "v9.8.7" || err != nil {
		t.Errorf("got %q, %v", got, err)
	}
	if _, err := (github{api: fakeGitHub(t).api + "/wrong"}).version(); err == nil {
		t.Error("a wrong answer from GitHub must stop the build")
	}
}

func TestTasks(t *testing.T) {
	tasks, err := fakeGitHub(t).tasks()
	if err != nil {
		t.Fatal(err)
	}
	got := make([]string, len(tasks))
	for i, k := range tasks {
		got[i] = fmt.Sprintf("%d %s|%s|%s|%s|%v|%s|%s|%q", k.Number, k.Title, k.Size, k.Kind, k.Know, k.Taken, k.Level, strings.Join(k.Skills, " "), k.Why)
	}
	want := []string{
		`10 A language server|expert|code|Go, and the Language Server Protocol.|false|expert|go|""`,
		`9 oopsdex redact --keep|small|code|Go, a little.|false|easy|go|"Sometimes the IP is the clue."`,
		`8 A Docker image|medium|code|Docker and compose.yml.|false|medium|tools|""`,
		`7 Taken <b>|small|code||true|easy||""`,
		`6 Could not resolve host||error||false|easy|nocode|"fatal: Could not resolve host: github.com"`,
		`5 A token in localStorage||check||false|medium|nocode|"A token is in localStorage."`,
		`14 A shell command in Echo||example||false|easy|nocode|"exec.Command(\"sh\", \"-c\", cmd)"`,
		`13 Go checks the certificate again||fix||false|easy|nocode|"InsecureSkipVerify: true"`,
		`12 Another kind of title||code||false|easy||"It says \"is a file. Stop\" today."`,
		`15 Translate the website into German (Deutsch)||translation||false|easy|web nocode|"Many people read German better."`,
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}

	s, err := load(os.DirFS(".."), testURL)
	if err != nil {
		t.Fatal(err)
	}
	s.Tasks = tasks
	built, err := s.build()
	if err != nil {
		t.Fatal(err)
	}
	page := string(built["contribute/index.html"])
	for _, want := range []string{`<li data-level="easy" data-kind="code"><a href="https://github.com/x/9">`,
		`<span>#9</span><span>Opened on <time datetime="2025-03-04">4 March 2025</time> by ana</span><span class="talk">2 comments</span>`,
		`<span class="facts"><span>#10</span></span>`, // GitHub didn't say more about this one
		"<strong>oopsdex redact --keep</strong><span class=\"why\">Sometimes the IP is the clue.</span>", `aria-label="Easy"`,
		`data-kind="error"`, "<span>Add an error</span>", "<span>No Go needed</span>", "9 open tasks", "1 more task is taken right now",
		`data-level="hard">Hard</button>`, `data-level="expert">Expert</button>`, `aria-label="Expert"><i></i><i></i><i></i><i></i></span>`, `data-kind="check">Add a security check</button>`, `data-kind="translation">Translate the website</button>`} {
		if !strings.Contains(page, want) {
			t.Errorf("the page has no %q", want)
		}
	}
	if strings.Index(page, "1 more task is taken") > strings.Index(page, `<ul class="board-list"`) {
		t.Error("the number of taken tasks is below the list, where nobody sees it")
	}
	if strings.Contains(page, "Taken &lt;b&gt;") || strings.Contains(page, "Add a feature") {
		t.Error("a taken task or a pull request is on the page")
	}
	if !strings.Contains(string(built["index.html"]), `href="contribute/">See all open tasks</a>`) {
		t.Error("the start page doesn't lead to the tasks")
	}

	s.Tasks = nil // without the internet, the page links to the tasks on GitHub
	built, _ = s.build()
	if page := string(built["contribute/index.html"]); !strings.Contains(page, "The open tasks are <a") || strings.Contains(page, "board-list") {
		t.Error("without tasks, the page must link to GitHub")
	}
	if strings.Contains(string(built["index.html"]), "See all open tasks") {
		t.Error("without tasks, the start page has no list of them")
	}
}
