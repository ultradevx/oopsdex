package main

import (
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/ultradevx/oopsdex/app/internal/notice"
)

type fakeWindow struct {
	frame
	shown, focused int
	ran            []string
}

func (w *fakeWindow) ExecJS(js string) { w.ran = append(w.ran, js) }

func (w *fakeWindow) UnMinimise() {}
func (w *fakeWindow) Show() application.Window {
	w.shown++
	return fakeShown{w: w}
}

type fakeShown struct {
	application.Window
	w *fakeWindow
}

func (s fakeShown) Focus() { s.w.focused++ }

func newDesktop(makes func(closed func()) frame) *desktop {
	return &desktop{counter: notice.NewCounter(func(notice.Notice) error { return nil }), noWindow: func() string { return "" }, makeWindow: makes}
}

// While Windows makes a window, it can handle the next click on the icon in the same thread. If open
// waited for the first window then, the app would never do anything again.
func TestOpenWhileOpening(t *testing.T) {
	made := 0
	var d *desktop
	window := &fakeWindow{}
	d = newDesktop(func(func()) frame {
		made++
		d.open()
		if !d.visible() {
			t.Error("the window comes, but it isn't visible")
		}
		return window
	})
	done := make(chan bool)
	go func() { d.open(); done <- true }()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("it waits for itself")
	}
	if made != 1 || d.shown() != window {
		t.Errorf("it made %d windows", made)
	}
	d.open()
	if made != 1 || window.shown != 1 || window.focused != 1 {
		t.Errorf("made %d, shown %d and focused %d times", made, window.shown, window.focused)
	}
}

func TestCloseAndOpen(t *testing.T) {
	var closes func()
	made := 0
	d := newDesktop(func(closed func()) frame {
		made++
		closes = closed
		if made == 2 {
			closed() // somebody was faster than the app
		}
		return &fakeWindow{}
	})
	d.open()
	closes()
	if d.visible() {
		t.Error("the closed window is still there")
	}
	d.open()
	if d.visible() || made != 2 {
		t.Errorf("a window that closed at once is still there, %d made", made)
	}
	d.open()
	if !d.visible() || made != 3 {
		t.Errorf("no window after %d", made)
	}
}

func TestNextZoom(t *testing.T) {
	for _, test := range []struct {
		zoom float64
		by   int
		want float64
	}{{1, 1, 1.1}, {1.1, 1, 1.25}, {1.25, -1, 1.1}, {1, -1, 1}, {2, 1, 2}, {1.75, 0, 1}, {1.3, 1, 1.5}, {1.0999, 1, 1.25}, {0, 1, 1.1}} {
		if got := nextZoom(test.zoom, test.by); got != test.want {
			t.Errorf("%v by %d: got %v, want %v", test.zoom, test.by, got, test.want)
		}
	}
}

// Somebody can click on a notification while another page is open. What it is about is on Home.
func TestNotificationOpensHome(t *testing.T) {
	window := &fakeWindow{}
	d := newDesktop(func(func()) frame { return window })
	d.openHome() // a new window starts with Home
	if len(window.ran) != 0 {
		t.Errorf("a new window got %q", window.ran)
	}
	d.openHome()
	if len(window.ran) != 1 || window.ran[0] != "go('home')" || window.shown != 1 {
		t.Errorf("the window got %q, and was shown %d times", window.ran, window.shown)
	}
}
