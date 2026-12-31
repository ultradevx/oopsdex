package guard

import (
	"strings"
	"testing"
)

func names(s Scan) string {
	var out []string
	for _, t := range s.Threats {
		out = append(out, t.Name)
	}
	return strings.Join(out, " ")
}

func TestReadDefender(t *testing.T) {
	const frame = "Scan starting...\r\nScan finished.\r\n"
	for what, tt := range map[string]struct {
		out           string
		code          int
		looked, found bool
		names         string
		problem       string
	}{
		"nothing": {frame + `Scanning C:\Users\Sara\setup.exe found no threats.` + "\r\n", 0, true, false, "", ""},
		"English": {frame + `Scanning C:\Users\Sara\a.exe found 1 threats.` + "\r\n\r\n<===========================LIST OF DETECTED THREATS==========================>\r\n----------------------------- Threat information ------------------------------\r\n" +
			"Threat                  : Trojan:Win32/LummaStealer.CCJB!MTB\r\nResources               : 1 total\r\n" + `    file                : C:\Users\Sara\a.exe` + "\r\n", 2, true, true, "Trojan:Win32/LummaStealer.CCJB!MTB", ""},
		"German": {"Bedrohung               : Ransom:Win32/WannaCrypt.A!rsm\r\nRessourcen              : 1 insgesamt\r\n" + `    file                : C:\Benutzer\a.exe` + "\r\n", 2, true, true, "Ransom:Win32/WannaCrypt.A!rsm", ""},
		"French": {"Menace\u00a0: Backdoor:MSIL/AsyncRAT.A!MTB\r\n", 2, true, true, "Backdoor:MSIL/AsyncRAT.A!MTB", ""},
		// A console in Chinese has its own letters, which are no UTF-8.
		"Chinese": {"\xcd\xfe\xd0\xb2                    : Virus:DOS/EICAR_Test_File\r\n", 2, true, true, "Virus:DOS/EICAR_Test_File", ""},
		"UTF-16":  {strings.Join(strings.Split("Threat : Trojan:Script/Wacatac.H!ml\n", ""), "\x00"), 2, true, true, "Trojan:Script/Wacatac.H!ml", ""},
		"two": {"Threat : Trojan:Win32/A.B!ml\r\n" + `    file : C:\a.zip->Virus:DOS/Not.A.Threat` + "\r\n" + `    file : C:\a.zip->x Virus:DOS/Not.A.Threat` + "\r\nThreat : Trojan:Win32/A.B!ml\r\nThreat : HackTool:Win64/C\r\n",
			2, true, true, "Trojan:Win32/A.B!ml HackTool:Win64/C", ""},
		"off":           {"CmdTool: Failed with hr = 0x800106ba. Check C:\\Temp\\MpCmdRun.log for more information\r\n", 2, false, false, "", "error 0x800106ba"},
		"another error": {"", 5, false, false, "", "exit code 5"},
		// It prints nothing about some names, like ones with Chinese letters. With an error, it says so.
		"no name":                          {frame, 2, true, true, "", "gave no name"},
		"no output":                        {"", 2, true, true, "", "gave no name"},
		"a number, no name":                {frame + `Scanning C:\Users\Sara\a.exe found 1 threats.` + "\r\n", 2, true, true, "", "gave no name"},
		"a name of another shape":          {frame + `Scanning C:\Users\Sara\a.exe found 1 threats.` + "\r\nThreat                  : Something new\r\n", 2, true, true, "", "gave no name"},
		"a file with the name of an error": {frame + `Scanning C:\Users\Sara\hr = 0x80508023.exe found 1 threats.` + "\r\n", 2, true, true, "", "gave no name"},
		// The archive has a file with line breaks in its name, which looks like another threat.
		"a trick": {frame + `Scanning C:\Users\Sara\a.exe found 1 threats.` + "\r\nThreat                  : Trojan:Win32/LummaStealer.CCJB!MTB\r\nResources               : 1 total\r\n" +
			`    file                : C:\Users\Sara\a.exe->x` + "\nThreat : PUA:Win32/uTorrent\r\n", 2, true, true, "Trojan:Win32/LummaStealer.CCJB!MTB", ""},
		"a trick without a number": {"Threat : Trojan:Win32/A.B!ml\r\n" + `    file : C:\a.zip->x` + "\n Threat : PUA:Win32/uTorrent\r\n", 2, true, true, "Trojan:Win32/A.B!ml", ""},
	} {
		s := readDefender([]byte(tt.out), tt.code, `C:\Users\Sara\a.exe`)
		if s.Looked != tt.looked || s.Found != tt.found || names(s) != tt.names || !strings.Contains(s.Problem, tt.problem) || (s.Problem == "") == (tt.problem != "") {
			t.Errorf("%s: %+v", what, s)
		}
	}
}

func TestReadClam(t *testing.T) {
	const looked, partly, nobody, found, asIf = "looked", "partly", "nobody", "found", "found, without a name"
	for what, tt := range map[string]struct {
		file, out string
		code      int
		want      string
		names     string
	}{
		"nothing":                   {"/a/setup.exe", "", 0, looked, ""},
		"found":                     {"/a/setup.exe", "/a/setup.exe: Win.Malware.Lumma-10012345-0 FOUND\n", 1, found, "Win.Malware.Lumma-10012345-0"},
		"an app":                    {"/a/A.app", "/a/A.app/b: X.Y-1 FOUND\n/a/A.app/c: X.Y-1 FOUND\n/a/A.app/d: e: X.Z-1 FOUND\n", 1, found, "X.Y-1 X.Z-1"},
		"too big":                   {"/a/setup.exe", "/a/setup.exe: Heuristics.Limits.Exceeded.MaxFileSize FOUND\n", 1, partly, ""},
		"too big, with an error":    {"/a/setup.exe", "/a/setup.exe: Heuristics.Limits.Exceeded.MaxFileSize FOUND\n", 2, partly, ""},
		"both":                      {"/a", "/a/a: Heuristics.Limits.Exceeded.MaxFileSize FOUND\n/a/b: X.Y-1 FOUND\n", 1, found, "X.Y-1"},
		"a password":                {"/a/a.zip", "/a/a.zip: Heuristics.Encrypted.Zip FOUND\n", 1, looked + ", locked", ""},
		"no list":                   {"/a/setup.exe", "LibClamAV Error: cli_loaddbdir: No supported database files found in /var/lib/clamav\n", 2, nobody, ""},
		"a name with a blank":       {"/a/setup.exe", "/a/setup.exe: X Y-1 FOUND\n", 1, found, "X Y-1"},
		"a line that it can't read": {"/a/setup.exe", "setup.exe has X.Y-1\n", 1, asIf, ""},
		// This is the name of a file, and only the exit code says whether it found something.
		"a trick":                           {"/a/a: b FOUND", "/a/a: b FOUND\n", 0, looked, ""},
		"a line break in the name":          {"/a/x: Win.Ransomware.Akira-1-0 FOUND\nb.exe", "/a/x: Win.Ransomware.Akira-1-0 FOUND\nb.exe: X.Y-1 FOUND\n", 1, found, "X.Y-1"},
		"a line break and only a limit":     {"/a/x: Win.Ransomware.Akira-1-0 FOUND\nb.exe", "/a/x: Win.Ransomware.Akira-1-0 FOUND\nb.exe: Heuristics.Limits.Exceeded.MaxFiles FOUND\n", 1, partly, ""},
		"a line break in the name, no path": {"/a/b.exe", "x: Win.Ransomware.Akira-1-0 FOUND\n/a/b.exe: X.Y-1 FOUND\n", 1, found, "X.Y-1"},
	} {
		s := readClam([]byte(tt.out), tt.code, tt.file, false)
		got := nobody
		switch {
		case s.Found && len(s.Threats) == 0:
			got = asIf
		case s.Found:
			got = found
		case s.Partly:
			got = partly
		case s.Looked:
			got = looked
		}
		if s.Locked {
			got += ", locked"
		}
		if got != tt.want || names(s) != tt.names || s.Looked != (s.Found || strings.HasPrefix(got, looked)) || (s.Problem == "") != (got == found || strings.HasPrefix(got, looked)) {
			t.Errorf("%s: %s, %+v", what, got, s)
		}
	}
	// In an app, nobody can tell a file with a line break in its name from the answer.
	if s := readClam([]byte("/a/A.app/x: Win.Ransomware.Akira-1-0 FOUND\nb: X.Y-1 FOUND\n"), 1, "/a/A.app", true); !s.Found || len(s.Threats) != 0 || s.Problem == "" {
		t.Errorf("an app with a broken name: %+v", s)
	}
}

func TestNewestVersion(t *testing.T) {
	if got := newestVersion([]string{"4.18.2411.0-0", "4.18.24090.11-0", "4.18.24090.9-0", "backup", "4.9.99999.1-0"}); got != "4.18.24090.11-0" {
		t.Errorf("got %q", got)
	}
	if got := newestVersion(nil); got != "" {
		t.Errorf("no version: %q", got)
	}
}
