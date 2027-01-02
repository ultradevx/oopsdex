// Package control changes what Windows asks before somebody changes something important, who is an administrator, and
// which programs may use the internet. It also blocks websites, see sites.go.
//
// Oopsdex itself is a normal program without the rights of an administrator. For a change, it starts its own file once
// more, and Windows asks somebody for these rights. That second process gets one argument with a list of changes, checks
// all of them again, does them, and ends. See apply.go. It says how it went only with its exit code. What is true now,
// the first process reads from Windows itself, so the page never says something that isn't so.
//
// Oopsdex never sees a password: Windows asks for it, in its own window.
package control

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// System is a computer. Everybody may read. Only a process with the rights of an administrator can use the functions
// that change something.
type System interface {
	Facts() (Facts, error)
	Number(Setting) (*uint32, error) // nil if Windows has no value there
	SetNumber(Setting, *uint32) error
	Tries() (Tries, error)
	SetTries(Tries) error
	Users() ([]User, error)
	SetAdministrator(sid string, on bool) error
	SetEnabled(sid string, on bool) error
	Networks() ([]Network, error)
	Rules() ([]Rule, error)
	AddRule(Rule) error
	RemoveRule(name string) error
	Hosts() (string, error) // the text of the hosts file
	SetHosts(text string) error
	// File gives the real place of a program, without links and short names. ok is false if it isn't a file here.
	File(program string) (place string, ok bool)
}

// Facts are what decides whether a change is possible at all.
type Facts struct {
	Company   string   // why somebody else decides about this computer, for the middle of a sentence, or ""
	Home      bool     // this Windows can't be controlled with Remote Desktop
	Outside   bool     // somebody uses it through Remote Desktop right now
	Desk      string   // the SID of the user who sits here
	Me        string   // the SID of the user of this process. With the password of somebody else, that is somebody else
	Elevated  bool     // this process has the rights of an administrator
	AsksOff   bool     // Windows never asks for these rights: UAC is off
	AsksOther bool     // it asks in the new way of Windows 11, and not in the one that Oopsdex knows
	Windows   string   // the folder of Windows
	Programs  []string // the folders of programs that Windows needs, see protected
	Firewall  string   // another firewall that is on, or ""
}

// Setting is a number in the registry of Windows.
type Setting string

const (
	// Asks says how Windows asks an administrator before a program gets their rights. 5 is the normal value: yes or no.
	// 1 is the password. https://learn.microsoft.com/windows/security/application-security/application-control/user-account-control/settings-and-configuration
	Asks Setting = "asks"
	// Lock is after how many seconds without the mouse and the keyboard Windows locks the screen. 0 is never.
	// https://learn.microsoft.com/windows/client-management/mdm/policy-csp-localpoliciessecurityoptions
	Lock Setting = "lock"
	// Remote is 1 if nobody can control this computer with Remote Desktop.
	// https://learn.microsoft.com/troubleshoot/windows-server/remote/remote-desktop-cannot-connect-remote-computer
	Remote Setting = "remote"
)

// most is the largest number that Windows knows for a setting.
var most = map[Setting]uint32{Asks: 5, Lock: 599940, Remote: 1}

const (
	AsksNothing  = 0
	AsksPassword = 1
	AsksYesNo    = 5
)

// Tries is what happens after wrong passwords. The times are in seconds.
// https://learn.microsoft.com/windows/win32/api/lmaccess/ns-lmaccess-user_modals_info_3
type Tries struct {
	Most uint32 `json:"most"` // so many, and then nobody can sign in as this user for some time. 0 is no limit
	Wait uint32 `json:"wait"` // this long
	Over uint32 `json:"over"` // after this time, Windows starts to count again
}

const forever = 0xffffffff // until an administrator unlocks the user

func (t Tries) valid() bool {
	const day = 24 * 60 * 60
	return t.Most <= 999 && t.Over <= 70*day && (t.Wait <= 70*day || t.Wait == forever) && (t.Most == 0 || t.Over <= t.Wait)
}

// User is somebody with an account on this computer.
type User struct {
	SID           string
	Name          string
	Full          string // the name that Windows shows, or ""
	Administrator bool
	Enabled       bool
	BuiltIn       bool  // Windows made it, like Guest
	Microsoft     bool  // it is a Microsoft account, so it has a password
	LastSignIn    int64 // in seconds since 1970, or 0 if Windows doesn't say it
	Locked        bool  // after too many wrong passwords
}

// Side is where a connection begins.
type Side string

const (
	Out Side = "out"
	In  Side = "in"
)

// Kinds of networks, like Windows sorts them.
const (
	Work     = 1
	AtHome   = 2
	Outside  = 4
	allKinds = Work | AtHome | Outside
)

// Network is what the firewall does in one kind of network.
type Network struct {
	Kind     int
	Now      bool // this computer is in such a network
	On       bool // the firewall is on
	OutOpen  bool // a program without a rule may talk to the outside
	InOpen   bool // and somebody outside may begin to talk to it
	Policies bool // somebody else decides here, and Windows ignores new rules
}

// Rule is a rule of the firewall for one program.
type Rule struct {
	Name     string
	Group    string
	Program  string
	Side     Side
	Block    bool
	On       bool
	Networks int
	Partly   bool // it is only for some addresses or ports
}

// Group is the group of the rules that Oopsdex makes. Windows shows it too.
const Group = "Oopsdex"

// Change is one change. Only the fields of its kind count.
type Change struct {
	Kind    Kind    `json:"kind"`
	Setting Setting `json:"setting,omitempty"`
	Number  *uint32 `json:"number,omitempty"` // nil takes the value away
	Tries   *Tries  `json:"tries,omitempty"`
	User    string  `json:"user,omitempty"` // a SID
	On      bool    `json:"on,omitempty"`
	Program string  `json:"program,omitempty"`
	Side    Side    `json:"side,omitempty"`
	Where   int     `json:"where,omitempty"` // the kinds of networks where the program is blocked. 0 takes the rule away
	Site    string  `json:"site,omitempty"`  // like "youtube.com"
}

// Kind is a kind of a change.
type Kind string

const (
	Number        Kind = "number"        // a Setting
	WrongTries    Kind = "tries"         // Tries
	Administrator Kind = "administrator" // User is one, or isn't
	Enabled       Kind = "enabled"       // User can sign in, or can't
	Block         Kind = "block"         // Program, on one Side
	Website       Kind = "website"       // Site is blocked, or isn't
)

// thing says what a change is about. Two changes of the same thing don't go together.
func (c Change) thing() string {
	switch c.Kind {
	case Number:
		return string(c.Setting)
	case Administrator, Enabled:
		return string(c.Kind) + " " + c.User
	case Block:
		return "block " + string(c.Side) + " " + strings.ToLower(c.Program)
	case Website:
		return "website " + c.Site
	}
	return string(c.Kind)
}

// valid says whether a change has the right form. Whether it is a good idea depends on the computer, see refuse.
func (c Change) valid() bool {
	only := c // without the fields that belong to this kind, nothing may be left
	only.Kind = ""
	switch c.Kind {
	case Number:
		max, known := most[c.Setting]
		if !known || c.Number != nil && *c.Number > max {
			return false
		}
		only.Setting, only.Number = "", nil
	case WrongTries:
		if c.Tries == nil || !c.Tries.valid() {
			return false
		}
		only.Tries = nil
	case Administrator, Enabled:
		if !strings.HasPrefix(c.User, "S-1-") || len(c.User) > 184 || strings.Trim(c.User[2:], "0123456789-") != "" {
			return false
		}
		only.User, only.On = "", false
	case Block:
		if c.Side != In && c.Side != Out || c.Where < 0 || c.Where > allKinds || c.Program == "" || len(c.Program) > 1000 || strings.ContainsAny(c.Program, "\x00\r\n") {
			return false
		}
		only.Program, only.Side, only.Where = "", "", 0
	case Website:
		if !validSite(c.Site) {
			return false
		}
		only.Site, only.On = "", false
	default:
		return false
	}
	return only == Change{}
}

// Request is what the second process gets.
type Request struct {
	Changes []Change `json:"changes"`
	// Try is the name of a try, or "". Then the first change is that Windows asks for the password. Before anything else
	// happens, somebody has to answer this question once. If that doesn't work, everything stays like it was: maybe
	// nobody knows the password, or there is none.
	Try string `json:"try,omitempty"`
	// By is the SID of the administrator who has to answer it, or "" for each one.
	By string `json:"by,omitempty"`
}

const (
	mostChanges = 200
	mostText    = 30000 // Windows takes 32767 letters
)

// Text makes the argument.
func (r Request) Text() string {
	data, _ := json.Marshal(r)
	return string(data)
}

// ReadRequest reads the argument. It takes nothing that Oopsdex doesn't write itself.
func ReadRequest(text string) (r Request, err error) {
	if len(text) > mostText {
		return r, errors.New("too long")
	}
	in := json.NewDecoder(strings.NewReader(text))
	in.DisallowUnknownFields()
	if err := in.Decode(&r); err != nil {
		return r, err
	}
	if in.More() || len(r.Changes) == 0 || len(r.Changes) > mostChanges {
		return r, errors.New("it isn't one list of changes")
	}
	things := map[string]bool{}
	for _, c := range r.Changes {
		if !c.valid() {
			return r, fmt.Errorf("nobody knows the change %+v", c)
		}
		if things[c.thing()] {
			return r, fmt.Errorf("two changes of %s", c.thing())
		}
		things[c.thing()] = true
	}
	first := r.Changes[0]
	switch {
	case r.Try == "" && r.By != "", r.Try != "" && !validTry(r.Try):
		return r, errors.New("nobody knows this try")
	case r.Try != "" && !(first.Kind == Number && first.Setting == Asks && withPassword(first.Number)):
		return r, errors.New("a try is only for the password")
	}
	return r, nil
}

func validTry(name string) bool {
	return len(name) == 32 && strings.Trim(name, "0123456789abcdef") == ""
}
