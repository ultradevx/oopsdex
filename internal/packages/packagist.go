package packages

import (
	"cmp"
	"encoding/json"
	"io"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Packagist is where PHP packages come from. It has its own list of problems, the one that
// "composer audit" uses. New ones are there days before OSV.dev has them.
const Packagist = "https://packagist.org"

// advisory is a problem as Packagist writes it.
type advisory struct {
	ID       string `json:"advisoryId"`
	Title    string
	Link     string
	CVE      string
	Severity string
	Affected string `json:"affectedVersions"`
	Sources  []struct{ RemoteID string }
}

// advisories asks Packagist for all problems of these packages. It only gets their names, and
// answers with the problems of every version.
func (a asker) advisories(list []Package) (map[string][]advisory, error) {
	names := url.Values{}
	for _, p := range list {
		names.Add("packages[]", p.Name)
	}
	var answer advisoryList
	err := a.post("Packagist", a.from.Packagist+"/api/security-advisories/", "application/x-www-form-urlencoded", []byte(names.Encode()), &answer)
	if err != nil {
		return nil, err
	}
	return answer.byName()
}

// advisoryList is an answer of Packagist.
type advisoryList struct{ Advisories json.RawMessage }

func (l advisoryList) byName() (map[string][]advisory, error) {
	if string(l.Advisories) == "[]" { // PHP writes an empty object like this
		return nil, nil
	}
	var all map[string][]advisory
	if err := json.Unmarshal(l.Advisories, &all); err != nil || all == nil {
		return nil, unreadable("Packagist")
	}
	// Packagist has no fixed order. Without this, the results could change places.
	for _, list := range all {
		slices.SortFunc(list, func(a, b advisory) int { return cmp.Compare(a.ID, b.ID) })
	}
	return all, nil
}

// readAdvisories reads an answer that was saved.
func readAdvisories(from io.Reader) (map[string][]advisory, error) {
	var l advisoryList
	if err := json.NewDecoder(from).Decode(&l); err != nil {
		return nil, err
	}
	return l.byName()
}

// record turns an advisory into the form of OSV.dev. ok is false if this version is fine.
func (v advisory) record(p Package) (r record, ok bool) {
	ranges := composerRanges(v.Affected)
	if !affects(ranges, p.Version) {
		return record{}, false
	}
	r = record{ID: v.ID, Summary: v.Title, link: v.Link, ranges: ranges}
	r.More.Severity = v.Severity
	if v.CVE != "" {
		r.Aliases = append(r.Aliases, v.CVE)
	}
	for _, s := range v.Sources {
		if strings.HasPrefix(s.RemoteID, "GHSA-") {
			r.Aliases = append(r.Aliases, s.RemoteID)
		}
	}
	return r, true
}

// composerRule is one part of a range, like ">=7.0.0".
var composerRule = regexp.MustCompile(`([<>=!^~]*)\s*(v?\d[\w.+-]*\*?|\*)`)

// composerRanges reads versions like ">=7.0.0,<7.4.27|>=8.0.0,<=8.0.4". People write them in
// many ways. What this doesn't understand counts as not affected.
func composerRanges(text string) []versionRange {
	var out []versionRange
	for part := range strings.SplitSeq(text, "|") {
		if first, last, ok := strings.Cut(part, " - "); ok {
			out = append(out, versionRange{introduced: withEarly(strings.TrimSpace(first)), last: strings.TrimSpace(last)})
			continue
		}
		rules := composerRule.FindAllStringSubmatch(part, -1)
		r := versionRange{introduced: "0"}
		for _, m := range rules {
			switch version := m[2]; m[1] {
			case ">=":
				r.introduced = withEarly(version)
			case ">":
				r.introduced, r.after = version, true
			case "<": // with two ends, the first one counts
				if r.fixed == "" || compare(withEarly(version), r.fixed) < 0 {
					r.fixed = withEarly(version)
				}
			case "<=":
				if r.last == "" || compare(version, r.last) < 0 {
					r.last = version
				}
			case "=", "==", "":
				start := strings.TrimSuffix(strings.TrimRight(version, "*xX"), ".")
				if start == version {
					r.introduced, r.last = version, version
				} else if start != "" {
					r.introduced, r.fixed = withEarly(start), withEarly(nextVersion(start))
				}
			case "^", "~":
				r.introduced, r.fixed = withEarly(version), withEarly(nextVersion(strings.SplitN(version, ".", 2)[0]))
			}
		}
		if len(rules) > 0 {
			out = append(out, r)
		}
	}
	return out
}

// early is the end that Composer adds to the versions of a range. Then 8.0.0-RC1 is in
// ">=8.0.0", but not in "<8.0.0".
const early = "-dev"

var hasLetter = regexp.MustCompile(`[a-zA-Z]`)

func withEarly(version string) string {
	if hasLetter.MatchString(strings.TrimPrefix(version, "v")) {
		return version
	}
	return version + early
}

// nextVersion counts the last number up: 1.2 becomes 1.3.
func nextVersion(version string) string {
	i := strings.LastIndexAny(version, ".v") + 1
	n, _ := strconv.Atoi(version[i:])
	return version[:i] + strconv.Itoa(n+1)
}
