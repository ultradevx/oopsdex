// Package notice decides when the system shows a notification. There is at most one per minute: what
// comes in the meantime is counted, and shown together.
package notice

import (
	"fmt"
	"slices"
	"sync"
	"time"
)

// Pause is the shortest time between two notifications.
const Pause = time.Minute

// Notice is one notification. Names from outside are only in the title: some Linux desktops read
// HTML in the text, and would load a picture from it.
type Notice struct {
	Title string
	Text  string
	Look  bool // it is about a sign of malware, not only something new
	Alone bool // it is never counted together with others, and lets them go first
	Now   bool // it doesn't wait for the pause, because in a minute it is too late. It comes alone
}

// Counter gets each event and shows it, or counts it for later. It never waits for the system: that
// can take long to show a notification, or never answer.
type Counter struct {
	show  func(Notice) error
	now   func() time.Time
	after func(time.Duration, func()) // calls the function later
	apart func(func())                // calls the function at once, but doesn't wait for it

	mu      sync.Mutex
	ready   bool      // the system can show something, see Ready
	last    time.Time // when it showed something, or tried to
	failed  int       // how many times in a row that didn't work
	planned bool      // flush comes later
	showing bool
	forgets int // how many times somebody looked at the window
	waiting []Notice
}

// most is how many notices can wait. More of them say nothing new.
const most = 1000

// NewCounter makes a Counter. show gets each notification. If it gives an error, it gets the same
// notification again later.
func NewCounter(show func(Notice) error) *Counter {
	return &Counter{show: show, now: time.Now, after: func(d time.Duration, f func()) { time.AfterFunc(d, f) }, apart: func(f func()) { go f() }}
}

// Ready says that the system can show notifications now. What came before is shown then.
func (c *Counter) Ready() {
	c.mu.Lock()
	c.ready = true
	c.mu.Unlock()
	c.plan()
}

// Add shows notices now, or after the pause.
func (c *Counter) Add(notices ...Notice) {
	c.mu.Lock()
	c.waiting = append(c.waiting, notices[:min(len(notices), max(0, most-len(c.waiting)))]...)
	c.mu.Unlock()
	c.plan()
}

// Forget drops what waits, because somebody looks at the window now.
func (c *Counter) Forget() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.waiting = nil
	c.forgets++
}

// plan decides when the next notification comes.
func (c *Counter) plan() {
	c.mu.Lock()
	now := c.failed == 0 && slices.ContainsFunc(c.waiting, func(n Notice) bool { return n.Now })
	if !c.ready || c.planned && !now || c.showing || len(c.waiting) == 0 {
		c.mu.Unlock()
		return
	}
	c.planned = true
	pause := Pause
	if c.failed > 0 { // each time, it waits longer
		pause = min(Pause<<min(c.failed-1, 6), time.Hour)
	}
	wait := pause - c.now().Sub(c.last)
	if now {
		wait = 0
	}
	c.mu.Unlock()
	if wait <= 0 || wait > pause { // more than the pause: somebody has set the clock back
		c.flush()
	} else {
		c.after(wait, c.flush)
	}
}

func (c *Counter) flush() {
	c.mu.Lock()
	c.planned = false
	notices, forgets := c.waiting, c.forgets
	if len(notices) == 0 {
		c.mu.Unlock()
		return
	}
	notices, rest := next(notices)
	c.waiting, c.last, c.showing = rest, c.now(), true
	c.mu.Unlock()
	c.apart(func() {
		err := c.show(together(notices))
		c.mu.Lock()
		c.showing = false
		if err == nil {
			c.failed = 0
		} else if c.failed++; forgets == c.forgets {
			c.waiting = append(notices, c.waiting...)
		}
		c.mu.Unlock()
		c.plan()
	})
}

// next gives the notices for one notification, and the ones that wait for the next one.
func next(waiting []Notice) (now, rest []Notice) {
	if i := slices.IndexFunc(waiting, func(n Notice) bool { return n.Now }); i >= 0 {
		return []Notice{waiting[i]}, slices.Delete(slices.Clone(waiting), i, i+1)
	}
	for _, n := range waiting {
		if n.Alone {
			rest = append(rest, n)
		} else {
			now = append(now, n)
		}
	}
	if len(now) == 0 {
		return rest[:1:1], rest[1:] // whoever adds to the first one must not write over the others
	}
	return now, rest
}

// together makes one notification of several. A sign of malware must not get lost between new things
// that are normal.
func together(notices []Notice) Notice {
	if len(notices) == 1 {
		return notices[0]
	}
	var look []Notice
	for _, n := range notices {
		if n.Look {
			look = append(look, n)
		}
	}
	const open = "Open Oopsdex to see them."
	switch len(look) {
	case 0:
		return Notice{Title: fmt.Sprintf("%d new things on your computer", len(notices)), Text: open}
	case 1:
		more := "One more thing is new. "
		if n := len(notices) - 1; n > 1 {
			more = fmt.Sprintf("%d more things are new. ", n)
		}
		return Notice{Title: look[0].Title, Text: more + open, Look: true}
	}
	return Notice{Title: fmt.Sprintf("Look at %d programs", len(look)), Text: open, Look: true}
}
