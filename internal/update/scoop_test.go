package update

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"
)

// TestScoopManifest checks the file that Scoop on Windows reads. All its parts must have the
// same version, or Scoop refuses the download.
func TestScoopManifest(t *testing.T) {
	data, err := os.ReadFile("../../bucket/oopsdex.json")
	if err != nil {
		t.Fatal(err)
	}
	type files map[string]struct{ URL, Hash string }
	var manifest struct {
		Version, Bin string
		Architecture files
		Autoupdate   struct{ Architecture files }
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatal(err)
	}
	if manifest.Bin != "oopsdex.exe" {
		t.Errorf("the command is %q", manifest.Bin)
	}
	for chip, file := range map[string]string{"64bit": "oopsdex_windows_amd64.exe", "arm64": "oopsdex_windows_arm64.exe"} {
		// The part after "#/" is the name that Scoop gives the file.
		want := "https://github.com/ultradevx/oopsdex/releases/download/v" + manifest.Version + "/" + file + "#/oopsdex.exe"
		now := manifest.Architecture[chip]
		if now.URL != want {
			t.Errorf("%s:\n got %s\nwant %s", chip, now.URL, want)
		}
		if !regexp.MustCompile(`^[0-9a-f]{64}$`).MatchString(now.Hash) {
			t.Errorf("%s has the hash %q", chip, now.Hash)
		}
		if next := strings.ReplaceAll(manifest.Autoupdate.Architecture[chip].URL, "$version", manifest.Version); next != want {
			t.Errorf("%s: the next version would come from\n     %s\nnot  %s", chip, next, want)
		}
	}
}
