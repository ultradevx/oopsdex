// Package cli holds the commands of oopsdex: it reads the arguments, calls the
// package that does the work and prints the result.
package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode"

	"github.com/ultradevx/oopsdex/internal/check"
	"github.com/ultradevx/oopsdex/internal/clipboard"
	"github.com/ultradevx/oopsdex/internal/dashboard"
	"github.com/ultradevx/oopsdex/internal/explain"
	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/logs"
	"github.com/ultradevx/oopsdex/internal/news"
	"github.com/ultradevx/oopsdex/internal/outage"
	"github.com/ultradevx/oopsdex/internal/packages"
	"github.com/ultradevx/oopsdex/internal/project"
	"github.com/ultradevx/oopsdex/internal/update"
	"github.com/ultradevx/oopsdex/internal/versions"
	"github.com/ultradevx/oopsdex/internal/watch"
)

const usage = `Oopsdex finds security problems in your code and signs of malware on your
computer. It explains errors, and how to fix them.

Usage:
  oopsdex                          open the start screen: paste an error, or
                                   choose from a menu
  oopsdex check [folder]           find possible security problems and
                                   passwords in your code
  oopsdex check <file>...          only these files or folders, like in a hook
                                   before a commit
  oopsdex check --online           also old versions of PHP, Node.js,
                                   PostgreSQL and others. It downloads our list
                                   of news, and sends nothing
  oopsdex check --look             look through the problems with the arrow
                                   keys, open the file in your editor, and copy
                                   the fix. If you typed the command yourself,
                                   Enter does that too after the result
  oopsdex check --no-cache         check every file again. Otherwise, unchanged
                                   files are not checked twice
  oopsdex check --exclude <pattern>
                                   leave out files and folders, like --exclude
                                   "examples/**". Give it once for each
                                   pattern. watch and dashboard have it too
  oopsdex check --plugin <file.wasm>
                                   also run a check that somebody wrote as a
                                   program. It runs in a sandbox. Give it once
                                   for each plugin
  oopsdex check --since <branch>   only problems on lines that are new or
                                   changed since your branch left that one,
                                   like --since main
  oopsdex check --staged [folder]  only the files that are staged for the next
                                   commit in Git, as they are staged
  oopsdex check --fix [folder]     also fix the problems whose fix is always
                                   right, like a certificate check that is off.
                                   It changes only files that Git has as they
                                   are, so you can undo it. --force changes the
                                   others too. --dry-run only shows the changes
  oopsdex check --sarif > results.sarif
                                   the same problems as SARIF, for the security
                                   tab of GitHub, for GitLab and for editors
  oopsdex guard [folder]           signs of malware that steals passwords and
                                   keys: in the programs that start by
                                   themselves, in the install scripts of the
                                   npm packages in this folder, and in the
                                   extensions of your editor. It only reads and
                                   sends nothing, and is no antivirus program
  oopsdex guard --watch            the same, and then look again every few
                                   seconds. It shows only what is new: a
                                   program that starts by itself now, or one
                                   with an open connection in your downloads or
                                   in a temporary folder. Ctrl+C ends it
  oopsdex guard --connections      which programs have an open connection right
                                   now, and to which addresses
  oopsdex guard --ports            which programs wait for a connection, and
                                   whether others in your network can try to
                                   reach them
  oopsdex ports                    the same as a list that stays up to date.
                                   With the arrow keys you choose one, and with
                                   a key you stop it, pause it, open it in the
                                   browser or copy its address. It always says
                                   first what happens. --look shows the list
                                   where Oopsdex can't see who started it
  oopsdex ports 3000               all about the program at this port: where it
                                   runs, since when, and who can reach it
  oopsdex ports --stop 3000        end the program at this port. It asks first.
                                   --yes answers with yes, --pid <number> says
                                   which one if more than one waits there, and
                                   --force ends it by force if it doesn't end
                                   when asked
  oopsdex ports --pause 3000       freeze it. It keeps its port, and whoever
                                   asks it for something waits. Not on Windows
  oopsdex ports --resume 3000      let it go on
  oopsdex guard --trust <name>     you know this one: leave it out until it
                                   changes
  oopsdex guard --trust-folder <folder>
                                   your own code: no warning there only because
                                   nobody signed a program. --trusted-folders
                                   shows them, --untrust-folder takes one out
  oopsdex guard --file <program>   look at a program before you start it: what
                                   it is, who made it, where it came from, and
                                   which malware your antivirus program finds
                                   in it. It never starts the file
  oopsdex guard --scan             look at the places where malware mostly is:
                                   programs that start by themselves or run
                                   now, your downloads, your desktop, and the
                                   extensions of your editor. Your antivirus
                                   program looks at each file too. It only
                                   reads. Ctrl+C stops it
  oopsdex guard --scan <file or folder>
                                   look at this file, or at everything in this
                                   folder
  oopsdex guard --quarantine <file>
                                   move this one file away, so it can't start
                                   any more. It asks first. --yes answers the
                                   question
  oopsdex guard --quarantine       list the files that you moved away
  oopsdex guard --restore <id>     bring one back to its place. It never
                                   overwrites another file
  oopsdex guard --opened <kind>    you already opened malware: what to do now,
                                   step by step. The kind is like stealer or
                                   ransomware, or the name that your antivirus
                                   program shows. Without it, you see all kinds
  oopsdex guard --protection       is the antivirus program of this computer on
                                   and new? And the firewall, the updates, the
                                   disk encryption and the login? It only
                                   looks, and shows step by step how to turn on
                                   what is off
  oopsdex guard --protection firewall
                                   only this one, always with its steps
  oopsdex watch [folder]           list the outside addresses in your code
  oopsdex watch --exclude <pattern>
                                   leave out files and folders, like in check
  oopsdex watch -- <command>       start your app and show which ones it
                                   contacts
  oopsdex watch --docker <container>
                                   wait for new errors in the log of a Docker
                                   container, and explain each one once. Ctrl+C
                                   ends it
  oopsdex explain <file>...        explain the errors in one or more logs
  oopsdex explain "<error text>"   explain an error you paste, or search with a
                                   few words
  oopsdex explain --clipboard      explain the error you copied
  oopsdex explain                  explain the last command that failed, with
                                   the hook below. Without it, paste the error
  <command> 2>&1 | oopsdex explain explain what a command prints
  oopsdex explain --follow <file>  wait for new errors in the log of a running
                                   app, and explain each one once. Ctrl+C ends
                                   it
  oopsdex cause <file>             name the first real error in a long log: the
                                   one that made the rest fail. For the log of
                                   a CI job, a build or a server
  <command> 2>&1 | oopsdex cause   the same for what a command prints.
                                   --clipboard reads the text you copied
  oopsdex run [--json] [--log <file>] -- <command>
                                   run a command as usual, and explain its
                                   errors if it fails, like:
                                   oopsdex run -- npm run build
                                   --log also explains the errors that the
                                   command added to this log, like
                                   storage/logs/laravel.log
  oopsdex run --watch -- <command> run it again after each change in this
                                   folder, like:
                                   oopsdex run --watch -- npm test
                                   Ctrl+C ends it
  oopsdex scam "<message>"         is this email, SMS or chat message a scam?
                                   It shows the tricks in it, and where the
                                   links really go. It opens none of them, and
                                   sends nothing
  oopsdex scam --clipboard         the same for the message you copied. Or give
                                   a file with it
  oopsdex malware <name>           what the name means that your antivirus
                                   program shows, like:
                                   oopsdex malware "Trojan:Win32/Wacatac.B!ml"
  oopsdex redact <file>            the log without passwords, keys, emails and
                                   public IP addresses, to share it. --output
                                   safe.log writes a file. --keep
                                   ips,emails,users leaves those in
  oopsdex doctor [folder]          one line for each thing Oopsdex knows: code,
                                   logs, packages, versions, services.
                                   --offline leaves out what needs internet.
                                   --markdown prints a table for a GitHub job
                                   summary
  oopsdex dashboard [folder]       security problems and errors in one terminal
                                   screen
  oopsdex dashboard --app 8000     also the requests to your app on this port
  oopsdex changes [folder]         what works differently after an update of
                                   your framework, without an error. For the
                                   versions in your project, with the lines to
                                   look at, and it sends nothing
  oopsdex list [stack] [--json]    list everything in the handbook
  oopsdex show <id> [--open]       show one handbook entry. --open also opens
                                   its page on the website, and prints the
                                   address if no browser opens
  oopsdex mcp [folder]             let AI tools like Claude Code, Codex or
                                   Cursor use the handbook and the security
                                   check. The README says how. --computer also
                                   lets them look at this computer
  oopsdex lsp                      let editors like Neovim, Helix or Emacs show
                                   the security checks while you write.
                                   docs/editors.md says how
  oopsdex update                   is there a newer version? (needs internet)
  oopsdex update --install         download it, check it with checksums.txt,
                                   and replace this program
  oopsdex completion <shell>       complete commands with the Tab key in bash,
                                   zsh, fish or powershell. The README says how
  oopsdex hook <shell>             remember what the last failed command
                                   printed, for oopsdex explain, in bash, zsh
                                   or fish. The README says how

Packages with known security problems (needs internet):
  oopsdex packages [folder]        ask OSV.dev about the packages your project
                                   installs, and Packagist about the PHP ones.
                                   It sends their names and versions, and
                                   nothing else
  oopsdex packages --offline-db <file>
                                   use a file instead, and send nothing
  oopsdex packages --download-db <file> [folder]
                                   download that file, or update it. With a
                                   folder, only what this project needs

Outage check (needs internet):
  oopsdex status                   check every service Oopsdex knows
  oopsdex scan [folder]            check the services a project uses
  oopsdex serve [folder]           the same as a web page at
                                   http://localhost:8080

Options:
  --json                           print the result of explain, cause, check,
                                   watch, packages, doctor, changes, guard,
                                   ports, scam, malware, list or show as JSON.
                                   run prints it to standard error, after the
                                   output of the command, and only if that
                                   fails
  --version, --help

Exit codes:
  explain   0 = explained, 1 = no known error found
  cause     0 = found it, 1 = nothing in the log failed
  run       the exit code of the command
  scam      0 = no sign found, 1 = there is a sign of a scam
  malware   0 = explained, 1 = Oopsdex doesn't know the name
  redact    0 = done
  doctor    0 = no problem (warnings are fine), 1 = a problem
  check     0 = nothing found, 1 = possible problems found (with --fix: left
            after it)
  watch     0 = fine, 1 = there is an address that you should look at
            with a command: the exit code of the command, if it fails
            with --docker: 0 = explained, 1 = no known error found
  changes   0 = done
  guard     0 = no sign found, 1 = there is something to look at
            with --file: 0 = nothing found, 1 = malware, a reason to be
            careful, or not scanned by an antivirus program
            with --scan: the same, for all files together
            with --quarantine or --restore: 0 = done, 1 = you answered no
            with --protection: 0 = all of it is on, 1 = something is off or
            old, or Oopsdex can't see it
            with --opened, --watch, --connections, --ports or --trust: 0 = done
  ports     0 = done, 1 = nobody waits at this port, you answered no, or it
            didn't work
  packages  0 = nothing found, 1 = known security problems found
  scan      0 = fine, 1 = a service is down
  update    0 = you have the newest version, 1 = there is a newer one
            with --install: 0 = you have the newest version now
  all       2 = something went wrong
`

const (
	exitOK      = 0
	exitNothing = 1 // explain found no known error, cause no error at all, or malware no such name
	exitProblem = 1 // check, watch, guard or packages found something to look at, scan a service that is down, or update a newer version
	exitFailure = 2
)

// logPause is how long a followed log rests before it's read again. run --watch looks for
// changed files as often.
const logPause = 500 * time.Millisecond

// App is the whole program. What it needs from outside is a field, so tests can
// run it without a terminal.
type App struct {
	Handbook   fs.FS                                    // contains the handbook/ folder
	Program    update.Program                           // this copy of Oopsdex
	Releases   string                                   // the address that leads to the newest release
	Advisories packages.Sources                         // who knows the security problems of packages
	News       string                                   // the address of the news about versions
	Wait       func() bool                              // called by explain --follow, run --watch and guard --watch until it returns false. nil = a moment, until Ctrl+C
	Status     func([]outage.Detection) []outage.Result // asks if services are down, for doctor. nil = their status pages
	Copied     func() (string, error)                   // the text in the clipboard, for --clipboard. nil = the clipboard of this system
	Browse     func(string) error                       // opens an address in the browser, for show --open. nil = the browser of this system
	Computer   *Computer                                // what guard looks at. nil = this computer
	Stdin      io.Reader
	Stdout     io.Writer
	Stderr     io.Writer

	startScreen bool // somebody chose the command there, see start
}

// Run runs one command and returns the exit code.
func (a App) Run(args []string) int {
	stdin, stdout, stderr := a.Stdin, a.Stdout, a.Stderr
	fail := func(err error) int {
		printError(stderr, err)
		return exitFailure
	}
	if len(args) == 0 {
		return a.start()
	}
	cmd, args := args[0], args[1:]
	own := args // without the command after "watch --" or "run --", which can have its own --help
	if i := slices.Index(args, "--"); (cmd == "watch" || cmd == "run") && i >= 0 {
		own = args[:i]
	}
	if cmd == "__complete" { // its arguments are only what somebody typed so far
		own = nil
	}
	about := ""
	if slices.Contains(own, "--help") || slices.Contains(own, "-h") {
		about, cmd = cmd, "help"
	}

	// The others print what a program prints, or something for a program.
	if slices.Contains([]string{"help", "--help", "-h", "explain", "cause", "doctor", "check", "packages", "guard", "list", "show", "update", "changes", "status", "scan", "watch", "scam", "malware", "ports"}, cmd) &&
		!slices.Contains(args, "--json") && !slices.Contains(args, "--sarif") && (cmd != "watch" || !slices.Contains(args, "--")) {
		var done func()
		stdout, done = dashboard.Colors(stdout)
		defer done()
	}

	switch cmd {
	case "help", "--help", "-h":
		if about == "" && len(args) > 0 && !strings.HasPrefix(args[0], "-") {
			about = args[0] // like "oopsdex help check"
			if _, ok := commands[about]; !ok {
				names := slices.Sorted(maps.Keys(commands))
				return fail(fmt.Errorf("there is no command called %q. These are all: %s", about, strings.Join(names, ", ")))
			}
		}
		text := commandHelp(about)
		switch {
		case slices.Contains(args, "--all"):
			text = usage
		case text == "":
			text = shortHelp
		}
		printHelp(stdout, text)
		return exitOK

	case "version", "--version":
		fmt.Fprintln(stdout, "oopsdex", a.Program.Version)
		if hint := ageHint(a.Program, time.Now()); hint != "" {
			say(stderr, hint+" Look for a newer version: oopsdex update")
		}
		return exitOK

	case "update":
		code, err := runUpdate(args, a.Program, a.Releases, stdout)
		if err != nil {
			return fail(err)
		}
		return code

	case "packages":
		code, err := runPackages(args, a.Advisories, stdout, stderr)
		if err != nil {
			return fail(err)
		}
		return code

	case "hook":
		code, err := runHook(args, stdout)
		if err != nil {
			return fail(err)
		}
		return code

	case "completion":
		code, err := runCompletion(args, stdout)
		if err != nil {
			return fail(err)
		}
		return code

	case "scam", "malware": // they need nothing about code
		code, err := a.advise(cmd, args, stdin, stdout, stderr)
		if err != nil {
			return fail(err)
		}
		return code

	case "ports": // and it must come at once, so it doesn't read the handbook
		code, err := runPorts(args, a, stdin, stdout, stderr)
		if err != nil {
			return fail(err)
		}
		return code

	case "explain", "cause", "run", "redact", "doctor", "check", "watch", "dashboard", "changes", "guard", "list", "show", "mcp", "lsp", "__complete":
		entries, err := handbook.LoadErrors(a.Handbook)
		if err != nil {
			return fail(err)
		}
		checks, err := handbook.LoadChecks(a.Handbook)
		if err != nil {
			return fail(err)
		}
		services, err := handbook.LoadServices(a.Handbook)
		if err != nil {
			return fail(err)
		}
		changes, err := handbook.LoadChanges(a.Handbook)
		if err != nil {
			return fail(err)
		}
		var code int
		switch cmd {
		case "explain":
			if slices.Contains(args, "--follow") {
				code, err = runFollow(args, entries, a.Wait, stdout, stderr)
			} else {
				code, err = runExplain(args, entries, ageHint(a.Program, time.Now()), a.Copied, stdin, stdout, stderr)
			}
		case "cause":
			code, err = runCause(args, a.Handbook, entries, checks, a.Copied, stdin, stdout, stderr)
		case "run":
			code, err = runRun(args, entries, a.Wait, stdin, stdout, stderr)
		case "redact":
			code, err = runRedact(args, checks, stdin, stdout, stderr)
		case "doctor":
			code, err = runDoctor(args, doctor{entries: entries, checks: checks, services: services, program: a.Program,
				releases: a.Releases, advisories: a.Advisories, news: a.News, status: a.Status}, stdout)
		case "check":
			code, err = runCheck(args, checks, a.News, a.Program.Version, terminalPerson(a), stdout, stderr)
		case "watch":
			if container, ok, wrong := takeContainer(args); wrong != nil {
				err = wrong
			} else if ok {
				code, err = runWatchContainer(container, entries, a.Wait, stdout, stderr)
			} else {
				code, err = runWatch(args, services, stdin, stdout, stderr)
			}
		case "dashboard":
			code, err = runDashboard(args, entries, checks, stdin, stdout)
		case "list":
			code, err = runList(args, entries, checks, services, changes, stdout)
		case "changes":
			code, err = runChanges(args, changes, checks, stdout)
		case "guard":
			var signs []handbook.Sign
			if signs, err = handbook.LoadSigns(a.Handbook); err != nil {
				break
			}
			if task, ok, wrong := takeGuardTask(args); wrong != nil {
				err = wrong
			} else if ok {
				task.signs, task.stdin, task.stdout, task.stderr = signs, stdin, stdout, stderr
				code, err = task.run(a.Computer, a.Handbook, checks)
			} else {
				code, err = runGuard(args, a.Computer, signs, checks, a.Wait, stdout, stderr)
			}
		case "show":
			code, err = runShow(args, entries, checks, services, changes, a.Browse, stdout)
		case "mcp":
			code, err = runMCP(args, a.Program.Version, a.Handbook, entries, checks, services, changes, a.Advisories, a.Computer, stdin, stdout, stderr)
		case "lsp":
			code, err = runLSP(args, a.Program.Version, checks, stdin, stdout, stderr)
		case "__complete":
			var ids []string
			for _, e := range entries {
				ids = append(ids, e.ID)
			}
			for _, c := range checks {
				ids = append(ids, c.ID)
			}
			for _, s := range services {
				ids = append(ids, s.ID)
			}
			for _, c := range changes {
				ids = append(ids, c.ID)
			}
			for _, found := range complete(args, ids) {
				fmt.Fprintln(stdout, found)
			}
		}
		if err != nil {
			return fail(err)
		}
		return code

	case "status":
		results := outage.Check(outage.AllServices())
		dashboard.Title(stdout, dashboard.Calm, "What the services say about themselves right now")
		fmt.Fprintln(stdout)
		printStatus(stdout, results)
		fmt.Fprintln(stdout)
		dashboard.Next(stdout, dashboard.Step{Does: "See only the ones that your project uses", Command: "oopsdex scan"})
		return exitOK

	case "scan":
		folder := "."
		if len(args) > 0 {
			folder = args[0]
		}
		found, err := outage.Scan(folder)
		if err != nil {
			return fail(err)
		}
		if len(found) == 0 {
			dashboard.Title(stdout, dashboard.Calm, "No known services detected in "+printable(folder))
			return exitOK
		}
		dashboard.Title(stdout, dashboard.Calm, "Detected "+plural(len(found), "service")+" in "+printable(folder))
		fmt.Fprintln(stdout)
		if printStatus(stdout, outage.Check(found)) {
			return exitProblem // lets scripts and CI notice a real outage
		}
		return exitOK

	case "serve":
		title, list := "All services", outage.AllServices()
		if len(args) > 0 {
			found, err := outage.Scan(args[0])
			if err != nil {
				return fail(err)
			}
			title, list = "Services used by "+args[0], found
		}
		return fail(outage.Serve(title, list, stdout))
	}

	text := fmt.Sprintf("Unknown command %q.", cmd)
	if near := nearCommand(cmd); near != "" {
		text += fmt.Sprintf(" Did you mean %q?", near)
	}
	out, done := dashboard.Colors(stderr)
	defer done()
	dashboard.Problem(out, text)
	fmt.Fprintln(out)
	printHelp(out, shortHelp)
	return exitFailure
}

// printError says why a command stopped.
func printError(stderr io.Writer, err error) {
	out, done := dashboard.Colors(stderr)
	defer done()
	dashboard.Problem(out, printableError(err))
}

// nearCommand returns the one command that differs from cmd by at most two letters, or ""
// if there is none or more than one. Short words are skipped, because two letters change them too much.
func nearCommand(cmd string) string {
	var matches []string
	best := 3
	for _, name := range slices.Sorted(maps.Keys(commands)) {
		d := editDistance(cmd, name)
		switch {
		case d > 2:
		case d < best:
			matches, best = []string{name}, d
		case d == best:
			matches = append(matches, name)
		}
	}
	if len(matches) != 1 || min(len([]rune(cmd)), len(matches[0])) < 4 {
		return ""
	}
	return matches[0]
}

// editDistance counts the letters that are wrong, missing, extra or swapped with a neighbour.
func editDistance(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	d := make([][]int, len(ra)+1)
	for i := range d {
		d[i] = make([]int, len(rb)+1)
		d[i][0] = i
	}
	for j := range d[0] {
		d[0][j] = j
	}
	for i := 1; i <= len(ra); i++ {
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			d[i][j] = min(d[i-1][j]+1, d[i][j-1]+1, d[i-1][j-1]+cost)
			if i > 1 && j > 1 && ra[i-1] == rb[j-2] && ra[i-2] == rb[j-1] {
				d[i][j] = min(d[i][j], d[i-2][j-2]+1)
			}
		}
	}
	return d[len(ra)][len(rb)]
}

// printStatus shows what the services say, and reports whether one of them is down.
func printStatus(w io.Writer, results []outage.Result) (down bool) {
	var rows []dashboard.Row
	for _, r := range results {
		row := dashboard.Row{State: dashboard.No, Name: printable(r.Name), Text: printable(r.Description)}
		switch r.Indicator {
		case "none":
			row.State = dashboard.Yes
		case "minor":
			row.State = dashboard.Look
		case "error": // nobody knows
			row.State = dashboard.Unknown
		}
		if r.Reason != "" {
			row.Notes = []string{printable(r.Reason)}
		}
		down = down || r.Indicator == "major" || r.Indicator == "critical"
		rows = append(rows, row)
	}
	dashboard.Rows(w, rows)
	return down
}

func runExplain(args []string, entries []handbook.Entry, ageHint string, copied func() (string, error), stdin io.Reader, stdout, stderr io.Writer) (int, error) {
	asJSON, fromClipboard := false, false
	var inputs []string
	for _, a := range args {
		switch {
		case a == "--json":
			asJSON = true
		case a == "--clipboard":
			fromClipboard = true
		case strings.HasPrefix(a, "--") && !strings.ContainsFunc(a, unicode.IsSpace):
			return 0, fmt.Errorf("unknown option %s", a)
		default:
			inputs = append(inputs, a)
		}
	}
	var sources []source
	switch {
	case fromClipboard && len(inputs) > 0:
		return 0, errors.New("--clipboard explains the text you copied, so it takes no file and no other text")
	case fromClipboard:
		if copied == nil {
			copied = clipboard.Read
		}
		text, err := copied()
		if err != nil {
			return 0, err
		}
		report, err := explain.Text(text, entries)
		if err != nil {
			return 0, err
		}
		sources = append(sources, source{report: report})
	case len(inputs) == 0:
		s, ok, err := lastFailed(entries, stdin, stderr)
		if err != nil {
			return 0, err
		}
		if ok {
			sources = append(sources, s)
			break
		}
		inputs = []string{"-"}
	}
	for _, in := range inputs {
		s, err := explainInput(in, len(inputs) == 1, entries, stdin, stderr)
		if err != nil {
			return 0, err
		}
		sources = append(sources, s)
	}

	code := exitNothing
	for _, s := range sources {
		if len(s.report.Findings) > 0 {
			code = exitOK
		}
	}
	if asJSON {
		return code, printJSON(stdout, sources)
	}
	printReports(stdout, sources)
	unknown := slices.ContainsFunc(sources, func(s source) bool {
		return len(s.report.Findings) == 0 && len(s.report.Unknown)+len(s.report.Similar) > 0
	})
	if unknown && ageHint != "" {
		fmt.Fprintln(stdout)
		dashboard.Note(stdout, ageHint+" A newer version may know this error: `oopsdex update`")
	}
	return code, nil
}

// runFollow explains the errors that an app adds to its log, until the user stops it.
func runFollow(args []string, entries []handbook.Entry, wait func() bool, stdout, stderr io.Writer) (int, error) {
	var files []string
	for _, a := range args {
		switch {
		case a == "--follow":
		case a == "--json":
			return 0, errors.New("--follow can't print JSON, because it has no end. Use one of the two")
		case a == "--clipboard":
			return 0, errors.New("--follow waits for new errors in a log, and --clipboard explains the text you copied. Use one of the two")
		case strings.HasPrefix(a, "-") && a != "-":
			return 0, fmt.Errorf("unknown option %s", a)
		default:
			files = append(files, a)
		}
	}
	if len(files) != 1 || files[0] == "-" {
		return 0, errors.New("--follow needs one log file, like: oopsdex explain --follow storage/logs/laravel.log")
	}
	file := files[0]
	info, err := os.Stat(file)
	switch {
	case errors.Is(err, os.ErrNotExist):
		say(stderr, fmt.Sprintf("There is no file called %q yet. Oopsdex waits for it, and explains the errors in it. Ctrl+C ends it.", file))
	case err != nil:
		return 0, err
	case info.IsDir():
		return 0, isFolder(file)
	default:
		say(stderr, "Waiting for new errors in "+printable(file)+" that the handbook knows. Ctrl+C ends it.")
	}

	if wait == nil {
		var done func()
		wait, done = untilStopped(logPause)
		defer done()
	}
	code := exitNothing
	err = explain.Follow(file, entries, wait, func(f explain.Finding) {
		code = exitOK
		printFollowed(stdout, f)
	})
	return code, err
}

// untilStopped returns a function that waits for a moment, and returns false after Ctrl+C, or
// when another program ends Oopsdex. Then the programs that it started can end too, like "docker logs".
func untilStopped(pause time.Duration) (wait func() bool, done func()) {
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	return func() bool {
		select {
		case <-stop:
			return false
		case <-time.After(pause):
			return true
		}
	}, func() { signal.Stop(stop) }
}

// takeContainer returns the name after "watch --docker". ok is false without this option.
func takeContainer(args []string) (name string, ok bool, err error) {
	if i := slices.Index(args, "--"); i >= 0 {
		args = args[:i] // the command after it can have such an option too
	}
	i := slices.IndexFunc(args, func(a string) bool { return a == "--docker" || strings.HasPrefix(a, "--docker=") })
	if i < 0 {
		return "", false, nil
	}
	name, joined := strings.CutPrefix(args[i], "--docker=")
	rest := args[i+1:]
	if !joined {
		if name = ""; len(rest) > 0 {
			name, rest = rest[0], rest[1:]
		}
	}
	switch {
	case slices.Contains(args, "--json"):
		return "", true, errors.New("--docker can't print JSON, because it has no end. Use one of the two")
	case name == "" || strings.HasPrefix(name, "-") || i > 0 || len(rest) > 0:
		return "", true, errors.New(`--docker needs the name of one container, like: oopsdex watch --docker shop-app-1. "docker ps" shows the names`)
	}
	return name, true, nil
}

// runWatchContainer explains the errors that an app writes to the log of its container, until
// the user stops it.
func runWatchContainer(name string, entries []handbook.Entry, wait func() bool, stdout, stderr io.Writer) (int, error) {
	if wait == nil {
		var done func()
		wait, done = untilStopped(logPause)
		defer done()
	}
	code, first := exitNothing, true
	container := logs.Container{Name: name, Say: func(message string) { fmt.Fprintln(stderr, message) }}
	err := explain.FollowLines(container.Follow, entries, func() bool {
		if first { // now it's sure that there is such a container
			first = false
			say(stderr, "Waiting for new errors in the log of "+name+" that the handbook knows. Ctrl+C ends it.")
		}
		return wait()
	}, func(f explain.Finding) {
		code = exitOK
		printFollowed(stdout, f)
	})
	return code, err
}

func isFolder(name string) error {
	return fmt.Errorf("%s is a folder. Give a log file, like %s", name, filepath.Join(name, "error.log"))
}

// source is one thing the user asked to explain. The name is empty when it
// isn't a file.
type source struct {
	name   string
	report explain.Report
}

// explainInput reads a file, standard input ("-"), or, if the user gave a single argument
// that isn't a file or a path, the text itself.
func explainInput(in string, only bool, entries []handbook.Entry, stdin io.Reader, stderr io.Writer) (source, error) {
	if in == "-" {
		if f, ok := stdin.(*os.File); ok && isTerminal(f) {
			fmt.Fprintln(stderr, "Paste the error, then press Ctrl+D (on Windows: Ctrl+Z, then Enter).")
		}
		report, err := explain.Log(stdin, entries)
		return source{report: report}, err
	}

	f, err := os.Open(in)
	if err != nil {
		if only && strings.ContainsFunc(in, unicode.IsSpace) {
			report, err := explain.Text(in, entries)
			return source{report: report}, err
		}
		if errors.Is(err, os.ErrNotExist) {
			// A single word can be an error code or a search. A path means a file. A word with a dot
			// is most often a file too, so it only counts if the handbook knows exactly this error,
			// like java.lang.NullPointerException.
			if only && !strings.ContainsAny(in, `/\`) {
				report, err := explain.Text(in, entries)
				word := filepath.Ext(in) == ""
				if err != nil || len(report.Findings) > 0 || word && len(report.Unknown)+len(report.Similar) > 0 {
					return source{report: report}, err
				}
				if word {
					return source{}, fmt.Errorf("there is no file called %q, and no entry about it", in)
				}
			}
			return source{}, fmt.Errorf("there is no file called %q. To explain an error message, put all of it in quotes", in)
		}
		return source{}, err
	}
	defer f.Close()
	if info, err := f.Stat(); err == nil && info.IsDir() {
		return source{}, isFolder(in)
	}
	report, err := explain.Log(f, entries)
	if errors.Is(err, logs.ErrDamaged) {
		err = fmt.Errorf("%s: %w", in, err)
	}
	return source{name: in, report: report}, err
}

func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

// folderAndJSON reads the arguments of a command that reads a folder.
func folderAndJSON(cmd string, args []string) (folder string, asJSON bool, err error) {
	var folders []string
	for _, a := range args {
		switch {
		case a == "--json":
			asJSON = true
		case strings.HasPrefix(a, "-"):
			return "", false, fmt.Errorf("unknown option %s", a)
		default:
			folders = append(folders, a)
		}
	}
	folder, err = projectFolder(cmd, folders)
	return folder, asJSON, err
}

// takeFiles takes the files and folders out of the arguments of check. For one folder, or none, only is nil. Otherwise,
// it has their names in folder: this one, or the one that all of them are in.
func takeFiles(args []string) (folder string, only, rest []string, err error) {
	var paths []string
	files := false
	for _, a := range args {
		if strings.HasPrefix(a, "-") {
			rest = append(rest, a)
			continue
		}
		info, err := os.Stat(a)
		if errors.Is(err, os.ErrNotExist) {
			return "", nil, nil, fmt.Errorf("there is no file or folder called %q", a)
		}
		if err != nil {
			return "", nil, nil, err
		}
		if !info.IsDir() && !info.Mode().IsRegular() {
			return "", nil, nil, fmt.Errorf("%s isn't a normal file", a)
		}
		files = files || !info.IsDir()
		paths = append(paths, a)
	}
	if len(paths) == 0 {
		return ".", nil, rest, nil
	}
	if len(paths) == 1 && !files {
		return paths[0], nil, rest, nil
	}
	for i, p := range paths {
		if paths[i], err = filepath.Abs(p); err != nil {
			return "", nil, nil, err
		}
	}
	// The names are the ones that somebody typed, like src/db.py. Only for a file somewhere else, the folder is another one.
	here, err := os.Getwd()
	if err != nil {
		return "", nil, nil, err
	}
	folder, ok := parentOf(here, paths)
	if !ok { // all of them can be on another drive of Windows
		folder, ok = parentOf(filepath.Dir(paths[0]), paths)
	}
	if !ok {
		return "", nil, nil, errors.New("these files are on more than one drive. Check each drive on its own")
	}
	for _, p := range paths {
		name, err := filepath.Rel(folder, p)
		if err != nil {
			return "", nil, nil, err
		}
		if name = filepath.ToSlash(name); !slices.Contains(only, name) {
			only = append(only, name)
		}
	}
	return folder, only, rest, nil
}

// parentOf goes up from a folder until all paths are in it.
func parentOf(folder string, paths []string) (string, bool) {
	for _, p := range paths {
		for !inside(folder, p) {
			up := filepath.Dir(folder)
			if up == folder {
				return "", false
			}
			folder = up
		}
	}
	return folder, true
}

// inside says whether a path is this folder, or in it.
func inside(folder, file string) bool {
	name, err := filepath.Rel(folder, file)
	return err == nil && name != ".." && !strings.HasPrefix(name, ".."+string(filepath.Separator))
}

// takeFlags sets the options that are in the arguments, and returns the other arguments.
func takeFlags(args []string, flags map[string]*bool) []string {
	var rest []string
	for _, a := range args {
		if f, ok := flags[a]; ok {
			*f = true
		} else {
			rest = append(rest, a)
		}
	}
	return rest
}

// checkCacheDir is where "check" remembers its results, or "" for no cache. Deleting the
// folder is always fine.
func checkCacheDir() string {
	if os.Getenv("OOPSDEX_NO_CACHE") != "" {
		return ""
	}
	if dir := os.Getenv("OOPSDEX_CACHE_DIR"); dir != "" {
		return dir
	}
	dir, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "oopsdex", "check")
}

// takeSince takes "--since main" or "--since=main" out of the arguments of check.
func takeSince(args []string) (rest []string, since string, found bool, err error) {
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case a == "--since":
			if i+1 == len(args) || strings.HasPrefix(args[i+1], "-") {
				return nil, "", false, errors.New("--since needs the name of a branch, like: oopsdex check --since main")
			}
			i++
			since, found = args[i], true
		case strings.HasPrefix(a, "--since="):
			since, found = strings.TrimPrefix(a, "--since="), true
		default:
			rest = append(rest, a)
		}
	}
	return rest, since, found, nil
}

func runCheck(args []string, checks []handbook.Check, newsAddress, version string, who person, stdout, stderr io.Writer) (int, error) {
	args, exclude, err := takeExclude(args)
	if err != nil {
		return 0, err
	}
	args, pluginFiles, err := takePlugins(args)
	if err != nil {
		return 0, err
	}
	var online, staged, asSARIF, fix, dryRun, force, noCache, lookNow bool
	args = takeFlags(args, map[string]*bool{"--online": &online, "--staged": &staged, "--sarif": &asSARIF, "--fix": &fix, "--dry-run": &dryRun, "--force": &force,
		"--no-cache": &noCache, "--look": &lookNow})
	args, since, onlyChanged, err := takeSince(args)
	if err != nil {
		return 0, err
	}
	folder, only, args, err := takeFiles(args)
	if err != nil {
		return 0, err
	}
	folder, asJSON, err := folderAndJSON("check", append(args, folder))
	if err != nil {
		return 0, err
	}
	switch {
	case only != nil && (staged || online || len(pluginFiles) > 0):
		return 0, errors.New("--staged, --online and --plugin look at a whole folder, and not at single files. Give one folder, or leave the option out")
	case (dryRun || force) && !fix:
		return 0, errors.New("--dry-run and --force only work with --fix, like: oopsdex check --fix --dry-run")
	case fix && asJSON:
		return 0, errors.New(`--fix and --json don't work together. --json shows each fix as "autofix"`)
	case asSARIF && asJSON:
		return 0, errors.New("--sarif and --json are two formats for the same problems. Use one of the two")
	case asSARIF && (fix || staged || online || onlyChanged):
		return 0, errors.New("--sarif is the report about the code of the whole project. It doesn't work with --fix, --staged, --since or --online")
	case lookNow && (asJSON || asSARIF || staged || fix):
		return 0, errors.New("--look is for a person, and it changes nothing. It doesn't work with --json, --sarif, --staged or --fix")
	case lookNow && !dashboard.IsTerminal(who.in, who.out):
		return 0, errNoLook
	case staged && onlyChanged:
		return 0, errors.New("--staged checks what is in the next commit, and --since what changed since a branch. Use one of the two")
	case staged && fix:
		return 0, errors.New("--staged checks what is in the next commit, but --fix changes the files on your disk. Use one of the two")
	case staged && online:
		return 0, errors.New("--online looks at the versions of the whole project, and --staged only at the next commit. Use one of the two")
	}
	plugins, err := openPlugins(pluginFiles)
	if err != nil {
		return 0, err
	}
	if staged {
		return runCheckStaged(folder, exclude, checks, plugins, asJSON, stdout, stderr)
	}

	// Git is asked first, so that a wrong name stops before anything else.
	var changes project.Changes
	if onlyChanged {
		if changes, err = project.Since(folder, since); err != nil {
			return 0, err
		}
	}
	// A fix needs the lines themselves, which aren't in the cache.
	var cacheDir string
	if !noCache && !fix {
		cacheDir = checkCacheDir()
	}
	look := func(cacheDir string) (check.Report, error) {
		if only != nil {
			return check.Files(folder, only, exclude, checks, cacheDir)
		}
		return check.ProjectCached(folder, exclude, checks, cacheDir)
	}
	report, err := look(cacheDir)
	if err != nil {
		return 0, err
	}
	if err := plugins.addTo(&report, folder, exclude, false, checks); err != nil {
		return 0, err
	}
	if onlyChanged {
		report = report.Only(changes)
		if !asJSON {
			dashboard.Dim(stdout, "Only problems on lines that are new or changed since "+printable(since)+" are shown.")
		}
	}
	var frameworks []string
	if only == nil {
		if frameworks, err = project.Frameworks(folder, exclude); err != nil {
			return 0, err
		}
	}
	var used []versions.Version
	if online {
		if used, err = versions.Read(folder, exclude); err != nil {
			return 0, err
		}
		used = versions.WithInstalled(used, frameworks)
	}
	if only == nil && report.Files == 0 && len(report.Findings) == 0 && len(used) == 0 && len(report.Broken) == 0 {
		// Not "nothing found": in CI, a wrong folder must not look like success.
		var hint string
		if len(exclude) > 0 {
			hint = ". --exclude left out part of the folder, so look at your patterns"
		}
		return 0, fmt.Errorf("found no code in %s that Oopsdex can check. It knows %s%s", folder, check.Languages(checks), hint)
	}
	if fix {
		fixed, err := runFix(stdout, folder, report, checks, dryRun, force)
		if err != nil {
			return 0, err
		}
		if dryRun {
			code := exitOK
			if len(report.Findings) > 0 {
				code = exitProblem
			}
			return brokenPlugins(report, code, stderr)
		}
		if fixed {
			if report, err = look(""); err != nil {
				return 0, err
			}
			if err := plugins.addTo(&report, folder, exclude, false, checks); err != nil {
				return 0, err
			}
			if onlyChanged {
				report = report.Only(changes) // a fix doesn't move lines
			}
		}
	}
	code := exitOK
	if len(report.Findings) > 0 {
		code = exitProblem
	}
	if asSARIF {
		if err := printCheckSARIF(stdout, report, plugins.checks(checks), version, folder); err != nil {
			return 0, err
		}
		return brokenPlugins(report, code, stderr)
	}
	if only != nil && !asJSON && report.Files+report.Others+len(report.Unread)+len(report.Broken) == 0 {
		dashboard.Title(stdout, dashboard.Calm, "None of these files has something that Oopsdex can check.")
		return code, nil
	}
	if !asJSON {
		printCheck(stdout, report, frameworks) // also if our website can't be reached
	}
	var compared []comparedVersion
	if online {
		found, err := news.Load(newsAddress)
		if err != nil {
			return 0, err
		}
		compared = compareVersions(used, found, time.Now())
		if slices.ContainsFunc(compared, comparedVersion.bad) {
			code = exitProblem
		}
	}
	switch {
	case asJSON:
		if err := printCheckJSON(stdout, report, versionsJSON(compared)); err != nil {
			return 0, err
		}
	case online:
		printVersions(stdout, compared)
	case len(frameworks) > 0:
		fmt.Fprintln(stdout)
		dashboard.Note(stdout, "Is a version you use too old, like PHP or PostgreSQL? This also compares them with our")
		dashboard.Note(stdout, "security news from the internet: `oopsdex check --online`")
	}
	code, err = brokenPlugins(report, code, stderr)
	if err == nil && !asJSON && (lookNow || !fix && len(pluginFiles) == 0) {
		offerLook(who, lookNow, folder, report, stdout, stderr)
	}
	return code, err
}

// runPackages looks for known security problems in the packages that a project installs.
func runPackages(args []string, advisories packages.Sources, stdout, stderr io.Writer) (int, error) {
	args, file, err := takeFile(args, "--offline-db")
	if err != nil {
		return 0, err
	}
	args, download, err := takeFile(args, "--download-db")
	if err != nil {
		return 0, err
	}
	if download != "" {
		if file != "" {
			return 0, errors.New("first download the file with --download-db, then use it with --offline-db")
		}
		return downloadProblems(download, args, advisories, stdout)
	}
	folder, asJSON, err := folderAndJSON("packages", args)
	if err != nil {
		return 0, err
	}
	var offline *packages.Offline
	if file != "" {
		if offline, err = packages.OpenOffline(file); err != nil {
			return 0, err
		}
		defer offline.Close()
	}
	list, err := packages.Read(folder)
	if err != nil {
		return 0, err
	}
	about := stdout
	if asJSON {
		about = stderr // JSON stays clean
	}
	if len(list.Files) > 0 {
		printPackageList(about, list, file)
	}
	unread := func() error { return unreadLists(list) }
	if err := notChecked(list, folder); err != nil {
		return 0, err
	}
	var results []packages.Result
	if offline == nil {
		results, err = packages.Ask(advisories, list.Packages)
	} else {
		if from, old := offline.Old(list.Packages, time.Now()); old {
			say(stderr, fmt.Sprintf("Warning: %s is from %s, and newer problems aren't in it. To update it: oopsdex packages --download-db %[1]s",
				printable(file), from.Format("2 January 2006")))
		}
		results, err = offline.Ask(list.Packages)
	}
	if err != nil {
		return 0, err
	}
	packages.Uses(folder, results)
	if asJSON {
		err = printPackagesJSON(stdout, results)
	} else {
		printPackages(stdout, list, results, "--json shows all")
	}
	switch {
	case err != nil:
		return 0, err
	case len(results) > 0:
		if len(list.Unread) > 0 {
			printError(stderr, fmt.Errorf("%w. It wasn't checked", unread()))
		}
		return exitProblem, nil
	case len(list.Unread) > 0: // a problem could be in there
		return 0, fmt.Errorf("%w. It wasn't checked", unread())
	}
	return exitOK, nil
}

// takeFile takes an option with the name of a file out of the arguments.
func takeFile(args []string, option string) (rest []string, file string, err error) {
	for i := 0; i < len(args); i++ {
		name, value, hasValue := strings.Cut(args[i], "=")
		if name != option {
			rest = append(rest, args[i])
			continue
		}
		if !hasValue && i+1 < len(args) {
			i++
			value = args[i]
		}
		if value == "" || strings.HasPrefix(value, "-") {
			return nil, "", fmt.Errorf("%s needs the name of a file, like: oopsdex packages %[1]s problems.zip", option)
		}
		file = value
	}
	return rest, file, nil
}

// downloadProblems downloads all known problems into a file. With a folder, only those that
// can matter for this project.
func downloadProblems(file string, args []string, from packages.Sources, stdout io.Writer) (int, error) {
	ecosystems := packages.Ecosystems()
	if len(args) > 0 {
		folder, asJSON, err := folderAndJSON("packages", args)
		if err != nil {
			return 0, err
		}
		if asJSON {
			return 0, errors.New("--download-db prints no result, so it can't print JSON")
		}
		list, err := packages.Read(folder)
		if err != nil {
			return 0, err
		}
		if ecosystems = packages.EcosystemsOf(list); len(ecosystems) == 0 {
			return 0, fmt.Errorf("found no packages in %s. Leave out the folder to download everything", folder)
		}
	}
	dashboard.Dim(stdout, "Downloading the known problems of "+strings.Join(ecosystems, ", ")+" from OSV.dev. Nothing is sent.")
	if err := packages.DownloadOffline(from, file, ecosystems, func(part string) { dashboard.Note(stdout, part) }); err != nil {
		return 0, err
	}
	fmt.Fprintln(stdout)
	dashboard.Title(stdout, dashboard.Good, "Now this works without internet:")
	dashboard.Place(stdout, "oopsdex packages --offline-db "+update.Quote(file))
	return exitOK, nil
}

func unreadLists(list packages.List) error {
	return fmt.Errorf("couldn't read %s", someFiles(list.Unread))
}

// notChecked says why there is nothing to ask about, or returns nil. It is never "nothing
// found": in CI, a wrong folder must not look like success.
func notChecked(list packages.List, folder string) error {
	switch {
	case len(list.Packages) > 0:
		return nil
	case len(list.Unread) > 0:
		return fmt.Errorf("%w. Nothing was checked", unreadLists(list))
	case len(list.Files) == 0:
		where := "this folder"
		if folder != "." {
			where = folder
		}
		return fmt.Errorf("found no list of packages in %s, so nothing was checked. Oopsdex reads %s. "+
			"If yours is missing, install the packages first: that writes it", where, packages.Formats)
	case list.Unclear > 0:
		return errors.New(`nothing was checked, because the lists have no exact versions, like flask==3.1.0. "pip freeze" shows them`)
	}
	return errors.New("nothing was checked, because there is no public package in the lists")
}

func runWatch(args []string, services []handbook.Service, stdin io.Reader, stdout, stderr io.Writer) (int, error) {
	if i := slices.Index(args, "--"); i >= 0 {
		if i > 0 {
			return 0, errors.New(`before "--" there can't be anything. Go to the folder of the app, then use: oopsdex watch -- <command>`)
		}
		return runWatchCommand(args[1:], services, stdin, stdout, stderr)
	}
	args, exclude, err := takeExclude(args) // after "--", because the app can have its own --exclude
	if err != nil {
		return 0, err
	}
	folder, asJSON, err := folderAndJSON("watch", args)
	if err != nil {
		return 0, err
	}
	report, err := watch.ProjectExcept(folder, exclude, services)
	if err != nil {
		return 0, err
	}
	if report.Files == 0 {
		return 0, fmt.Errorf("found no code in %s that Oopsdex can read. It knows %s", folder, watch.Languages)
	}
	code := exitOK
	if len(report.Addresses) > 0 && report.Addresses[0].Group == watch.Suspect { // these come first
		code = exitProblem
	}
	if asJSON {
		return code, printWatchJSON(stdout, report)
	}
	printWatch(stdout, report)
	return code, nil
}

func runWatchCommand(args []string, services []handbook.Service, stdin io.Reader, stdout, stderr io.Writer) (int, error) {
	if len(args) == 0 {
		return 0, errors.New(`write the command that starts your app after "--", like: oopsdex watch -- npm run dev`)
	}
	cmd := exec.Command(args[0], args[1:]...)
	if cmd.Err != nil {
		return 0, fmt.Errorf("can't start %q: %w", args[0], cmd.Err)
	}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = stdin, stdout, stderr
	say(stderr, fmt.Sprintf("oopsdex: watching %q. Stop it as usual, for example with Ctrl+C, to see the result.", strings.Join(args, " ")))
	live, err := watch.Command(cmd, ".", services, func(a watch.Address) { printContact(stderr, a) })
	if err != nil {
		return 0, err
	}
	out, done := dashboard.Colors(stderr) // the output of the app itself stays clean
	defer done()
	printLive(out, live)
	switch {
	case live.ExitCode != 0 && !live.Stopped:
		return max(live.ExitCode, 1), nil // -1 if a signal ended it
	case len(live.Addresses) > 0 && live.Addresses[0].Group == watch.Suspect:
		return exitProblem, nil
	}
	return exitOK, nil
}

// projectFolder returns the folder that a command must read: the one the user
// gave, or the current one.
func projectFolder(cmd string, folders []string) (string, error) {
	if len(folders) > 1 {
		return "", fmt.Errorf("%s reads one folder at a time", cmd)
	}
	folder := "."
	if len(folders) == 1 {
		folder = folders[0]
	}
	info, err := os.Stat(folder)
	if errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("there is no folder called %q", folder)
	}
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", fmt.Errorf("%s is a file. Give the folder of a project", folder)
	}

	if real, err := filepath.EvalSymlinks(folder); err == nil {
		folder = real // a link to a folder isn't followed otherwise
	}
	return folder, nil
}

func runDashboard(args []string, entries []handbook.Entry, checks []handbook.Check, stdin io.Reader, stdout io.Writer) (int, error) {
	args, exclude, err := takeExclude(args)
	if err != nil {
		return 0, err
	}
	var folders []string
	appPort := 0
	for i := 0; i < len(args); i++ {
		name, value, hasValue := strings.Cut(args[i], "=")
		switch {
		case name == "--app":
			if !hasValue && i+1 < len(args) {
				i++
				value = args[i]
			}
			var err error
			if appPort, err = readPort(value); err != nil {
				return 0, err
			}
		case strings.HasPrefix(name, "-"):
			return 0, fmt.Errorf("unknown option %s", name)
		default:
			folders = append(folders, args[i])
		}
	}
	folder, err := projectFolder("dashboard", folders)
	if err != nil {
		return 0, err
	}
	return exitOK, dashboard.Run(stdin, stdout, folder, exclude, appPort, entries, checks)
}

// readPort reads the port of an app on this computer. People often paste its address.
func readPort(text string) (int, error) {
	for _, start := range []string{"http://", "localhost:", "127.0.0.1:"} {
		text = strings.TrimPrefix(text, start)
	}
	port, err := strconv.Atoi(strings.TrimSuffix(text, "/"))
	if err != nil || port < 1 || port > 65535 {
		return 0, errors.New("write the port of your app after --app, like: oopsdex dashboard --app 8000. " +
			"It is the number at the end of http://localhost:8000. The app must run on this computer")
	}
	return port, nil
}

// updateNumber is the number in the folder of an update, like the one in updates/php/laravel-13/.
var updateNumber = regexp.MustCompile(`-[0-9.]+/`)

func runList(args []string, entries []handbook.Entry, checks []handbook.Check, services []handbook.Service, changes []handbook.Change, stdout io.Writer) (int, error) {
	asJSON := false
	prefix := ""
	typed := ""
	for _, arg := range args {
		switch {
		case arg == "--json":
			asJSON = true
		case strings.HasPrefix(arg, "-"):
			return 0, fmt.Errorf("unknown option %s", arg)
		case prefix != "":
			return 0, errors.New("give at most one stack")
		default:
			typed = strings.Trim(arg, "/")
			prefix = strings.ToLower(typed)
			// Some tools have a second name, like golang for the go folder.
			if alias, ok := map[string]string{
				"postgresql": "postgres",
				"golang":     "go",
				"javascript": "js",
				"nodejs":     "node",
				"node.js":    "node",
				"k8s":        "kubernetes",
			}[prefix]; ok {
				prefix = alias
			}
		}
	}
	count := 0
	var rows []jsonShow
	parts := map[string][]dashboard.Column{}
	list := func(id, title, kind, about string) {
		// "laravel" also means the updates of Laravel, which are in a folder like laravel-13.
		names := "/" + id + "/" + updateNumber.ReplaceAllString(id, "/") + "/"
		if prefix != "" && !strings.Contains(names, "/"+prefix+"/") {
			return
		}
		count++
		if asJSON {
			rows = append(rows, jsonShow{ID: id, Title: title, Kind: kind})
			return
		}
		if kind == "service" {
			title += ": " + about
		}
		parts[kind] = append(parts[kind], dashboard.Column{Left: id, Right: title})
	}
	for _, e := range entries {
		list(e.ID, e.Title, "error", "")
	}
	for _, c := range checks {
		list(c.ID, c.Title, "security", "")
	}
	for _, s := range services {
		list(s.ID, s.Title, "service", s.About)
	}
	for _, c := range changes {
		list(c.ID, c.Title, "update", "")
	}
	if count == 0 {
		return exitNothing, fmt.Errorf("the handbook has nothing for %q yet", typed)
	}
	if asJSON {
		return exitOK, writeJSON(stdout, rows)
	}
	onTerminal, left := dashboard.OnTerminal(stdout), 48 // other programs get only the rows
	if onTerminal {
		longest := 0
		for _, list := range parts {
			for _, c := range list {
				longest = max(longest, len(c.Left))
			}
		}
		left = min(left, longest)
	}
	for _, part := range [][2]string{{"error", "error"}, {"security", "security check"}, {"service", "service"}, {"update", "silent change"}} {
		list := parts[part[0]]
		if onTerminal && len(list) > 0 {
			dashboard.Title(stdout, dashboard.Calm, plural(len(list), part[1]))
			fmt.Fprintln(stdout)
		}
		dashboard.Columns(stdout, left, list)
		if onTerminal && len(list) > 0 {
			fmt.Fprintln(stdout)
		}
	}
	if onTerminal {
		dashboard.Next(stdout, dashboard.Step{Does: "See one of them, with its fix", Command: "oopsdex show <id>"})
	}
	return exitOK, nil
}

// runShow prints one entry. With --open it also opens its page on the website, with browse,
// or with the browser of this system if browse is nil.
func runShow(args []string, entries []handbook.Entry, checks []handbook.Check, services []handbook.Service, changes []handbook.Change, browse func(string) error, stdout io.Writer) (int, error) {
	asJSON, open := false, false
	var names []string
	for _, a := range args {
		switch {
		case a == "--json":
			asJSON = true
		case a == "--open":
			open = true
		case strings.HasPrefix(a, "-"):
			return 0, fmt.Errorf("unknown option %s", a)
		default:
			names = append(names, a)
		}
	}
	if len(names) != 1 {
		return 0, errors.New(`give one ID. "oopsdex list" shows them all`)
	}
	// The address of the page or the path of the file name the same entry. On Windows, a path has "\".
	want := strings.TrimPrefix(strings.TrimPrefix(names[0], website), "https://oopsdex.ultradevx.dev/") // our old address
	want = strings.TrimPrefix(strings.TrimPrefix(strings.ReplaceAll(want, `\`, "/"), "/"), "handbook/")
	want = strings.TrimSuffix(strings.TrimSuffix(strings.TrimPrefix(want, "errors/"), "/"), ".md")
	// The last part is enough, like "missing-app-key", if only one ID ends with it.
	var ids []string
	var show func() error
	var page string // the address on the website; empty for a service
	add := func(id, address string, print func() error) {
		if id == want {
			ids, show, page = []string{id}, print, address
		} else if strings.HasSuffix(id, "/"+want) && !slices.Contains(ids, want) {
			ids, show, page = append(ids, id), print, address
		}
	}
	for i := range entries {
		add(entries[i].ID, website+"errors/"+entries[i].ID+"/", func() error {
			e := &entries[i]
			if asJSON {
				return writeJSON(stdout, jsonShow{
					ID: e.ID, Kind: "error", Title: e.Title,
					Cause: e.Cause, Fix: e.Fix, Tests: e.Tests, Links: e.Links,
				})
			}
			printEntry(stdout, e)
			return nil
		})
	}
	for i := range checks {
		add(checks[i].ID, website+checks[i].ID+"/", func() error {
			c := &checks[i]
			if asJSON {
				return writeJSON(stdout, jsonShow{
					ID: c.ID, Kind: "security", Title: c.Title,
					Risk: c.Risk, Fix: c.Fix, Tests: c.Tests, Links: c.Links,
				})
			}
			printCheckEntry(stdout, c)
			return nil
		})
	}
	for i := range services {
		add(services[i].ID, "", func() error {
			s := &services[i]
			if asJSON {
				return writeJSON(stdout, jsonShow{
					ID: s.ID, Kind: "service", Title: s.Title, About: s.About,
					Hosts: s.Hosts, Warning: s.Warning, Shared: s.Shared, Links: s.Links,
				})
			}
			printService(stdout, s)
			return nil
		})
	}
	for i := range changes {
		add(changes[i].ID, website+changes[i].Page(), func() error {
			c := &changes[i]
			if asJSON {
				return writeJSON(stdout, jsonShow{
					ID: c.ID, Kind: "update", Title: c.Title, Old: c.Old, New: c.New, Hits: c.Hits,
					Happens: c.Happens, Example: c.Example, Fix: c.Fix, Tests: c.Tests, Why: c.Why, Links: c.Links,
				})
			}
			printChange(stdout, c)
			return nil
		})
	}
	switch len(ids) {
	case 0:
		return 0, fmt.Errorf(`there is no entry %q. "oopsdex list" shows them all`, want)
	case 1:
		if err := show(); err != nil {
			return 0, err
		}
		if !open {
			return exitOK, nil
		}
		if page == "" {
			return 0, fmt.Errorf("%s is a service, and services have no page of their own, so --open has nothing to open", ids[0])
		}
		if err := openPage(page, browse, stdout); err != nil {
			return 0, err
		}
		return exitOK, nil
	}
	return 0, fmt.Errorf("%q can mean several entries. Give the whole ID:\n  %s", want, strings.Join(ids, "\n  "))
}

// runUpdate shows whether there is a newer version, and the command that installs it. With
// --install, it installs it.
func runUpdate(args []string, p update.Program, releases string, stdout io.Writer) (int, error) {
	install := false
	if args = takeFlags(args, map[string]*bool{"--install": &install}); len(args) > 0 {
		return 0, fmt.Errorf("update only knows --install, but got %q", args[0])
	}
	newest, err := update.Newest(releases)
	if err != nil {
		return 0, err
	}
	// The extension for VS Code reads these words, also the copies that people have already. So for another program, they stay.
	title := func(dot dashboard.Dot, text string) {
		if dashboard.Painted(stdout) {
			dashboard.Title(stdout, dot, text)
		} else {
			fmt.Fprintln(stdout, text)
		}
	}
	order, known := update.Compare(p.Version, newest)
	switch {
	case !known:
		title(dashboard.Careful, "You built this copy from the code. The newest version is "+newest+".")
	case order == 0:
		title(dashboard.Good, "You have the newest version, "+newest+".")
		return exitOK, nil
	case order > 0:
		title(dashboard.Good, fmt.Sprintf("You have %s. It is newer than the newest release, %s.", p.Version, newest))
		return exitOK, nil
	default:
		title(dashboard.Careful, fmt.Sprintf("You have %s. The newest version is %s.", p.Version, newest))
	}
	switch {
	case install && p.Managed():
		dashboard.Note(stdout, "--install only updates a program that you downloaded from GitHub. This one was installed another way.")
	case install:
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
		defer stop()
		err := p.Install(ctx, releases, newest, func(text string) { dashboard.Note(stdout, text) })
		if err == nil {
			fmt.Fprintln(stdout)
			title(dashboard.Good, fmt.Sprintf("Updated %s from %s to %s.", printable(p.Path), p.Version, newest))
			return exitOK, nil
		}
		if !errors.Is(err, update.ErrRights) {
			return 0, err
		}
		fmt.Fprintln(stdout)
		title(dashboard.Careful, "Your user may not change "+printable(filepath.Dir(p.Path))+", so nothing was changed.")
		if p.System == "windows" {
			fmt.Fprintln(stdout)
			dashboard.Copy(stdout, "Do", "Open a terminal as administrator, and run it there:", "oopsdex update --install")
			return exitProblem, nil
		}
	}
	if !dashboard.Painted(stdout) {
		fmt.Fprintf(stdout, "\nTo update, run:\n  %s\n", p.Command(newest))
		if !install && !p.Managed() && p.System != "windows" {
			fmt.Fprintln(stdout, "\nOr let Oopsdex do it: oopsdex update --install")
		}
		fmt.Fprintf(stdout, "\nWhat is new: %s\n", update.Releases)
		return exitProblem, nil
	}
	fmt.Fprintln(stdout)
	part, run := "Do", "To update, run:"
	if !install && !p.Managed() && p.System != "windows" { // there, it is the command
		dashboard.Copy(stdout, part, "Let Oopsdex do it:", "oopsdex update --install")
		fmt.Fprintln(stdout)
		part, run = "", "Or run this yourself:"
	}
	dashboard.Copy(stdout, part, run, p.Command(newest))
	fmt.Fprintln(stdout)
	dashboard.LinkPart(stdout, "New", []string{update.Releases})
	return exitProblem, nil
}

// ageHint tells the user that their copy is old, or is empty.
func ageHint(p update.Program, now time.Time) string {
	days, old := p.Old(now)
	if !old {
		return ""
	}
	return fmt.Sprintf("Your copy of Oopsdex is %d days old.", days)
}
