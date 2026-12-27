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

func TestRedactKeep(t *testing.T) {
	const log = "ana@shop.io from 85.12.34.56 and 2a02:8109::1 in /home/ana/app password=Winter2024\n"
	for _, tt := range []struct {
		args, want, said string
	}{
		{"--keep ips", "[email-1] from 85.12.34.56 and 2a02:8109::1 in /home/[user]/app password=[hidden]\n",
			"hid 1 secret, 1 email address and 1 user name in a path."},
		{"--keep emails", "ana@shop.io from [ip-1] and [ip-2] in /home/[user]/app password=[hidden]\n",
			"hid 1 secret, 2 public IP addresses and 1 user name in a path."},
		{"--keep=users", "[email-1] from [ip-1] and [ip-2] in /home/ana/app password=[hidden]\n",
			"hid 1 secret, 1 email address and 2 public IP addresses."},
		{"--keep ips,emails,users", "ana@shop.io from 85.12.34.56 and 2a02:8109::1 in /home/ana/app password=[hidden]\n",
			"hid 1 secret."},
		{"--keep ips --keep emails", "ana@shop.io from 85.12.34.56 and 2a02:8109::1 in /home/[user]/app password=[hidden]\n",
			"hid 1 secret and 1 user name in a path."},
	} {
		code, out, errOut := oopsdex(log, append([]string{"redact"}, strings.Fields(tt.args)...)...)
		if code != exitOK || out != tt.want || !strings.Contains(errOut, tt.said) {
			t.Errorf("%s: exit code %d\n%q\nwant\n%q\n%s", tt.args, code, out, tt.want, errOut)
		}
	}

	// It doesn't say that there are no emails or IP addresses, if it didn't look.
	_, _, errOut := oopsdex("ana@shop.io 85.12.34.56\n", "redact", "--keep", "ips,emails")
	if !strings.Contains(errOut, "found no secrets. ") {
		t.Errorf("the summary:\n%s", errOut)
	}
}

// TestRedactKeepEmails has addresses that only look a bit like a login.
func TestRedactKeepEmails(t *testing.T) {
	const log = "mailto:ana@shop.io to: ana@shop.io {\"email\":\"ana@shop.io\"} from=<ana@shop.io>\n" +
		"GET http://localhost:3000/invite/ana@shop.io\n"
	if code, out, _ := oopsdex(log, "redact", "--keep", "emails"); code != exitOK || out != log {
		t.Errorf("exit code %d\n%q\nwant\n%q", code, out, log)
	}
}

// TestRedactKeepNeverKeepsSecrets has passwords and keys that look like, or stand next to,
// what is kept.
func TestRedactKeepNeverKeepsSecrets(t *testing.T) {
	key := "sk_" + "live_51HxAbCdEfGhIjKlMnOpQrStUv"
	log := "DATABASE_URL=postgres://ana:Winter2024@db.acme.io/shop\n" +
		"DATABASE_URL=postgres://ana:p@Winter2024@db.acme.io/shop\n" +
		"password=Winter2024@acme.io\n" +
		"redis://ana:pass/Winter2024@cache.acme.io\n" +
		"smtp login ana:Winter2024@mail.acme.io\n" +
		"GET /reset?token=Winter2024&email=ana@shop.io\n" +
		"ana@shop.io 85.12.34.56 /home/ana used " + key + "\n"
	code, out, _ := oopsdex(log, "redact", "--keep", "ips,emails,users")
	if code != exitOK || strings.Contains(out, "Winter2024") || strings.Contains(out, "AbCdEf") {
		t.Errorf("exit code %d, a secret is left:\n%s", code, out)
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
		{[]string{log, "--keep"}, "--keep needs a list"},
		{[]string{log, "--keep="}, "--keep needs a list"},
		{[]string{log, "--keep", "ips,"}, "--keep needs a list"},
		{[]string{log, "--keep", "passwords"}, `--keep doesn't know "passwords"`},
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
