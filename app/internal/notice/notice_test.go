package notice

import (
	"errors"
	"strings"
	"testing"
	"time"
)

// clock is a time that only goes on when the test says so.
type clock struct {
	now   time.Time
	later []timer
}

type timer struct {
	at time.Time
	do func()
}

func (c *clock) pass(d time.Duration) {
	c.now = c.now.Add(d)
	due := c.later
	c.later = nil
	for _, t := range due {
		if t.at.After(c.now) {
			c.later = append(c.later, t)
		} else {
			t.do()
		}
	}
}

func newCounter() (c *Counter, time_ *clock, shown func() string) {
	var titles []string
	time_ = &clock{now: time.Date(2026, 1, 2, 14, 2, 0, 0, time.UTC)}
	c = NewCounter(func(n Notice) error { titles = append(titles, n.Title); return nil })
	c.apart = func(f func()) { f() }
	c.Ready()
	c.now = func() time.Time { return time_.now }
	c.after = func(d time.Duration, f func()) { time_.later = append(time_.later, timer{time_.now.Add(d), f}) }
	return c, time_, func() string {
		defer func() { titles = nil }()
		return strings.Join(titles, ", ")
	}
}

func TestOnePerMinute(t *testing.T) {
	c, clock, shown := newCounter()
	look := func(what, want string) {
		t.Helper()
		if got := shown(); got != want {
			t.Errorf("%s: got %q, want %q", what, got, want)
		}
	}
	c.Add(Notice{Title: "a"})
	look("the first one comes at once", "a")
	c.Add(Notice{Title: "b"})
	clock.pass(30 * time.Second)
	look("30 seconds later", "")
	c.Add(Notice{Title: "c"}, Notice{Title: "d"})
	clock.pass(29 * time.Second)
	look("59 seconds later", "")
	clock.pass(time.Second)
	look("after a minute, together", "3 new things on your computer")
	c.Add(Notice{Title: "e"})
	clock.pass(time.Minute)
	look("one alone keeps its text", "e")
	clock.pass(time.Hour)
	look("nothing is new", "")
	c.Add(Notice{Title: "f"}, Notice{Title: "g"})
	look("two at the same time", "2 new things on your computer")
	c.Add()
	clock.pass(time.Hour)
	look("nothing at all", "")
}

func TestTogether(t *testing.T) {
	chat, loader, run := Notice{Title: "Chat starts by itself now"}, Notice{Title: "Look at Loader", Look: true}, Notice{Title: "run is online", Look: true}
	for want, notices := range map[string][]Notice{
		"Look at Loader|One more thing is new. Open Oopsdex to see them.": {chat, loader},
		"Look at Loader|2 more things are new. Open Oopsdex to see them.": {chat, loader, chat},
		"Look at 2 programs|Open Oopsdex to see them.":                    {chat, loader, run},
		"2 new things on your computer|Open Oopsdex to see them.":         {chat, chat},
	} {
		if n := together(notices); n.Title+"|"+n.Text != want {
			t.Errorf("got %+v, want %q", n, want)
		}
	}
}

func TestForget(t *testing.T) {
	c, clock, shown := newCounter()
	c.Add(Notice{Title: "a"})
	c.Add(Notice{Title: "b"})
	c.Forget()
	clock.pass(2 * time.Minute)
	if got := shown(); got != "a" {
		t.Errorf("got %q after somebody has opened the window", got)
	}
	c.Add(Notice{Title: "c"})
	if got := shown(); got != "c" {
		t.Errorf("got %q for a new one", got)
	}
}

// The first look can be over before the system is ready for notifications. What it found must not get
// lost.
func TestBeforeReady(t *testing.T) {
	c, _, shown := newCounter()
	c.ready = false
	c.Add(Notice{Title: "Look at Loader", Look: true})
	c.Add(Notice{Title: "Chat starts by itself now"})
	if got := shown(); got != "" {
		t.Errorf("got %q too early", got)
	}
	c.Ready()
	if got := shown(); got != "Look at Loader" {
		t.Errorf("got %q", got)
	}
}

// The service for notifications can start later than the app.
func TestFails(t *testing.T) {
	c, clock, shown := newCounter()
	show, tries := c.show, 0
	broken := errors.New("no service")
	c.show = func(n Notice) error {
		if tries++; broken != nil {
			return broken
		}
		return show(n)
	}
	c.Add(Notice{Title: "a"})
	clock.pass(time.Minute)
	clock.pass(time.Minute)
	clock.pass(time.Minute)
	if tries != 3 { // after 0, 1 and 3 minutes
		t.Errorf("it tried %d times in 3 minutes", tries)
	}
	broken = nil
	c.Add(Notice{Title: "b"})
	clock.pass(4 * time.Minute)
	if got := shown(); got != "2 new things on your computer" {
		t.Errorf("got %q", got)
	}
	clock.pass(24 * time.Hour)
	if got := shown(); got != "" {
		t.Errorf("got %q twice", got)
	}

	broken = errors.New("no service again")
	c.Add(Notice{Title: "c"})
	c.Forget() // somebody has opened the window
	broken = nil
	clock.pass(24 * time.Hour)
	if got := shown(); got != "" {
		t.Errorf("got %q after somebody has opened the window", got)
	}
}

// A service that never answers must not stop the one who tells the news.
func TestHangs(t *testing.T) {
	c, end := NewCounter(nil), make(chan bool)
	tried := make(chan bool, 10)
	c.show = func(Notice) error { tried <- true; <-end; return nil }
	c.Ready()
	c.Add(Notice{Title: "a"})
	<-tried
	for range most + 5 {
		c.Add(Notice{Title: "b"})
	}
	if len(c.waiting) != most || len(tried) > 0 {
		t.Errorf("%d wait, and it tried it %d more times", len(c.waiting), len(tried))
	}
	close(end)
}

func TestClockSetBack(t *testing.T) {
	c, clock, shown := newCounter()
	c.Add(Notice{Title: "a"})
	clock.now = clock.now.Add(-24 * time.Hour)
	c.Add(Notice{Title: "b"})
	if got := shown(); got != "a, b" {
		t.Errorf("got %q: it would be quiet for a day", got)
	}
}

// TestManyAtOnce needs "go test -race" to find a mistake.
func TestManyAtOnce(t *testing.T) {
	all := make(chan Notice, 100)
	c := NewCounter(func(n Notice) error { all <- n; return nil })
	c.Ready()
	done := make(chan bool)
	for range 10 {
		go func() {
			for range 10 {
				c.Add(Notice{Title: "x"})
			}
			done <- true
		}()
	}
	for range 10 {
		<-done
	}
	c.Forget()
	<-all
	time.Sleep(50 * time.Millisecond)
	if len(all) > 0 {
		t.Errorf("got %d more notifications in the same minute", len(all))
	}
}

// The summary of the week is no new thing on the computer. It comes after the others, with its own words.
func TestAlone(t *testing.T) {
	c, clock, shown := newCounter()
	c.Add(Notice{Title: "first"})
	c.Add(Notice{Title: "summary", Alone: true}, Notice{Title: "a"}, Notice{Title: "b"})
	clock.pass(Pause)
	if got := shown(); got != "first, 2 new things on your computer" {
		t.Errorf("got %q", got)
	}
	clock.pass(Pause)
	if got := shown(); got != "summary" {
		t.Errorf("got %q", got)
	}
	if clock.pass(Pause); shown() != "" {
		t.Error("it comes twice")
	}
	works := c.show
	c.show = func(Notice) error { return errors.New("the system doesn't answer") }
	c.Add(Notice{Title: "x", Alone: true}, Notice{Title: "y", Alone: true})
	c.show = works
	clock.pass(Pause)
	clock.pass(Pause)
	if got := shown(); got != "x, y" {
		t.Errorf("got %q", got)
	}
}

// In a minute, somebody has pasted the command already. So this notice doesn't wait, and nothing hides it.
func TestNow(t *testing.T) {
	now := time.Date(2026, 5, 6, 10, 0, 0, 0, time.Local)
	var shown []Notice
	var later []func()
	c := NewCounter(func(n Notice) error { shown = append(shown, n); return nil })
	c.now, c.apart = func() time.Time { return now }, func(f func()) { f() }
	c.after = func(_ time.Duration, f func()) { later = append(later, f) }
	c.Ready()
	c.Add(Notice{Title: "first"})
	c.Add(Notice{Title: "second"}, Notice{Title: "third"})
	now = now.Add(time.Second)
	c.Add(Notice{Title: "danger", Look: true, Now: true})
	if len(shown) != 2 || shown[1].Title != "danger" {
		t.Fatalf("got %+v", shown)
	}
	now = now.Add(2 * Pause)
	for len(later) > 0 {
		f := later[0]
		later = later[1:]
		f()
	}
	if len(shown) != 3 || shown[2].Title != "2 new things on your computer" {
		t.Errorf("the others are lost: %+v", shown)
	}
}
