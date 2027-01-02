package guard

import (
	"fmt"
	"os"
	"path"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"unicode"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

var (
	// documentEndings are the names of files that nobody starts.
	documentEndings = strings.Fields("pdf doc docx docm xls xlsx xlsm ppt pptx rtf odt ods txt csv jpg jpeg png gif webp bmp heic svg mp3 wav m4a mp4 avi mkv mov zip rar 7z gz iso")

	// programEndings are the names of files that start something when somebody opens them.
	programEndings = strings.Fields("exe scr com pif bat cmd js jse vbs vbe wsf wsh hta ps1 py pyw msi msp msix msixbundle appx appxbundle application lnk url jar jnlp cpl xll chm msc reg " +
		"iso img vhd vhdx app command dmg pkg desktop sh run appimage deb rpm apk")

	// fitting are the kinds of files that a name can have. A computer or a program like Java goes by these
	// names. Scripts are not here, because readContents goes by their name too.
	fitting = map[string][]Kind{
		"exe": {KindWindowsProgram}, "scr": {KindWindowsProgram}, "dll": {KindWindowsLibrary, KindWindowsProgram},
		"msi": {KindWindowsInstaller}, "msp": {KindWindowsInstaller}, "msix": {KindWindowsInstaller}, "msixbundle": {KindWindowsInstaller},
		"appx": {KindWindowsInstaller}, "appxbundle": {KindWindowsInstaller}, "lnk": {KindShortcut},
		"jar": {KindJava, KindArchive, KindScript}, // a script at its start lets somebody start it without the word java
		"apk": {KindAndroid},
		"dmg": {KindMacImage, KindOther},       // one with a password looks like nothing else
		"pkg": {KindMacInstaller, KindArchive}, // FreeBSD has the same ending
		"deb": {KindLinuxPackage}, "rpm": {KindLinuxPackage}, "appimage": {KindAppImage, KindLinuxProgram},
	}
)

// turnsAround is an invisible sign. The letters after it are shown from right to left, so
// "invoice" + sign + "fdp.exe" looks like "invoiceexe.pdf".
const turnsAround = "\u202e"

// invisible says whether nobody can see a sign. Some of them count as letters in Unicode.
func invisible(r rune) bool {
	return unicode.In(r, unicode.Cf, unicode.Variation_Selector) || strings.ContainsRune("\u034f\u115f\u1160\u2800\u3164\uffa0", r)
}

// withoutInvisible gives a name as somebody sees it.
func withoutInvisible(name string) string {
	return strings.TrimRightFunc(strings.Map(func(r rune) rune {
		if invisible(r) {
			return -1
		}
		return r
	}, name), unicode.IsSpace)
}

const brokenName = "broken-name"

// pretends says why the name of a file is a trick, or "".
func pretends(name string) (id, title, why string) {
	last := ending(name)
	if strings.Contains(name, turnsAround) {
		return "turned-name", "It hides its real name",
			fmt.Sprintf("An invisible sign in its name turns the letters after it around, so you see another name. Its real ending is .%s.", last)
	}
	name = strings.TrimRight(name, " .")
	if i := strings.LastIndexByte(name, '.'); i > 0 && slices.Contains(programEndings, last) {
		shown := withoutInvisible(name[:i])
		if before := ending(shown); strings.Contains(shown, ".") && slices.Contains(documentEndings, before) {
			return "double-name", "It pretends to be another kind of file",
				fmt.Sprintf("Its name has two endings: .%s and .%s. Many computers hide the last one, so it looks like a .%s file. But the last one counts, and it can start something.", before, last, before)
		}
	}
	// A Mac calls the picture of a folder "Icon" and a line break.
	if strings.ContainsFunc(name, unicode.IsControl) && name != "Icon\r" {
		return brokenName, "Its name has a line break or another sign that you can't see",
			"Nobody types a name like that by accident. It can change how a list of files or the answer of an antivirus program looks."
	}
	return "", "", ""
}

// fits says why the kind of a file doesn't fit its name, or "".
func (c contents) fits(name string) string {
	last := ending(name)
	want := fitting[last]
	what := describe(c.kind, c.of)
	switch {
	case c.empty:
		return ""
	case c.begins != nil && (scriptEndings[last] != "" || last == "desktop" || last == "url"):
		return fmt.Sprintf("Its name ends with .%s, but it begins like %s. The computer goes by the name, and can run the lines in it.", last, describe(c.begins.kind, c.begins.of)) + c.begins.otherPart()
	case slices.Contains(documentEndings, last) && c.kind.starts():
		return fmt.Sprintf("Its name ends with .%s, but it is %s.", last, what)
	case want != nil && !slices.Contains(want, c.kind):
		why := fmt.Sprintf("Its name ends with .%s, but it is %s. Maybe the download went wrong, or somebody hides what it is.", last, what)
		if last == "jar" { // Java looks for its program at the end of a file
			why += c.otherPart()
		}
		return why
	}
	return ""
}

// otherPart warns about a program that somebody signed, with something else behind it.
func (c contents) otherPart() string {
	switch c.kind {
	case KindWindowsProgram, KindWindowsLibrary, KindWindowsInstaller, KindMacProgram, KindMacInstaller:
		return " So the part that runs may not be the part that somebody signed."
	}
	return ""
}

// describe says what a file is in a few words, like "a script (PowerShell)".
func describe(kind Kind, of string) string {
	text := kindTexts[kind]
	if of != "" {
		text += " (" + of + ")"
	}
	return text
}

// nameWarnings looks at the names of a file, and at the names in an archive. A link has two names. file is where the
// file really is.
func (c contents) nameWarnings(file string, names ...string) []Warning {
	var out []Warning
	add := func(w Warning) {
		if !slices.ContainsFunc(out, func(o Warning) bool { return o.ID == w.ID }) {
			out = append(out, w)
		}
	}
	for _, name := range names {
		id, title, why := pretends(name)
		if id != "" {
			add(Warning{ID: id, Title: title, Why: why})
		}
		if id == "" || id == brokenName {
			if why := c.fits(name); why != "" {
				add(Warning{ID: "wrong-ending", Title: "Its name doesn't fit what it is", Why: why})
			}
		}
	}
	program := c.kind.starts() || slices.ContainsFunc(names, func(name string) bool { return slices.Contains(programEndings, ending(name)) })
	if w, ok := fakeName(runtime.GOOS, os.Getenv("SYSTEMROOT"), file, program, names...); ok {
		add(w)
	}
	for _, inside := range c.names {
		if id, _, why := pretends(path.Base(strings.ReplaceAll(inside, `\`, "/"))); id != "" {
			add(Warning{ID: "file-in-archive", Title: "A file in it hides what it is", Why: why, Code: inside})
			break
		}
	}
	if c.locked {
		add(locked)
	}
	return out
}

// locked is the warning about an archive or a document with a password.
var locked = Warning{ID: "locked-archive", Title: "It has a password",
	Why: "No antivirus program can look into it before somebody types the password. Criminals use that to hide malware, and send the password with it."}

// traceOf finds a family of malware that leaves a file with exactly this name.
func traceOf(file string, families []handbook.Family) *handbook.Family {
	file = strings.ToLower(strings.ReplaceAll(file, `\`, "/"))
	for i := range families {
		for _, t := range families[i].Traces {
			if t.Kind != "file" {
				continue
			}
			trace := folderNames.Replace(strings.ToLower(strings.ReplaceAll(t.Value, `\`, "/")))
			// ~ is the home folder of somebody, so the rest of the name must be right below one.
			if inHome, ok := strings.CutPrefix(trace, "~"); ok && strings.HasPrefix(inHome, "/") {
				if home, ok := strings.CutSuffix(file, inHome); ok && homeFolder.MatchString(home) {
					return &families[i]
				}
				continue
			}
			// A name with a folder needs the folder too: many good programs are called enc.exe.
			if file == trace || strings.HasSuffix(file, "/"+strings.TrimPrefix(trace, "/")) {
				return &families[i]
			}
		}
	}
	return nil
}

// homeFolder is the home folder of a person or of root, on macOS, Linux and Windows, in small letters and with /.
var homeFolder = regexp.MustCompile(`(^|/)(users|home)/[^/]+$|^(/private)?(/var)?/root$`)

var folderNames = strings.NewReplacer("%appdata%", "/appdata/roaming", "%localappdata%", "/appdata/local", "%temp%", "/appdata/local/temp",
	"%public%", "/users/public", "%programdata%", "/programdata")
