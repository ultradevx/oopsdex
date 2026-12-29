package discord

import (
	"archive/zip"
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/ultradevx/oopsdex/internal/news"
)

func added(path, day string) Entry {
	t, err := time.Parse("2006-01-02 15:04", day)
	if err != nil {
		panic(err)
	}
	return Entry{Path: path, Title: "about " + path[strings.LastIndex(path, "/")+1:], Added: t}
}

func at(t *testing.T, text string) time.Time {
	t.Helper()
	return added("x", text).Added
}

func TestShelf(t *testing.T) {
	entries := []Entry{
		added("errors/php/laravel/one", "2026-12-01 10:00"), added("errors/php/two", "2026-12-17 09:00"),
		added("errors/js/three", "2026-12-10 10:00"), added("services/four", "2026-12-16 10:00"), added("security/go/five", "2026-12-16 10:00"),
	}
	board := all(errorShelf.board(entries, at(t, "2026-12-17 10:00")))
	has(t, "errors", board, "Oopsdex knows **3 errors**", "**PHP** 2, **JavaScript** 1",
		"• [about two](<https://oopsdex.ultradevx.dev/errors/php/two/>)\n• Service: [about four](<https://github.com/ultradevx/oopsdex/blob/main/handbook/services/four.md>)")
	if strings.Contains(board, "five") {
		t.Error("a security check is in #errors")
	}
	has(t, "security", all(securityShelf.board(entries, at(t, "2026-12-17 10:00"))), "**1 security check", "about five")

	a, some := arrivals{}.add(errorShelf.of(entries), at(t, "2026-12-17 10:00"))
	if some {
		t.Error("the first time, nothing is new")
	}
	if a, some = a.add(errorShelf.of(entries), at(t, "2026-12-17 11:00")); some {
		t.Error("nothing came, but it tells something")
	}
	step := func(now string, want ...string) {
		t.Helper()
		if a, some = a.add(errorShelf.of(entries), at(t, now)); !some {
			t.Fatal("it missed a new one")
		}
		has(t, now, a.message(errorShelf).Content, want...)
	}
	entries = append(entries, added("errors/go/six", "2026-12-17 12:00"))
	step("2026-12-17 12:10", "**1 new in the handbook**", "about six")
	entries = append(entries, added("services/seven", "2026-12-17 13:00"))
	step("2026-12-17 13:10", "**2 new in the handbook**", "about seven", "about six")
	entries = append(entries, added("errors/go/eight", "2026-12-18 09:00"))
	step("2026-12-18 09:10", "**1 new in the handbook**", "about eight")
	for i := range 40 {
		e := added("errors/go/many", "2026-12-18 10:00")
		e.Title = fmt.Sprint(i, strings.Repeat(" long", 15))
		entries = append(entries, e)
	}
	step("2026-12-18 10:10", "**41 new", "and 33 more")
	if size := len([]rune(a.message(errorShelf).Content)); size > 2000 {
		t.Errorf("the message has %d letters", size)
	}
}

func TestReviews(t *testing.T) {
	s := start(t)
	state5, runs := `"state":"open"`, `{"id":10,"event":"pull_request_target","status":"completed","display_title":"Ask for a review of #5"}`
	gone := false
	reviews := map[string]string{
		"6": `[{"state":"APPROVED","commit_id":"new","author_association":"OWNER","user":{"login":"a"}}]`,
		"7": `[{"state":"APPROVED","commit_id":"new","author_association":"OWNER","user":{"login":"a"}},{"state":"CHANGES_REQUESTED","commit_id":"new","author_association":"COLLABORATOR","user":{"login":"b"}}]`,
		"8": `[{"state":"CHANGES_REQUESTED","commit_id":"old","author_association":"OWNER","user":{"login":"a"}}]`,
		"9": `[{"state":"APPROVED","commit_id":"new","author_association":"NONE","user":{"login":"stranger"}}]`,
	}
	pull := func(number int, more string) string {
		return fmt.Sprintf(`{"number":%d,"title":"Pull %d","user":{"login":"ana"},"head":{"sha":"new"},"author_association":"NONE","created_at":"2026-12-17T10:00:00Z",%s}`, number, number, more)
	}
	github := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/repos/a/b/"), "/"); {
		case r.URL.Path == "/repos/a/b/pulls":
			var list []string
			for n := 5; n < 10; n++ {
				if n > 5 || state5 == `"state":"open"` && !gone {
					list = append(list, pull(n, `"state":"open"`))
				}
			}
			fmt.Fprintf(w, "[%s]", strings.Join(append(list, pull(11, `"draft":true`)), ","))
		case parts[0] == "pulls" && len(parts) == 3:
			fmt.Fprint(w, reviews[parts[1]]+map[bool]string{true: "[]"}[reviews[parts[1]] == ""])
		case parts[0] == "pulls" && gone:
			http.NotFound(w, r)
		case parts[0] == "pulls":
			fmt.Fprint(w, pull(5, state5))
		case parts[1] == "workflows":
			fmt.Fprintf(w, `{"workflow_runs":[%s]}`, runs)
		case parts[3] == "artifacts":
			fmt.Fprintf(w, `{"artifacts":[{"name":"other"},{"name":"review-%s"}]}`, map[string]string{"20": "5-1", "21": "5-666", "23": "5-777"}[parts[2]])
		default:
			t.Errorf("unexpected %s", r.URL)
		}
	}))
	defer github.Close()
	hub, hook := GitHub{API: github.URL, Repo: "a/b"}, Webhook(s.URL+"/hook/updates")
	job := Job{News: &news.News{}, GitHub: hub, Updates: hook, Say: func(string) {}}
	file := filepath.Join(t.TempDir(), "discord.json")
	run := func() {
		t.Helper()
		if err := job.Run(file, at(t, "2026-12-17 12:00")); err != nil {
			t.Fatal(err)
		}
	}

	name, numbers, err := AskForReview(hub, hook, "42", 10)
	if err != nil || name != "review-5-1" || len(numbers) != 1 {
		t.Fatalf("got %q, %v, %v", name, numbers, err)
	}
	has(t, "a new one", s.posted[0].Content, "👀 **New pull request** [Pull 5](<https://github.com/ultradevx/oopsdex/pull/5>) by ana", "their first one", "<@&42>")

	run() // the first time, it only remembers where to start
	has(t, "list", all(s.posted[1]), "**3 wait for a review.**", "[Pull 5]", "[Pull 8]", "[Pull 9]",
		"### Approved, ready to merge\n• [Pull 6]", "### Wait for a change by the author\n• [Pull 7]")
	if strings.Contains(all(s.posted[1]), "Pull 11") {
		t.Error("a draft is in the list")
	}

	// Run 21 is from a pull request that brings its own review.yml, and 22 isn't ready.
	runs = `{"id":22,"event":"pull_request_target","status":"in_progress"},{"id":21,"event":"pull_request","status":"completed"},{"id":20,"event":"pull_request_target","status":"completed"},` + runs
	run()
	if s.changed["1"] != "" {
		t.Error("it changed the message of an open pull request")
	}
	state5 = `"state":"closed","merged_at":"2026-12-17T11:00:00Z"`
	run()
	if got := s.changed["1"]; !strings.HasPrefix(got, "✅ **Merged** [Pull 5]") || s.changed["666"] != "" {
		t.Errorf("got %q and %q", got, s.changed["666"])
	}
	delete(s.changed, "1")
	run()
	if s.changed["1"] != "" || len(s.posted) != 2 {
		t.Error("it is done, and must not change again")
	}

	// GitHub deleted a pull request that has a message. That doesn't stop the channel.
	runs = `{"id":23,"event":"pull_request_target","status":"completed"},{"id":22,"event":"pull_request_target","status":"completed"},` + runs[strings.Index(runs, `{"id":21`):]
	gone = true
	run()
	if got := s.changed["777"]; got != "⚪ **Deleted on GitHub:** pull request #5" {
		t.Errorf("got %q", got)
	}
	delete(s.changed, "777")
	run()
	if s.changed["777"] != "" {
		t.Error("it changed the message of a deleted pull request again")
	}
}

// TestTogether opens many pull requests at once.
func TestTogether(t *testing.T) {
	s := start(t)
	closed := map[int]string{}
	pull := func(n int) string {
		author, more := "mustafa", `"state":"open"`
		switch n {
		case 40:
			author = "a" // the owner of a/b
		case 41:
			more = `"state":"open","draft":true`
		}
		if closed[n] != "" {
			more = closed[n]
		}
		return fmt.Sprintf(`{"number":%d,"title":"Explain the error number_%d in some long and difficult program","user":{"login":%q},"head":{"sha":"new"},"author_association":"COLLABORATOR",%s}`, n, n, author, more)
	}
	var runs []string // the newest first
	begin := func(number int, event, conclusion string) {
		status := "completed"
		if conclusion == "" {
			status = "in_progress"
		}
		runs = append([]string{fmt.Sprintf(`{"id":%d,"event":%q,"status":%q,"conclusion":%q,"display_title":"Ask for a review of #%d"}`,
			100+len(runs), event, status, conclusion, number)}, runs...)
	}
	last := func() int64 { return int64(99 + len(runs)) }
	artifacts, file := `{"artifacts":[]}`, bytes.Buffer{}
	asked := 0
	github := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/repos/a/b/"), "/"); {
		case r.URL.Path == "/repos/a/b/pulls":
			var list []string
			for n := 1; n < 60 && r.URL.Query().Get("page") == "1"; n++ {
				if closed[n] == "" {
					list = append(list, pull(n))
				}
			}
			fmt.Fprintf(w, "[%s]", strings.Join(list, ","))
		case parts[0] == "pulls" && len(parts) == 3:
			fmt.Fprint(w, "[]")
		case parts[0] == "pulls":
			n, _ := strconv.Atoi(parts[1])
			asked++
			fmt.Fprint(w, pull(n))
		case parts[1] == "workflows":
			page, _ := strconv.Atoi(r.URL.Query().Get("page"))
			from := min(len(runs), (page-1)*100)
			fmt.Fprintf(w, `{"workflow_runs":[%s]}`, strings.Join(runs[from:min(len(runs), from+100)], ","))
		case parts[1] == "artifacts" && parts[2] == "9":
			w.Write(file.Bytes())
		case parts[3] == "artifacts" && parts[2] == fmt.Sprint(last()):
			fmt.Fprint(w, artifacts)
		case parts[3] == "artifacts":
			fmt.Fprint(w, `{"artifacts":[]}`)
		default:
			t.Errorf("unexpected %s", r.URL)
		}
	}))
	defer github.Close()
	hub, hook := GitHub{API: github.URL, Repo: "a/b"}, Webhook(s.URL+"/hook/updates")
	job := Job{News: &news.News{}, GitHub: hub, Updates: hook, Say: func(string) {}}
	notes := filepath.Join(t.TempDir(), "discord.json")
	run := func() {
		t.Helper()
		if err := job.Run(notes, at(t, "2026-12-29 12:00")); err != nil {
			t.Fatal(err)
		}
	}

	begin(1, "pull_request_target", "success") // this one had its message already
	run()
	for n := 2; n <= 51; n++ {
		begin(n, "pull_request_target", "cancelled")
	}
	begin(52, "pull_request", "cancelled") // the pull request brings its own review.yml
	begin(3, "pull_request_target", "")    // opened again. This is the run that asks
	begin(53, "pull_request_target", "")   // newer than the run that asks
	name, numbers, err := AskForReview(hub, hook, "42", last()-1)
	if err != nil || name != "reviews-2" {
		t.Fatalf("got %q, %v", name, err)
	}
	if len(numbers) != 48 || slices.Contains(numbers, 1) || slices.Contains(numbers, 40) || slices.Contains(numbers, 41) || slices.Contains(numbers, 53) {
		t.Errorf("got %d: %v", len(numbers), numbers)
	}
	m := s.posted[1]
	has(t, "the message", m.Content, "👀 **48 new pull requests** by mustafa\n", "<@&42>")
	if strings.Count(m.Content, "<@&") != 1 || m.Flags != 0 || len(m.Mentions.Roles) != 1 {
		t.Error("one message mentions the reviewers once, and shows its box")
	}
	has(t, "the list", m.Boxes[0].Text, `• [Explain the error number\_2 in some`, "/pull/2>)\n", "… and ", "more. [All open pull requests]")
	if size := len([]rune(m.Boxes[0].Text)); size > boxSize || size < boxSize-400 {
		t.Errorf("the list has %d letters", size)
	}

	// website.yml reads the artifact, and changes the message after a merge.
	runs = runs[1:]
	runs[0] = strings.Replace(runs[0], `"in_progress","conclusion":""`, `"completed","conclusion":"success"`, 1)
	artifacts = `{"artifacts":[{"id":9,"name":"reviews-2"}]}`
	z := zip.NewWriter(&file)
	f, _ := z.Create("numbers.json")
	json.NewEncoder(f).Encode(numbers)
	z.Close()
	run()
	if s.changed["2"] != "" {
		t.Error("nothing is merged, but the message changed")
	}
	closed[2], closed[4] = `"state":"closed","merged_at":"2026-12-29T11:00:00Z"`, `"state":"closed"`
	run()
	has(t, "after a merge", s.changed["2"], "👀 **48 new pull requests** by mustafa\n1 merged, 1 closed without a merge, 46 open")
	delete(s.changed, "2")
	asked = 0
	run()
	if s.changed["2"] != "" || asked != 0 {
		t.Errorf("nothing is new, but it changed the message or asked GitHub %d times", asked)
	}
	for _, n := range numbers {
		closed[n] = cmp.Or(closed[n], closed[2])
	}
	run()
	has(t, "at the end", s.changed["2"], "✅ **48 pull requests** by mustafa are done\n47 merged, 1 closed without a merge, 0 open", "✅ [Explain")
	delete(s.changed, "2")
	run()
	if s.changed["2"] != "" {
		t.Error("it is done, and must not change again")
	}

	// Two people at the same time.
	one, two := request{Number: 1, Title: "One", Author: "NONE"}, request{Number: 2, Title: "Two"}
	one.User.Login, two.User.Login = "ana", "ben"
	m = together([]request{one, two})
	has(t, "two people", m.Content, "**2 new pull requests** by ana and ben", "New here: ana! The tests only start")
	has(t, "two people", m.Boxes[0].Text, "• [One](<https://github.com/ultradevx/oopsdex/pull/1>) by ana\n", ") by ben")
	if got := people([]string{"a", "b", "c", "d", "e"}); got != "a, b, c and 2 more" {
		t.Errorf("got %q", got)
	}
}

// TestLong checks that nobody can break a message with long titles.
func TestLong(t *testing.T) {
	var list []request
	var day thanks
	for i := range 60 {
		r := request{Number: 10000 + i, Title: strings.Repeat("long ", 51), next: []string{waitsReview, waitsAuthor, waitsMerge}[i%3]}
		r.User.Login = strings.Repeat("a", 39)
		list = append(list, r)
		if size := len([]rune(together(list).Content)); size > 1900 {
			t.Errorf("the message has %d letters", size)
		}
		day.Pulls = append(day.Pulls, pull{r.Number, r.Title, fmt.Sprint(r.User.Login[:37], i), true})
	}
	if size := len([]rune(all(requestBoard(list, time.Now())))); size > 4000 {
		t.Errorf("the list has %d letters", size)
	}
	if size := len([]rune(day.message().Content)); size > 2000 {
		t.Errorf("the thank-you has %d letters", size)
	}
}
