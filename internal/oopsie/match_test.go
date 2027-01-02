package oopsie

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

func load(t *testing.T) (*Matcher, []handbook.Topic) {
	t.Helper()
	files := os.DirFS("../..")
	topics, err := handbook.LoadTopics(files)
	if err != nil {
		t.Fatalf("problems in handbook/oopsie/:\n%v", err)
	}
	words, err := handbook.LoadWords(files)
	if err != nil {
		t.Fatal(err)
	}
	if len(topics) == 0 || len(words.Common) == 0 {
		t.Fatal("handbook/oopsie/ is empty")
	}
	return New(topics, words), topics
}

// TestTopics checks that Oopsie finds each topic by its title and by everything in its "asks".
func TestTopics(t *testing.T) {
	m, topics := load(t)
	for _, topic := range topics {
		for _, ask := range append([]string{topic.Title}, topic.Asks...) {
			switch found := m.Find(ask); {
			case found.Topic == nil:
				t.Errorf("handbook/%s.md: Oopsie isn't sure about %q. Write more of the words that matter", topic.ID, ask)
			case found.Topic.ID != topic.ID:
				t.Errorf("handbook/%s.md: for %q, Oopsie takes %s. Write it in another way", topic.ID, ask, found.Topic.ID)
			}
		}
	}
}

// TestQuestions has questions that are in no topic. bot/bot.test.js reads the same file.
func TestQuestions(t *testing.T) {
	m, _ := load(t)
	data, err := os.ReadFile("testdata/questions.json")
	if err != nil {
		t.Fatal(err)
	}
	var questions struct {
		Answers map[string]string
		Stories map[string]string // longer ones
		Denied  []string          // the opposite of a topic
		Unknown []string
	}
	if err := json.Unmarshal(data, &questions); err != nil {
		t.Fatal(err)
	}
	ids := func(f Found) string {
		if f.Topic != nil {
			return f.Topic.ID
		}
		var all []string
		for _, one := range f.Maybe {
			all = append(all, one.ID)
		}
		return "only maybe: " + strings.Join(all, ", ")
	}
	for question, want := range questions.Answers {
		if found := m.Find(question); found.Topic == nil || found.Topic.ID != want {
			t.Errorf("%q gives %s, and not %s", question, ids(found), want)
		}
	}
	for story, want := range questions.Stories {
		found := m.Find(story)
		if found.Topic == nil || found.Topic.ID != want {
			t.Errorf("%q gives %s, and not %s", story, ids(found), want)
		}
		if found.Clear {
			t.Errorf("%q is a story, and no clear question", story)
		}
	}
	for _, text := range questions.Denied {
		if found := m.Find(text); found.Topic != nil || len(found.Maybe) == 0 {
			t.Errorf("%q gives %s. It must ask", text, ids(found))
		}
	}
	for _, question := range questions.Unknown {
		found := m.Find(question)
		if found.Topic != nil {
			t.Errorf("Oopsie is sure about %q, and answers with %s", question, found.Topic.ID)
		}
		for _, maybe := range found.Maybe {
			if maybe.Small {
				t.Errorf("for %q, Oopsie suggests %q", question, maybe.Title)
			}
		}
	}
}

func TestWorth(t *testing.T) {
	for text, want := range map[string]bool{"???": false, "": false, "aaaaaaaa": false, "abababababababab": false, "12345": false, "why": true, "hi": true, "黑客": true, "کۆمپیوتەرەکەم هاک کرا": true, "my screen is black": true} {
		if Worth(text) != want {
			t.Errorf("%q: got %v", text, !want)
		}
	}
}

func TestLongQuestion(t *testing.T) {
	m, _ := load(t)
	if f := m.Find(strings.Repeat("I have been hacked. ", 200)); f.Topic != nil || f.Maybe != nil {
		t.Error("a text that is too long for a question got an answer")
	}
}
