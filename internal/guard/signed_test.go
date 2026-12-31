//go:build windows || darwin

package guard

import (
	"context"
	"os"
	"runtime"
	"testing"
)

func TestSigned(t *testing.T) {
	theirs := map[string]string{"windows": `C:\Windows\explorer.exe`, "darwin": "/bin/ls"}[runtime.GOOS]
	if got := signed(theirs); got != Valid {
		t.Errorf("%s: got %v, want a valid signature", theirs, got)
	}
	mine, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if got := signed(mine); got != Unsigned {
		t.Errorf("this test: got %v, want no signature", got)
	}
	if got := signed(mine + "-missing"); got != Unknown {
		t.Errorf("a missing file: got %v", got)
	}
}

func TestSigner(t *testing.T) {
	theirs, kind := `C:\Windows\explorer.exe`, KindWindowsProgram
	if runtime.GOOS == "darwin" {
		theirs, kind = "/bin/ls", KindMacProgram
	}
	if signed, maker := signer(context.Background(), theirs, kind); signed != Valid || maker == "" {
		t.Errorf("%s: got %v, %q, want its maker", theirs, signed, maker)
	}
}
