package web

import (
	"bytes"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/ultradevx/oopsdex/internal/requests"
)

const nasty = "{\"a\": \"it's \\\"100%\\\" $HOME `id` %PATH% !x \\\\ ok\"}\n'@\n@file ; | & \" end\ttab"

// photo is a name that is special for curl. Windows doesn't allow a " in it.
func photo() string {
	if runtime.GOOS == "windows" {
		return "my;photo,1.png"
	}
	return `my;"photo",1.png`
}

// runCurl runs the command like somebody who pastes it, and gives what the app got. Where there is no PowerShell, the test for
// Windows takes the text between @' and '@, which PowerShell gives to curl as it is.
func runCurl(t *testing.T, e requests.Exchange, system, folder string) (*http.Request, string, string) {
	t.Helper()
	program, err := exec.LookPath("curl")
	if err != nil {
		t.Skip("there is no curl here")
	}
	var got *http.Request
	var body string
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		got, body = r, string(data)
	}))
	defer server.Close()
	command, missing := curl(e, server.Listener.Addr().(*net.TCPAddr).Port, system)
	cmd := exec.Command("sh", "-c", command)
	if system == "windows" {
		first := "$OutputEncoding = [Text.UTF8Encoding]::new($false)\n@'\n"
		config, ok := strings.CutPrefix(command, first)
		config, end := strings.CutSuffix(config, "\n'@ | curl.exe --config -")
		if !ok || !end || strings.Contains("\n"+config, "\n'@") {
			t.Fatalf("the text can end too early:\n%s", command)
		}
		cmd = exec.Command(program, "--config", "-")
		cmd.Stdin = strings.NewReader(config)
		if shell, err := exec.LookPath("pwsh"); err == nil {
			script := filepath.Join(t.TempDir(), "a.ps1")
			if runtime.GOOS != "windows" {
				command = strings.Replace(command, "curl.exe", "curl", 1)
			}
			if err := os.WriteFile(script, []byte("\uFEFF"+command), 0o600); err != nil {
				t.Fatal(err)
			}
			cmd = exec.Command(shell, "-NoProfile", "-ExecutionPolicy", "Bypass", "-File", script)
		}
	}
	cmd.Dir = folder
	cmd.Env = append(os.Environ(), "NO_PROXY=*", "no_proxy=*")
	var said bytes.Buffer
	cmd.Stderr = &said
	if err := cmd.Run(); err != nil || got == nil {
		t.Fatalf("%v: %s\n%s", err, said.String(), command)
	}
	return got, body, missing
}

func TestCurl(t *testing.T) {
	folder := t.TempDir()
	if err := os.WriteFile(filepath.Join(folder, photo()), []byte("the picture"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, system := range []string{"linux", "darwin", "windows"} {
		if runtime.GOOS == "windows" && system != "windows" {
			continue
		}
		t.Run(system, func(t *testing.T) {
			r, body, missing := runCurl(t, requests.Exchange{Method: "POST", URL: "/a[1]?q={x}&p=100%25", Request: requests.Message{Body: nasty, Size: 9, Headers: []string{
				"Content-Type: application/json", "Host: localhost:18000", "Content-Length: 9", "Sec-Fetch-Mode: cors", "X-Empty: ", "Origin: http://localhost:18000", "Referer: http://localhost:18000/a", "User-Agent: Mozilla", `X-Quote: it's "100%"`, "Accept-Encoding: gzip"}}}, system, folder)
			if r.Method != "POST" || r.RequestURI != "/a[1]?q={x}&p=100%25" || body != nasty || missing != "" {
				t.Errorf("got %s %s\n%q\n%s", r.Method, r.RequestURI, body, missing)
			}
			if _, has := r.Header["X-Empty"]; !has || r.Header.Get("X-Quote") != `it's "100%"` || r.Header.Get("Content-Type") != "application/json" || r.Header.Get("Sec-Fetch-Mode") != "" || r.Header.Get("Origin") != "http://"+r.Host || r.Header.Get("Referer") != "http://"+r.Host+"/a" || strings.Contains(r.UserAgent(), "Mozilla") {
				t.Errorf("got %v", r.Header)
			}
			if _, body, _ := runCurl(t, requests.Exchange{Method: "POST", URL: "/", Request: requests.Message{Body: "@/etc/passwd"}}, system, folder); body != "@/etc/passwd" {
				t.Errorf("curl read a file: %q", body)
			}
			r, body, missing = runCurl(t, requests.Exchange{Method: "PUT", URL: "/", Request: requests.Message{Body: "x", Headers: []string{"Content-Type: application/x-www-form-urlencoded"},
				Fields: []requests.Field{{Name: "user[na me]", Value: "Ali & B=ü\n'@"}, {Name: "password", Value: "[hidden]"}}}}, system, folder)
			r.Body = io.NopCloser(strings.NewReader(body))
			if err := r.ParseForm(); err != nil || r.Method != "PUT" || r.PostForm.Get("user[na me]") != "Ali & B=ü\n'@" || !strings.HasPrefix(missing, "It doesn't work as it is. Write your own values") {
				t.Errorf("got %v, %v, %q, %s", r.PostForm, err, body, missing)
			}
			r, body, missing = runCurl(t, requests.Exchange{Method: "POST", URL: "/", Request: requests.Message{Body: "x", Cut: true, Headers: []string{"Content-Type: multipart/form-data; boundary=old"},
				Fields: []requests.Field{{Name: "title", Value: "@/etc/passwd;type=x"}, {Name: "photo", Value: photo(), File: true}}}}, system, folder)
			r.Body = io.NopCloser(strings.NewReader(body))
			if err := r.ParseMultipartForm(1 << 20); err != nil || r.FormValue("title") != "@/etc/passwd;type=x" || !strings.Contains(body, "the picture") || !strings.Contains(missing, "folder with the file") || !strings.Contains(missing, "only the start") {
				t.Errorf("got %v, %s, %s", err, body, missing)
			}
			if r, _, _ := runCurl(t, requests.Exchange{Method: "DELETE", URL: "/"}, system, folder); r.Method != "DELETE" {
				t.Errorf("got %s", r.Method)
			}
			if r, _, _ := runCurl(t, requests.Exchange{Method: "HEAD", URL: "/"}, system, folder); r.Method != "HEAD" {
				t.Errorf("got %s", r.Method)
			}
			if r, body, _ := runCurl(t, requests.Exchange{Method: "GET", URL: "/", Request: requests.Message{Body: "x"}}, system, folder); r.Method != "GET" || body != "x" {
				t.Errorf("got %s %s", r.Method, body)
			}
		})
	}
}

// Somebody pastes this into a terminal, so nothing may act there.
func TestCurlHasNoControlSigns(t *testing.T) {
	e := requests.Exchange{Method: "POST", URL: "/", Request: requests.Message{Body: "a\x1b[201~\nrm -rf x\x9b\u202E\r"}}
	for _, system := range []string{"linux", "windows"} {
		command, missing := curl(e, 1, system)
		if strings.ContainsAny(command, "\x1b\x9b\u202E\r") || !strings.Contains(missing, "nobody sees") {
			t.Errorf("got %q, %s", command, missing)
		}
	}
	e.Request = requests.Message{Size: 5000, Note: "Not shown, because it isn't text."}
	if _, missing := curl(e, 1, "linux"); !strings.Contains(missing, "can't show it") {
		t.Errorf("got %s", missing)
	}
}
