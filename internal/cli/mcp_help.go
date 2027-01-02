package cli

import (
	"cmp"
	"encoding/json"
	"fmt"
	"io/fs"
	"slices"
	"strings"
	"unicode"

	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/mcp"
)

// The tool security_help: the answers of Oopsie for everybody, not only for developers. bot/mcp.js has the same one online. The
// AI chooses from the titles, so it works in every language.

const (
	helpDescription = "Gives reviewed advice about hacks, scams and protection for everybody, not only for developers: after somebody was hacked or lost money, for a stolen password, a strange link, file, call or message, " +
		"and for how to protect a computer, a phone, accounts, children or the Wi-Fi at home. Also how the free Oopsdex app works. Use it when somebody is worried about something like that, or asks how to stay protected. " +
		"Choose the topics that fit. Returns what to do for each, the most urgent first, with its page. It sends nothing."
	helpLimits = "This tool didn't look at the computer, the phone or the account. So nobody can say from here that they are clean."
	mostTopics = 3
)

type jsonAnswer struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Urgent bool   `json:"urgent"`
	Answer string `json:"answer"`
	Page   string `json:"page"`
}

// mcpTopics are the topics without the small talk of our chat.
func mcpTopics(book fs.FS) ([]handbook.Topic, error) {
	topics, err := handbook.LoadTopics(book)
	return slices.DeleteFunc(topics, handbook.Topic.OnlyInChat), err
}

func topicName(t handbook.Topic) string { return strings.TrimPrefix(t.ID, "oopsie/") }

// topicLines are the topics that the AI can choose from.
func (t mcpTools) topicLines(before string) string {
	var lines []string
	for _, topic := range t.topics {
		lines = append(lines, before+topicName(topic)+": "+topic.Title)
	}
	return strings.Join(lines, "\n")
}

func (t mcpTools) helpTool(schema func(properties map[string]any, required ...string) map[string]any) mcp.Tool {
	names := []string{}
	for _, topic := range t.topics {
		names = append(names, topicName(topic))
	}
	return mcp.Tool{
		Name:        "security_help",
		Title:       "Get help after a hack, and stay protected",
		Description: helpDescription,
		Input: schema(map[string]any{"topics": map[string]any{
			"type": "array", "minItems": 1, "maxItems": mostTopics, "items": map[string]any{"type": "string", "enum": names},
			"description": "One to three topics, the most important one first:\n" + t.topicLines(""),
		}}, "topics"),
		ReadOnly: true,
		Call:     t.securityHelp,
	}
}

func (t mcpTools) securityHelp(data json.RawMessage) mcp.Result {
	var a struct{ Topics []string }
	if err := arguments(data, &a); err != nil {
		return mcp.Failed("%v", err)
	}
	if len(a.Topics) == 0 || len(a.Topics) > mostTopics {
		return mcp.Failed("topics must be a list with 1 to %d topics.", mostTopics)
	}
	var chosen []handbook.Topic
	for n, name := range a.Topics {
		i := slices.IndexFunc(t.topics, func(topic handbook.Topic) bool { return topicName(topic) == name })
		if i < 0 {
			return mcp.Failed("There is no such topic. These exist:\n%s", t.topicLines("- "))
		}
		if !slices.Contains(a.Topics[:n], name) {
			chosen = append(chosen, t.topics[i])
		}
	}
	urgent := func(topic handbook.Topic) int {
		switch {
		case topic.First:
			return 2
		case topic.Urgent:
			return 1
		}
		return 0
	}
	slices.SortStableFunc(chosen, func(a, b handbook.Topic) int { return urgent(b) - urgent(a) })
	return adviceResult(chosen)
}

func topicPage(t handbook.Topic) string { return website + cmp.Or(t.Page, "oopsie/") }

func adviceResult(topics []handbook.Topic) mcp.Result {
	answers, parts := []jsonAnswer{}, []string{}
	for _, topic := range topics {
		note := ""
		if topic.Urgent {
			note = " (urgent)"
		}
		answers = append(answers, jsonAnswer{topicName(topic), topic.Title, topic.Urgent, topic.Answer, topicPage(topic)})
		parts = append(parts, fmt.Sprintf("%s%s\n\n%s\n\nPage: %s", topic.Title, note, topic.Answer, topicPage(topic)))
	}
	return mcp.Result{Text: strings.Join(append(parts, helpLimits), "\n\n---\n\n"), Structured: map[string]any{"answers": answers}}
}

// adviceFor gives the advice for a search, or nothing if it isn't clear. The topics about our app and about code stay out:
// "port" and "package" are words of developers too.
func (t mcpTools) adviceFor(query string) []handbook.Topic {
	finder, err := t.look.advice()
	if err != nil {
		return nil
	}
	found := finder.Find(query)
	if found.Topic == nil {
		return nil
	}
	return append([]handbook.Topic{*found.Topic}, found.Also...)
}

// sameWords says whether at least half of the words of a title are in a search.
func sameWords(query, title string) bool {
	words := func(text string) []string {
		return strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '.' })
	}
	has, all, both := words(query), words(title), 0
	for _, w := range all {
		if slices.Contains(has, w) {
			both++
		}
	}
	return both*2 >= len(all)
}
