package guard

import (
	"slices"
	"strings"
	"time"
)

// What Windows says about its protection. The questions are in protection_windows.go. The decisions are here,
// so that their tests run on every system.

// winHealth is what the Security Center of Windows says about one kind of protection.
type winHealth int

const (
	winSilent winHealth = iota // it isn't there, like in Windows Server, or doesn't answer
	winGood
	winPoor
)

// winProduct is an antivirus program or a firewall that is registered in the Security Center.
type winProduct struct {
	name  string
	state int32 // one of the numbers below
	fresh bool  // its list is new
}

const (
	winOn = iota
	winOff
	winSnoozed // turned off for some time
	winExpired // nobody pays for it any more
)

const (
	listMost   = 7 * 24 * time.Hour  // every antivirus program gets new lists at least each day
	updateMost = 45 * 24 * time.Hour // Windows gets its updates every month, on the second Tuesday
)

const seeWindowsSecurity = "Open Windows Security to see it."

// winAntivirus judges the best program. Often, Microsoft Defender is off because another one is on.
func winAntivirus(products []winProduct, health winHealth, defenderList, now time.Time) answer {
	defenderList = past(defenderList, now)
	if len(products) == 0 {
		switch health {
		case winGood:
			return on("on", "Windows says so, but not which program it is.")
		case winPoor:
			return off("off", "Windows says that no antivirus program is on.")
		}
		return unknown("Windows doesn't say which antivirus program is on. " + seeWindowsSecurity)
	}
	rank := func(p winProduct) int {
		switch {
		case p.state == winOn && p.fresh:
			return 0
		case p.state == winOn:
			return 1
		}
		return 2
	}
	best := slices.MinFunc(products, func(a, b winProduct) int { return rank(a) - rank(b) })
	name, isDefender := best.name, strings.Contains(best.name, "Windows Defender") || strings.Contains(best.name, defenderName) // BitDefender is another one
	if isDefender {
		name = defenderName
	}
	switch best.state {
	case winOn:
		switch {
		case isDefender && !defenderList.IsZero() && now.Sub(defenderList) > listMost:
			return old("on, but its list is "+fromDay(defenderList, now), "It doesn't know the newest malware.").of(name)
		case !best.fresh:
			return old("on, but its list is old", "It doesn't know the newest malware.").of(name)
		case isDefender && !defenderList.IsZero():
			return on("on, its list is "+fromDay(defenderList, now), "").of(name)
		}
		return on("on, its list is new", "").of(name)
	case winOff:
		return off("off", "").of(name)
	case winSnoozed:
		return off("paused", "Somebody or a program turned it off for some time.").of(name)
	case winExpired:
		return off("its time is over", "It isn't paid any more, so it may do nothing. Pay for it, or uninstall it. Then Microsoft Defender takes over.").of(name)
	}
	return unknown("It didn't say whether it is on. " + seeWindowsSecurity).of(name)
}

// winProfile is one kind of network, which has its own switch for the firewall.
type winProfile struct {
	networks  string // like "public networks"
	on, known bool
}

func winFirewall(others []winProduct, health winHealth, profiles []winProfile, running bool) answer {
	for _, p := range others {
		if p.state == winOn && !strings.Contains(p.name, "Windows") { // that one has a switch for each kind of network
			return on("on", "").of(p.name)
		}
	}
	var offIn []string
	allKnown := len(profiles) > 0
	for _, p := range profiles {
		allKnown = allKnown && p.known
		if p.known && !p.on {
			offIn = append(offIn, p.networks)
		}
	}
	switch {
	case len(offIn) == len(profiles) && len(profiles) > 0:
		return off("off", "")
	case len(offIn) > 0:
		return off("off in "+strings.Join(offIn, " and "), "It has a switch for each kind of network.")
	case health == winGood, health == winSilent && allKnown && running:
		return on("on", "")
	}
	return unknown("Windows doesn't say clearly whether it is on. " + seeWindowsSecurity)
}

type winUpdates struct {
	newest  time.Time // when the last big update was installed
	paused  time.Time // until when somebody paused them
	noAuto  bool      // a setting turns the automatic updates off
	restart bool      // an update waits for a restart
}

func winUpdate(u winUpdates, now time.Time) answer {
	newest := past(u.newest, now)
	last := ""
	if !newest.IsZero() {
		last = "The last one is " + fromDay(newest, now) + "."
	}
	switch {
	case u.restart:
		return old("one waits for a restart", strings.TrimSpace("Some updates only work after a restart. "+last))
	case u.paused.After(now):
		return off("paused until "+u.paused.Local().Format("2 January"), last)
	case newest.IsZero() && u.noAuto:
		return off("they don't come by themselves", "A setting of this computer turns that off.")
	case newest.IsZero():
		return unknown("Windows doesn't say when it was updated. Open Windows Update to see it.")
	case now.Sub(newest) > updateMost:
		return old("the last one is "+fromDay(newest, now), "Windows gets new ones every month.")
	case u.noAuto:
		return on("the last one is "+fromDay(newest, now), "A setting turns the automatic updates off. So somebody, or another program, must install them.")
	}
	return on("the last one is "+fromDay(newest, now), "")
}

// winDisk judges the number that the Explorer uses to show a lock on a drive.
func winDisk(protection int32, known bool) answer {
	switch {
	case !known:
		return unknown("Windows doesn't say it. Look into the settings, at Device encryption.")
	case protection == 1, protection == 6:
		return on("on", "")
	case protection == 2:
		return off("off", "")
	}
	return unknown("Windows is just changing it, or somebody paused it. Look into the settings, at Device encryption.")
}

func winLogin(automatic, pin bool) answer {
	switch {
	case automatic:
		return off("Windows starts without asking who you are", "The password for that is in this computer, where other programs can read it.")
	case pin:
		return on("on, with a PIN", "")
	}
	return unknown("Windows doesn't tell other programs whether your account has a password. Try it: press the Windows key and L.")
}

// winPackage says whether a package of Windows is one of the big monthly updates that is installed, or was
// until a newer one came.
func winPackage(name string, state uint64) bool {
	const installed, replaced = 112, 80
	return strings.HasPrefix(name, "Package_for_RollupFix~") && (state == installed || state == replaced)
}

// winTime reads the time format of Windows. 0 is no time.
func winTime(high, low uint64) time.Time {
	ticks := high<<32 | low&0xffffffff
	if ticks == 0 || high > 0x7fffffff {
		return time.Time{}
	}
	const toUnix = 116444736000000000 // from 1601 to 1970, in steps of 100 nanoseconds
	since := int64(ticks) - toUnix
	return time.Unix(since/1e7, since%1e7*100)
}
