package cli

import (
	"io"
	"regexp"
	"strings"

	"github.com/ultradevx/oopsdex/internal/dashboard"
)

// shortHelp is what "oopsdex help" prints: every command once. "oopsdex help --all" prints
// usage, with every option.
const shortHelp = `Oopsdex finds security problems in your code and signs of malware on your
computer. It explains errors, and how to fix them.

Security
  oopsdex check [folder]       security problems and passwords in your code
  oopsdex check <file>...      only in these files
  oopsdex check --staged       only what is staged for the next commit
  oopsdex packages [folder]    packages with known security problems
  oopsdex watch [folder]       the outside addresses in your code

Your computer
  oopsdex guard [folder]       signs of malware in what starts by itself, and
                               in the npm packages
  oopsdex guard --scan         look at your downloads and programs, together
                               with your antivirus program
  oopsdex guard --file <file>  look at a program before you start it
  oopsdex guard --quarantine <file>
                               move a file away, so it can't start. You can
                               bring it back
  oopsdex guard --opened       you already opened malware: what to do now
  oopsdex guard --protection   are your antivirus program, firewall and
                               updates on? With steps
  oopsdex ports                programs that wait for a connection, like your
                               web server. Stop, pause or open one with a key
  oopsdex scam "<message>"     is this message a scam? --clipboard takes what
                               you copied
  oopsdex malware <name>       what the name from your antivirus program means

Errors
  oopsdex explain <file>       explain the errors in a log
  oopsdex explain "<error>"    explain an error, or search with a few words
  oopsdex explain --clipboard  explain the error you copied
  oopsdex explain              explain the last command that failed. It needs:
                               oopsdex hook
  oopsdex cause <file>         the error in a long log that made the rest fail
  oopsdex run -- <command>     run a command, and explain why it fails
  oopsdex run --watch -- <command>
                               the same, and again after each change here
  oopsdex redact <file>        a log without passwords and personal data

Your project
  oopsdex doctor [folder]      code, logs, packages, versions and services in a
                               few lines
  oopsdex dashboard [folder]   security problems and errors in one screen
  oopsdex changes [folder]     what an update of your framework changes,
                               without an error

Handbook
  oopsdex list [stack]         all entries, like: oopsdex list laravel
  oopsdex show <id>            one entry, with its cause and fix

More
  oopsdex                      the start screen: paste an error, or a menu
  oopsdex status               are GitHub, npm and other services down?
  oopsdex mcp                  let AI tools use the handbook
  oopsdex lsp                  let your editor show security problems
  oopsdex update               is there a newer version? --install installs it

The help for one command, like check: oopsdex help check
Everything on one page: oopsdex help --all
`

var usageOf = regexp.MustCompile(`^  (?:<command> .*)?oopsdex ([a-z]+)`)

// commandHelp returns the part of usage about one command, or "" if there is none.
func commandHelp(cmd string) string {
	var about, codes []string
	mine, exitCodes := false, false
	for _, l := range strings.Split(usage, "\n") {
		switch m := usageOf.FindStringSubmatch(l); {
		case strings.HasPrefix(l, "Exit codes:"):
			exitCodes, mine = true, false
		case exitCodes && !strings.HasPrefix(l, "      "):
			mine = strings.HasPrefix(l, "  "+cmd+" ")
		case exitCodes: // the next line of the same one
		case m != nil:
			mine = m[1] == cmd
		case !strings.HasPrefix(l, "      "):
			mine = false
		}
		if mine && exitCodes {
			codes = append(codes, l)
		} else if mine {
			about = append(about, l)
		}
	}
	if len(about) == 0 {
		return ""
	}
	text := "Usage:\n" + strings.Join(about, "\n") + "\n"
	if len(codes) > 0 {
		text += "\nExit codes:\n" + strings.Join(codes, "\n") + "\n"
	}
	return text + "\nEverything on one page: oopsdex help --all\n"
}

// printHelp prints one of the texts above. In a terminal it is laid out for the width of the window.
func printHelp(w io.Writer, text string) {
	if !dashboard.OnTerminal(w) {
		io.WriteString(w, text)
		return
	}
	lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	left := 0
	for _, l := range lines {
		if words, ok := strings.CutPrefix(l, "  "); ok && words[0] != ' ' {
			if command, _, more := strings.Cut(words, "  "); more {
				left = max(left, len(command))
			}
		}
	}
	var rows []dashboard.Column
	flush := func() {
		dashboard.Columns(w, left, rows)
		rows = nil
	}
	for i := 0; i < len(lines); i++ {
		l := lines[i]
		words := strings.TrimLeft(l, " ")
		switch {
		case words == "":
			flush()
			io.WriteString(w, "\n")
		case len(l)-len(words) > 2 && len(rows) > 0: // it goes on with the row before
			last := &rows[len(rows)-1]
			space := " "
			if strings.HasPrefix(words, "with --") { // other exit codes, for an option
				space = "\n"
			}
			last.Right = strings.TrimSpace(last.Right + space + words)
		case len(l) > len(words): // a command or its name, and what it does
			left, right, _ := strings.Cut(words, "  ")
			rows = append(rows, dashboard.Column{Left: left, Right: strings.TrimSpace(right)})
		case i+1 < len(lines) && strings.HasPrefix(lines[i+1], "  "):
			flush()
			dashboard.Title(w, dashboard.Calm, strings.TrimSuffix(l, ":"))
		default: // a sentence can have several lines
			flush()
			for i+1 < len(lines) && lines[i+1] != "" && lines[i+1][0] != ' ' && !strings.HasSuffix(l, ".") && !strings.Contains(l, ": oopsdex ") {
				i++
				l += " " + lines[i]
			}
			at := strings.LastIndex(l, ": oopsdex ")
			if at < 0 {
				dashboard.Quote(w, "", l)
				continue
			}
			dashboard.Dim(w, l[:at+2]+"`"+l[at+2:]+"`")
		}
	}
	flush()
}
