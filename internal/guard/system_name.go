package guard

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
)

// systemPrograms are programs of Windows whose names malware likes, because everybody has seen them in the Task
// Manager. Each has the folders in the Windows folder where the real one is: "" is the Windows folder itself. Programs
// that other programs bring along, like node.exe, python.exe or curl.exe, don't belong here.
var systemPrograms = map[string][]string{
	"audiodg.exe":       {`System32`},
	"cmd.exe":           {`System32`, `SysWOW64`},
	"conhost.exe":       {`System32`},
	"cscript.exe":       {`System32`, `SysWOW64`},
	"csrss.exe":         {`System32`},
	"ctfmon.exe":        {`System32`, `SysWOW64`},
	"dllhost.exe":       {`System32`, `SysWOW64`},
	"dwm.exe":           {`System32`},
	"explorer.exe":      {``, `SysWOW64`},
	"fontdrvhost.exe":   {`System32`, `SysWOW64`},
	"lsaiso.exe":        {`System32`},
	"lsass.exe":         {`System32`},
	"msiexec.exe":       {`System32`, `SysWOW64`},
	"mshta.exe":         {`System32`, `SysWOW64`},
	"powershell.exe":    {`System32\WindowsPowerShell\v1.0`, `SysWOW64\WindowsPowerShell\v1.0`},
	"regsvr32.exe":      {`System32`, `SysWOW64`},
	"rundll32.exe":      {`System32`, `SysWOW64`},
	"runtimebroker.exe": {`System32`},
	"searchindexer.exe": {`System32`, `SysWOW64`},
	"services.exe":      {`System32`},
	"sihost.exe":        {`System32`},
	"smss.exe":          {`System32`},
	"spoolsv.exe":       {`System32`},
	"svchost.exe":       {`System32`, `SysWOW64`},
	"taskhostw.exe":     {`System32`},
	"taskmgr.exe":       {`System32`, `SysWOW64`},
	"userinit.exe":      {`System32`, `SysWOW64`},
	"wininit.exe":       {`System32`},
	"winlogon.exe":      {`System32`},
	"wmiprvse.exe":      {`System32\wbem`, `SysWOW64\wbem`},
	"wscript.exe":       {`System32`, `SysWOW64`},
}

// realFolders are the folders in the Windows folder where the real program with this name is. On a computer with an ARM
// processor, SysArm32 and SyChpe32 are like SysWOW64. A program with 32 bits finds the real System32 as Sysnative.
func realFolders(name string) []string {
	var out []string
	for _, folder := range systemPrograms[name] {
		out = append(out, folder)
		if rest, ok := strings.CutPrefix(folder, `System32`); ok {
			out = append(out, `Sysnative`+rest)
		}
		if rest, ok := strings.CutPrefix(folder, `SysWOW64`); ok {
			out = append(out, `SysArm32`+rest, `SyChpe32`+rest)
		}
	}
	return out
}

// copyFolders are where Windows keeps copies of its programs: WinSxS always, and servicing during an update. Only Windows
// itself can write into them. An old Windows folder like C:\Windows.old doesn't count: anybody can make a folder with
// that name.
var copyFolders = []string{`WinSxS`, `servicing`}

// inRealFolder says whether a file with the name of a program of Windows is where Windows keeps it. windowsFolder is only
// for Windows, where it can have another name.
func inRealFolder(system, windowsFolder, file, name string) bool {
	if system != "windows" {
		// Other systems have no programs of Windows, only copies: in Wine, or on the disk of Windows.
		file = strings.ToLower(strings.ReplaceAll(file, `\`, "/"))
		i := strings.LastIndex(file, "/windows/")
		if i < 0 {
			return false
		}
		windowsFolder, file = `C:\Windows`, `C:\Windows\`+strings.ReplaceAll(file[i+len("/windows/"):], "/", `\`)
	}
	file, windowsFolder = usualPath("windows", file), strings.TrimRight(usualPath("windows", windowsFolder), `\`)
	if windowsFolder == "" {
		windowsFolder = `C:\Windows`
	}
	for _, folder := range copyFolders {
		if inFolder("windows", windowsFolder+`\`+folder, file) {
			return true
		}
	}
	i := strings.LastIndexByte(file, '\\')
	if i < 0 {
		return false
	}
	return slices.ContainsFunc(realFolders(name), func(folder string) bool {
		return strings.EqualFold(file[:i], strings.TrimSuffix(windowsFolder+`\`+folder, `\`))
	})
}

// lookAlike are signs that look like a small Latin letter. They are a small part of the list of Unicode in
// https://www.unicode.org/reports/tr39/: only what the names of systemPrograms need.
var lookAlike = map[rune]rune{
	'0': 'o', '1': 'l', 'I': 'l', '|': 'l', '\u0131': 'i', // ı
	// Cyrillic: а е о р с у х ѕ і ј һ ԁ ԛ ԝ ӏ ѵ, and А В Е К М Н О Р С Т Х Ѕ І Ј Ӏ Ү
	'\u0430': 'a', '\u0435': 'e', '\u043e': 'o', '\u0440': 'p', '\u0441': 'c', '\u0443': 'y', '\u0445': 'x', '\u0455': 's',
	'\u0456': 'i', '\u0458': 'j', '\u04bb': 'h', '\u0501': 'd', '\u051b': 'q', '\u051d': 'w', '\u04cf': 'l', '\u0475': 'v',
	'\u0410': 'a', '\u0412': 'b', '\u0415': 'e', '\u041a': 'k', '\u041c': 'm', '\u041d': 'h', '\u041e': 'o', '\u0420': 'p',
	'\u0421': 'c', '\u0422': 't', '\u0425': 'x', '\u0405': 's', '\u0406': 'l', '\u0408': 'j', '\u04c0': 'l', '\u04ae': 'y',
	// Greek: α γ ι κ ν ο ρ υ χ, and Α Β Ε Ζ Η Ι Κ Μ Ν Ο Ρ Τ Υ Χ
	'\u03b1': 'a', '\u03b3': 'y', '\u03b9': 'i', '\u03ba': 'k', '\u03bd': 'v', '\u03bf': 'o', '\u03c1': 'p', '\u03c5': 'u',
	'\u03c7': 'x', '\u0391': 'a', '\u0392': 'b', '\u0395': 'e', '\u0396': 'z', '\u0397': 'h', '\u0399': 'l', '\u039a': 'k',
	'\u039c': 'm', '\u039d': 'n', '\u039f': 'o', '\u03a1': 'p', '\u03a4': 't', '\u03a5': 'y', '\u03a7': 'x',
}

// lookAlikePairs are two letters that look like one.
var lookAlikePairs = [][2]string{{"rn", "m"}, {"vv", "w"}, {"cl", "d"}}

// skeleton writes a name in small letters, with the letter that each sign looks like. changes says in words what it
// replaced.
func skeleton(name string) (string, []string) {
	var changes []string
	note := func(change string) {
		if !slices.Contains(changes, change) {
			changes = append(changes, change)
		}
	}
	if trimmed := strings.TrimRight(name, " ."); trimmed != name {
		name = trimmed
		note("a space or a dot at the end")
	}
	var b strings.Builder
	for _, r := range name {
		if invisible(r) {
			note("a sign that you can't see")
			continue
		}
		sign := r
		if r >= 0xff01 && r <= 0xff5e { // the wide letters of Chinese and Japanese
			r -= 0xff01 - '!'
		}
		to, ok := lookAlike[r]
		if !ok {
			to = unicode.ToLower(r)
		}
		if to != unicode.ToLower(sign) {
			note(fmt.Sprintf("%s instead of %c", describeSign(sign), to))
		}
		b.WriteRune(to)
	}
	s := b.String()
	for _, pair := range lookAlikePairs {
		if strings.Contains(s, pair[0]) {
			s = strings.ReplaceAll(s, pair[0], pair[1])
			note(fmt.Sprintf("%c and %c instead of %s", pair[0][0], pair[0][1], pair[1]))
		}
	}
	return s, changes
}

// describeSign names a sign that looks like a letter.
func describeSign(r rune) string {
	switch {
	case r >= '0' && r <= '9':
		return fmt.Sprintf("the digit %c", r)
	case r == 'I':
		return "a capital i"
	case r >= 0xff01 && r <= 0xff5e:
		return fmt.Sprintf("the wide sign %c", r)
	case unicode.Is(unicode.Cyrillic, r):
		return fmt.Sprintf("the Cyrillic letter %c", r)
	case unicode.Is(unicode.Greek, r):
		return fmt.Sprintf("the Greek letter %c", r)
	}
	return fmt.Sprintf("the sign %c", r)
}

const systemNameID = "system-name"

// systemName warns about a program with the name of a part of Windows that isn't where Windows keeps that part, and about
// a name that only looks like one. file is where the file really is.
func systemName(system, windowsFolder, file, name string) (Warning, bool) {
	real := strings.ToLower(name)
	// The names of Windows have no other letters, and Go writes some of them in small letters like Latin ones: İ is i.
	exact := systemPrograms[real] != nil && !strings.ContainsFunc(name, func(r rune) bool { return r > unicode.MaxASCII })
	var changes []string
	if !exact {
		if real, changes = skeleton(name); systemPrograms[real] == nil {
			return Warning{}, false
		}
	}
	if system != "windows" || windowsFolder == "" {
		windowsFolder = `C:\Windows`
	}
	where := strings.TrimSuffix(windowsFolder+`\`+systemPrograms[real][0], `\`)
	if exact {
		if inRealFolder(system, windowsFolder, file, real) {
			return Warning{}, false
		}
		return Warning{ID: systemNameID, Title: "It has the name of a part of Windows",
			Why: fmt.Sprintf("The real %s is in %s, and this one is somewhere else. Malware likes the names of programs that everybody has seen in the Task Manager.", real, where)}, true
	}
	switch {
	case len(changes) == 0: // like a capital letter that only looks like the right one
		changes = []string{"a letter that only looks the same"}
	case len(changes) > 2:
		changes = changes[:2]
	}
	return Warning{ID: systemNameID, Title: "Its name only looks like a part of Windows",
		Why: fmt.Sprintf("It looks like %s, but it has %s. The real %s is in %s. Malware takes names like this, so that nobody notices it in a list of programs.", real, strings.Join(changes, ", and "), real, where)}, true
}

// alphabets are the ones whose letters look the same. A word with letters from two of them is strange. A word with other
// letters is fine, also together with Latin ones, like in Chinese names.
var alphabets = []struct {
	name  string
	table *unicode.RangeTable
}{{"Latin", unicode.Latin}, {"Cyrillic", unicode.Cyrillic}, {"Greek", unicode.Greek}}

// mixedWord finds a word with letters from two of alphabets, and says which two.
func mixedWord(name string) (word, first, second string) {
	for _, w := range strings.FieldsFunc(name, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsMark(r) }) {
		var found []string
		for _, a := range alphabets {
			if strings.ContainsFunc(w, func(r rune) bool { return unicode.Is(a.table, r) }) {
				found = append(found, a.name)
			}
		}
		if len(found) > 1 {
			return w, found[0], found[1]
		}
	}
	return "", "", ""
}

// fakeName warns about the names of a program that pretend to be a part of Windows, or mix alphabets in one word. file
// is where the program really is. The names of other files can mix alphabets: they start nothing.
func fakeName(system, windowsFolder, file string, program bool, names ...string) (Warning, bool) {
	for _, name := range names {
		if w, ok := systemName(system, windowsFolder, file, name); ok {
			return w, true
		}
	}
	if !program {
		return Warning{}, false
	}
	for _, name := range names {
		if word, first, second := mixedWord(name); word != "" {
			return Warning{ID: "mixed-alphabets", Title: "Its name mixes alphabets",
				Why: fmt.Sprintf("In the word %q, some letters are %s and some are %s. Many of them look the same, so a name like this looks like another one. People don't write a word like that.", word, first, second)}, true
		}
	}
	return Warning{}, false
}
