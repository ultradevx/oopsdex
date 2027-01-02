package handbook

import (
	"regexp"
	"slices"
	"strings"
)

// FamilyFor finds the family that an antivirus program means with a name like
// "Trojan:Win32/LummaStealer.CCJB!MTB" or "Win.Malware.Lumma-10012345-0". It gives nil if it isn't
// sure, because no family is better than a wrong one.
//
// bot/malware.js does the same for our online server. If you change one, change both: bot/bot.test.js compares them.
func FamilyFor(families []Family, threat string) *Family {
	threat = strings.TrimSpace(threat)
	for i := range families {
		for _, name := range families[i].names() {
			if strings.ContainsAny(name, "./") && strings.EqualFold(name, threat) { // like "Trojan-SMS.AndroidOS.Agent.ao"
				return &families[i]
			}
		}
	}
	t := readThreat(threat)
	var found *Family
	for _, word := range t.words {
		f := t.family(families, word)
		if f != nil && found != nil && f != found {
			return nil
		}
		if f != nil {
			found = f
		}
	}
	return found
}

// FamiliesFor is for somebody who can look at each of them. If FamilyFor isn't sure, it gives every
// family that has a word of the name in its own names, like Black Basta and LockBit Black.
func FamiliesFor(families []Family, threat string) []*Family {
	if f := FamilyFor(families, threat); f != nil {
		return []*Family{f}
	}
	t := readThreat(strings.TrimSpace(threat))
	var found []*Family
	for i := range families {
		f := &families[i]
		if slices.ContainsFunc(t.words, func(word string) bool { return t.hasWord(f, word) }) {
			found = append(found, f)
		}
	}
	return found
}

// NameFor finds a name like Wacatac, which antivirus programs give to many different things. They aren't a family, so FamilyFor
// doesn't know them. names are from LoadNames.
func NameFor(names []Family, threat string) *Family {
	threat = strings.TrimSpace(threat)
	for i := range names {
		if slices.ContainsFunc(names[i].Defender, func(name string) bool { return strings.EqualFold(name, threat) }) {
			return &names[i]
		}
	}
	for _, word := range readThreat(threat).words {
		for i := range names {
			if key := letters(word); key != "" && slices.ContainsFunc(names[i].names(), func(name string) bool { return wholeName(name) == key }) {
				return &names[i]
			}
		}
	}
	return nil
}

func (t threat) hasWord(f *Family, word string) bool {
	word = strings.ToLower(word)
	if isGeneral(letters(word)) || kindAtStart.MatchString(word+".") || kindInName.MatchString(" "+word) || !t.fits(f, letters(word)) {
		return false
	}
	return slices.ContainsFunc(f.names(), func(name string) bool {
		return slices.Contains(notInWord.Split(strings.ToLower(name), -1), word)
	})
}

func (f *Family) names() []string { return append([]string{f.Title}, f.Names...) }

// threat is what the name of an antivirus program says.
type threat struct {
	systems []string // where it runs, in the words of Family.Systems. nil = it doesn't say
	ransom  bool
	about   []string // the words that say where it runs and what kind it is
	words   []string // what can be the name of the family
}

// microsoftThreat is the shape of names like "Trojan:Win32/LummaStealer.CCJB!MTB". Only the part after /
// is the family. What comes after it are variants, which can be any word.
var microsoftThreat = regexp.MustCompile(`^([A-Za-z]+):([A-Za-z0-9]+)/([^.!:/\s]+)`)

// threatEnd is the number of a signature and where it comes from, like in "Win.Malware.Lumma-10012345-0".
var threatEnd = regexp.MustCompile(`(?i)(-\d+)*(\.unofficial)?$`)

// threatSystems are the short names of systems in the names of threats.
var threatSystems = map[string][]string{
	"win": windowsFamily, "win32": windowsFamily, "win64": windowsFamily, "winnt": windowsFamily, "w32": windowsFamily, "w64": windowsFamily, "msil": windowsFamily,
	"linux": linuxFamily, "unix": linuxFamily, "elf": linuxFamily,
	"macos": {"macOS"}, "osx": {"macOS"}, "mac": {"macOS"},
	"andr": {"Android"}, "android": {"Android"}, "androidos": {"Android"},
	"ios": {"iOS"}, "iphoneos": {"iOS"},
}

var (
	windowsFamily = []string{"Windows", "Servers", "Machines"}
	linuxFamily   = []string{"Linux", "Servers", "Devices"}
)

func readThreat(text string) threat {
	var t threat
	var about []string
	if m := microsoftThreat.FindStringSubmatch(text); m != nil {
		about, t.words = m[1:3], m[3:]
	} else {
		about = strings.FieldsFunc(threatEnd.ReplaceAllString(text, ""), func(r rune) bool { return strings.ContainsRune(".:/!@ ", r) })
		t.words = about
	}
	for _, part := range about {
		part = strings.ToLower(part)
		if systems, ok := threatSystems[part]; ok && t.systems == nil {
			t.systems = systems
		}
		t.about = append(t.about, part)
		if part == "ransom" || part == "ransomware" || part == "trojan-ransom" {
			t.ransom = true
		}
	}
	return t
}

// family finds the one family with this name. First the whole name counts, then without the words
// that only say what kind of malware it is.
func (t threat) family(families []Family, word string) *Family {
	for _, key := range []string{letters(word), letters(kindAtEnd.ReplaceAllString(word, ""))} {
		for _, form := range []func(string) string{wholeName, shortName} {
			var found []*Family
			for i := range families {
				f := &families[i]
				if slices.ContainsFunc(f.names(), func(name string) bool { return key != "" && form(name) == key }) && t.fits(f, key) {
					found = append(found, f)
				}
			}
			if len(found) == 1 {
				return found[0]
			}
			if len(found) > 1 {
				return nil
			}
		}
	}
	return nil
}

// fits says whether a family with the right name can be the one that the threat means. Different
// malware often has the same name.
func (t threat) fits(f *Family, key string) bool {
	if t.systems != nil && !slices.ContainsFunc(f.Systems, func(s string) bool { return slices.Contains(t.systems, s) }) {
		return false
	}
	kind := f.Kind()
	if t.ransom && !slices.Contains([]string{"ransomware", "wiper", "worm", "phone"}, kind) {
		return false
	}
	if !isGeneral(key) {
		return true
	}
	onPhone := slices.Contains(t.systems, "Android") || slices.Contains(t.systems, "iOS")
	return t.ransom && kind == "ransomware" || onPhone && kind == "phone" && key != "spyagent"
}

var (
	kindAtStart = regexp.MustCompile(`(?i)^((trojan|trojan-sms|backdoor|osx|macos|win32|w32|msil|android|androidos|linux|apt|bkdr|pe|tspy)[./_]|the )+`)
	systemAtEnd = regexp.MustCompile(`(?i) for \w+$`)
	kindInName  = regexp.MustCompile(`(?i)[ _-](stealer|rat|ransomware|backdoor|botnet)$`)
	kindAtEnd   = regexp.MustCompile(`(?i)[ _-]?(stealer|rat|ransomware|ransom|crypt)$`) // here nothing has to be between the words, like in LummaStealer
	notLetters  = regexp.MustCompile(`[^a-z0-9]`)
	notInWord   = regexp.MustCompile(`[^\pL\pN]+`)
	digits      = regexp.MustCompile(`[0-9]`)
)

func letters(name string) string { return notLetters.ReplaceAllString(strings.ToLower(name), "") }

// wholeName is a name without spaces and signs. A name with a variant, like "Diskcoder.C", would find
// every variant, so it gives "".
func wholeName(name string) string {
	if strings.ContainsAny(name, "./") {
		return ""
	}
	return letters(name)
}

// shortName is also without the words that only say what kind it is, like "lumma" for Lumma Stealer.
func shortName(name string) string {
	return wholeName(kindInName.ReplaceAllString(systemAtEnd.ReplaceAllString(kindAtStart.ReplaceAllString(name, ""), ""), ""))
}

// isGeneral says whether a name is so short or so common that other malware can have it too. It
// then only counts if the kind of malware is right as well.
func isGeneral(key string) bool {
	return len(digits.ReplaceAllString(key, "")) <= 3 || slices.Contains(generalNames, key)
}

var generalNames = strings.Fields(`
	action agenda agent akira anchor andromeda anubis apostle appleseed arcane atomic aurora auto autoit
	avenger backspace banshee biscuit blaster bookworm boombox bread briar cactus calendar cannon canopy
	carbon cardinal caterpillar cerberus chameleon chaos charger chernobyl chopstick circles crashpad
	crimson crutch cuba cuckoo darkmatter darkside deadeye deadwood dendroid denis dharma disco dnssystem
	driftwood dropshot dustpan elise elmer embargo emissary epic exodus explosive ferocious flame flamer
	flipside flytrap fog gazer generic gentlemen get2 godfather goldeneye graphite griffon gtalk haymaker
	hdoor helminth hildegard hive hook hornbill httpclient httpdump infiniti insomnia interlock james
	jigsaw joker judy justforfun kaba kevin linfo lookback lowball lucifer lurid lynx machete mandrake
	mango manic mars maverick maze medusa meta meteor miasma milan mori mosquito mystic nebulae necro netc
	netui nightclub ninja octo octo2 octopus odyssey oopsie osinfo oxide pacemaker page pallas pandora
	pegasus peppy phobos photo pipedream play plead poseidon powerless predator prestige proton pteranodon
	raindrop ramsay reaper reaver remotecmd remus reptile revenge ricinus riptide rover royal samurai
	sardonic scorpion shark simbad skid slammer snake sofacy solar soldier soundbite spaceship spark
	speakup spica spyagent stop sunspot supernova tangelo teardrop terracotta textmate trailblazer trik
	trinity triton troll uppercut vermin viper vultur warlock warzone windshield winmm wiper woody xfiles
	zlib`)

// ThreatWords gives the lists that bot/malware.js needs too: the general names, and the systems behind their short names.
func ThreatWords() (general []string, systems map[string][]string) {
	return generalNames, threatSystems
}
