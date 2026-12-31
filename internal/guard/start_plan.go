package guard

import (
	"encoding/xml"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

// Plan says how somebody can start a program after Examine. It starts nothing itself.
type Plan struct {
	Start bool // start it on this computer, as usual

	// Sandbox is the text of a file with the ending .wsb. When somebody opens it, Windows Sandbox shows
	// the folder of the program, and everything that happens there is gone when its window is closed. ""
	// if this computer has no sandbox, or if the program would see a whole drive in it.
	Sandbox string

	Why string // in one or two sentences
}

// StartPlan says how a program may be started. A file can change after Examine, so compare its SHA256
// again right before somebody starts it.
func StartPlan(program Program) Plan {
	windows := os.Getenv("SYSTEMROOT")
	sandbox := runtime.GOOS == "windows" && filepath.IsAbs(windows) && isFile(filepath.Join(windows, `System32\WindowsSandbox.exe`))
	return startPlan(program, runtime.GOOS, sandbox)
}

func startPlan(p Program, system string, sandbox bool) Plan {
	var plan Plan
	foreign, malware := p.Kind.starts() && !p.runsOn(system), p.Result() == Malware
	there := !p.Gone && !p.empty()
	if sandbox && there && !foreign {
		plan.Sandbox = sandboxFile(p.File)
	}
	const everything = "It can do everything that you can do on this computer."
	unscanned := "No antivirus program looked at this program."
	if p.Scan.Partly {
		unscanned = "The antivirus program found nothing, but maybe it didn't look at all of this program."
	}
	switch {
	case malware && plan.Sandbox != "":
		plan.Why = "The antivirus program warns about this file, so it may only start in Windows Sandbox."
	case malware:
		plan.Why = "The antivirus program warns about this file, so Oopsdex doesn't start it."
	case !there:
		plan.Why = p.Scan.Problem
	case foreign:
		plan.Why = "It is " + p.What() + ". This computer can't start it."
	case p.Kind == KindOther:
		plan.Why = "It is " + p.What() + ", so Oopsdex doesn't start it."
	case !p.Kind.starts():
		plan.Why = "It is " + p.What() + ". There is nothing to start."
	case p.Result() == Look && !p.Scan.Looked:
		plan.Start = true
		plan.Why = "There are reasons to be careful. " + unscanned + " " + everything
	case p.Result() == Look:
		plan.Start = true
		plan.Why = "There are reasons to be careful. " + everything
	case p.Result() == NotScanned:
		plan.Start = true
		plan.Why = unscanned + " So nobody knows whether there is malware in it. " + everything
	default:
		plan.Start = true
		plan.Why = "Oopsdex found nothing, but this doesn't prove that the program is fine. " + everything
	}
	switch {
	case plan.Sandbox != "" && (malware || plan.Start):
		plan.Why += " In Windows Sandbox, it has no internet and can't change your files. But it can read the other files in its folder, so put it into a new folder first."
	case sandbox && there && !foreign && (malware || plan.Start):
		plan.Why += " For Windows Sandbox, put it into a new folder on this computer first. Here, it could read the whole drive."
	}
	return plan
}

// runsOn says whether a system can start this kind of file.
func (p Program) runsOn(system string) bool {
	switch p.Kind {
	case KindWindowsProgram, KindWindowsInstaller:
		return system == "windows"
	case KindMacProgram, KindMacApp, KindMacImage, KindMacInstaller:
		return system == "darwin"
	case KindLinuxProgram, KindAppImage, KindLinuxPackage:
		return system == "linux"
	case KindShortcut:
		return p.Type == "Windows" && system == "windows" || p.Type == "Linux" && system == "linux"
	case KindScript:
		onlyWindows := slices.Contains([]string{"Windows batch", "VBScript", "Windows Script", "HTML application", "Windows registry"}, p.Type)
		return !onlyWindows && (p.Type != "AppleScript" || system == "darwin") || onlyWindows && system == "windows"
	}
	return p.Kind == KindJava
}

// sandboxFile is the text of a .wsb file. The sandbox has no network and can only read the folder of the
// program. It sees the other files in that folder too, but it can't send them anywhere. Directly on a drive
// or in the network, that would be too much, and it gives "".
func sandboxFile(file string) string {
	folder := strings.TrimRight(file[:strings.LastIndexAny(file, `\/`)+1], `\/`)
	if len(folder) <= len("C:") || strings.HasPrefix(folder, `\\`) || strings.HasPrefix(folder, "//") {
		return ""
	}
	var safe strings.Builder
	xml.EscapeText(&safe, []byte(folder))
	return `<Configuration>
  <Networking>Disable</Networking>
  <VGpu>Disable</VGpu>
  <ProtectedClient>Enable</ProtectedClient>
  <ClipboardRedirection>Disable</ClipboardRedirection>
  <AudioInput>Disable</AudioInput>
  <VideoInput>Disable</VideoInput>
  <MappedFolders>
    <MappedFolder>
      <HostFolder>` + safe.String() + `</HostFolder>
      <ReadOnly>true</ReadOnly>
    </MappedFolder>
  </MappedFolders>
</Configuration>
`
}
