// Package guard looks for signs of malware that steals passwords and keys: in the programs that
// start by themselves with the computer, in the packages of a project that run something when they are
// installed, in the extensions of the editor, in the open connections, and in a program that somebody
// wants to start. It only reads, and sends nothing.
//
// It isn't an antivirus program. It knows no viruses, only what they typically do.
package guard

import (
	"path"
	"slices"
	"strings"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

// Start is a program that starts by itself, with the computer or when somebody logs in.
type Start struct {
	Name    string // like "OneDrive"
	Command string // the whole command
	Program string // the file that is started, if the command says it
	Script  string // the script that Program runs, if it is something like Node.js or Python
	From    string // what starts it, like a file or a place in the Windows registry
	Signed  Signed
	Off     bool // somebody turned it off in the system, so it doesn't start. Its entry is still there

	Way    Way    // how it gets started, if it doesn't start by itself like most of them
	Of     string // the program whose place it takes, or after which it starts
	When   string // when it starts, in whole sentences. "" if From says enough
	Normal bool   // it is the program of Windows for this place
	Usual  string // what Windows itself has in the whole entry, if Windows can't do without it
}

// Signed says whether the maker of a program is confirmed.
type Signed int

const (
	Unknown  Signed = iota // the system has no signatures, or the file couldn't be read
	Unsigned               // nobody signed it, or somebody changed it since then
	Valid
)

// Script is a command that a package runs when it is installed.
type Script struct {
	Package string // like "esbuild"
	Version string
	When    string // like "postinstall"
	Command string
	File    string // its package.json, relative to the project
}

// Finding is something that somebody should look at.
type Finding struct {
	Setting    *Setting
	Start      *Start // one of the five is set
	Script     *Script
	Connection *Connection
	Python     *PythonLine
	Sign       *handbook.Sign // from the handbook. nil if it is one of the signs below
	Why        string         // in one sentence
	Do         string         // what to do now
	Short      string         // the reason in a few words, if it is the place that starts the program
	Hidden     *Hidden        // what the command hides. nil if it hides nothing that Oopsdex can read
}

// Judge says why somebody should look at a program that starts by itself. Most programs have no
// sign at all.
func (s Start) Judge(signs []handbook.Sign) []Finding {
	var out []Finding
	for i := range signs {
		if signs[i].About == handbook.SignStart && signs[i].Finds(s.Command) {
			out = append(out, Finding{Start: &s, Sign: &signs[i], Why: signs[i].Why, Do: signs[i].Do})
		}
	}
	more, hidden := findHidden(s.Command, handbook.SignStart, signs)
	for _, sign := range more {
		if !hasSign(out, sign) {
			out = append(out, Finding{Start: &s, Sign: sign, Why: sign.Why, Do: sign.Do})
		}
	}
	for i := range out {
		out[i].Hidden = hidden
	}
	if len(out) > 0 {
		if s.Way != WayItself {
			for i := range out {
				out[i].Do += "\n\n" + doOtherPlace
				if s.mustStay() {
					out[i].Do += " " + s.doRepair()
				}
			}
		}
		return out // the clearest reason is enough
	}
	short, way := s.judgeWay()
	switch place := placeOf(s.Program); {
	case place == placeTemporary:
		out = append(out, Finding{Start: &s, Do: doUnknown,
			Why: "It starts from a folder for temporary files. Installed programs are normally not in this folder, but malware often is."})
	case place == placeDownloads:
		out = append(out, Finding{Start: &s, Do: doUnknown,
			Why: "It starts from your downloads. Installed programs are normally not in this folder."})
	case placeOf(s.Script) == placeTemporary:
		out = append(out, Finding{Start: &s, Do: doUnknownScript,
			Why: "It runs a script from a folder for temporary files. Installed programs normally have no scripts in this folder, but malware often does."})
	case placeOf(s.Script) == placeDownloads:
		out = append(out, Finding{Start: &s, Do: doUnknownScript,
			Why: "It runs a script from your downloads. Installed programs normally have no scripts in this folder."})
	case place == placeUser && s.Signed == Unsigned:
		out = append(out, Finding{Start: &s, Do: doUnknown,
			Why: "Nobody signed it, so its maker isn't confirmed, and it is in a folder where every program can put files. Small tools and your own programs can be like this too."})
	case way != "":
		out = append(out, Finding{Start: &s, Why: way, Short: short})
	}
	if s.Way != WayItself {
		for i := range out {
			out[i].Do = numbered(placeSteps(s))
		}
	}
	return out
}

// To know that they started it themselves is not enough: most people start such malware themselves,
// because it looks like a game or a tool.
const doUnknown = "Did you get it from the website of its maker? Then it is probably normal. " + scanFirst

const doUnknownScript = "Did you write this script yourself, or get it from the website of its maker? Then it is probably normal. " + scanFirst

type place int

const (
	placeOther place = iota
	placeUser        // a folder of the user, where no administrator is needed to put a file
	placeTemporary
	placeDownloads
)

// placeOf says in which kind of folder a program is. The path can be from any system.
func placeOf(program string) place {
	p := strings.ToLower(strings.ReplaceAll(program, `\`, "/"))
	has := func(parts ...string) bool {
		for _, part := range parts {
			if strings.Contains(p, part) {
				return true
			}
		}
		return false
	}
	starts := func(starts ...string) bool {
		for _, s := range starts {
			if strings.HasPrefix(p, s) {
				return true
			}
		}
		return false
	}
	switch {
	case p == "":
		return placeOther
	case has("/apptranslocation/"): // macOS shows an app there that somebody starts from the downloads
		return placeDownloads
	case has("/appdata/local/temp/", ":/windows/temp/", ":/temp/"), starts("/tmp/", "/private/tmp/", "/var/tmp/", "/dev/shm/", "/private/var/folders/", "/var/folders/"):
		return placeTemporary
	case has("/users/", "/home/") && has("/downloads/"):
		return placeDownloads
	case has(":/users/", ":/programdata/"), starts("/users/", "/home/", "/root/"):
		return placeUser
	}
	return placeOther
}

// Judge says why somebody should look at a script of a package.
func (s Script) Judge(signs []handbook.Sign) []Finding {
	var out []Finding
	for i := range signs {
		if signs[i].About == handbook.SignInstall && signs[i].Finds(s.Command) {
			out = append(out, Finding{Script: &s, Sign: &signs[i], Why: signs[i].Why, Do: signs[i].Do})
		}
	}
	more, hidden := findHidden(s.Command, handbook.SignInstall, signs)
	for _, sign := range more {
		if !hasSign(out, sign) {
			out = append(out, Finding{Script: &s, Sign: sign, Why: sign.Why, Do: sign.Do})
		}
	}
	for i := range out {
		out[i].Hidden = hidden
	}
	return out
}

func hasSign(found []Finding, sign *handbook.Sign) bool {
	return slices.ContainsFunc(found, func(f Finding) bool { return f.Sign.ID == sign.ID })
}

// baseName is the name of a program without its folder, for a path from any system.
func baseName(program string) string { return path.Base(strings.ReplaceAll(program, `\`, "/")) }
