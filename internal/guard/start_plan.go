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
	// if this computer has no sandbox.
	Sandbox string

	Why string // in one or two sentences
}

// StartPlan says how a program may be started. A file can change after Examine, so compare its SHA256
// again right before somebody starts it.
func StartPlan(program Program) Plan {
	sandbox := runtime.GOOS == "windows" && isFile(filepath.Join(os.Getenv("SYSTEMROOT"), `System32\WindowsSandbox.exe`))
	return startPlan(program, runtime.GOOS, sandbox)
}

func startPlan(p Program, system string, sandbox bool) Plan {
	var plan Plan
	foreign := p.Kind.starts() && !p.runsOn(system)
	if sandbox && !foreign {
		plan.Sandbox = sandboxFile(p.File)
	}
	switch {
	case p.Result() == Malware && plan.Sandbox != "":
		plan.Why = "The antivirus program warns about this file, so it may only start in Windows Sandbox. It has no internet there, and it can't change your files."
	case p.Result() == Malware:
		plan.Why = "The antivirus program warns about this file, so Oopsdex doesn't start it."
	case foreign:
		plan.Why = "It is " + p.What() + ". This computer can't start it."
	case !p.Kind.starts():
		plan.Why = "It is " + p.What() + ". There is nothing to start."
	case p.Result() == Look:
		plan.Start = true
		plan.Why = "There are reasons to be careful. A program that starts can do everything that you can do on this computer."
	default:
		plan.Start = true
		plan.Why = "Oopsdex found nothing, but this doesn't prove that the program is fine. It can do everything that you can do on this computer."
	}
	if plan.Start && plan.Sandbox != "" {
		plan.Why += " In Windows Sandbox, it has no internet and can't change your files."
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
// program. It sees the other files in that folder too, but it can't send them anywhere.
func sandboxFile(file string) string {
	folder := file[:strings.LastIndexAny(file, `\/`)+1]
	if len(folder) > len(`C:\`) {
		folder = folder[:len(folder)-1]
	}
	var safe strings.Builder
	xml.EscapeText(&safe, []byte(folder))
	return `<Configuration>
  <Networking>Disable</Networking>
  <VGpu>Disable</VGpu>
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
