package cli

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/ultradevx/oopsdex/internal/check"
	"github.com/ultradevx/oopsdex/internal/handbook"
)

// The types below are the part of SARIF 2.1.0 that GitHub, GitLab and editors read. GitHub says
// which fields it needs:
// https://docs.github.com/en/code-security/reference/code-scanning/sarif-files/sarif-support
type sarifLog struct {
	Schema  string     `json:"$schema"`
	Version string     `json:"version"`
	Runs    []sarifRun `json:"runs"`
}

type sarifRun struct {
	Tool struct {
		Driver sarifDriver `json:"driver"`
	} `json:"tool"`
	Results []sarifResult `json:"results"`
}

type sarifDriver struct {
	Name    string      `json:"name"`
	URL     string      `json:"informationUri"`
	Version string      `json:"semanticVersion,omitempty"`
	Rules   []sarifRule `json:"rules"`
}

type sarifText struct {
	Text     string `json:"text"`
	Markdown string `json:"markdown,omitempty"`
}

type sarifRule struct {
	ID         string          `json:"id"`
	Short      sarifText       `json:"shortDescription"`
	Full       sarifText       `json:"fullDescription"`
	Help       sarifText       `json:"help"`
	HelpURL    string          `json:"helpUri,omitempty"`
	Default    sarifLevel      `json:"defaultConfiguration"`
	Properties sarifProperties `json:"properties"`
}

type sarifLevel struct {
	Level string `json:"level"`
}

type sarifProperties struct {
	Tags []string `json:"tags"`
}

type sarifResult struct {
	Rule      string          `json:"ruleId"`
	RuleIndex int             `json:"ruleIndex"`
	Level     string          `json:"level"`
	Message   sarifText       `json:"message"`
	Locations []sarifLocation `json:"locations"`
	// Prints say whether two results are the same problem.
	Prints *sarifPrints `json:"partialFingerprints,omitempty"`
}

type sarifPrints struct {
	Line string `json:"primaryLocationLineHash"` // the name that GitHub reads
}

type sarifLocation struct {
	Physical sarifPlace `json:"physicalLocation"`
}

type sarifPlace struct {
	File   sarifFile   `json:"artifactLocation"`
	Region sarifRegion `json:"region"`
}

type sarifFile struct {
	URI  string `json:"uri"`
	Base string `json:"uriBaseId"`
}

type sarifRegion struct {
	Line int `json:"startLine"`
}

// semver is what semanticVersion may be. "dev" isn't one.
var semver = regexp.MustCompile(`^\d+\.\d+\.\d+(?:[-+][0-9A-Za-z.+-]+)?$`)

// printCheckSARIF prints the same problems as printCheckJSON. There is one rule for each check
// of the handbook, also if it found nothing: then a reader knows that it ran. folder is the
// checked folder as somebody typed it.
func printCheckSARIF(w io.Writer, r check.Report, checks []handbook.Check, version, folder string) error {
	run := sarifRun{Results: []sarifResult{}} // so that nothing found prints [], not null
	run.Tool.Driver = sarifDriver{Name: "Oopsdex", URL: website}
	if v := strings.TrimPrefix(version, "v"); semver.MatchString(v) {
		run.Tool.Driver.Version = v
	}
	index := map[string]int{} // rule → its place in the list
	for i, c := range checks {
		index[c.ID] = i
		help := "Risk:\n" + c.Risk + "\n\nFix:\n" + c.Fix
		markdown := "## Risk\n\n" + c.Risk + "\n\n## Fix\n\n" + c.Fix
		if len(c.Links) > 0 {
			help += "\n\nMore:\n" + strings.Join(c.Links, "\n")
			markdown += "\n\n## More\n\n- <" + strings.Join(c.Links, ">\n- <") + ">"
		}
		page := website + c.ID + "/"
		if strings.HasPrefix(c.ID, "plugin/") {
			page = "" // it isn't in the handbook
		}
		run.Tool.Driver.Rules = append(run.Tool.Driver.Rules, sarifRule{
			ID: c.ID, Short: sarifText{Text: c.Title}, Full: sarifText{Text: c.Risk},
			Help: sarifText{Text: help, Markdown: markdown}, HelpURL: page,
			Default: sarifLevel{"warning"}, Properties: sarifProperties{[]string{"security"}},
		})
	}
	base := sarifFolder(folder)
	for _, f := range r.Findings {
		for _, p := range f.Places {
			address := url.URL{Path: path.Join(base, p.File)} // for a space or a # in the name
			result := sarifResult{
				Rule: f.Check.ID, RuleIndex: index[f.Check.ID], Level: "warning",
				Message: sarifText{Text: f.Check.Title + ".\n" + f.Check.Risk},
				Locations: []sarifLocation{{sarifPlace{
					File: sarifFile{address.String(), "%SRCROOT%"}, Region: sarifRegion{p.Line},
				}}},
			}
			if p.Commit != "" {
				result.Message.Text = fmt.Sprintf("%s. It is in an old commit: %s. The line is the one in that commit.\n%s", f.Check.Title, addedIn(p), f.Check.Risk)
				// GitHub would compare the line of today, which is another one. So two old keys that
				// were in the same line would be one problem.
				sum := sha256.Sum256(fmt.Appendf(nil, "%s\n%s\n%d", p.Commit, p.File, p.Line))
				result.Prints = &sarifPrints{fmt.Sprintf("%x:1", sum[:8])}
			}
			run.Results = append(run.Results, result)
		}
	}
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(sarifLog{"https://json.schemastore.org/sarif-2.1.0.json", "2.1.0", []sarifRun{run}})
}

// sarifFolder is where the checked folder is, seen from the folder where Oopsdex runs. GitHub
// looks for the files from the main folder of the repository, so "oopsdex check --sarif backend"
// must say "backend/app.py". A folder somewhere else gives "": then only the names inside are known.
func sarifFolder(folder string) string {
	if filepath.IsAbs(folder) {
		here, err := os.Getwd()
		if err != nil {
			return ""
		}
		if real, err := filepath.EvalSymlinks(here); err == nil {
			here = real // like folder, see projectFolder
		}
		if folder, err = filepath.Rel(here, folder); err != nil {
			return ""
		}
	}
	if !filepath.IsLocal(folder) {
		return ""
	}
	return filepath.ToSlash(filepath.Clean(folder))
}
