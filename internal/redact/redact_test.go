package redact

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/ultradevx/oopsdex/internal/explain"
	"github.com/ultradevx/oopsdex/internal/handbook"
)

func load(t *testing.T) ([]handbook.Entry, []handbook.Check) {
	t.Helper()
	entries, err := handbook.LoadErrors(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	checks, err := handbook.LoadChecks(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	return entries, checks
}

func TestLine(t *testing.T) {
	_, checks := load(t)
	for _, tt := range []struct{ in, want string }{
		// secrets with a name, or with a shape that is known
		{"password=Winter2024", "password=" + Hidden},
		{`{"user":"ana","api_key":"9c1d7e3b4a5f6c8d9e0f"}`, `{"user":"ana","api_key":` + Hidden + `}`},
		{"Authorization: Bearer eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxIn0.c2lnbmF0dXJl", "Authorization: Bearer " + Hidden},
		{"STRIPE_SECRET_KEY=sk_" + "live_51HxAbCdEfGhIjKlMnOpQrStUv", "STRIPE_SECRET_KEY=" + Hidden},
		{"key: AKIA0123456789ABCDEF", "key: " + Hidden},
		{"DATABASE_URL=postgresql://shop:Winter2024@10.0.0.5:5432/shop", "DATABASE_URL=postgresql://shop:" + Hidden + "@10.0.0.5:5432/shop"},
		{"GET /reset?token=8f2a9c1d7e3b4a5f6c8d HTTP/1.1", "GET /reset?token=" + Hidden + " HTTP/1.1"},
		// personal data
		{"Login failed for Ana.Lopez@gmail.com", "Login failed for [email-1]"},
		{"GET /?email=ana%40shop.io", "GET /?email=[email-1]"},
		{"from 85.12.34.56 and 2a02:8109:9a00:1234::42", "from [ip-1] and [ip-2]"},
		{"open '/home/analopez/shop/.env'", "open '/home/[user]/shop/.env'"},
		{`at C:\Users\AnaLopez\shop\server.js:12:5`, `at C:\Users\[user]\shop\server.js:12:5`},
		{`"path": "C:\\Users\\AnaLopez\\shop"`, `"path": "C:\\Users\\[user]\\shop"`},
		{"/Users/ana/Library/Logs", "/Users/[user]/Library/Logs"},
		// what stays, because it isn't personal or helps to find the error
		{"Connection refused (Host: 127.0.0.1, 10.0.0.5, 192.168.1.20, 172.16.0.3, ::1)", "Connection refused (Host: 127.0.0.1, 10.0.0.5, 192.168.1.20, 172.16.0.3, ::1)"},
		{"listen EADDRINUSE: address already in use :::3000 at 11:04:02", "listen EADDRINUSE: address already in use :::3000 at 11:04:02"},
		{"Mozilla/5.0 Chrome/120.0.6099.109 Safari/537.36 v1.2.3.4", "Mozilla/5.0 Chrome/120.0.6099.109 Safari/537.36 v1.2.3.4"},
		{"git@github.com: Permission denied (publickey).", "git@github.com: Permission denied (publickey)."},
		{"mail ana@example.com or bob@shop.test", "mail ana@example.com or bob@shop.test"},
		{"clone https://ana@gitlab.com/shop.git", "clone https://ana@gitlab.com/shop.git"},
		{"C:\\Users\\Public\\Desktop and /home/[user]/x", "C:\\Users\\Public\\Desktop and /home/[user]/x"},
		{"version 1.2.3 of 10.0.0.0/8", "version 1.2.3 of 10.0.0.0/8"},
		{"charged with sk_" + "live_51HxAbCdEfGhIjKlMnOpQrStUv today", "charged with " + Hidden + " today"},
		{"GET /reset/8f2a9c1d7e3b4a5f6c8d9e0f1a2b3c4d5e6f HTTP/1.1", "GET /reset/" + Hidden + " HTTP/1.1"},
		{"Error: connect ECONNREFUSED ::1:3306 in std::fmt::Display", "Error: connect ECONNREFUSED ::1:3306 in std::fmt::Display"},
		{"JsonWebTokenError: jwt malformed, TokenExpiredError: jwt expired", "JsonWebTokenError: jwt malformed, TokenExpiredError: jwt expired"},
		{"password=short and a later short", "password=" + Hidden + " and a later short"},
		{"Authorization: Bearer", "Authorization: Bearer"},
		{"Access denied for user 'shop'@'10.0.0.5' (using password: YES)", "Access denied for user 'shop'@'10.0.0.5' (using password: YES)"},
		{"Cookie: laravel_session=eyJpdiI6Ik1qQ3pNRE01TkRVeE1qQXdNVFkzTnc9PSJ9; theme=dark", "Cookie: " + Hidden + "; theme=dark"},
	} {
		if got := New(checks).Line(tt.in); got != tt.want {
			t.Errorf("Line(%q)\n got %q\nwant %q", tt.in, got, tt.want)
		}
	}
}

func TestSameValueSamePlaceholder(t *testing.T) {
	_, checks := load(t)
	r := New(checks)
	lines := []string{
		"ana@shop.io from 85.12.34.56",
		"bob@shop.io from 85.12.34.57",
		"ANA@shop.io from 85.12.34.56 with api_key=9c1d7e3b4a5f6c8d9e0f",
		"9c1d7e3b4a5f6c8d9e0f again, without a name",
	}
	var got []string
	for _, l := range lines {
		got = append(got, r.Line(l))
	}
	want := []string{
		"[email-1] from [ip-1]",
		"[email-2] from [ip-2]",
		"[email-1] from [ip-1] with api_key=" + Hidden,
		Hidden + " again, without a name",
	}
	if !slices.Equal(got, want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
	if r.Counts != (Counts{Secrets: 2, Emails: 2, IPs: 2}) {
		t.Errorf("counts: %+v", r.Counts)
	}
}

func TestPrivateKey(t *testing.T) {
	_, checks := load(t)
	r := New(checks)
	lines := []string{
		"key: -----BEGIN RSA PRIVATE KEY-----",
		"MIIEowIBAAKCAQEAvX7hZp1A2b3c4d5e6f7g8h9i0j",
		"k1l2m3n4o5p6q7r8s9t0u1v2w3x4y5z6A7B8C9D0E1F",
		"-----END RSA PRIVATE KEY----- loaded from 85.12.34.56",
		"after the key",
	}
	var got []string
	for _, l := range lines {
		got = append(got, r.Line(l))
	}
	want := []string{"key: " + Hidden, Hidden, Hidden, Hidden + " loaded from [ip-1]", "after the key"}
	if !slices.Equal(got, want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
	if r.Counts.Secrets != 1 {
		t.Errorf("a key is one secret: %+v", r.Counts)
	}
}

// TestExplainsTheSame makes sure that hiding never breaks the explanation: each example of
// the handbook must be explained the same way after redact as before.
func TestExplainsTheSame(t *testing.T) {
	entries, checks := load(t)
	ids := func(text string) []string {
		report, err := explain.Text(text, entries)
		if err != nil {
			t.Fatal(err)
		}
		var list []string
		for _, f := range report.Findings {
			list = append(list, f.Entry.ID)
		}
		return list
	}
	count := 0
	for _, e := range entries {
		for _, example := range e.Examples {
			before, after := ids(example), ids(New(checks).Line(example))
			if !slices.Equal(before, after) {
				t.Errorf("%s: explained as %v before redact, and as %v after it\n%s\n%s", e.ID, before, after, example, New(checks).Line(example))
			}
			count++
		}
	}
	if count < 300 {
		t.Errorf("only %d examples were tried", count)
	}
}

func TestKeepsOtherText(t *testing.T) {
	_, checks := load(t)
	for _, line := range []string{
		"",
		"[2026-12-27 10:04:02] production.ERROR: SQLSTATE[HY000] [2002] Connection refused",
		"npm error code ERESOLVE",
		strings.Repeat("all is fine here ", 100),
		"Ünïcödé and émojis 🎉 stay",
	} {
		if got := New(checks).Line(line); got != line {
			t.Errorf("changed %q to %q", line, got)
		}
	}
}

func BenchmarkLine(b *testing.B) {
	entries, err := handbook.LoadChecks(os.DirFS("../.."))
	if err != nil {
		b.Fatal(err)
	}
	r := New(entries)
	line := "[2026-12-27 10:04:05] production.INFO: GET /orders/42 200 from 85.12.34.56 user=ana@shop.io took 12ms"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r.Line(line)
	}
}

// Found by FuzzSecrets: the first name took the second one as its value, and the secret
// stayed.
func TestNameAsValue(t *testing.T) {
	for _, line := range []string{
		"pAsswd= DB_PASSWORD: Zx9qLm2vTr7wKp",
		"password: token= password: Zx9qLm2vTr7wKp",
	} {
		if got := New(nil).Line(line); strings.Contains(got, "Zx9qLm2vTr7wKp") {
			t.Errorf("%q became %q", line, got)
		}
	}
}
