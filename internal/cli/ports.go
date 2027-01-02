package cli

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/term"

	"github.com/ultradevx/oopsdex/internal/dashboard"
	"github.com/ultradevx/oopsdex/internal/guard"
)

// The command ports: which programs wait for a connection, and a way to stop one, to pause it, to open it and to copy its
// address. guard --ports only looks, and stays as it is for other programs.

// portsTask is one call of the command.
type portsTask struct {
	c              *Computer
	number, pid    int    // 0 for all
	what           string // "--stop", "--pause", "--resume" or ""
	yes, force     bool
	asJSON, look   bool
	person         person
	browse         func(string) error
	stdin          io.Reader
	stdout, stderr io.Writer

	folders folderCache
}

func runPorts(args []string, a App, stdin io.Reader, stdout, stderr io.Writer) (int, error) {
	t := portsTask{c: a.Computer, person: terminalPerson(a), browse: a.Browse, stdin: stdin, stdout: stdout, stderr: stderr}
	args = takeFlags(args, map[string]*bool{"--json": &t.asJSON, "--look": &t.look, "--yes": &t.yes, "--force": &t.force})
	for i := 0; i < len(args); i++ {
		name, value, has := strings.Cut(args[i], "=")
		switch {
		case name == "--stop" || name == "--pause" || name == "--resume" || name == "--pid":
			if !has {
				if i+1 == len(args) {
					return 0, fmt.Errorf("%s needs a number, like: oopsdex ports %s 3000", name, name)
				}
				i++
				value = args[i]
			}
			if name == "--pid" {
				pid, err := strconv.Atoi(value)
				if err != nil || pid <= 0 {
					return 0, fmt.Errorf("%q isn't the number of a program. The list shows it as PID", printable(value))
				}
				t.pid = pid
				continue
			}
			if t.what != "" {
				return 0, errors.New("use only one of --stop, --pause and --resume")
			}
			t.what = name
			if err := t.takePort(value); err != nil {
				return 0, err
			}
		case strings.HasPrefix(args[i], "-"):
			return 0, fmt.Errorf("unknown option %s", printable(args[i]))
		default:
			if err := t.takePort(args[i]); err != nil {
				return 0, err
			}
		}
	}
	switch {
	case t.what == "" && (t.yes || t.force || t.pid != 0):
		return 0, errors.New("--yes, --force and --pid only work with --stop, --pause or --resume, like: oopsdex ports --stop 3000 --yes")
	case t.force && t.what != "--stop":
		return 0, errors.New("--force only works with --stop")
	case t.look && (t.asJSON || t.number != 0):
		return 0, errors.New("--look is the list for a person, so it works alone, without a port and without --json")
	case t.what != "" && t.asJSON:
		return 0, errors.New("--json only shows the ports. Leave it out to change something")
	case t.look && !dashboard.IsTerminal(stdin, stdoutOf(a)):
		return 0, errNoLook
	}
	if t.c == nil {
		c, err := thisComputer()
		if err != nil {
			return 0, err
		}
		t.c = c
	}
	switch {
	case t.what != "":
		return t.change()
	case t.number != 0:
		return t.one()
	case t.asJSON:
		return exitOK, t.printJSON(t.all(false))
	case t.look || t.person.offers() == question:
		return exitOK, dashboard.ShowLive(stdin, stdoutOf(a), t.live())
	}
	t.printAll()
	return exitOK, nil
}

// stdoutOf is the terminal itself, without the layer that colors text.
func stdoutOf(a App) io.Writer { return a.Stdout }

func (t *portsTask) takePort(text string) error {
	n, err := strconv.Atoi(strings.TrimPrefix(text, ":"))
	switch {
	case err != nil || n < 1 || n > 65535:
		return fmt.Errorf("%q isn't a port. A port is a number from 1 to 65535, like: oopsdex ports 3000", printable(text))
	case t.number != 0:
		return errors.New("give one port at a time")
	}
	t.number = n
	return nil
}

// ---- What it knows about a port ----

// waiter is a program that waits at one port, with everything that helps to decide about it.
type waiter struct {
	port
	udp     bool
	who     guard.Stops
	running guard.Running // only for guard.StopsUser
	folder  string
	now     guard.Activity
	web     bool
	also    []guard.HeldPort // the other ports that close with it
	list    []guard.Listener // one for each address
}

// folderCache remembers the folder of each program, because macOS needs a moment to say it.
type folderCache struct {
	sync.Mutex
	known map[string]string
}

func (c *folderCache) of(list []waiter, ask func([]int) map[int]string) map[int]string {
	c.Lock()
	defer c.Unlock()
	key := func(w waiter) string { return fmt.Sprint(w.pid, " ", w.running.Started, " ", w.program) }
	now, missing := map[string]string{}, []int{}
	for _, w := range list {
		if w.pid <= 0 {
			continue
		}
		if folder, ok := c.known[key(w)]; ok {
			now[key(w)] = folder
		} else if !slices.Contains(missing, w.pid) {
			missing = append(missing, w.pid)
		}
	}
	var found map[int]string
	if len(missing) > 0 && ask != nil {
		found = ask(missing)
	}
	out := map[int]string{}
	for _, w := range list {
		if slices.Contains(missing, w.pid) {
			now[key(w)] = found[w.pid]
		}
		if folder := now[key(w)]; w.pid > 0 && folder != "" && filepath.Dir(folder) != folder { // a server of the system runs in /
			out[w.pid] = folder
		}
	}
	c.known = now
	return out
}

// all looks at the computer. The ones of this person come first, and then by number.
func (t *portsTask) all(udp bool) (out []waiter, unread []string) {
	if t.c.Listeners == nil {
		return nil, nil
	}
	list, unread := t.c.Listeners()
	if udp && t.c.UDP != nil {
		more, closed := t.c.UDP()
		list, unread = slices.Concat(list, more), slices.Concat(unread, closed)
	}
	return t.describe(list), unread
}

func (t *portsTask) describe(list []guard.Listener) []waiter {
	var out []waiter
	add := func(list []guard.Listener, udp bool) {
		for _, p := range portsOf(list) {
			w := waiter{port: p, udp: udp}
			for _, l := range list {
				if l.Name == p.name && l.Program == p.program && l.PID == p.pid && l.At.Port() == p.number {
					w.list = append(w.list, l)
				}
			}
			if t.c.WhoStops != nil {
				w.who, w.running = t.c.WhoStops(w.list[0])
			}
			_, w.web = w.list[0].WebApp()
			if t.c.Activity != nil && p.pid > 0 {
				w.now, _ = t.c.Activity(p.pid)
			}
			out = append(out, w)
		}
	}
	isUDP := func(l guard.Listener) bool { return l.UDP }
	add(slices.DeleteFunc(slices.Clone(list), isUDP), false)
	add(slices.DeleteFunc(slices.Clone(list), func(l guard.Listener) bool { return !isUDP(l) }), true)
	folders := t.folders.of(out, t.c.WorkFolders)
	for i := range out {
		w := &out[i]
		w.folder = folders[w.pid]
		if w.who != guard.StopsUser {
			continue
		}
		for _, h := range guard.BeforeStop(w.running, list).Ports() {
			if h != (guard.HeldPort{Number: int(w.number), UDP: w.udp}) {
				w.also = append(w.also, h)
			}
		}
	}
	mine := func(w waiter) int {
		if w.who == guard.StopsUser {
			return 0
		}
		return 1
	}
	slices.SortStableFunc(out, func(a, b waiter) int {
		return cmp.Or(cmp.Compare(mine(a), mine(b)), cmp.Compare(a.number, b.number), cmp.Compare(a.pid, b.pid))
	})
	return out
}

// label is the number, and UDP after it for one with UDP.
func (w waiter) label() string {
	if w.udp {
		return fmt.Sprintf("%d UDP", w.number)
	}
	return strconv.Itoa(int(w.number))
}

// project is the name of the folder where it runs: mostly the one of the project.
func (w waiter) project() string {
	if w.folder == "" || w.who != guard.StopsUser {
		return ""
	}
	if home, err := os.UserHomeDir(); err == nil && home == w.folder {
		return ""
	}
	return printable(filepath.Base(w.folder))
}

func (w waiter) reach() string {
	if w.open {
		return "this computer, and others in your network if your firewall allows it. It waits at " + w.at()
	}
	return "only programs on this computer"
}

func howShort(d time.Duration) string {
	switch {
	case d < time.Minute:
		return "new"
	case d < time.Hour:
		return fmt.Sprintf("%d min", int(d.Minutes()))
	case d < 48*time.Hour:
		return fmt.Sprintf("%d h", int(d.Hours()))
	}
	return plural(int(d.Hours()/24), "day")
}

func homeShort(folder string) string {
	home, err := os.UserHomeDir()
	if err != nil || runtime.GOOS == "windows" {
		return printable(folder)
	}
	if rest, ok := strings.CutPrefix(folder, home+"/"); ok {
		return printable("~/" + rest)
	}
	return printable(folder)
}

// dot is never green: that could look like Oopsdex says that a program is fine.
func (w waiter) dot() dashboard.Dot {
	if w.question() && !w.udp || w.now.Paused {
		return dashboard.Careful
	}
	return dashboard.Calm
}

func (w waiter) facts() []string {
	var out []string
	if w.now.Paused {
		out = append(out, "paused")
	}
	if p := w.project(); p != "" {
		out = append(out, p)
	}
	if w.open {
		out = append(out, "your network too")
	}
	if w.known && !w.udp {
		out = append(out, "normally "+w.service.Name)
	}
	if !w.now.Since.IsZero() && w.who == guard.StopsUser {
		out = append(out, howShort(time.Since(w.now.Since)))
	}
	if len(out) == 0 {
		out = append(out, "only this computer")
	}
	return out
}

// print writes all about it. With keys, somebody sees it in the list, and can press them.
func (w waiter) print(out io.Writer, keys bool) {
	dashboard.Title(out, w.dot(), fmt.Sprintf("Port %s: %s", w.label(), w.short()))
	if w.now.Paused {
		dashboard.Note(out, "It is paused. It keeps its port, but answers nobody until it goes on.")
	}
	var facts []dashboard.Fact
	fact := func(name, text string) {
		if text != "" {
			facts = append(facts, dashboard.Fact{Name: name, Text: text})
		}
	}
	fact("Program", printable(w.program))
	if w.pid > 0 {
		fact("PID", strconv.Itoa(w.pid))
	}
	if w.folder != "" {
		fact("Folder", homeShort(w.folder))
	}
	fact("Runs", w.now.Runs(time.Now()))
	if w.web {
		fact("Address", guard.WebAddress(w.list))
	}
	if w.known && !w.udp {
		fact("Normally", w.service.Name)
	}
	fact("Reached by", w.reach())
	if len(w.also) > 0 {
		fact("Also has", portNames(w.also))
	}
	dashboard.Facts(out, facts)
	if w.question() && !w.udp {
		fmt.Fprintln(out)
		dashboard.Part(out, "Risk", fmt.Sprintf("This is the usual port of %s. %s So normally, only your own computer should reach it.", w.service.Name, w.service.Risk))
		fmt.Fprintln(out)
		dashboard.Part(out, "Do", fmt.Sprintf("If you use it only on this computer, let it wait at the address 127.0.0.1. You find this in its settings. With Docker, write the address in front of the port, like 127.0.0.1:%d:%d. Then start it again.", w.number, w.number))
	}
	if why, command := w.untouched(); why != "" {
		fmt.Fprintln(out)
		if command == "" {
			dashboard.Part(out, "Stop", why)
		} else {
			dashboard.Copy(out, "Stop", why, command)
		}
		return
	}
	if guard.PauseWorks() && w.running.HoldsUs() {
		fmt.Fprintln(out)
		dashboard.Part(out, "Pause", "Oopsdex runs in this program, so it can't pause it. Nobody could wake it again from here.")
	}
	if keys && (w.now.Paused || !w.question()) {
		fmt.Fprintln(out)
		if w.now.Paused {
			dashboard.Note(out, "Press `p`, and it goes on.")
		} else {
			dashboard.Note(out, "You don't need to do anything. Stop it only if you need this port for something else, or don't want the program to run.")
		}
	}
}

// untouched says why Oopsdex doesn't stop it, and what helps. why is "" if it can.
func (w waiter) untouched() (why, command string) {
	switch w.who {
	case guard.StopsUser:
		return "", ""
	case guard.StopsDocker:
		udp := ""
		if w.udp {
			udp = "/udp"
		}
		return "Docker holds this port for a container. To free it, stop the container. This does it:", fmt.Sprintf("docker stop $(docker ps -q --filter publish=%d%s)", w.number, udp)
	case guard.StopsWSL:
		return "Windows holds this port for a program in WSL. Stop the program there.", ""
	}
	if w.name == "" {
		if isAdministrator() {
			return "It belongs to the system or to a container. Oopsdex can't see which program it is, so it can't stop it.", ""
		}
		return "It belongs to another user or to the system, so Oopsdex can't stop it. Only an administrator can see which program it is:", fmt.Sprintf("sudo oopsdex ports %d", w.number)
	}
	if isAdministrator() {
		return "Oopsdex runs as the administrator, and then every program would be yours. So it stops none. Start it as a normal user.", ""
	}
	return "It belongs to the system, to another user or to Oopsdex itself, so Oopsdex leaves it alone. To stop something of the system can stop more than this port.", ""
}

func portNames(list []guard.HeldPort) string {
	var names []string
	for _, h := range list {
		names = append(names, h.String())
	}
	return listOf(names)
}

// ---- Without the list ----

func (t *portsTask) printJSON(list []waiter, unread []string) error {
	type row struct {
		jsonPort
		UDP     bool   `json:"udp,omitempty"`
		Folder  string `json:"folder,omitempty"` // where it runs
		Since   string `json:"since,omitempty"`  // RFC 3339
		Paused  bool   `json:"paused"`
		Stops   string `json:"stops"`         // "user" if --stop works, "docker" or "wsl" if another program holds the port, or ""
		Address string `json:"url,omitempty"` // only if it is probably a web app
		at      string
	}
	rows := []row{}
	for _, w := range list {
		addresses := slices.Clone(w.addresses)
		if w.everywhere {
			addresses = append([]string{w.list[0].At.Addr().String()}, addresses...)
		}
		for _, a := range addresses {
			r := row{jsonPort: jsonPort{Name: w.name, Program: w.program, PID: w.pid, Address: a, Port: int(w.number), OnlyHere: !w.open},
				UDP: w.udp, Folder: w.folder, Paused: w.now.Paused, Stops: map[guard.Stops]string{guard.StopsUser: "user", guard.StopsDocker: "docker", guard.StopsWSL: "wsl"}[w.who]}
			if w.known && !w.udp {
				r.Service = w.service.Name
				if w.open {
					r.Risk = w.service.Risk
				}
			}
			if !w.now.Since.IsZero() {
				r.Since = w.now.Since.Format(time.RFC3339)
			}
			if w.web {
				r.Address = guard.WebAddress(w.list)
			}
			rows = append(rows, r)
		}
	}
	return writeJSON(t.stdout, struct {
		Ports  []row    `json:"ports"`
		Unread []string `json:"unread"`
	}{rows, append([]string{}, unread...)})
}

// one shows the programs at one port.
func (t *portsTask) one() (int, error) {
	list, unread := t.all(true)
	list = slices.DeleteFunc(list, func(w waiter) bool { return int(w.number) != t.number })
	code := exitOK
	if len(list) == 0 {
		code = exitNothing
	}
	if t.asJSON {
		return code, t.printJSON(list, unread)
	}
	if len(list) == 0 {
		t.sayFree(unread)
		return code, nil
	}
	for i, w := range list {
		if i > 0 {
			fmt.Fprintln(t.stdout)
		}
		w.print(t.stdout, false)
	}
	t.printNext(list)
	return code, nil
}

func (t *portsTask) sayFree(unread []string) {
	dashboard.Title(t.stdout, dashboard.Good, fmt.Sprintf("Port %d is free. No program waits there.", t.number))
	if len(unread) > 0 {
		dashboard.Note(t.stdout, "Oopsdex couldn't look at everything, so another user can still have it.")
	}
}

func (t *portsTask) printNext(list []waiter) {
	n := slices.IndexFunc(list, func(w waiter) bool { return w.who == guard.StopsUser && !w.udp })
	if n < 0 {
		return
	}
	w := list[n]
	steps := []dashboard.Step{{Does: "Stop it", Command: fmt.Sprintf("oopsdex ports --stop %d", w.number)}}
	if w.running.MayPause() {
		if w.now.Paused {
			steps = append(steps, dashboard.Step{Does: "Let it go on", Command: fmt.Sprintf("oopsdex ports --resume %d", w.number)})
		} else {
			steps = append(steps, dashboard.Step{Does: "Freeze it for a while", Command: fmt.Sprintf("oopsdex ports --pause %d", w.number)})
		}
	}
	fmt.Fprintln(t.stdout)
	dashboard.Next(t.stdout, steps...)
}

// printAll is for a pipe, a script, and a terminal where nobody knows whether a person typed the command.
func (t *portsTask) printAll() {
	list, unread := t.all(false)
	dashboard.Title(t.stdout, dashboard.Calm, headOf(list, unread))
	for _, w := range list {
		fmt.Fprintln(t.stdout)
		dashboard.Title(t.stdout, w.dot(), w.label()+"  "+w.short())
		dashboard.Note(t.stdout, strings.Join(w.facts(), " · "))
	}
	printUnread(t.stdout, unread)
	if len(list) == 0 {
		return
	}
	fmt.Fprintln(t.stdout)
	steps := []dashboard.Step{{Does: "All about one, and how to stop it", Command: fmt.Sprintf("oopsdex ports %d", list[0].number)}}
	if t.person.offers() != nothing {
		steps = append(steps, dashboard.Step{Does: "Go through them with the arrow keys", Command: "oopsdex ports --look"})
	}
	dashboard.Next(t.stdout, steps...)
}

func programsIn(list []waiter) int {
	programs := map[string]bool{}
	for _, w := range list {
		programs[w.key()] = true
	}
	return len(programs)
}

func headOf(list []waiter, unread []string) string {
	switch n := programsIn(list); {
	case n == 0 && len(unread) > 0:
		return "Oopsdex sees no program that waits for a connection"
	case n == 0:
		return "No program waits for a connection right now"
	case n == 1:
		return "1 program waits for a connection"
	default:
		return fmt.Sprintf("%d programs wait for a connection", n)
	}
}

// ---- Changing something without the list ----

func (t *portsTask) canAsk() bool {
	f, ok := t.stdin.(*os.File)
	return ok && term.IsTerminal(int(f.Fd()))
}

func (t *portsTask) change() (int, error) {
	list, unread := t.all(true)
	list = slices.DeleteFunc(list, func(w waiter) bool { return int(w.number) != t.number || t.pid != 0 && w.pid != t.pid })
	if len(list) == 0 {
		if t.pid != 0 {
			dashboard.Title(t.stdout, dashboard.Calm, fmt.Sprintf("No program with the PID %d waits at port %d. Nothing changed.", t.pid, t.number))
			return exitNothing, nil
		}
		t.sayFree(unread)
		return exitNothing, nil
	}
	if !t.yes && !t.canAsk() {
		return 0, errors.New("this changes a program that runs, so Oopsdex asks first. Here, it can't ask, so nothing changed. If you are sure, add --yes")
	}
	w, ok := t.choose(list)
	if !ok {
		return exitNo, nil
	}
	if why, command := w.untouched(); why != "" {
		dashboard.Title(t.stdout, dashboard.Careful, "Oopsdex left port "+w.label()+" alone")
		if command != "" {
			dashboard.Copy(t.stdout, "Why", why, command)
		} else {
			dashboard.Part(t.stdout, "Why", why)
		}
		return exitNo, nil
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	act, says, code := t.act(w)
	if act == nil {
		dot := dashboard.Careful
		if code == exitOK {
			dot = dashboard.Good
		}
		dashboard.Title(t.stdout, dot, says)
		return code, nil
	}
	for act != nil {
		if !t.yes {
			out, done := dashboard.Colors(t.stderr)
			act.Ask(out)
			fmt.Fprintln(out)
			done()
			if !askYes(ctx, t.stdin, t.stderr, strings.ToUpper(act.Yes[:1])+act.Yes[1:]+"?") {
				fmt.Fprintln(t.stderr, "Nothing changed.")
				return exitNo, nil
			}
		}
		if act.Busy != "" {
			sayFirst(t.stderr, act.Busy)
		}
		r := act.Do()
		switch {
		case r.Next != nil && t.force, r.Next != nil && !t.yes:
			if !t.yes {
				fmt.Fprintln(t.stderr)
			}
			act = r.Next
			continue
		case r.Next != nil:
			dashboard.Title(t.stdout, dashboard.Careful, r.Says)
			fmt.Fprintln(t.stdout)
			dashboard.Next(t.stdout, dashboard.Step{Does: "Stop it by force", Command: fmt.Sprintf("oopsdex ports --stop %d --pid %d --force", w.number, w.pid)})
			return exitNo, nil
		}
		dot, code := dashboard.Good, exitOK
		if r.Failed {
			dot, code = dashboard.Careful, exitNo
		}
		dashboard.Title(t.stdout, dot, r.Says)
		return code, nil
	}
	return exitOK, nil
}

// choose asks which program somebody means, if more than one waits at the port.
func (t *portsTask) choose(list []waiter) (w waiter, ok bool) {
	if len(list) == 1 {
		return list[0], true
	}
	dashboard.Title(t.stdout, dashboard.Careful, fmt.Sprintf("%d programs wait at port %d", len(list), t.number))
	for i, w := range list {
		dashboard.Note(t.stdout, fmt.Sprintf("%d. %s, PID %d, at %s: %s", i+1, w.short(), w.pid, w.at(), strings.Join(w.facts(), ", ")))
	}
	if t.yes {
		fmt.Fprintln(t.stdout)
		dashboard.Next(t.stdout, dashboard.Step{Does: "Say which one", Command: fmt.Sprintf("oopsdex ports %s %d --pid %d --yes", t.what, t.number, list[0].pid)})
		return w, false
	}
	fmt.Fprintf(t.stderr, "Which one? Write its number from 1 to %d, or press Enter to change nothing: ", len(list))
	n, err := strconv.Atoi(readAnswer(t.stdin))
	if err != nil || n < 1 || n > len(list) {
		fmt.Fprintln(t.stderr, "Nothing changed.")
		return w, false
	}
	return list[n-1], true
}

// readAnswer reads one line, and nothing behind it: the next question reads the next one.
func readAnswer(r io.Reader) string {
	var line []byte
	b := make([]byte, 1)
	for len(line) < 100 {
		if n, err := r.Read(b); n == 0 || err != nil || b[0] == '\n' {
			break
		}
		line = append(line, b[0])
	}
	return strings.TrimSpace(string(line))
}
