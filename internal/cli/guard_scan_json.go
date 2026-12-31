package cli

import (
	"slices"
	"time"

	"github.com/ultradevx/oopsdex/internal/guard"
)

// jsonScan is the --json format of guard --scan. Other tools depend on it: add fields freely, but don't
// rename or remove any.
type jsonScan struct {
	Place       string          `json:"place,omitempty"` // empty for a quick scan
	Started     time.Time       `json:"started"`
	Ended       time.Time       `json:"ended"`
	Stopped     bool            `json:"stopped"` // somebody stopped it before the end
	Result      guard.Result    `json:"result"`  // "malware", "unwanted", "test file", "look", "not scanned", "nothing found" or "nothing to scan"
	About       string          `json:"about"`
	Antivirus   string          `json:"antivirus,omitempty"` // which antivirus program answered
	Total       int             `json:"total"`
	NotScanned  int             `json:"not_scanned"`         // nobody looked at these, which is not the same as nothing found
	Scanned     int             `json:"scanned"`             // the antivirus program looked at all of these
	OpenFolders int             `json:"folders_not_scanned"` // nobody knows how many files are in there
	Parts       []jsonPart      `json:"parts"`
	Findings    []jsonFound     `json:"findings"` // the worst first
	Files       []jsonExtension `json:"extensions_from_a_file"`
	Known       int             `json:"known"` // how many findings it left out, because you know them

	Opened       []jsonGuide `json:"opened"`                  // only for malware: the steps for somebody who already started it, the most urgent first
	GetAntivirus *jsonGuide  `json:"get_antivirus,omitempty"` // only if no antivirus program answered: the steps to get one
}

type jsonPart struct {
	ID          guard.PartID `json:"id"` // "starts", "running", "downloads", "desktop", "extensions" or "chosen"
	Title       string       `json:"title"`
	Text        string       `json:"text"`
	Folders     []string     `json:"folders"`
	Total       int          `json:"total"`
	Done        int          `json:"done"`
	Scanned     int          `json:"scanned"` // the antivirus program looked at all of these
	Malware     int          `json:"malware"`
	Mild        int          `json:"warned"` // it warns about these, but only as unwanted programs or as a test file
	Look        int          `json:"look"`
	NotScanned  int          `json:"not_scanned"`
	OpenFolders int          `json:"folders_not_scanned"`
	LeftOut     []jsonMissed `json:"left_out"`
	Unread      []string     `json:"unread"`
}

type jsonMissed struct {
	Reason  guard.Reason `json:"reason"`
	Text    string       `json:"text"`
	Open    bool         `json:"open"`    // nobody knows whether there is malware in it
	Count   int          `json:"count"`   // of files and folders
	Folders int          `json:"folders"` // how many of them are folders
	Files   []string     `json:"files"`   // the first 100
}

type jsonFound struct {
	Title   string         `json:"title"`
	Result  guard.Result   `json:"result"`
	Parts   []guard.PartID `json:"parts"`
	Weak    bool           `json:"weak,omitempty"`    // the only reason is that nobody signed a download
	Program *jsonProgram   `json:"program,omitempty"` // like guard --file --json
	Reasons []jsonSign     `json:"reasons"`           // why it is strange how it starts by itself
	Do      string         `json:"what_to_do"`
	Ran     bool           `json:"ran,omitempty"`    // it runs, or starts by itself. So somebody opened it already
	Opened  string         `json:"opened,omitempty"` // only for malware: the ID of its steps in opened of the scan
}

func (t guardTask) jsonOfReport(r guard.Report) jsonScan {
	out := jsonScan{Place: r.Place, Started: r.Started, Ended: r.Ended, Stopped: r.Stopped, Result: r.Result(), About: r.About(), Antivirus: r.Antivirus,
		Parts: []jsonPart{}, Findings: []jsonFound{}, Files: []jsonExtension{}, Known: r.Known,
		Opened: []jsonGuide{}, GetAntivirus: guideJSON(r.AntivirusGuide(t.guides))}
	out.Total, out.NotScanned = r.Count()
	out.Scanned, out.OpenFolders = r.Scanned(), r.OpenFolders()
	for _, p := range r.Parts {
		part := jsonPart{ID: p.ID, Title: p.Title, Text: p.Text(), Folders: append([]string{}, p.Folders...), Total: p.Total, Done: p.Done, Scanned: p.Scanned,
			Malware: p.Malware, Mild: p.Mild, OpenFolders: p.OpenFolders(), Look: p.Look, NotScanned: p.Open(), LeftOut: []jsonMissed{}, Unread: append([]string{}, p.Unread...)}
		for _, m := range p.Missed {
			part.LeftOut = append(part.LeftOut, jsonMissed{m.Reason, m.Text, m.Reason.Open(), m.Count, m.Folders, append([]string{}, m.Files...)})
		}
		out.Parts = append(out.Parts, part)
	}
	for _, f := range r.Findings {
		found := jsonFound{Title: f.Title(), Result: f.Result(), Parts: f.Parts, Weak: f.Weak, Ran: f.Ran(), Do: f.Do(t.families), Reasons: []jsonSign{}}
		if f.Program != nil {
			p := jsonOfProgram(t.hide, *f.Program)
			found.Program = &p
			if g := f.Program.OpenedGuide(t.families, t.guides); g != nil {
				found.Opened = g.ID
			}
		}
		for _, reason := range f.Reasons {
			found.Reasons = append(found.Reasons, jsonOfFinding(t.hide, reason))
		}
		out.Findings = append(out.Findings, found)
	}
	for _, e := range r.Extensions {
		out.Files = append(out.Files, jsonExtension{e.ID, e.Version, e.Editor})
	}
	for _, o := range r.Opened(t.families, t.guides) {
		if !slices.ContainsFunc(out.Opened, func(g jsonGuide) bool { return g.ID == o.Guide.ID }) {
			out.Opened = append(out.Opened, *guideJSON(o.Guide))
		}
	}
	return out
}
