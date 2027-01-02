package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/netip"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/ultradevx/oopsdex/internal/dashboard"
	"github.com/ultradevx/oopsdex/internal/guard"
	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/redact"
)

// Computer is what guard looks at outside of the project. Tests have their own one.
type Computer struct {
	Starts      func() (starts []guard.Start, unread []string)
	Settings    func() (found []guard.Finding, unread []string)
	Connections func() (list []guard.Connection, unread []string)
	Listeners   func() (list []guard.Listener, unread []string)
	Examine     func(ctx context.Context, file string, families []handbook.Family, signs ...handbook.Sign) (guard.Program, error)
	Protection  func(ctx context.Context, guides []handbook.Guide) []guard.Check
	Names       func(addresses []netip.Addr) (names map[netip.Addr][]string, why string)

	// Scan looks at a file or a folder. For a quick scan, place is "".
	Scan func(ctx context.Context, place string, o guard.ScanOptions) (guard.Report, error)

	// These are only for the command ports. Without one, it leaves that out.
	UDP           func() (list []guard.Listener, unread []string)
	WhoStops      func(guard.Listener) (guard.Stops, guard.Running)
	Activity      func(pid int) (guard.Activity, bool)
	WorkFolders   func(pids []int) map[int]string
	Stop          func(r guard.Running, force bool) error
	Pause, Resume func(guard.Running) error

	Home  string // the folder of the user, with the extensions of the editors
	Known string // the file with what somebody knows
	Data  string // the folder with the quarantine and the history
}

func thisComputer() (*Computer, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	settings, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}
	data, err := guard.DataFolder()
	if err != nil {
		return nil, err
	}
	scan := func(ctx context.Context, place string, o guard.ScanOptions) (guard.Report, error) {
		if place == "" {
			return guard.QuickScan(ctx, o), nil
		}
		return guard.ScanPlace(ctx, place, o)
	}
	c := &Computer{Starts: guard.Starts, Settings: guard.Settings, Connections: guard.Connections, Listeners: guard.Listeners, Examine: guard.Examine, Protection: guard.Protection, Scan: scan,
		Home: home, Known: filepath.Join(settings, "oopsdex", "guard.json"), Data: data,
		WhoStops: guard.WhoStops, Activity: guard.ActivityOf, WorkFolders: guard.WorkFolders, Stop: guard.Running.Stop, Pause: guard.Running.Pause, Resume: guard.Running.Resume}
	if runtime.GOOS == "windows" { // the others don't have a list of these yet
		c.UDP = guard.UDPListeners
	}
	return c, nil
}

// runGuard looks for signs of malware: once, or with --watch until somebody ends it. It only reads, and
// sends nothing.
func runGuard(args []string, c *Computer, signs []handbook.Sign, checks []handbook.Check, wait func() bool, stdout, stderr io.Writer) (int, error) {
	args, exclude, err := takeExclude(args)
	if err != nil {
		return 0, err
	}
	args, name, trust, err := takeTrust(args)
	if err != nil {
		return 0, err
	}
	args, change, err := takeFolders(args)
	if err != nil {
		return 0, err
	}
	var watching, connections, ports bool
	args = takeFlags(args, map[string]*bool{"--watch": &watching, "--connections": &connections, "--ports": &ports})
	folder, asJSON, err := folderAndJSON("guard", args)
	switch {
	case err != nil:
		return 0, err
	case countTrue(trust, watching, connections, ports) > 1:
		return 0, errors.New("--trust, --watch, --connections and --ports don't work together. Use one of them")
	case watching && asJSON:
		return 0, errors.New("--watch can't print JSON, because it has no end. Use one of the two")
	}
	if c == nil {
		if c, err = thisComputer(); err != nil {
			return 0, err
		}
		c.Names = guard.Names // only --connections asks for them
	}
	folders, err := guard.OpenFolders(filepath.Join(filepath.Dir(c.Known), "guard-folders.json"), c.Home)
	if err != nil {
		return 0, err
	}
	if change != nil {
		if watching || connections || ports || trust || asJSON {
			return 0, errors.New(change.option + " works alone, without other options")
		}
		return exitOK, change.run(stdout, folders)
	}

	if ports {
		return exitOK, printPorts(stdout, asJSON, c)
	}
	if connections {
		return exitOK, printConnections(stdout, asJSON, c, folders)
	}
	known, err := guard.OpenKnown(c.Known)
	if err != nil {
		return 0, err
	}

	starts, unread := c.Starts()
	scripts, packages, err := guard.Scripts(folder, exclude)
	if err != nil {
		return 0, err
	}
	python, err := guard.PythonStarts(folder, exclude, signs)
	if err != nil {
		return 0, err
	}
	extensions := guard.Extensions(c.Home)
	var found []guard.Finding
	for _, s := range starts {
		found = append(found, s.Judge(signs)...)
	}
	for _, s := range scripts {
		found = append(found, s.Judge(signs)...)
	}
	found = append(found, python.Findings...)
	if c.Settings != nil { // before --trust, which has to find the line that somebody knows
		settings, unreadSettings := c.Settings()
		found, unread = append(found, settings...), append(unread, unreadSettings...)
	}
	if trust {
		return trustIn(name, found, known, stdout)
	}
	var open []guard.Finding
	skipped := map[string]bool{}
	for _, f := range found {
		if known.Has(f) {
			skipped[f.Name()] = true
		} else {
			open = append(open, f)
		}
	}
	var files []guard.Extension
	for _, e := range extensions {
		if e.FromFile {
			files = append(files, e)
		}
	}

	browsers, unreadBrowsers := guard.BrowserExtensions(c.Home, runtime.GOOS)

	hide := ownRedactor(checks)
	code := exitOK
	if len(open) > 0 {
		code = exitProblem
	}
	if asJSON {
		return code, guardJSON(stdout, hide, open, files, browsers, unreadBrowsers, unread, len(starts), packages, len(scripts), len(extensions), python)
	}
	looked := []string{count(len(starts), "program that starts by itself", "programs that start by themselves"), count(packages, "npm package", "npm packages")}
	if len(python.Environments) > 0 {
		looked = append(looked, count(python.Packages, "Python package", "Python packages"))
	}
	looked = append(looked, count(len(extensions), "editor extension", "editor extensions"))
	dashboard.Dim(stdout, "Oopsdex looked at "+strings.Join(looked[:len(looked)-1], ", ")+" and "+looked[len(looked)-1]+".")
	if len(python.Environments) == 0 && python.Project {
		// "0 Python packages" would sound as if it had looked. Poetry, pipenv and conda keep it in another folder.
		dashboard.Dim(stdout, "It found no Python environment in this folder, so it couldn't look at Python packages. Some tools keep it somewhere else: then look at it with oopsdex guard <its folder>.")
	}
	for i, f := range open {
		if fmt.Fprintln(stdout); i > 0 {
			fmt.Fprintln(stdout)
		}
		printFinding(stdout, hide, "", f)
	}
	if len(files) > 0 {
		printEditorExtensions(stdout, files)
	}
	printBrowserExtensions(stdout, browsers, unreadBrowsers)
	printUnread(stdout, unread)
	printPythonUnread(stdout, python.Unread)
	fmt.Fprintln(stdout)
	if len(open) == 0 {
		dashboard.Title(stdout, dashboard.Calm, "It found no sign of malware.")
		dashboard.Note(stdout, "That doesn't mean that there is none: keep your antivirus program on.")
	} else {
		fmt.Fprintln(stdout)
		dashboard.Title(stdout, dashboard.Careful, count(len(open), "thing to look at", "things to look at"))
		dashboard.Note(stdout, "A sign of malware can also be in a normal program. So look at each one.")
	}
	if len(skipped) > 0 {
		dashboard.Note(stdout, "It left out "+count(len(skipped), "finding", "findings")+" that you know.")
	}
	if !watching {
		fmt.Fprintln(stdout)
		dashboard.Next(stdout, dashboard.Step{Does: "Look at your downloads and programs too", Command: "oopsdex guard --scan"},
			dashboard.Step{Does: "See if your antivirus program and your firewall are on", Command: "oopsdex guard --protection"})
	}
	if watching {
		watcher := guard.NewWatcher(signs, known)
		watcher.Trust(folders)
		watcher.LookAtStarts(starts, unread) // its findings are above
		return watchComputer(c, watcher, hide, wait, stdout, stderr), nil
	}
	return code, nil
}

// printUnread lists what Oopsdex had no permission to read.
func printUnread(w io.Writer, unread []string) {
	if len(unread) == 0 {
		return
	}
	fmt.Fprintln(w)
	dashboard.Title(w, dashboard.Calm, "It couldn't read these. Mostly, they need an administrator:")
	for _, u := range unread {
		dashboard.Quote(w, "  ", printable(u))
	}
}

// printPythonUnread lists the files of Python environments that Oopsdex couldn't read, with the reason.
func printPythonUnread(w io.Writer, unread []string) {
	if len(unread) == 0 {
		return
	}
	fmt.Fprintln(w)
	dashboard.Title(w, dashboard.Calm, "It couldn't read these files of Python environments:")
	for _, u := range unread {
		dashboard.Quote(w, "  ", printable(u))
	}
}

// printEditorExtensions asks whether somebody knows these extensions. It is a question and no warning.
func printEditorExtensions(w io.Writer, list []guard.Extension) {
	fmt.Fprintln(w)
	dashboard.Title(w, dashboard.Calm, "These extensions came from a file, and not from the store of the editor. Do you know them?")
	for _, e := range list {
		dashboard.Quote(w, "  ", fmt.Sprintf("%s %s (%s)", printable(e.ID), printable(e.Version), e.Editor))
	}
}

// printFinding says why somebody should look at something, and what to do. title comes before the
// title of the finding. others are more signs of the same thing.
func printFinding(w io.Writer, hide *redact.Redactor, title string, f guard.Finding, others ...guard.Finding) {
	command, where, program, script := "", "", "", ""
	switch {
	case f.Setting != nil:
		s := f.Setting
		title += "The hosts file changes where " + printable(s.Name) + " leads"
		command, where = s.Text, fmt.Sprintf("Line %d of %s", s.Line, printable(s.File))
	case f.Start != nil:
		s := f.Start
		title += printable(s.Name + " " + s.Title())
		command, where, program, script = s.Command, startedBy(*s, hide), s.Program, s.Script
	case f.Script != nil:
		s := f.Script
		title += printable(s.Package+" "+s.Version) + " runs something when it is installed"
		command, where = s.Command, fmt.Sprintf("%s in %s", printable(s.When), printable(s.File))
	case f.Python != nil:
		p := f.Python
		who := path.Base(p.File)
		if p.Package != "" {
			who = p.Package + " " + p.Version
		}
		title += printable(who) + " runs something at each start of Python"
		command, where = p.Code, fmt.Sprintf("Line %d of %s in %s", p.Line, printable(path.Base(p.File)), printable(path.Dir(p.File)))
		if p.Via != "" {
			where += fmt.Sprintf("\nLine %d of %s names it, so Python imports it at each start", p.ViaLine, printable(p.Via))
		}
		if p.Package == "" {
			where += "\nNo package has this file in its RECORD."
		}
	default:
		c := f.Connection
		title += fmt.Sprintf("%s talks to %s", printable(c.Name), c.Remote)
		if c.UDP {
			title += " (UDP)"
		}
		command, where, program = c.Program, fmt.Sprintf("Running as PID %d", c.PID), c.Program
	}
	if f.Sign != nil {
		title += ": " + titleInside(f.Sign.Title)
	}
	dashboard.Title(w, dashboard.Careful, title)
	dashboard.Quote(w, "  ", printable(shortened(hide.Line(command))))
	if script != "" {
		dashboard.Quote(w, "  ", "Runs "+printable(hide.Line(script)))
		if filepath.IsAbs(script) {
			program = script // the antivirus program knows Node.js, but maybe not this script
		}
	}
	for line := range strings.SplitSeq(where, "\n") {
		dashboard.Quote(w, "  ", line)
	}
	for _, o := range others {
		dashboard.Note(w, "It also has this sign: "+titleInside(o.Sign.Title))
	}
	fmt.Fprintln(w)
	dashboard.Part(w, "Why", f.Why)
	fmt.Fprintln(w)
	dashboard.Part(w, "Do", f.Do)
	if file, ok := shellWord(runtime.GOOS, program); ok && runtime.GOOS == "windows" && program != "" {
		dashboard.Copy(w, "", "", `& "$env:ProgramFiles\Windows Defender\MpCmdRun.exe" -Scan -ScanType 3 -File `+file)
	}
	if name, ok := shellWord(runtime.GOOS, f.Name()); ok {
		fmt.Fprintln(w)
		dashboard.Copy(w, "", "If you know it, Oopsdex leaves it out until it changes:", "oopsdex guard --trust "+name)
	}
}

// startedBy says what starts a program, and when, if that isn't clear.
func startedBy(s guard.Start, hide *redact.Redactor) string {
	text := "Started by " + printable(s.From)
	if s.Way != guard.WayItself {
		text = "Entry in " + printable(s.From)
	}
	for line := range strings.Lines(s.When) {
		text += "\n" + printable(shortened(hide.Line(strings.TrimSpace(line))))
	}
	return text
}

// shortened cuts a very long command, like a whole script, for the terminal. --json has all of it.
func shortened(text string) string {
	const most = 400
	if letters := []rune(text); len(letters) > most {
		return string(letters[:most]) + "…"
	}
	return text
}

// titleInside is the title of a sign for the middle of a sentence.
func titleInside(title string) string { return strings.ToLower(title[:1]) + title[1:] }

// takeTrust takes --trust with its name out of the arguments.
func takeTrust(args []string) (rest []string, name string, trust bool, err error) {
	for i := 0; i < len(args); i++ {
		value, ok := strings.CutPrefix(args[i], "--trust=")
		if args[i] == "--trust" {
			if i++; i < len(args) {
				value, ok = args[i], true
			}
		} else if !ok {
			rest = append(rest, args[i])
			continue
		}
		if !ok || value == "" {
			return nil, "", false, errors.New(`--trust needs a name from the result, like: oopsdex guard --trust "OneDrive"`)
		}
		name, trust = value, true
	}
	return rest, name, trust, nil
}

func trustIn(name string, found []guard.Finding, known *guard.Known, stdout io.Writer) (int, error) {
	var mine []guard.Finding
	for _, f := range found {
		if strings.EqualFold(f.Name(), name) {
			mine = append(mine, f)
		}
	}
	if len(mine) == 0 {
		if f, ok := guard.ProgramFinding(name); ok { // --watch gives the path of a program
			mine = append(mine, f)
		}
	}
	if len(mine) == 0 {
		return 0, fmt.Errorf("oopsdex guard shows nothing with the name %q", name)
	}
	if err := known.Add(mine...); err != nil {
		return 0, err
	}
	changes := "its command or its file changes"
	if mine[0].Setting != nil || mine[0].Python != nil {
		changes = "the line changes"
	}
	dashboard.Title(stdout, dashboard.Good, "Oopsdex leaves out "+printable(mine[0].Name())+" from now on.")
	dashboard.Note(stdout, "If "+changes+", you see it again.")
	return exitOK, nil
}

// jsonGuard is the --json format of guard. Other tools depend on it: add fields freely, but don't
// rename or remove any.
type jsonGuard struct {
	Findings []jsonSign      `json:"findings"`
	Files    []jsonExtension `json:"extensions_from_a_file"`
	Unread   []string        `json:"unread"`
	Browsers []jsonBrowser   `json:"browser_extensions"`
	NotRead  []string        `json:"browser_files_not_read"`
	Python   []string        `json:"python_unread"` // files of Python environments, with the reason
	Looked   struct {
		Starts       int      `json:"starts"`
		Packages     int      `json:"packages"`
		Scripts      int      `json:"install_scripts"`
		Extensions   int      `json:"extensions"`
		Environments []string `json:"python_environments"` // folders with pyvenv.cfg, relative to the project
		Python       int      `json:"python_packages"`
	} `json:"looked_at"`
}

type jsonSign struct {
	About   string `json:"about"` // "start", "install", "setting" or "python"
	ID      string `json:"id,omitempty"`
	Name    string `json:"name"`
	Command string `json:"command"`
	Program string `json:"program,omitempty"`
	Script  string `json:"script,omitempty"` // what Program runs, if it is something like Node.js
	From    string `json:"from"`
	Title   string `json:"title,omitempty"` // like "x.exe starts in place of app.exe"
	When    string `json:"when,omitempty"`  // when Windows starts it, if it is no usual program that starts by itself
	Why     string `json:"why"`
	Do      string `json:"what_to_do"`
	Line    int    `json:"line,omitempty"`
	Version string `json:"version,omitempty"`  // of the Python package that brought the file
	NamedIn string `json:"named_in,omitempty"` // the .start file that names the module
}

type jsonExtension struct {
	ID      string `json:"id"`
	Version string `json:"version"`
	Editor  string `json:"editor"`
}

func guardJSON(w io.Writer, hide *redact.Redactor, found []guard.Finding, files []guard.Extension, browsers []guard.BrowserExtension, notRead, unread []string, starts, packages, scripts, extensions int, python guard.Python) error {
	out := jsonGuard{Findings: []jsonSign{}, Files: []jsonExtension{}, Unread: append([]string{}, unread...)}
	out.Browsers, out.NotRead = []jsonBrowser{}, append([]string{}, notRead...)
	out.Python, out.Looked.Environments, out.Looked.Python = append([]string{}, python.Unread...), append([]string{}, python.Environments...), python.Packages
	for _, e := range browsers {
		out.Browsers = append(out.Browsers, jsonBrowser(e))
	}
	out.Looked.Starts, out.Looked.Packages, out.Looked.Scripts, out.Looked.Extensions = starts, packages, scripts, extensions
	for _, f := range found {
		out.Findings = append(out.Findings, jsonOfFinding(hide, f))
	}
	for _, e := range files {
		out.Files = append(out.Files, jsonExtension{e.ID, e.Version, e.Editor})
	}
	return writeJSON(w, out)
}

func jsonOfFinding(hide *redact.Redactor, f guard.Finding) jsonSign {
	j := jsonSign{Name: f.Name(), Why: f.Why, Do: f.Do}
	if f.Sign != nil {
		j.ID = f.Sign.ID
	}
	if s := f.Setting; s != nil {
		j.About, j.Command, j.From, j.Line = "setting", hide.Line(s.Text), s.File, s.Line
	} else if s := f.Start; s != nil { // connections are only in --watch, which has no JSON
		j.About, j.Command, j.Program, j.Script, j.From, j.When = handbook.SignStart, hide.Line(s.Command), s.Program, hide.Line(s.Script), s.From, hide.Line(s.When)
		if s.Way != guard.WayItself {
			j.Title = s.Name + " " + s.Title()
		}
	} else if p := f.Python; p != nil {
		j.About, j.Command, j.From, j.Line, j.Version, j.NamedIn = handbook.SignPython, hide.Line(p.Code), p.File, p.Line, p.Version, p.Via
	} else {
		j.About, j.Command, j.From = handbook.SignInstall, hide.Line(f.Script.Command), f.Script.File
	}
	return j
}

// countTrue says how many of the options somebody gave.
func countTrue(options ...bool) int {
	n := 0
	for _, on := range options {
		if on {
			n++
		}
	}
	return n
}
