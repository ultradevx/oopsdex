package page

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ultradevx/oopsdex/app/internal/clean"
	"github.com/ultradevx/oopsdex/app/internal/control"
	"github.com/ultradevx/oopsdex/app/internal/notice"
	"github.com/ultradevx/oopsdex/app/internal/watch"
	"github.com/ultradevx/oopsdex/internal/guard"
)

// pretend is a Windows that only is in the memory. Package control has a better one for its own tests.
type pretend struct {
	facts   control.Facts
	numbers map[control.Setting]uint32
	tries   control.Tries
	users   []control.User
	rules   []control.Rule
	hosts   string
	path    control.UserPath
	yes     bool          // what somebody answers when Windows asks
	pause   time.Duration // before that
}

func newPretend() *pretend {
	return &pretend{
		facts:   control.Facts{Desk: "S-1-5-21-1001", Me: "S-1-5-21-1001", Elevated: true, Windows: `C:\Windows`},
		numbers: map[control.Setting]uint32{control.Asks: 5, control.Remote: 0},
		tries:   control.Tries{Wait: 600, Over: 600},
		users: []control.User{
			{SID: "S-1-5-21-1001", Name: "sara", Full: "Sara", Administrator: true, Enabled: true, LastSignIn: time.Now().Add(-2 * time.Hour).Unix(), Microsoft: true},
			{SID: "S-1-5-21-1002", Name: "Office", Administrator: true, Enabled: true, LastSignIn: time.Now().Add(-19 * 24 * time.Hour).Unix()},
			{SID: "S-1-5-21-1003", Name: "ali", Full: "Ali", Enabled: true, LastSignIn: time.Now().Add(-26 * time.Hour).Unix()},
			{SID: "S-1-5-21-501", Name: "Guest", BuiltIn: true},
		},
		path: control.UserPath{There: true, Text: `C:\Users\sara\AppData\Local\Microsoft\WindowsApps;C:\Tools`},
		yes:  true,
	}
}

func (p *pretend) Facts() (control.Facts, error) { return p.facts, nil }
func (p *pretend) Number(s control.Setting) (*uint32, error) {
	if n, ok := p.numbers[s]; ok {
		return &n, nil
	}
	return nil, nil
}
func (p *pretend) SetNumber(s control.Setting, n *uint32) error {
	if delete(p.numbers, s); n != nil {
		p.numbers[s] = *n
	}
	return nil
}
func (p *pretend) Tries() (control.Tries, error)  { return p.tries, nil }
func (p *pretend) SetTries(t control.Tries) error { p.tries = t; return nil }
func (p *pretend) Users() ([]control.User, error) { return slices.Clone(p.users), nil }
func (p *pretend) user(sid string) *control.User {
	return &p.users[slices.IndexFunc(p.users, func(u control.User) bool { return u.SID == sid })]
}
func (p *pretend) SetAdministrator(sid string, on bool) error {
	p.user(sid).Administrator = on
	return nil
}
func (p *pretend) SetEnabled(sid string, on bool) error { p.user(sid).Enabled = on; return nil }
func (p *pretend) Networks() ([]control.Network, error) {
	return []control.Network{{Kind: control.AtHome, Now: true, On: true, OutOpen: true}, {Kind: control.Outside, On: true, OutOpen: true}, {Kind: control.Work, On: true, OutOpen: true}}, nil
}
func (p *pretend) Rules() ([]control.Rule, error) { return slices.Clone(p.rules), nil }
func (p *pretend) AddRule(r control.Rule) error   { p.rules = append(p.rules, r); return nil }
func (p *pretend) RemoveRule(name string) error {
	p.rules = slices.DeleteFunc(p.rules, func(r control.Rule) bool { return r.Name == name })
	return nil
}
func (p *pretend) Hosts() (string, error)     { return p.hosts, nil }
func (p *pretend) SetHosts(text string) error { p.hosts = text; return nil }
func (p *pretend) File(program string) (string, bool) {
	return program, !strings.Contains(program, "gone")
}

// panel makes the panel with this computer.
func (p *pretend) panel(folder string, w *watch.Watch) *control.Panel {
	answers := make(chan bool, 1)
	question := func(do func() control.Code) (func() control.Code, error) {
		if !p.yes {
			return nil, control.ErrNo
		}
		code := make(chan control.Code, 1)
		go func() {
			time.Sleep(p.pause)
			code <- do()
		}()
		return func() control.Code { return <-code }, nil
	}
	return control.NewPanel(control.Options{
		System: p, File: filepath.Join(folder, "control.json"), Clean: clean.New(nil),
		Ask: control.Asker{
			Change: func(text string) (func() control.Code, error) {
				return question(func() control.Code {
					return control.Apply(p, text, func(string, string, string) bool { return <-answers })
				})
			},
			Yes: func(string) (func() control.Code, error) {
				return question(func() control.Code { answers <- true; return control.Done })
			},
			No: func(string) { answers <- false },
		},
		Paths:   control.Paths{Read: func() (control.UserPath, error) { return p.path, nil }, Write: func(new control.UserPath) error { p.path = new; return nil }},
		Windows: func(string) error { return nil }, Notify: func(...notice.Notice) {}, Changed: func() {}, Visible: func() bool { return true }, Say: w.Say,
	})
}

// TestControl clicks through the pages about Windows.
func TestControl(t *testing.T) {
	w, win, ask := start(t)
	for _, what := range []string{"rules", "users", "firewall"} {
		if code, body, _ := ask("GET", "/api/"+what); code != 409 || !strings.Contains(body, "only has this page on Windows") {
			t.Errorf("without Windows, %s is %d %s", what, code, body)
		}
	}
	if code, _, _ := ask("POST", "/api/rules/undo?line=asks"); code != 409 {
		t.Error("without Windows, there is something to undo")
	}
	computer := newPretend()
	panel := computer.panel(t.TempDir(), w)
	win.parts.Control = panel
	h := Handler(win.parts)
	ask = func(method, path string) (int, string, http.Header) {
		answer := httptest.NewRecorder()
		h.ServeHTTP(answer, httptest.NewRequest(method, path, nil))
		return answer.Code, answer.Body.String(), answer.Header()
	}
	panel.Online([]guard.Connection{{Program: `C:\Games\old.exe`, Name: "old.exe", Remote: netip.MustParseAddrPort("203.0.113.5:443")}})
	done := func(what string) {
		t.Helper()
		if code, body, _ := ask("POST", "/api/"+what); code != 200 {
			t.Fatal(what, code, body)
		}
		for end := time.Now().Add(5 * time.Second); panel.Summary().Busy != "" && time.Now().Before(end); {
			time.Sleep(time.Millisecond)
		}
		if p := w.View().Problem; p != nil {
			t.Fatal(what, p)
		}
	}
	has := func(what string, texts ...string) {
		t.Helper()
		_, body, _ := ask("GET", "/api/"+what)
		for _, text := range texts {
			if !strings.Contains(body, text) {
				t.Errorf("%s doesn't have %q: %s", what, text, body)
			}
		}
	}
	has("view", `"control":{"has":true`)
	has("rules", `"level":"normal"`, `"value":"5"`)
	done("rules/save?asks=1&lock=600&path=on")
	has("rules", `"level":"strict"`, `"undo":"Ask yes or no"`)
	has("view", `"said":"Saved.`)
	done("rules/read")
	done("rules/undo?line=asks")
	if computer.numbers[control.Asks] != 5 {
		t.Error(computer.numbers)
	}
	has("users", `"name":"Ali"`, `"password":"Yes, a Microsoft account"`, `"password":"Not known"`)
	users, _ := panel.Users()
	ali := users.Users[slices.IndexFunc(users.Users, func(u control.UserView) bool { return u.Name == "Ali" })].ID
	done(fmt.Sprintf("users/set?id=%d&to=off", ali))
	if computer.user("S-1-5-21-1003").Enabled {
		t.Error("Ali can still sign in")
	}
	fire, _ := panel.Firewall()
	done(fmt.Sprintf("firewall/set?id=%d&to=block", fire.Programs[0].ID))
	has("firewall", `"out":"Blocked"`, `"mine":true`)
	done("firewall/site?sites=https%3A%2F%2Fyoutube.com%2Fa%2C+example.com")
	has("firewall", `"site":"youtube.com"`, `"site":"example.com"`, `"noSites":""`)
	done("firewall/open?site=youtube.com")
	done("firewall/open?site=example.com")
	if computer.hosts != "" {
		t.Errorf("something stays: %q", computer.hosts)
	}
	if code, _, _ := ask("POST", "/api/firewall/site?sites=update.microsoft.com"); code != 409 || computer.hosts != "" {
		t.Error("it blocks the updates of Windows")
	}
	if code, _, _ := ask("POST", "/api/users/set?id=99&to=off"); code != 409 {
		t.Error("it changes somebody who isn't there")
	}
	if code, _, _ := ask("POST", "/api/rules/save?EnableLUA=0"); code != 409 {
		t.Error("it saves another rule")
	}
	computer.path.Text = `C:\Evil;` + computer.path.Text
	panel.Look()
	has("rules", `"added":["C:\\Evil"]`)
	done("path/back")
	if strings.Contains(computer.path.Text, "Evil") {
		t.Error("the old PATH isn't back")
	}
}
