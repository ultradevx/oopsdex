package guard

import (
	"cmp"
	"path"
	"regexp"
	"slices"
	"strings"
)

// Way says how a program gets started. Most programs in Starts start by themselves, but Windows has
// places where a program takes the place of another one.
type Way int

const (
	WayItself  Way = iota // with the computer, when somebody logs in, or at certain times
	WayService            // a service of Windows
	WayEvent              // an event of WMI starts it
	WayScript             // an event of WMI runs a script that is in the entry itself
	WayInstead            // it starts in place of the program that somebody opens
	WayAfter              // it starts when another program ends
	WayLogin              // Winlogon starts it when somebody logs in
	WayWindows            // it is loaded into every program with a window
	WayObject             // it is loaded in place of another file, for a COM object
)

// Title says in a few words what the program does, for a sentence that begins with its name.
func (s Start) Title() string {
	switch s.Way {
	case WayService:
		return "runs as a service"
	case WayEvent:
		return "starts when something happens"
	case WayScript:
		return "runs a script when something happens"
	case WayInstead:
		return "starts in place of " + s.Of
	case WayAfter:
		return "starts after " + s.Of
	case WayLogin:
		return "starts when somebody logs in"
	case WayWindows:
		return "is loaded into every program with a window"
	case WayObject:
		return "is loaded in place of " + s.Of
	}
	return "starts by itself"
}

// Strange is a title for a program with a sign that isn't from the handbook. It begins with its name too.
func (s Start) Strange() string {
	if s.Way == WayItself {
		return "starts by itself from an unusual place"
	}
	return s.Title()
}

// judgeWay says why somebody should look at a program because of the place that starts it, or "". Many
// good programs use these places too, so an entry alone is no reason.
func (s Start) judgeWay() (short, why string) {
	switch {
	case s.Way == WayScript:
		return "its script is only in this entry", "The whole script is in this entry, so there is no file that an antivirus program could look at. Malware likes that, and few good programs do it."
	case s.Way == WayLogin && !s.Normal:
		return "where normally only Windows is", "Normally, there is only a program of Windows in this place. Malware adds itself here to start each time somebody logs in. A computer that shows only one app, like in a shop, can be like this too."
	case s.Way == WayWindows:
		return "it can read what you type", "Every program with a window loads this file, so it can read what you type there. New programs don't use this place any more, but malware does."
	case s.Way == WayInstead && slices.Contains(loginTools, strings.ToLower(baseName(s.Of))) && slices.Contains(shells, strings.ToLower(baseName(s.Program))):
		return "it opens without a password", "Windows can open " + s.Of + " before anybody logs in. With this entry, everybody in front of the computer can run commands without a password."
	case s.Signed == Unsigned && s.takesPlace():
		return "nobody signed it", "Nobody signed it, so its maker isn't confirmed, and it runs when you use another program."
	}
	return "", ""
}

// placeSteps says what to do about entries in one of these places. Who made the file says little here: cmd.exe of
// Windows can be a backdoor in the place of another program, and nobody may delete it because of that.
func placeSteps(starts ...Start) []Step {
	steps := []Step{
		{Text: "Don't delete anything yet. The file in such an entry can be a part of Windows, and Windows needs it. Malware uses such files too, so a file from Microsoft doesn't make the entry good."},
		{doScanAll("windows", false), StepScanAll},
		{Text: "Do you know who made this entry, like your company or a program that you installed yourself? If not, let somebody look at it who knows computers well, also if the scan finds nothing."},
	}
	for i, s := range starts {
		if s.mustStay() && !slices.ContainsFunc(starts[:i], func(o Start) bool { return o.From == s.From }) {
			steps = append(steps, Step{Text: s.doRepair()})
		}
	}
	return steps
}

// mustStay says whether Windows can't do without this entry, like the ones of Winlogon. If malware is in it, somebody
// has to set it back. Without the entry, nobody can log in any more.
func (s Start) mustStay() bool { return s.Way == WayLogin && s.Usual != "" }

// entry gives the name of the entry, what happens without it, and what Windows has there, for an entry that must stay.
func (s Start) entry() (name, without, usual string) {
	name, without = s.From[strings.LastIndexByte(s.From, '\\')+1:], "nobody can log in to Windows"
	if name == "Shell" {
		without = "Windows can't show the desktop after the login"
	}
	usual = "`" + s.Usual + "`"
	if strings.HasSuffix(s.Usual, ",") {
		usual += " with the comma at the end"
	}
	return name, without, usual
}

// doRepair is the step for an entry that must stay.
func (s Start) doRepair() string {
	name, without, usual := s.entry()
	return "Never delete the entry `" + name + "` itself: without it, " + without + ". If something is in it that doesn't belong there, set it back to what Windows has: " +
		usual + ". If you aren't sure, ask somebody who knows Windows before you change it."
}

// doLeft says what to do about an entry whose file is in the quarantine now.
func (s Start) doLeft() string {
	switch {
	case s.mustStay():
		name, without, usual := s.entry()
		return "The entry `" + name + "` of Windows still tries to start this file: " + s.From + ". Don't delete the entry: without it, " + without +
			". Set it back to what Windows has, before you log out or start the computer again: " + usual + ". If you aren't sure, ask somebody who knows Windows."
	case s.Way != WayItself:
		return "Something still tries to start it: " + s.From + ". The file isn't there any more, but Windows needs some of the entries in this place. " +
			"So don't delete it yourself: let somebody look at it who knows computers well."
	}
	return "Something still tries to start it: " + s.From + ". The file isn't there any more, so this does nothing. Remove it too."
}

// doOtherPlace comes after the steps of a sign from the handbook, which are for the programs in the Task Manager.
const doOtherPlace = "This entry isn't in the `Startup apps`, because it is in another place of Windows. Don't change it there yourself: after a mistake, Windows may not start as usual. Let somebody do it who knows computers well."

// takesPlace says whether the program runs because somebody uses another one. Then its signature matters
// in every folder.
func (s Start) takesPlace() bool {
	return s.Way == WayInstead || s.Way == WayAfter || s.Way == WayObject
}

var (
	// loginTools are the programs that Windows can open on the screen for the password.
	loginTools = []string{"sethc.exe", "utilman.exe", "osk.exe", "magnify.exe", "narrator.exe", "displayswitch.exe", "atbroker.exe"}
	shells     = []string{"cmd.exe", "powershell.exe", "pwsh.exe", "explorer.exe", "taskmgr.exe", "mmc.exe"}
)

// winPaths finds the whole path of a file as Windows does.
type winPaths struct {
	windows string // like C:\Windows
	exists  func(file string) bool
}

// full gives the whole path of a file that the registry names in one of the ways of Windows.
func (p winPaths) full(file string) string {
	file = strings.Trim(strings.TrimSpace(file), `"`)
	if rest, ok := cutFold(file, `\??\UNC\`); ok {
		return `\\` + rest // on another computer, which stat has to see
	}
	file = strings.TrimPrefix(file, `\??\`)
	if rest, ok := cutFold(file, `\SystemRoot\`); ok {
		return p.windows + `\` + rest
	}
	if _, ok := cutFold(file, `system32\`); ok {
		return p.windows + `\` + file
	}
	if file != "" && !strings.ContainsAny(file, `\/:`) {
		names := []string{file}
		if path.Ext(file) == "" {
			names = append(names, file+".exe", file+".dll")
		}
		for _, folder := range []string{`\System32\`, `\`} {
			for _, name := range names {
				if whole := p.windows + folder + name; p.exists(whole) {
					return whole
				}
			}
		}
	}
	return file
}

// command gives the whole path of the program that a command starts, and the script that this program runs. script is
// "" if it runs none. See scriptOf.
func (p winPaths) command(text string) (program, script string) {
	return p.program(windowsCommand(text))
}

// program is command for one that is split already.
func (p winPaths) program(command []string) (program, script string) {
	if len(command) == 0 {
		return "", ""
	}
	script = scriptOf(command)
	if strings.ContainsAny(script, `\/`) { // without a folder, it could be anywhere
		script = p.full(script)
	}
	return p.full(command[0]), script
}

func cutFold(text, start string) (rest string, ok bool) {
	if len(text) < len(start) || !strings.EqualFold(text[:len(start)], start) {
		return text, false
	}
	return text[len(start):], true
}

// service is a key in HKLM\SYSTEM\CurrentControlSet\Services.
type service struct {
	Name, Image, DLL string
	Type, Start      uint64
	NoDLL            bool // nobody could read where its DLL is
}

const (
	serviceProgram  = 0x30 // the bits of Type for a program. The others are drivers
	serviceInstance = 0x80 // Windows makes a copy of some services for each user
	serviceOff      = 4
	servicesKey     = `HKLM\SYSTEM\CurrentControlSet\Services`
)

// readServices gives the programs of the services that are switched on. Drivers are no programs, so they
// are not in it.
func readServices(list []service, p winPaths) []Start {
	images := map[string]string{}
	for _, s := range list {
		images[strings.ToLower(s.Name)] = s.Image
	}
	var out []Start
	for _, s := range list {
		if s.Type&serviceProgram == 0 || s.Start == serviceOff || s.Image == "" {
			continue
		}
		if i := strings.LastIndexByte(s.Name, '_'); s.Type&serviceInstance != 0 && i > 0 && images[strings.ToLower(s.Name[:i])] == s.Image {
			continue // the service that it is a copy of is in the list
		}
		program, script := p.command(s.Image)
		start := Start{Name: s.Name, Way: WayService, Command: s.Image, Program: program, Script: script, From: servicesKey + `\` + s.Name,
			When: "Windows starts it together with the computer."}
		if s.Start > 2 {
			start.When = "Windows starts it when something needs it."
		}
		if strings.EqualFold(start.Program, p.windows+`\System32\svchost.exe`) || strings.EqualFold(start.Program, p.windows+`\SysWOW64\svchost.exe`) {
			switch {
			case s.DLL != "":
				start.Program = p.full(s.DLL)
				start.Command = start.Program
				start.When += " It is loaded into svchost.exe, a program of Windows for many services."
			case s.NoDLL:
				start.When += " Oopsdex couldn't read which file svchost.exe loads for it."
			}
		}
		out = append(out, start)
	}
	return out
}

const (
	imageKey = `HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Image File Execution Options`
	exitKey  = `HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\SilentProcessExit`
	loginKey = `Software\Microsoft\Windows NT\CurrentVersion\Winlogon`
)

// readInstead reads the value Debugger. key is the part of the key after imageKey, and of the program that
// somebody opens.
func readInstead(key, of, command string, p winPaths) Start {
	program, script := p.command(command)
	return Start{Name: baseName(program), Way: WayInstead, Of: of, Command: command, Program: program, Script: script, From: imageKey + `\` + key,
		When: "Windows starts it each time somebody opens " + of + "."}
}

// readAfter reads the value MonitorProcess.
func readAfter(of, command string, p winPaths) Start {
	program, script := p.command(command)
	return Start{Name: baseName(program), Way: WayAfter, Of: of, Command: command, Program: program, Script: script, From: exitKey + `\` + of,
		When: "Windows starts it each time " + of + " ends."}
}

// readLogin reads the value Shell or Userinit of Winlogon. It has one or more commands with a comma between
// them, and normally only the one of Windows.
func readLogin(root, value, text string, p winPaths) []Start {
	normal := map[string]string{"Shell": `\explorer.exe`, "Userinit": `\System32\userinit.exe`}[value]
	usual := map[string]string{"Shell": "explorer.exe", "Userinit": p.windows + `\system32\userinit.exe,`}[value]
	var out []Start
	for command := range strings.SplitSeq(text, ",") {
		command = strings.TrimSpace(command)
		if command == "" {
			continue
		}
		program, script := p.command(command)
		if strings.EqualFold(program, baseName(normal)) {
			program = p.windows + normal
		}
		out = append(out, Start{Name: baseName(program), Way: WayLogin, Command: command, Program: program, Script: script, From: root + `\` + loginKey + `\` + value,
			Usual:  usual,
			Normal: strings.EqualFold(program, p.windows+normal) && strings.EqualFold(strings.Trim(command, `"`), programOf(command)),
			When:   "Windows starts it each time somebody logs in."})
	}
	return out
}

// readAppInit reads the value AppInit_DLLs. There can be a space or a comma between the files, so a path
// has no spaces.
func readAppInit(key, text string, secure bool, p winPaths) []Start {
	var out []Start
	for _, file := range strings.FieldsFunc(text, func(r rune) bool { return r == ' ' || r == ',' }) {
		file = p.full(file)
		s := Start{Name: baseName(file), Way: WayWindows, Command: file, Program: file, From: key + `\AppInit_DLLs`,
			When: "Windows loads it each time a program with a window starts."}
		if secure {
			s.When += " At the moment, Windows ignores this entry, because Secure Boot is on."
		}
		out = append(out, s)
	}
	return out
}

// libraryKey is the key of a COM object with a file that other programs load.
const libraryKey = "InprocServer32"

// object is where a COM object has its file, in libraryKey or a key like it.
type object struct {
	Server   string // the file, or a command
	CodeBase string // for .NET. Then Server is only mscoree.dll, which loads this file
}

// file gives the file of the object, and the script that it runs. library says that the key only has the path of a file,
// so all of it is the path: it can have spaces without " around it, and every ending, like .ocx. The other keys have a
// command.
func (o object) file(p winPaths, library bool) (program, script string) {
	file := p.full(o.Server)
	if strings.EqualFold(baseName(file), "mscoree.dll") && o.CodeBase != "" {
		rest, ok := cutFold(o.CodeBase, "file:///")
		if ok {
			return strings.ReplaceAll(rest, "/", `\`), ""
		}
		return o.CodeBase, ""
	}
	if library || strings.EqualFold(path.Ext(file), ".dll") {
		return file, ""
	}
	return p.command(o.Server)
}

// readObject compares a COM object of the user with the one of the computer. Programs that ask for it get
// the one of the user. It is only interesting if both are there and have different files.
func readObject(from, id string, user, computer object, p winPaths) (Start, bool) {
	library := strings.HasSuffix(from, `\`+libraryKey)
	mine, script := user.file(p, library)
	theirs, theirScript := computer.file(p, library)
	if mine == "" || theirs == "" || strings.EqualFold(mine, theirs) && strings.EqualFold(script, theirScript) {
		return Start{}, false
	}
	if theirScript != "" { // Node.js is only what runs it
		theirs = theirScript
	}
	command := user.Server
	if user.CodeBase != "" {
		command += " " + user.CodeBase
	}
	return Start{Name: baseName(mine), Way: WayObject, Of: baseName(theirs), Command: command, Program: mine, Script: script, From: from,
		When: "Your programs load it each time they ask Windows for the COM object " + id + ". For other users, that is " + theirs + "."}, true
}

// consumer is what WMI starts, filter is the event, and binding brings the two together.
type (
	consumer struct {
		Class, Name          string
		Template, Program    string // of a CommandLineEventConsumer
		Script, File, Engine string // of an ActiveScriptEventConsumer
	}
	filter  struct{ Name, Query string }
	binding struct{ Consumer, Filter string }
)

// readConsumers gives what the events of WMI in one namespace start. The other kinds of consumers only
// write to a log or send an email.
func readConsumers(namespace string, consumers []consumer, filters []filter, bindings []binding, p winPaths) []Start {
	queries := map[string]string{}
	for _, f := range filters {
		queries[strings.ToLower(f.Name)] = f.Query
	}
	var out []Start
	for _, c := range consumers {
		s := Start{Name: c.Name, From: "WMI: " + namespace + ": " + c.Class + " " + c.Name}
		switch {
		case c.Class == "CommandLineEventConsumer" && (c.Template != "" || c.Program != ""):
			command := windowsCommand(c.Template)
			switch {
			case c.Program == "":
			case len(command) == 0:
				command = []string{c.Program}
			default:
				command[0] = c.Program // this one starts, whatever the command says
			}
			s.Way, s.Command = WayEvent, cmp.Or(c.Template, c.Program)
			s.Program, s.Script = p.program(command)
		case c.Class == "ActiveScriptEventConsumer" && c.Script != "":
			s.Way, s.Command = WayScript, c.Script
		case c.Class == "ActiveScriptEventConsumer" && c.File != "":
			s.Way, s.Command, s.Program = WayEvent, c.File, p.full(c.File)
		default:
			continue
		}
		var when []string
		for _, b := range bindings {
			class, name := reference(b.Consumer)
			if !strings.EqualFold(class, c.Class) || !strings.EqualFold(name, c.Name) {
				continue
			}
			_, name = reference(b.Filter)
			query := strings.Join(strings.Fields(queries[strings.ToLower(name)]), " ")
			text := "WMI, a part of Windows, starts it " + eventOf(query)
			if query != "" {
				text += ": " + query
			}
			when = append(when, text)
		}
		s.When = strings.Join(when, "\n")
		if len(when) == 0 {
			s.When = "WMI, a part of Windows, can start it. At the moment, it has no event that does."
		}
		out = append(out, s)
	}
	return out
}

var wmiReference = regexp.MustCompile(`(\w+)\.Name="((?:[^"\\]|\\.)*)"`)

// reference reads the path of a WMI object, like CommandLineEventConsumer.Name="Updater".
func reference(text string) (class, name string) {
	m := wmiReference.FindStringSubmatch(text)
	if m == nil {
		return "", ""
	}
	return m[1], strings.NewReplacer(`\\`, `\`, `\"`, `"`).Replace(m[2])
}

// eventOf says in a few words what a query of WMI waits for.
func eventOf(query string) string {
	q := strings.ToLower(query)
	has := func(parts ...string) bool {
		return slices.ContainsFunc(parts, func(part string) bool { return strings.Contains(q, part) })
	}
	switch {
	case has("win32_localtime", "win32_utctime", "win32_perfformatteddata", "win32_perfrawdata", "__timerevent"):
		return "at certain times"
	case has("win32_processstoptrace"), has("'win32_process'") && has("__instancedeletionevent"):
		return "when a program ends"
	case has("win32_processstarttrace"), has("'win32_process'") && has("__instancecreationevent"):
		return "when a program starts"
	case has("win32_logonsession", "win32_loggedonuser"):
		return "when somebody logs in"
	case has("win32_volumechangeevent", "win32_logicaldisk", "win32_diskdrive", "win32_usb"):
		return "when somebody connects a drive"
	case has("registrykeychangeevent", "registryvaluechangeevent", "registrytreechangeevent"):
		return "when something in the registry changes"
	}
	return "when something happens on this computer"
}

// unreadConsumers says why an answer of WMI counts as unread, or "". Windows itself has a consumer in
// root\subscription, so without an administrator, an empty answer means that WMI hides them.
func unreadConsumers(namespace string, all int, administrator bool, err error) string {
	switch {
	case err != nil:
		return "WMI: " + namespace
	case all == 0 && !administrator && strings.EqualFold(namespace, `root\subscription`):
		return "WMI: " + namespace
	}
	return ""
}
