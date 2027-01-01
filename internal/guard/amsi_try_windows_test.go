package guard

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTryAmsi(t *testing.T) {
	file := filepath.Join(t.TempDir(), "hello.txt")
	for _, one := range [][2]string{
		{"hello", "hello"},
		// The test text of Microsoft for AMSI. It is harmless, and only means something for AMSI.
		{"AMSI sample", "AMSI Test Sample: " + "7e72c3ce-861b-4339-8740-" + "0ac1484c1386"},
		{"EICAR", `X5O!P%@AP[4\PZX54(P^)` + `7CC)7}$EICAR-STANDARD` + `-ANTIVIRUS-TEST` + `-FILE!$H+H*`},
	} {
		os.WriteFile(file, []byte(one[1]), 0o600)
		warns, err := amsi(file)
		t.Logf("%s: %v, %v", one[0], warns, err)
	}
}
