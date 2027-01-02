// Package oopsie is the chat with Oopsie. It looks for the answer in handbook/oopsie/ on this computer. If it isn't there, it
// shows what it would send to the AI on our server, and only a click sends it.
//
// Oopsie can also do something, like a scan. Everything that it can do is an Action, with what it does, the risk and how to undo it. It
// never does one before somebody has read that and said yes, and each yes counts once. The AI can only name an Action. What
// people read about it is always from us.
//
// The chat is only in the memory.
package oopsie

import (
	"context"
	"regexp"
	"slices"
	"strings"
	"sync"
	"unicode"

	"github.com/ultradevx/oopsdex/app/internal/blocks"
	"github.com/ultradevx/oopsdex/app/internal/watch"
	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/hide"
	"github.com/ultradevx/oopsdex/internal/oopsie"
	"github.com/ultradevx/oopsdex/internal/redact"
)

// Action is something that Oopsie can do.
type Action struct {
	Title string // what somebody chooses, like "Scan this computer"
	Does  string // what happens exactly
	Risk  string // what can go wrong, or what somebody loses. If it is nothing, it says so
	Undo  string
	Yes   string      // the button, like "Yes, scan it"
	Admin bool        // the system asks for an administrator after that
	Has   func() bool // whether this computer has it. nil is always
	Do    func() (Result, error)
}

// Result is how it went.
type Result struct {
	Says string
	Page string // the page to go on with
	Rows []Row  // something to read
	Mail bool   // the field for a message to our support comes now
}

// Row is a name with its value.
type Row struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// Options is what an Oopsie needs.
type Options struct {
	Topics []handbook.Topic
	Words  handbook.Words
	Checks []handbook.Check // for hiding secrets
	Errors func(text string) (title string, cause, fix []blocks.Block)
	Server Server
}

// Oopsie is the chat. Its methods can be called at the same time.
type Oopsie struct {
	o       Options
	find    func(string) oopsie.Found
	actions map[string]Action

	mu    sync.Mutex
	lines []*Line
	next  int        // the last number of a line or a card
	said  bool       // the AI gave the last answer, so the next message can go on with it
	past  []Exchange // the last questions with their answers, without private things
	all   bool       // somebody allowed the AI for the whole chat
}

// Line is something that one of both said.
type Line struct {
	ID     int            `json:"id"`
	You    bool           `json:"you"`
	Text   string         `json:"text"`
	AI     bool           `json:"ai"` // an AI wrote it, and not a person
	Urgent bool           `json:"urgent"`
	Blocks []blocks.Block `json:"blocks"` // the cause and the fix of an error
	Maybe  []string       `json:"maybe"`  // questions that somebody can mean, or that are in the message too
	Got    string         `json:"got"`    // what Oopsie understood, if it was a longer message
	Doubt  bool           `json:"doubt"`  // somebody can say that this isn't what they meant
	Cards  []*Card        `json:"cards"`
	Send   *Send          `json:"send"`
	Mood   string         `json:"mood"` // how the AI wants to look
	Mail   string         `json:"mail"` // one of the states below, if this is the field for a message to our support

	asked   string          // the question, without private things
	instead *handbook.Topic // the answer if the AI can't give one
}

// Card is an action that Oopsie offers.
type Card struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Does  string `json:"does"`
	Risk  string `json:"risk"`
	Undo  string `json:"undo"`
	Yes   string `json:"yes"`
	Admin bool   `json:"admin"`
	State string `json:"state"`
	Says  string `json:"says"` // how it went
	Rows  []Row  `json:"rows"`

	action string
}

// Send is a question that the AI could answer.
type Send struct {
	Text   string     `json:"text"`   // exactly what goes out
	Before []Exchange `json:"before"` // and with it, what both said before, so that the AI remembers it
	State  string     `json:"state"`
	Quiet  bool       `json:"quiet"` // nobody has to read it, because they allowed the AI for the whole chat
}

// The states of a Card, a Send and the field for a message.
const (
	Offer  = "offer" // only its name is there
	Asks   = "asks"  // somebody can read what it does, and say yes or no
	Busy   = "busy"
	Done   = "done"
	No     = "no"
	Failed = "failed"
)

const (
	mostLines = 200
	mostCards = 3
	// MostAsk is how long a question to the AI can be, in letters. The server has the same limit.
	MostAsk = 1000

	// What the AI remembers. bot/chat.js has the same numbers.
	remembers = 8   // questions with their answers
	full      = 2   // the last ones stay nearly whole
	old       = 160 // letters of each older one
)

// New makes an Oopsie.
func New(o Options) *Oopsie {
	return &Oopsie{o: o, find: oopsie.New(o.Topics, o.Words).Find, actions: map[string]Action{}}
}

// Can tells Oopsie what it can do, before somebody asks.
func (o *Oopsie) Can(actions map[string]Action) { o.actions = actions }

// View is the chat, as JSON.
type View struct {
	Lines []Line `json:"lines"`
	All   bool   `json:"all"` // the AI gets each question that Oopsie doesn't know, without asking again
}

// View gives what both said.
func (o *Oopsie) View() View {
	o.mu.Lock()
	defer o.mu.Unlock()
	v := View{Lines: []Line{}, All: o.all}
	for _, l := range o.lines {
		one := *l
		one.Cards = nil
		for _, c := range l.Cards {
			card := *c
			one.Cards = append(one.Cards, &card)
		}
		if l.Send != nil {
			send := *l.Send
			one.Send = &send
		}
		v.Lines = append(v.Lines, one)
	}
	return v
}

// Forget empties the chat.
func (o *Oopsie) Forget() {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.lines, o.said, o.past, o.all = nil, false, nil, false
}

// AllowAll lets the AI have each question of this chat that Oopsie doesn't know, or asks each time again.
func (o *Oopsie) AllowAll(on bool) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.all = on
}

// remember keeps a question with its answer for the AI. The question has no private things any more.
func (o *Oopsie) remember(question, answer string) {
	o.past = append(o.past, Exchange{Question: short(question, MostAsk), Answer: short(answer, 600)})
	if len(o.past) > remembers {
		o.past = slices.Clone(o.past[len(o.past)-remembers:])
	}
}

// memory is what goes to the AI with a question.
func (o *Oopsie) memory() []Exchange {
	out := slices.Clone(o.past)
	for i := range out {
		if i < len(out)-full {
			out[i] = Exchange{Question: short(out[i].Question, old), Answer: short(out[i].Answer, old)}
		}
	}
	return out
}

// varied chooses between the answers for small talk, so that Oopsie doesn't always say the same.
func (o *Oopsie) varied(t *handbook.Topic) string {
	if t.InApp != "" {
		return t.InApp
	}
	all, n := append([]string{t.Answer}, t.Others...), 0
	for _, l := range o.lines {
		if !l.You && slices.Contains(all, l.Text) {
			n++
		}
	}
	return all[n%len(all)]
}

func (o *Oopsie) number() int {
	o.next++
	return o.next
}

func (o *Oopsie) add(l *Line) *Line {
	l.ID = o.number()
	if o.lines = append(o.lines, l); len(o.lines) > mostLines {
		o.lines = slices.Clone(o.lines[len(o.lines)-mostLines:])
	}
	return l
}

// offer makes the cards for actions. A single one can be read at once.
func (o *Oopsie) offer(names []string) []*Card {
	var cards []*Card
	for _, name := range names {
		a, ok := o.actions[name]
		if !ok || a.Has != nil && !a.Has() || len(cards) == mostCards {
			continue
		}
		cards = append(cards, &Card{ID: o.number(), Title: a.Title, Does: a.Does, Risk: a.Risk, Undo: a.Undo, Yes: a.Yes, Admin: a.Admin, State: Offer, action: name})
	}
	if len(cards) == 1 {
		cards[0].State = Asks
	}
	return cards
}

// Say is what somebody writes. page is where the window goes after a yes, mostly "".
func (o *Oopsie) Say(text string) (page string, err error) {
	page, send, err := o.say(text)
	if send != 0 {
		return "", o.Ask(send, true)
	}
	return page, err
}

// say gives the line with a question that the AI may have at once, or 0.
func (o *Oopsie) say(text string) (page string, ask int, err error) {
	text = strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return -1
		}
		return r
	}, text))
	if text == "" {
		return "", 0, &watch.Problem{Says: "Write something first."}
	}
	shown := o.hide(text, redact.Keep{IPs: true, Emails: true, Users: true}) // it's their own computer
	o.mu.Lock()
	card, send := o.waits()
	o.add(&Line{You: true, Text: short(shown, 4000)})
	if card != 0 || send != 0 {
		if answer, ok := yesNo[plain(text)]; ok {
			o.mu.Unlock()
			if send != 0 {
				return "", 0, o.Ask(send, answer)
			}
			page, err := o.Answer(card, answer)
			return page, 0, err
		}
	}
	defer o.mu.Unlock()
	if shown != text {
		o.add(&Line{Text: "I hid a secret in your message. Nobody needs your passwords, and I don't either. If you wrote one to somebody else, change it."})
	}
	found, private := o.find(text), o.hide(text, redact.Keep{})
	// "I have an error" is a topic too, and it is never better than the error itself.
	if found.Topic == nil || found.Topic.ID == "oopsie/dev/error" || strings.Contains(text, "\n") {
		if title, cause, fix := o.o.Errors(text); title != "" {
			o.add(&Line{Text: "I know this error: " + title + ".", Blocks: append(slices.Clone(cause), fix...), Cards: o.offer([]string{"open-errors"})})
			o.remember(private, "I know this error: "+title+".")
			return "", 0, nil
		}
	}
	// When the AI may have the whole chat, it also goes on with it, because it knows what both said. But what is urgent, small talk, a
	// button, and everything that Oopsie can do on this computer never wait for it.
	var instead *handbook.Topic
	if t := found.Topic; t != nil && o.all && len(o.past) > 0 && !t.Urgent && !t.Small && len(t.Do) == 0 && text != t.Title && len([]rune(text)) <= MostAsk {
		instead = t
	}
	if t := found.Topic; t != nil && instead == nil && (found.Clear || !o.said) {
		o.said = false
		answer := o.varied(t)
		l := &Line{Text: answer, Urgent: t.Urgent, Cards: o.offer(t.Do), Doubt: !t.Small && oopsie.Worth(text) && len([]rune(text)) <= MostAsk, asked: private}
		if !found.Clear {
			l.Got = t.Title
			for _, also := range found.Also {
				l.Maybe = append(l.Maybe, also.Title)
			}
		}
		o.add(l)
		o.remember(private, answer)
		return "", 0, nil
	}
	if len([]rune(text)) > MostAsk {
		o.add(&Line{Text: "This is too long for me. Is it a message from somebody? Then look at it on the page for scams. Is it a log? Then open it on the page Errors. Or ask me in one or two sentences.", Cards: o.offer([]string{"scam", "open-errors", "open-secrets"})})
		return "", 0, nil
	}
	if !oopsie.Worth(text) {
		o.add(&Line{Text: "Hm, I don't understand that. Tell me in a few words what happened."})
		return "", 0, nil
	}
	l := o.question("I don't know that one. An AI on our server can think about it, but it can be wrong. This is exactly what I would send:", private)
	l.instead = instead
	if found.Topic != nil {
		found.Maybe = []handbook.Topic{*found.Topic}
	}
	for _, t := range found.Maybe {
		l.Maybe = append(l.Maybe, t.Title)
	}
	switch {
	case o.said:
		l.Text = "The AI can go on with this. I would send exactly this:"
	case len(l.Maybe) > 0:
		l.Text = "Do you mean one of these? If not, an AI on our server can think about it, but it can be wrong. This is exactly what I would send:"
	}
	o.add(l)
	if o.all {
		return "", l.ID, nil
	}
	return "", 0, nil
}

// question is a line that asks if the AI may get a text.
func (o *Oopsie) question(says, text string) *Line {
	return &Line{Text: says, Send: &Send{Text: text, Before: o.memory(), State: Asks, Quiet: o.all}}
}

// Doubt is for somebody who meant something else than the answer in a line. It sends nothing, except if the AI may have the whole chat.
func (o *Oopsie) Doubt(id int) error {
	ask, err := o.doubt(id)
	if ask != 0 {
		return o.Ask(ask, true)
	}
	return err
}

func (o *Oopsie) doubt(id int) (ask int, err error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	for _, l := range o.lines {
		if l.ID == id && l.Doubt {
			l.Doubt = false
			if n := len(o.past); n > 0 && o.past[n-1].Question == l.asked {
				o.past = o.past[:n-1] // this answer was wrong
			}
			q := o.add(o.question("Sorry, then I understood you wrong. An AI on our server can think about it, but it can be wrong too. This is exactly what I would send:", l.asked))
			if o.all {
				return q.ID, nil
			}
			return 0, nil
		}
	}
	return 0, errOld
}

// waits gives the only question that is open in the last line, for somebody who types "yes". With two of them, nobody knows
// which one they mean.
func (o *Oopsie) waits() (card, send int) {
	if len(o.lines) == 0 {
		return 0, 0
	}
	last := o.lines[len(o.lines)-1]
	n := 0
	if last.Send != nil && last.Send.State == Asks {
		n, send = n+1, last.ID
	}
	for _, c := range last.Cards {
		if c.State == Asks {
			n, card = n+1, c.ID
		}
	}
	if n != 1 {
		return 0, 0
	}
	return card, send
}

var yesNo = map[string]bool{"yes": true, "yes please": true, "yes do it": true, "do it": true, "allow": true, "yep": true, "no": false, "no thanks": false, "nope": false, "dont": false, "cancel": false}

func plain(text string) string {
	return strings.Join(strings.Fields(strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsSpace(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, text)), " ")
}

var errOld = &watch.Problem{Says: "This question is old. Ask me again."}

func (o *Oopsie) card(id int) *Card {
	for _, l := range o.lines {
		for _, c := range l.Cards {
			if c.ID == id {
				return c
			}
		}
	}
	return nil
}

// Choose is for a click on the name of an action. It does nothing except that somebody can read about it now.
func (o *Oopsie) Choose(id int) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	c := o.card(id)
	if c == nil || c.State != Offer && c.State != No {
		return errOld
	}
	c.State = Asks
	return nil
}

// Answer is the yes or no to an action. page is where the window goes then, or "".
func (o *Oopsie) Answer(id int, yes bool) (page string, err error) {
	o.mu.Lock()
	c := o.card(id)
	if c == nil || c.State != Asks {
		o.mu.Unlock()
		return "", errOld // also the second half of a double click
	}
	if !yes {
		c.State = No
		o.mu.Unlock()
		return "", nil
	}
	c.State = Busy
	a := o.actions[c.action]
	o.mu.Unlock()

	r, err := a.Do()

	o.mu.Lock()
	defer o.mu.Unlock()
	if err != nil {
		p := watch.ProblemOf("This didn't work.", err)
		c.State, c.Says = Failed, strings.TrimSpace(p.Says+" "+p.Detail)
		return "", nil // it is in the chat
	}
	c.State, c.Says, c.Rows = Done, r.Says, r.Rows
	if r.Mail {
		o.add(&Line{Text: "Write your message here. It goes to support@oopsdex.com through our server, with your address for the answer and your version of Oopsdex. I hide passwords and keys in it.", Mail: Asks})
	}
	return r.Page, nil
}

// Ask sends the question of a line to the AI, or doesn't.
func (o *Oopsie) Ask(id int, yes bool) error {
	o.mu.Lock()
	var l *Line
	if at := slices.IndexFunc(o.lines, func(l *Line) bool { return l.ID == id }); at >= 0 {
		l = o.lines[at]
	}
	if l == nil || l.Send == nil || l.Send.State != Asks && l.Send.State != Failed {
		o.mu.Unlock()
		return errOld
	}
	if !yes {
		l.Send.State = No
		o.mu.Unlock()
		return nil
	}
	l.Send.State = Busy
	text, before := l.Send.Text, l.Send.Before
	o.mu.Unlock()

	answer, err := o.o.Server.Ask(context.Background(), text, before)

	o.mu.Lock()
	defer o.mu.Unlock()
	if err != nil && l.instead != nil {
		l.Send.State = Done
		said := o.varied(l.instead)
		o.add(&Line{Text: said})
		o.remember(text, said)
		return nil
	}
	if err != nil {
		l.Send.State = Failed
		o.add(&Line{Text: watch.ProblemOf("Our server doesn't answer.", err).Says})
		return nil
	}
	l.Send.State = Done
	o.said = true
	o.remember(text, answer.Text)
	says := &Line{Text: answer.Text, AI: true, Mood: answer.Mood, Cards: o.offer([]string{answer.Action})}
	for _, t := range o.o.Topics {
		if t.ID == answer.Topic {
			says.Maybe = []string{t.Title} // people wrote about that, so it is better than what an AI says
		}
	}
	o.add(says)
	return nil
}

var address = regexp.MustCompile(`^[^\s@<>"(),:;\\\[\]]{1,64}@[\pL\pN-]+(\.[\pL\pN-]+)+$`)

// Write sends a message to our support.
func (o *Oopsie) Write(email, text string) error {
	email, text = strings.TrimSpace(email), strings.TrimSpace(text)
	switch n := len([]rune(text)); {
	case !address.MatchString(email) || len(email) > 200:
		return &watch.Problem{Says: "Write your email address, like name@example.com. Without it, we can't answer you."}
	case n < 10:
		return &watch.Problem{Says: "Write a little more, so that we understand what happened."}
	case n > 4000:
		return &watch.Problem{Says: "This is too long for a message. Write only the important part."}
	}
	o.mu.Lock()
	var l *Line
	for _, one := range o.lines {
		if one.Mail == Asks {
			l = one
		}
	}
	if l == nil {
		o.mu.Unlock()
		return errOld
	}
	l.Mail = Busy
	o.mu.Unlock()

	text = o.hide(text, redact.Keep{IPs: true, Emails: true, Users: true})
	err := o.o.Server.Mail(context.Background(), email, text)

	o.mu.Lock()
	defer o.mu.Unlock()
	if err != nil {
		l.Mail = Asks // the text stays in the field
		return watch.ProblemOf("Our server doesn't answer. Please write to support@oopsdex.com yourself.", err)
	}
	l.Mail = Done
	o.add(&Line{You: true, Text: short(text, 4000)})
	o.add(&Line{Text: "Sent. A real person reads it, and answers to " + email + ". That can take some days. We never ask you for a password or money."})
	return nil
}

func (o *Oopsie) hide(text string, keep redact.Keep) string {
	r := redact.New(o.o.Checks)
	r.Keep = keep
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lines[i] = said.ReplaceAllString(r.Line(line), "${1}"+hide.Hidden)
	}
	return strings.Join(lines, "\n")
}

// said is for a sentence like "my password is hunter2". A log doesn't have it, so package redact doesn't know it.
var said = regexp.MustCompile(`(?i)(\b(?:password|passcode|passphrase|pwd|pin|token|api key|secret)\s+(?:is|was)\s+["']?)[^\s"']*[\d!@#$%^&*_][^\s"']*`)

func short(text string, most int) string {
	if r := []rune(text); len(r) > most {
		return string(r[:most]) + " …"
	}
	return text
}
