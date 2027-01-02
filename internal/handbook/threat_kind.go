package handbook

import (
	"slices"
	"strings"
)

// kindWords are the words in the names of antivirus programs that say what malware does. Words like Trojan,
// Virus or Agent say nothing about that. https://learn.microsoft.com/en-us/defender-xdr/malware-naming
var kindWords = map[string]string{
	"ransom": "ransomware", "ransomware": "ransomware", "trojanransom": "ransomware",
	"pws": "stealer", "trojanspy": "stealer", "trojanpsw": "stealer", "infostealer": "stealer", "stealer": "stealer", "keylogger": "stealer", "spyware": "stealer",
	"backdoor": "remote", "rat": "remote", "trojanproxy": "remote",
	"trojandownloader": "loader", "trojandropper": "loader", "downloader": "loader", "dropper": "loader", "loader": "loader",
	"trojanbanker": "bank", "banker": "bank",
	"worm": "worm", "networm": "worm", "emailworm": "worm",
	"coinminer": "miner", "miner": "miner", "bitcoinminer": "miner", "cryptominer": "miner",
	"rootkit": "hidden", "bootkit": "hidden",
	"wiper": "wiper", "killdisk": "wiper", "killmbr": "wiper",
}

// ThreatKind gives one of FamilyKinds for a name like "Ransom:Win32/Teerac.A" or "Win.Coinminer.Generic-7",
// also if nobody knows the family. "" if the name doesn't say what the malware does.
func ThreatKind(families []Family, name string) string {
	if f := FamilyFor(families, name); f != nil {
		return f.Kind()
	}
	t := readThreat(strings.TrimSpace(name))
	for _, system := range t.systems {
		if system == "Android" || system == "iOS" {
			return "phone"
		}
	}
	for _, part := range append(t.about, t.words...) {
		if kind := kindWords[letters(part)]; kind != "" {
			return kind
		}
	}
	return ""
}

// NamedKind is for a name that somebody types, like "Akira". FamilyFor is careful with such short names, because an
// antivirus program uses them for other malware too. Here, the name is all there is. "" if several kinds have it.
func NamedKind(families []Family, name string) (kind string) {
	key := letters(name)
	for i := range families {
		f := &families[i]
		if key == "" || !slices.ContainsFunc(f.names(), func(n string) bool { return wholeName(n) == key || shortName(n) == key }) {
			continue
		}
		if kind != "" && kind != f.Kind() {
			return ""
		}
		kind = f.Kind()
	}
	return kind
}

// urgent is the order of the kinds if there are several: first the ones where every minute counts.
var urgent = []string{"factory", "wiper", "ransomware", "package", "remote", "stealer", "bank", "worm", "server", "hidden", "loader", "phone", "miner"}

// MostUrgent gives the kind whose steps come first, or "" if there is none.
func MostUrgent(kinds ...string) string {
	for _, u := range urgent {
		for _, k := range kinds {
			if k == u {
				return u
			}
		}
	}
	return ""
}
