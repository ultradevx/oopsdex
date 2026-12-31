package guard

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// What macOS says about its protection. The questions are in protection_darwin.go. The decisions are here, so
// that their tests run on every system.

const (
	xprotectMost = 60 * 24 * time.Hour // Apple brings a new list about every two weeks, but sometimes takes longer
	macLookMost  = 30 * 24 * time.Hour // a Mac looks for updates every day
)

var macDate = regexp.MustCompile(`\d{4}-\d{2}-\d{2}`)

// macAntivirus reads "Version: 5358 Installed: 2026-09-02 12:00:00 +0000". changed is when its file changed,
// for a Mac that is too old for this command.
func macAntivirus(out string, changed, now time.Time) answer {
	list := changed
	if t, err := time.Parse(time.DateOnly, macDate.FindString(out)); err == nil {
		list = t
	}
	switch list = past(list, now); {
	case list.IsZero():
		return unknown("Your Mac doesn't say how old its list of malware is.")
	case now.Sub(list) > xprotectMost:
		return old("its list is "+fromDay(list, now), "This is the protection that every Mac has. It doesn't know the newest malware.")
	}
	return on("on, its list is "+fromDay(list, now), "This is the protection that every Mac has.")
}

func macApps(out string) answer {
	switch {
	case strings.Contains(out, "assessments enabled"):
		return on("on, it checks new apps", "")
	case strings.Contains(out, "assessments disabled"):
		return off("off", "Every app from the internet can start without a check.")
	}
	return unknown("Your Mac didn't say it. Look into System Settings, at Privacy & Security.")
}

func macSystem(out string) answer {
	switch {
	case strings.Contains(out, "status: enabled"):
		return on("on", "")
	case strings.Contains(out, "status: disabled"):
		return off("off", "A program can change macOS itself.")
	case strings.Contains(out, "Custom Configuration"):
		return unknown("Somebody turned a part of it off.")
	}
	return unknown("Your Mac didn't say it.")
}

func macDisk(out string) answer {
	switch {
	case strings.Contains(out, "Decryption in progress"):
		return off("your Mac is turning it off", "")
	case strings.Contains(out, "Encryption in progress"):
		return on("on, your Mac is still encrypting the disk", "")
	case strings.Contains(out, "FileVault is On"):
		return on("on", "")
	case strings.Contains(out, "after the next restart"):
		return old("it waits for a restart", "")
	case strings.Contains(out, "FileVault is Off"):
		return off("off", "")
	}
	return unknown("Your Mac didn't say it. Look into System Settings, at Privacy & Security.")
}

var macFirewallState = regexp.MustCompile(`State = (\d)`)

func macFirewall(out string) answer {
	m := macFirewallState.FindStringSubmatch(out)
	switch {
	case m == nil:
		return unknown("Your Mac didn't say it. Look into System Settings, at Network.")
	case m[1] == "0":
		return off("off", "")
	case m[1] == "2":
		return on("on, it lets nothing in", "")
	}
	return on("on", "")
}

// macUpdates reads the settings of Software Update. A Mac only writes down what somebody changed, so a
// missing one says nothing.
func macUpdates(settings map[string]string, now time.Time) answer {
	waiting, _ := strconv.Atoi(settings["LastRecommendedUpdatesAvailable"])
	var looked time.Time
	for _, key := range []string{"LastSuccessfulDate", "LastFullSuccessfulDate", "LastBackgroundSuccessfulDate"} {
		if t, err := time.Parse(time.RFC3339, settings[key]); err == nil && t.After(looked) {
			looked = past(t, now)
		}
	}
	switch {
	case waiting == 1:
		return old("one waits to be installed", "")
	case waiting > 1:
		return old(fmt.Sprintf("%d wait to be installed", waiting), "")
	case settings["AutomaticCheckEnabled"] == "false":
		return off("your Mac doesn't look for them", "Somebody turned that off.")
	case settings["CriticalUpdateInstall"] == "false", settings["ConfigDataInstall"] == "false":
		return off("security updates don't come by themselves", "Somebody turned that off.")
	case looked.IsZero():
		return unknown("Your Mac doesn't say when it last looked for updates. Look into System Settings, at Software Update.")
	case now.Sub(looked) > macLookMost:
		return old("your Mac last looked for them "+daysAgo(looked, now), "")
	}
	return on("your Mac looked for them "+daysAgo(looked, now), "")
}

var macLockDelay = regexp.MustCompile(`screenLock delay is (?:(immediate)|([0-9.]+) seconds?)`)

// macLogin reads who logs in by itself, and what the Mac says about its lock.
func macLogin(settings map[string]string, lock string) answer {
	if settings["autoLoginUser"] != "" {
		return off("your Mac starts without asking who you are", "")
	}
	m := macLockDelay.FindStringSubmatch(lock)
	switch {
	case strings.Contains(lock, "screenLock is off"):
		return off("your Mac doesn't ask for a password after a break", "")
	case m == nil:
		return unknown("Your Mac didn't say whether it asks for a password after a break. Look into System Settings, at Lock Screen.")
	case m[1] != "":
		return on("on, your Mac asks for a password after a break", "")
	}
	seconds, _ := strconv.ParseFloat(m[2], 64)
	if minutes := int(seconds / 60); minutes > 1 {
		return on(fmt.Sprintf("on, your Mac asks for a password after %d minutes", minutes), "")
	}
	return on("on, your Mac asks for a password after a break", "")
}

// readSettings reads the simple values of a settings file of macOS. true and false are words in it.
func readSettings(data []byte) map[string]string {
	out := map[string]string{}
	d := xml.NewDecoder(bytes.NewReader(data))
	depth, key := 0, ""
	for {
		token, err := d.Token()
		if err != nil {
			return out
		}
		switch t := token.(type) {
		case xml.StartElement:
			switch name := t.Name.Local; name {
			case "plist":
			case "dict", "array":
				depth++
			default:
				var text string
				if d.DecodeElement(&text, &t) != nil {
					return out
				}
				switch {
				case depth != 1:
				case name == "key":
					key = text
				case name == "true", name == "false":
					out[key] = name
				default:
					out[key] = text
				}
			}
		case xml.EndElement:
			if t.Name.Local == "dict" || t.Name.Local == "array" {
				depth--
			}
		}
	}
}
