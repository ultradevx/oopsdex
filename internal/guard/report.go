package guard

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"
)

// Report is what a scan looked at, what it found, and what nobody looked at.
type Report struct {
	Place     string // the file or folder that somebody chose. "" after a quick scan
	Started   time.Time
	Ended     time.Time
	Stopped   bool   // somebody stopped it before the end
	Antivirus string // which antivirus program answered, like "Microsoft Defender". "" if none did

	// NoAntivirus means that none can answer: it isn't there, it is off, or it has no list of malware. Then
	// AntivirusGuide has the steps.
	NoAntivirus bool

	Parts      []Part
	Findings   []Found     // the worst first
	Extensions []Extension // extensions of an editor that came from a file and not from its store
	Known      int         // how many findings it left out, because somebody knows them
}

// PartID says which part of a scan it is.
type PartID string

const (
	PartStarts     PartID = "starts"
	PartRunning    PartID = "running"
	PartDownloads  PartID = "downloads"
	PartDesktop    PartID = "desktop"
	PartExtensions PartID = "extensions"
	PartChosen     PartID = "chosen"
)

// partTexts has the title of each part, what is counted in it, and where something is that was found there.
var partTexts = map[PartID]struct{ title, one, many, where string }{
	PartStarts:     {"Starts by itself", "program", "programs", "starts by itself"},
	PartRunning:    {"Running now", "program", "programs", "is running"},
	PartDownloads:  {"Downloads", "file", "files", "is in your downloads"},
	PartDesktop:    {"Desktop", "file", "files", "is on your desktop"},
	PartExtensions: {"Editor extensions", "extension", "extensions", ""},
	PartChosen:     {"What you chose", "file", "files", "is in what you chose"},
}

// Part is one part of a scan.
type Part struct {
	ID      PartID
	Title   string // like "Downloads"
	Folders []string
	Total   int  // how many programs or files it has. It grows while Oopsdex still looks for them
	Done    int  // how many are finished
	Ready   bool // the part is over

	Scanned int // how many the antivirus program looked at completely
	Malware int // how many it knows as malware
	Mild    int // how many it warns about, but only as an unwanted program or as a test file
	Look    int // how many have a reason to be careful

	Missed []Missed // what nobody looked at
	Unread []string // places that need an administrator, so nobody knows what is there
}

// Reason says why nobody looked at something.
type Reason string

const (
	ReasonAntivirus  Reason = "no antivirus" // no antivirus program gave an answer
	ReasonPartly     Reason = "partly"       // it found nothing, but maybe it only looked at a part
	ReasonBig        Reason = "too big"
	ReasonMany       Reason = "too many"
	ReasonSlow       Reason = "too slow"
	ReasonPermission Reason = "no permission"
	ReasonUnreadable Reason = "unreadable"
	ReasonNetwork    Reason = "network"
	ReasonCloud      Reason = "cloud"
	ReasonGone       Reason = "gone"
	ReasonChanged    Reason = "changed"
	ReasonStopped    Reason = "stopped"
	ReasonDeleted    Reason = "deleted" // it runs, but its file was deleted, so nobody can look at it

	// These are only for information. There is nothing in them that somebody could start, or the antivirus
	// program looked at them, or a quick scan isn't for them.
	ReasonLink    Reason = "link"
	ReasonSpecial Reason = "special"           // a pipe, a device or a folder of the system without real files
	ReasonNoFile  Reason = "no file"           // it should start by itself, but its file isn't there
	ReasonKept    Reason = "in the quarantine" // the same, and Oopsdex has the file in its quarantine
	ReasonEmpty   Reason = "empty"
	ReasonOther   Reason = "not a program" // a quick scan looks only for programs, archives and documents of Office
	ReasonClosed  Reason = "closed"        // an archive that only the antivirus program can look into
)

// Open says whether nobody knows if there is malware in what was left out.
func (r Reason) Open() bool {
	return !slices.Contains([]Reason{ReasonLink, ReasonSpecial, ReasonNoFile, ReasonKept, ReasonEmpty, ReasonOther, ReasonClosed}, r)
}

const keptHere = "This file is in the quarantine, so it can't start."

var reasonTexts = map[Reason]string{
	ReasonMany:       "There are too many files. Oopsdex left these out. To look at them, choose their folder.",
	ReasonSlow:       "This took too long, so Oopsdex went on without it.",
	ReasonPermission: noPermission,
	ReasonUnreadable: "The computer couldn't read this.",
	ReasonNetwork:    "This is on another computer in the network. Oopsdex doesn't look there by itself.",
	ReasonCloud:      "This is only in the cloud and not on this computer. Oopsdex doesn't download it.",
	ReasonGone:       "This was gone before Oopsdex could look at it.",
	ReasonChanged:    "This changed while Oopsdex looked at it. Scan it again later.",
	ReasonStopped:    "The scan was stopped before.",
	ReasonLink:       "This only leads to another place. Oopsdex doesn't follow it.",
	ReasonSpecial:    "This isn't a normal file.",
	ReasonDeleted:    "This program runs, but its file was deleted, so nobody could look at it. Some malware deletes its own file.",
	ReasonNoFile:     "This should start by itself, but its file isn't there. Programs often leave that behind when somebody removes them.",
	ReasonKept:       keptHere + " But something still tries to start it. Remove that entry too.",
	ReasonEmpty:      "This file is empty.",
	ReasonOther:      "This is no program, no archive and no document of Office, so the quick scan leaves it out. To look at it too, choose its folder.",
	ReasonClosed:     unreadArchive,
}

// Missed is what nobody looked at, for one reason.
type Missed struct {
	Reason  Reason
	Text    string   // the reason in one or two sentences
	Count   int      // of the files and the folders
	Folders int      // how many of them are folders. Nobody knows how many files are in there
	Files   []string // the first ones
}

// mostMissed is how many names are kept for one reason.
const mostMissed = 100

// noPermission says also what helps.
const noPermission = "Your account has no permission to read this. The person who set up this computer can scan it with an administrator account."

// missFolder is miss for a whole folder.
func (p *Part) missFolder(why Reason, text, folder string) { p.miss(why, text, folder).Folders++ }

// miss writes down that nobody looked at a file. text is "" for the usual words.
func (p *Part) miss(why Reason, text, file string) *Missed {
	if text == "" {
		text = reasonTexts[why]
	}
	i := slices.IndexFunc(p.Missed, func(m Missed) bool { return m.Reason == why && m.Text == text })
	if i < 0 {
		i = len(p.Missed)
		p.Missed = append(p.Missed, Missed{Reason: why, Text: text})
	}
	m := &p.Missed[i]
	m.Count++
	if len(m.Files) < mostMissed && file != "" {
		m.Files = append(m.Files, file)
	}
	return m
}

// Open is how many files nobody knows enough about. OpenFolders are the folders where nobody could look, or not at everything.
func (p Part) Open() (n int) {
	for _, m := range p.Missed {
		if m.Reason.Open() {
			n += m.Count - m.Folders
		}
	}
	return n
}

func (p Part) OpenFolders() (n int) {
	for _, m := range p.Missed {
		if m.Reason.Open() {
			n += m.Folders
		}
	}
	return n
}

// missed counts what was left out for some reasons.
func (p Part) missed(reasons ...Reason) (n int) {
	for _, m := range p.Missed {
		if slices.Contains(reasons, m.Reason) {
			n += m.Count
		}
	}
	return n
}

func theyAre(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// Text says in a few words how far the part is or what it found, like "212 of 366 files" or "14 programs,
// nothing found".
func (p Part) Text() string {
	words := partTexts[p.ID]
	count := func(n int) string { return counted(n, words.one, words.many) }
	switch {
	case !p.Ready && p.Total == 0:
		return ""
	case !p.Ready:
		return number(p.Done) + " of " + count(p.Total)
	case p.ID == PartExtensions && p.Total == 0:
		return count(0)
	case p.ID == PartExtensions && p.Look == 0:
		return count(p.Total) + ", none came from a file"
	case p.ID == PartExtensions:
		return fmt.Sprintf("%s, %d came from a file", count(p.Total), p.Look)
	}
	var found []string
	if p.Malware > 0 {
		found = append(found, number(p.Malware)+" with malware")
	}
	if p.Mild > 0 {
		found = append(found, number(p.Mild)+" with a warning")
	}
	if p.Look > 0 {
		found = append(found, number(p.Look)+" to look at")
	}
	partly := p.missed(ReasonPartly)
	if n := p.Open() - partly; n > 0 {
		found = append(found, number(n)+" not scanned")
	}
	if partly > 0 {
		found = append(found, number(partly)+" only partly scanned")
	}
	if n := p.OpenFolders(); n > 0 {
		found = append(found, counted(n, "folder", "folders")+" not scanned")
	}
	gone := p.missed(ReasonNoFile, ReasonKept)
	switch {
	case len(found) == 0 && p.Scanned > 0:
		found = append(found, "nothing found")
	case len(found) == 0 && p.Total > gone:
		found = append(found, "nobody looked at "+theyAre(p.Total, "it", "them"))
	}
	if gone > 0 {
		found = append(found, number(gone)+" without a file")
	}
	if n := p.missed(ReasonOther, ReasonEmpty); n > 0 && (p.ID == PartDownloads || p.ID == PartDesktop) {
		found = append(found, counted(n, "other file", "other files")+" left out")
	} else if empty := p.missed(ReasonEmpty); empty > 0 {
		found = append(found, number(empty)+" empty")
	}
	return strings.Join(append([]string{count(p.Total)}, found...), ", ")
}

// number writes 12345 as "12,345".
func number(n int) string {
	text := fmt.Sprint(n)
	for i := len(text) - 3; i > 0; i -= 3 {
		text = text[:i] + "," + text[i:]
	}
	return text
}

func counted(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return number(n) + " " + many
}

// Found is something that somebody should look at.
type Found struct {
	Parts   []PartID  // where it was found. A download can also run already
	Program *Program  // what Oopsdex knows about the file. nil if nobody could look at it
	Starts  []Start   // what starts it by itself
	Reasons []Finding // why these starts are strange
	Weak    bool      // the only reason is that nobody signed a download. Many small tools are like this
}

// Result says how bad it is.
func (f Found) Result() Result {
	if f.Program != nil && (f.Program.Scan.Found || len(f.Reasons) == 0) {
		return f.Program.Result()
	}
	return Look
}

// Name is the name of the file, or of the program that starts by itself.
func (f Found) Name() string {
	if f.Program != nil {
		return f.Program.Name
	}
	return f.Starts[0].Name
}

// Title says it in a few words, like "Lumma Stealer is in your downloads".
func (f Found) Title() string {
	where := partTexts[f.Parts[0]].where
	switch {
	case f.Result() == Malware:
		for _, t := range f.Program.Scan.Threats {
			if t.Family != nil {
				return t.Family.Title + " " + where
			}
		}
		return "Malware " + where
	case f.Result() == Unwanted:
		return "An unwanted program " + where
	case f.Result() == TestFile:
		return "A harmless test file " + where
	case len(f.Reasons) > 0 && f.Reasons[0].Sign != nil:
		return f.Name() + ": " + lowerFirst(f.Reasons[0].Sign.Title)
	case len(f.Reasons) > 0:
		return f.Name() + " " + f.Reasons[0].Start.Strange()
	}
	return f.Name() + ": " + lowerFirst(f.Program.Warnings[0].Title)
}

func lowerFirst(title string) string { return strings.ToLower(title[:1]) + title[1:] }

// rank is lower for what somebody should look at first.
func (f Found) rank() int {
	switch {
	case f.Result() == Malware && f.Ran():
		return 0
	case f.Result() == Malware:
		return 1
	case len(f.Reasons) > 0:
		return 2
	case f.Result() == Unwanted:
		return 3
	case f.Result() == TestFile:
		return 6
	case !f.Weak:
		return 4
	}
	return 5
}

func sortFindings(list []Found) {
	slices.SortStableFunc(list, func(a, b Found) int {
		warnings := func(f Found) int {
			if f.Program == nil {
				return 0
			}
			return len(f.Program.Warnings)
		}
		return cmp.Or(cmp.Compare(a.rank(), b.rank()), cmp.Compare(warnings(b), warnings(a)), cmp.Compare(a.Name(), b.Name()))
	})
}

// Join makes one report of several, for somebody who chose more than one place.
func Join(reports ...Report) Report {
	var out Report
	for i, r := range reports {
		if i == 0 {
			out.Place, out.Started = r.Place, r.Started
		}
		out.Ended = r.Ended
		out.Stopped = out.Stopped || r.Stopped
		out.NoAntivirus = out.NoAntivirus || r.NoAntivirus
		out.Antivirus = cmp.Or(out.Antivirus, r.Antivirus)
		out.Parts = append(out.Parts, r.Parts...)
		out.Findings = append(out.Findings, r.Findings...)
		out.Extensions = append(out.Extensions, r.Extensions...)
		out.Known += r.Known
	}
	out.NoAntivirus = out.NoAntivirus && out.Antivirus == ""
	sortFindings(out.Findings)
	return out
}

// Count gives how many programs and files there were, and how many of them nobody knows enough about.
func (r Report) Count() (total, open int) {
	for _, p := range r.Parts {
		if p.ID != PartExtensions {
			total += p.Total
			open += p.Open()
		}
	}
	return total, open
}

// OpenFolders is how many folders nobody could look into, or not at everything in them.
func (r Report) OpenFolders() (n int) {
	for _, p := range r.Parts {
		n += p.OpenFolders()
	}
	return n
}

// Scanned is how many files the antivirus program looked at completely.
func (r Report) Scanned() (n int) {
	for _, p := range r.Parts {
		n += p.Scanned
	}
	return n
}

// Result says what somebody should think about first.
func (r Report) Result() Result {
	_, open := r.Count()
	switch {
	case len(r.Findings) > 0:
		return r.Findings[0].Result()
	case open > 0 || r.OpenFolders() > 0 || r.Stopped:
		return NotScanned
	case r.Antivirus == "" || r.Scanned() == 0:
		return NothingToScan
	}
	return NothingFound
}

// About says in a few sentences what the scan found.
func (r Report) About() string {
	total, open := r.Count()
	found := map[Result]int{}
	by := ""
	for _, f := range r.Findings {
		found[f.Result()]++
		if by == "" && f.Program != nil && f.Program.Scan.Found {
			by = f.Program.Scan.By
		}
	}
	var text []string
	say := func(format string, args ...any) { text = append(text, fmt.Sprintf(format, args...)) }
	if r.Stopped {
		say("The scan was stopped before the end.")
	}
	if n := found[Malware]; n > 0 {
		say("%s warns about %s.", by, counted(n, "file", "files"))
	}
	if n := found[Unwanted]; n > 0 {
		say("%s found %s. That isn't malware, but such programs mostly show ads or come along with others.", by, counted(n, "unwanted program", "unwanted programs"))
	}
	if n := found[TestFile]; n > 0 {
		say("%s found %s for antivirus programs, so it works.", by, counted(n, "harmless test file", "harmless test files"))
	}
	if n := found[Look]; n > 0 {
		say("There is a reason to be careful with %s.", counted(n, "program or file", "programs or files"))
	}
	partly := 0
	for _, p := range r.Parts {
		partly += p.missed(ReasonPartly)
	}
	nobody := "Nobody"
	if r.Antivirus == "" {
		nobody = "No antivirus program"
	}
	files, folders := open-partly, r.OpenFolders()
	var places []string
	if files > 0 {
		places = append(places, counted(files, "file", "files"))
	}
	if folders > 0 {
		places = append(places, counted(folders, "folder", "folders"))
	}
	if len(places) > 0 {
		say("%s looked at %s, so nobody knows whether there is malware.", nobody, strings.Join(places, " and "))
	}
	if partly > 0 {
		say("%s, so nobody knows whether there is malware in the rest.", counted(partly, "file was only partly scanned", "files were only partly scanned"))
	}
	switch scanned := r.Scanned(); {
	case len(r.Findings) > 0 || open > 0 || folders > 0 || r.Stopped:
	case r.Result() == NothingFound:
		say("%s looked at %s and knows no malware there, and Oopsdex saw no warning sign. This doesn't prove that everything is fine: new malware is often unknown for some days.", r.Antivirus, counted(scanned, "file", "files"))
	case total == 0 && len(r.left()) == 0:
		say("There was nothing to look at.")
	default:
		say("There was nothing that an antivirus program can look at, so nobody looked at anything.")
	}
	return strings.Join(text, " ")
}

// left is everything that was left out.
func (r Report) left() (out []Missed) {
	for _, p := range r.Parts {
		out = append(out, p.Missed...)
	}
	return out
}
