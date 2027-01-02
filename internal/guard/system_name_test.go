package guard

import (
	"context"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

func TestSystemName(t *testing.T) {
	const (
		none  = ""
		name  = "It has the name of a part of Windows"
		looks = "Its name only looks like a part of Windows"
	)
	for _, tt := range []struct{ system, file, want string }{
		{"windows", `C:\Users\Sara\Downloads\svchost.exe`, name},
		{"windows", `C:\Windows\System32\svchost.exe`, none},
		{"windows", `C:\WINDOWS\system32\SVCHOST.EXE`, none},
		{"windows", `C:\Windows\SysWOW64\svchost.exe`, none},
		{"windows", `C:\Windows\SysArm32\svchost.exe`, none},
		{"windows", `C:\Windows\Sysnative\cmd.exe`, none}, // for programs with 32 bits
		{"windows", `\\?\C:\Windows\System32\svchost.exe`, none},
		{"windows", `C:\Windows\WinSxS\amd64_microsoft-windows-services-svchost_31bf3856ad364e35_10.0.19041.1_none_2a3ab266bab4ac10\svchost.exe`, none},
		{"windows", `C:\Windows\servicing\LCU\Package_for_RollupFix~31bf3856ad364e35~amd64~~19041.1.1.1\amd64_microsoft-windows-lsa-minwin_31bf3856ad364e35_10.0.19041.1_none_b1e4592f47b9a355\f\lsass.exe`, none},
		{"windows", `C:\Windows\explorer.exe`, none},
		{"windows", `C:\Windows\System32\wbem\WmiPrvSE.exe`, none},
		{"windows", `C:\Windows\System32\WindowsPowerShell\v1.0\powershell.exe`, none},
		{"windows", `C:\Windows\SIHOST.EXE`, name},            // old malware liked the Windows folder itself
		{"windows", `C:\Windows\Temp\svchost.exe`, name},      // every program can write there
		{"windows", `C:\Windows\SysWOW64\lsass.exe`, name},    // it only has a 64-bit one
		{"windows", `C:\Windows\System32\WmiPrvSE.exe`, name}, // it is in wbem
		{"windows", `C:\Windows.old\WINDOWS\System32\svchost.exe`, name},
		{"windows", `C:\Windows \System32\svchost.exe`, name}, // a folder that attacks make, with a space
		{"windows", `C:\Users\Sara\AppData\Local\Microsoft\Windows\System32\svchost.exe`, name},
		{"windows", `D:\Windows\System32\svchost.exe`, name},
		{"windows", `C:\Users\Sara\Downloads\svch0st.exe`, looks},
		{"windows", `C:\Windows\System32\svch0st.exe`, looks},
		{"windows", `C:\Users\Sara\Downloads\svch` + "\u043e" + `st.exe`, looks}, // a Cyrillic о
		{"windows", `C:\Users\Sara\Downloads\svch` + "\u03bf" + `st.exe`, looks}, // a Greek ο
		{"windows", `C:\Users\Sara\Downloads\Isass.exe`, looks},
		{"windows", `C:\Users\Sara\Downloads\rundII32.exe`, looks},
		{"windows", `C:\Users\Sara\Downloads\srnss.exe`, looks},
		{"windows", `C:\Users\Sara\Downloads\` + "\uff53\uff56\uff43\uff48\uff4f\uff53\uff54" + `.exe`, looks},
		{"windows", `C:\Users\Sara\Downloads\svc` + "\u200b" + `host.exe`, looks},
		{"windows", `C:\Users\Sara\Downloads\S` + "\u0130" + `HOST.EXE`, looks}, // a capital İ with a dot
		{"windows", `C:\Users\Sara\Downloads\svchost.exe.`, looks},
		// Other names are fine, also near ones. Programs bring their own node.exe or curl.exe.
		{"windows", `C:\Users\Sara\Downloads\service.exe`, none},
		{"windows", `C:\Users\Sara\Downloads\svchost.txt`, none},
		{"windows", `C:\Program Files\nodejs\node.exe`, none},
		{"windows", `C:\Program Files\Git\usr\bin\curl.exe`, none},
		{"windows", `C:\Users\Sara\Downloads\پرۆگرام.exe`, none},
		{"windows", `C:\Users\Sara\Downloads\bernameya-nû.exe`, none},
		{"windows", `C:\Users\Sara\Downloads\برنامج.exe`, none},
		{"windows", `C:\Users\Sara\Downloads\Установка.exe`, none},
		{"windows", `C:\Users\Sara\Downloads\微信安装程序.exe`, none},
		{"windows", `C:\Users\Sara\Downloads\Πρόγραμμα.exe`, none},
		// Other systems have only copies, like in Wine or on the disk of Windows.
		{"linux", `/home/sara/Downloads/svchost.exe`, name},
		{"linux", `/home/sara/Windows/svchost.exe`, name},
		{"linux", `/home/sara/.wine/drive_c/windows/system32/svchost.exe`, none},
		{"linux", `/home/sara/.wine/drive_c/windows/explorer.exe`, none},
		{"linux", `/mnt/c/Windows/System32/svchost.exe`, none},
		{"linux", `/home/sara/Downloads/svch0st.exe`, looks},
		{"darwin", `/Users/sara/Library/Application Support/CrossOver/Bottles/Steam/drive_c/windows/syswow64/rundll32.exe`, none},
		{"darwin", `/Users/sara/Downloads/lsass.exe`, name},
	} {
		base := tt.file[strings.LastIndexAny(tt.file, `\/`)+1:]
		w, ok := systemName(tt.system, `C:\Windows`, tt.file, base)
		if got := w.Title; got != tt.want || ok != (tt.want != none) || ok && (w.ID != systemNameID || w.Why == "") {
			t.Errorf("%s on %s: got %q, %+v", tt.file, tt.system, got, w)
		}
	}
}

func TestSystemNameSays(t *testing.T) {
	for _, tt := range []struct{ windowsFolder, file, want string }{
		{`C:\Windows`, `C:\Users\Sara\Downloads\svchost.exe`, `The real svchost.exe is in C:\Windows\System32, and this one is somewhere else.`},
		{`C:\Windows`, `C:\Users\Sara\Downloads\explorer.exe`, `The real explorer.exe is in C:\Windows, and`},
		{`D:\WIN`, `C:\Windows\System32\svchost.exe`, `The real svchost.exe is in D:\WIN\System32`},
		{`C:\Windows`, `C:\Users\Sara\Downloads\svch0st.exe`, `It looks like svchost.exe, but it has the digit 0 instead of o. The real svchost.exe is in C:\Windows\System32.`},
		{`C:\Windows`, `C:\Users\Sara\Downloads\svch` + "\u043e" + `st.exe`, "the Cyrillic letter \u043e instead of o."},
		{`C:\Windows`, `C:\Users\Sara\Downloads\Isass.exe`, "a capital i instead of l."},
		{`C:\Windows`, `C:\Users\Sara\Downloads\srnss.exe`, "r and n instead of m."},
		{`C:\Windows`, `C:\Users\Sara\Downloads\svc` + "\u200b" + `h0st.exe`, "a sign that you can't see, and the digit 0 instead of o."},
		{`C:\Windows`, `C:\Users\Sara\Downloads\S` + "\u0130" + `HOST.EXE`, "a letter that only looks the same."},
	} {
		w, _ := systemName("windows", tt.windowsFolder, tt.file, tt.file[strings.LastIndexByte(tt.file, '\\')+1:])
		if !strings.Contains(w.Why, tt.want) || strings.Contains(strings.ToLower(w.Why), "safe") {
			t.Errorf("%s: got %q, want %q", tt.file, w.Why, tt.want)
		}
	}
	if w, ok := systemName("windows", `D:\WIN`, `D:\win\SYSTEM32\svchost.exe`, "svchost.exe"); ok {
		t.Errorf("Windows in another folder: %+v", w)
	}
	if w, _ := systemName("linux", "/opt/windows", "/home/sara/Downloads/svchost.exe", "svchost.exe"); !strings.Contains(w.Why, `C:\Windows\System32`) {
		t.Errorf("on Linux: %s", w.Why)
	}
}

// Each name is its own skeleton. So no name looks like two, and the pairs of letters only change a fake name.
func TestSkeletonOfSystemPrograms(t *testing.T) {
	for name := range systemPrograms {
		if s, changes := skeleton(name); s != name || changes != nil || strings.ToLower(name) != name || realFolders(name) == nil {
			t.Errorf("%s: %q %v", name, s, changes)
		}
	}
}

func TestMixedWord(t *testing.T) {
	for name, want := range map[string]string{
		"Chr\u043eme.exe":         "Chr\u043eme Latin Cyrillic",
		"setup-\u0440ay.exe":      "\u0440ay Latin Cyrillic",
		"\u03b1lpha.exe":          "\u03b1lpha Latin Greek",
		"\u041f\u03bf\u0440т.exe": "\u041f\u03bf\u0440т Cyrillic Greek",
		"Chrome.exe":              "",
		"Установка.exe":           "", // the ending is another word
		"Програм_Program.exe":     "",
		"QQ音乐.exe":                "", // Chinese names often have Latin letters in the same word
		"µTorrent.exe":            "", // the micro sign belongs to no alphabet
		"پرۆگرام.exe":             "",
		"bernameya-nû.exe":        "",
		"Πρόγραμμα.exe":           "",
		"インストーラー.exe":             "",
	} {
		word, first, second := mixedWord(name)
		if got := strings.TrimSpace(word + " " + first + " " + second); got != want {
			t.Errorf("%s: got %q, want %q", name, got, want)
		}
	}
}

func TestFakeName(t *testing.T) {
	for _, tt := range []struct {
		file    string
		program bool
		names   []string
		want    string
	}{
		{`C:\Users\Sara\Downloads\svchost.exe`, true, []string{"svchost.exe"}, systemNameID},
		{`C:\Windows\System32\svchost.exe`, true, []string{"svchost.exe"}, ""},
		// A link with the name of a part of Windows counts too, if the program isn't that part.
		{`C:\Users\Sara\AppData\Roaming\helper.exe`, true, []string{"svchost.exe", "helper.exe"}, systemNameID},
		{`C:\Windows\System32\svchost.exe`, true, []string{"svchost.exe", "svchost.exe"}, ""},
		{`C:\Users\Sara\Downloads\svch` + "\u043e" + `st.exe`, true, []string{"svch\u043est.exe"}, systemNameID},
		{`C:\Users\Sara\Downloads\Chr` + "\u043e" + `me.exe`, true, []string{"Chr\u043eme.exe"}, "mixed-alphabets"},
		{`C:\Users\Sara\Downloads\Chr` + "\u043e" + `me.txt`, false, []string{"Chr\u043eme.txt"}, ""},
		{`C:\Users\Sara\Downloads\Установка.exe`, true, []string{"Установка.exe"}, ""},
	} {
		w, ok := fakeName("windows", `C:\Windows`, tt.file, tt.program, tt.names...)
		if w.ID != tt.want || ok != (tt.want != "") {
			t.Errorf("%s: got %+v", tt.file, w)
		}
	}
}

// Examine and the scan of running programs both look at names through nameWarnings.
func TestExamineFakeName(t *testing.T) {
	for name, want := range map[string]string{
		"svchost.exe":           systemNameID,
		"svch0st.exe":           systemNameID,
		"Chr\u043eme.exe":       "mixed-alphabets",
		"Chr\u043eme Notes.txt": "",
		"Установка.exe":         "",
		"微信安装程序.exe":            "",
		"setup.exe":             "",
	} {
		data := windowsExample(false)
		if strings.HasSuffix(name, ".txt") {
			data = "hello"
		}
		p := examineExample(t, name, data, system{})
		got := ""
		for _, w := range p.Warnings {
			if w.ID == systemNameID || w.ID == "mixed-alphabets" {
				got = w.ID
			}
		}
		if got != want {
			t.Errorf("%s: got %q, want %q: %+v", name, got, want, p.Warnings)
		}
	}
}

// The real programs of this Windows give no warning.
func TestRealSystemPrograms(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("only Windows has them")
	}
	windowsFolder := os.Getenv("SYSTEMROOT")
	found := 0
	for name := range systemPrograms {
		for _, folder := range realFolders(name) {
			file := filepath.Join(windowsFolder, folder, name)
			if _, err := os.Stat(file); err != nil {
				continue // like SysArm32 on a computer without ARM
			}
			found++
			if w, ok := fakeName(runtime.GOOS, windowsFolder, file, true, filepath.Base(file)); ok {
				t.Errorf("%s: %+v", file, w)
			}
		}
	}
	if found < len(systemPrograms)/2 {
		t.Errorf("only %d of the programs are there", found)
	}
	p, err := system{}.or().examine(context.Background(), filepath.Join(windowsFolder, "System32", "svchost.exe"), nil, nil)
	if err != nil || slices.ContainsFunc(p.Warnings, func(w Warning) bool { return w.ID == systemNameID }) {
		t.Errorf("%+v %v", p.Warnings, err)
	}
}

// The sign in the handbook finds the same names for the commands of programs that start by themselves.
func TestSystemNameSign(t *testing.T) {
	signs, err := handbook.LoadSigns(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(signs, func(s handbook.Sign) bool { return s.ID == "guard/start/system-name" })
	if i < 0 {
		t.Fatal("the sign is missing")
	}
	s := &signs[i]
	text, err := os.ReadFile("../../handbook/guard/start/system-name.md")
	if err != nil {
		t.Fatal(err)
	}
	inSign := map[string]bool{}
	for _, m := range regexp.MustCompile(`\((audiodg\|[a-z0-9|]+)\)`).FindAllStringSubmatch(string(text), -1) {
		for _, n := range strings.Split(m[1], "|") {
			inSign[n+".exe"] = true
		}
	}
	if want := slices.Sorted(maps.Keys(systemPrograms)); !slices.Equal(slices.Sorted(maps.Keys(inSign)), want) {
		t.Errorf("the sign has %v, but the list has %v", slices.Sorted(maps.Keys(inSign)), want)
	}
	for name := range systemPrograms {
		for _, command := range []string{`C:\Users\Sara\AppData\Roaming\` + name, `"C:\ProgramData\Intel\` + strings.ToUpper(name) + `" -k netsvcs`} {
			if !s.Finds(command) {
				t.Errorf("it doesn't find %s", command)
			}
		}
		for _, folder := range realFolders(name) {
			for _, windows := range []string{`C:\Windows`, `%SystemRoot%`, `%windir%`} {
				if command := strings.TrimSuffix(windows+`\`+folder, `\`) + `\` + name + " /x"; s.Finds(command) {
					t.Errorf("it finds %s", command)
				}
			}
		}
	}
}
