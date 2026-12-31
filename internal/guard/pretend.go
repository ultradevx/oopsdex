package guard

import (
	"fmt"
	"path"
	"slices"
	"strings"
	"unicode"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

var (
	// documentEndings are the names of files that nobody starts.
	documentEndings = strings.Fields("pdf doc docx docm xls xlsx xlsm ppt pptx rtf odt ods txt csv jpg jpeg png gif webp bmp heic svg mp3 wav m4a mp4 avi mkv mov zip rar 7z gz iso")

	// programEndings are the names of files that start something when somebody opens them.
	programEndings = strings.Fields("exe scr com pif bat cmd js jse vbs vbe wsf wsh hta ps1 msi msix lnk jar cpl reg app command pkg desktop sh run appimage apk")
)

// turnsAround is an invisible sign. The letters after it are shown from right to left, so
// "invoice" + sign + "fdp.exe" looks like "invoiceexe.pdf".
const turnsAround = "\u202e"

// pretends says why the name of a file is a trick, or "".
func pretends(name string) (id, title, why string) {
	last := ending(name)
	if strings.Contains(name, turnsAround) {
		return "turned-name", "It hides its real name",
			fmt.Sprintf("An invisible sign in its name turns the letters after it around, so you see another name. Its real ending is .%s.", last)
	}
	name = strings.TrimRight(name, " .")
	if i := strings.LastIndexByte(name, '.'); i > 0 && slices.Contains(programEndings, last) {
		shown := strings.TrimRightFunc(name[:i], unicode.IsSpace)
		if before := ending(shown); strings.Contains(shown, ".") && slices.Contains(documentEndings, before) {
			return "double-name", "It pretends to be another kind of file",
				fmt.Sprintf("Its name has two endings: .%s and .%s. Many computers hide the last one, so it looks like a .%s file. But the last one counts, and it starts something.", before, last, before)
		}
	}
	return "", "", ""
}

// fits says why the kind of a file doesn't fit its name, or "".
func (c contents) fits(name string) string {
	last := ending(name)
	want := map[string][]Kind{
		"exe": {KindWindowsProgram}, "scr": {KindWindowsProgram}, "dll": {KindWindowsLibrary, KindWindowsProgram}, "msi": {KindWindowsInstaller},
	}[last]
	what := describe(c.kind, c.of)
	switch {
	case slices.Contains(documentEndings, last) && c.kind.starts():
		return fmt.Sprintf("Its name ends with .%s, but it is %s.", last, what)
	case want != nil && !slices.Contains(want, c.kind):
		return fmt.Sprintf("Its name ends with .%s, but it is %s. Maybe the download went wrong, or somebody hides what it is.", last, what)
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

// nameWarnings looks at the name of a file, and at the names in an archive.
func (c contents) nameWarnings(name string) []Warning {
	var out []Warning
	if id, title, why := pretends(name); id != "" {
		out = append(out, Warning{ID: id, Title: title, Why: why})
	} else if why := c.fits(name); why != "" {
		out = append(out, Warning{ID: "wrong-ending", Title: "Its name doesn't fit what it is", Why: why})
	}
	if c.kind == KindArchive {
		for _, inside := range c.names {
			if id, _, why := pretends(path.Base(strings.ReplaceAll(inside, `\`, "/"))); id != "" {
				out = append(out, Warning{ID: "file-in-archive", Title: "A file in it hides what it is", Why: why, Code: inside})
				break
			}
		}
		if c.locked {
			out = append(out, Warning{ID: "locked-archive", Title: "It has a password",
				Why: "No antivirus program can look into it before somebody types the password. Criminals use that to hide malware, and send the password with it."})
		}
	}
	return out
}

// traceOf finds a family of malware that leaves a file with exactly this name.
func traceOf(file string, families []handbook.Family) *handbook.Family {
	file = strings.ToLower(strings.ReplaceAll(file, `\`, "/"))
	for i := range families {
		for _, t := range families[i].Traces {
			if t.Kind != "file" {
				continue
			}
			trace := folderNames.Replace(strings.ToLower(strings.ReplaceAll(t.Value, `\`, "/")))
			// A name with a folder needs the folder too: many good programs are called enc.exe.
			if file == trace || strings.HasSuffix(file, "/"+strings.TrimPrefix(trace, "/")) {
				return &families[i]
			}
		}
	}
	return nil
}

var folderNames = strings.NewReplacer("%appdata%", "/appdata/roaming", "%localappdata%", "/appdata/local", "%temp%", "/appdata/local/temp",
	"%public%", "/users/public", "%programdata%", "/programdata")
