package news

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Line is a line of versions that gets updates together, like PHP 8.5.
type Line struct {
	Name    string `json:"name"`    // like 8.5
	Started string `json:"started"` // the day of its first version
	Latest  string `json:"latest"`  // its newest version, like 8.5.14
	Updated string `json:"updated"` // the day of that one
	Ends    string `json:"ends,omitempty"`
	Ended   bool   `json:"ended,omitempty"` // no support any more, and the day isn't known
}

// Supported says whether the line still gets fixes on this day.
func (l Line) Supported(day string) bool { return !l.Ended && (l.Ends == "" || l.Ends >= day) }

// numbers are the parts of a version: 8, 5 and 14 for "v8.5.14-rc.1".
func numbers(version string) []int {
	version = strings.TrimPrefix(strings.TrimSpace(version), "v")
	version = strings.Replace(version, "u", ".", 1) // Java 8 has versions like 8u511
	var out []int
	for _, part := range strings.Split(version, ".") {
		end := 0
		for end < len(part) && part[end] >= '0' && part[end] <= '9' {
			end++
		}
		n, err := strconv.Atoi(part[:end])
		if err != nil {
			break
		}
		out = append(out, n)
		if end < len(part) {
			break
		}
	}
	return out
}

// compare returns less than 0 if version a is older than b.
func compare(a, b string) int {
	x, y := numbers(a), numbers(b)
	for i := 0; i < max(len(x), len(y)); i++ {
		var n, m int
		if i < len(x) {
			n = x[i]
		}
		if i < len(y) {
			m = y[i]
		}
		if n != m {
			return n - m
		}
	}
	return 0
}

// sources say where the versions come from.
type sources struct {
	endOfLife, newest, npm, flutter string
	client                          *http.Client
}

func (s sources) lines(from string, now time.Time) ([]Line, error) {
	address, read := s.endOfLife+from+".md", readEndOfLife
	if name, ok := strings.CutPrefix(from, "npm:"); ok {
		address, read = s.npm+url.PathEscape(name), readNPM
	} else if from == "flutter" {
		address, read = s.flutter, readFlutter
	}
	data, err := get(s.client, address)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", address, err)
	}
	lines, err := read(data, now)
	if err == nil && len(lines) == 0 {
		err = fmt.Errorf("no versions")
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", address, err)
	}
	if address == s.endOfLife+from+".md" {
		// People update that file, so it is some days late. This one is made by a program. The
		// news are fine without it.
		if data, err := get(s.client, s.newest+from+".json"); err == nil {
			lines = addNewest(lines, data, now)
		}
	}
	// Without a known end, a line that got nothing for a year counts as ended.
	old := now.AddDate(-1, 0, 0).Format("2006-01-02")
	for i := range lines[1:] {
		if l := &lines[i+1]; l.Ends == "" && l.Updated < old {
			l.Ended = true
		}
	}
	return lines, nil
}

var (
	day   = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	field = regexp.MustCompile(`^(?:  - |    )(\w+): *(.*?)(?: +#.*)?$`)
)

// readEndOfLife reads a file of https://github.com/endoflife-date/endoflife.date. It is
// Markdown with YAML at the top, and "releases:" is a simple list there.
func readEndOfLife(data []byte, now time.Time) ([]Line, error) {
	var out []Line
	inside := false
	for _, text := range strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n") {
		if text == "releases:" {
			inside = true
			continue
		}
		if !inside {
			continue
		}
		if text != "" && text[0] != ' ' && text[0] != '#' {
			break // the end of the list
		}
		m := field.FindStringSubmatch(text)
		if m == nil {
			continue
		}
		value := strings.Trim(m[2], `"'`)
		if m[1] == "releaseCycle" {
			out = append(out, Line{Name: value})
		}
		if len(out) == 0 {
			continue
		}
		line := &out[len(out)-1]
		switch m[1] {
		case "releaseDate":
			line.Started = value
		case "latest":
			line.Latest = value
		case "latestReleaseDate":
			line.Updated = value
		case "eol":
			line.Ended = value == "true"
			if day.MatchString(value) {
				line.Ends = value
			}
		}
	}
	for _, l := range out {
		if !day.MatchString(l.Started) {
			return nil, fmt.Errorf("version %s has no date", l.Name)
		}
	}
	// Some have no newest version, because they aren't out yet.
	out = slices.DeleteFunc(out, func(l Line) bool { return l.Latest == "" || l.Started > now.Format("2006-01-02") })
	return out, nil
}

var released = regexp.MustCompile(`^\d+(\.\d+)+$`)

// addNewest adds what is newer in a file of https://github.com/endoflife-date/release-data.
func addNewest(lines []Line, data []byte, now time.Time) []Line {
	var file struct {
		Versions map[string]struct {
			Date string `json:"date"`
		} `json:"versions"`
	}
	if json.Unmarshal(data, &file) != nil {
		return lines
	}
	first, size := lines[0].Name, len(numbers(lines[0].Name))
	started := Line{}
	for version, v := range file.Versions {
		if !released.MatchString(version) || !day.MatchString(v.Date) || v.Date > now.Format("2006-01-02") {
			continue
		}
		if strings.HasPrefix(version, "1000.") {
			continue // React Native uses 1000.0.0 for its tests
		}
		name := strings.Join(strings.Split(version, ".")[:min(size, strings.Count(version, ".")+1)], ".")
		if compare(name, first) > 0 {
			// Two new lines at once are rare, and the newest one is enough until that file has both.
			if started.Name == "" || compare(name, started.Name) > 0 {
				started = Line{Name: name, Started: v.Date, Latest: version, Updated: v.Date}
			} else if name == started.Name {
				started.Started = min(started.Started, v.Date)
				if compare(version, started.Latest) > 0 {
					started.Latest, started.Updated = version, v.Date
				}
			}
			continue
		}
		for i := range lines {
			l := &lines[i]
			if (version == l.Name || strings.HasPrefix(version, l.Name+".")) && compare(version, l.Latest) > 0 {
				l.Latest, l.Updated = version, v.Date
			}
		}
	}
	if started.Name != "" {
		lines = append([]Line{started}, lines...)
	}
	return lines
}

// readNPM makes a line for each major version of a package. npm doesn't say how long they
// get fixes, so an old one without a new version for half a year counts as ended.
func readNPM(data []byte, now time.Time) ([]Line, error) {
	var p struct {
		Time map[string]time.Time `json:"time"`
	}
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, err
	}
	days := map[string]string{}
	for version, t := range p.Time {
		days[version] = t.UTC().Format("2006-01-02")
	}
	return group(days, 1, now), nil
}

func readFlutter(data []byte, now time.Time) ([]Line, error) {
	var p struct {
		Releases []struct {
			Version string    `json:"version"`
			Channel string    `json:"channel"`
			Date    time.Time `json:"release_date"`
		} `json:"releases"`
	}
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, err
	}
	days := map[string]string{}
	for _, r := range p.Releases {
		if r.Channel == "stable" {
			days[r.Version] = r.Date.UTC().Format("2006-01-02")
		}
	}
	return group(days, 2, now), nil
}

var finished = regexp.MustCompile(`^\d+\.\d+\.\d+$`) // no beta

// group makes lines from single versions. size is how many numbers the name of a line has.
func group(days map[string]string, size int, now time.Time) []Line {
	var versions []string
	for v := range days {
		if finished.MatchString(v) {
			versions = append(versions, v)
		}
	}
	slices.SortFunc(versions, func(a, b string) int { return compare(b, a) })
	var out []Line
	for _, v := range versions {
		name := strings.Join(strings.Split(v, ".")[:size], ".")
		if len(out) == 0 || out[len(out)-1].Name != name {
			old := now.AddDate(0, -6, 0).Format("2006-01-02")
			out = append(out, Line{Name: name, Latest: v, Updated: days[v], Ended: len(out) > 0 && days[v] < old})
		}
		out[len(out)-1].Started = days[v] // the oldest one comes last
	}
	return out
}
