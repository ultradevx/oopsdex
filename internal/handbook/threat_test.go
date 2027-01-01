package handbook

import (
	"os"
	"slices"
	"strings"
	"testing"
)

func TestFamilyFor(t *testing.T) {
	families, err := LoadFamilies(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct{ threat, want string }{
		// Microsoft Defender
		{"Trojan:Win32/LummaStealer.CCJB!MTB", "Lumma Stealer"},
		{"Trojan:Win32/Lumma.A!MTB", "Lumma Stealer"},
		{"Trojan:Win32/LummaC2.SK!MTB", "Lumma Stealer"},
		{"Ransom:Win32/WannaCrypt.A!rsm", "WannaCry"},
		{"Behavior:Win32/WannaCrypt.B!rsm", "WannaCry"},
		{"Backdoor:MSIL/AsyncRAT.A!MTB", "AsyncRAT"},
		{"Trojan:MSIL/AgentTesla.ABC!MTB", "Agent Tesla"},
		{"Trojan:MSIL/RedLine.MB!MTB", "RedLine Stealer"},
		{"Trojan:MSIL/RedLineStealer.A!MTB", "RedLine Stealer"},
		{"Trojan:Win32/Raccoon.RPX!MTB", "Raccoon Stealer"},
		{"Trojan:Win32/VidarStealer.PC!MTB", "Vidar"},
		{"PWS:Win32/Fareit.AD!MTB", "Pony"},
		{"Trojan:Win32/Azorult.NW!MTB", "Azorult"},
		{"Trojan:Win32/Emotet.DEP!MTB", "Emotet"},
		{"Trojan:Win32/EmotetCrypt.PA!MTB", "Emotet"},
		{"TrojanDownloader:O97M/Emotet.QQ!MTB", "Emotet"},
		{"Trojan:Win32/Qakbot.PVD!MTB", "QakBot"},
		{"Trojan:Win32/Trickbot.DSB!MTB", "TrickBot"},
		{"Trojan:Win64/IcedID.ZX!MTB", "IcedID"},
		{"TrojanDownloader:Win32/Dofoil.AC", "Smoke Loader"},
		{"Trojan:Win64/BazarLoader.PA!MTB", "Bazar"},
		{"Backdoor:MSIL/Bladabindi.AJ", "njRAT"},
		{"Backdoor:Win32/Fynloski.A", "DarkComet"},
		{"Backdoor:Win64/CobaltStrike.NP!dha", "Cobalt Strike"},
		{"Backdoor:MSIL/Nanocore.AB!MTB", "NanoCore"},
		{"Ransom:Win32/Sodinokibi.SA!MTB", "REvil"},
		{"Ransom:Win32/Conti.IPA!MTB", "Conti"},
		{"Ransom:Win64/BlackCat.F!MTB", "BlackCat"},
		{"Ransom:Win64/Akira.CCDR!MTB", "Akira"},
		{"Ransom:Win32/Medusa.A!MTB", "Medusa Ransomware"},
		{"Ransom:Win32/Royal.MA!MTB", "Royal"},
		{"Ransom:Win32/Play.A!ibt", "Playcrypt"},
		{"Worm:Win32/Conficker.B", "Conficker"},
		{"Trojan:WinNT/Regin.A!dha", "Regin"},
		{"Trojan:AndroidOS/Joker.B!MTB", "Bread"},
		{"Trojan:AndroidOS/Anubis.A", "Anubis"},
		{"Trojan:AndroidOS/XLoader.A!MTB", "XLoader for Android"},
		{"Trojan:Win32/XLoader.RPX!MTB", "XLoader"},
		{"Trojan:MacOS/XCSSET.A!MTB", "XCSSET"},
		{"Backdoor:Linux/Winnti.A!dha", "Winnti for Linux"},
		{"Backdoor:Win32/Winnti.G!dha", "Winnti for Windows"},
		{"DoS:Win32/KillDisk.A!dha", "KillDisk"},
		// ClamAV
		{"Win.Malware.Lumma-10012345-0", "Lumma Stealer"},
		{"Win.Packed.LummaStealer-10030311-0", "Lumma Stealer"},
		{"Win.Ransomware.WannaCry-6313787-0", "WannaCry"},
		{"Win.Ransomware.Wannacryptor-9940180-0.UNOFFICIAL", "WannaCry"},
		{"Win.Trojan.NjRAT-9946432-1", "njRAT"},
		{"Win.Worm.Conficker-4", "Conficker"},
		{"Unix.Trojan.Kinsing-9875432-0", "Kinsing"},
		{"Unix.Backdoor.BPFDoor-9951143-0", "BPFDoor"},
		{"Osx.Trojan.Shlayer-6700332-0", "OSX/Shlayer"},
		// Others
		{"HEUR:Trojan-PSW.Win32.Lumma.gen", "Lumma Stealer"},
		{"Trojan-SMS.AndroidOS.Agent.ao", "Trojan-SMS.AndroidOS.Agent.ao"},
		{"YARA.Lumma_Stealer.UNOFFICIAL", "Lumma Stealer"},

		// Names that many kinds of malware have
		{"Trojan:Win32/Wacatac.B!ml", ""},
		{"Trojan:Script/Wacatac.H!ml", ""},
		{"Trojan:Win32/Agent.AG!MTB", ""},
		{"Trojan:Win32/AgentTesla2.A", ""},
		{"Trojan:AndroidOS/Agent.AO!MTB", ""},
		{"TrojanSpy:AndroidOS/SpyAgent.A!MTB", ""},
		{"Win.Trojan.Agent-1388639", ""},
		{"Win.Malware.Generic-9883083-0", ""},
		{"Trojan:MSIL/Snake.A!MTB", ""}, // the Snake Keylogger, and not Uroburos
		{"Ransom:Win32/Snake.A", ""},
		{"Trojan:Win32/Meterpreter.O", ""},
		{"Trojan:Win32/Meta.A!MTB", ""},
		{"Trojan:Win32/Phonzy.A!ml", ""},
		{"Trojan:Win32/AutoitInject.HNS!MTB", ""},
		{"Trojan:AutoIt/Agent.A", ""},
		{"HackTool:Win32/AutoKMS!pz", ""},
		{"PUA:Win32/InstallCore", ""},
		{"Program:Win32/Contebrew.A!ml", ""},
		{"Virus:DOS/EICAR_Test_File", ""},
		{"Win.Test.EICAR_HDB-1", ""},
		{"Eicar-Signature", ""},
		{"Gen:Variant.Zusy.12345", ""},
		// The right name, but another kind of malware or another system
		{"Trojan:Win32/Royal.A", ""},
		{"Trojan:MSIL/Disco.A!MTB", ""},
		{"Trojan:Win32/Anubis.A", ""},
		{"Ransom:MSIL/Chaos.A!MTB", ""},
		{"Ransom:Win32/Proton.A!MTB", ""},
		{"Ransom:Win32/Triton.A", ""},
		{"TrojanSpy:AndroidOS/RedLine.A", ""},
		{"Ransom:Win32/Diskcoder.A", ""},
		{"Ransom:Win32/Lockbit.AA!MTB", "LockBit"}, // and not one of its versions
		{"Trojan:Win32/Winn.A", ""},
		{"", ""},
		{"-", ""},
		{"!", ""},
		{"://", ""},
	} {
		got := ""
		if f := FamilyFor(families, tt.threat); f != nil {
			got = f.Title
		}
		if got != tt.want {
			t.Errorf("%s: got %q, want %q", tt.threat, got, tt.want)
		}
	}
}

func TestFamiliesFor(t *testing.T) {
	families, err := LoadFamilies(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	for threat, want := range map[string]string{
		"Trojan:Win32/LummaStealer.A!MTB":  "Lumma Stealer",
		"Ransom:Win32/Lockbit.AA!MTB":      "LockBit",
		"Win.Ransomware.Lockbit-9945112-0": "LockBit",
		"Ransom:Win32/Black.A":             "Black Basta, LockBit 3.0",
		"Trojan:AndroidOS/Agent.AO!MTB":    "", // so many programs have this name that Agent Smith would be a guess
		"Trojan:Win32/Royal.A":             "",
		"":                                 "",
	} {
		var got []string
		for _, f := range FamiliesFor(families, threat) {
			got = append(got, f.Title)
		}
		if strings.Join(got, ", ") != want {
			t.Errorf("%s: got %q, want %q", threat, got, want)
		}
	}
}

// TestFamilyForNeverAnother tries the names of all families in the shape of Microsoft: each one finds
// its own family or none.
func TestFamilyForNeverAnother(t *testing.T) {
	families, err := LoadFamilies(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	found := 0
	for i := range families {
		f := &families[i]
		system := map[string]string{"Windows": "Win32", "macOS": "MacOS", "Linux": "Linux", "Android": "AndroidOS", "iOS": "iOS"}[f.Systems[0]]
		if system == "" {
			system = "Win32"
		}
		for _, name := range f.names() {
			got := FamilyFor(families, "Trojan:"+system+"/"+strings.ReplaceAll(name, " ", "")+".A!MTB")
			if got == nil {
				continue
			}
			found++
			if got != f && !slices.ContainsFunc(got.names(), func(n string) bool { return shortName(n) == shortName(name) }) {
				t.Errorf("%s of %s gives %s", name, f.Title, got.Title)
			}
		}
	}
	if found < 800 {
		t.Errorf("only %d names find their family", found)
	}
}

// TestNamesAreNoFamily checks that nobody reads "this is Wacatac" about a file: the name says nothing about it.
func TestNamesAreNoFamily(t *testing.T) {
	families, err := LoadFamilies(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	names, err := LoadNames(os.DirFS("../.."))
	if err != nil || len(names) == 0 {
		t.Fatal(err, "or there are no names")
	}
	for _, n := range names {
		for _, threat := range n.Defender {
			if f := FamilyFor(families, threat); f != nil {
				t.Errorf("%s is the family %s", threat, f.Title)
			}
		}
	}
	for _, f := range families {
		for _, threat := range f.Defender {
			if got := FamilyFor(families, threat); got == nil || got.ID != f.ID {
				t.Errorf("%s isn't found as %s", threat, f.Title)
			}
		}
	}
}
