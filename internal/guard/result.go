package guard

import (
	"slices"
	"strings"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

// Result says in one word what somebody should think about a file, or about a whole scan.
type Result string

const (
	Malware       Result = "malware"         // the antivirus program knows it as malware
	Unwanted      Result = "unwanted"        // it warns about it, but calls it only advertising or a program that nobody wants
	TestFile      Result = "test file"       // it warns about it, but it is the harmless text to test antivirus programs
	Look          Result = "look"            // there are warnings
	NotScanned    Result = "not scanned"     // no antivirus program looked at it, or maybe not at all of it
	NothingFound  Result = "nothing found"   // this proves nothing
	NothingToScan Result = "nothing to scan" // only for a scan: there was no file for the antivirus program
)

// Warned says whether the antivirus program warns about it.
func (r Result) Warned() bool { return r == Malware || r == Unwanted || r == TestFile }

// mostTest is how large the harmless test file can be. In a larger file with the same name, there can be more.
const mostTest = 1000

// unwantedKinds are the first words of names for programs that aren't malware. Microsoft Defender writes
// "PUABundler:Win32/Name", ClamAV "PUA.Win.Name" and "Win.Adware.Name".
// https://learn.microsoft.com/en-us/defender-xdr/malware-naming
var unwantedKinds = []string{"adware", "softwarebundler", "browsermodifier"}

// warnedAs says what the names of an antivirus program for a file mean.
func warnedAs(threats []string, size int64) Result {
	all := func(is func(string) bool) bool {
		return len(threats) > 0 && !slices.ContainsFunc(threats, func(t string) bool { return !is(strings.ToLower(t)) })
	}
	switch {
	case size <= mostTest && all(func(t string) bool { return strings.Contains(t, "eicar") }):
		return TestFile
	case all(unwanted):
		return Unwanted
	}
	return Malware
}

func unwanted(threat string) bool {
	if handbook.ThreatKind(nil, threat) != "" { // like "PUA:Win32/CoinMiner": it says itself that it is worse
		return false
	}
	parts := strings.FieldsFunc(threat, func(r rune) bool { return r == ':' || r == '.' || r == '/' })
	return slices.ContainsFunc(parts[:min(2, len(parts))], func(part string) bool {
		return strings.HasPrefix(part, "pua") || slices.Contains(unwantedKinds, part)
	})
}

// isTool says whether a name is for a program that attackers use, but that some people have on purpose.
func isTool(threats []Threat) bool {
	return slices.ContainsFunc(threats, func(t Threat) bool {
		name := strings.ToLower(t.Name)
		return strings.HasPrefix(name, "hacktool") || strings.Contains(name, ".hacktool.") || strings.Contains(name, ".tool.")
	})
}

func (s Scan) names() (out []string) {
	for _, t := range s.Threats {
		out = append(out, t.Name)
	}
	return out
}

// kind is what this malware does, like "stealer". "" if nobody knows.
func (s Scan) kind(families []handbook.Family) string {
	var kinds []string
	for _, t := range s.Threats {
		if t.Family != nil {
			kinds = append(kinds, t.Family.Kind())
		} else {
			kinds = append(kinds, handbook.ThreatKind(families, t.Name))
		}
	}
	return handbook.MostUrgent(kinds...)
}
