package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/ultradevx/oopsdex/internal/guard"
	"github.com/ultradevx/oopsdex/internal/handbook"
)

func runGuardWith(checks []guard.Check, args ...string) (int, string, string) {
	computer := &Computer{Protection: func(_ context.Context, guides []handbook.Guide) []guard.Check {
		out := append([]guard.Check{}, checks...)
		for i := range out {
			if out[i].Guide == nil {
				out[i].Guide = handbook.FindGuide(guides, "guides/windows/"+out[i].ID)
			}
		}
		return out
	}}
	var out, errOut bytes.Buffer
	app := App{Handbook: os.DirFS("../.."), Computer: computer, Stdin: strings.NewReader(""), Stdout: &out, Stderr: &errOut}
	code := app.Run(append([]string{"guard"}, args...))
	return code, out.String(), errOut.String()
}

func TestGuardProtection(t *testing.T) {
	good := guard.Check{ID: "antivirus", Name: "Microsoft Defender", State: guard.StateOn, Text: "on, its list is from today"}
	old := guard.Check{ID: "updates", Name: "Windows updates", State: guard.StateOld, Text: "the last one is 47 days old"}
	guides, err := handbook.LoadGuides(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	mac := guard.Check{ID: "antivirus", Name: "XProtect", State: guard.StateOn, Text: "on", Guide: handbook.FindGuide(guides, "guides/macos/antivirus")}
	unseen := guard.Check{ID: "login", Name: "Login", State: guard.StateUnknown, Text: "Oopsdex can't see it", Reason: "Windows doesn't tell it."}
	for _, c := range []struct {
		name     string
		checks   []guard.Check
		args     []string
		code     int
		has, not []string
	}{
		{"all on", []guard.Check{good}, []string{"--protection"}, exitOK,
			[]string{"✓ Microsoft Defender  on, its list is from today", "doesn't prove", "sent nothing"}, []string{"Turn your antivirus program on"}},
		{"one is old", []guard.Check{good, old}, []string{"--protection"}, exitProblem,
			[]string{"! Windows updates     the last one is 47 days old", "1 thing needs you", "Install the updates of Windows (Windows 11)", "1. Open Windows Update."}, nil},
		{"one is unknown", []guard.Check{good, unseen}, []string{"--protection"}, exitProblem,
			[]string{"? Login               Oopsdex can't see it", "Windows doesn't tell it.", "oopsdex guard --protection login"}, []string{"Set up a PIN", "Login               off", "needs you"}},
		{"only one", []guard.Check{good, unseen}, []string{"--protection", "antivirus"}, exitOK,
			[]string{"Microsoft Defender", "Turn your antivirus program on"}, []string{"Login"}},
		{"only one that nobody could see", []guard.Check{good, unseen}, []string{"--protection", "login"}, exitProblem,
			[]string{"Set up a PIN"}, []string{"Defender"}},
		{"nothing to look at", nil, []string{"--protection"}, exitProblem, []string{"can't look at the protection of this system"}, []string{"✓", "All of it"}},
		{"macOS can't be asked about a file", []guard.Check{mac}, []string{"--protection", "antivirus"}, exitOK, []string{"XProtect", "ClamAV", "brew install clamav"}, nil},
		{"macOS, everything on", []guard.Check{mac}, []string{"--protection"}, exitOK, []string{"XProtect  on"}, []string{"ClamAV"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			code, out, errOut := runGuardWith(c.checks, c.args...)
			if code != c.code {
				t.Errorf("exit code %d, want %d: %s", code, c.code, errOut)
			}
			for _, want := range c.has {
				if !strings.Contains(out, want) {
					t.Errorf("%q is missing in:\n%s", want, out)
				}
			}
			for _, wrong := range append(c.not, "is safe", "is clean", "**", "```") {
				if strings.Contains(out, wrong) {
					t.Errorf("%q shouldn't be in:\n%s", wrong, out)
				}
			}
		})
	}

	_, out, _ := runGuardWith([]guard.Check{mac, good}, "--protection", "--json")
	var got jsonProtection
	if err := json.Unmarshal([]byte(out), &got); err != nil || got.Checks[0].ScannerGuide == nil || got.Checks[1].ScannerGuide != nil {
		t.Errorf("only macOS needs a second guide: %v\n%s", err, out)
	}
	_, out, _ = runGuardWith([]guard.Check{good, old}, "--protection", "--json")
	got = jsonProtection{}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Checks) != 2 || got.Checks[1].State != "old" || got.Checks[1].Guide == nil || got.Checks[1].Guide.Opens != "ms-settings:windowsupdate" || len(got.Checks[1].Guide.Steps) < 2 || got.About == "" {
		t.Errorf("got %+v", got)
	}

	for _, args := range [][]string{{"--protection", "wifi"}, {"--protection", "--watch"}, {"--protection", "disk"}, {"--protection", "login", "disk"}, {"--protection", "--file", "a.exe"}} {
		if code, _, errOut := runGuardWith([]guard.Check{good}, args...); code != exitFailure || errOut == "" {
			t.Errorf("%v: exit code %d, %q", args, code, errOut)
		}
	}
}

func TestGuardOpened(t *testing.T) {
	for _, c := range []struct {
		args     []string
		has, not string
	}{
		{[]string{"--opened", "stealer"}, "End all sessions", "doesn't know"},
		{[]string{"--opened=ransomware"}, "nomoreransom.org", "doesn't know"},
		{[]string{"--opened", "Trojan:Win32/LummaStealer.CCJB!MTB"}, "End all sessions", "doesn't know"},
		{[]string{"--opened", "Win.Coinminer.Generic-7151250-0"}, "After a miner", "doesn't know"},
		{[]string{"--opened"}, "ransomware  Locks your files", "doesn't know"},
		{[]string{"--opened", "stealr\x1b[2J"}, "Oopsdex doesn't know what stealr?[2J does", "\x1b"},
		{[]string{"--opened", "other"}, "Take this computer offline now", "doesn't know"},
	} {
		code, out, errOut := runGuardWith(nil, c.args...)
		if code != exitOK || !strings.Contains(strings.ToLower(out), strings.ToLower(c.has)) || strings.Contains(out, c.not) {
			t.Errorf("%q: exit code %d, want %q and not %q in:\n%s%s", c.args, code, c.has, c.not, out, errOut)
		}
	}
	for args, kind := range map[string]string{"--opened worm --json": "worm", "--json --opened": "other", "--opened --json": "other"} {
		_, out, _ := runGuardWith(nil, strings.Fields(args)...)
		var got struct {
			Kind  string
			Guide jsonGuide
		}
		if err := json.Unmarshal([]byte(out), &got); err != nil || got.Kind != kind || len(got.Guide.Steps) == 0 {
			t.Errorf("%s: %v, got %+v", args, err, got)
		}
	}
	for _, args := range [][]string{{"--opened", "worm", "miner"}, {"--opened", "worm", "--opened", "miner"}, {"--opened", "worm", "--watch"}} {
		if code, _, _ := runGuardWith(nil, args...); code != exitFailure {
			t.Errorf("%v: exit code %d", args, code)
		}
	}
}
