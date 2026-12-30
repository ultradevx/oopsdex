package discord

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ultradevx/oopsdex/internal/news"
)

// server is a Discord and a GitHub in one.
type server struct {
	*httptest.Server
	t       *testing.T
	posted  []message         // new messages, in this order
	changed map[string]string // the text of each changed message
	gone    string            // the id of a deleted message
	removed []string          // the ids that we deleted
	busy    int               // how many answers say that there are too many messages
	broken  bool
	commits string // JSON
	tasks   string // JSON
}

func start(t *testing.T) *server {
	t.Helper()
	before, waited := allowAnyAddress, wait
	allowAnyAddress = true
	wait = func(time.Duration) {}
	s := &server{t: t, changed: map[string]string{}, commits: `[]`, tasks: `[]`}
	mux := http.NewServeMux()
	mux.HandleFunc("/hook/", s.discord)
	mux.HandleFunc("/repos/a/b/issues", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, s.tasks) })
	mux.HandleFunc("/repos/a/b/compare/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"status":"ahead","commits":%s}`, s.commits)
	})
	mux.HandleFunc("/repos/a/b/commits/", func(w http.ResponseWriter, r *http.Request) {
		// The commit "7-ana" is from the pull request 7 of ana.
		number, author, _ := strings.Cut(strings.Split(r.URL.Path, "/")[5], "-")
		kind := "User"
		if author == "robot" {
			kind = "Bot"
		}
		fmt.Fprintf(w, `[{"number":%s,"title":"Add [error] %s","merged_at":"2026-12-17T10:00:00Z","user":{"login":%q,"type":%q}}]`, number, number, author, kind)
	})
	mux.HandleFunc("/search/issues", func(w http.ResponseWriter, r *http.Request) {
		count := 5
		if strings.Contains(r.URL.Query().Get("q"), "author:new") {
			count = 1
		}
		fmt.Fprintf(w, `{"total_count":%d}`, count)
	})
	s.Server = httptest.NewServer(mux)
	t.Cleanup(func() { s.Close(); allowAnyAddress = before; wait = waited })
	return s
}

func (s *server) discord(w http.ResponseWriter, r *http.Request) {
	if s.broken {
		w.WriteHeader(http.StatusBadGateway)
		return
	}
	if s.busy > 0 {
		s.busy--
		w.WriteHeader(http.StatusTooManyRequests)
		fmt.Fprint(w, `{"retry_after":0.5}`)
		return
	}
	if r.Method == http.MethodDelete {
		s.removed = append(s.removed, r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:])
		w.WriteHeader(http.StatusNoContent)
		return
	}
	var m message
	if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
		s.t.Error(err)
	}
	if m.Mentions.Parse == nil {
		s.t.Error("a message may mention people")
	}
	if q := r.URL.Query(); q.Get("wait") != "true" || q.Get("with_components") != "true" {
		s.t.Error("Discord ignores the boxes without with_components, and sends no id without wait")
	}
	if size := len([]rune(all(m))); size > 2000 && m.Boxes == nil {
		s.t.Errorf("a message has %d letters", size)
	}
	if _, id, ok := strings.Cut(r.URL.Path, "/messages/"); ok {
		if r.Method != http.MethodPatch || m.Name != "" {
			s.t.Error("a change must be a PATCH without a name")
		}
		if id == s.gone {
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprint(w, `{"code":10008,"message":"Unknown Message"}`)
			return
		}
		s.changed[id] = all(m)
		fmt.Fprintf(w, `{"id":%q}`, id)
		return
	}
	s.posted = append(s.posted, m)
	fmt.Fprintf(w, `{"id":"%d"}`, len(s.posted))
}

// all is the whole text of a message.
func all(m message) string {
	out := m.Content
	for _, b := range m.Boxes {
		out += "\n" + b.Text
	}
	var add func([]part)
	add = func(parts []part) {
		for _, p := range parts {
			out += p.Content + p.Label + "\n"
			add(p.Parts)
		}
	}
	add(m.Components)
	return out
}

func has(t *testing.T, name, text string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(text, w) {
			t.Errorf("%s: no %q in\n%s", name, w, text)
		}
	}
}

func problem(id int, product, day, severity, to string) news.Problem {
	return news.Problem{ID: fmt.Sprintf("CVE-2026-%d", id), Product: product, Day: day, Severity: severity,
		Title: fmt.Sprintf("title %d", id), Affected: []news.Range{{To: to}}}
}

func TestRun(t *testing.T) {
	s := start(t)
	s.tasks = `[{"title":"Add error: one","html_url":"https://x/1","author_association":"OWNER","created_at":"2026-12-16T00:00:00Z"},
		{"title":"Add error: taken","html_url":"https://x/2","author_association":"OWNER","assignees":[{}]},
		{"title":"Add error: from a stranger","html_url":"https://x/3","author_association":"NONE"},
		{"title":"Add service: [two](x)","html_url":"https://x/4","author_association":"COLLABORATOR","created_at":"2026-01-01T00:00:00Z"}]`
	n := &news.News{
		Checked:  time.Date(2026, 12, 17, 11, 0, 0, 0, time.UTC),
		Problems: []news.Problem{problem(10001, "PHP", "2026-12-16", "critical", "8.5.14"), problem(10002, "Redis", "2026-12-16", "high", "")},
		Versions: map[string][]news.Line{
			"PHP":   {{Name: "8.5", Started: "2026-12-01", Latest: "8.5.14"}, {Name: "8.2", Started: "2022-12-08", Latest: "8.2.37", Ends: "2027-01-31"}},
			"Redis": {{Name: "8.12", Started: "2026-01-01", Latest: "8.12.2"}},
		},
	}
	file := filepath.Join(t.TempDir(), "discord.json")
	var said []string
	job := Job{News: n, GitHub: GitHub{API: s.URL, Repo: "a/b"}, Commit: "first", Versions: Webhook(s.URL + "/hook/versions"),
		General: Webhook(s.URL + "/hook/general"), Say: func(text string) { said = append(said, text) }}
	run := func(at string) error {
		t.Helper()
		now, err := time.Parse("2006-01-02 15:04", at)
		if err != nil {
			t.Fatal(err)
		}
		said = nil
		return job.Run(file, now)
	}

	// The first time, there are two boards, and no old alert.
	if err := run("2026-12-17 11:17"); err != nil || len(s.posted) != 2 {
		t.Fatalf("got %d messages, want 2: %v", len(s.posted), err)
	}
	has(t, "versions", all(s.posted[0]), "🔴 **PHP** 8.5.14", "🟡 **Redis** no fix yet", "### New versions\n**PHP 8.5** 1 December",
		"### Support ends soon\n**PHP 8.2** 31 January 2027", "<t:1797505200:R>", "See all versions")
	has(t, "tasks", all(s.posted[1]), "**2 small tasks are open**, 1 of them are new", "• [one](<https://x/1>)", `• [\[two\](x)](<https://x/4>)`)
	if text := all(s.posted[1]); strings.Contains(text, "taken") || strings.Contains(text, "stranger") {
		t.Errorf("a task that isn't free, or not ours:\n%s", text)
	}
	if s.posted[0].Name != "Oopsie Alert" || !strings.HasSuffix(s.posted[0].Picture, "/alert.png") || !strings.Contains(strings.Join(said, ""), "pin it") {
		t.Errorf("got %q, %q and %q", s.posted[0].Name, s.posted[0].Picture, said)
	}

	// After that, the same messages change. Discord is busy at first.
	s.busy = 3
	job.Commit, s.commits = "second", `[{"sha":"7-ana"},{"sha":"8-a"},{"sha":"9-robot"},{"sha":"7-ana"}]`
	if err := run("2026-12-17 12:17"); err != nil || len(s.posted) != 3 || len(s.changed) != 2 {
		t.Fatalf("got %d new and %d changed messages, want 3 and 2: %v", len(s.posted), len(s.changed), err)
	}
	has(t, "thanks", all(s.posted[2]), "Your pull request is merged", `• **ana**: [Add \[error\] 7](<https://github.com/ultradevx/oopsdex/pull/7>)`)
	if strings.Contains(all(s.posted[2]), "robot") || strings.Contains(all(s.posted[2]), "/pull/8") {
		t.Error("it thanked a bot or the owner")
	}

	// After a second pull request on this day, a new message takes the place of the first one.
	job.Commit, s.commits = "third", `[{"sha":"10-new"}]`
	if err := run("2026-12-17 13:17"); err != nil || len(s.posted) != 4 || fmt.Sprint(s.removed) != "[3]" {
		t.Fatalf("got %d messages and removed %v, want 4 and the third: %v", len(s.posted), s.removed, err)
	}
	has(t, "thanks", all(s.posted[3]), "Your pull requests are merged", "**ana**", "**new**", "The first one from **new**. Welcome!")

	// Discord is down: nothing is lost, and the next run does it.
	s.broken, job.Role = true, "42"
	n.Versions["Go"] = []news.Line{{Name: "1.27", Started: "2026-08-01", Latest: "1.27.4"}}
	n.Problems = append(n.Problems, problem(10003, "Go", "2026-12-17", "critical", "1.27.4"))
	job.Commit, s.commits = "fourth", `[{"sha":"11-ben"}]`
	if err := run("2026-12-18 12:17"); err == nil || strings.Contains(err.Error(), "/hook/") {
		t.Errorf("got %v, want an error without the secret address", err)
	}
	s.broken, s.gone = false, "1"
	if err := run("2026-12-18 13:17"); err != nil || len(s.posted) != 7 {
		t.Fatalf("got %d messages, want one for the new day, and a new board: %v", len(s.posted), err)
	}
	has(t, "a new board for the deleted one", all(s.posted[5]), "## Update now")
	has(t, "a problem from the time when Discord was down", all(s.posted[4]), "🔴 **Go fixes 1 security problem**", "-# <@&42>")
	if got := s.posted[4].Mentions.Roles; len(got) != 1 || got[0] != "42" {
		t.Errorf("got the roles %v", got)
	}
	has(t, "the next day", all(s.posted[6]), "**ben**")
	if strings.Contains(all(s.posted[6]), "ana") {
		t.Error("yesterday's pull requests are in the message of today")
	}

	// Without the webhooks, or with a wrong one.
	job.Versions, job.General = "", ""
	if err := run("2026-12-18 14:17"); err != nil || len(said) != 5 {
		t.Errorf("got %v and %q", err, said)
	}
	allowAnyAddress = false
	job.General = "https://example.com/secret"
	if err := run("2026-12-18 14:17"); err == nil || strings.Contains(err.Error(), "secret\"") || strings.Contains(err.Error(), "example.com") {
		t.Errorf("got %v", err)
	}
	if err := os.WriteFile(file, []byte("broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := run("2026-12-18 14:17"); err == nil {
		t.Error("a broken file must not start everything again")
	}
}

func TestAlerts(t *testing.T) {
	n := &news.News{Versions: map[string][]news.Line{
		"PHP":    {{Name: "8.5", Started: "2025-11-20", Latest: "8.5.14"}},
		"Redis":  {{Name: "8.12", Started: "2026-11-01", Latest: "8.12.2"}},
		"Django": {{Name: "6.1", Started: "2026-08-05", Latest: "6.1.4"}},
	}}
	s := &state{Told: map[string]string{"long ago": "2026-01-01"}}
	check := func(name, at string, want ...[]string) {
		t.Helper()
		now, err := time.Parse("2006-01-02 15:04", at)
		if err != nil {
			t.Fatal(err)
		}
		got := s.alerts(n, now)
		if len(got) != len(want) {
			t.Fatalf("%s: got %d alerts, want %d: %v", name, len(got), len(want), got)
		}
		for i, a := range got {
			has(t, name, a.Content, want[i]...)
			s.tell(a.about, now.Format(time.DateOnly))
		}
	}
	check("nothing", "2026-12-17 09:17")
	n.Problems = []news.Problem{
		problem(10001, "PHP", "2026-12-17", "medium", "8.5.14"), problem(10002, "PHP", "2026-12-17", "critical", "8.5.14"),
		problem(10003, "PHP", "2026-12-17", "high", "8.5.14"), problem(10004, "PHP", "2026-12-17", "high", "8.5.14"),
		problem(10005, "PHP", "2026-12-01", "critical", "8.5.9"), // too old
		problem(10006, "Redis", "2026-12-17", "critical", ""),
		problem(10007, "Django", "2026-12-17", "medium", "6.1.4"), // only on the board
	}
	check("just published", "2026-12-17 10:17")
	n.Problems = append(n.Problems, problem(10008, "PHP", "2026-12-17", "low", "8.5.14"))
	check("more come", "2026-12-17 11:17")
	check("all are there", "2026-12-17 12:17",
		[]string{"🔴 **PHP fixes 5 security problems**\n1 of them is critical. **Update to 8.5.14.**", "• [title 10002](<https://www.cve.org/CVERecord?id=CVE-2026-10002>)", "… and 2 more"})
	check("once", "2026-12-17 13:17")
	if s.Told["long ago"] != "" {
		t.Error("old notes must go away")
	}
	n.Problems = append(n.Problems, problem(10009, "PHP", "2026-12-17", "critical", "8.5.14"))
	check("one a day", "2026-12-17 20:17")
	check("the next day", "2026-12-18 00:17",
		[]string{"🔴 **PHP fixes 1 security problem**\nThe severity is critical."}, []string{"🔴 **Redis: 1 security problem, no fix yet**", "It is also in the newest version, 8.12.2."})
	n.Versions["Redis"][0].Latest = "8.12.3"
	n.Problems[5].Affected[0].To = "8.12.3"
	check("the fix", "2026-12-20 00:17", []string{"🟢 **Redis fixes 1 security problem**", "The fix is out. Update to 8.12.3."})
	check("the fix once", "2026-12-21 00:17")
	n.Versions["PHP"] = append([]news.Line{{Name: "8.6", Started: "2026-12-22", Latest: "8.6.0"}}, n.Versions["PHP"]...)
	n.Versions["Redis"][0].Ends = "2027-01-10"
	check("a new version, and one that ends", "2026-12-22 00:17", []string{"🆕 **PHP 8.6 is out**"}, []string{"⏳ **Support ends soon**", "• **Redis 8.12** 10 January 2027"})
	check("both once", "2026-12-22 01:17")
	n.Problems = append(n.Problems, problem(10010, "Django", "2026-12-21", "high", "6.1.4"))
	check("a high one", "2026-12-22 02:17", []string{"🟡 **Django fixes 2 security problems**\n1 of them is high."})
}

// TestSafe checks that a title can't format a message, mention somebody or lead somewhere else.
func TestSafe(t *testing.T) {
	if got, want := link("x](https://evil.example) **b** <@&1>\n`c`", "https://a.example"), `[x\](https://evil.example) \*\*b\*\* \<@&1\> \`+"`c\\`](<https://a.example>)"; got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

func TestTaskBoard(t *testing.T) {
	var tasks []task
	for i := range 87 {
		tasks = append(tasks, task{Title: fmt.Sprintf("Add error: number %d", i), URL: "https://x"})
	}
	day := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	today, later, tomorrow := all(taskBoard(tasks, day)), all(taskBoard(tasks, day)), all(taskBoard(tasks, day.AddDate(0, 0, 1)))
	if today != later || strings.Count(today, "• [") != 3 || strings.Split(today, "• ")[1] == strings.Split(tomorrow, "• ")[1] {
		t.Errorf("want 3 tasks, and others on the next day:\n%s\n%s", today, tomorrow)
	}
	has(t, "no tasks", all(taskBoard(nil, day)), "All tasks are taken")
}
