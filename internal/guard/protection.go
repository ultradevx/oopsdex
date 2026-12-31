package guard

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
	"unicode"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

// State is what a check found out about one protection of this computer.
type State string

const (
	StateOn      State = "on"      // it is there and works
	StateOff     State = "off"     // it is certainly off
	StateOld     State = "old"     // it is there, but too old or not finished
	StateUnknown State = "unknown" // nobody could see it. This is never the same as off
)

// Check is one protection of this computer. Its texts are ready to show.
type Check struct {
	ID     string // one of handbook.GuideThings, like "firewall"
	Name   string // as the system calls it, like "Microsoft Defender" or "FileVault"
	State  State
	Text   string          // a few words to go behind the name, like "on, its list is from today"
	Reason string          // one or two sentences: why it isn't known, or what somebody should know. Can be ""
	Guide  *handbook.Guide // how to turn it on, in the words of this system. nil if there is none
}

// NeedsYou says whether somebody should do something about it. What nobody could see doesn't count.
func (c Check) NeedsYou() bool { return c.State == StateOff || c.State == StateOld }

// checkLimit is how long one check may take. They all run at the same time.
const checkLimit = 1500 * time.Millisecond

// Protection looks at what this computer does to protect itself. It only reads, sends nothing, and needs no
// administrator. It takes less than two seconds. The order is always the same.
func Protection(ctx context.Context, guides []handbook.Guide) []Check {
	looks, systems := protectionLooks()
	return protection(ctx, looks, systems, guides, checkLimit)
}

// look is one check of a system.
type look struct {
	id, name string
	ask      func(ctx context.Context) answer
}

type answer struct {
	name   string // if it is better than the name of the look, like the name of the antivirus program
	state  State
	text   string
	reason string
}

func on(text, reason string) answer  { return answer{state: StateOn, text: text, reason: reason} }
func off(text, reason string) answer { return answer{state: StateOff, text: text, reason: reason} }
func old(text, reason string) answer { return answer{state: StateOld, text: text, reason: reason} }
func unknown(reason string) answer {
	return answer{state: StateUnknown, text: "Oopsdex can't see it", reason: reason}
}

func (a answer) of(name string) answer { a.name = name; return a }

// protection asks everything at once. systems are the folders in handbook/guides/, the best one first.
func protection(ctx context.Context, looks []look, systems []string, guides []handbook.Guide, limit time.Duration) []Check {
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	answers := make([]chan answer, len(looks))
	for i, l := range looks {
		answers[i] = make(chan answer, 1) // an answer that comes too late must not wait for a reader
		go func() { answers[i] <- l.ask(ctx) }()
	}
	checks := make([]Check, len(looks))
	for i, l := range looks {
		var a answer
		select {
		case a = <-answers[i]:
		case <-ctx.Done():
			select {
			case a = <-answers[i]: // it was there at the same moment
			default:
				a = unknown("")
			}
		}
		if ctx.Err() != nil && a.state == StateUnknown {
			a.reason = "The system didn't answer in time."
		}
		checks[i] = Check{ID: l.id, Name: l.name, State: a.state, Text: a.text, Reason: a.reason, Guide: guideFor(guides, systems, l.id)}
		if name := oneName(a.name); name != "" {
			checks[i].Name = name
		}
	}
	return checks
}

func guideFor(guides []handbook.Guide, systems []string, id string) *handbook.Guide {
	for _, system := range systems {
		if g := handbook.FindGuide(guides, "guides/"+system+"/"+id); g != nil {
			return g
		}
	}
	return nil
}

// ProtectionAbout says in one or two sentences what the checks mean together. It never says that a computer
// is safe, because no check can know that.
func ProtectionAbout(checks []Check) string {
	need, unseen := 0, 0
	for _, c := range checks {
		switch {
		case c.NeedsYou():
			need++
		case c.State == StateUnknown:
			unseen++
		}
	}
	switch {
	case len(checks) == 0:
		return "Oopsdex can't look at the protection of this system. It knows Windows, macOS and Linux."
	case need > 0 && unseen > 0:
		return fmt.Sprintf("%s. %s that Oopsdex can't see.", needYou(need), thereAre(unseen))
	case need > 0:
		return needYou(need) + ". The rest is on."
	case unseen == len(checks):
		return "Oopsdex couldn't see anything here. So nobody knows whether it is on."
	case unseen > 0:
		return "Everything that Oopsdex can see is on. " + thereAre(unseen) + " that it can't see."
	}
	return "All of this is on. That makes it harder for malware, but it doesn't prove that there is none."
}

func needYou(count int) string {
	if count == 1 {
		return "1 thing needs you"
	}
	return fmt.Sprintf("%d things need you", count)
}

func thereAre(count int) string {
	if count == 1 {
		return "There is 1 thing"
	}
	return fmt.Sprintf("There are %d things", count)
}

// past forgets a time that is in the future. Then the clock of the computer is wrong, or the file lies.
func past(t, now time.Time) time.Time {
	if t.After(now.Add(48 * time.Hour)) {
		return time.Time{}
	}
	return t
}

// daysOld is how many whole days ago something was.
func daysOld(then, now time.Time) int { return max(0, int(now.Sub(then).Hours()/24)) }

// fromDay says when something is from: "from today" or "12 days old".
func fromDay(then, now time.Time) string {
	switch days := daysOld(then, now); days {
	case 0:
		return "from today"
	case 1:
		return "from yesterday"
	default:
		return fmt.Sprintf("%d days old", days)
	}
}

// daysAgo says when something happened: "today" or "12 days ago".
func daysAgo(then, now time.Time) string {
	switch days := daysOld(then, now); days {
	case 0:
		return "today"
	case 1:
		return "yesterday"
	default:
		return fmt.Sprintf("%d days ago", days)
	}
}

// oneName is a name that another program gave, without anything that could change the output around it.
func oneName(name string) string {
	name = strings.Join(strings.FieldsFunc(name, func(r rune) bool {
		return unicode.IsSpace(r) || !unicode.IsPrint(r) || strings.ContainsRune("`*[]<>", r)
	}), " ")
	if letters := []rune(name); len(letters) > 60 {
		name = string(letters[:60])
	}
	return name
}

// askSystem runs a program of the system, which must be a whole path, and gives everything that it prints in
// English. ok is false if it isn't there or didn't come to its end. Many of them say no with their exit code,
// so that isn't an error.
func askSystem(ctx context.Context, program string, args ...string) (out string, ok bool) {
	cmd := exec.CommandContext(ctx, program, args...)
	cmd.Env = append(os.Environ(), "LC_ALL=C", "LANG=C")
	cmd.WaitDelay = 100 * time.Millisecond
	hideWindow(cmd)
	data, err := cmd.CombinedOutput()
	if ctx.Err() != nil || cmd.ProcessState == nil || err != nil && !cmd.ProcessState.Exited() {
		return "", false
	}
	return string(data), true
}
