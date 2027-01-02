package handbook

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strings"
)

// Topic is something that somebody can ask Oopsie, with the answer. Oopsie answers on our website and in the desktop app.
type Topic struct {
	ID     string // like "oopsie/hacked/hacked"
	Title  string
	Asks   []string // how people ask for it
	Urgent bool     // somebody needs help now
	First  bool     // and before everything else that is urgent, because somebody loses more with each minute
	Small  bool     // small talk, like "hello". It only counts if nothing else is in the message
	Do     []string // what Oopsie can offer to do in the app, from OopsieActions
	Page   string   // the page of our website about it, like "hacked/"
	Links  []string
	Answer string
	InApp  string   // the answer in the app, if it is another one
	Others []string // more answers for small talk, so that Oopsie doesn't always say the same
}

// OnlyInChat says that an answer only makes sense in the chat of Oopsie, like "hello" or "Press the button below". The MCP
// servers leave these out: there, another AI talks with the person.
func (t Topic) OnlyInChat() bool { return t.Small || slices.Contains(chatTopics, t.ID) }

var chatTopics = []string{"oopsie/about/contribute", "oopsie/about/cooperate", "oopsie/about/privacy", "oopsie/about/support", "oopsie/about/who-are-you"}

// OopsieActions are all things that Oopsie can offer in the app. The app says what each one does, what the risk is and how to
// undo it, and does it only after a click. So neither a file of the handbook nor the AI can bring a new one.
var OopsieActions = []string{
	"block-remote", "check-oopsdex", "empty-clipboard", "env-open", "env-show", "hacked", "hacked-command", "hacked-file", "hacked-locked",
	"hacked-password", "hacked-person", "mail", "open-antivirus", "open-code", "open-errors", "open-firewall", "open-history", "open-malware",
	"open-net", "open-network", "open-packages", "open-ports", "open-quarantine", "open-rules", "open-scan", "open-secrets", "open-settings", "open-starts",
	"open-updates", "open-users", "scam", "scan", "scan-all", "scan-weekly", "start-with-computer", "update", "watch-copied", "watch-downloads",
}

var topicFormat = format{
	keys:     []string{"asks", "urgent", "small", "do", "page"},
	quoted:   []string{"asks"},
	sections: []string{"Answer"},
	more:     []string{"In the app", "Other answers"},
}

const oopsieFolder = "handbook/oopsie"

// LoadTopics reads every file in handbook/oopsie/.
func LoadTopics(files fs.FS) ([]Topic, error) {
	if _, err := fs.Stat(files, oopsieFolder); errors.Is(err, fs.ErrNotExist) {
		return nil, nil // a handbook without them, like in the tests of other packages
	}
	return load(files, oopsieFolder, func(id, text string) (Topic, error) { return ParseTopic("oopsie/"+id, text) })
}

// ParseTopic reads one topic.
func ParseTopic(id, text string) (Topic, error) {
	d, err := topicFormat.parse(text)
	if err != nil {
		return Topic{}, err
	}
	parts := strings.Split(id, "/")
	if len(parts) != 3 || !familyID.MatchString(parts[1]) || !familyID.MatchString(parts[2]) {
		return Topic{}, errors.New("the file must be in a folder of handbook/oopsie/, with only small letters, numbers and - in both names")
	}
	t := Topic{ID: id, Title: d.header["title"][0], Asks: d.header["asks"], Do: d.header["do"], Links: d.header["links"],
		Answer: strings.TrimSpace(d.sections["Answer"]), InApp: strings.TrimSpace(d.sections["In the app"])}
	if len(t.Asks) < 3 {
		return Topic{}, errors.New("asks needs at least 3 ways to ask for it, in the words of somebody who doesn't know computers")
	}
	if slices.Equal(d.header["urgent"], []string{"first"}) {
		t.First, d.header["urgent"] = true, []string{"yes"}
	}
	for key, is := range map[string]*bool{"urgent": &t.Urgent, "small": &t.Small} {
		if value := d.header[key]; len(value) > 0 {
			if *is = slices.Equal(value, []string{"yes"}); !*is {
				return Topic{}, fmt.Errorf("%s can only be yes, and urgent also first. Leave the line out if it isn't", key)
			}
		}
	}
	for _, action := range t.Do {
		if !slices.Contains(OopsieActions, action) {
			return Topic{}, fmt.Errorf("do: Oopsie can't do %q. It can do: %s", action, strings.Join(OopsieActions, ", "))
		}
	}
	if page := d.header["page"]; len(page) > 0 {
		if t.Page = page[0]; len(page) > 1 || strings.Contains(t.Page, ":") || strings.HasPrefix(t.Page, "/") || !strings.HasSuffix(t.Page, "/") {
			return Topic{}, errors.New("page must be one page of our website, like hacked/")
		}
	}
	for _, other := range strings.Split(strings.ReplaceAll(d.sections["Other answers"], "\r\n", "\n"), "\n\n") {
		if other = strings.TrimSpace(other); other != "" {
			t.Others = append(t.Others, other)
		}
	}
	if len(t.Others) > 0 && !t.Small {
		return Topic{}, errors.New("only small talk can have other answers. Everything else needs one good answer")
	}
	for name, answer := range map[string]string{"Answer": t.Answer, "In the app": t.InApp, "Other answers": strings.Join(t.Others, "\n\n")} {
		if n := len([]rune(answer)); n > 900 || n < 20 && (n > 0 || name == "Answer") {
			return Topic{}, fmt.Errorf("%q has %d characters: write from 20 to 900, because nobody reads more in a chat", name, n)
		}
	}
	return t, nil
}

// Words says which words Oopsie doesn't count, and which ones mean the same.
type Words struct {
	Common []string   `json:"common"`
	Same   [][]string `json:"same"`
}

// LoadWords reads handbook/oopsie/words.json.
func LoadWords(files fs.FS) (Words, error) {
	var w Words
	data, err := fs.ReadFile(files, oopsieFolder+"/words.json")
	if errors.Is(err, fs.ErrNotExist) {
		return w, nil
	}
	if err != nil {
		return w, err
	}
	if err := json.Unmarshal(data, &w); err != nil {
		return w, fmt.Errorf("%s/words.json: %w", oopsieFolder, err)
	}
	return w, nil
}
