package control

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Code is how the second process ends. The first one only gets this number.
type Code int

const (
	Done Code = 0
	// The numbers begin at 40, because Go itself uses small ones.
	NotUnderstood Code = iota + 39 // the argument
	NotElevated                    // Windows didn't give the rights of an administrator
	Company                        // somebody else decides about this computer
	LastOne                        // nobody else could change anything any more
	Yourself                       // the user who sits here, or who just typed the password
	NotThere                       // the user or the program isn't there any more
	Protected                      // Windows or Oopsdex needs this program
	OnlyOutside                    // somebody uses the computer from outside right now, and would lose it
	NotTried                       // nobody answered with a password, so everything is like before
	Failed                         // Windows said no. Everything is like before
	Half                           // Windows said no, and some changes stay
	NotKnown                       // Windows doesn't say something that Oopsdex has to know first
	OtherWay                       // Windows asks in a way that Oopsdex doesn't know
	WrongUser                      // somebody else answered the try
)

var errNotThere = errors.New("the user isn't there")

// Waiter waits for the answer of a try.
type Waiter func(try, by, desk string) (answered bool)

// Apply is the work of the second process.
func Apply(s System, text string, wait Waiter) Code {
	r, err := ReadRequest(text)
	if err != nil {
		return NotUnderstood
	}
	facts, err := s.Facts()
	if err != nil {
		return NotKnown
	}
	if !facts.Elevated {
		return NotElevated
	}
	for i := range r.Changes {
		if code := prepare(s, &r.Changes[i]); code != Done {
			return code
		}
	}
	if code := refuse(s, facts, r); code != Done {
		return code
	}

	// back is what undoes each change that is done.
	var back []Change
	undo := func(code Code) Code {
		for _, c := range slices.Backward(back) {
			if !holds(s, c) && do(s, c) != nil {
				code = Half
			}
		}
		return code
	}
	for i, c := range r.Changes {
		was, err := before(s, c)
		if err != nil {
			return undo(Failed)
		}
		back = append(back, was...)
		if err := do(s, c); err != nil {
			return undo(Failed)
		}
		if i == 0 && r.Try != "" && !wait(r.Try, r.By, facts.Desk) {
			return undo(NotTried)
		}
	}
	return Done
}

// prepare writes the place of a program in the only right way.
func prepare(s System, c *Change) Code {
	if c.Kind != Block || c.Where == 0 {
		return Done // a rule can go away too when its program is gone
	}
	place, ok := s.File(c.Program)
	if !ok || !strings.HasSuffix(strings.ToLower(place), ".exe") {
		return NotThere
	}
	c.Program = place
	return Done
}

// refuse says why these changes aren't possible. It looks at all of them before the first one happens.
func refuse(s System, facts Facts, r Request) Code {
	if facts.Company != "" {
		return Company
	}
	var users []User
	if slices.ContainsFunc(r.Changes, func(c Change) bool { return c.Kind == Administrator || c.Kind == Enabled }) || r.By != "" {
		var err error
		if users, err = s.Users(); err != nil {
			return NotKnown
		}
	}
	for _, c := range r.Changes {
		var code Code
		switch c.Kind {
		case Number:
			code = refuseNumber(facts, r, c)
		case Administrator, Enabled:
			code = refuseUser(facts, users, r, c)
		case Block:
			code = refuseBlock(facts, c)
		case Website:
			if c.On && protectedSite(c.Site) {
				code = Protected
			}
		}
		if code != Done {
			return code
		}
	}
	if r.By != "" && !canChange(find(users, r.By)) {
		return LastOne
	}
	after := slices.Clone(users)
	for _, c := range r.Changes {
		if u := find(after, c.User); u != nil {
			switch c.Kind {
			case Administrator:
				u.Administrator = c.On
			case Enabled:
				u.Enabled = c.On
			}
		}
	}
	if len(users) > 0 && !slices.ContainsFunc(after, func(u User) bool { return canChange(&u) }) {
		return LastOne
	}
	return Done
}

func refuseNumber(facts Facts, r Request, c Change) Code {
	switch {
	case c.Setting == Asks && (facts.AsksOff || facts.AsksOther):
		return OtherWay
	case c.Setting == Asks && withPassword(c.Number) && r.Try == "":
		return NotTried // nobody has shown that there is a password
	case c.Setting == Remote && facts.Outside && c.Number != nil && *c.Number != 0:
		return OnlyOutside
	}
	return Done
}

// withPassword says whether Windows asks an administrator for the password. 3 is the same as 1, only without a dark screen.
func withPassword(n *uint32) bool { return n != nil && (*n == AsksPassword || *n == 3) }

func refuseUser(facts Facts, users []User, r Request, c Change) Code {
	u := find(users, c.User)
	switch {
	case u == nil:
		return NotThere
	case u.BuiltIn:
		return Protected
	case c.On:
		return Done
	}
	// Who sits here only stops being an administrator if somebody else has just shown that they can sign in as one.
	guided := c.Kind == Administrator && r.Try != "" && r.By != "" && r.By != c.User
	if (c.User == facts.Desk || c.User == facts.Me) && !guided {
		return Yourself
	}
	return Done
}

func refuseBlock(facts Facts, c Change) Code {
	if c.Where != 0 && protected(facts, c.Program) {
		return Protected
	}
	return Done
}

// protected says whether Windows, the protection of this computer or Oopsdex needs a program. Without the internet, they
// would get no updates any more.
func protected(facts Facts, program string) bool {
	for _, folder := range append([]string{facts.Windows}, facts.Programs...) {
		if folder != "" && within(program, folder) {
			return true
		}
	}
	return false
}

func within(file, folder string) bool {
	file, folder = strings.ToLower(file), strings.ToLower(strings.TrimRight(folder, `\`))
	return file == folder || strings.HasPrefix(file, folder+`\`)
}

// canChange says whether somebody can sign in as this user and change everything.
func canChange(u *User) bool { return u != nil && u.Administrator && u.Enabled && !u.Locked }

func find(users []User, sid string) *User {
	if i := slices.IndexFunc(users, func(u User) bool { return u.SID == sid }); i >= 0 {
		return &users[i]
	}
	return nil
}

// before gives the changes that bring back what is there now.
func before(s System, c Change) ([]Change, error) {
	switch c.Kind {
	case Number:
		n, err := s.Number(c.Setting)
		return []Change{{Kind: Number, Setting: c.Setting, Number: n}}, err
	case WrongTries:
		t, err := s.Tries()
		return []Change{{Kind: WrongTries, Tries: &t}}, err
	case Administrator, Enabled:
		users, err := s.Users()
		if err != nil {
			return nil, err
		}
		u := find(users, c.User)
		if u == nil {
			return nil, errNotThere
		}
		on := u.Administrator
		if c.Kind == Enabled {
			on = u.Enabled
		}
		return []Change{{Kind: c.Kind, User: c.User, On: on}}, nil
	case Website:
		hosts, err := s.Hosts()
		_, whole := blockedSites(hosts)
		return []Change{{Kind: Website, Site: c.Site, On: whole[c.Site]}}, err
	}
	rules, err := s.Rules()
	return []Change{{Kind: Block, Program: c.Program, Side: c.Side, Where: blockedBy(rules, c.Program, c.Side)}}, err
}

// blockedBy gives the networks where a rule of Oopsdex blocks this program.
func blockedBy(rules []Rule, program string, side Side) (where int) {
	for _, r := range rules {
		if r.Group == Group && r.On && r.Block && r.Side == side && strings.EqualFold(r.Program, program) {
			where |= r.Networks
		}
	}
	return where
}

func do(s System, c Change) error {
	switch c.Kind {
	case Number:
		return s.SetNumber(c.Setting, c.Number)
	case WrongTries:
		return s.SetTries(*c.Tries)
	case Administrator:
		return s.SetAdministrator(c.User, c.On)
	case Enabled:
		return s.SetEnabled(c.User, c.On)
	case Website:
		hosts, err := s.Hosts()
		if err != nil {
			return err
		}
		return s.SetHosts(withSite(hosts, c.Site, c.On))
	}
	rules, err := s.Rules()
	if err != nil {
		return err
	}
	for _, r := range rules {
		if sameRule(r, c) {
			if err := s.RemoveRule(r.Name); err != nil {
				return err
			}
		}
	}
	if c.Where == 0 {
		return nil
	}
	return s.AddRule(Rule{Name: ruleName(rules, c), Group: Group, Program: c.Program, Side: c.Side, Block: true, On: true, Networks: c.Where})
}

// ruleName finds a name that no other rule has: Windows takes away a rule by its name.
func ruleName(rules []Rule, c Change) string {
	base := "Oopsdex blocks " + baseName(c.Program) + map[Side]string{Out: " (out)", In: " (in)"}[c.Side]
	name := base
	for n := 2; slices.ContainsFunc(rules, func(r Rule) bool { return strings.EqualFold(r.Name, name) && !sameRule(r, c) }); n++ {
		name = fmt.Sprintf("%s %d", base, n)
	}
	return name
}

// sameRule says whether Oopsdex made this rule for the same program and side.
func sameRule(r Rule, c Change) bool {
	return r.Group == Group && r.Side == c.Side && strings.EqualFold(r.Program, c.Program)
}

func baseName(program string) string { return program[strings.LastIndexAny(program, `\/`)+1:] }
