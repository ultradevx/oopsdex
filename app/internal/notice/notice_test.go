package notice

import (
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
	c = NewCounter(func(n Notice) { titles = append(titles, n.Title) })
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
	c := NewCounter(func(n Notice) { all <- n })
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
	close(all)
	if len(all) != 1 {
		t.Errorf("got %d notifications in the same minute", len(all))
	}
}
