package guard

import (
	"os"
	"runtime"
	"strings"
	"testing"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

func TestWarnedAs(t *testing.T) {
	for _, tt := range []struct {
		names []string
		size  int64
		want  Result
	}{
		{[]string{"Trojan:Win32/Wacatac.B!ml"}, 9, Malware}, {nil, 9, Malware}, {[]string{"PUA:Win32/uTorrent"}, 9, Unwanted}, {[]string{"PUABundler:Win32/Zzunknown"}, 9, Unwanted},
		{[]string{"Adware:Win32/Zzunknown"}, 9, Unwanted}, {[]string{"Win.Adware.Zzunknown-1"}, 9, Unwanted}, {[]string{"PUA.Win.Packer.Zzunknown-1"}, 9, Unwanted},
		{[]string{"PUA:Win32/CoinMiner"}, 9, Malware}, {[]string{"PUA:Win32/uTorrent", "Trojan:Win32/Wacatac.B!ml"}, 9, Malware}, {[]string{"HackTool:Win32/Keygen"}, 9, Malware},
		{[]string{"Virus:DOS/EICAR_Test_File"}, 68, TestFile}, {[]string{"Eicar-Test-Signature"}, 68, TestFile}, {[]string{"Virus:DOS/EICAR_Test_File"}, 50_000, Malware},
		{[]string{"Virus:DOS/EICAR_Test_File", "Trojan:Win32/Wacatac.B!ml"}, 68, Malware}, {[]string{"Trojan:Win32/Puaran.A"}, 9, Malware},
	} {
		if got := warnedAs(tt.names, tt.size); got != tt.want {
			t.Errorf("%q, %d bytes: %s, want %s", tt.names, tt.size, got, tt.want)
		}
	}
}

// What Oopsdex says first about malware that runs is the same as in the guide: a second person who says something
// else would cost time.
func TestFirstSteps(t *testing.T) {
	guides, err := handbook.LoadGuides(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	words := map[string]string{"wiper": "turn this computer off now", "package": "turn this computer off", "factory": "think of the people first", "server": "take the server out of the network", "bank": "call your bank now"}
	for _, k := range append(handbook.FamilyKinds, struct{ ID, Title string }{}) {
		if k.ID == "phone" {
			continue // no antivirus program of a computer finds it running
		}
		word := words[k.ID]
		if word == "" {
			word = "offline"
		}
		guide := handbook.OpenedGuide(guides, k.ID)
		ran := Program{Name: "a.exe", File: homeFile("a.exe"), SHA256: "x", Scan: Scan{By: "Test", Looked: true, Found: true, Threats: []Threat{{Name: "x", Family: &handbook.Family{ID: "malware/" + k.ID + "/x"}}}}}
		kept := about(ran, ownInfo(t))
		kept.Running = true
		var firstTwo string
		for _, s := range guide.Steps[:2] {
			firstTwo += strings.ToLower(s.Title + ". " + s.Text + " ")
		}
		for what, steps := range map[string]string{"a scan": ran.DoRan(nil), "the quarantine": kept.Do(), "a finding": Found{Parts: []PartID{PartRunning}, Program: &ran}.Do(nil)} {
			first, rest, _ := strings.Cut(strings.ToLower(steps), "\n")
			if !strings.Contains(first, word) || !strings.Contains(firstTwo, word) && word != "take the server out of the network" {
				t.Errorf("%s, %s: %q isn't in the first step:\n%s\nthe guide: %s", k.ID, what, word, steps, firstTwo)
			}
			for _, bad := range []string{"start the computer again", "did you open it"} {
				if strings.Contains(first+rest, bad) {
					t.Errorf("%s, %s: this is wrong for something that runs:\n%s", k.ID, what, steps)
				}
			}
			if only := word != "offline" && k.ID != "bank"; only != !strings.Contains(steps, "3. ") {
				t.Errorf("%s, %s: first comes the guide:\n%s", k.ID, what, steps)
			}
		}
	}
}

// homeFile gives a usual path on this system.
func homeFile(name string) string {
	if runtime.GOOS == "windows" {
		return `C:\Users\sara\` + name
	}
	return "/home/sara/" + name
}

// What Oopsdex says about a file that it doesn't move has to be the real reason.
func TestDoAway(t *testing.T) {
	usual := Program{File: homeFile("a.exe"), SHA256: "x"}
	unread, odd := usual, usual
	unread.SHA256, odd.File = "", "a.exe"
	system := Program{File: map[bool]string{true: `C:\Windows\a.exe`, false: "/usr/bin/a"}[runtime.GOOS == "windows"], SHA256: "x"}
	for want, p := range map[string]Program{"Move it into the quarantine": usual, "can't read this file": unread, "can't see for sure where this file is": odd, "Don't delete it yourself": system} {
		if got := p.doAway(runtime.GOOS); !strings.Contains(got.Text, want) {
			t.Errorf("%s: %q isn't in %q", p.File, want, got.Text)
		}
	}
}

func ownInfo(t *testing.T) os.FileInfo {
	t.Helper()
	info, err := os.Stat("steps_test.go")
	if err != nil {
		t.Fatal(err)
	}
	return info
}

func TestDoubt(t *testing.T) {
	malware := Program{File: homeFile("a"), SHA256: "x", Scan: Scan{By: "Test", Looked: true, Found: true}}
	kept := about(malware, ownInfo(t))
	kept.Running = true
	for _, steps := range []string{malware.Do(), malware.DoRan(nil), kept.Do()} {
		if !strings.Contains(steps, "don't believe a website") || strings.Contains(steps, "ask the maker") {
			t.Errorf("a criminal is the maker:\n%s", steps)
		}
	}
}

func TestDoScanAll(t *testing.T) {
	for want, got := range map[string]string{"Full scan": doScanAll("windows", true), "ClamAV": doScanAll("linux", true), "how to get one": doScanAll("darwin", false)} {
		if !strings.Contains(got, want) {
			t.Errorf("%q isn't in %q", want, got)
		}
	}
}

func TestKeptDo(t *testing.T) {
	for what, tt := range map[string]struct {
		k    Kept
		want []string
	}{
		"a program that runs": {Kept{Result: Look, Running: true}, []string{"1. It still runs. Save your work", "2. If you need the file"}},
		"nobody knows":        {Kept{Result: Look, RunningUnknown: true}, []string{"couldn't find out whether it still runs"}},
		"something starts it": {Kept{Result: Malware, StartedBy: []Start{{From: "/etc/crontab"}}}, []string{"still tries to start it: /etc/crontab", "Remove it too."}},
		"it has another name": {Kept{Result: Malware, OtherNames: 1}, []string{"has 1 more name on this disk"}},
		"an unwanted program": {Kept{Result: Unwanted}, []string{"Such programs mostly come along with others"}},
		"a test file":         {Kept{Result: TestFile}, []string{"1. You don't have to do more"}},
	} {
		for _, want := range tt.want {
			if !strings.Contains(tt.k.Do(), want) {
				t.Errorf("%s: %q isn't in\n%s", what, want, tt.k.Do())
			}
		}
	}
}
