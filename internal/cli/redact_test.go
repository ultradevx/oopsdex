package cli

import (
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const secretLog = "[10:04:05] Login failed for ana@shop.io from 85.12.34.56\r\n" +
	"DATABASE_URL=postgresql://shop:Winter2024@10.0.0.5:5432/shop\n" +
	"SQLSTATE[HY000] [2002] Connection refused\n" +
	"\n" +
	"the end, without a line break"

const safeLog = "[10:04:05] Login failed for [email-1] from [ip-1]\n" +
	"DATABASE_URL=postgresql://shop:[hidden]@10.0.0.5:5432/shop\n" +
	"SQLSTATE[HY000] [2002] Connection refused\n" +
	"\n" +
	"the end, without a line break\n"

func TestRedact(t *testing.T) {
	folder := t.TempDir()
	writeFile(t, folder, "app.log", secretLog)
	log := filepath.Join(folder, "app.log")

	code, out, errOut := oopsdex("", "redact", log)
	if code != exitOK || out != safeLog {
		t.Errorf("a file: exit code %d\n%q\nwant\n%q", code, out, safeLog)
	}
	want := "oopsdex: hid 1 secret, 1 email address and 1 public IP address. Read it before you share it"
	if !strings.HasPrefix(errOut, want) {
		t.Errorf("the summary:\n%s", errOut)
	}

	if code, out, _ := oopsdex(secretLog, "redact"); code != exitOK || out != safeLog {
		t.Errorf("piped in: exit code %d\n%q", code, out)
	}
	if code, out, _ := oopsdex(secretLog, "redact", "-"); code != exitOK || out != safeLog {
		t.Errorf("piped in with -: exit code %d\n%q", code, out)
	}

	// --output writes a file, and the log itself stays as it is.
	safe := filepath.Join(folder, "safe.log")
	if code, out, _ := oopsdex("", "redact", log, "--output", safe); code != exitOK || out != "" {
		t.Errorf("--output: exit code %d, printed %q", code, out)
	}
	if got, _ := os.ReadFile(safe); string(got) != safeLog {
		t.Errorf("--output wrote %q", got)
	}
	if got, _ := os.ReadFile(log); string(got) != secretLog {
		t.Errorf("the log changed: %q", got)
	}
	if code, _, _ := oopsdex("", "redact", "--output="+safe, log); code != exitOK {
		t.Errorf("--output=: exit code %d", code)
	}

	// The result can still be explained.
	if code, out, _ := oopsdex(safeLog, "explain"); code != exitOK || !strings.Contains(out, "database") {
		t.Errorf("explain after redact: exit code %d\n%s", code, out)
	}
}

func TestRedactNothingFound(t *testing.T) {
	code, out, errOut := oopsdex("npm error code ERESOLVE\n", "redact")
	if code != exitOK || out != "npm error code ERESOLVE\n" || !strings.Contains(errOut, "found no secrets") {
		t.Errorf("exit code %d\n%q\n%s", code, out, errOut)
	}
	if code, out, _ := oopsdex("", "redact"); code != exitOK || out != "" {
		t.Errorf("nothing piped in: exit code %d, %q", code, out)
	}
}

func TestRedactCompressedAndLong(t *testing.T) {
	folder := t.TempDir()
	var gz bytes.Buffer
	w := gzip.NewWriter(&gz)
	w.Write([]byte(secretLog))
	w.Close()
	writeFile(t, folder, "app.log.gz", gz.String())
	if code, out, _ := oopsdex("", "redact", filepath.Join(folder, "app.log.gz")); code != exitOK || out != safeLog {
		t.Errorf("a compressed log: exit code %d\n%q", code, out)
	}

	// The log reader gives a long line in pieces of 64 KB. A secret at the end of a piece
	// must still be found.
	key := "sk_" + "live_51HxAbCdEfGhIjKlMnOpQrStUv"
	long := strings.Repeat("x", 64*1024-10) + " " + key + " end\n"
	code, out, _ := oopsdex(long, "redact")
	if code != exitOK || strings.Contains(out, "AbCdEf") || !strings.HasSuffix(out, " [hidden] end\n") || strings.Count(out, "\n") != 1 {
		t.Errorf("a long line: exit code %d, %d characters, ends with %q", code, len(out), out[max(0, len(out)-40):])
	}
}

func TestRedactMistakes(t *testing.T) {
	folder := t.TempDir()
	writeFile(t, folder, "app.log", secretLog)
	log := filepath.Join(folder, "app.log")
	for _, tt := range []struct {
		args []string
		want string
	}{
		{[]string{log, "--output", log}, "is the log itself"},
		{[]string{log, "--output"}, "--output needs a file"},
		{[]string{log, "--json"}, "unknown option --json"},
		{[]string{log, log}, "one log at a time"},
		{[]string{filepath.Join(folder, "missing.log")}, "there is no file"},
		{[]string{folder}, "is a folder"},
	} {
		if code, _, errOut := oopsdex("", append([]string{"redact"}, tt.args...)...); code != exitFailure || !strings.Contains(errOut, tt.want) {
			t.Errorf("redact %v: exit code %d, %q", tt.args, code, errOut)
		}
	}
	if got, _ := os.ReadFile(log); string(got) != secretLog {
		t.Errorf("the log changed: %q", got)
	}
}
