package hacked

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/ultradevx/oopsdex/app/internal/help"
	"github.com/ultradevx/oopsdex/app/internal/settings"
	files "github.com/ultradevx/oopsdex/handbook"
	"github.com/ultradevx/oopsdex/internal/handbook"
)

func start(t *testing.T) (*Way, *settings.Hacked) {
	t.Helper()
	guides, err := handbook.LoadGuides(files.Files)
	if err != nil {
		t.Fatal(err)
	}
	h := help.New(help.Options{Guides: guides})
	now := &settings.Hacked{}
	return New(Options{Guide: h.Guide, Load: func() settings.Hacked { return *now }, Save: func(change func(*settings.Hacked)) error { change(now); return nil }}), now
}

func TestEveryAnswerHasItsGuide(t *testing.T) {
	w, _ := start(t)
	page, err := os.ReadFile("../page/static/hacked.js")
	if err != nil {
		t.Fatal(err)
	}
	for what, guide := range answers {
		if err := w.Start(what); err != nil {
			t.Fatal(err)
		}
		if v := w.View(); v.Guide != guide || v.Steps < 3 || v.Step != 0 {
			t.Errorf("%s: got %+v", what, v)
		}
		if !strings.Contains(string(page), `["`+what+`", `) {
			t.Errorf("the page has no words for %s", what)
		}
		if picture, err := w.Picture(); err != nil || !strings.HasPrefix(picture, "<svg") {
			t.Errorf("%s: %q, %v", what, picture, err)
		}
	}
	if err := w.Start("guides/opened/other"); err == nil {
		t.Error("it takes an answer that isn't there")
	}
}

func TestWay(t *testing.T) {
	w, now := start(t)
	if v := w.View(); v.What != "" || v.Guide != "" {
		t.Errorf("nobody began, but got %+v", v)
	}
	if _, err := w.Picture(); err == nil {
		t.Error("there is a picture before somebody chose")
	}
	if w.Done(0, true) == nil || w.Show(0) == nil {
		t.Error("there is no step yet")
	}
	w.Start("person")
	all := w.View().Steps
	for n := range all {
		if err := w.Done(n, n != 1 && n != 3); err != nil {
			t.Fatal(err)
		}
	}
	if v := w.View(); v.Step != all || !slices.Equal(v.Left, []int{1, 3}) {
		t.Errorf("got %+v", v)
	}
	// Later, they could do it.
	w.Show(3)
	if err := w.Done(3, true); err != nil || !slices.Equal(w.View().Left, []int{1}) {
		t.Errorf("got %+v, %v", w.View(), err)
	}
	for _, wrong := range []int{-1, all} {
		if w.Done(wrong, true) == nil {
			t.Errorf("it did step %d", wrong)
		}
	}
	// An update can have fewer steps.
	now.Step, now.Left = 99, []int{-3, 1, 98}
	if v := w.View(); v.Step != all || !slices.Equal(v.Left, []int{1}) {
		t.Errorf("got %+v", v)
	}
	if err := w.End(); err != nil || w.View().What != "" {
		t.Errorf("got %+v, %v", w.View(), err)
	}
}
