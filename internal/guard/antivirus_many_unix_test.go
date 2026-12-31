//go:build !windows

package guard

import (
	"context"
	"encoding/hex"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// askExample asks about files, and gives the answers in a few words.
func askExample(t *testing.T, ctx context.Context, limit time.Duration, root string, files ...string) map[string]string {
	t.Helper()
	var items []*item
	for _, name := range files {
		info, err := os.Lstat(filepath.Join(root, name))
		if err != nil {
			t.Fatal(err)
		}
		items = append(items, &item{file: filepath.Join(root, name), info: info, app: info.IsDir()})
	}
	out := map[string]string{}
	scanMany(ctx, questions{items: items, limit: limit, starts: func(string, string) {}, now: func(string) {}, answer: func(it *item, s Scan) {
		name, _ := filepath.Rel(root, it.file)
		if out[name] != "" {
			t.Errorf("%q has two answers", name)
		}
		switch {
		case s.Found:
			out[name] = "found " + names(s)
		case s.Looked && s.Locked:
			out[name] = "locked"
		case s.Looked:
			out[name] = "nothing"
		case s.Partly:
			out[name] = "partly: " + s.Problem
		default:
			out[name] = "nobody: " + s.Problem
		}
	}})
	return out
}

// clamExample is a program that reads a list of files like clamscan, and answers by the name of each file.
const clamExample = `
list=no
for a; do
  case "$a" in --file-list=/dev/stdin) list=yes;; esac
  file="$a"
done
echo "start" >> "$STARTS"
if [ $list = no ]; then
  case "${file##*/}" in *bad*) echo "$file: Win.Malware.Lumma-10012345-0 FOUND"; exit 1;; esac
  exit 0
fi
while IFS= read -r file; do
  real="$(readlink "$file" || echo "$file")"
  case "${real##*/}" in
  *bad*) echo "$file: Win.Malware.Lumma-10012345-0 FOUND";;
  *big*) echo "$file: Heuristics.Limits.Exceeded.MaxFiles FOUND"; echo "$file: Virus(es) detected ERROR";;
  *locked*) echo "$file: Heuristics.Encrypted.Zip FOUND";;
  *shut*) echo "$file: Access denied"; echo "WARNING: $file: Can't access file" >&2;;
  *silent*) echo "WARNING: $file: Can't access file" >&2;;
  *slow*) while :; do :; done;;
  *crash*) kill -9 $$;;
  *) echo "$file: OK";;
  esac
done
exit 1`

func TestScanMany(t *testing.T) {
	starts := filepath.Join(t.TempDir(), "starts")
	t.Setenv("STARTS", starts)
	for what, tt := range map[string]struct {
		programs map[string]string
		files    []string
		want     map[string]string
		starts   int
	}{
		"nobody": {nil, []string{"a", "b"}, map[string]string{"a": "nobody: Oopsdex can ask ClamAV", "b": "nobody: Oopsdex can ask ClamAV"}, 0},
		"one start": {map[string]string{"clamscan": clamExample}, []string{"a", "bad", "a: Win.Test-1 FOUND", "big", "locked", "shut", "z"},
			map[string]string{"a": "nothing", "bad": "found Win.Malware.Lumma-10012345-0", "a: Win.Test-1 FOUND": "nothing", "big": "partly: It is too big", "locked": "locked", "shut": "nobody: ClamAV couldn't read", "z": "nothing"}, 1},
		"a slow one": {map[string]string{"clamscan": clamExample}, []string{"a", "slow", "bad", "z"},
			map[string]string{"a": "nothing", "slow": "nobody: ClamAV didn't finish", "bad": "found Win", "z": "nothing"}, 2},
		"it crashes": {map[string]string{"clamscan": clamExample}, []string{"a", "bad", "crash", "crash2", "z"},
			map[string]string{"a": "nothing", "bad": "found Win", "crash": "nobody: ClamAV ended", "crash2": "nobody: ClamAV ended", "z": "nothing"}, 4},
		// clamscan would read the second name in another way, so it gets a link. The third one gets its own start.
		"strange names": {map[string]string{"clamscan": clamExample}, []string{"a", "x: OK\nbad", "silent"},
			map[string]string{"a": "nothing", "x: OK\nbad": "found Win", "silent": "nothing"}, 2},
		"it can't work": {map[string]string{"clamscan": `echo start >> "$STARTS"; cat >/dev/null; exit 2`}, []string{"a", "b"},
			map[string]string{"a": "nobody: ClamAV gave no answer", "b": "nobody: ClamAV gave no answer"}, 2},
		"it always crashes": {map[string]string{"clamscan": `echo start >> "$STARTS"; kill -9 $$`}, []string{"a", "b", "c", "d"},
			map[string]string{"a": "nobody: ClamAV ended", "b": "nobody: ClamAV ended", "c": "nobody: ClamAV gave no answer", "d": "nobody: ClamAV gave no answer"}, 4},
		"many crash, but not all": {map[string]string{"clamscan": clamExample}, []string{"crash1", "crash2", "crash3", "crash4", "m", "z-bad"},
			map[string]string{"crash1": "nobody: ClamAV ended before", "crash2": "nobody: ClamAV ended before", "crash3": "nobody: ClamAV ended before", "crash4": "nobody: ClamAV ended before", "m": "nothing", "z-bad": "found Win"}, 6},
		"far too many crash": {map[string]string{"clamscan": clamExample}, append(numberedNames("crash", 25), "a"), nil, 21},
		"only the service": {map[string]string{"clamdscan": clamExample}, []string{"a", "bad"},
			map[string]string{"a": "partly: The service of ClamAV", "bad": "found Win"}, 1},
		"the service helps": {map[string]string{"clamscan": "cat >/dev/null; exit 2", "clamdscan": clamExample}, []string{"a", "bad"},
			map[string]string{"a": "partly: The service of ClamAV", "bad": "found Win"}, 1},
		"both": {map[string]string{"clamscan": clamExample, "clamdscan": "exit 0"}, []string{"a", "bad"},
			map[string]string{"a": "nothing", "bad": "found Win"}, 1},
	} {
		t.Run(what, func(t *testing.T) {
			os.Remove(starts)
			clam(t, tt.programs)
			t.Setenv("PATH", os.Getenv("PATH")+":/usr/bin:/bin") // for cat
			if tt.programs == nil && (installed("clamscan") != "" || installed("clamdscan") != "") {
				t.Skip("ClamAV is on this computer")
			}
			files := map[string]string{}
			for _, name := range tt.files {
				files[name] = "x"
			}
			got := askExample(t, context.Background(), time.Second, folderExample(t, files), tt.files...)
			if tt.want == nil {
				tt.want = map[string]string{"a": "nothing"}
				for i, name := range tt.files[:25] {
					if tt.want[name] = "nobody: " + clamEnded; i >= 19 {
						tt.want[name] = "nobody: " + clamStopped
					}
				}
				tt.want["a"] = "nobody: " + clamStopped
			}
			for name, want := range tt.want {
				if !strings.HasPrefix(got[name], want) {
					t.Errorf("%q: got %q, want %q", name, got[name], want)
				}
			}
			if len(got) != len(tt.want) {
				t.Errorf("%d answers: %q", len(got), got)
			}
			if data, _ := os.ReadFile(starts); strings.Count(string(data), "start") != tt.starts {
				t.Errorf("%d starts, want %d", strings.Count(string(data), "start"), tt.starts)
			}
		})
	}
}

func numberedNames(name string, n int) (out []string) {
	for i := range n {
		out = append(out, fmt.Sprintf("%s%03d", name, i))
	}
	return out
}

// Names that ClamAV can't read from a list don't need a start for each of them.
func TestScanManyStrangeNames(t *testing.T) {
	starts := filepath.Join(t.TempDir(), "starts")
	t.Setenv("STARTS", starts)
	clam(t, map[string]string{"clamscan": clamExample})
	t.Setenv("PATH", os.Getenv("PATH")+":/usr/bin:/bin")
	files := map[string]string{"App.app/Contents/x\ny": "x"}
	names := []string{"App.app"}
	for i := range 30 {
		name := fmt.Sprintf("a\n%d", i)
		if i == 25 {
			name = "a\nbad"
		}
		files[name], names = "x", append(names, name)
	}
	temp := t.TempDir()
	t.Setenv("TMPDIR", temp)
	got := askExample(t, context.Background(), time.Minute, folderExample(t, files), names...)
	for name, answer := range got {
		if want := map[bool]string{true: "found Win.Malware.Lumma-10012345-0", false: "nothing"}[name == "a\nbad"]; answer != want {
			t.Errorf("%q: %q, want %q", name, answer, want)
		}
	}
	if data, _ := os.ReadFile(starts); len(got) != 31 || strings.Count(string(data), "start") != 1 {
		t.Errorf("%d answers, and it started %q", len(got), data)
	}
	if left, _ := os.ReadDir(temp); len(left) > 0 {
		t.Errorf("it left something: %v", left)
	}
}

// An app has many files, but it gets one answer.
func TestScanManyApp(t *testing.T) {
	t.Setenv("STARTS", os.DevNull)
	clam(t, map[string]string{"clamscan": clamExample})
	root := folderExample(t, map[string]string{"Good.app/Contents/MacOS/a": "x", "Good.app/b": "x", "Evil.app/Contents/MacOS/a": "x", "Evil.app/lib/bad": "x", "Evil.app/z": "x", "Big.app/big": "x", "Big.app/z": "x"})
	got := askExample(t, context.Background(), time.Minute, root, "Good.app", "Evil.app", "Big.app")
	if want := map[string]string{"Good.app": "nothing", "Evil.app": "found Win.Malware.Lumma-10012345-0", "Big.app": "partly: " + clamLeft}; !maps.Equal(got, want) {
		t.Errorf("%q", got)
	}
}

func TestScanManyStops(t *testing.T) {
	t.Setenv("STARTS", os.DevNull)
	clam(t, map[string]string{"clamscan": clamExample})
	ctx, stop := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer stop()
	start := time.Now()
	got := askExample(t, ctx, time.Hour, folderExample(t, map[string]string{"a": "x", "slow": "x", "z": "x"}), "a", "slow", "z")
	if took := time.Since(start); took > 10*time.Second || len(got) != 1 || got["a"] != "nothing" {
		t.Errorf("it took %v: %q", took, got)
	}
}

// TestScanFolderWithClamAV asks the real clamscan about a folder, with the list of TestScanWithClamAV.
func TestScanFolderWithClamAV(t *testing.T) {
	real, err := exec.LookPath("clamscan")
	if err != nil {
		t.Skip("ClamAV isn't installed")
	}
	const sign = "a harmless sign of the tests of Oopsdex"
	list := filepath.Join(t.TempDir(), "test.ndb")
	if err := os.WriteFile(list, []byte("Win.Malware.Lumma-10012345-0:0:*:"+hex.EncodeToString([]byte(sign))+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CLAMSCAN", real)
	t.Setenv("CLAMSCAN_LIST", list)
	clam(t, map[string]string{"clamscan": `exec "$CLAMSCAN" --database="$CLAMSCAN_LIST" "$@"`})
	long := strings.Repeat(strings.Repeat("l", 200)+"/", 5) + "bad"
	root := folderExample(t, map[string]string{
		"fine.exe": "hello", "bad.exe": sign, " bad with spaces ": sign, "fine: Win.Test-1 FOUND": "hello", "x: OK\nbad": sign, "Größe 测试.exe": sign,
		"in/a.zip": zipExample(t, false, "a.txt"), "Tool.app/Contents/MacOS/Tool": "hello", "Tool.app/Contents/lib": sign, long: sign, "empty": "",
	})
	s, o := scanExample(t)
	s.many = scanMany
	r, err := s.place(context.Background(), root, o)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, f := range r.Findings {
		if f.Result() != Malware {
			continue
		}
		if !strings.HasPrefix(f.Program.Scan.Threats[0].Name, "Win.Malware.Lumma-10012345-0") || f.Program.Scan.Threats[0].Family == nil {
			t.Errorf("%s: %+v", f.Name(), f.Program.Scan)
		}
		got = append(got, f.Name())
	}
	slices.Sort(got)
	if want := []string{" bad with spaces ", "Größe 测试.exe", "Tool.app", "bad", "bad.exe", "x: OK\nbad"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	if p := r.Parts[0]; p.Total != 9 || p.Scanned != 9 || p.Open() != 0 {
		t.Errorf("%+v", p)
	}
}
