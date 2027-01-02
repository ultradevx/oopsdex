package guard

import (
	"testing"
	"time"
)

func TestWinAntivirus(t *testing.T) {
	defender := func(state int32, fresh bool) winProduct {
		return winProduct{"Microsoft Defender Antivirus", state, fresh}
	}
	other := func(state int32, fresh bool) winProduct { return winProduct{"Avira Security", state, fresh} }
	for _, c := range []struct {
		name     string
		products []winProduct
		health   winHealth
		list     time.Time
		state    State
		text     string
	}{
		{"on, from today", []winProduct{defender(winOn, true)}, winGood, ago(0), StateOn, "Microsoft Defender: on, its list is from today"},
		{"on, no date", []winProduct{defender(winOn, true)}, winGood, time.Time{}, StateOn, "its list is new"},
		{"Windows says new, but it is old", []winProduct{defender(winOn, true)}, winGood, ago(12), StateOld, "12 days old"},
		{"old list", []winProduct{defender(winOn, false)}, winPoor, time.Time{}, StateOld, "its list is old"},
		{"another one is on", []winProduct{defender(winOff, true), other(winOn, true)}, winGood, ago(90), StateOn, "Avira Security: on, its list is new"},
		{"a similar name", []winProduct{{"BitDefender Antivirus", winOn, true}}, winGood, ago(90), StateOn, "BitDefender Antivirus: on, its list is new"},
		{"an older name", []winProduct{{"Windows Defender", winOn, true}}, winGood, ago(0), StateOn, "Microsoft Defender: on"},
		{"an old one is better than none", []winProduct{defender(winOff, true), other(winOn, false)}, winPoor, ago(0), StateOld, "Avira Security"},
		{"all are off", []winProduct{defender(winOff, true)}, winPoor, ago(0), StateOff, "Microsoft Defender: off"},
		{"paused", []winProduct{defender(winSnoozed, true)}, winPoor, ago(0), StateOff, "paused"},
		{"not paid", []winProduct{other(winExpired, true)}, winPoor, ago(0), StateOff, "uninstall it"},
		{"a new state of Windows", []winProduct{other(9, true)}, winGood, ago(0), StateUnknown, "didn't say"},
		{"no list of programs, but bad", nil, winPoor, time.Time{}, StateOff, "no antivirus program is on"},
		{"no list of programs, but good", nil, winGood, time.Time{}, StateOn, "not which program"},
		{"Windows Server", nil, winSilent, ago(0), StateUnknown, "Windows Security"},
		{"the date is in the future", []winProduct{defender(winOn, true)}, winGood, ago(-300), StateOn, "its list is new"},
	} {
		t.Run(c.name, func(t *testing.T) {
			checkAnswer(t, winAntivirus(c.products, c.health, c.list, testNow), c.state, c.text)
		})
	}
}

func TestWinFirewall(t *testing.T) {
	profiles := func(states string) (out []winProfile) {
		for i, s := range states {
			out = append(out, winProfile{[]string{"public networks", "private networks", "networks of a company"}[i], s == '1', s != '?'})
		}
		return out
	}
	for _, c := range []struct {
		name     string
		others   []winProduct
		health   winHealth
		profiles string
		running  bool
		state    State
		text     string
	}{
		{"on", nil, winGood, "111", true, StateOn, "on"},
		{"on, and the registry says nothing", nil, winGood, "???", false, StateOn, "on"},
		{"off", nil, winPoor, "000", true, StateOff, "off"},
		{"off in one", nil, winGood, "011", true, StateOff, "off in public networks"},
		{"off in two", nil, winPoor, "001", true, StateOff, "off in public networks and private networks"},
		{"another firewall", []winProduct{{"Norton 360", winOn, true}}, winGood, "000", true, StateOn, "Norton 360"},
		{"another one that is off", []winProduct{{"Norton 360", winOff, true}}, winPoor, "000", true, StateOff, "off"},
		{"the one of Windows has more switches", []winProduct{{"Windows Firewall", winOn, true}}, winGood, "011", true, StateOff, "public"},
		{"bad, but nobody knows why", nil, winPoor, "111", true, StateUnknown, "Windows Security"},
		{"bad, and the registry says nothing", nil, winPoor, "???", true, StateUnknown, "Windows Security"},
		{"Windows Server", nil, winSilent, "111", true, StateOn, "on"},
		{"Windows Server without the service", nil, winSilent, "111", false, StateUnknown, "Windows Security"},
		{"nothing at all", nil, winSilent, "", false, StateUnknown, "Windows Security"},
	} {
		t.Run(c.name, func(t *testing.T) {
			checkAnswer(t, winFirewall(c.others, c.health, profiles(c.profiles), c.running), c.state, c.text)
		})
	}
}

func TestWinUpdate(t *testing.T) {
	for _, c := range []struct {
		name  string
		u     winUpdates
		state State
		text  string
	}{
		{"new", winUpdates{newest: ago(10)}, StateOn, "the last one is 10 days old"},
		{"old", winUpdates{newest: ago(47)}, StateOld, "the last one is 47 days old"},
		{"waits", winUpdates{newest: ago(47), restart: true}, StateOld, "restart"},
		{"paused", winUpdates{newest: ago(10), paused: ago(-14)}, StateOff, "paused until 14 January"},
		{"was paused", winUpdates{newest: ago(10), paused: ago(3)}, StateOn, "10 days"},
		{"a company does it", winUpdates{newest: ago(10), noAuto: true}, StateOn, "another program"},
		{"nobody does it", winUpdates{newest: ago(100), noAuto: true}, StateOld, "100 days old"},
		{"off, and no date", winUpdates{noAuto: true}, StateOff, "by themselves"},
		{"nothing known", winUpdates{}, StateUnknown, "Windows Update"},
		{"a date in the future", winUpdates{newest: ago(-400)}, StateUnknown, "Windows Update"},
	} {
		t.Run(c.name, func(t *testing.T) { checkAnswer(t, winUpdate(c.u, testNow), c.state, c.text) })
	}
}

func TestWinDiskAndLogin(t *testing.T) {
	for number, state := range map[int32]State{0: StateUnknown, 1: StateOn, 2: StateOff, 3: StateUnknown, 5: StateUnknown, 6: StateOn, 99: StateUnknown} {
		if got := winDisk(number, true); got.state != state {
			t.Errorf("%d: got %+v, want %s", number, got, state)
		}
	}
	checkAnswer(t, winDisk(2, false), StateUnknown, "settings")
	checkAnswer(t, winLogin(true, true), StateOff, "without asking")
	checkAnswer(t, winLogin(false, true), StateOn, "PIN")
	checkAnswer(t, winLogin(false, false), StateUnknown, "Windows key and L")
}

func TestWinPackageAndTime(t *testing.T) {
	for _, c := range []struct {
		name  string
		state uint64
		want  bool
	}{
		{"Package_for_RollupFix~31bf3856ad364e35~amd64~~26100.4946.1.11", 112, true},
		{"Package_for_RollupFix~31bf3856ad364e35~amd64~~26100.4652.1.8", 80, true},
		{"Package_for_RollupFix~31bf3856ad364e35~amd64~~26100.4946.1.11", 64, false},
		{"Package_for_DotNetRollup_481~31bf3856ad364e35~amd64~~10.0.9310.8", 112, false},
		{"", 112, false},
	} {
		if got := winPackage(c.name, c.state); got != c.want {
			t.Errorf("%s with %d: got %v", c.name, c.state, got)
		}
	}
	if got := winTime(31297632, 2117756928).UTC(); !got.Equal(time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)) {
		t.Errorf("got %v", got)
	}
	if got := winTime(27111902, 3577643008).UTC(); !got.Equal(time.Unix(0, 0)) {
		t.Errorf("got %v, want the start of 1970", got)
	}
	if !winTime(0, 0).IsZero() || !winTime(0xffffffff, 0xffffffff).IsZero() {
		t.Error("no time must stay no time")
	}
}
