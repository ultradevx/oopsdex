package guard

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// TestMain lets the program of the tests be the second Oopsdex too.
func TestMain(m *testing.M) {
	if code, ok := Second(os.Args[1:]); ok {
		if as, err := strconv.Atoi(os.Getenv("OOPSDEX_TEST_ANSWER")); err == nil {
			code = as // TestOthers wants to see what comes after each answer
		}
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

// TestOthers goes the way of the app: a scan of a file that somebody chose, while Microsoft Defender gives no answer.
func TestOthers(t *testing.T) {
	file := filepath.Join(t.TempDir(), "hello.txt")
	if err := os.WriteFile(file, []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(file)
	if err != nil {
		t.Fatal(err)
	}
	off := Scan{By: defenderName, Problem: "It is off.", NoAntivirus: true}
	ask := func(ctx context.Context, count int, said Scan) (out []Scan) {
		q := questions{now: func(string) {}, answer: func(_ *item, s Scan) { out = append(out, s) }}
		for range count {
			q.items = append(q.items, &item{file: file, info: info})
		}
		changed, finish := withOthers(ctx, q)
		for _, it := range changed.items {
			changed.answer(it, said)
		}
		finish()
		if len(out) != count {
			t.Fatalf("%d answers for %d files", len(out), count)
		}
		return out
	}
	ctx := context.Background()
	for _, tt := range []struct {
		what, answer string
		count        int
		said         Scan
		found        bool
	}{
		{"a warning", fmt.Sprint(endsWarning), 1, off, true},
		{"no warning", fmt.Sprint(endsQuiet), 1, off, false},
		{"nobody to ask", fmt.Sprint(endsSilent), 1, off, false},
		{"its code stopped the second one", "2", 1, off, false},
		{"some files", fmt.Sprint(endsWarning), mostOthers, off, true},
		{"a whole folder", fmt.Sprint(endsWarning), mostOthers + 1, off, false},
		{"Defender looked", fmt.Sprint(endsWarning), 1, Scan{By: defenderName, Looked: true}, false},
	} {
		t.Setenv("OOPSDEX_TEST_ANSWER", tt.answer)
		for _, s := range ask(ctx, tt.count, tt.said) {
			if s.Found != tt.found || !s.Found && (s.NoAntivirus != tt.said.NoAntivirus || s.Looked != tt.said.Looked) || s.Found && (s.By != otherName || s.NoAntivirus) {
				t.Errorf("%s: %+v", tt.what, s)
			}
		}
	}
	stopped, stop := context.WithCancel(ctx)
	stop()
	t.Setenv("OOPSDEX_TEST_ANSWER", fmt.Sprint(endsWarning))
	if s := ask(stopped, 1, off)[0]; s.Found {
		t.Errorf("somebody stopped the scan: %+v", s)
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
