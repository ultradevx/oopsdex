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
		"off":       {"CmdTool: Failed with hr = 0x800106ba. Check C:\\Temp\\MpCmdRun.log for more information\r\n", 2, false, false, "", "0x800106ba"},
		"no reason": {"", 2, false, false, "", "exit code 2"},
	} {
		s := readDefender([]byte(tt.out), tt.code)
		if s.Looked != tt.looked || s.Found != tt.found || names(s) != tt.names || !strings.Contains(s.Problem, tt.problem) || (s.Problem == "") == !tt.looked {
			t.Errorf("%s: %+v", what, s)
		}
	}
}

func TestReadClam(t *testing.T) {
	for what, tt := range map[string]struct {
		out           string
		code          int
		looked, found bool
		names         string
	}{
		"nothing":                {"", 0, true, false, ""},
		"found":                  {"/home/sara/setup.exe: Win.Malware.Lumma-10012345-0 FOUND\n", 1, true, true, "Win.Malware.Lumma-10012345-0"},
		"an app":                 {"/a/A.app/b: X.Y-1 FOUND\n/a/A.app/c: X.Y-1 FOUND\n/a/A.app/d: X.Z-1 FOUND\n", 1, true, true, "X.Y-1 X.Z-1"},
		"too big":                {"/home/sara/setup.exe: Heuristics.Limits.Exceeded.MaxFileSize FOUND\n", 1, false, false, ""},
		"too big, with an error": {"/home/sara/setup.exe: Heuristics.Limits.Exceeded.MaxFileSize FOUND\n", 2, false, false, ""},
		"both":                   {"/a: Heuristics.Limits.Exceeded.MaxFileSize FOUND\n/b: X.Y-1 FOUND\n", 1, true, true, "X.Y-1"},
		"no list":                {"LibClamAV Error: cli_loaddbdir: No supported database files found in /var/lib/clamav\n", 2, false, false, ""},
		// Only the exit code decides: this is the name of a file.
		"a trick": {"/home/sara/a: b FOUND\n", 0, true, false, ""},
	} {
		s := readClam([]byte(tt.out), tt.code)
		if s.Looked != tt.looked || s.Found != tt.found || names(s) != tt.names || (s.Problem == "") == !tt.looked {
			t.Errorf("%s: %+v", what, s)
		}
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
