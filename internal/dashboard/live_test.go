package dashboard

import (
	"fmt"
	"io"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// liveProgram is one in the test list. did gets what happened to it.
func liveProgram(id string, did *[]string, facts ...string) LiveItem {
	act := func(key rune, does, yes string, result LiveResult) LiveAct {
		return LiveAct{Key: key, Does: does, Yes: yes, Busy: does + "ping…", Ask: func(w io.Writer) { Title(w, Careful, yes+" "+id+"?"); Part(w, "Undo", "Start it again.") },
			Do: func() LiveResult { *did = append(*did, does+" "+id); return result }}
	}
	force := act('s', "force", "by force", LiveResult{Says: id + " is stopped."})
	opens := act('o', "open", "", LiveResult{Says: "Opened it."})
	opens.Ask = nil
	return LiveItem{ID: id, Title: id, Facts: facts, Dot: Good,
		Print: func(w io.Writer) { Title(w, Good, "All about "+id); Note(w, strings.Repeat("It runs. ", 30)) },
		Acts: []LiveAct{act('s', "stop", "stop it", LiveResult{Says: id + " is still running.", Next: &force}), act('p', "pause", "pause it", LiveResult{Says: id + " is paused."}), opens,
			{Key: 'c', Does: "copy address", Do: func() LiveResult { return LiveResult{Says: "address", Copy: id} }}}}
}

func liveScreen(columns, rows int, did *[]string) *Screen {
	s := newLive(columns, rows, true, Live{More: "UDP too", Less: "without UDP"})
	other := LiveItem{ID: "sys", Title: "sys", Print: func(w io.Writer) { Title(w, Calm, "It isn't yours") }}
	s.showList(LiveList{Head: "3 programs", Items: []LiveItem{liveProgram("node", did, "shop"), liveProgram("redis", did), other}, Notes: "Most of this is normal."})
	return s
}

func TestLive(t *testing.T) {
	var did []string
	s := newLive(120, 24, true, Live{})
	wantText(t, s, "Oopsdex is looking…")
	s = liveScreen(120, 24, &did)
	wantText(t, s, "3 programs", "● node", "shop", "│ ● All about node", "Most of this is normal.", "s stop", "p pause", "o open", "c copy address", "a UDP too", "/ search", "q quit")
	mustNotHave(t, s, "leave out", "read again", "the fix", "place")

	// Each key asks first. Everything but "y" changes nothing.
	for _, no := range []Key{KeyNextPlace, KeyBack} {
		if press(s, KeyStop); s.live.ask == nil {
			t.Fatal("s doesn't ask")
		}
		wantText(t, s, "stop it node?", "Undo   Start it again.", "y stop it", "n no, change nothing")
		mustNotHave(t, s, "All about node", "q quit")
		for _, other := range []Key{KeyStop, KeyEnter, KeyCopy, KeyOpen, KeyRight, KeySearch, KeyDown, KeyReload, KeyTab} {
			if got := s.Press(other); got != Nothing || s.live.ask == nil {
				t.Errorf("key %v: got %v", other, got)
			}
		}
		if got := s.Press(no); got != Nothing || s.live.ask != nil {
			t.Errorf("no: got %v", got)
		}
		wantText(t, s, "All about node", "Nothing changed.")
	}
	if got := s.Press(KeyYes); got != Nothing {
		t.Errorf("y without a question: got %v", got)
	}
	press(s, KeyStop)
	if got := s.Press(KeyYes); got != Act || s.live.pending.Does != "stop" {
		t.Fatalf("yes: got %v", got)
	}
	// Until it is over, nothing else starts.
	if got := s.Press(KeyLastPlace); got != Nothing || s.live.ask != nil {
		t.Errorf("busy: got %v", got)
	}
	wantText(t, s, "stopping…")
	// It didn't end, so the next question comes, and its keys are there.
	s.finished(s.live.pending.Do(), "node")
	wantText(t, s, "by force node?", "y by force")
	press(s, KeyYes)
	s.finished(s.live.pending.Do(), "node")
	wantText(t, s, "node is stopped.")
	if want := []string{"stop node", "force node"}; !slices.Equal(did, want) {
		t.Errorf("got %q", did)
	}

	// Keys that don't work for this one aren't there, and do nothing.
	press(s, KeyEnd)
	wantText(t, s, "It isn't yours")
	mustNotHave(t, s, "s stop", "p pause", "o open", "c copy")
	for _, key := range []Key{KeyStop, KeyLastPlace, KeyOpen, KeyCopy} {
		if got := s.Press(key); got != Nothing || s.live.ask != nil {
			t.Errorf("key %v: got %v", key, got)
		}
	}
	if got := s.Press(KeyAll); got != Again || !s.live.all {
		t.Errorf("a: got %v", got)
	}
	wantText(t, s, "a without UDP")
	if got := s.Press(KeyQuit); got != Quit {
		t.Errorf("q: got %v", got)
	}
}

// A new list must never move the question, or a key, to another program.
func TestLiveChanges(t *testing.T) {
	var did []string
	s := liveScreen(120, 24, &did)
	press(s, KeyDown, KeyStop)
	s.showList(LiveList{Items: []LiveItem{liveProgram("first", &did), liveProgram("node", &did), liveProgram("redis", &did)}})
	wantText(t, s, "stop it redis?")
	s.showList(LiveList{Items: []LiveItem{liveProgram("first", &did), liveProgram("node", &did)}})
	wantText(t, s, "This one isn't there any more, so nothing changed.")
	if got := s.Press(KeyYes); got != Nothing {
		t.Errorf("y for one that is gone: got %v", got)
	}
	// The second question is only for the same one.
	press(s, KeyHome, KeyStop, KeyYes)
	s.showList(LiveList{Items: []LiveItem{liveProgram("node", &did)}})
	s.finished(s.live.pending.Do(), "first")
	if s.live.ask != nil {
		t.Error("it asks about another program")
	}
	s.showList(LiveList{Empty: "Nobody waits.", Notes: "Start your app."})
	wantText(t, s, "Nobody waits.", "Start your app.")
}

func TestLiveEverySize(t *testing.T) {
	var did []string
	for columns := 30; columns <= 140; columns += 5 {
		for rows := 6; rows <= 40; rows += 3 {
			s := liveScreen(columns, rows, &did)
			for _, key := range []Key{KeyNone, KeyStop, KeyPageDown, KeyNextPlace, KeyRight, KeyStop, KeyBack, KeyBack, KeySearch, KeyBack, KeyEnd} {
				if s.Press(key) == Quit {
					t.Fatalf("%dx%d: it ended", columns, rows)
				}
				if columns >= minColumns {
					text(t, s)
				}
			}
		}
	}
	// A small window shows the question in place of the list, and goes back to it.
	s := liveScreen(50, 18, &did)
	press(s, KeyStop)
	wantText(t, s, "stop it node?", "y stop it")
	mustNotHave(t, s, "redis")
	press(s, KeyNextPlace)
	wantText(t, s, "redis")
}

func TestLiveRun(t *testing.T) {
	m, looks := newMemory(), atomic.Int32{}
	copied := make(chan string, 1)
	m.terminal.help = helper{copy: func(text string) error { copied <- text; return nil }}
	var did []string
	done := make(chan error)
	go func() {
		done <- m.showLive(Live{Every: 20 * time.Millisecond, Read: func(all bool) LiveList {
			return LiveList{Head: fmt.Sprintf("look %d, %v", looks.Add(1), all), Items: []LiveItem{liveProgram("node", &did)}}
		}, More: "UDP too"}, nil, true)
	}()
	m.waitFor(t, "All about node")
	n := looks.Load()
	for range 300 {
		if looks.Load() > n+1 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if looks.Load() <= n+1 {
		t.Error("it doesn't look again")
	}
	io.WriteString(m.keys, "p")
	m.waitFor(t, "pause it node?")
	io.WriteString(m.keys, "y")
	m.waitFor(t, "node is paused.")
	io.WriteString(m.keys, "c")
	m.waitFor(t, "Copied the address.")
	if got := <-copied; got != "node" {
		t.Errorf("copied %q", got)
	}
	io.WriteString(m.keys, "a")
	m.waitFor(t, "true")
	io.WriteString(m.keys, "q")
	if err := <-done; err != nil {
		t.Error(err)
	}
	m.checkRestored(t)
	if !slices.Equal(did, []string{"pause node"}) {
		t.Errorf("got %q", did)
	}
}

// A crash in the background must give the terminal back too.
func TestLivePanic(t *testing.T) {
	m := newMemory()
	defer func() {
		if text, _ := recover().(string); !strings.Contains(text, "broken list") {
			t.Errorf("got %q", text)
		}
		m.checkRestored(t)
	}()
	m.showLive(Live{Every: time.Second, Read: func(bool) LiveList { panic("broken list") }}, nil, true)
}
