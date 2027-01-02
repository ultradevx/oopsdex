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
