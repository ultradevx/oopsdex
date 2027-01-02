package handbook

import (
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"slices"
	"strings"
)

// Guide is help in numbered steps: how to turn a protection of a computer on, or what to do after
// malware already ran.
type Guide struct {
	ID      string // like "guides/windows/firewall" or "guides/opened/stealer"
	Title   string
	Version string // the system whose names are in the steps, like "Windows 11". "" in opened/
	Opens   string // a page of the settings, see SettingsPage. "" if there is none
	Why     string // why it matters, in one or two sentences
	Steps   []GuideStep
	Links   []string // where the facts come from
}

// GuideStep is one step of a guide. Its texts are plain, except for `code`, which is something to type.
type GuideStep struct {
	Title    string // like "Take another device"
	Text     string // one to three short sentences
	Commands string // for the terminal, one in each line. "" if there are none
	Link     string // an official page about this step. "" if there is none
	LinkName string // what this page is
}

// Folder is where a guide is: a system like "windows", or "opened".
func (g *Guide) Folder() string { return strings.Split(g.ID, "/")[1] }

// About is the thing that a guide is about, like "firewall", or a kind of malware like "stealer".
func (g *Guide) About() string { return strings.Split(g.ID, "/")[2] }

const (
	// GuideOpened is the folder with what to do after malware ran, with one guide for each kind.
	GuideOpened = "opened"
	// GuideOther is for malware whose kind nobody knows. Most names of antivirus programs are like that.
	GuideOther = "other"
	// GuidePassword is for somebody whose password is stolen, also without any malware.
	GuidePassword = "password"
)

// GuideThings are what a computer can have to protect itself. Each one can have a guide for each system.
var GuideThings = []string{"antivirus", "firewall", "updates", "disk", "login", "apps", "system"}

// GuideScanner is for a program that Oopsdex can ask about a file. Only a system whose own antivirus program can't be
// asked needs this guide, like macOS. Everywhere else, it is the one about "antivirus".
const GuideScanner = "scanner"

// settingsPages are all addresses that a guide may open, with their system in the words of Go. An address
// can start a program, so a file of the handbook can't bring a new one.
var settingsPages = map[string]string{
	"ms-settings:windowsupdate":        "windows",
	"ms-settings:deviceencryption":     "windows",
	"ms-settings:signinoptions":        "windows",
	"ms-settings:windowsdefender":      "windows",
	"ms-settings:network-airplanemode": "windows", // the switch to go offline, for Oopsie
	"windowsdefender:":                 "windows",
	"windowsdefender://threat":         "windows",
	"windowsdefender://network":        "windows",

	"x-apple.systempreferences:com.apple.Software-Update-Settings.extension": "darwin",
	"x-apple.systempreferences:com.apple.Network-Settings.extension":         "darwin",
	"x-apple.systempreferences:com.apple.settings.PrivacySecurity.extension": "darwin",
	"x-apple.systempreferences:com.apple.Lock-Screen-Settings.extension":     "darwin",
	"x-apple.systempreferences:com.apple.Users-Groups-Settings.extension":    "darwin",
}

// SettingsPage says whether an app may open this address on a system, in the words of runtime.GOOS. Ask
// it again right before you open one.
func SettingsPage(address, system string) bool {
	known, ok := settingsPages[address]
	return ok && known == system
}

var guideFormat = format{
	keys:     []string{"version", "opens"},
	quoted:   []string{"opens"}, // YAML has its own idea about a : in a value
	sections: []string{"Why it matters", "Steps"},
}

// LoadGuides reads every file in handbook/guides/.
func LoadGuides(files fs.FS) ([]Guide, error) {
	const dir = "handbook/guides"
	if _, err := fs.Stat(files, dir); errors.Is(err, fs.ErrNotExist) {
		return nil, nil // a handbook without them, like in the tests of other packages
	}
	return load(files, dir, func(id, text string) (Guide, error) { return ParseGuide("guides/"+id, text) })
}

// FindGuide gives the guide with this ID, or nil.
func FindGuide(guides []Guide, id string) *Guide {
	for i := range guides {
		if guides[i].ID == id {
			return &guides[i]
		}
	}
	return nil
}

// OpenedGuide gives what to do after malware of this kind ran, like "stealer". For a kind that nobody
// knows, it gives the general guide.
func OpenedGuide(guides []Guide, kind string) *Guide {
	if g := FindGuide(guides, "guides/"+GuideOpened+"/"+kind); g != nil && kind != "" {
		return g
	}
	return FindGuide(guides, "guides/"+GuideOpened+"/"+GuideOther)
}

// ParseGuide reads one guide.
func ParseGuide(id, text string) (Guide, error) {
	d, err := guideFormat.parse(text)
	if err != nil {
		return Guide{}, err
	}
	parts := strings.Split(id, "/")
	if len(parts) != 3 || !familyID.MatchString(parts[1]) || !familyID.MatchString(parts[2]) {
		return Guide{}, errors.New("the file must be in a folder of handbook/guides/, like handbook/guides/windows/firewall.md, with only small letters, numbers and - in its name")
	}
	g := Guide{ID: id, Title: d.header["title"][0], Links: d.header["links"], Why: oneLine(d.sections["Why it matters"])}
	if err := g.checkName(); err != nil {
		return Guide{}, err
	}
	one := func(key string) (string, error) {
		switch values := d.header[key]; len(values) {
		case 0:
			return "", nil
		case 1:
			return values[0], nil
		}
		return "", fmt.Errorf("%s can only have one value", key)
	}
	if g.Version, err = one("version"); err != nil {
		return Guide{}, err
	}
	if g.Opens, err = one("opens"); err != nil {
		return Guide{}, err
	}
	switch opened := g.Folder() == GuideOpened; {
	case !opened && g.Version == "":
		return Guide{}, errors.New("version is missing: the system whose buttons you name, like Windows 11")
	case opened && (g.Version != "" || g.Opens != ""):
		return Guide{}, errors.New("a guide in opened/ is for every system, so it has no version and no opens")
	case g.Opens != "" && !SettingsPage(g.Opens, g.system()):
		return Guide{}, fmt.Errorf("opens: %q isn't in the list settingsPages of internal/handbook/guides.go for %s. An address can start a program, so we check each new one", g.Opens, g.Folder())
	case len(g.Links) == 0:
		return Guide{}, errors.New("links is missing: say where the steps come from, best the official page")
	}
	if n := len([]rune(g.Why)); n < 40 || n > 300 {
		return Guide{}, fmt.Errorf("%q has %d characters: write one or two sentences, from 40 to 300", "Why it matters", n)
	}
	if g.Steps, err = guideSteps(d.sections["Steps"]); err != nil {
		return Guide{}, err
	}
	return g, nil
}

// system is the folder in the words of runtime.GOOS.
func (g *Guide) system() string {
	switch g.Folder() {
	case "windows":
		return "windows"
	case "macos":
		return "darwin"
	}
	return "linux"
}

func (g *Guide) checkName() error {
	if g.Folder() != GuideOpened {
		if !slices.Contains(GuideThings, g.About()) && g.About() != GuideScanner {
			return fmt.Errorf("the file name must be one of these, with .md: %s, %s", strings.Join(GuideThings, ", "), GuideScanner)
		}
		return nil
	}
	kinds := []string{GuideOther, GuidePassword}
	for _, k := range FamilyKinds {
		kinds = append(kinds, k.ID)
	}
	if !slices.Contains(kinds, g.About()) {
		return fmt.Errorf("the file name must be a kind of malware, with .md: %s", strings.Join(kinds, ", "))
	}
	return nil
}

var (
	guideStep = regexp.MustCompile(`^\*\*([^*]+)\*\*\s+([^*]+)$`)
	guideLink = regexp.MustCompile(`^\[([^\]]+)\]\((https://[^\s()]+)\)$`)
)

// guideSteps reads steps like this one. The code and the link can be left out:
//
//  1. **Turn it on.** Open the terminal, and type this:
//     ```sh
//     sudo ufw enable
//     ```
//     [Ubuntu: firewall](https://ubuntu.com/server/docs/how-to/security/firewalls/)
func guideSteps(section string) ([]GuideStep, error) {
	const example = "\n\n1. **Turn it on.** Click on the switch below its name."
	list := Steps(section)
	if len(list) < 2 {
		return nil, errors.New("write at least two numbered steps, each one like this:" + example)
	}
	var out []GuideStep
	for i, s := range list {
		fail := func(problem string, values ...any) error {
			return fmt.Errorf("step %d: "+problem, append([]any{i + 1}, values...)...)
		}
		if s.Number != i+1 {
			return nil, fail("its number is %d", s.Number)
		}
		var step GuideStep
		var words, commands []string
		inCode := false
		for line := range strings.SplitSeq(s.Text, "\n") {
			link := guideLink.FindStringSubmatch(strings.TrimSpace(line))
			switch {
			case strings.HasPrefix(line, "```"):
				inCode = !inCode
			case inCode:
				commands = append(commands, line)
			case strings.TrimSpace(line) == "":
			case step.Link != "":
				return nil, fail("the link must be its last line, and there can be only one")
			case link != nil:
				step.LinkName, step.Link = link[1], link[2]
			default:
				words = append(words, strings.TrimSpace(line))
			}
		}
		m := guideStep.FindStringSubmatch(strings.Join(words, " "))
		if m == nil {
			return nil, fail("start with a short title in **bold**, and then say how, without more bold words:%s", example)
		}
		step.Title, step.Text, step.Commands = strings.TrimSuffix(m[1], "."), m[2], strings.Join(commands, "\n")
		if n := len([]rune(step.Title)); n > 50 {
			return nil, fail("its title has %d characters: write at most 50", n)
		}
		if n := len([]rune(step.Text)); n < 15 || n > 320 {
			return nil, fail("its text has %d characters: write one to three short sentences, from 15 to 320", n)
		}
		if strings.Contains(step.Text, "](") || strings.Contains(step.Text, "https://") {
			return nil, fail("put the link alone on its last line, like this:\n\n   [Microsoft: sign out everywhere](https://support.microsoft.com/...)")
		}
		out = append(out, step)
	}
	return out, nil
}

// oneLine joins the lines of a paragraph, which are only short for people who read the file.
func oneLine(text string) string { return strings.Join(strings.Fields(text), " ") }
