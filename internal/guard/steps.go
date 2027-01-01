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

// StepAbout says what somebody does in a step, so that an app can put the right button next to it.
type StepAbout string

const (
	StepOther   StepAbout = ""         // there is only something to read
	StepMove    StepAbout = "move"     // the file into the quarantine
	StepOpened  StepAbout = "opened"   // look at OpenedGuide, but only if somebody opened the file
	StepFollow  StepAbout = "follow"   // the same for a file that surely ran
	StepScanAll StepAbout = "scan all" // the antivirus program looks at the whole computer
)

// Step is one step of what to do about a file. Its text is Markdown.
type Step struct {
	Text  string
	About StepAbout
}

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
func (p Program) doAway(system string) Step {
	only := func(text string) Step { return Step{Text: text} }
	switch err := p.CanMove(); {
	case err == nil:
		return Step{"Don't open it. Move it into the quarantine: it can't start there, and you can bring it back.", StepMove}
	case p.Deleted:
		return only("Its file was deleted already, so there is nothing to move. The program ends when you turn the computer off.")
	case p.Contained:
		return only("It runs in a container, or in another closed part of this computer. Stop that container, and delete it.")
	case p.Gone:
		return only("The file isn't there any more. Maybe your antivirus program took it away. Then leave it there.")
	case errors.Is(err, ErrIsApp):
		return only("Don't open it. Put the app into the trash, and empty the trash.")
	case errors.Is(err, ErrUnread):
		return only("Don't open it. Oopsdex can't read this file, so let your antivirus program remove it.")
	case !errors.Is(err, ErrSystemFile):
		return only("Don't open it. Oopsdex can't see for sure where this file is, so let your antivirus program remove it.")
	case system == "windows":
		return only("This file belongs to Windows. Don't delete it yourself: open Windows Security, and let it repair the file.")
	case system == "linux":
		return only("This file belongs to the system. Don't delete it yourself: find out which package it comes from, and install that package again.")
	}
	return only("This file belongs to the system. Don't delete it yourself: install the system again over the old one. Your own files stay.")
}

// Do says what to do now, as a list in Markdown.
func (p Program) Do() string { return numbered(p.Steps()) }

// Steps is Do for an app, which shows a button next to some of the steps.
func (p Program) Steps() []Step {
	var steps []Step
	add := func(text string) { steps = append(steps, Step{Text: text}) }
	switch result := p.Result(); {
	case result == Malware:
		return []Step{p.doAway(runtime.GOOS), {doOpened, StepOpened}, {scanAllNow(p.Scan.By), StepScanAll}, {Text: doDoubt}}
	case result == Unwanted:
		return []Step{p.doAway(runtime.GOOS), {Text: doOthers}, {Text: doDoubt}}
	case result == TestFile:
		add(doTest)
	case p.Gone:
		add("Did your antivirus program take it away? Then leave it there.")
		add(doGetAgain)
	case p.empty():
		add("Wait until the download is finished. If it is finished, delete the file.")
		add(doGetAgain)
	default:
		switch {
		case p.Scan.Partly:
			add("Scan it with an antivirus program first. Maybe none has looked at all of it yet.")
		case !p.Scan.Looked:
			add("Scan it with an antivirus program first. None has looked at it yet.")
		}
		if result == Look {
			add("Did you expect this file, and do you know who made it? If not, don't start it, and delete it.")
			add(doGetAgain)
		} else {
			add("Start it only if you know its maker, and if you got it from the official page.")
		}
		if p.SHA256 != "" {
			add(doCompare)
		}
	}
	return steps
}

// DoRan is Do for a file that somebody opened already. For malware, what it did is more important than the file.
func (p Program) DoRan(families []handbook.Family) string { return numbered(p.StepsRan(families)) }

// StepsRan is DoRan for an app.
func (p Program) StepsRan(families []handbook.Family) []Step {
	if p.Result() != Malware {
		return p.Steps()
	}
	first, onlyGuide := doFirst(p.Scan.kind(families))
	steps := []Step{{Text: first}, {doFollow, StepFollow}}
	if !onlyGuide {
		away := p.doAway(runtime.GOOS)
		away.Text = strings.TrimPrefix(away.Text, "Don't open it. ")
		steps = append(steps, away, Step{scanAllNow(p.Scan.By), StepScanAll}, Step{Text: doDoubt})
	}
	return steps
}

// Do says what to do about this finding, as a list in Markdown.
func (f Found) Do(families []handbook.Family) string { return numbered(f.Steps(families)) }

// Steps is Do for an app.
func (f Found) Steps(families []handbook.Family) []Step {
	var inPlace []Start
	for _, r := range f.Reasons {
		if r.Start != nil && r.Start.Way != WayItself {
			inPlace = append(inPlace, *r.Start)
		}
	}
	switch {
	case len(inPlace) > 0 && f.Result() == Look:
		return placeSteps(inPlace...) // the others say to delete the file, and that can be cmd.exe
	case f.Program == nil:
		return []Step{{Text: "Do you know this program, and do you want that it starts by itself? If not, find out where it came from, and remove it."}}
	case f.Ran():
		return f.Program.StepsRan(families)
	}
	return f.Program.Steps()
}

// Do says what to do after the file was moved away, as a numbered list.
func (k Kept) Do() string { return numbered(k.Steps()) }

// Steps is Do for an app.
func (k Kept) Steps() []Step {
	var steps []Step
	add := func(text string) { steps = append(steps, Step{Text: text}) }
	var repair, others []Step
	for _, s := range k.StartedBy {
		if s.mustStay() {
			repair = append(repair, Step{Text: s.doLeft()})
		} else {
			others = append(others, Step{Text: s.doLeft()})
		}
	}
	switch {
	case k.Result == Malware && k.Running:
		first, onlyGuide := doFirst(k.Kind)
		if steps = []Step{{Text: "It still runs. " + first}, {doFollow, StepFollow}}; onlyGuide {
			return steps
		}
	case k.Running:
		steps, repair = repair, nil // before the computer starts again, so that everybody can log in after that
		add("It still runs. Save your work, and start the computer again. After that, it can't start any more.")
	case k.RunningUnknown:
		add("Oopsdex couldn't find out whether it still runs. If you opened it, it can run until you turn the computer off.")
	}
	steps = append(append(steps, repair...), others...)
	if k.OtherNames > 0 {
		add(fmt.Sprintf("The same file has %s on this disk, and can still start there. Scan the folders that you use: `oopsdex guard --scan ~`. Move each name away that it finds.", counted(k.OtherNames, "more name", "more names")))
	}
	switch k.Result {
	case Malware:
		if !k.Running {
			steps = append(steps, Step{doOpened, StepOpened})
		}
		steps = append(steps, Step{scanAllNow(""), StepScanAll}, Step{Text: doDoubt})
	case Unwanted:
		add(doOthers)
		add(doDoubt)
	case TestFile:
		add("You don't have to do more. It was only a harmless test file.")
	default:
		add("If you need the file and know where it came from, you can bring it back. Otherwise, leave it there: nothing can start there.")
	}
	return steps
}

func numbered(steps []Step) string {
	var lines []string
	for i, s := range steps {
		lines = append(lines, fmt.Sprintf("%d. %s", i+1, s.Text))
	}
	return strings.Join(lines, "\n")
}
