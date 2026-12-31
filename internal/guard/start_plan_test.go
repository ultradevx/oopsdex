package guard

import (
	"encoding/xml"
	"strings"
	"testing"
)

func TestStartPlan(t *testing.T) {
	const windows = `C:\Users\Sara\Downloads\setup.exe`
	program := func(kind Kind, of string) Program {
		return Program{File: windows, Size: 1, Kind: kind, Type: of, Scan: Scan{Looked: true}}
	}
	with := func(p Program, change func(p *Program)) Program {
		change(&p)
		return p
	}
	normal := program(KindWindowsProgram, "")
	malware := program(KindWindowsProgram, "")
	malware.Scan.Found = true
	careful := program(KindWindowsProgram, "")
	careful.Warnings = []Warning{{}}
	nobody := func(p *Program) { p.Scan = Scan{Problem: "Nobody looked."} }
	for _, tt := range []struct {
		what           string
		program        Program
		system         string
		sandbox        bool // the computer has one
		start, withBox bool
	}{
		{"malware, with a sandbox", malware, "windows", true, false, true},
		{"malware, without one", malware, "windows", false, false, false},
		{"malware of another system", malware, "linux", false, false, false},
		{"warnings, with a sandbox", careful, "windows", true, true, true},
		{"warnings, without one", careful, "windows", false, true, false},
		{"nothing found", program(KindWindowsProgram, ""), "windows", true, true, true},
		{"a batch file", program(KindScript, "Windows batch"), "windows", true, true, true},
		{"a batch file on Linux", program(KindScript, "Windows batch"), "linux", false, false, false},
		{"a shell script on Linux", program(KindScript, "Shell"), "linux", false, true, false},
		{"AppleScript on Linux", program(KindScript, "AppleScript"), "linux", false, false, false},
		{"AppleScript on macOS", program(KindScript, "AppleScript"), "darwin", false, true, false},
		{"a Windows program on macOS", program(KindWindowsProgram, ""), "darwin", false, false, false},
		{"a Linux program on Windows", program(KindLinuxProgram, ""), "windows", true, false, false},
		{"an Android app", program(KindAndroid, "APK"), "linux", false, false, false},
		{"Java", program(KindJava, "JAR"), "linux", false, true, false},
		{"an archive", program(KindArchive, "ZIP"), "windows", true, false, true},
		{"something else", program(KindOther, ""), "linux", false, false, false},
		{"directly on a drive", with(normal, func(p *Program) { p.File = `C:\setup.exe` }), "windows", true, true, false},
		{"malware directly on a drive", with(malware, func(p *Program) { p.File = `C:\setup.exe` }), "windows", true, false, false},
		{"it is gone", with(normal, func(p *Program) { p.Gone = true; nobody(p) }), "windows", true, false, false},
		{"it is empty", with(normal, func(p *Program) { p.Size = 0; nobody(p) }), "windows", true, false, false},
	} {
		p := startPlan(tt.program, tt.system, tt.sandbox)
		if p.Start != tt.start || (p.Sandbox != "") != tt.withBox || p.Why == "" {
			t.Errorf("%s: %+v", tt.what, p)
		}
	}

	// The reason must say what nobody did.
	for _, p := range []Program{normal, careful} {
		scanned, not := startPlan(p, "windows", false), startPlan(with(p, nobody), "windows", false)
		if strings.Contains(scanned.Why, "No antivirus program looked") || !strings.Contains(not.Why, "No antivirus program looked") || !not.Start {
			t.Errorf("scanned: %s\nnot scanned: %s", scanned.Why, not.Why)
		}
		part := startPlan(with(p, func(p *Program) { p.Scan = Scan{Partly: true} }), "windows", false)
		if !strings.Contains(part.Why, "maybe it didn't look at all") {
			t.Errorf("only a part: %s", part.Why)
		}
	}
	if p := startPlan(with(normal, func(p *Program) { p.File = `C:\setup.exe` }), "windows", true); !strings.Contains(p.Why, "whole drive") {
		t.Errorf("directly on a drive: %s", p.Why)
	}
	if p := startPlan(normal, "windows", true); !strings.Contains(p.Why, "can read the other files in its folder") {
		t.Errorf("in a folder: %s", p.Why)
	}
}

func TestSandboxFile(t *testing.T) {
	for file, folder := range map[string]string{
		`C:\Users\Sara\Downloads\setup.exe`:                             `C:\Users\Sara\Downloads`,
		`C:\Tom & Sara's <files>\a</HostFolder><ReadOnly>\setup.exe`:    `C:\Tom & Sara's <files>\a</HostFolder><ReadOnly>`,
		`D:\Програми\ملفات\setup.exe`:                                   `D:\Програми\ملفات`,
		`C:\]]><!--<LogonCommand><Command>calc</Command>\setup & a.exe`: `C:\]]><!--<LogonCommand><Command>calc</Command>`,
	} {
		text := sandboxFile(file)
		var got struct {
			XMLName      xml.Name `xml:"Configuration"`
			Networking   string
			Protected    string `xml:"ProtectedClient"`
			LogonCommand *struct{}
			Folders      []struct {
				HostFolder string
				ReadOnly   []string
			} `xml:"MappedFolders>MappedFolder"`
		}
		if err := xml.Unmarshal([]byte(text), &got); err != nil {
			t.Errorf("%s: %v\n%s", file, err, text)
			continue
		}
		if got.Networking != "Disable" || got.Protected != "Enable" || got.LogonCommand != nil || len(got.Folders) != 1 || got.Folders[0].HostFolder != folder || strings.Join(got.Folders[0].ReadOnly, ",") != "true" {
			t.Errorf("%s: %+v\n%s", file, got, text)
		}
	}
	for _, file := range []string{`C:\setup.exe`, `C:/setup.exe`, `\\server\files\setup.exe`, `\\?\C:\setup.exe`, "setup.exe"} {
		if text := sandboxFile(file); text != "" {
			t.Errorf("%s: the sandbox would see too much\n%s", file, text)
		}
	}
}
