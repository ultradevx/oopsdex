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

	// These are only for information. There is nothing in them that somebody could start, or the antivirus
	// program looked at them.
	ReasonLink    Reason = "link"
	ReasonSpecial Reason = "special" // a pipe, a device or a folder of the system without real files
	ReasonNoFile  Reason = "no file" // it starts by itself or runs, but its file isn't there any more
	ReasonClosed  Reason = "closed"  // an archive that only the antivirus program can look into
)

// Open says whether nobody knows if there is malware in what was left out.
func (r Reason) Open() bool {
	return r != ReasonLink && r != ReasonSpecial && r != ReasonNoFile && r != ReasonClosed
}

var reasonTexts = map[Reason]string{
	ReasonMany:       "There are too many files. Oopsdex left these out. To look at them, choose their folder.",
	ReasonSlow:       "This took too long, so Oopsdex went on without it.",
	ReasonPermission: "Your account has no permission to read this.",
	ReasonUnreadable: "The computer couldn't read this.",
	ReasonNetwork:    "This is on another computer in the network. Oopsdex doesn't look there by itself.",
	ReasonCloud:      "This is only in the cloud and not on this computer. Oopsdex doesn't download it.",
	ReasonGone:       "This was gone before Oopsdex could look at it.",
	ReasonChanged:    "This changed while Oopsdex looked at it. Scan it again later.",
	ReasonStopped:    "The scan was stopped before.",
	ReasonLink:       "This only leads to another place. Oopsdex doesn't follow it.",
	ReasonSpecial:    "This isn't a normal file.",
	ReasonNoFile:     "The file of this program isn't there, or Oopsdex can't reach it. That is normal after an update, and for a program in a container.",
	ReasonClosed:     unreadArchive,
}

// Missed is what nobody looked at, for one reason.
type Missed struct {
	Reason Reason
	Text   string // the reason in one or two sentences
	Count  int
	Files  []string // the first ones
}

// mostMissed is how many names are kept for one reason.
const mostMissed = 100

// miss writes down that nobody looked at a file. text is "" for the usual words.
func (p *Part) miss(why Reason, text, file string) {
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
}

// Open is how many files nobody knows anything about.
func (p Part) Open() (n int) {
	for _, m := range p.Missed {
		if m.Reason.Open() {
			n += m.Count
		}
	}
	return n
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
	if p.Look > 0 {
		found = append(found, number(p.Look)+" to look at")
	}
	if n := p.Open(); n > 0 {
		found = append(found, number(n)+" not scanned")
	}
	if len(found) == 0 && p.Total > 0 {
		found = append(found, "nothing found")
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
	if f.Program != nil && (f.Program.Result() == Malware || len(f.Reasons) == 0) {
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
	case len(f.Reasons) > 0 && f.Reasons[0].Sign != nil:
		return f.Name() + ": " + lowerFirst(f.Reasons[0].Sign.Title)
	case len(f.Reasons) > 0:
		return f.Name() + " starts by itself from an unusual place"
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
	case !f.Weak:
		return 3
	}
	return 4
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

// Count gives how many programs and files there were, and how many of them nobody knows anything about.
func (r Report) Count() (total, open int) {
	for _, p := range r.Parts {
		if p.ID != PartExtensions {
			total += p.Total
			open += p.Open()
		}
	}
	return total, open
}

// Result says what somebody should think about first.
func (r Report) Result() Result {
	if len(r.Findings) > 0 {
		if r.Findings[0].Result() == Malware {
			return Malware
		}
		return Look
	}
	if _, open := r.Count(); open > 0 || r.Stopped {
		return NotScanned
	}
	return NothingFound
}

// About says in a few sentences what the scan found.
func (r Report) About() string {
	total, open := r.Count()
	malware := 0
	for _, f := range r.Findings {
		if f.Result() == Malware {
			malware++
		}
	}
	look := len(r.Findings) - malware
	var text []string
	if r.Stopped {
		text = append(text, "The scan was stopped before the end.")
	}
	if malware > 0 {
		text = append(text, fmt.Sprintf("%s warns about %s.", r.Findings[0].Program.Scan.By, counted(malware, "file", "files")))
	}
	if look > 0 {
		text = append(text, fmt.Sprintf("There is a reason to be careful with %s.", counted(look, "program or file", "programs or files")))
	}
	switch {
	case open > 0 && r.Antivirus == "":
		text = append(text, fmt.Sprintf("No antivirus program looked at %s, so nobody knows whether there is malware.", counted(open, "file", "files")))
	case open > 0:
		text = append(text, fmt.Sprintf("%s not scanned to the end, so nobody knows whether there is malware.", counted(open, "file was", "files were")))
	case malware+look == 0 && total == 0:
		text = append(text, "There was nothing to look at.")
	case malware+look == 0 && !r.Stopped:
		text = append(text, fmt.Sprintf("%s looked at %s and knows no malware there, and Oopsdex saw no warning sign. This doesn't prove that everything is fine: new malware is often unknown for some days.", r.Antivirus, counted(total, "file", "files")))
	}
	return strings.Join(text, " ")
}
