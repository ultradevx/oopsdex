package control

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/ultradevx/oopsdex/app/internal/clean"
	"github.com/ultradevx/oopsdex/app/internal/notice"
	"github.com/ultradevx/oopsdex/app/internal/watch"
	"github.com/ultradevx/oopsdex/internal/guard"
)

// ErrNo means that somebody said no when Windows asked. Then nothing happened, and that isn't an error for the page.
var ErrNo = errors.New("somebody said no")

// Asker starts the second process. Windows asks somebody before that.
type Asker struct {
	Change func(request string) (wait func() Code, err error)
	Yes    func(try string) (wait func() Code, err error) // the second question of a try
	No     func(try string)                               // nobody answers it
}

// Options is what a Panel needs. Without a System, this computer has none of it.
type Options struct {
	System System
	Ask    Asker
	Paths  Paths
	File   string // for memory
	Clean  *clean.Cleaner

	Windows func(page string) error // opens a window of Windows, see the constants below
	Notify  func(...notice.Notice)
	Changed func()
	Visible func() bool
	Say     func(*watch.Problem)
}

// The windows of Windows itself.
const (
	OwnPassword = "own password"
	Passwords   = "passwords" // of everybody
	Accounts    = "accounts"
	Unknown     = "unknown programs"
	Variables   = "environment variables"
)

// Panel is what the pages Rules, Users and Firewall show and do.
type Panel struct {
	o     Options
	now   func() time.Time
	pause time.Duration // between two looks at a try

	mu     sync.Mutex
	memory *memory
	busy   string // what Windows asks right now
	said   string // how the last change went
	ids    map[string]int
	seen   map[string]*seen  // programs with a connection since Oopsdex started, by their file in small letters
	places map[string]string // the real place of each file, or "" if it isn't there
	since  time.Time
	moved  map[string]bool // programs with a notification
	mine   []string        // the programs with a rule of Oopsdex, when it looked the last time
	asked  bool            // it looked once
	path   UserPath        // the PATH now
	pathOK bool
}

type seen struct {
	program   string
	last      guard.Connection
	addresses map[netip.Addr]bool
}

const mostSeen = 500 // programs, and addresses of each one

// NewPanel makes a Panel.
func NewPanel(o Options) *Panel {
	p := &Panel{o: o, now: time.Now, pause: 200 * time.Millisecond, ids: map[string]int{}, seen: map[string]*seen{}, places: map[string]string{}, moved: map[string]bool{}, since: time.Now()}
	if p.Has() {
		p.memory = openMemory(o.File)
		p.memory.settle(o.System) // maybe Oopsdex ended in the middle of a change
	}
	return p
}

// Has says whether this computer has these pages.
func (p *Panel) Has() bool { return p.o.System != nil }

func (p *Panel) id(key string) int {
	if p.ids[key] == 0 {
		p.ids[key] = len(p.ids) + 1
	}
	return p.ids[key]
}

func (p *Panel) key(id int, kind string) (string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for key, n := range p.ids {
		if rest, ok := strings.CutPrefix(key, kind+" "); ok && n == id {
			return rest, nil
		}
	}
	return "", &watch.Problem{Says: "This isn't in the list any more."}
}

// ---- What changes ----

// texts say how a change went. The page says it after "Windows didn't change this", if it is a problem.
var texts = map[Code]string{
	NotUnderstood: "Oopsdex made a mistake with this change, so nothing happened. Please report it.",
	NotElevated:   "Windows didn't give Oopsdex the rights for this, so nothing changed.",
	Company:       "Somebody else decides about this computer, so Oopsdex doesn't change it.",
	LastOne:       "Then nobody could change anything on this computer any more, so Oopsdex didn't do it. First, somebody else has to be an administrator.",
	Yourself:      "Oopsdex doesn't take away the rights of the person who sits here. Choose the level “Locked” on the page Rules for that.",
	NotThere:      "It isn't there any more, so nothing changed.",
	Protected:     "Windows, your protection or Oopsdex needs this, so Oopsdex leaves it alone.",
	OnlyOutside:   "You use this computer with Remote Desktop right now. If Oopsdex blocks that, you can't come back. Do it when you sit at the computer.",
	NotTried:      "Nobody typed a password that worked, so everything is like before. Set a password first, and try it again.",
	Failed:        "Windows didn't take this change. Everything is like before.",
	Half:          "Windows only took a part of the changes. The page shows what is there now.",
	NotKnown:      "Windows didn't answer everything that Oopsdex has to know before such a change, so nothing changed.",
	OtherWay:      "Windows asks in another way on this computer, so Oopsdex can't change that.",
	WrongUser:     "Another user answered, and not the one that you chose. Everything is like before.",
}

// change lets the second process do it. It doesn't wait for that: somebody can need minutes for the answer.
func (p *Panel) change(r Request, says string) error {
	if !p.Has() {
		return &watch.Problem{Says: "This computer doesn't have this page."}
	}
	p.mu.Lock()
	if p.busy != "" {
		p.mu.Unlock()
		return &watch.Problem{Says: "Windows still asks something. Answer that first."}
	}
	p.memory.settle(p.o.System)
	if err := p.memory.plan(p.o.System, r.Changes, p.now()); err != nil {
		p.mu.Unlock()
		return watch.ProblemOf("Oopsdex couldn't remember what is there now. So you couldn't undo it, and nothing changed.", err)
	}
	p.busy, p.said = "Windows asks if Oopsdex may do this. Look for its question.", ""
	if r.Try != "" {
		p.busy = "Windows asks two times. First, if Oopsdex may do this."
	}
	p.mu.Unlock()
	p.o.Changed()
	go func() {
		code, err := p.run(r)
		if slices.ContainsFunc(r.Changes, func(c Change) bool { return c.Kind == Block }) {
			p.rules()
		}
		p.mu.Lock()
		p.memory.settle(p.o.System)
		p.busy = ""
		happened := !slices.ContainsFunc(r.Changes, func(c Change) bool { return !p.happened(c) })
		if err == nil && code == Done && happened {
			p.said = says
		}
		p.mu.Unlock()
		switch {
		case errors.Is(err, ErrNo), err == nil && code == Done && happened:
		case err != nil:
			p.o.Say(watch.ProblemOf("Windows couldn't ask you, so nothing changed.", err))
		case code == Done:
			p.o.Say(&watch.Problem{Says: "Windows said yes, but it is still like before. Maybe another program or a setting of this computer changes it back."})
		case texts[code] != "":
			p.o.Say(&watch.Problem{Says: texts[code]})
		default:
			p.o.Say(&watch.Problem{Says: "The change stopped in the middle. The page shows what is there now.", Detail: fmt.Sprintf("The second part of Oopsdex ended with %d.", code)})
		}
		p.o.Changed()
	}()
	return nil
}

// happened reads from Windows whether a change is there. The name of a program can be another one there, without links.
func (p *Panel) happened(c Change) bool {
	if c.Kind == Block {
		if place, ok := p.o.System.File(c.Program); ok {
			c.Program = place
		}
	}
	return holds(p.o.System, c)
}

func (p *Panel) run(r Request) (Code, error) {
	wait, err := p.o.Ask.Change(r.Text())
	if err != nil {
		return 0, err
	}
	if r.Try == "" {
		return wait(), nil
	}
	ended := make(chan Code, 1)
	go func() { ended <- wait() }()
	// The second question can only come when Windows already asks for the password.
	for {
		if n, err := p.o.System.Number(Asks); err == nil && withPassword(n) {
			break
		}
		select {
		case code := <-ended:
			return code, nil
		case <-time.After(p.pause):
		}
	}
	p.mu.Lock()
	p.busy = "Now Windows asks for the password. So Oopsdex knows that it works, before anything stays."
	p.mu.Unlock()
	p.o.Changed()
	answer, err := p.o.Ask.Yes(r.Try)
	if err != nil {
		p.o.Ask.No(r.Try)
		if code := <-ended; code != NotTried {
			return code, nil
		}
		if errors.Is(err, ErrNo) {
			return NotTried, nil
		}
		return 0, err
	}
	if code := answer(); code != Done {
		p.o.Ask.No(r.Try)
		<-ended
		return code, nil
	}
	return <-ended, nil
}

func newTry() string {
	name := make([]byte, 16)
	rand.Read(name)
	return hex.EncodeToString(name)
}

// request puts the changes together, and adds a try if Windows shall ask for the password.
func request(changes []Change, by string) Request {
	r := Request{Changes: changes, By: by}
	i := slices.IndexFunc(changes, func(c Change) bool { return c.Kind == Number && c.Setting == Asks && withPassword(c.Number) })
	if i >= 0 {
		first := changes[i]
		r.Changes = append([]Change{first}, slices.Delete(slices.Clone(changes), i, i+1)...)
		r.Try = newTry()
	}
	return r
}

func number(n uint32) *uint32 { return &n }

// Save changes the rules that somebody chose. chosen has the names of the lines and of their options.
func (p *Panel) Save(chosen map[string]string) error {
	var changes []Change
	for _, line := range slices.Sorted(maps.Keys(chosen)) {
		option := chosen[line]
		if line == "path" {
			continue
		}
		c, ok := options(p.o.System, line, option)
		if !ok {
			return &watch.Problem{Says: "Oopsdex doesn't have this rule."}
		}
		if !holds(p.o.System, c) {
			changes = append(changes, c)
		}
	}
	if option, ok := chosen["path"]; ok {
		if err := p.WatchPath(option == "on"); err != nil {
			return err
		}
	}
	if len(changes) == 0 {
		p.o.Changed()
		return nil
	}
	return p.change(request(changes, ""), "Saved. Windows does it like this now.")
}

// options gives the change for an option of a line. The names of the options are numbers.
func options(s System, line, option string) (Change, bool) {
	n, ok := choices[line]
	if !ok || !slices.Contains(n, option) {
		return Change{}, false
	}
	var value uint32
	fmt.Sscan(option, &value)
	if line != "tries" {
		return Change{Kind: Number, Setting: Setting(line), Number: &value}, true
	}
	t, err := s.Tries()
	if err != nil {
		return Change{}, false
	}
	if t.Most = value; value > 0 {
		t.Wait, t.Over = 600, 600
	}
	return Change{Kind: WrongTries, Tries: &t}, true
}

// choices are the numbers that somebody can choose. The first one is what Windows does without a rule.
var choices = map[string][]string{
	"asks":   {"5", "1"},
	"lock":   {"0", "300", "600", "900"},
	"remote": {"0", "1"},
	"tries":  {"0", "10"},
}

// Undo brings back what was there before Oopsdex changed this line.
func (p *Panel) Undo(line string) error {
	p.mu.Lock()
	var back []Change
	for _, k := range p.memory.Kept {
		if k.Back.thing() == line {
			back = append(back, k.Back)
		}
	}
	p.mu.Unlock()
	if len(back) == 0 {
		return &watch.Problem{Says: "There is nothing to undo here."}
	}
	return p.change(request(back, ""), "It is like before again.")
}

// Lock is the level "Locked": this user is no administrator any more, and only the other one can change something. by is
// its number in the list. Before that, that one has to type their password once.
func (p *Panel) Lock(by int) error {
	sid, err := p.key(by, "user")
	if err != nil {
		return err
	}
	facts, err := p.o.System.Facts()
	if err != nil {
		return watch.ProblemOf(texts[NotKnown], err)
	}
	return p.change(request([]Change{
		{Kind: Number, Setting: Asks, Number: number(AsksPassword)},
		{Kind: Administrator, User: facts.Desk},
	}, sid), "Saved. It counts when you sign in the next time. Restart the computer, or sign out and in again.")
}

// SetUser changes one user: "administrator", "normal", "on" or "off".
func (p *Panel) SetUser(id int, what string) error {
	sid, err := p.key(id, "user")
	if err != nil {
		return err
	}
	c, says := Change{User: sid}, ""
	switch what {
	case "administrator":
		c.Kind, c.On, says = Administrator, true, "Saved. It counts when this user signs in the next time."
	case "normal":
		c.Kind, says = Administrator, "Saved. It counts when this user signs in the next time."
	case "on":
		c.Kind, c.On, says = Enabled, true, "Saved. This user can sign in again."
	case "off":
		c.Kind, says = Enabled, "Saved. This user can't sign in any more. The files are still there."
	default:
		return &watch.Problem{Says: "Oopsdex can't do this with a user."}
	}
	// What isn't possible is known here too, so nobody has to answer Windows for nothing.
	facts, err := p.o.System.Facts()
	if err != nil {
		return watch.ProblemOf(texts[NotKnown], err)
	}
	facts.Me = facts.Desk
	if code := refuse(p.o.System, facts, Request{Changes: []Change{c}}); code != Done {
		return &watch.Problem{Says: texts[code]}
	}
	return p.change(Request{Changes: []Change{c}}, says)
}

// Password opens the window of Windows where somebody sets the password of a user.
func (p *Panel) Password(id int) error {
	sid, err := p.key(id, "user")
	if err != nil {
		return err
	}
	facts, err := p.o.System.Facts()
	if err != nil {
		return watch.ProblemOf(texts[NotKnown], err)
	}
	if sid == facts.Desk {
		return p.Open(OwnPassword)
	}
	return p.Open(Passwords)
}

// Open opens a window of Windows.
func (p *Panel) Open(page string) error {
	if err := p.o.Windows(page); err != nil && page == Variables {
		return watch.ProblemOf("Oopsdex couldn't open this window of Windows. Press the Windows key, and type “environment variables”.", err)
	} else if err != nil {
		return watch.ProblemOf("Oopsdex couldn't open this window of Windows. You find it in its settings, under Accounts.", err)
	}
	return nil
}

// SetProgram changes what the firewall does with a program: "block", "home" or "allow".
func (p *Panel) SetProgram(id int, what string) error {
	program, err := p.key(id, "program")
	if err != nil {
		return err
	}
	return p.block(program, what)
}

// BlockFile blocks a program that somebody chose.
func (p *Panel) BlockFile(program string) error {
	p.mu.Lock()
	delete(p.places, program) // maybe it wasn't there before
	s := p.see(program)
	p.mu.Unlock()
	if s != nil {
		program = s.program
	}
	return p.block(program, "block")
}

func (p *Panel) block(program, what string) error {
	where, says := 0, "Saved. "+baseName(program)+" can use the internet again."
	switch what {
	case "block":
		where, says = allKinds, "Saved. Windows blocks "+baseName(program)+" now."
	case "home":
		where, says = Work|Outside, "Saved. Windows only lets "+baseName(program)+" out in your home network now."
	case "allow":
	default:
		return &watch.Problem{Says: "Oopsdex can't do this with a program."}
	}
	facts, err := p.o.System.Facts()
	if err != nil {
		return watch.ProblemOf(texts[NotKnown], err)
	}
	if facts.Firewall != "" && where != 0 {
		return &watch.Problem{Says: facts.Firewall + " is your firewall, so a rule of Windows does nothing. Block the program there."}
	}
	changes := []Change{{Kind: Block, Program: program, Side: Out, Where: where}, {Kind: Block, Program: program, Side: In, Where: where}}
	for _, c := range changes {
		if code := prepare(p.o.System, &c); code != Done {
			return &watch.Problem{Says: "Oopsdex can only block a program that is on this computer, and that ends with .exe."}
		}
		if code := refuse(p.o.System, facts, Request{Changes: []Change{c}}); code != Done {
			return &watch.Problem{Says: texts[code]}
		}
	}
	return p.change(Request{Changes: changes}, says)
}

// Again blocks a program in its new folder, and takes away the rule for the old one.
func (p *Panel) Again(id int) error {
	old, err := p.key(id, "program")
	if err != nil {
		return err
	}
	rules, err := p.rules()
	if err != nil {
		return watch.ProblemOf("Windows doesn't show its rules right now.", err)
	}
	p.mu.Lock()
	fresh := p.newPlace(old)
	p.mu.Unlock()
	if fresh == "" {
		return &watch.Problem{Says: "Oopsdex doesn't see this program in another folder any more."}
	}
	var changes []Change
	for _, side := range []Side{Out, In} {
		changes = append(changes, Change{Kind: Block, Program: fresh, Side: side, Where: blockedBy(rules, old, side)}, Change{Kind: Block, Program: old, Side: side})
	}
	return p.change(Request{Changes: slices.DeleteFunc(changes, func(c Change) bool { return c.Program == fresh && c.Where == 0 })}, "Saved. Windows blocks it in its new folder now.")
}

// ---- What the watcher sees ----

// Online gets the open connections of each look.
func (p *Panel) Online(list []guard.Connection) {
	if !p.Has() {
		return
	}
	p.mu.Lock()
	for _, c := range list {
		s := p.see(c.Program)
		if s == nil {
			continue
		}
		if s.last = c; len(s.addresses) < mostSeen {
			s.addresses[c.Remote.Addr()] = true
		}
	}
	p.mu.Unlock()
}

// see finds a program in the list, or adds it. A short name like C:\PROGRA~1 and a link are the same program.
func (p *Panel) see(program string) *seen {
	place, known := p.places[program]
	if !known {
		if len(p.places) >= 4*mostSeen {
			clear(p.places)
		}
		place, _ = p.o.System.File(program)
		p.places[program] = place
	}
	if place == "" {
		return nil // it isn't on this computer
	}
	key := strings.ToLower(place)
	if p.seen[key] == nil && len(p.seen) < mostSeen {
		p.seen[key] = &seen{program: place, addresses: map[netip.Addr]bool{}}
	}
	return p.seen[key]
}

// newPlace finds the file of a program that isn't in its old folder any more. Many programs make a new folder for each
// version: ...\app-1.0\Name.exe is ...\app-1.1\Name.exe then.
func (p *Panel) newPlace(old string) string {
	if _, ok := p.o.System.File(old); ok {
		return ""
	}
	above := func(file string) string { // without its folder and its name
		for range 2 {
			file = file[:max(0, strings.LastIndexAny(file, `\/`))]
		}
		return file
	}
	for _, s := range p.seen {
		if above(old) != "" && strings.EqualFold(baseName(s.program), baseName(old)) && strings.EqualFold(above(s.program), above(old)) {
			if _, ok := p.o.System.File(s.program); ok {
				return s.program
			}
		}
	}
	return ""
}

// Look is for the watcher, every 30 seconds. It says when the PATH changes, and when a rule doesn't hit any more.
func (p *Panel) Look() {
	if !p.Has() {
		return
	}
	var notices []notice.Notice
	changed := false
	if now, err := p.o.Paths.Read(); err == nil {
		p.mu.Lock()
		changed = !p.pathOK || now != p.path
		p.path, p.pathOK = now, true
		m := &p.memory.Path
		if m.On {
			added, gone := pathChange(m.Kept, now, p.o.Paths.Own)
			switch {
			case len(added)+len(gone) == 0 && !reordered(m.Kept, now, p.o.Paths.Own):
				if m.Kept != now { // only Oopsdex's own folder came or went
					m.Kept = now
					p.memory.save()
				}
			case m.Told != now.Text:
				m.Told = now.Text
				p.memory.save()
				notices = append(notices, notice.Notice{Title: "Your PATH changed", Text: "Open Oopsdex to see what is new there, and to bring back the old one.", Look: true})
			}
		}
		p.mu.Unlock()
	}
	p.mu.Lock()
	asked := p.asked
	p.mu.Unlock()
	if !asked { // Windows has hundreds of rules, so this only happens once, and then after each change
		p.rules()
	}
	p.mu.Lock()
	for _, program := range p.mine {
		key := strings.ToLower(program)
		if !p.moved[key] && p.newPlace(program) != "" {
			p.moved[key], changed = true, true
			notices = append(notices, notice.Notice{Title: baseName(program) + " isn't blocked any more", Text: "It is in another folder now, so your rule doesn't hit it. Open Oopsdex to block it there too.", Look: true})
		}
	}
	p.mu.Unlock()
	if len(notices) > 0 && !p.o.Visible() {
		p.o.Notify(notices...)
	}
	if changed {
		p.o.Changed()
	}
}

// rules reads the rules of the firewall, and remembers which programs have one of Oopsdex.
func (p *Panel) rules() ([]Rule, error) {
	rules, err := p.o.System.Rules()
	if err != nil {
		return nil, err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.asked, p.mine = true, nil
	for _, r := range rules {
		if r.Group == Group && !slices.Contains(p.mine, r.Program) {
			p.mine = append(p.mine, r.Program)
		}
	}
	return rules, nil
}

// WatchPath turns the look at the PATH on or off.
func (p *Panel) WatchPath(on bool) error {
	now, err := p.o.Paths.Read()
	if err != nil {
		return watch.ProblemOf("Oopsdex couldn't read your PATH.", err)
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	before := p.memory.Path
	if on && !before.On {
		p.memory.Path = pathKept{On: true, Kept: now}
	} else if !on {
		p.memory.Path = pathKept{}
	}
	p.path, p.pathOK = now, true
	return p.savePath(before)
}

func (p *Panel) savePath(before pathKept) error {
	if err := p.memory.save(); err != nil {
		p.memory.Path = before
		return watch.ProblemOf("Oopsdex couldn't save this. It is the same as before.", err)
	}
	return nil
}

// KeepPath takes the new PATH as the right one. BackPath brings back the old one.
func (p *Panel) KeepPath() error {
	defer p.o.Changed()
	p.mu.Lock()
	defer p.mu.Unlock()
	before := p.memory.Path
	p.memory.Path = pathKept{On: before.On, Kept: p.path}
	return p.savePath(before)
}

func (p *Panel) BackPath() error {
	defer p.o.Changed()
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.memory.Path.On {
		return &watch.Problem{Says: "Oopsdex has no old PATH."}
	}
	old := p.memory.Path.Kept
	if err := p.o.Paths.Write(old); err != nil {
		return watch.ProblemOf("Windows didn't take the old PATH.", err)
	}
	now, err := p.o.Paths.Read()
	if err != nil || now != old {
		return &watch.Problem{Says: "The old PATH isn't there. Maybe another program changes it again right now."}
	}
	p.path, p.said = now, "The old PATH is back. A terminal that is open now still has the new one."
	return nil
}

// ---- When Oopsdex goes away ----

// Leave is for the uninstaller. It gives the number of the rules of Windows that Oopsdex has changed, and with back, it
// takes them back first. The users stay like they are: somebody took away their rights for a reason.
func Leave(s System, ask Asker, file string, back bool) (left int) {
	if s == nil {
		return 0
	}
	p := NewPanel(Options{System: s, Ask: ask, File: file, Changed: func() {}})
	changes := p.leaving()
	if back && len(changes) > 0 {
		r := request(changes, "")
		for len(r.Text()) > mostText || len(r.Changes) > mostChanges {
			r.Changes = r.Changes[:len(r.Changes)-1] // the others stay, and the uninstaller says so
		}
		p.run(r)
		p.memory.settle(s)
		changes = p.leaving()
	}
	things := map[string]bool{}
	for _, c := range changes {
		things[string(c.Kind)+string(c.Setting)+c.Site+strings.ToLower(c.Program)] = true // both sides of a program are one rule
	}
	return len(things)
}

func (p *Panel) leaving() (changes []Change) {
	for _, k := range p.memory.Kept {
		if k.Back.Kind == Number || k.Back.Kind == WrongTries {
			changes = append(changes, k.Back)
		}
	}
	if hosts, err := p.o.System.Hosts(); err == nil {
		sites, _ := blockedSites(hosts)
		for _, site := range sites {
			changes = append(changes, Change{Kind: Website, Site: site})
		}
	}
	rules, err := p.o.System.Rules()
	if err != nil {
		return changes
	}
	for _, r := range rules {
		c := Change{Kind: Block, Program: r.Program, Side: r.Side}
		if r.Group == Group && c.valid() && !slices.ContainsFunc(changes, func(o Change) bool { return o.thing() == c.thing() }) {
			changes = append(changes, c)
		}
	}
	return changes
}
