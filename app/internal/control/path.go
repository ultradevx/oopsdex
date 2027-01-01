package control

import (
	"slices"
	"strings"
)

// UserPath is the PATH of this user: the folders where Windows looks for a program that somebody types in a terminal.
// Every program may change it, and Windows can't ask for a password there. So Oopsdex keeps the old one.
type UserPath struct {
	There bool   `json:"there,omitempty"` // Windows has a value
	Plain bool   `json:"plain,omitempty"` // it is a text without places like %USERPROFILE%
	Text  string `json:"text,omitempty"`
}

// Paths reads and writes it. Nobody needs the rights of an administrator for that.
type Paths struct {
	Read  func() (UserPath, error)
	Write func(UserPath) error
	Own   string // the folder of Oopsdex's own program for the terminal. The installer adds it, so nobody has to look at that
}

type pathKept struct {
	On   bool     `json:"on,omitempty"`   // somebody wants to know when it changes
	Kept UserPath `json:"kept,omitzero"`  // the last one that somebody knows
	Told string   `json:"told,omitempty"` // the last one with a notification
}

// pathChange says which folders are new, and which ones are gone.
func pathChange(before, now UserPath, own string) (added, gone []string) {
	list := func(p UserPath) (out []string) {
		for _, one := range strings.Split(p.Text, ";") {
			if one = strings.Trim(one, `" `); one != "" && !sameFolder(one, own) {
				out = append(out, one)
			}
		}
		return out
	}
	was, is := list(before), list(now)
	missing := func(from, in []string) (out []string) {
		for _, one := range from {
			if !slices.ContainsFunc(in, func(o string) bool { return sameFolder(o, one) }) && !slices.Contains(out, one) {
				out = append(out, one)
			}
		}
		return out
	}
	return missing(is, was), missing(was, is)
}

func sameFolder(a, b string) bool {
	return b != "" && strings.EqualFold(strings.TrimRight(a, `\`), strings.TrimRight(b, `\`))
}

// reordered says whether another folder is at the beginning now. Windows takes the first program that it finds, so the order
// counts too.
func reordered(before, now UserPath, own string) bool {
	added, gone := pathChange(before, now, own)
	if len(added)+len(gone) > 0 {
		return false
	}
	list := func(p UserPath) (out []string) {
		for _, one := range strings.Split(strings.ToLower(p.Text), ";") {
			if one = strings.TrimRight(strings.Trim(one, `" `), `\`); one != "" && !sameFolder(one, own) {
				out = append(out, one)
			}
		}
		return slices.Compact(out)
	}
	return !slices.Equal(list(before), list(now))
}
