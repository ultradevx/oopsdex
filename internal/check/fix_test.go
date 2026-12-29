package check

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

const unsafeAgent = "const agent = new https.Agent({ rejectUnauthorized: false });"

func loadChecks(t *testing.T) []handbook.Check {
	t.Helper()
	checks, err := handbook.LoadChecks(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	return checks
}

func TestFixes(t *testing.T) {
	checks := loadChecks(t)
	root := writeProject(t, map[string]string{
		"a.js": "\xef\xbb\xbf" + unsafeAgent + "\nx();\n",
		// The fix would leave the other problem in the line.
		"b.js": unsafeAgent + ` process.env.NODE_TLS_REJECT_UNAUTHORIZED = "0";` + "\n",
		// A fix would show the password.
		"c.js": `const db = { password: "Winter2024", tlsAllowInvalidCertificates: true };` + "\n",
		"d.py": "requests.get(url, verify=False)\r\nrequests.post(url, verify=False)\n",
		// The mark at the end of a line is only for this line.
		"f.py": "requests.get(url, verify=False) # oopsdex:ignore\nrequests.post(url, verify=False)\n",
		// Two checks with a fix find the same line.
		"e.py": "requests.get(url, verify=False); app.run(debug=True)\n",
	})
	r, err := Project(root, checks)
	if err != nil {
		t.Fatal(err)
	}
	fixes, unfixed, err := Fixes(root, r, checks)
	if err != nil || len(unfixed) > 0 || len(fixes) != 4 {
		t.Fatalf("got %+v %+v %v", fixes, unfixed, err)
	}
	if fixes[0].File != "a.js" || string(fixes[0].data) != "\xef\xbb\xbf"+strings.Replace(unsafeAgent, "false", "true", 1)+"\nx();\n" {
		t.Errorf("a.js: %q", fixes[0].data)
	}
	if fixes[1].File != "d.py" || len(fixes[1].Lines) != 2 ||
		string(fixes[1].data) != "requests.get(url, verify=True)\r\nrequests.post(url, verify=True)\n" {
		t.Errorf("d.py: %+v %q", fixes[1].Lines, fixes[1].data)
	}
	if f := fixes[2]; f.File != "e.py" || len(f.Lines) != 1 || len(f.Lines[0].Titles) != 2 ||
		string(f.data) != "requests.get(url, verify=True); app.run(debug=False)\n" {
		t.Errorf("e.py: %+v %q", f.Lines, f.data)
	}
	if f := fixes[3]; f.File != "f.py" || string(f.data) != "requests.get(url, verify=False) # oopsdex:ignore\nrequests.post(url, verify=True)\n" {
		t.Errorf("f.py: %+v %q", f.Lines, f.data)
	}
	if err := fixes[1].Write(); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(filepath.Join(root, "d.py")); string(data) != string(fixes[1].data) {
		t.Errorf("d.py is %q", data)
	}
}

func TestFixesLeaveAlone(t *testing.T) {
	checks := loadChecks(t)
	files := map[string]string{"changed.js": unsafeAgent + "\n", "link.js": unsafeAgent + "\n", "lib/a.js": unsafeAgent + "\n"}
	root := writeProject(t, files)
	r, err := Project(root, checks)
	if err != nil {
		t.Fatal(err)
	}
	// Each file changes after the report.
	if err := os.WriteFile(filepath.Join(root, "changed.js"), []byte("x();\n"+unsafeAgent+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	outside := writeProject(t, map[string]string{"link.js": unsafeAgent + "\n", "lib/a.js": unsafeAgent + "\n"})
	// Links to a file and a folder outside. Not every system allows them.
	links := os.Symlink(filepath.Join(outside, "link.js"), filepath.Join(root, "new.js")) == nil
	if links {
		if os.Rename(filepath.Join(root, "new.js"), filepath.Join(root, "link.js")) != nil ||
			os.RemoveAll(filepath.Join(root, "lib")) != nil ||
			os.Symlink(filepath.Join(outside, "lib"), filepath.Join(root, "lib")) != nil {
			t.Fatal("can't make the links")
		}
	}
	fixes, unfixed, err := Fixes(root, r, checks)
	if err != nil || links && len(fixes) != 0 {
		t.Fatalf("got %+v %v", fixes, err)
	}
	want := map[string]string{"changed.js": "it has changed"}
	if links {
		want["link.js"] = "isn't a normal file"
		want["lib/a.js"] = "out of the project"
	}
	for _, u := range unfixed {
		if !strings.Contains(u.Reason, want[u.File]) || want[u.File] == "" {
			t.Errorf("%s: %s", u.File, u.Reason)
		}
		delete(want, u.File)
	}
	if len(want) > 0 {
		t.Errorf("these files weren't left alone: %v", want)
	}
	for name, text := range map[string]string{"link.js": unsafeAgent + "\n", "lib/a.js": unsafeAgent + "\n"} {
		if data, _ := os.ReadFile(filepath.Join(outside, name)); string(data) != text {
			t.Errorf("%s outside of the project has changed: %q", name, data)
		}
	}
}
