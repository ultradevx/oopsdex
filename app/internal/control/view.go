package control

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"
)

// Summary is for every page.
type Summary struct {
	Has   bool   `json:"has"`   // this computer has these pages
	Rules int    `json:"rules"` // so many things to look at on the page Rules
	Fire  int    `json:"fire"`  // and on the page Firewall
	Busy  string `json:"busy"`  // what Windows asks right now
	Said  string `json:"said"`  // how the last change went
}

// Summary doesn't ask Windows anything, because the page asks for it often.
func (p *Panel) Summary() Summary {
	s := Summary{Has: p.Has()}
	if !s.Has {
		return s
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.pathChanged() {
		s.Rules = 1
	}
	for _, program := range p.mine {
		if p.newPlace(program) != "" {
			s.Fire++
		}
	}
	s.Busy, s.Said = p.busy, p.said
	return s
}

// Read is for somebody who has read how the last change went.
func (p *Panel) Read() {
	p.mu.Lock()
	p.said = ""
	p.mu.Unlock()
}

func (p *Panel) pathChanged() bool {
	m := p.memory.Path
	if !m.On || !p.pathOK {
		return false
	}
	added, gone := pathChange(m.Kept, p.path, p.o.Paths.Own)
	return len(added)+len(gone) > 0 || reordered(m.Kept, p.path, p.o.Paths.Own)
}

// ---- The page Rules ----

// RulesView is the page Rules.
type RulesView struct {
	Locked string  `json:"locked"` // why nobody can change anything here, or ""
	Level  string  `json:"level"`  // "normal", "strict", "locked", or "" if it is none of them
	Lines  []Line  `json:"lines"`
	Others []Other `json:"others"` // the other administrators, for the level "locked"
	Back   string  `json:"back"`   // how somebody gets out of it again
	Path   *Path   `json:"path"`   // a new PATH that somebody should look at
	Maker  string  `json:"maker"`  // what Windows says about Oopsdex in its question
}

// Line is one rule.
type Line struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	About   string   `json:"about"`
	Mark    string   `json:"mark"` // see mark in page.js
	Value   string   `json:"value"`
	Options []Option `json:"options"`
	Fixed   string   `json:"fixed"` // why nobody can change it, or ""
	Undo    string   `json:"undo"`  // what was there before Oopsdex changed it, or ""
}

// Option is what somebody can choose.
type Option struct {
	Value string `json:"value"`
	Text  string `json:"text"`
}

// Other is another administrator.
type Other struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// Path is what changed in the PATH.
type Path struct {
	Added     []string `json:"added"`
	Gone      []string `json:"gone"`
	Reordered bool     `json:"reordered"`
}

const maker = "It says there that it doesn't know who made Oopsdex, because we have no signature yet. Only say yes if you have just clicked here."

// Rules gives the page Rules.
func (p *Panel) Rules() (RulesView, error) {
	s := p.o.System
	facts, err := s.Facts()
	if err != nil {
		return RulesView{}, err
	}
	p.mu.Lock()
	if p.busy == "" {
		p.memory.settle(s)
	}
	kept := slices.Clone(p.memory.Kept)
	watching := p.memory.Path.On
	v := RulesView{Lines: []Line{}, Others: []Other{}, Maker: maker}
	if p.pathChanged() {
		m := p.memory.Path
		added, gone := pathChange(m.Kept, p.path, p.o.Paths.Own)
		v.Path = &Path{Added: p.texts(added), Gone: p.texts(gone), Reordered: reordered(m.Kept, p.path, p.o.Paths.Own)}
	}
	p.mu.Unlock()
	v.Locked = lockedFor(facts)

	users, usersErr := s.Users()
	desk := find(users, facts.Desk)
	asks, asksErr := s.Number(Asks)
	v.Lines = append(v.Lines, asksLine(facts, asks, asksErr))

	if desk != nil && desk.BuiltIn {
		l := &v.Lines[0]
		l.Mark, l.Fixed = "bad", "You are signed in with the administrator that Windows makes itself. Windows never asks this one, whatever you choose here. Use another user for your work."
	}

	path := Line{ID: "path", Name: "Something changes your own PATH", Mark: "wait", Value: "off",
		Options: []Option{{"off", "Do nothing"}, {"on", "Tell me, and keep the old one"}},
		About:   "The PATH is the list of folders where Windows looks for a program that you type in a terminal. A program that adds its own folder there can pretend to be another one. Windows never asks before that, so there is no password for it. But Oopsdex can tell you, and bring back the old one."}
	if watching {
		path.Value, path.Mark = "on", "ok"
	}
	if v.Path != nil {
		path.Mark = "bad"
	}
	v.Lines = append(v.Lines, path)

	lock, err := s.Number(Lock)
	v.Lines = append(v.Lines, lockLine(lock, err))
	tries, err := s.Tries()
	v.Lines = append(v.Lines, triesLine(tries, err))
	remote, err := s.Number(Remote)
	v.Lines = append(v.Lines, remoteLine(facts, remote, err))

	for i := range v.Lines {
		l := &v.Lines[i]
		if v.Locked != "" && l.ID != "path" {
			l.Fixed = v.Locked
			continue
		}
		for _, k := range kept {
			if k.Back.thing() == l.ID && k.Set != nil {
				l.Undo = said(k.Back)
			}
		}
	}

	switch {
	case usersErr != nil || desk == nil || asksErr != nil || facts.AsksOff || facts.AsksOther:
	case !desk.Administrator:
		v.Level = "locked"
	case withPassword(asks):
		v.Level = "strict"
	case asks != nil && *asks != AsksNothing:
		v.Level = "normal"
	}
	if desk != nil && desk.Administrator {
		p.mu.Lock()
		for _, u := range users {
			if u.SID != desk.SID && !u.BuiltIn && canChange(&u) {
				v.Others = append(v.Others, Other{p.id("user " + u.SID), p.o.Clean.Text(name(u))})
			}
		}
		p.mu.Unlock()
		v.Back = "To be an administrator again, open the page Users here, choose " + p.o.Clean.Text(name(*desk)) + " and click on “Make an administrator”. Windows asks for the password of the other administrator then."
	}
	return v, nil
}

func lockedFor(facts Facts) string {
	if facts.Company == "" {
		return ""
	}
	return "You can't change this here, because " + facts.Company + "."
}

func (p *Panel) texts(list []string) []string {
	out := []string{}
	for _, one := range list[:min(len(list), 20)] {
		out = append(out, p.o.Clean.Text(one))
	}
	return out
}

const notKnown = "Windows doesn't say it"

// line makes the options for a number. If it is none of them, it is there too, as what is there now.
func (l *Line) choose(value string, names map[string]string, now string) {
	for _, one := range choices[l.ID] {
		l.Options = append(l.Options, Option{one, names[one]})
	}
	if l.Value = value; names[value] == "" {
		l.Value = "now"
		l.Options = append([]Option{{"now", now}}, l.Options...)
	}
}

func asksLine(facts Facts, n *uint32, err error) Line {
	l := Line{ID: "asks", Name: "Something needs the rights of an administrator", Mark: "ok",
		About: "This is “Run as administrator”, installing a program, the PATH of the whole computer, and the registry editor. Normally, one click on Yes is enough, also for somebody else at your computer. With this rule, Windows asks for the password, or for your PIN or your finger. Windows has one switch for all of these, and it counts for every administrator of this computer."}
	names := map[string]string{"5": "Ask yes or no", "1": "Ask for the password"}
	switch {
	case facts.AsksOff:
		l.Mark, l.Fixed = "bad", "Windows never asks on this computer, because somebody turned its User Account Control off. Turn it on in Windows first, and restart the computer."
		l.choose("", names, "Never ask")
	case facts.AsksOther:
		l.Fixed = "Your Windows has its new “Administrator protection” on, which asks each time. Oopsdex leaves that alone."
		l.choose("", names, "Ask each time")
	case err != nil:
		l.Mark = "ask"
		l.choose("", names, notKnown)
	case n == nil: // Windows does its normal thing then
		l.choose("5", names, "")
	default:
		other := map[uint32]string{AsksNothing: "Never ask", 2: "Ask yes or no, also for Windows itself", 3: "Ask for the password, without the dark screen", 4: "Ask yes or no, also for Windows itself, without the dark screen"}
		if *n == AsksNothing {
			l.Mark = "bad"
		}
		l.choose(fmt.Sprint(*n), names, other[*n])
	}
	return l
}

func lockLine(n *uint32, err error) Line {
	l := Line{ID: "lock", Name: "Nobody touches the computer", Mark: "ok",
		About: "If you walk away, nobody else can use your computer. After the lock, Windows wants your password, your PIN or your finger. Your programs go on. It counts at the latest after a restart."}
	names := map[string]string{"0": "Do nothing", "300": "Lock the screen after 5 minutes", "600": "Lock the screen after 10 minutes", "900": "Lock the screen after 15 minutes"}
	switch {
	case err != nil:
		l.Mark = "ask"
		l.choose("", names, notKnown)
	case n == nil || *n == 0:
		l.Mark = "wait"
		l.choose("0", names, "")
	default:
		l.choose(fmt.Sprint(*n), names, "Lock the screen after "+duration(*n))
	}
	return l
}

func triesLine(t Tries, err error) Line {
	l := Line{ID: "tries", Name: "Somebody types wrong passwords", Mark: "ok",
		About: "Without a limit, somebody can try one password after the other. After ten wrong ones, nobody can sign in as this user for ten minutes, also with the right password. That can hit you too, if somebody does it on purpose."}
	names := map[string]string{"0": "Do nothing", "10": "Wait 10 minutes after 10 tries"}
	switch {
	case err != nil:
		l.Mark = "ask"
		l.choose("", names, notKnown)
	case t.Most == 0:
		l.Mark = "wait"
		l.choose("0", names, "")
	case t.Most == 10 && t.Wait == 600:
		l.choose("10", names, "")
	case t.Wait == forever || t.Wait == 0:
		l.choose("", names, fmt.Sprintf("Lock the user after %d tries", t.Most))
	default:
		l.choose("", names, fmt.Sprintf("Wait %s after %d tries", duration(t.Wait), t.Most))
	}
	return l
}

func remoteLine(facts Facts, n *uint32, err error) Line {
	l := Line{ID: "remote", Name: "Somebody wants to use it from outside", Mark: "ok",
		About: "This is Remote Desktop, a part of Windows. If you don't use it, nobody needs it. The rule doesn't stop other programs for that, like AnyDesk or TeamViewer. Block them on the page Firewall."}
	names := map[string]string{"0": "Allow Remote Desktop", "1": "Block Remote Desktop"}
	switch {
	case facts.Home:
		l.Fixed = "Windows Home has no Remote Desktop for that, so there is nothing to block."
		l.choose("1", names, "")
	case err != nil || n == nil:
		l.Mark = "ask"
		l.choose("", names, notKnown)
	default:
		if *n == 0 {
			l.Mark = "wait"
		}
		l.choose(fmt.Sprint(*n), names, "")
	}
	if facts.Firewall != "" {
		l.About = strings.Replace(l.About, "on the page Firewall", "in "+facts.Firewall, 1)
	}
	if facts.Outside && l.Fixed == "" {
		l.Fixed = "You use this computer with Remote Desktop right now, so Oopsdex doesn't change it."
	}
	return l
}

func duration(seconds uint32) string {
	switch {
	case seconds%60 != 0:
		return counted(int(seconds), "second")
	case seconds%3600 != 0:
		return counted(int(seconds/60), "minute")
	}
	return counted(int(seconds/3600), "hour")
}

func counted(n int, what string) string {
	if n == 1 {
		return "1 " + what
	}
	return fmt.Sprintf("%d %ss", n, what)
}

// said says in a few words what a change brings back.
func said(c Change) string {
	switch {
	case c.Kind == WrongTries:
		l := triesLine(*c.Tries, nil)
		return l.now()
	case c.Setting == Asks:
		l := asksLine(Facts{}, c.Number, nil)
		return l.now()
	case c.Setting == Lock:
		l := lockLine(c.Number, nil)
		return l.now()
	case c.Setting == Remote && c.Number != nil:
		l := remoteLine(Facts{}, c.Number, nil)
		return l.now()
	}
	return "What was there before"
}

func (l Line) now() string {
	for _, o := range l.Options {
		if o.Value == l.Value {
			return o.Text
		}
	}
	return ""
}

// ---- The page Users ----

// UsersView is the page Users.
type UsersView struct {
	Locked string     `json:"locked"`
	Users  []UserView `json:"users"`
}

// UserView is one user.
type UserView struct {
	ID       int      `json:"id"`
	Name     string   `json:"name"`
	Account  string   `json:"account"` // the name of the account, if it is another one
	Mark     string   `json:"mark"`
	Can      string   `json:"can"`
	Password string   `json:"password"`
	Last     string   `json:"last"`
	Title    string   `json:"title"`
	Says     string   `json:"says"`
	Actions  []string `json:"actions"` // "password", "administrator", "normal", "on" and "off"
	Why      string   `json:"why"`     // why something isn't possible
}

func name(u User) string { return cmp.Or(strings.TrimSpace(u.Full), u.Name) }

// Users gives the page Users.
func (p *Panel) Users() (UsersView, error) {
	facts, err := p.o.System.Facts()
	if err != nil {
		return UsersView{}, err
	}
	users, err := p.o.System.Users()
	if err != nil {
		return UsersView{}, err
	}
	v := UsersView{Users: []UserView{}, Locked: lockedFor(facts)}
	facts.Me = facts.Desk
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, u := range users {
		v.Users = append(v.Users, p.userView(facts, users, u))
	}
	order := func(u UserView) int { return slices.Index([]string{"bad", "info", "ok", "wait"}, u.Mark) }
	slices.SortStableFunc(v.Users, func(a, b UserView) int { return order(a) - order(b) })
	return v, nil
}

func (p *Panel) userView(facts Facts, users []User, u User) UserView {
	shown := p.o.Clean.Text(name(u))
	v := UserView{ID: p.id("user " + u.SID), Name: shown, Mark: "ok", Can: "Normal programs", Password: "Not known", Last: "Not known", Actions: []string{}}
	if u.Name != name(u) {
		v.Account = p.o.Clean.Text(u.Name)
	}
	if u.Administrator {
		v.Can = "Everything (administrator)"
	}
	if u.Microsoft {
		v.Password = "Yes, a Microsoft account"
	}
	here := u.SID == facts.Desk
	switch {
	case here:
		v.Last = "Now"
	case u.LastSignIn > 0:
		v.Last = p.day(time.Unix(u.LastSignIn, 0))
	case !u.Enabled:
		v.Last = "" // most of them are the ones that Windows makes itself
	}
	admins := 0
	for _, o := range users {
		if canChange(&o) {
			admins++
		}
	}
	switch {
	case u.BuiltIn && !u.Enabled:
		v.Mark, v.Can, v.Password, v.Title = "wait", "Off", "", shown+" is a part of Windows"
		v.Says = "Windows makes this account itself, and it is off. Nobody can sign in with it."
		return v
	case u.BuiltIn:
		v.Mark, v.Title = "bad", shown+" is on"
		v.Says = "Windows makes this account itself, and normally it is off. Oopsdex doesn't change it. If nobody needs it, turn it off in Windows."
		return v
	case !u.Enabled:
		v.Mark, v.Can, v.Title = "wait", "Off", shown+" is off"
		v.Says = "Nobody can sign in as this user. The files are still there."
	case here && u.Administrator:
		v.Mark, v.Title = "info", "You are an administrator"
		v.Says = "Every program that you start can ask for all rights, and one Yes is enough. It's better to work as a normal user, and to have an administrator only for changes. That is the level “Locked” on the page Rules."
	case here:
		v.Title = "You are a normal user"
		v.Says = "Before something important changes, Windows asks for the password of an administrator. That is the strongest protection of Windows."
	case u.Administrator:
		v.Mark, v.Title = "info", shown+" can change everything"
		v.Says = "This user can turn off your protection, open your files and remove other people. Is that needed? A normal user can use all programs too."
	default:
		v.Title = shown + " is a normal user"
		v.Says = "This user can use programs and its own files. For everything else, Windows asks for the password of an administrator."
	}
	if u.Locked {
		v.Says += " Right now, this user is locked after wrong passwords. That ends by itself."
	}
	if !u.Microsoft {
		v.Says += " Windows doesn't tell Oopsdex if there is a password. If you aren't sure, set one."
	}
	try := func(action string, c Change) {
		if refuse(p.o.System, facts, Request{Changes: []Change{c}}) == Done {
			v.Actions = append(v.Actions, action)
		}
	}
	if facts.Company != "" {
		return v
	}
	if !u.Microsoft && u.Enabled {
		v.Actions = append(v.Actions, "password")
	}
	if u.Administrator {
		try("normal", Change{Kind: Administrator, User: u.SID})
	} else {
		try("administrator", Change{Kind: Administrator, User: u.SID, On: true})
	}
	if u.Enabled {
		try("off", Change{Kind: Enabled, User: u.SID})
	} else {
		try("on", Change{Kind: Enabled, User: u.SID, On: true})
	}
	switch {
	case here && u.Administrator:
		v.Why = "You can't take away your own rights here. Choose “Locked” on the page Rules for that."
	case u.Administrator && u.Enabled && admins == 1:
		v.Why = "This is the only administrator, so it has to stay one."
	}
	return v
}

func (p *Panel) day(t time.Time) string {
	t, now := t.Local(), p.now().Local()
	days := func(t time.Time) int {
		y, m, d := t.Date()
		return int(time.Date(y, m, d, 0, 0, 0, 0, time.UTC).Unix() / 86400)
	}
	switch days(now) - days(t) {
	case 0:
		return "Today, " + t.Format("15:04")
	case 1:
		return "Yesterday"
	}
	if t.Year() == now.Year() {
		return t.Format("2 January")
	}
	return t.Format("2 January 2006")
}

// ---- The page Firewall ----

// FirewallView is the page Firewall.
type FirewallView struct {
	Locked   string        `json:"locked"`
	Mark     string        `json:"mark"`
	Title    string        `json:"title"`
	Says     string        `json:"says"`
	Off      bool          `json:"off"`   // there is a guide to turn it on
	Other    bool          `json:"other"` // another firewall decides, so nobody can block anything here
	Programs []ProgramView `json:"programs"`
	Rules    []RuleView    `json:"rules"`
	Networks []NetworkView `json:"networks"`
	Sites    []SiteView    `json:"sites"`
	NoSites  string        `json:"noSites"` // why nobody can block a website here, or ""
	Silent   bool          `json:"silent"`  // Windows doesn't answer about its firewall, so the programs, rules and networks are missing
	Since    string        `json:"since"`
}

// ProgramView is one program.
type ProgramView struct {
	ID      int      `json:"id"`
	Name    string   `json:"name"`
	File    string   `json:"file"`
	Mark    string   `json:"mark"`
	Out     string   `json:"out"`
	In      string   `json:"in"`
	Seen    int      `json:"seen"` // addresses since Oopsdex started
	Says    string   `json:"says"`
	Actions []string `json:"actions"` // "block", "home", "allow" and "again"
}

// RuleView is one rule.
type RuleView struct {
	Program string `json:"program"`
	File    string `json:"file"`
	Side    string `json:"side"`
	Does    string `json:"does"`
	Where   string `json:"where"`
	Mine    bool   `json:"mine"` // Oopsdex made it
	Name    string `json:"name"`
}

// NetworkView is one kind of network.
type NetworkView struct {
	Name string `json:"name"`
	Mark string `json:"mark"`
	Does string `json:"does"`
	In   string `json:"in"`
	Now  bool   `json:"now"`
}

// What a program may do.
const (
	allowed   = "Allowed"
	blocked   = "Blocked"
	onlyHome  = "Only at home"
	sometimes = "In some networks"
)

// may says what the firewall does with a program. A rule that blocks counts more than one that allows.
func may(networks []Network, rules []Rule, program string, side Side) string {
	open := 0
	for _, n := range networks {
		free := side == Out && n.OutOpen || side == In && n.InOpen
		stop := false
		for _, r := range rules {
			if !r.On || r.Side != side || r.Networks&n.Kind == 0 || !strings.EqualFold(r.Program, program) {
				continue
			}
			if r.Block && !r.Partly {
				stop = true
			} else if !r.Block {
				free = true
			}
		}
		if !n.On || free && !stop {
			open |= n.Kind
		}
	}
	switch open {
	case allKinds:
		return allowed
	case 0:
		return blocked
	case AtHome:
		return onlyHome
	}
	return sometimes
}

// Firewall gives the page Firewall.
func (p *Panel) Firewall() (FirewallView, error) {
	facts, err := p.o.System.Facts()
	if err != nil {
		return FirewallView{}, err
	}
	networks, rules, silent := p.askFirewall()
	v := FirewallView{Locked: lockedFor(facts), Programs: []ProgramView{}, Rules: []RuleView{}, Networks: []NetworkView{}, Other: facts.Firewall != "", Since: p.since.Local().Format("15:04")}
	v.Mark, v.Title, v.Says, v.Off = firewallState(facts, networks)
	v.NoSites = v.Locked
	if v.Sites, err = p.sites(); err != nil {
		v.NoSites = "Oopsdex can't read the hosts file of Windows right now, so it doesn't know which websites are blocked."
	}
	if silent != nil && facts.Firewall == "" {
		v.Mark, v.Title, v.Says, v.Off = "ask", "Windows doesn't answer about its firewall", "So Oopsdex doesn't know which programs are blocked. Your rules are still there. Windows said: "+p.o.Clean.Text(silent.Error()), false
	}
	if silent != nil {
		// The websites are in the hosts file, so they work without the firewall.
		v.Silent, v.Locked = true, cmp.Or(v.Locked, "You can't change a program right now. Open this page again in a moment.")
		return v, nil
	}
	if v.Locked == "" && slices.ContainsFunc(networks, func(n Network) bool { return n.Now && n.Policies }) {
		v.Locked = "Windows ignores new rules here, because somebody else decides about its firewall."
	}
	may := func(program string, side Side) string {
		if facts.Firewall != "" {
			return "Not known"
		}
		return may(networks, rules, program, side)
	}

	p.mu.Lock()
	defer p.mu.Unlock()
	list := map[string]string{}
	for key, s := range p.seen {
		list[key] = s.program
	}
	for _, program := range p.mine {
		list[strings.ToLower(program)] = program
	}
	for key, program := range list {
		one := ProgramView{ID: p.id("program " + program), Name: p.o.Clean.Text(baseName(program)), File: p.o.Clean.Text(program), Out: may(program, Out), In: may(program, In), Actions: []string{}}
		if s := p.seen[key]; s != nil {
			one.Seen = len(s.addresses)
		}
		mine := slices.Contains(p.mine, program)
		where := blockedBy(rules, program, Out)
		_, there := p.o.System.File(program)
		fresh := ""
		if mine && !there {
			fresh = p.newPlace(program)
		}
		switch {
		case fresh != "":
			one.Mark, one.Says = "bad", "It is in another folder now, maybe after an update: "+p.o.Clean.Text(fresh)+". So your rule doesn't block it any more."
			one.Actions = []string{"again", "allow"}
		case mine && !there:
			one.Mark, one.Says, one.Actions = "ask", "This program isn't there any more. The rule stays in case it comes back.", []string{"allow"}
		case protected(facts, program):
			one.Says = "Windows, your protection or Oopsdex needs this program, so Oopsdex doesn't block it."
		case where == allKinds:
			one.Mark, one.Says, one.Actions = "ok", "You blocked it, so it can't talk to the internet or to other computers.", []string{"allow", "home"}
		case mine:
			one.Mark, one.Says, one.Actions = "ok", "It can only go out in networks that Windows calls private, like yours at home. In a café or at the airport, it can't.", []string{"allow", "block"}
		default:
			one.Says, one.Actions = "Windows has no rule of Oopsdex for it. Normally, Windows lets every program out, and it asks you before somebody outside may begin to talk to a program.", []string{"block", "home"}
		}
		switch {
		case facts.Firewall == "":
		case mine:
			one.Mark, one.Says = "ask", "Your rule is in the firewall of Windows, but "+facts.Firewall+" decides now. If this program shouldn't use the internet, block it there."
		case !protected(facts, program):
			one.Says = facts.Firewall + " decides if this program may use the internet. You can block it there."
		}
		if v.Locked != "" || facts.Firewall != "" {
			one.Actions = slices.DeleteFunc(one.Actions, func(a string) bool { return v.Locked != "" || a != "allow" })
		}
		if s := p.seen[key]; s != nil && one.Mark == "" {
			if found := s.last.Judge(); len(found) > 0 {
				one.Mark, one.Says = "bad", found[0].Why+" "+one.Says
			}
		}
		v.Programs = append(v.Programs, one)
	}
	order := func(one ProgramView) int { return slices.Index([]string{"ok", "ask", "bad"}, one.Mark) }
	slices.SortFunc(v.Programs, func(a, b ProgramView) int {
		return cmp.Or(order(b)-order(a), strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)), strings.Compare(a.File, b.File))
	})

	// Many programs have the same rule again for each network and each protocol. Here, that is one.
	networksOf := map[RuleView]int{}
	for _, r := range rules {
		mine := r.Group == Group
		if r.Program == "" || !mine && (!r.On || within(r.Program, facts.Windows)) {
			continue
		}
		one := RuleView{Program: p.o.Clean.Text(baseName(r.Program)), File: p.o.Clean.Text(r.Program), Side: "Out", Does: "Allows", Mine: mine, Name: p.o.Clean.Text(r.Name)}
		if r.Side == In {
			one.Side = "In"
		}
		if r.Block {
			one.Does = "Blocks"
		}
		if r.Partly {
			one.Does += " a part"
		}
		if _, there := networksOf[one]; !there {
			v.Rules = append(v.Rules, one)
		}
		networksOf[one] |= r.Networks
	}
	for i, one := range v.Rules {
		v.Rules[i].Where = where(networksOf[one])
	}
	slices.SortStableFunc(v.Rules, func(a, b RuleView) int {
		if a.Mine != b.Mine {
			if a.Mine {
				return -1
			}
			return 1
		}
		return strings.Compare(strings.ToLower(a.Program), strings.ToLower(b.Program))
	})
	for _, n := range networks {
		one := NetworkView{Name: where(n.Kind), Mark: "ok", Does: "On", Now: n.Now, In: "Only programs with a rule"}
		if !n.On {
			one.Mark, one.Does = "bad", "Off"
		}
		if n.InOpen || !n.On {
			one.In = "Everybody can begin to talk to your programs"
		}
		if facts.Firewall != "" {
			one.Mark, one.Does, one.In = "", facts.Firewall, "Not known"
		}
		v.Networks = append(v.Networks, one)
	}
	return v, nil
}

// askFirewall asks a second time after an error. On a real computer, the firewall of Windows gave one right after the start, and then never
// again.
func (p *Panel) askFirewall() (networks []Network, rules []Rule, err error) {
	for try := range 2 {
		if try > 0 {
			time.Sleep(300 * time.Millisecond)
		}
		if networks, err = p.o.System.Networks(); err != nil {
			continue
		}
		if rules, err = p.rules(); err == nil {
			return networks, rules, nil
		}
	}
	return nil, nil, err
}

func firewallState(facts Facts, networks []Network) (mark, title, says string, off bool) {
	if facts.Firewall != "" {
		return "ok", facts.Firewall + " is your firewall", "It decides who may use the internet, and not Windows. So you block a program there, and Oopsdex doesn't offer it.", false
	}
	var down []string
	for _, n := range networks {
		if !n.On {
			down = append(down, strings.ToLower(where(n.Kind)))
		}
	}
	switch len(down) {
	case 0:
		return "ok", "The firewall of Windows is on", "Nobody outside can begin to talk to your programs without a rule. You can also block a program that wants out.", false
	case len(networks):
		return "bad", "The firewall of Windows is off", "Rules do nothing until it is on.", true
	}
	return "bad", "The firewall of Windows is off in some networks", "It is off here: " + strings.Join(down, " and ") + ". Rules do nothing there.", true
}

func where(kinds int) string {
	if kinds&allKinds == allKinds {
		return "Everywhere"
	}
	var list []string
	for _, k := range []struct {
		kind int
		name string
	}{{AtHome, "at home"}, {Outside, "in public"}, {Work, "at work"}} {
		if kinds&k.kind != 0 {
			list = append(list, k.name)
		}
	}
	text := strings.Join(list, " and ")
	return strings.ToUpper(text[:min(1, len(text))]) + text[min(1, len(text)):]
}
