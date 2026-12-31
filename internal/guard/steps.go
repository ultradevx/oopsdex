package guard

import (
	"errors"
	"fmt"
	"runtime"
	"strings"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

const (
	doCompare = `If its maker shows a SHA-256 for the file, compare it with the SHA-256 of this file. They must be
   exactly the same.`
	doGetAgain = `If you need the program, get it again from the official page of its maker. Don't take an address from an
   ad, a chat or a video.`

	// These are for malware. OpenedGuide has the steps for somebody who opened it.
	doOpened = "Did you open it already? Then it isn't enough that the file is gone. There is more to do."
	doDoubt  = `An antivirus program can be wrong too. But don't believe a website, a video or a chat that says so, or that
   wants you to turn it off: criminals do that for their own files. If you know the company that made it, ask on its official website.`
	doFollow = "Now follow the steps for a computer where it ran. They are more important than the file."

	doOthers = "Such programs mostly come along with others. Look at the list of your installed programs, and remove what you don't know."
	doTest   = "You don't have to do anything. The file only shows that your antivirus program works, and you can delete it."
)

// doScanAll says how somebody lets an antivirus program look at everything. scanner says whether Oopsdex can ask one.
func doScanAll(system string, scanner bool) string {
	switch {
	case system == "windows":
		return "Let Windows look at the whole computer: open Windows Security, Virus & threat protection, and Scan options. Choose Full scan. This can take some hours."
	case scanner:
		return "Let ClamAV look at all your files: `oopsdex guard --scan ~`. This can take some hours. If it finds more, move each file into the quarantine."
	}
	return "Let an antivirus program look at all your files. `oopsdex guard --protection antivirus` shows how to get one."
}

// scanAllNow is doScanAll for this computer. by is who found the malware, if somebody knows it.
func scanAllNow(by string) string { return doScanAll(runtime.GOOS, by == clamName || hasScanner()) }

// doFirst is the first step if this kind of malware ran. It is the same as in the guide of the kind. onlyGuide means that
// nothing else comes before the guide: somebody who cleans up first can make it worse.
func doFirst(kind string) (step string, onlyGuide bool) {
	switch kind {
	case "wiper":
		return "Turn this computer off now: hold the power button until it is dark. Each second that it runs, more files can be lost. Don't start it again.", true
	case "package":
		return "Turn this computer off now, before you delete any token. Some of this malware deletes all your files when its stolen token stops working.", true
	case "factory":
		return "Think of the people first. If a machine does something strange, use the emergency stop. Then tell the person in charge.", true
	case "server":
		return "Take the server out of the network: close it with the firewall of your hoster, and leave only your own address open. Don't turn it off.", true
	case "bank":
		return "Call your bank now, with the number on your card. Then pull the network cable out of this computer and turn its Wi-Fi off.", false
	}
	return "Take this computer offline now: pull the network cable out and turn the Wi-Fi off. Don't type a password on it.", false
}

// doAway is the first step for a file that an antivirus program warns about: how it goes away.
func (p Program) doAway(system string) string {
	switch err := p.CanMove(); {
	case err == nil:
		return "Don't open it. Move it into the quarantine: it can't start there, and you can bring it back."
	case p.Deleted:
		return "Its file was deleted already, so there is nothing to move. The program ends when you turn the computer off."
	case p.Contained:
		return "It runs in a container, or in another closed part of this computer. Stop that container, and delete it."
	case p.Gone:
		return "The file isn't there any more. Maybe your antivirus program took it away. Then leave it there."
	case errors.Is(err, ErrIsApp):
		return "Don't open it. Put the app into the trash, and empty the trash."
	case errors.Is(err, ErrUnread):
		return "Don't open it. Oopsdex can't read this file, so let your antivirus program remove it."
	case !errors.Is(err, ErrSystemFile):
		return "Don't open it. Oopsdex can't see for sure where this file is, so let your antivirus program remove it."
	case system == "windows":
		return "This file belongs to Windows. Don't delete it yourself: open Windows Security, and let it repair the file."
	case system == "linux":
		return "This file belongs to the system. Don't delete it yourself: find out which package it comes from, and install that package again."
	}
	return "This file belongs to the system. Don't delete it yourself: install the system again over the old one. Your own files stay."
}

// Do says what to do now, as a list in Markdown.
func (p Program) Do() string {
	var steps []string
	switch result := p.Result(); {
	case result == Malware:
		steps = []string{p.doAway(runtime.GOOS), doOpened, scanAllNow(p.Scan.By), doDoubt}
	case result == Unwanted:
		steps = []string{p.doAway(runtime.GOOS), doOthers, doDoubt}
	case result == TestFile:
		steps = []string{doTest}
	case p.Gone:
		steps = []string{"Did your antivirus program take it away? Then leave it there.", doGetAgain}
	case p.empty():
		steps = []string{"Wait until the download is finished. If it is finished, delete the file.", doGetAgain}
	default:
		switch {
		case p.Scan.Partly:
			steps = append(steps, "Scan it with an antivirus program first. Maybe none has looked at all of it yet.")
		case !p.Scan.Looked:
			steps = append(steps, "Scan it with an antivirus program first. None has looked at it yet.")
		}
		if result == Look {
			steps = append(steps, "Did you expect this file, and do you know who made it? If not, don't start it, and delete it.", doGetAgain)
		} else {
			steps = append(steps, "Start it only if you know its maker, and if you got it from the official page.")
		}
		if p.SHA256 != "" {
			steps = append(steps, doCompare)
		}
	}
	return numbered(steps)
}

// DoRan is Do for a file that somebody opened already. For malware, what it did is more important than the file.
func (p Program) DoRan(families []handbook.Family) string {
	if p.Result() != Malware {
		return p.Do()
	}
	first, onlyGuide := doFirst(p.Scan.kind(families))
	steps := []string{first, doFollow}
	if !onlyGuide {
		away := strings.TrimPrefix(p.doAway(runtime.GOOS), "Don't open it. ")
		steps = append(steps, away, scanAllNow(p.Scan.By), doDoubt)
	}
	return numbered(steps)
}

// Do says what to do about this finding, as a list in Markdown.
func (f Found) Do(families []handbook.Family) string {
	switch {
	case f.Program == nil:
		return numbered([]string{"Do you know this program, and do you want that it starts by itself? If not, find out where it came from, and remove it."})
	case f.Ran():
		return f.Program.DoRan(families)
	}
	return f.Program.Do()
}

// Do says what to do after the file was moved away, as a numbered list.
func (k Kept) Do() string {
	var steps []string
	switch {
	case k.Result == Malware && k.Running:
		first, onlyGuide := doFirst(k.Kind)
		if steps = []string{"It still runs. " + first, doFollow}; onlyGuide {
			return numbered(steps)
		}
	case k.Running:
		steps = append(steps, "It still runs. Save your work, and start the computer again. After that, it can't start any more.")
	case k.RunningUnknown:
		steps = append(steps, "Oopsdex couldn't find out whether it still runs. If you opened it, it can run until you turn the computer off.")
	}
	for _, by := range k.StartedBy {
		steps = append(steps, fmt.Sprintf("Something still tries to start it: %s. The file isn't there any more, so this does nothing. Remove it too.", by))
	}
	if k.OtherNames > 0 {
		steps = append(steps, fmt.Sprintf("The same file has %s on this disk, and can still start there. Scan the folders that you use: `oopsdex guard --scan ~`. Move each name away that it finds.", counted(k.OtherNames, "more name", "more names")))
	}
	switch k.Result {
	case Malware:
		if !k.Running {
			steps = append(steps, doOpened)
		}
		steps = append(steps, scanAllNow(""), doDoubt)
	case Unwanted:
		steps = append(steps, doOthers, doDoubt)
	case TestFile:
		steps = append(steps, "You don't have to do more. It was only a harmless test file.")
	default:
		steps = append(steps, "If you need the file and know where it came from, you can bring it back. Otherwise, leave it there: nothing can start there.")
	}
	return numbered(steps)
}

func numbered(steps []string) string {
	for i := range steps {
		steps[i] = fmt.Sprintf("%d. %s", i+1, steps[i])
	}
	return strings.Join(steps, "\n")
}
