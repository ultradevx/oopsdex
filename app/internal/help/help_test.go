package help

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	files "github.com/ultradevx/oopsdex/handbook"
	"github.com/ultradevx/oopsdex/internal/guard"
	"github.com/ultradevx/oopsdex/internal/handbook"
)

// newHelp is the help on a computer where the updates are old.
func newHelp(t *testing.T, system string) (h *Help, looks chan bool) {
	t.Helper()
	guides, err := handbook.LoadGuides(files.Files)
	if err != nil {
		t.Fatal(err)
	}
	if len(guides) < 30 {
		t.Fatalf("the program has only %d guides in it", len(guides))
	}
	looks = make(chan bool, 10)
	h = New(Options{Guides: guides, System: system, Changed: func() { looks <- true }, Look: func(_ context.Context, guides []handbook.Guide) []guard.Check {
		find := func(id string) *handbook.Guide { return handbook.FindGuide(guides, "guides/windows/"+id) }
		return []guard.Check{
			{ID: "antivirus", Name: "Microsoft Defender", State: guard.StateOn, Text: "on", Guide: find("antivirus")},
			{ID: "updates", Name: "Windows Update", State: guard.StateOld, Text: "47 days old", Guide: find("updates")},
			{ID: "disk", Name: "Disk", State: guard.StateUnknown, Text: "Oopsdex can't see it", Guide: find("disk")},
		}
	}})
	return h, looks
}

func TestProtection(t *testing.T) {
	h, looks := newHelp(t, "windows")
	now := time.Now()
	h.now = func() time.Time { return now }
	if p := h.Protection(); p.Looked || !p.Looking || p.About != "" || p.Checks == nil {
		t.Errorf("before the first answer: %+v", p)
	}
	h.Protection() // no second look
	<-looks
	p := h.Protection()
	if !p.Looked || p.Looking || len(p.Checks) != 3 || !strings.HasPrefix(p.About, "1 thing needs you.") {
		t.Errorf("got %+v", p)
	}
	var guides []string
	for _, c := range p.Checks {
		guides = append(guides, c.Guide)
	}
	if want := []string{"", "guides/windows/updates", "guides/windows/disk"}; !slices.Equal(guides, want) {
		t.Errorf("got the guides %q, want %q", guides, want)
	}
	if on, known := h.Antivirus(); !on || !known {
		t.Error("it doesn't see the antivirus program")
	}
	now = now.Add(Fresh + time.Second)
	if p := h.Protection(); !p.Looked || !p.Looking { // the old answers stay until the new ones are there
		t.Errorf("later: %+v", p)
	}
	<-looks
	if len(looks) > 0 {
		t.Error("it looked more often")
	}
}

func TestGuide(t *testing.T) {
	h, looks := newHelp(t, "windows")
	h.Look()
	<-looks
	g, err := h.Guide("guides/windows/updates")
	if err != nil || !g.Opens || g.Opened || len(g.Steps) < 3 || g.Check == nil || g.Check.Text != "47 days old" {
		t.Errorf("got %+v, %v", g, err)
	}
	if address, err := h.Settings(g.ID); err != nil || address != "ms-settings:windowsupdate" {
		t.Errorf("got %q, %v", address, err)
	}
	g, err = h.Guide("guides/opened/stealer")
	if err != nil || !g.Opened || g.Opens || g.Check != nil {
		t.Errorf("got %+v, %v", g, err)
	}
	for n, s := range g.Steps {
		link, err := h.Link(g.ID, n)
		if (s.Link != "") != (err == nil) || err == nil && !strings.HasPrefix(link, "https://") {
			t.Errorf("step %d: %q, %v", n, link, err)
		}
		if strings.Contains(s.Text+s.Title+s.Link, "https://") {
			t.Errorf("step %d has an address in its text", n)
		}
	}
	if g, err := h.Guide("guides/opened/new-kind"); err != nil || g.ID != "guides/opened/other" {
		t.Errorf("a kind without a guide: %+v, %v", g, err)
	}
	if text, err := h.Commands("guides/debian/antivirus", 0); err != nil || !strings.HasPrefix(text, "sudo apt install") {
		t.Errorf("got %q, %v", text, err)
	}
}

// What isn't in the handbook opens nothing. A page of the settings only opens on its own system.
func TestWrongGuide(t *testing.T) {
	h, _ := newHelp(t, "linux")
	if g, err := h.Guide("guides/windows/updates"); err != nil || g.Opens {
		t.Errorf("Windows Update on Linux: %+v, %v", g, err)
	}
	for _, id := range []string{"guides/windows/updates", "guides/debian/updates", "guides/opened/stealer", "ms-settings:windowsupdate", "", "../x"} {
		if address, err := h.Settings(id); err == nil {
			t.Errorf("%s opens %q", id, address)
		}
	}
	for _, id := range []string{"", "windows/updates", "guides/windows/../../x"} {
		if _, err := h.Guide(id); err == nil {
			t.Errorf("it has a guide %q", id)
		}
	}
	for _, n := range []int{-1, 1000} {
		if _, err := h.Link("guides/opened/stealer", n); err == nil {
			t.Errorf("step %d has a link", n)
		}
		if _, err := h.Commands("guides/debian/antivirus", n); err == nil {
			t.Errorf("step %d has commands", n)
		}
	}
}
