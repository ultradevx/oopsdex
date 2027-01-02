package control

import (
	"errors"
	"fmt"
	"maps"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/ultradevx/oopsdex/app/internal/clean"
	"github.com/ultradevx/oopsdex/app/internal/notice"
	"github.com/ultradevx/oopsdex/app/internal/watch"
	"github.com/ultradevx/oopsdex/internal/guard"
)

const (
	sara  = "S-1-5-21-1-1-1-1001"
	boss  = "S-1-5-21-1-1-1-1002"
	ali   = "S-1-5-21-1-1-1-1003"
	built = "S-1-5-21-1-1-1-500"
)

// pretend is a computer that only is in the memory.
type pretend struct {
	facts    Facts
	numbers  map[Setting]uint32
	tries    Tries
	users    []User
	networks []Network
	silent   int // how many times the firewall gives an error
	rules    []Rule
	hosts    string
	files    []string
	fails    string // the function that doesn't work
	ignores  bool   // Windows says yes, but does nothing
	wrote    int
}

func newPretend() *pretend {
	return &pretend{
		facts:   Facts{Desk: sara, Me: sara, Elevated: true, Windows: `C:\Windows`, Programs: []string{`C:\Users\sara\AppData\Local\Programs\Oopsdex\Oopsdex.exe`, `C:\ProgramData\Microsoft\Windows Defender`}},
		numbers: map[Setting]uint32{Asks: 5, Remote: 1},
		tries:   Tries{Wait: 1800, Over: 1800},
		users: []User{
			{SID: built, Name: "Administrator", Administrator: true, BuiltIn: true},
			{SID: sara, Name: "sara", Full: "Sara", Administrator: true, Enabled: true},
			{SID: boss, Name: "boss", Administrator: true, Enabled: true},
			{SID: ali, Name: "ali", Enabled: true},
		},
		networks: []Network{{Kind: AtHome, Now: true, On: true, OutOpen: true}, {Kind: Outside, On: true, OutOpen: true}, {Kind: Work, On: true, OutOpen: true}},
		files:    []string{`C:\Games\old.exe`, `C:\Windows\System32\svchost.exe`, `C:\Users\sara\AppData\Local\Programs\Oopsdex\Oopsdex.exe`, `C:\ProgramData\Microsoft\Windows Defender\Platform\1\MsMpEng.exe`, `C:\Games\readme.txt`},
	}
}

func (p *pretend) stop(what string) error {
	if p.fails == what {
		return errors.New("Windows says no")
	}
	return nil
}

func (p *pretend) write(what string) (bool, error) {
	if err := p.stop(what); err != nil {
		return false, err
	}
	p.wrote++
	return !p.ignores, nil
}

func (p *pretend) Facts() (Facts, error) { return p.facts, p.stop("Facts") }

func (p *pretend) Number(s Setting) (*uint32, error) {
	if n, ok := p.numbers[s]; ok {
		return &n, p.stop("Number")
	}
	return nil, p.stop("Number")
}

func (p *pretend) SetNumber(s Setting, n *uint32) error {
	ok, err := p.write("SetNumber " + string(s))
	switch {
	case !ok:
	case n == nil:
		delete(p.numbers, s)
	default:
		p.numbers[s] = *n
	}
	return err
}

func (p *pretend) Tries() (Tries, error) { return p.tries, nil }

func (p *pretend) SetTries(t Tries) error {
	ok, err := p.write("SetTries")
	if ok {
		p.tries = t
	}
	return err
}

func (p *pretend) Users() ([]User, error) { return slices.Clone(p.users), p.stop("Users") }

func (p *pretend) SetAdministrator(sid string, on bool) error {
	ok, err := p.write("SetAdministrator")
	if ok {
		find(p.users, sid).Administrator = on
	}
	return err
}

func (p *pretend) SetEnabled(sid string, on bool) error {
	ok, err := p.write("SetEnabled")
	if ok {
		find(p.users, sid).Enabled = on
	}
	return err
}

func (p *pretend) Networks() ([]Network, error) {
	if p.silent > 0 {
		p.silent--
		return nil, errors.New("LocalPolicyModifyState: Exception occurred.")
	}
	return p.networks, nil
}
func (p *pretend) Rules() ([]Rule, error) { return slices.Clone(p.rules), p.stop("Rules") }

func (p *pretend) AddRule(r Rule) error {
	ok, err := p.write("AddRule")
	if ok {
		p.rules = append(p.rules, r)
	}
	return err
}

func (p *pretend) RemoveRule(name string) error {
	ok, err := p.write("RemoveRule")
	if ok { // like Windows, it takes the first rule with this name
		if i := slices.IndexFunc(p.rules, func(r Rule) bool { return r.Name == name }); i >= 0 {
			p.rules = slices.Delete(p.rules, i, i+1)
		}
	}
	return err
}

func (p *pretend) Hosts() (string, error) { return p.hosts, p.stop("Hosts") }

func (p *pretend) SetHosts(text string) error {
	ok, err := p.write("SetHosts")
	if ok {
		p.hosts = text
	}
	return err
}

func (p *pretend) File(program string) (string, bool) {
	i := slices.IndexFunc(p.files, func(f string) bool { return strings.EqualFold(f, program) })
	if i < 0 {
		return "", false
	}
	return p.files[i], true
}

func (p *pretend) state() string {
	return fmt.Sprint(slices.Sorted(maps.Keys(p.numbers)), p.numbers, p.tries, p.users, p.rules, p.hosts)
}

func ask(n uint32) Change { return Change{Kind: Number, Setting: Asks, Number: &n} }

func set(s Setting, n uint32) Change { return Change{Kind: Number, Setting: s, Number: &n} }

const try = "0123456789abcdef0123456789abcdef"

func TestReadRequest(t *testing.T) {
	good := Request{Changes: []Change{ask(1), set(Lock, 600), {Kind: WrongTries, Tries: &Tries{10, 600, 600}}, {Kind: Administrator, User: ali, On: true}, {Kind: Block, Program: `C:\Games\old "x".exe`, Side: Out, Where: allKinds}}, Try: try, By: boss}
	got, err := ReadRequest(good.Text())
	if err != nil || fmt.Sprintf("%+v", got.Changes[4]) != fmt.Sprintf("%+v", good.Changes[4]) || got.By != boss {
		t.Fatalf("%+v, %v", got, err)
	}
	for name, text := range map[string]string{
		"nothing":                `{"changes":[]}`,
		"no list":                `hello`,
		"two lists":              Request{Changes: []Change{ask(5)}}.Text() + "{}",
		"another kind":           `{"changes":[{"kind":"run","program":"C:\\evil.exe"}]}`,
		"another field":          `{"changes":[{"kind":"number","setting":"asks","number":5,"command":"x"}]}`,
		"another setting":        `{"changes":[{"kind":"number","setting":"EnableLUA","number":0}]}`,
		"a large number":         `{"changes":[{"kind":"number","setting":"asks","number":6}]}`,
		"a mix":                  `{"changes":[{"kind":"number","setting":"asks","number":5,"user":"S-1-5-18"}]}`,
		"no user":                `{"changes":[{"kind":"administrator","user":"sara","on":true}]}`,
		"no side":                `{"changes":[{"kind":"block","program":"C:\\a.exe","where":7}]}`,
		"another network":        `{"changes":[{"kind":"block","program":"C:\\a.exe","side":"out","where":8}]}`,
		"a line in the program":  `{"changes":[{"kind":"block","program":"C:\\a.exe\nb","side":"out","where":7}]}`,
		"the same twice":         Request{Changes: []Change{ask(5), ask(2)}}.Text(),
		"a wait that is short":   Request{Changes: []Change{{Kind: WrongTries, Tries: &Tries{10, 60, 600}}}}.Text(),
		"a try for nothing":      Request{Changes: []Change{ask(5)}, Try: try}.Text(),
		"a wrong try":            Request{Changes: []Change{ask(1)}, Try: "../x"}.Text(),
		"somebody without a try": Request{Changes: []Change{ask(5)}, By: boss}.Text(),
		"a line in the website":  `{"changes":[{"kind":"website","site":"a.com\n1.2.3.4 bank.com","on":true}]}`,
		"no website":             `{"changes":[{"kind":"website","site":"localhost","on":true}]}`,
		"a website in a mix":     `{"changes":[{"kind":"website","site":"a.com","program":"C:\\a.exe","on":true}]}`,
		"too long":               Request{Changes: []Change{{Kind: Block, Program: strings.Repeat("a", 31000), Side: Out, Where: 1}}}.Text(),
	} {
		if _, err := ReadRequest(text); err == nil {
			t.Errorf("it takes %s", name)
		}
	}
}

// TestRefuse has every way in which somebody could lose the computer.
func TestRefuse(t *testing.T) {
	yes := func(string, string, string) bool { return true }
	no := func(string, string, string) bool { return false }
	off := func(sid string) Change { return Change{Kind: Enabled, User: sid} }
	normal := func(sid string) Change { return Change{Kind: Administrator, User: sid} }
	block := func(program string) Change { return Change{Kind: Block, Program: program, Side: Out, Where: allKinds} }
	for name, tt := range map[string]struct {
		change func(*pretend)
		r      Request
		wait   Waiter
		want   Code
	}{
		"without the rights":                  {func(p *pretend) { p.facts.Elevated = false }, Request{Changes: []Change{ask(5)}}, yes, NotElevated},
		"a computer of a company":             {func(p *pretend) { p.facts.Company = "it belongs to somebody" }, Request{Changes: []Change{set(Lock, 600)}}, yes, Company},
		"the password without a try":          {nil, Request{Changes: []Change{ask(1)}}, yes, NotTried},
		"the other password without a try":    {nil, Request{Changes: []Change{ask(3)}}, yes, NotTried},
		"the password that nobody knows":      {nil, Request{Changes: []Change{ask(1), set(Lock, 600)}, Try: try}, no, NotTried},
		"the password":                        {nil, Request{Changes: []Change{ask(1), set(Lock, 600)}, Try: try}, yes, Done},
		"Windows never asks":                  {func(p *pretend) { p.facts.AsksOff = true }, Request{Changes: []Change{ask(1)}, Try: try}, yes, OtherWay},
		"Windows asks in its new way":         {func(p *pretend) { p.facts.AsksOther = true }, Request{Changes: []Change{ask(5)}}, yes, OtherWay},
		"no Remote Desktop while it is used":  {func(p *pretend) { p.facts.Outside, p.numbers[Remote] = true, 0 }, Request{Changes: []Change{set(Remote, 1)}}, yes, OnlyOutside},
		"myself":                              {nil, Request{Changes: []Change{normal(sara)}}, yes, Yourself},
		"myself, off":                         {nil, Request{Changes: []Change{off(sara)}}, yes, Yourself},
		"who sits here, by somebody else":     {func(p *pretend) { p.facts.Me = boss }, Request{Changes: []Change{normal(sara)}}, yes, Yourself},
		"who typed the password":              {func(p *pretend) { p.facts.Desk, p.facts.Me = ali, boss }, Request{Changes: []Change{normal(boss)}}, yes, Yourself},
		"who typed the password, off":         {func(p *pretend) { p.facts.Desk, p.facts.Me = ali, boss }, Request{Changes: []Change{off(boss)}}, yes, Yourself},
		"another administrator":               {nil, Request{Changes: []Change{normal(boss)}}, yes, Done},
		"another administrator, off":          {nil, Request{Changes: []Change{off(boss)}}, yes, Done},
		"the last two at once":                {func(p *pretend) { p.facts.Desk, p.facts.Me = ali, ali }, Request{Changes: []Change{normal(boss), off(sara)}}, yes, LastOne},
		"the last one that isn't off":         {func(p *pretend) { p.facts.Desk, p.facts.Me = ali, ali; find(p.users, sara).Enabled = false }, Request{Changes: []Change{normal(boss)}}, yes, LastOne},
		"the last one that isn't locked":      {func(p *pretend) { p.facts.Desk, p.facts.Me = ali, ali; find(p.users, sara).Locked = true }, Request{Changes: []Change{off(boss)}}, yes, LastOne},
		"a part of Windows":                   {nil, Request{Changes: []Change{{Kind: Enabled, User: built, On: true}}}, yes, Protected},
		"nobody":                              {nil, Request{Changes: []Change{off("S-1-5-21-9")}}, yes, NotThere},
		"Windows doesn't say who is there":    {func(p *pretend) { p.fails = "Users" }, Request{Changes: []Change{off(ali)}}, yes, NotKnown},
		"locked, and the other one answers":   {nil, Request{Changes: []Change{ask(1), normal(sara)}, Try: try, By: boss}, yes, Done},
		"locked, and nobody answers":          {nil, Request{Changes: []Change{ask(1), normal(sara)}, Try: try, By: boss}, no, NotTried},
		"locked, and I answer myself":         {nil, Request{Changes: []Change{ask(1), normal(sara)}, Try: try, By: sara}, yes, Yourself},
		"locked, and it doesn't say by whom":  {nil, Request{Changes: []Change{ask(1), normal(sara)}, Try: try}, yes, Yourself},
		"locked, and the other one is normal": {nil, Request{Changes: []Change{ask(1), normal(sara)}, Try: try, By: ali}, yes, LastOne},
		"locked, and the other one is off":    {func(p *pretend) { find(p.users, boss).Enabled = false }, Request{Changes: []Change{ask(1), normal(sara)}, Try: try, By: boss}, yes, LastOne},
		"locked, only turned off":             {nil, Request{Changes: []Change{ask(1), off(sara)}, Try: try, By: boss}, yes, Yourself},
		"a game":                              {nil, Request{Changes: []Change{block(`c:\games\OLD.exe`)}}, yes, Done},
		"a part of Windows, the program":      {nil, Request{Changes: []Change{block(`C:\Windows\System32\svchost.exe`)}}, yes, Protected},
		"Defender":                            {nil, Request{Changes: []Change{block(`C:\ProgramData\Microsoft\Windows Defender\Platform\1\MsMpEng.exe`)}}, yes, Protected},
		"Oopsdex":                             {nil, Request{Changes: []Change{block(`C:\Users\sara\AppData\Local\Programs\Oopsdex\Oopsdex.exe`)}}, yes, Protected},
		"no program":                          {nil, Request{Changes: []Change{block(`C:\Games\readme.txt`)}}, yes, NotThere},
		"a program that isn't there":          {nil, Request{Changes: []Change{block(`C:\Games\new.exe`)}}, yes, NotThere},
		"a website":                           {nil, Request{Changes: []Change{{Kind: Website, Site: "youtube.com", On: true}}}, yes, Done},
		"the updates of Windows":              {nil, Request{Changes: []Change{{Kind: Website, Site: "windowsupdate.com", On: true}}}, yes, Protected},
		"a website of a company":              {func(p *pretend) { p.facts.Company = "it belongs to somebody" }, Request{Changes: []Change{{Kind: Website, Site: "youtube.com", On: true}}}, yes, Company},
		"a website, and no in the middle":     {func(p *pretend) { p.fails = "SetNumber lock" }, Request{Changes: []Change{{Kind: Website, Site: "youtube.com", On: true}, set(Lock, 600)}}, yes, Failed},
		"Windows says no in the middle":       {func(p *pretend) { p.fails = "SetTries" }, Request{Changes: []Change{ask(5), set(Lock, 600), {Kind: WrongTries, Tries: &Tries{10, 600, 600}}}}, yes, Failed},
	} {
		t.Run(name, func(t *testing.T) {
			p := newPretend()
			if tt.change != nil {
				tt.change(p)
			}
			before := p.state()
			got := Apply(p, tt.r.Text(), tt.wait)
			if got != tt.want {
				t.Errorf("it ends with %d, and not with %d", got, tt.want)
			}
			if tt.want != Done && p.state() != before {
				t.Errorf("something is different:\n%s\n%s", before, p.state())
			}
			if tt.want == Done && !slices.ContainsFunc(p.users, func(u User) bool { return canChange(&u) }) {
				t.Error("nobody can change anything any more")
			}
			if tt.want != Done && tt.want != Failed && tt.want != NotTried && p.wrote > 0 {
				t.Error("it wrote something before it said no")
			}
		})
	}
}

// ---- The first process ----

type room struct {
	*Panel
	computer *pretend
	file     string
	questions,
	yes int // how many times Windows asked, and how many times somebody says yes
	other    string // who answers the second question
	problems []string
	notices  []string
	path     UserPath
	opened   []string
}

func newRoom(t *testing.T, computer *pretend) *room {
	r := &room{computer: computer, file: filepath.Join(t.TempDir(), "control.json"), yes: 9, other: sara, path: UserPath{There: true, Text: `C:\Tools;%USERPROFILE%\bin`}}
	r.open()
	return r
}

func (r *room) open() {
	answers, noes := make(chan bool, 1), make(chan bool, 1)
	question := func(do func() Code) (func() Code, error) {
		if r.questions++; r.questions > r.yes {
			return nil, ErrNo
		}
		code := make(chan Code, 1)
		go func() { code <- do() }()
		return func() Code { return <-code }, nil
	}
	r.Panel = NewPanel(Options{
		System: r.computer, File: r.file, Clean: clean.New(nil),
		Ask: Asker{
			Change: func(text string) (func() Code, error) {
				return question(func() Code {
					return Apply(r.computer, text, func(_, by, _ string) bool {
						select {
						case <-answers:
							return true
						case <-noes:
							return false
						}
					})
				})
			},
			Yes: func(try string) (func() Code, error) {
				return question(func() Code {
					if r.other == "" {
						return WrongUser
					}
					answers <- true
					return Done
				})
			},
			No: func(string) { noes <- true },
		},
		Paths:   Paths{Read: func() (UserPath, error) { return r.path, nil }, Write: func(p UserPath) error { r.path = p; return nil }, Own: `C:\Oopsdex\bin`},
		Windows: func(page string) error { r.opened = append(r.opened, page); return nil },
		Notify: func(list ...notice.Notice) {
			for _, n := range list {
				r.notices = append(r.notices, n.Title)
			}
		},
		Changed: func() {}, Visible: func() bool { return false },
		Say: func(p *watch.Problem) { r.problems = append(r.problems, p.Says) },
	})
}

func (r *room) line(t *testing.T, id string) Line {
	t.Helper()
	v, err := r.Rules()
	if err != nil {
		t.Fatal(err)
	}
	return v.Lines[slices.IndexFunc(v.Lines, func(l Line) bool { return l.ID == id })]
}

func (r *room) user(t *testing.T, name string) UserView {
	t.Helper()
	v, err := r.Users()
	if err != nil {
		t.Fatal(err)
	}
	return v.Users[slices.IndexFunc(v.Users, func(u UserView) bool { return u.Name == name })]
}

func ok(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	synctest.Wait()
	time.Sleep(time.Second)
	synctest.Wait()
}

// TestSaveAndUndo changes everything, starts Oopsdex again, and undoes it one after the other.
func TestSaveAndUndo(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		computer := newPretend()
		before := computer.state()
		r := newRoom(t, computer)
		ok(t, r.Save(map[string]string{"asks": "1", "lock": "600", "tries": "10", "remote": "1"}))
		if r.questions != 2 || len(r.problems) > 0 || !strings.HasPrefix(r.Summary().Said, "Saved") {
			t.Fatalf("%d questions, %v, %q", r.questions, r.problems, r.Summary().Said)
		}
		if computer.numbers[Asks] != 1 || computer.numbers[Lock] != 600 || computer.tries != (Tries{10, 600, 600}) {
			t.Fatal(computer.state())
		}
		if v, _ := r.Rules(); v.Level != "strict" {
			t.Errorf("the level is %q", v.Level)
		}
		if l := r.line(t, "remote"); l.Undo != "" {
			t.Error("it could undo something that was the same before")
		}
		r.open() // after a restart
		for _, undo := range []struct{ line, was string }{{"asks", "Ask yes or no"}, {"lock", "Do nothing"}, {"tries", "Do nothing"}} {
			if l := r.line(t, undo.line); l.Undo != undo.was {
				t.Errorf("%s would go back to %q, and not to %q", undo.line, l.Undo, undo.was)
			}
			ok(t, r.Undo(undo.line))
			if l := r.line(t, undo.line); l.Undo != "" {
				t.Errorf("%s can still be undone", undo.line)
			}
		}
		if _, there := computer.numbers[Lock]; there {
			t.Error("there was no value before")
		}
		if computer.state() != before {
			t.Errorf("something is different:\n%s\n%s", before, computer.state())
		}
		if err := r.Undo("asks"); err == nil {
			t.Error("there is nothing to undo any more")
		}
	})
}

// TestUndoIsExact has values that Oopsdex itself never writes.
func TestUndoIsExact(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		for _, asks := range []uint32{0, 2, 3, 4} {
			computer := newPretend()
			computer.numbers[Asks], computer.numbers[Lock], computer.tries = asks, 777, Tries{3, forever, 77}
			before := computer.state()
			r := newRoom(t, computer)
			ok(t, r.Save(map[string]string{"asks": "1", "lock": "300", "tries": "10"}))
			for _, line := range []string{"tries", "lock", "asks"} {
				ok(t, r.Undo(line))
			}
			if computer.state() != before || len(r.problems) > 0 {
				t.Errorf("%d: something is different: %v\n%s\n%s", asks, r.problems, before, computer.state())
			}
		}
		computer := newPretend()
		delete(computer.numbers, Asks)
		r := newRoom(t, computer)
		ok(t, r.Save(map[string]string{"asks": "1"}))
		ok(t, r.Undo("asks"))
		if _, there := computer.numbers[Asks]; there {
			t.Error("there was no value before")
		}
	})
}

func TestSomebodySaysNo(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		for yes := range 2 {
			computer := newPretend()
			before := computer.state()
			r := newRoom(t, computer)
			r.yes = yes
			ok(t, r.Save(map[string]string{"asks": "1", "lock": "600"}))
			if computer.state() != before {
				t.Errorf("%d times yes: %s", yes, computer.state())
			}
			if s := r.Summary(); s.Busy != "" || s.Said != "" {
				t.Errorf("%+v", s)
			}
			if want := yes; len(r.problems) != want { // the first no needs no words, but the second one does
				t.Errorf("%d times yes: %q", yes, r.problems)
			}
			if len(r.memory.Kept) != 0 {
				t.Error("it remembers a change that didn't happen")
			}
		}
	})
}

func TestWindowsDoesNothing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		computer := newPretend()
		computer.ignores = true
		r := newRoom(t, computer)
		ok(t, r.Save(map[string]string{"lock": "600"}))
		if len(r.problems) != 1 || !strings.Contains(r.problems[0], "still like before") || r.Summary().Said != "" {
			t.Errorf("%q, %q", r.problems, r.Summary().Said)
		}
	})
}

// TestSomebodyElseChangesIt: then there is nothing of Oopsdex to undo any more.
func TestSomebodyElseChangesIt(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		computer := newPretend()
		r := newRoom(t, computer)
		ok(t, r.Save(map[string]string{"lock": "600"}))
		computer.numbers[Lock] = 120
		if l := r.line(t, "lock"); l.Undo != "" || l.Value != "now" || l.now() != "Lock the screen after 2 minutes" {
			t.Errorf("%+v", l)
		}
		ok(t, r.Save(map[string]string{"lock": "300"}))
		ok(t, r.Undo("lock"))
		if computer.numbers[Lock] != 120 {
			t.Errorf("it is %d", computer.numbers[Lock])
		}
	})
}

func TestNothingWithoutMemory(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := newRoom(t, newPretend())
		if err := os.Mkdir(r.file, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := r.Save(map[string]string{"lock": "600"}); err == nil || r.questions > 0 {
			t.Errorf("it would forget what was there: %v", err)
		}
	})
}

func TestLocked(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		computer := newPretend()
		r := newRoom(t, computer)
		v, _ := r.Rules()
		if v.Level != "normal" || len(v.Others) != 1 || v.Others[0].Name != "boss" {
			t.Fatalf("%+v", v)
		}
		if u := r.user(t, "Sara"); slices.Contains(u.Actions, "normal") || slices.Contains(u.Actions, "off") || u.Why == "" {
			t.Errorf("somebody could lock themselves out: %+v", u)
		}
		r.other = "" // another user answers
		ok(t, r.Lock(v.Others[0].ID))
		if !find(computer.users, sara).Administrator || computer.numbers[Asks] != 5 || len(r.problems) != 1 {
			t.Fatalf("%v %s", r.problems, computer.state())
		}
		r.other = boss
		ok(t, r.Lock(v.Others[0].ID))
		if find(computer.users, sara).Administrator || computer.numbers[Asks] != 1 {
			t.Fatal(computer.state())
		}
		if v, _ := r.Rules(); v.Level != "locked" {
			t.Errorf("the level is %q", v.Level)
		}
		// And back again, with the password of the other one.
		computer.facts.Me = boss
		u := r.user(t, "Sara")
		if !slices.Contains(u.Actions, "administrator") {
			t.Fatalf("%+v", u)
		}
		ok(t, r.SetUser(u.ID, "administrator"))
		if !find(computer.users, sara).Administrator {
			t.Error("there is no way back")
		}
	})
}

func TestUsers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		computer := newPretend()
		r := newRoom(t, computer)
		for _, step := range []struct {
			name, what string
			is         func() bool
		}{
			{"ali", "off", func() bool { return !find(computer.users, ali).Enabled }},
			{"ali", "on", func() bool { return find(computer.users, ali).Enabled }},
			{"ali", "administrator", func() bool { return find(computer.users, ali).Administrator }},
			{"ali", "normal", func() bool { return !find(computer.users, ali).Administrator }},
			{"boss", "off", func() bool { return !find(computer.users, boss).Enabled }},
		} {
			u := r.user(t, step.name)
			if !slices.Contains(u.Actions, step.what) {
				t.Fatalf("%s has no %s: %+v", step.name, step.what, u)
			}
			ok(t, r.SetUser(u.ID, step.what))
			if !step.is() || len(r.problems) > 0 {
				t.Fatalf("%s: %s: %v", step.name, step.what, r.problems)
			}
		}
		if v, _ := r.Rules(); len(v.Others) != 0 {
			t.Error("somebody who is off can't help")
		}
		asked := r.questions
		if err := r.SetUser(r.user(t, "Sara").ID, "off"); err == nil || r.questions != asked {
			t.Errorf("Windows asks for something that isn't possible: %v", err)
		}
		r.Password(r.user(t, "Sara").ID)
		r.Password(r.user(t, "ali").ID)
		if !slices.Equal(r.opened, []string{OwnPassword, Passwords}) {
			t.Error(r.opened)
		}
		if u := r.user(t, "Administrator"); len(u.Actions) > 0 {
			t.Errorf("%+v", u)
		}
		// Windows gives no time for some accounts, like the ones of Microsoft. That isn't "never".
		for i := range computer.users {
			computer.users[i].LastSignIn = 0
		}
		for name, want := range map[string]string{"Sara": "Now", "ali": "Not known"} {
			if u := r.user(t, name); u.Last != want {
				t.Errorf("the last sign-in of %s is %q, want %q", name, u.Last, want)
			}
		}
	})
}

func TestFirewall(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		computer := newPretend()
		computer.rules = []Rule{
			{Name: "Old game", Program: `C:\Games\old.exe`, Side: In, On: true, Networks: AtHome},
			{Name: "Oopsdex blocks old.exe (out)", Program: `C:\Else\a.exe`, Side: Out, On: true, Networks: allKinds},
		}
		before := computer.state()
		r := newRoom(t, computer)
		r.Online([]guard.Connection{{Program: `C:\Games\old.exe`, Name: "old.exe", Remote: netip.MustParseAddrPort("1.1.1.1:443")}, {Program: `C:\Windows\System32\svchost.exe`, Remote: netip.MustParseAddrPort("1.1.1.1:443")}})
		game := func() ProgramView {
			v, err := r.Firewall()
			if err != nil {
				t.Fatal(err)
			}
			return v.Programs[slices.IndexFunc(v.Programs, func(p ProgramView) bool { return p.Name == "old.exe" })]
		}
		if g := game(); g.Out != allowed || g.In != onlyHome || g.Seen != 1 {
			t.Fatalf("%+v", g)
		}
		for _, step := range []struct{ do, out, in string }{{"block", blocked, blocked}, {"home", onlyHome, onlyHome}, {"block", blocked, blocked}, {"allow", allowed, onlyHome}} {
			ok(t, r.SetProgram(game().ID, step.do))
			if g := game(); g.Out != step.out || g.In != step.in || len(r.problems) > 0 {
				t.Errorf("after %s: %+v %v", step.do, g, r.problems)
			}
		}
		if computer.state() != before {
			t.Errorf("something is different:\n%s\n%s", before, computer.state())
		}
		v, _ := r.Firewall()
		for _, p := range v.Programs {
			if p.Name == "svchost.exe" && len(p.Actions) > 0 {
				t.Error("somebody could block Windows")
			}
		}
		if err := r.BlockFile(`C:\Windows\System32\svchost.exe`); err == nil {
			t.Error("somebody can block Windows")
		}
		computer.facts.Firewall = "Other Firewall"
		if err := r.BlockFile(`C:\Games\old.exe`); err == nil || !strings.Contains(err.Error(), "Other Firewall") {
			t.Errorf("the other firewall is in charge: %v", err)
		}
		if g := game(); len(g.Actions) > 0 || !strings.HasPrefix(g.Says, "Other Firewall decides") {
			t.Errorf("%+v", g)
		}
		v, _ = r.Firewall()
		if !v.Other || slices.ContainsFunc(v.Networks, func(n NetworkView) bool { return n.Mark != "" || n.Does != "Other Firewall" }) {
			t.Errorf("Windows doesn't decide here: %+v", v.Networks)
		}
		if rules, _ := r.Rules(); strings.Contains(rules.Lines[4].About, "page Firewall") {
			t.Error(rules.Lines[4].About)
		}
	})
}

// TestSameRules is a program with a rule for each network and each protocol.
func TestSameRules(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		computer := newPretend()
		for _, networks := range []int{Work, Work, AtHome, AtHome, Outside, Outside} {
			computer.rules = append(computer.rules, Rule{Name: "Desk", Program: `C:\Desk\desk.exe`, Side: In, On: true, Networks: networks})
		}
		computer.rules = append(computer.rules, Rule{Name: "Desk", Program: `C:\Desk\desk.exe`, Side: Out, On: true, Networks: AtHome})
		v, err := newRoom(t, computer).Firewall()
		if err != nil || len(v.Rules) != 2 || v.Rules[0].Where != "Everywhere" || v.Rules[1].Where != "At home" {
			t.Errorf("%+v %v", v.Rules, err)
		}
	})
}

// TestMovedProgram is a program that makes a new folder for each version.
func TestMovedProgram(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		computer := newPretend()
		old, fresh := `C:\Users\sara\AppData\Local\Chat\app-1.0\Chat.exe`, `C:\Users\sara\AppData\Local\Chat\app-1.1\Chat.exe`
		computer.files = append(computer.files, old)
		r := newRoom(t, computer)
		online := func(program string) {
			r.Online([]guard.Connection{{Program: program, Name: "Chat.exe", Remote: netip.MustParseAddrPort("1.1.1.1:443")}})
		}
		online(old)
		ok(t, r.BlockFile(old))
		r.Look()
		online(`C:\Users\sara\Downloads\Chat.exe`) // another program with the same name
		computer.files = append(slices.DeleteFunc(computer.files, func(f string) bool { return f == old }), fresh, `C:\Users\sara\Downloads\Chat.exe`)
		r.Look()
		if len(r.notices) > 0 || r.Summary().Fire > 0 {
			t.Fatal(r.notices)
		}
		online(fresh)
		r.Look()
		r.Look()
		if len(r.notices) != 1 || r.Summary().Fire != 1 {
			t.Fatal(r.notices, r.Summary())
		}
		v, _ := r.Firewall()
		i := slices.IndexFunc(v.Programs, func(p ProgramView) bool { return slices.Contains(p.Actions, "again") })
		ok(t, r.Again(v.Programs[i].ID))
		if blockedBy(computer.rules, fresh, Out) != allKinds || len(computer.rules) != 2 || r.Summary().Fire != 0 {
			t.Errorf("%+v %v", computer.rules, r.problems)
		}
	})
}

func TestPath(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := newRoom(t, newPretend())
		old := r.path
		r.Look()
		r.path.Text = `C:\Evil;` + old.Text
		r.Look()
		if len(r.notices) > 0 {
			t.Error("nobody wanted to know it")
		}
		r.path = old
		ok(t, r.Save(map[string]string{"path": "on"}))
		if r.questions > 0 {
			t.Error("that needs no rights")
		}
		r.path.Text = old.Text + `;c:\oopsdex\bin\`
		r.Look()
		if len(r.notices) > 0 || r.Summary().Rules > 0 {
			t.Error("that was Oopsdex itself")
		}
		old = r.path // the old one that comes back has it too
		r.path.Text = `C:\Evil;` + old.Text
		r.Look()
		r.Look()
		v, _ := r.Rules()
		if len(r.notices) != 1 || r.Summary().Rules != 1 || v.Path == nil || v.Lines[1].Mark != "bad" || !slices.Equal(v.Path.Added, []string{`C:\Evil`}) {
			t.Fatalf("%v %+v", r.notices, v.Path)
		}
		r.open() // after a restart, it still knows the old one
		r.Look()
		ok(t, r.BackPath())
		if r.path != old || r.Summary().Rules > 0 {
			t.Errorf("%+v", r.path)
		}
		r.path.Text = `%USERPROFILE%\bin;C:\Tools`
		r.Look()
		if v, _ := r.Rules(); v.Path == nil || !v.Path.Reordered {
			t.Error("another folder is the first one now")
		}
		ok(t, r.KeepPath())
		r.path = UserPath{}
		r.Look()
		if v, _ := r.Rules(); v.Path == nil || len(v.Path.Gone) != 2 {
			t.Error("everything is gone")
		}
		ok(t, r.BackPath())
		if r.path.Text != `%USERPROFILE%\bin;C:\Tools` || r.path.Plain {
			t.Errorf("%+v", r.path)
		}
	})
}

// TestCompany: Oopsdex shows everything, and changes nothing.
func TestCompany(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		computer := newPretend()
		r := newRoom(t, computer)
		r.Save(map[string]string{"lock": "600"})
		synctest.Wait()
		computer.facts.Company, computer.wrote = "this computer belongs to a school", 0 // since then
		v, _ := r.Rules()
		for _, l := range v.Lines {
			if (l.Fixed == "") != (l.ID == "path") || l.Undo != "" {
				t.Errorf("%+v", l)
			}
		}
		r.Online([]guard.Connection{{Program: `C:\Games\old.exe`, Remote: netip.MustParseAddrPort("1.1.1.1:443")}})
		f, _ := r.Firewall()
		if f.Locked == "" || len(f.Programs) != 1 || len(f.Programs[0].Actions) > 0 {
			t.Errorf("%+v", f)
		}
		if u := r.user(t, "ali"); len(u.Actions) > 0 {
			t.Errorf("%+v", u)
		}
		r.Save(map[string]string{"lock": "300"})
		synctest.Wait()
		r.Undo("lock")
		synctest.Wait()
		if computer.wrote > 0 {
			t.Error("it changed something")
		}
	})
}

func TestMay(t *testing.T) {
	networks := newPretend().networks
	const program = `C:\a.exe`
	rule := func(block bool, side Side, where int) Rule {
		return Rule{Program: program, Side: side, Block: block, On: true, Networks: where}
	}
	for name, tt := range map[string]struct {
		rules []Rule
		side  Side
		want  string
	}{
		"nothing":             {nil, Out, allowed},
		"nothing, in":         {nil, In, blocked},
		"a rule for it":       {[]Rule{rule(false, In, allKinds)}, In, allowed},
		"both":                {[]Rule{rule(false, In, allKinds), rule(true, In, allKinds)}, In, blocked},
		"only at home":        {[]Rule{rule(true, Out, Work|Outside)}, Out, onlyHome},
		"not at home":         {[]Rule{rule(true, Out, AtHome)}, Out, sometimes},
		"the other side":      {[]Rule{rule(true, In, allKinds)}, Out, allowed},
		"a rule that is off":  {[]Rule{{Program: program, Side: Out, Block: true, Networks: allKinds}}, Out, allowed},
		"only for some of it": {[]Rule{{Program: program, Side: Out, Block: true, On: true, Partly: true, Networks: allKinds}}, Out, allowed},
		"another program":     {[]Rule{{Program: `C:\b.exe`, Side: Out, Block: true, On: true, Networks: allKinds}}, Out, allowed},
	} {
		if got := may(networks, tt.rules, program, tt.side); got != tt.want {
			t.Errorf("%s: it is %q, and not %q", name, got, tt.want)
		}
	}
	networks[1].On = false
	if got := may(networks, []Rule{rule(true, Out, allKinds)}, program, Out); got != sometimes {
		t.Errorf("without the firewall in one network, it is %q", got)
	}
}

// TestLeave is what the uninstaller does.
func TestLeave(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		computer := newPretend()
		before := computer.state()
		r := newRoom(t, computer)
		leave := func(back bool) int { return Leave(computer, r.o.Ask, r.file, back) }
		if n := leave(false); n != 0 {
			t.Errorf("%d", n)
		}
		ok(t, r.Save(map[string]string{"asks": "1", "lock": "600", "tries": "10"}))
		ok(t, r.BlockFile(`C:\Games\old.exe`))
		ok(t, r.BlockSites("youtube.com tiktok.com"))
		if n := leave(false); n != 6 {
			t.Errorf("%d, and not 6", n)
		}
		r.yes = r.questions
		if n := leave(true); n != 6 {
			t.Errorf("somebody said no, but there are only %d", n)
		}
		r.yes = 99
		if n := leave(true); n != 0 || computer.state() != before {
			t.Errorf("%d stay:\n%s\n%s", n, before, computer.state())
		}
		r.open()
		ok(t, r.SetUser(r.user(t, "ali").ID, "off"))
		if n := leave(true); n != 0 || find(computer.users, ali).Enabled {
			t.Error("the uninstaller lets somebody in again")
		}
	})
	if Leave(nil, Asker{}, "", true) != 0 {
		t.Error("not on this system")
	}
}
