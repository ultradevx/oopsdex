package oopsie

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/ultradevx/oopsdex/app/internal/blocks"
	files "github.com/ultradevx/oopsdex/handbook"
	"github.com/ultradevx/oopsdex/internal/handbook"
)

// world is a chat with a server that writes down what it gets.
type world struct {
	*Oopsie
	sent   []map[string]any
	status int
	answer string
	did    []string
	fails  error
}

func start(t *testing.T) *world {
	t.Helper()
	topics, err := handbook.LoadTopics(files.Files)
	if err != nil {
		t.Fatal(err)
	}
	words, err := handbook.LoadWords(files.Files)
	if err != nil {
		t.Fatal(err)
	}
	checks, err := handbook.LoadChecks(files.Files)
	if err != nil {
		t.Fatal(err)
	}
	w := &world{status: 200, answer: `{"answer": "Turn it around.", "do": "scan"}`}
	server := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		got := map[string]any{"path": r.URL.Path, "agent": r.Header.Get("User-Agent")}
		json.Unmarshal(data, &got)
		w.sent = append(w.sent, got)
		rw.WriteHeader(w.status)
		io.WriteString(rw, w.answer)
	}))
	t.Cleanup(server.Close)
	w.Oopsie = New(Options{Topics: topics, Words: words, Checks: checks, Server: Server{Address: server.URL, About: "the app, 1.2.3"},
		Errors: func(text string) (string, []blocks.Block, []blocks.Block) {
			if strings.Contains(text, "ERESOLVE") {
				return "npm can't install", blocks.Of("Two versions."), blocks.Of("1. Update it.")
			}
			return "", nil, nil
		}})
	actions := map[string]Action{}
	for _, name := range handbook.OopsieActions {
		actions[name] = Action{Title: name, Does: "d", Risk: "r", Undo: "u", Yes: "y", Do: func() (Result, error) {
			w.did = append(w.did, name)
			return Result{Says: "Done.", Page: "home", Mail: name == "mail"}, w.fails
		}}
	}
	actions["open-rules"] = Action{Title: "no", Has: func() bool { return false }}
	w.Can(actions)
	return w
}

func (w *world) say(t *testing.T, text string) Line {
	t.Helper()
	if _, err := w.Say(text); err != nil {
		t.Fatal(err)
	}
	return w.last()
}

func (w *world) last() Line { lines := w.View().Lines; return lines[len(lines)-1] }

func TestNothingHappensWithoutYes(t *testing.T) {
	w := start(t)
	l := w.say(t, "please scan my laptop")
	if len(l.Cards) != 3 || l.Cards[0].State != Offer {
		t.Fatalf("got %+v", l.Cards)
	}
	card := l.Cards[0].ID
	if _, err := w.Answer(card, true); err == nil {
		t.Error("a yes counted before somebody could read the risk")
	}
	if err := w.Choose(card); err != nil {
		t.Fatal(err)
	}
	if len(w.did) != 0 {
		t.Fatalf("it did %v without a yes", w.did)
	}
	page, err := w.Answer(card, true)
	if err != nil || page != "home" || len(w.did) != 1 || w.did[0] != "scan" {
		t.Fatalf("got %q, %v, and it did %v", page, err, w.did)
	}
	if _, err := w.Answer(card, true); err == nil || len(w.did) != 1 {
		t.Error("one yes counted twice")
	}
	if c := w.last().Cards[0]; c.State != Done || c.Says != "Done." {
		t.Errorf("got %+v", c)
	}
	if len(w.sent) != 0 {
		t.Errorf("it sent %v", w.sent)
	}
}

func TestNo(t *testing.T) {
	w := start(t)
	card := w.say(t, "update oopsdex").Cards[0]
	if card.State != Asks {
		t.Fatal("a single action can be read at once")
	}
	if _, err := w.Answer(card.ID, false); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Answer(card.ID, true); err == nil || len(w.did) != 0 {
		t.Error("a yes counted after a no")
	}
}

func TestTypedYes(t *testing.T) {
	w := start(t)
	w.say(t, "update oopsdex")
	if w.say(t, "Yes, please!"); len(w.did) != 1 {
		t.Errorf("it did %v", w.did)
	}
	// An old question, or one of several, doesn't get it.
	if w.say(t, "yes"); len(w.did) != 1 {
		t.Errorf("it did %v", w.did)
	}
	w.Forget()
	w.say(t, "scan my computer")
	if w.say(t, "yes"); len(w.did) != 1 {
		t.Errorf("nobody knows what this yes is for, and it did %v", w.did)
	}
	w.Forget()
	w.say(t, "update oopsdex")
	w.say(t, "what is oopsdex")
	if w.say(t, "yes"); len(w.did) != 1 {
		t.Errorf("the yes came after another question, and it did %v", w.did)
	}
}

func TestFailedAction(t *testing.T) {
	w := start(t)
	w.fails = errors.New("the disk is gone")
	card := w.say(t, "update oopsdex").Cards[0]
	if page, err := w.Answer(card.ID, true); err != nil || page != "" {
		t.Errorf("got %q, %v", page, err)
	}
	if c := w.last().Cards[0]; c.State != Failed || !strings.Contains(c.Says, "the disk is gone") {
		t.Errorf("got %+v", c)
	}
}

func TestOnlyWhatThisComputerHas(t *testing.T) {
	w := start(t)
	for _, c := range w.say(t, "turn off remote desktop").Cards {
		if c.Title == "no" {
			t.Error("it offers something that this computer doesn't have")
		}
	}
}

func TestAI(t *testing.T) {
	w := start(t)
	l := w.say(t, "my screen is upside down, write to sara@shop.io, token=abc123secret")
	if l.Send == nil || l.Send.State != Asks || len(w.sent) != 0 {
		t.Fatalf("got %+v, and it sent %v", l, w.sent)
	}
	for _, private := range []string{"sara@shop.io", "abc123secret"} {
		if strings.Contains(l.Send.Text, private) {
			t.Errorf("it would send %s: %s", private, l.Send.Text)
		}
	}
	if err := w.Ask(l.ID, true); err != nil {
		t.Fatal(err)
	}
	if len(w.sent) != 1 || w.sent[0]["question"] != l.Send.Text || w.sent[0]["path"] != "/ask" || w.sent[0]["agent"] != "Oopsdex" || len(w.sent[0]) != 4 {
		t.Fatalf("it must send exactly what it showed, and not %v", w.sent)
	}
	answer := w.last()
	if !answer.AI || answer.Text != "Turn it around." || len(answer.Cards) != 1 || answer.Cards[0].State != Asks || len(w.did) != 0 {
		t.Errorf("got %+v, and it did %v", answer, w.did)
	}
	if err := w.Ask(l.ID, true); err == nil {
		t.Error("it can be sent twice")
	}
}

// TestStory checks that Oopsie reads a whole message, says what it understood, and offers the rest.
func TestStory(t *testing.T) {
	w := start(t)
	l := w.say(t, "Hi! I typed my password on a fake page. Then a man called me and I gave him access with anydesk.")
	if !l.Urgent || l.Got == "" || len(l.Maybe) == 0 || !l.Doubt {
		t.Fatalf("got %+v", l)
	}
	if err := w.Doubt(l.ID); err != nil || len(w.sent) != 0 {
		t.Fatalf("%v, and it sent %v", err, w.sent)
	}
	if s := w.last().Send; s == nil || s.State != Asks || !strings.Contains(s.Text, "anydesk") {
		t.Errorf("got %+v", s)
	}
	if err := w.Doubt(l.ID); err == nil {
		t.Error("a doubt counts once")
	}
	if l := w.say(t, "what is oopsdex"); l.Got != "" {
		t.Errorf("a clear question needs no %q", l.Got)
	}
}

// TestGoesOn checks that the AI remembers what both said, and that the chat shows everything that it would send.
func TestGoesOn(t *testing.T) {
	w := start(t)
	w.answer = `{"answer": "Is it black?", "topic": "oopsie/app/slow"}`
	l := w.say(t, "my screen is upside down")
	w.Ask(l.ID, true)
	if got := w.last().Maybe; len(got) != 1 || got[0] != "My computer is slow" {
		t.Errorf("the topic of the AI: got %q", got)
	}
	l = w.say(t, "yes it is, and it blinks")
	if l.Send == nil || len(l.Send.Before) != 1 || l.Send.Before[0].Answer != "Is it black?" {
		t.Fatalf("got %+v", l)
	}
	w.Ask(l.ID, true)
	if before, _ := w.sent[1]["before"].([]any); len(before) != 1 {
		t.Errorf("it sent %v", w.sent[1])
	}
	w.say(t, "what is oopsdex")
	if l = w.say(t, "my screen is upside down"); len(l.Send.Before) != 3 || l.Send.Before[2].Question != "what is oopsdex" {
		t.Errorf("it forgot something: %+v", l.Send.Before)
	}
	for range 10 {
		w.say(t, "my token=abc123secret, what is oopsdex")
	}
	l = w.say(t, "my screen is upside down")
	if before := l.Send.Before; len(before) != remembers || len([]rune(before[0].Answer)) > old+2 || strings.Contains(fmt.Sprint(before), "abc123secret") {
		t.Errorf("got %d: %+v", len(before), before)
	}
	w.Forget()
	if l = w.say(t, "my screen is upside down"); len(l.Send.Before) != 0 {
		t.Error("it remembers a chat that somebody deleted")
	}
}

// TestWholeChat checks that the AI gets a question without asking only after somebody allowed it, and not for an action.
func TestWholeChat(t *testing.T) {
	w := start(t)
	l := w.say(t, "my screen is upside down")
	w.AllowAll(true)
	if len(w.sent) != 0 {
		t.Fatal("it sent an old question by itself")
	}
	w.Ask(l.ID, true)
	if l = w.say(t, "and it blinks too"); !l.AI || len(w.sent) != 2 || !w.View().All {
		t.Fatalf("got %+v, and it sent %v", l, w.sent)
	}
	if len(w.did) != 0 {
		t.Errorf("it did %v without a yes", w.did)
	}
	// It goes on with the chat too. If it can't, the handbook does.
	if l = w.say(t, "is oopsdex free"); !l.AI || len(w.sent) != 3 {
		t.Errorf("got %+v", l)
	}
	w.status = 503
	if l = w.say(t, "is oopsdex free"); l.AI || !strings.Contains(strings.ToLower(l.Text), "free") {
		t.Errorf("got %+v", l)
	}
	w.status, w.sent = 200, w.sent[:2]
	if l = w.say(t, "someone stole my password"); l.AI || !l.Urgent || len(w.sent) != 2 {
		t.Errorf("an emergency waits for the AI: %+v", l)
	}
	l = w.say(t, "What is Oopsdex?")
	if err := w.Doubt(l.ID); err != nil || len(w.sent) != 3 || strings.Contains(fmt.Sprint(w.sent[2]["before"]), "What is Oopsdex?") {
		t.Errorf("%v, and it sent %v", err, w.sent)
	}
	w.Forget()
	if l = w.say(t, "my screen is upside down"); l.Send == nil || l.Send.State != Asks || len(w.sent) != 3 {
		t.Errorf("a new chat has to ask again: %+v", l)
	}
}

// TestSmallTalk checks that Oopsie doesn't say the same each time.
func TestSmallTalk(t *testing.T) {
	w := start(t)
	first, second := w.say(t, "tell me a joke").Text, w.say(t, "tell me a joke").Text
	if first == second || len(w.sent) != 0 {
		t.Errorf("got %q and %q", first, second)
	}
}

func TestAINo(t *testing.T) {
	w := start(t)
	l := w.say(t, "my screen is upside down")
	w.Ask(l.ID, false)
	if err := w.Ask(l.ID, true); err == nil || len(w.sent) != 0 {
		t.Errorf("it sent %v after a no", w.sent)
	}
}

// TestAIAction checks that the AI can't bring an action that we don't have.
func TestAIAction(t *testing.T) {
	w := start(t)
	for _, name := range []string{"format-disk", "", "../scan", "SCAN", "open-rules"} {
		w.answer = `{"answer": "Yes.", "do": "` + name + `"}`
		l := w.say(t, "my screen is upside down")
		w.Ask(l.ID, true)
		if cards := w.last().Cards; len(cards) != 0 {
			t.Errorf("%q gives %+v", name, cards[0])
		}
	}
}

func TestAIFails(t *testing.T) {
	w := start(t)
	for status, want := range map[int]string{429: "a minute", 503: "can't answer right now", 500: "can't answer right now"} {
		w.status = status
		l := w.say(t, "my screen is upside down")
		if err := w.Ask(l.ID, true); err != nil || !strings.Contains(w.last().Text, want) {
			t.Errorf("%d: got %v, %q", status, err, w.last().Text)
		}
	}
	w.status, w.answer = 200, "<html>"
	l := w.say(t, "my screen is upside down")
	w.Ask(l.ID, true)
	w.answer = `{"answer": "Now it works."}`
	if err := w.Ask(l.ID, true); err != nil || w.last().Text != "Now it works." {
		t.Errorf("nobody can try it again: %v, %q", err, w.last().Text)
	}
}

func TestSecretInChat(t *testing.T) {
	w := start(t)
	w.say(t, "my password is hunter2, is it good?")
	for _, l := range w.View().Lines {
		if strings.Contains(l.Text, "hunter2") || l.Send != nil && strings.Contains(l.Send.Text, "hunter2") {
			t.Errorf("the password is in %q", l.Text)
		}
	}
	if l := w.View().Lines[1]; !strings.Contains(l.Text, "I hid a secret") {
		t.Errorf("got %q", l.Text)
	}
	w.Forget()
	if w.say(t, "my password is stolen"); len(w.View().Lines) != 2 {
		t.Error("it hid something that isn't a secret")
	}
}

func TestNoQuestion(t *testing.T) {
	w := start(t)
	if l := w.say(t, "?????"); l.Send != nil {
		t.Errorf("it would send %q", l.Send.Text)
	}
}

func TestError(t *testing.T) {
	w := start(t)
	for _, text := range []string{"npm error code ERESOLVE", "npm error code ERESOLVE\nnpm error ERESOLVE could not resolve"} {
		if l := w.say(t, text); l.Text != "I know this error: npm can't install." || len(l.Blocks) != 2 {
			t.Errorf("%q: got %+v", text, l)
		}
	}
	if l := w.say(t, "I have an error in my code"); !strings.HasPrefix(l.Text, "Paste the error here") {
		t.Errorf("got %+v", l)
	}
}

func TestMail(t *testing.T) {
	w := start(t)
	if err := w.Write("sara@example.com", "Something is strange here."); err == nil || len(w.sent) != 0 {
		t.Error("it sent a message without the field for it")
	}
	l := w.say(t, "contact support")
	w.Answer(l.Cards[0].ID, true)
	if w.last().Mail != Asks {
		t.Fatalf("got %+v", w.last())
	}
	for _, bad := range [][2]string{{"sara", "Something is strange here."}, {"", "Something is strange here."}, {"a@b.com, c@d.com", "Something is strange here."}, {"sara@example.com", "hi"}, {"sara@example.com", strings.Repeat("x", 4001)}} {
		if err := w.Write(bad[0], bad[1]); err == nil {
			t.Errorf("it took %.60q", bad)
		}
	}
	w.status = 503
	if err := w.Write("sara@example.com", "Something is strange here."); err == nil || !strings.Contains(err.Error(), "support@oopsdex.com") {
		t.Errorf("got %v", err)
	}
	w.status, w.sent = 200, nil
	if err := w.Write("sara@example.com", "Something is strange here. password=abc123"); err != nil {
		t.Fatal(err)
	}
	if got := w.sent[0]; got["email"] != "sara@example.com" || strings.Contains(got["text"].(string), "abc123") || got["about"] != "the app, 1.2.3" {
		t.Errorf("it sent %v", got)
	}
	if err := w.Write("sara@example.com", "Something is strange here."); err == nil {
		t.Error("one click sends two messages")
	}
}

func TestVariables(t *testing.T) {
	sep := string(os.PathListSeparator)
	rows, secrets := Variables([]string{"=C:=C:\\x", "Path=/a" + sep + "/b", "STRIPE_KEY=abc", "MY_PASSWORD=abc", "DB=postgres://ana:geheim123@db/x", "EMPTY=", "LANG=en", "TOKEN=", "PWD=/home"}, func(s string) string {
		return strings.ReplaceAll(s, "geheim123", "[hidden]") // the real one is clean.Cleaner
	})
	want := []Row{{"DB", "postgres://ana:[hidden]@db/x"}, {"EMPTY", ""}, {"LANG", "en"}, {"MY_PASSWORD", "[hidden]"}, {"Path", "/a\n/b"}, {"PWD", "/home"}, {"STRIPE_KEY", "[hidden]"}, {"TOKEN", ""}}
	if len(rows) != len(want) {
		t.Fatalf("got %q", rows)
	}
	for i := range want {
		if rows[i] != want[i] {
			t.Errorf("got %q, want %q", rows[i], want[i])
		}
	}
	if got := strings.Join(secrets, " "); got != "DB MY_PASSWORD STRIPE_KEY" {
		t.Errorf("got %q", got)
	}
}

func TestManyAtOnce(t *testing.T) {
	w := start(t)
	card := w.say(t, "update oopsdex").Cards[0].ID
	var all sync.WaitGroup
	for range 20 {
		all.Go(func() { w.Answer(card, true); w.View(); w.Say("hi") })
	}
	all.Wait()
	if len(w.did) != 1 {
		t.Errorf("it did %v", w.did)
	}
}
