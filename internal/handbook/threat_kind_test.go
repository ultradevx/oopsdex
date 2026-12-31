package handbook

import (
	"os"
	"testing"
)

func TestThreatKind(t *testing.T) {
	families, err := LoadFamilies(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{
		"Trojan:Win32/LummaStealer.CCJB!MTB":    "stealer", // from the family
		"Ransom:Win32/Zzunknown.A":              "ransomware",
		"PWS:Win32/Zzunknown.gen!E":             "stealer",
		"TrojanSpy:MSIL/Zzunknown.A":            "stealer",
		"Backdoor:Linux/Zzunknown.B":            "remote",
		"TrojanDownloader:O97M/Zzunknown":       "loader",
		"Worm:Win32/Zzunknown.A!inf":            "worm",
		"Trojan:Win32/CoinMiner.BW!bit":         "miner",
		"Win.Coinminer.Generic-7151250-0":       "miner",
		"Win.Ransomware.Zzunknown-10012345-0":   "ransomware",
		"Win.Downloader.Zzunknown-6803892-0":    "loader",
		"Andr.Trojan.Zzunknown-1":               "phone",
		"Trojan-Banker.Win32.Zzunknown.a":       "bank",
		"Trojan:Win32/Wacatac.B!ml":             "",
		"Virus:DOS/EICAR_Test_File":             "",
		"Win.Test.EICAR_HDB-1":                  "",
		"Trojan:Win32/Zzunknown.Ransom!rootkit": "", // these are only variants
		"":                                      "",
	} {
		if got := ThreatKind(families, name); got != want {
			t.Errorf("%s: got %q, want %q", name, got, want)
		}
	}
}

func TestNamedKind(t *testing.T) {
	families := []Family{
		{ID: "malware/ransomware/hive", Title: "Hive"}, {ID: "malware/ransomware/hive-v2", Title: "Hive ransomware", Names: []string{"Old Hive"}},
		{ID: "malware/phone/snake", Title: "Snake"}, {ID: "malware/remote/snake", Title: "Snake"},
	}
	for name, want := range map[string]string{"hive": "ransomware", " Old hive ": "ransomware", "Snake": "", "Hives": "", "": "", "سلام": ""} {
		if got := NamedKind(families, name); got != want {
			t.Errorf("%q: got %q, want %q", name, got, want)
		}
	}
}

func TestMostUrgent(t *testing.T) {
	for _, k := range FamilyKinds {
		if MostUrgent("", k.ID) != k.ID {
			t.Errorf("%s has no place in the order", k.ID)
		}
	}
	if got := MostUrgent("miner", "stealer", "ransomware"); got != "ransomware" {
		t.Errorf("got %q", got)
	}
	if got := MostUrgent("", "new-kind"); got != "" {
		t.Errorf("got %q", got)
	}
}
