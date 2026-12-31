// Package notice decides when the system shows a notification. There is at most one per minute: what
// comes in the meantime is counted, and shown together.
package notice

import (
	"fmt"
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
}

// Counter gets each event and shows it, or counts it for later.
type Counter struct {
	show  func(Notice)
	now   func() time.Time
	after func(time.Duration, func()) // calls the function later

	mu      sync.Mutex
	last    time.Time // when it showed something
	waiting []Notice
}

// NewCounter makes a Counter. show gets each notification.
func NewCounter(show func(Notice)) *Counter {
	return &Counter{show: show, now: time.Now, after: func(d time.Duration, f func()) { time.AfterFunc(d, f) }}
}

// Add shows notices now, or after the pause.
func (c *Counter) Add(notices ...Notice) {
	if len(notices) == 0 {
		return
	}
	c.mu.Lock()
	first := len(c.waiting) == 0 // otherwise somebody waits already
	c.waiting = append(c.waiting, notices...)
	wait := Pause - c.now().Sub(c.last)
	c.mu.Unlock()
	switch {
	case !first:
	case wait <= 0 || wait > Pause: // more than the pause: somebody has set the clock back
		c.flush()
	default:
		c.after(wait, c.flush)
	}
}

// Forget drops what waits, because somebody looks at the window now.
func (c *Counter) Forget() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.waiting = nil
}

func (c *Counter) flush() {
	c.mu.Lock()
	notices := c.waiting
	c.waiting = nil
	if len(notices) > 0 {
		c.last = c.now()
	}
	c.mu.Unlock()
	if len(notices) > 0 {
		c.show(together(notices))
	}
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
