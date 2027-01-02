package cli

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/mcp"
)

func TestMCPHelp(t *testing.T) {
	topics, err := mcpTopics(os.DirFS(repo))
	if err != nil {
		t.Fatal(err)
	}
	tools := mcpTools{topics: topics}
	ask := func(names ...string) (string, []jsonAnswer, bool) {
		data, _ := json.Marshal(map[string]any{"topics": names})
		r := tools.securityHelp(data)
		out, _ := r.Structured.(map[string]any)
		answers, _ := out["answers"].([]jsonAnswer)
		return r.Text, answers, r.Error
	}
	// What can't wait comes first, also if the AI named it last.
	text, answers, failed := ask("protect/two-step", "hacked/password-stolen", "hacked/remote")
	if failed || len(answers) != 3 || answers[0].ID != "hacked/remote" || answers[1].ID != "hacked/password-stolen" {
		t.Errorf("got %v", answers)
	}
	for _, want := range []string{"Somebody was on my computer (urgent)\n", "1. Take the computer offline now", "Page: https://oopsdex.com/guides/opened/remote/", "What is two-step login?\n", "nobody can say from here that they are clean"} {
		if !strings.Contains(text, want) {
			t.Errorf("%q is missing in:\n%s", want, text)
		}
	}
	i := slices.IndexFunc(tools.list(), func(tool mcp.Tool) bool { return tool.Name == "security_help" })
	input, _ := json.Marshal(tools.list()[i].Input)
	for _, want := range []string{`"protect/myself"`, `hacked/bank: Money is missing, or I gave somebody my card`} {
		if !strings.Contains(string(input), want) {
			t.Errorf("the AI can't choose %s", want)
		}
	}
	// Another AI talks with the person, so the small talk of our chat isn't for it.
	if slices.ContainsFunc(topics, func(t handbook.Topic) bool {
		return t.ID == "oopsie/about/hello" || strings.Contains(t.Answer, " below.") && t.ID != "oopsie/hacked/hacked"
	}) {
		t.Error("it has an answer that only makes sense in our chat")
	}
	for _, wrong := range [][]string{{}, {"nope"}, {"about/hello"}, {"a", "b", "c", "d"}} {
		if text, _, failed := ask(wrong...); !failed {
			t.Errorf("%v: got %s", wrong, text)
		}
	}
}

// Claude searched for "protect myself online", and got PostgreSQL and Angular. Advice comes first now, but only if it fits.
func TestMCPSearchAdvice(t *testing.T) {
	book := os.DirFS(repo)
	tools := mcpTools{look: lookFrom(book)}
	var err error
	if tools.topics, err = mcpTopics(book); err != nil {
		t.Fatal(err)
	}
	if tools.entries, err = handbook.LoadErrors(book); err != nil {
		t.Fatal(err)
	}
	if tools.checks, err = handbook.LoadChecks(book); err != nil {
		t.Fatal(err)
	}
	search := func(query string) []searchHit {
		data, _ := json.Marshal(map[string]string{"query": query})
		out, _ := tools.search(data).Structured.(map[string]any)
		hits, _ := out["results"].([]searchHit)
		return hits
	}
	for query, want := range map[string]string{"protect myself online": "protect/myself", "stolen password": "hacked/password-stolen", "phishing": "scam/is-it-a-scam", "laravel csrf": "php/laravel/", "port already in use": "", "npm packages need different versions of the same package": "js/npm/"} {
		hits := search(query)
		if len(hits) == 0 || !strings.Contains(hits[0].ID, want) || want == "" && hits[0].Kind == "advice" {
			t.Errorf("%s: got %+v", query, hits)
		}
		for _, h := range hits {
			if strings.HasPrefix(want, "protect") && h.Kind != "advice" {
				t.Errorf("%s: %s isn't about that", query, h.Title)
			}
		}
	}
	wrong := 0
	for i := 0; i < len(tools.entries); i += 12 { // all of them need a minute
		e := tools.entries[i]
		if hits := search(e.Title); !slices.ContainsFunc(hits, func(h searchHit) bool { return h.ID == e.ID }) {
			wrong++
			t.Logf("%s isn't there for its own title %q", e.ID, e.Title)
		}
	}
	if wrong > 0 {
		t.Errorf("%d errors", wrong)
	}
	data, _ := json.Marshal(map[string]string{"id": "protect/myself"})
	if r := tools.get(data); r.Error || !strings.Contains(r.Text, "Turn on two-step login") {
		t.Errorf("get_entry: %s", r.Text)
	}
}
