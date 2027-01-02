package cli

import (
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/ultradevx/oopsdex/internal/dashboard"
	"github.com/ultradevx/oopsdex/internal/guard"
)

// What somebody can do with a program in the list of the command ports. Each one that changes something says first what
// happens and how to undo it. The list asks with a key, and the options --stop, --pause and --resume with a question.

// portsEvery is how often the list looks again.
const portsEvery = 2 * time.Second

// backAfter is for tests.
var backAfter = guard.BackAfter

func (t *portsTask) live() dashboard.Live {
	l := dashboard.Live{Every: portsEvery, Read: t.lookOnce}
	if t.c.UDP != nil {
		l.More, l.Less = "UDP too", "without UDP"
	}
	return l
}

// lookOnce is one look at the computer, for the list.
func (t *portsTask) lookOnce(udp bool) dashboard.LiveList {
	list, unread := t.all(udp)
	out := dashboard.LiveList{Head: plural(programsIn(list), "program") + " at a port", Empty: headOf(list, unread) + "."}
	for _, w := range list {
		out.Items = append(out.Items, dashboard.LiveItem{
			ID:    fmt.Sprint(w.label(), "\x00", w.key(), "\x00", w.running.Started),
			Title: w.label() + "  " + w.short(), Facts: w.facts(), Dot: w.dot(),
			Print: func(out io.Writer) { w.print(out, true) }, Acts: t.acts(w),
		})
	}
	switch {
	case len(unread) > 0:
		out.Notes = "Oopsdex couldn't look at everything, so there can be more."
	case len(list) == 0:
		out.Notes = "Start your app, and it comes here by itself."
	default:
		out.Notes = "Most of this is normal. Oopsdex can't see whether your firewall lets others in."
	}
	return out
}

// acts are only the ones that work for this program.
func (t *portsTask) acts(w waiter) []dashboard.LiveAct {
	var out []dashboard.LiveAct
	if w.who == guard.StopsUser {
		out = append(out, t.stop(w, false))
		switch {
		case w.now.Paused && guard.PauseWorks():
			out = append(out, t.resume(w))
		case w.running.MayPause():
			out = append(out, t.pause(w))
		}
	}
	if w.udp {
		return out
	}
	if !w.now.Paused && !w.known { // a browser can't talk to a database
		out = append(out, t.open(w))
	}
	return append(out, dashboard.LiveAct{Key: 'c', Does: "copy address", Do: func() dashboard.LiveResult {
		return dashboard.LiveResult{Says: "address", Copy: guard.AddressToCopy(w.list)}
	}})
}

// act is what an option asks for. Without one, says tells why.
func (t *portsTask) act(w waiter) (act *dashboard.LiveAct, says string, code int) {
	var a dashboard.LiveAct
	switch {
	case t.what == "--stop":
		a = t.stop(w, false)
	case !guard.PauseWorks():
		return nil, guard.PauseProblem(w.short(), guard.ErrNoPause), exitNo
	case t.what == "--resume" && !w.now.Paused:
		return nil, w.short() + " isn't paused, so nothing changed.", exitOK
	case t.what == "--resume":
		a = t.resume(w)
	case w.now.Paused:
		return nil, w.short() + " is paused already, so nothing changed.", exitOK
	case !w.running.MayPause():
		return nil, guard.PauseProblem(w.short(), guard.ErrHoldsUs), exitNo
	default:
		a = t.pause(w)
	}
	return &a, "", exitOK
}

// whatFacts are about the program that a question is about, so that nobody answers for the wrong one.
func (w waiter) whatFacts(out io.Writer, ports string) {
	facts := []dashboard.Fact{{Name: "Program", Text: printable(w.program)}, {Name: "PID", Text: fmt.Sprint(w.pid)}}
	if w.folder != "" {
		facts = append(facts, dashboard.Fact{Name: "Folder", Text: homeShort(w.folder)})
	}
	dashboard.Facts(out, append(facts, dashboard.Fact{Name: ports, Text: w.allPorts()}))
}

func (w waiter) allPorts() string {
	return portNames(append([]guard.HeldPort{{Number: int(w.number), UDP: w.udp}}, w.also...))
}

func (t *portsTask) stop(w waiter, force bool) dashboard.LiveAct {
	name := w.short()
	ask := func(out io.Writer) {
		title, text, undo := "Stop "+name+"?", "The program ends, and not only this port. What you didn't save in it is lost, and everybody who uses it right now loses the connection.", "To have it back, start it again like you did before."
		if force {
			title = "Stop " + name + " by force?"
			text = "It got the question to end, and is still running. By force, it can't save anything any more, and a file that it writes right now can be damaged."
		}
		if w.known && !w.udp && w.service.IsData() {
			text += " This is the usual port of " + w.service.Name + ". For a database, its own command to stop it is better, because it saves everything first."
		}
		if w.running.HoldsUs() {
			text += " Oopsdex runs in this program, so Oopsdex ends with it."
		}
		dashboard.Title(out, dashboard.Careful, title)
		fmt.Fprintln(out)
		w.whatFacts(out, "Closes")
		fmt.Fprintln(out)
		dashboard.Part(out, "Then", text)
		dashboard.Part(out, "Undo", undo)
	}
	a := dashboard.LiveAct{Key: 's', Does: "stop", Ask: ask, Yes: "stop it", Busy: "Stopping " + name + "…", Do: func() dashboard.LiveResult { return t.stopNow(w, force) }}
	if force {
		a.Yes = "stop it by force"
	}
	return a
}

func (t *portsTask) stopNow(w waiter, force bool) dashboard.LiveResult {
	name := w.short()
	waiting := func() []guard.Listener {
		list, _ := t.c.Listeners()
		if t.c.UDP != nil {
			udp, _ := t.c.UDP()
			list = append(list[:len(list):len(list)], udp...)
		}
		return list
	}
	ending := guard.BeforeStop(w.running, waiting())
	err := t.c.Stop(w.running, force)
	switch {
	case errors.Is(err, guard.ErrStuck) && force:
		return dashboard.LiveResult{Failed: true, Says: name + " is still running, also by force. It waits for the system, like for a disk. If it doesn't end soon, restart your computer."}
	case errors.Is(err, guard.ErrStuck):
		next := t.stop(w, true)
		return dashboard.LiveResult{Failed: true, Says: name + " is still running. Maybe it is still saving something.", Next: &next}
	case err != nil:
		says := guard.StopProblem(name, err)
		if says == "" {
			says = "Your computer didn't let Oopsdex stop " + name + ": " + printableError(err)
		}
		return dashboard.LiveResult{Failed: true, Says: says}
	}
	time.Sleep(backAfter)
	says, done := ending.Says(name, waiting())
	return dashboard.LiveResult{Failed: !done, Says: says}
}

// resumeCommand works also after Oopsdex ended.
func (w waiter) resumeCommand() string { return fmt.Sprintf("oopsdex ports --resume %d", w.number) }

func (t *portsTask) pause(w waiter) dashboard.LiveAct {
	name := w.short()
	return dashboard.LiveAct{
		Key: 'p', Does: "pause", Yes: "pause it",
		Ask: func(out io.Writer) {
			dashboard.Title(out, dashboard.Careful, "Pause "+name+"?")
			fmt.Fprintln(out)
			w.whatFacts(out, "Keeps")
			fmt.Fprintln(out)
			dashboard.Part(out, "Then", "The program freezes, and it keeps its port and everything in its memory. Whoever asks it for something waits until it goes on. It stays paused, also after Oopsdex ends. If you started it in a terminal, that terminal says that it stopped.")
			dashboard.Copy(out, "Undo", "Let it go on at any time. In the list, press p again. Without the list:", w.resumeCommand())
		},
		Do: func() dashboard.LiveResult {
			return w.changed(t.c.Pause(w.running), name+" is paused. To let it go on: "+w.resumeCommand())
		},
	}
}

func (t *portsTask) resume(w waiter) dashboard.LiveAct {
	name := w.short()
	return dashboard.LiveAct{
		Key: 'p', Does: "go on", Yes: "let it go on",
		Ask: func(out io.Writer) {
			dashboard.Title(out, dashboard.Calm, "Let "+name+" go on?")
			fmt.Fprintln(out)
			w.whatFacts(out, "Keeps")
			fmt.Fprintln(out)
			dashboard.Part(out, "Then", "It runs again from exactly where it was, and answers everybody who waited. If you started it in a terminal, type fg there, so that Ctrl+C works for it again.")
			dashboard.Copy(out, "Undo", "Pause it again:", fmt.Sprintf("oopsdex ports --pause %d", w.number))
		},
		Do: func() dashboard.LiveResult { return w.changed(t.c.Resume(w.running), name+" goes on.") },
	}
}

func (w waiter) changed(err error, says string) dashboard.LiveResult {
	if err == nil {
		return dashboard.LiveResult{Says: says}
	}
	if says = guard.PauseProblem(w.short(), err); says == "" {
		says = "Your computer didn't let Oopsdex change " + w.short() + ": " + printableError(err)
	}
	return dashboard.LiveResult{Failed: true, Says: says}
}

func (t *portsTask) open(w waiter) dashboard.LiveAct {
	address := guard.WebAddress(w.list)
	a := dashboard.LiveAct{Key: 'o', Does: "open in browser", Yes: "open it", Do: func() dashboard.LiveResult {
		browse := t.browse
		if browse == nil {
			browse = openInBrowser
		}
		if err := browse(address); err != nil {
			return dashboard.LiveResult{Failed: true, Says: "No browser could be opened. Open this address: " + address}
		}
		return dashboard.LiveResult{Says: "Opened " + address + " in your browser."}
	}}
	if !w.web {
		a.Ask = func(out io.Writer) {
			dashboard.Title(out, dashboard.Calm, "Open "+address+" in your browser?")
			fmt.Fprintln(out)
			dashboard.Part(out, "Then", "This doesn't look like a web app. Your browser sends it a request, and maybe shows only an error. Mostly nothing else happens, but Oopsdex doesn't know this program.")
			dashboard.Part(out, "Undo", "Close the page in your browser.")
		}
	}
	return a
}
