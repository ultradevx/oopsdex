package guard

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestScriptOf(t *testing.T) {
	for command, want := range map[string]string{
		// Node.js, Deno and Bun
		`/usr/bin/node /tmp/.cache/agent.js`:                      "/tmp/.cache/agent.js",
		`node --max-old-space-size=4096 -r dotenv/config a.js -p`: "a.js",
		`node --require ./a.js "/home/sara/my shop/b.js"`:         "/home/sara/my shop/b.js",
		`node -- a.js`:                        "a.js",
		`node inspect a.js`:                   "a.js",
		`node -e "require('/tmp/a.js')" b.js`: "",
		`node --run dev`:                      "",
		`node`:                                "",
		`node --unhandled-rejections strict /tmp/.cache/agent.js`:     "/tmp/.cache/agent.js",
		`node --cpu-prof --cpu-prof-dir p --test-timeout 9 /tmp/a.js`: "/tmp/a.js",
		`node -`: "",
		`deno run -A --config deno.json /tmp/a.ts`: "/tmp/a.ts",
		`deno eval "1"`:           "",
		`deno task dev`:           "",
		`bun --cwd /srv run a.ts`: "a.ts",
		`bun run dev`:             "",
		`bun install`:             "",
		// Python
		`python3 -u "/tmp/my agent.py" --fast`:          "/tmp/my agent.py",
		`/usr/bin/python3.12 -W ignore -Xdev -X a a.py`: "a.py",
		`python -m http.server`:                         "",
		`python3 -uc "import a" b.py`:                   "",
		// Ruby, Perl and PHP
		`ruby -rjson -I lib -W2 a.rb`:               "a.rb",
		`ruby -e "puts 1" a.rb`:                     "",
		`perl -Mstrict -I lib -w a.pl`:              "a.pl",
		`perl -ne "print" a.txt`:                    "",
		`php -d memory_limit=1G artisan queue:work`: "artisan",
		`php8.3 -c /etc/php.ini -f /tmp/a.php`:      "/tmp/a.php",
		`php -r "echo 1;" a.php`:                    "",
		// Java
		`java -Xmx1g -cp lib/x.jar -jar "/opt/my app/a.jar" --port 1`: "/opt/my app/a.jar",
		`java -jar -Xmx1g a.jar`:                                  "a.jar",
		`java --enable-native-access ALL-UNNAMED -jar /tmp/a.jar`: "/tmp/a.jar",
		`java --patch-module java.base=lib -jar /tmp/a.jar`:       "/tmp/a.jar",
		`java -cp a.jar shop.Main`:                                "",
		`java -m shop/shop.Main`:                                  "",
		// The shells
		`/bin/sh /tmp/a.sh`:                "/tmp/a.sh",
		`bash -eo pipefail --rcfile x a`:   "a",
		`bash -lc "node /tmp/a.js"`:        "",
		`sh -c "echo a.sh"`:                "",
		`fish -C "set x" a.fish`:           "a.fish",
		`osascript -l JavaScript a.scpt`:   "a.scpt",
		`pwsh -NoProfile -f /home/s/a.ps1`: "/home/s/a.ps1",
		`pwsh /home/s/a.ps1`:               "/home/s/a.ps1",
		// What comes before and after
		`/usr/bin/env -S LANG=C node a.js`:      "a.js",
		`env -u HOME A=1 python3 a.py`:          "a.py",
		`NODE_ENV=production nohup node a.js &`: "a.js",
		`node a.js; node b.js`:                  "a.js",
		`node && a.js`:                          "",
		`python3 a.py >/dev/null 2>&1`:          "a.py",
		// Other programs
		`/usr/bin/vim /tmp/a.js`: "",
		`nodemon a.js`:           "",
		``:                       "",
	} {
		if got := scriptIn(command); got != want {
			t.Errorf("%s: got %q, want %q", command, got, want)
		}
	}
	for command, want := range map[string]string{
		`"C:\Program Files\nodejs\node.exe" "C:\Users\Sara\my shop\a.js" -x`: `C:\Users\Sara\my shop\a.js`,
		`C:\Program Files\nodejs\node.exe --no-warnings C:\shop\a.js`:        `C:\shop\a.js`,
		`"C:\Python312\pythonw.exe" "C:\Tools\a.pyw"`:                        `C:\Tools\a.pyw`,
		`py -3.12 a.py`: `a.py`,
		`powershell.exe -NoP -Ex RemoteSigned -W Normal -File "C:\my files\a.ps1" -Fast`: `C:\my files\a.ps1`,
		`PowerShell /nologo /f a.ps1`:                        `a.ps1`,
		`powershell -ExecutionPolicy:Default -File:C:\A.ps1`: `C:\A.ps1`,
		`powershell C:\a.ps1`:                                `C:\a.ps1`,
		`powershell Get-Date`:                                ``,
		`powershell -w normal -c "Get-Date"`:                 ``,
		`powershell -ec abc a.ps1`:                           ``,
		`powershell -v 2 -File -`:                            ``,
		`wscript.exe //B //E:jscript "C:\a b\x.txt" /y`:      `C:\a b\x.txt`,
		`C:\Windows\System32\cscript.exe //nologo C:\a.vbs`:  `C:\a.vbs`,
		`javaw -jar C:\app.jar`:                              `C:\app.jar`,
		// Without ".exe", the ending belongs to the script or to what comes after it
		`node C:\shop\a.js`:                         `C:\shop\a.js`,
		`node C:\my shop\a.js`:                      `C:\my`, // Node.js reads it like this too, without " around it
		`node "C:\my shop\a.js"`:                    `C:\my shop\a.js`,
		`node a.js`:                                 `a.js`,
		`C:\Program Files\nodejs\node C:\shop\a.js`: `C:\shop\a.js`,
		`wscript //B C:\a.vbs`:                      `C:\a.vbs`,
		`python C:\Temp\a.py --out C:\x.exe`:        `C:\Temp\a.py`,
		`C:\Python 3\App\app.exe C:\a.js`:           ``,
		`C:\Tools\app.exe C:\Tools\a.js`:            ``,
		`"`:                                         ``,
		``:                                          ``,
	} {
		if got := scriptOf(windowsCommand(command)); got != want {
			t.Errorf("%s: got %q, want %q", command, got, want)
		}
	}
}

func FuzzScriptOf(f *testing.F) {
	f.Add(`"C:\node.exe" -r x "a b.js"`)
	f.Add(`env -u`)
	f.Add(`pwsh -File: /`)
	f.Add("\x80.js0") // letters that get longer as small letters
	f.Add("pwsh -F:\x87\xe5")
	f.Fuzz(func(t *testing.T, command string) {
		scriptIn(command)
		scriptOf(windowsCommand(command))
	})
}

func TestJudgeScript(t *testing.T) {
	for script, want := range map[string]string{
		"/tmp/.cache/agent.js":                  "It runs a script from a folder for temporary files",
		"/home/sara/Downloads/a.py":             "It runs a script from your downloads",
		`C:\Users\Sara\AppData\Local\Temp\a.js`: "It runs a script from a folder for temporary files",
		"/home/sara/shop/a.js":                  "",
		"a.js":                                  "",
		"":                                      "",
	} {
		got := ""
		if found := (Start{Name: "x", Program: "/usr/bin/node", Script: script}).Judge(nil); len(found) > 0 {
			got = found[0].Why
		}
		if want == "" && got != "" || !strings.HasPrefix(got, want) {
			t.Errorf("%s: got %q, want %q", script, got, want)
		}
	}
}

// Who trusts one script of Node.js doesn't trust the others.
func TestKnownScript(t *testing.T) {
	folder := t.TempDir()
	node, one, two := filepath.Join(folder, "node"), filepath.Join(folder, "one.js"), filepath.Join(folder, "two.js")
	for _, file := range []string{node, one, two} {
		os.WriteFile(file, []byte("same"), 0o755)
	}
	finding := func(script string) Finding {
		return Finding{Start: &Start{Name: "Run", Command: node + " " + script, Program: node, Script: script, From: "test"}}
	}
	k, err := OpenKnown(filepath.Join(folder, "guard.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := k.Add(finding(one)); err != nil || !k.Has(finding(one)) {
		t.Fatalf("it is forgotten, or %v", err)
	}
	if k.Has(finding(two)) {
		t.Error("another script is known too")
	}
	os.WriteFile(one, []byte("changed"), 0o755)
	if k.Has(finding(one)) {
		t.Error("the script changed, and it is still known")
	}
}

// A script that changes is shown again while --watch runs, also if its command stays.
func TestWatchChangedScript(t *testing.T) {
	folder := t.TempDir()
	script := filepath.Join(folder, "a.js")
	os.WriteFile(script, []byte("one"), 0o600)
	known, err := OpenKnown(filepath.Join(folder, "guard.json"))
	if err != nil {
		t.Fatal(err)
	}
	// The program is in a temporary folder, so there is a finding wherever the test has its files.
	starts := []Start{{Name: "Run", Command: "/tmp/node " + script, Program: "/tmp/node", Script: script, From: "cron"}}
	w := NewWatcher(nil, known)
	if got := w.LookAtStarts(starts, nil); len(got) != 1 {
		t.Fatalf("the first time: %+v", got)
	}
	if got := w.LookAtStarts(starts, nil); len(got) != 0 {
		t.Errorf("nothing changed: %+v", got)
	}
	os.WriteFile(script, []byte("another one"), 0o600)
	if got := w.LookAtStarts(starts, nil); len(got) != 1 {
		t.Errorf("the script changed: %+v", got)
	}
}
