package guard

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestMain lets the program of the tests be the second Oopsdex too.
func TestMain(m *testing.M) {
	if code, ok := Second(os.Args[1:]); ok {
		os.Exit(code)
	}
	os.Exit(m.Run())
}

func TestSecond(t *testing.T) {
	file := filepath.Join(t.TempDir(), "hello.txt")
	if err := os.WriteFile(file, []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	without := Scan{Problem: "It is off.", NoAntivirus: true}
	for what, got := range map[string]Scan{
		"a normal file":  askOthers(context.Background(), file, 5, without),
		"an empty file":  askOthers(context.Background(), file, 0, without),
		"too large":      askOthers(context.Background(), file, mostAsked+1, without),
		"a missing file": askOthers(context.Background(), file+".gone", 5, without),
	} {
		if got.Looked || got.Found || got.Problem != without.Problem || !got.NoAntivirus {
			t.Errorf("%s: nobody warned, so this has to stay the same: %+v", what, got)
		}
	}
	before := askSelf
	defer func() { askSelf = before }()
	askSelf = func() (string, []string, error) { return filepath.Join(t.TempDir(), "gone.exe"), nil, nil }
	if got := askOthers(context.Background(), file, 5, without); got.Found || !got.NoAntivirus {
		t.Errorf("the second program can't start: %+v", got)
	}
	for _, args := range [][]string{nil, {"guard"}, {askArgument}, {askArgument, file, "more"}, {"guard", askArgument}} {
		if _, ok := Second(args); ok {
			t.Errorf("%q isn't a question", args)
		}
	}
	if code, ok := Second([]string{askArgument, file + ".gone"}); !ok || code != endsSilent {
		t.Errorf("a missing file: %d, %v", code, ok)
	}
}

// TestAskDefenderThroughWindows asks the real antivirus program. The file is EICAR, see TestScanWithDefender. If nothing
// protects the computer all the time, Windows says "The device is not ready", and nobody looked.
func TestAskDefenderThroughWindows(t *testing.T) {
	if os.Getenv("OOPSDEX_TEST_AMSI") == "" {
		t.Skip("OOPSDEX_TEST_AMSI isn't set")
	}
	eicar := strings.Join([]string{`X5O!P%@AP[4\PZX54(P^)`, `7CC)7}$EICAR-STANDARD`, `-ANTIVIRUS-TEST`, `-FILE!$H+H*`}, "")
	file := filepath.Join(t.TempDir(), "测试 test.com")
	if err := os.WriteFile(file, []byte(eicar), 0o600); err != nil {
		t.Fatal(err)
	}
	warns, err := amsi(file)
	t.Logf("directly: %v, %v", warns, err)
	got := askOthers(context.Background(), file, int64(len(eicar)), Scan{NoAntivirus: true})
	if !got.Found || !got.Looked || got.By != otherName || got.Problem != otherWarning {
		t.Errorf("got %+v", got)
	}
}
