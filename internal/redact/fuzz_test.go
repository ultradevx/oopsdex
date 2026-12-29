package redact

import (
	"bytes"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

// The secrets are put together here, so that no scanner takes this file for a leak.
var secretLines = []struct{ before, secret, after string }{
	{"password=", "Zx9qLm2vTr7wKp", ""},
	{"DB_PASSWORD: ", "Zx9qLm2vTr7wKp", ""},
	{`{"api_key": "`, "Zx9qLm2vTr7wKp", `"}`},
	{"Authorization: Bearer ", "Zx9qLm2vTr7wKp8sNd4f", ""},
	{"postgres://ana:", "Zx9qLm2vTr7wKp", "@db.internal:5432/app"},
	{"GET /login?token=", "Zx9qLm2vTr7wKp", " HTTP/1.1"},
	{"using ", "gh" + "p_" + "Zx9qLm2vTr7wKp8sNd4fZx9qLm2vTr7wKp8s", ""},
	{"key ", "AK" + "IA" + "ZX9QLM2VTR7WKP8S", " rejected"},
	{"", "ey" + "J" + "hbGciOiJIUzI1NiJ9.eyJzdWIiOiIxIn0.Zx9qLm2vTr7wKp", ""},
	{"DB_PASS=", "Zx9qLm2vTr7wKp", ""},
	{"DB_PASSWORD=", "k(Tq9;Zr4&Lm2,Xw8", ""},
	{"Authorization: token ", "Zx9qLm2vTr7wKp", ""},
	{"Cookie: theme=dark; connect.sid=", "Zx9qLm2vTr7wKp", ""},
	{"app --password ", "Zx9qLm2vTr7wKp", ""},
	{"body=user%3Dana%26password%3D", "Zx9qLm2vTr7wKp", ""},
}

// A known secret never comes out of redact, whatever is before and after it in the line
// and in the lines around it, and one line never takes more than a second.
func FuzzSecrets(f *testing.F) {
	checks, err := handbook.LoadChecks(os.DirFS("../.."))
	if err != nil {
		f.Fatal(err)
	}
	f.Add("2026-01-01 ERROR", "failed", uint(0))
	f.Add(`"`, `"`, uint(2))
	f.Add("-----BEGIN PRIVATE KEY-----", "-----END PRIVATE KEY-----", uint(3))
	f.Add("http://", "?a=b", uint(5))
	f.Add("password=[hidden]", "/home/ana a@b.co 8.8.8.8", uint(4))
	f.Add("monkey=1 (", ") x@y.png", uint(9))
	f.Add("DB_PASS=a,b", ";c=d", uint(10))
	f.Add("curl -H 'Authorization:", "' -v", uint(11))
	f.Add("Set-Cookie: a=b;", "; Path=/, c=d;", uint(12))
	f.Fuzz(func(t *testing.T, before, after string, which uint) {
		if len(before)+len(after) > 2000 || strings.ContainsAny(before+after, "\r\n") {
			return
		}
		s := secretLines[which%uint(len(secretLines))]
		line := before + " " + s.before + s.secret + s.after + " " + after
		start := time.Now()
		got := New(checks).Line(line)
		if took := time.Since(start); took > time.Second {
			t.Fatalf("one line took %v", took)
		}
		// The text around could hold the secret by itself.
		if strings.Contains(got, s.secret) && !strings.Contains(before+after, s.secret) {
			t.Fatalf("the secret is still there:\n in: %q\nout: %q", line, got)
		}
	})
}

// Whatever a log contains, what is between BEGIN and END of a private key never comes out.
func FuzzPrivateKey(f *testing.F) {
	f.Add("loading", "done")
	f.Add("-----BEGIN PRIVATE KEY-----", "-----END PRIVATE KEY-----")
	f.Add("-----END RSA PRIVATE KEY----- -----BEGIN", "-----")
	const key = "MIIEvQIBADANBgkqhkiG9w0BAQEFAASC"
	f.Fuzz(func(t *testing.T, before, after string) {
		if strings.Contains(before+after, key) || len(before)+len(after) > 2000 {
			return
		}
		log := before + "\n-----BEGIN RSA " + "PRIVATE KEY-----\n" + key + "\n-----END RSA " + "PRIVATE KEY-----\n" + after
		var out bytes.Buffer
		if err := Copy(strings.NewReader(log), &out, New(nil)); err != nil {
			return
		}
		if strings.Contains(out.String(), key) {
			t.Fatalf("the key is still there:\n in: %q\nout: %q", log, out.String())
		}
	})
}
