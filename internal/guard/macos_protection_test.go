package guard

import (
	"testing"
	"time"
)

func TestMacAnswers(t *testing.T) {
	settings := func(pairs ...string) map[string]string {
		m := map[string]string{}
		for i := 0; i < len(pairs); i += 2 {
			m[pairs[i]] = pairs[i+1]
		}
		return m
	}
	const yesterday = "2026-12-30T10:00:00Z"
	for _, c := range []struct {
		name  string
		got   answer
		state State
		text  string
	}{
		{"new list", macAntivirus("Version: 5358 Installed: 2026-12-20 08:12:01 +0000\n", time.Time{}, testNow), StateOn, "11 days old"},
		{"old list", macAntivirus("Version: 5300 Installed: 2026-08-02 08:12:01 +0000\n", ago(1), testNow), StateOld, "151 days old"},
		{"an old Mac without the command", macAntivirus("", ago(3), testNow), StateOn, "3 days old"},
		{"no answer", macAntivirus("", time.Time{}, testNow), StateUnknown, "doesn't say"},

		{"Gatekeeper on", macApps("assessments enabled\n"), StateOn, "on"},
		{"Gatekeeper off", macApps("assessments disabled\n"), StateOff, "off"},
		{"Gatekeeper silent", macApps(""), StateUnknown, "Privacy & Security"},

		{"SIP on", macSystem("System Integrity Protection status: enabled.\n"), StateOn, "on"},
		{"SIP off", macSystem("System Integrity Protection status: disabled.\n"), StateOff, "off"},
		{"SIP partly", macSystem("System Integrity Protection status: unknown (Custom Configuration).\n\nConfiguration:\n\tApple Internal: disabled\n\tKext Signing: enabled\n"), StateUnknown, "a part"},
		{"SIP silent", macSystem(""), StateUnknown, "didn't say"},

		{"FileVault on", macDisk("FileVault is On.\n"), StateOn, "on"},
		{"FileVault off", macDisk("FileVault is Off.\n"), StateOff, "off"},
		{"FileVault starts", macDisk("FileVault is On.\nEncryption in progress: Percent completed = 12\n"), StateOn, "still"},
		{"FileVault ends", macDisk("FileVault is Off.\nDecryption in progress: Percent completed = 12\n"), StateOff, "turning it off"},
		{"FileVault waits", macDisk("FileVault is Off, but will be enabled after the next restart.\n"), StateOld, "restart"},
		{"FileVault silent", macDisk("fdesetup: something else"), StateUnknown, "didn't say"},

		{"firewall on", macFirewall("Firewall is enabled. (State = 1)\n"), StateOn, "on"},
		{"firewall closed", macFirewall("Firewall is blocking all non-essential incoming connections. (State = 2)\n"), StateOn, "nothing in"},
		{"firewall off", macFirewall("Firewall is disabled. (State = 0)\n"), StateOff, "off"},
		{"firewall silent", macFirewall(""), StateUnknown, "Network"},

		{"updates new", macUpdates(settings("LastSuccessfulDate", yesterday, "LastRecommendedUpdatesAvailable", "0"), testNow), StateOn, "yesterday"},
		{"one update waits", macUpdates(settings("LastSuccessfulDate", yesterday, "LastRecommendedUpdatesAvailable", "1"), testNow), StateOld, "one waits"},
		{"updates wait", macUpdates(settings("LastSuccessfulDate", yesterday, "LastRecommendedUpdatesAvailable", "3"), testNow), StateOld, "3 wait"},
		{"updates off", macUpdates(settings("AutomaticCheckEnabled", "false", "LastSuccessfulDate", yesterday), testNow), StateOff, "doesn't look"},
		{"security updates off", macUpdates(settings("ConfigDataInstall", "false", "LastSuccessfulDate", yesterday), testNow), StateOff, "security updates"},
		{"not looked for long", macUpdates(settings("LastSuccessfulDate", "2026-10-30T10:00:00Z"), testNow), StateOld, "62 days ago"},
		{"nothing written down", macUpdates(nil, testNow), StateUnknown, "Software Update"},

		{"login by itself", macLogin(settings("autoLoginUser", "kim"), "screenLock delay is immediate"), StateOff, "without asking"},
		{"lock now", macLogin(nil, "2026-12-31 12:00:00.000 sysadminctl[1:2] screenLock delay is immediate\n"), StateOn, "after a break"},
		{"lock later", macLogin(nil, "2026-12-31 12:00:00.000 sysadminctl[1:2] screenLock delay is 300 seconds\n"), StateOn, "after 5 minutes"},
		{"no lock", macLogin(nil, "2026-12-31 12:00:00.000 sysadminctl[1:2] screenLock is off\n"), StateOff, "doesn't ask"},
		{"lock silent", macLogin(nil, ""), StateUnknown, "Lock Screen"},
	} {
		t.Run(c.name, func(t *testing.T) { checkAnswer(t, c.got, c.state, c.text) })
	}
}

func TestReadSettings(t *testing.T) {
	got := readSettings([]byte(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
	<key>AutomaticCheckEnabled</key><false/>
	<key>LastRecommendedUpdatesAvailable</key><integer>2</integer>
	<key>LastSuccessfulDate</key><date>2026-12-30T10:00:00Z</date>
	<key>RecommendedUpdates</key><array><dict><key>ConfigDataInstall</key><false/></dict></array>
	<key>CriticalUpdateInstall</key><true/>
</dict></plist>`))
	want := map[string]string{"AutomaticCheckEnabled": "false", "LastRecommendedUpdatesAvailable": "2", "LastSuccessfulDate": "2026-12-30T10:00:00Z", "CriticalUpdateInstall": "true"}
	for key, value := range want {
		if got[key] != value {
			t.Errorf("%s: got %q, want %q", key, got[key], value)
		}
	}
	if len(got) != len(want) {
		t.Errorf("got %v: what is inside of a list isn't a setting", got)
	}
	if len(readSettings([]byte("/Library/x.plist: file does not exist"))) != 0 {
		t.Error("an error message isn't a setting")
	}
}
