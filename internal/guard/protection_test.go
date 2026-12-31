package guard

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

var testNow = time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)

func ago(days int) time.Time { return testNow.AddDate(0, 0, -days) }

// checkAnswer compares a state and a part of the texts.
func checkAnswer(t *testing.T, got answer, state State, text string) {
	t.Helper()
	if got.state != state || !strings.Contains(got.name+": "+got.text+". "+got.reason, text) {
		t.Errorf("got %+v, want %s with %q", got, state, text)
	}
	if got.state == StateUnknown && got.reason == "" {
		t.Error("an unknown state must say why")
	}
	if got.text == "" {
		t.Error("the text is missing")
	}
}

func TestProtectionLimit(t *testing.T) {
	forever := make(chan struct{})
	defer close(forever)
	looks := []look{
		{"firewall", "Firewall", func(context.Context) answer { return on("on", "") }},
		{"disk", "Disk", func(context.Context) answer { <-forever; return on("on", "") }}, // like a call into Windows that hangs
		{"login", "Login", func(ctx context.Context) answer { <-ctx.Done(); return unknown("killed") }},
	}
	start := time.Now()
	checks := protection(context.Background(), looks, nil, nil, 50*time.Millisecond)
	if time.Since(start) > time.Second {
		t.Errorf("it took %v", time.Since(start))
	}
	if checks[0].State != StateOn {
		t.Errorf("the quick one is lost: %+v", checks[0])
	}
	for _, c := range checks[1:] {
		if c.State != StateUnknown || !strings.Contains(c.Reason, "in time") {
			t.Errorf("got %+v, want unknown", c)
		}
	}
}

func TestProtectionNames(t *testing.T) {
	looks := []look{
		{"antivirus", "Antivirus program", func(context.Context) answer {
			return on("on", "").of("Evil\x1b[2J\n`Guard`\u202e" + strings.Repeat("x", 100))
		}},
		{"firewall", "Firewall", func(context.Context) answer { return on("on", "").of("\n") }},
	}
	guides := []handbook.Guide{{ID: "guides/linux/antivirus"}, {ID: "guides/debian/antivirus"}, {ID: "guides/windows/firewall"}}
	checks := protection(context.Background(), looks, []string{"ubuntu", "debian", "linux"}, guides, time.Second)
	if name := checks[0].Name; strings.ContainsAny(name, "\x1b\n`[\u202e") || len(name) > 60 || !strings.HasPrefix(name, "Evil") {
		t.Errorf("the name of a program can change the output: %q", name)
	}
	if checks[1].Name != "Firewall" {
		t.Errorf("got the name %q", checks[1].Name)
	}
	if g := checks[0].Guide; g == nil || g.ID != "guides/debian/antivirus" {
		t.Errorf("got %+v, want the guide of the nearest system", g)
	}
	if checks[1].Guide != nil {
		t.Errorf("got a guide of another system: %+v", checks[1].Guide)
	}
}

func TestProtectionAbout(t *testing.T) {
	for _, c := range []struct{ states, want string }{
		{"", "can't look at the protection"},
		{"on on", "doesn't prove"},
		{"on off", "1 thing needs you. The rest is on."},
		{"old off unknown", "2 things need you. There is 1 thing that Oopsdex can't see."},
		{"on unknown unknown", "Everything that Oopsdex can see is on. There are 2 things that it can't see."},
		{"unknown", "nobody knows"},
	} {
		var checks []Check
		for state := range strings.FieldsSeq(c.states) {
			checks = append(checks, Check{State: State(state)})
		}
		got := ProtectionAbout(checks)
		if !strings.Contains(got, c.want) {
			t.Errorf("%q: got %q, want %q", c.states, got, c.want)
		}
		if strings.Contains(got, "safe") || strings.Contains(got, "clean") {
			t.Errorf("nobody can promise this: %q", got)
		}
	}
}

// TestGuidesForEveryCheck: when something is off, there must be steps for it on every system.
func TestGuidesForEveryCheck(t *testing.T) {
	guides, err := handbook.LoadGuides(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	usual := []string{"antivirus", "firewall", "updates", "disk", "login"}
	for _, c := range []struct{ systems, things []string }{
		{[]string{"windows"}, usual},
		{[]string{"macos"}, append([]string{"apps", "system"}, usual...)},
		{[]string{"ubuntu", "debian", "linux"}, usual},
		{[]string{"fedora", "linux"}, usual},
		{[]string{"arch", "linux"}, usual},
	} {
		for _, thing := range c.things {
			if guideFor(guides, c.systems, thing) == nil {
				t.Errorf("handbook/guides/%s/%s.md is missing", c.systems[len(c.systems)-1], thing)
			}
		}
	}
}

// TestProtectionHere asks the real computer. Nobody knows what it has, so this only checks that each answer
// is complete and quick. With -v, it shows the answers, which helps on a system that you don't have.
func TestProtectionHere(t *testing.T) {
	guides, err := handbook.LoadGuides(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	checks := Protection(context.Background(), guides)
	took := time.Since(start)
	t.Logf("in %v: %s", took, ProtectionAbout(checks))
	if took > 3*time.Second { // it promises two, but a test computer can be very busy
		t.Errorf("it took %v", took)
	}
	for _, c := range checks {
		t.Logf("%s (%s) = %s: %s. %s", c.Name, c.ID, c.State, c.Text, c.Reason)
		if c.Name == "" || c.Text == "" || c.State == StateUnknown && c.Reason == "" {
			t.Errorf("a text is missing: %+v", c)
		}
		if c.Guide == nil {
			t.Errorf("%s has no guide", c.ID)
		}
	}
}
