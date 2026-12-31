package cli

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/versions"
)

const composerLock = `{"packages": [{"name": "laravel/framework", "version": "vVERSION", "notification-url": "https://packagist.org/downloads/",
	"dist": {"type": "zip", "url": "https://api.github.com/repos/laravel/framework/zipball/1"}}], "packages-dev": []}`

func TestChanges(t *testing.T) {
	folder := t.TempDir()
	lock := func(version string) {
		writeIn(t, folder, "api/composer.lock", strings.Replace(composerLock, "VERSION", version, 1))
	}

	lock("12.78.0")
	code, out, errOut := oopsdex("", "changes", folder)
	for _, want := range []string{
		"This project uses Laravel 12.78.0 (api/composer.lock).\nAfter an update to Laravel 13, ", " things work differently without an error.",
		"Everybody is logged out after the update\n     in an updated app with the new config files\n     Oopsdex found no line that looks like it.\n     oopsdex show logged-out\n",
		"https://oopsdex.ultradevx.dev/updates/laravel-13/",
	} {
		if code != exitOK || !strings.Contains(out, want) {
			t.Errorf("exit code %d, %q is missing in:\n%s%s", code, want, out, errOut)
		}
	}

	// Somebody who skipped a version meets the changes too, and somebody who has updated already.
	for version, want := range map[string]string{"11.9.2": "After an update to Laravel 13, ", "13.0.1": "If it came from Laravel 12: "} {
		lock(version)
		if _, out, _ := oopsdex("", "changes", folder); !strings.Contains(out, want) {
			t.Errorf("Laravel %s: %q is missing in:\n%s", version, want, out)
		}
	}
	lock("14.1.0")
	if code, out, _ := oopsdex("", "changes", folder); code != exitOK || !strings.HasPrefix(out, "Oopsdex knows no change without an error") || strings.Contains(out, "found no versions") {
		t.Errorf("a newer version: exit code %d\n%s", code, out)
	}
	if _, out, _ := oopsdex("", "changes", folder, "--exclude", "api/"); !strings.Contains(out, "It found no versions here") {
		t.Errorf("--exclude:\n%s", out)
	}
	if code, _, errOut := oopsdex("", "changes", folder, "--online"); code != exitFailure || !strings.Contains(errOut, "unknown option --online") {
		t.Errorf("a wrong option: exit code %d, %s", code, errOut)
	}
}

func TestChangesJSON(t *testing.T) {
	folder := t.TempDir()
	read := func() []usedUpdate {
		t.Helper()
		_, out, _ := oopsdex("", "changes", "--json", folder)
		var got struct{ Updates []usedUpdate }
		if err := json.Unmarshal([]byte(out), &got); err != nil || got.Updates == nil {
			t.Fatalf("%v:\n%s", err, out)
		}
		return got.Updates
	}
	if got := read(); len(got) != 0 {
		t.Errorf("an empty folder: %+v", got)
	}
	writeFile(t, folder, "composer.lock", strings.Replace(composerLock, "VERSION", "12.1.0", 1))
	got := read()
	if len(got) != 1 || got[0].Product != "Laravel" || got[0].Version != "12.1.0" || got[0].New != "Laravel 13" || got[0].Done || len(got[0].Changes) < 5 || !strings.HasPrefix(got[0].Changes[0].ID, "updates/php/laravel-13/") {
		t.Errorf("got %+v", got)
	}
}

func TestUpdatesFor(t *testing.T) {
	changes := []handbook.Change{
		{ID: "updates/js/tailwind-4/a", Old: "Tailwind CSS 3", New: "Tailwind CSS 4", Hits: handbook.HitNames[:1]},
		{ID: "updates/js/tailwind-4/b", Old: "Tailwind CSS 3", New: "Tailwind CSS 4", Hits: handbook.HitNames},
		{ID: "updates/python/python-3.14/c", Old: "Python 3.13", New: "Python 3.14", Hits: handbook.HitNames},
	}
	got := updatesFor([]versions.Version{{Product: "Tailwind CSS", Number: "3.4.17"}, {Product: "Tailwind CSS", Number: "4.1"}, {Product: "Python", Number: "3.9"}, {Product: "Python", Number: "3.15.1"}, {Product: "Ruby", Number: "3"}}, changes)
	var text []string
	for _, u := range got {
		text = append(text, u.Version+">"+u.New)
	}
	if want := "3.4.17>Tailwind CSS 4, 4.1>Tailwind CSS 4, 3.9>Python 3.14"; strings.Join(text, ", ") != want {
		t.Fatalf("got %q, want %q", strings.Join(text, ", "), want)
	}
	if !got[1].Done || got[0].Done || got[0].Changes[0].ID != "updates/js/tailwind-4/b" {
		t.Errorf("got %+v", got)
	}
}

// Every update in the handbook needs a way to find its version in a project. Otherwise
// "oopsdex changes" would never show it.
func TestChangesKnowTheirProduct(t *testing.T) {
	changes, err := handbook.LoadChanges(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	known := map[string]bool{}
	for _, name := range frameworks {
		known[name] = true
	}
	for _, name := range versions.Products() {
		known[name] = true
	}
	for _, c := range changes {
		if product, _ := splitVersion(c.New); !known[product] {
			t.Errorf("%s: add the package of %q to frameworks in changes.go", c.ID, product)
		}
	}
}

func TestListAndToolsKnowUpdates(t *testing.T) {
	if _, out, _ := oopsdex("", "list", "laravel"); !strings.Contains(out, "\nupdates/php/laravel-13/logged-out ") {
		t.Errorf("list laravel has no updates:\n%s", out)
	}
	if _, out, _ := oopsdex("", "__complete", "show", "logged"); strings.TrimSpace(out) != "logged-out" {
		t.Errorf("the Tab key: %q", out)
	}
	dir := t.TempDir()
	if text, _, failed := callTool(t, dir, "search_handbook", map[string]string{"query": "laravel 13 logged out update"}); failed || !strings.Contains(text, "updates/php/laravel-13/logged-out (update)") {
		t.Errorf("search_handbook:\n%s", text)
	}
	text, data, failed := callTool(t, dir, "get_entry", map[string]string{"id": "logged-out"})
	if failed || !strings.Contains(text, "From Laravel 12 to Laravel 13") || data["page"] != "https://oopsdex.ultradevx.dev/updates/laravel-13/#logged-out" {
		t.Errorf("get_entry: %v\n%s", data["page"], text)
	}
}

func TestDoctorExcludesAddresses(t *testing.T) {
	folder := t.TempDir()
	writeIn(t, folder, "tools/a.js", `fetch("http://185.203.116.5/x")`)
	writeFile(t, folder, "b.js", "let a = 1")
	line := func(args ...string) string {
		_, out, _ := doctorApp(t, "v0.6.0", append([]string{folder, "--offline"}, args...)...)
		for _, l := range strings.Split(out, "\n") {
			if strings.Contains(l, " Addresses ") {
				return l
			}
		}
		return out
	}
	if with, without := line(), line("--exclude", "tools/"); strings.Contains(with, "no outside address") || !strings.Contains(without, "no outside address") {
		t.Errorf("with the folder: %s\nwithout it: %s", with, without)
	}
}

func TestChangesShowLines(t *testing.T) {
	folder := t.TempDir()
	writeIn(t, folder, "api/composer.lock", strings.Replace(composerLock, "VERSION", "12.1.0", 1))
	writeIn(t, folder, "api/app/Shop.php", "<?php\n// $q->withTrashed()\n$q->withTrashed()->where('api_key', 'AKIA"+"0123456789ABCDEF');\n")
	writeIn(t, folder, "old/app/Shop.php", "<?php\n$q->withTrashed();\n") // another app, without a version
	writeIn(t, folder, "api/routes/web.php", "<?php\n"+strings.Repeat("Route::domain('{shop}.example.com');\n", 7))

	_, out, errOut := oopsdex("", "changes", folder)
	for _, want := range []string{
		"     Look at:\n       api/app/Shop.php:3\n         $q->withTrashed()->where('api_key', '",
		"       api/routes/web.php:6\n", "       and 2 more, see them with --json\n",
		"Oopsdex found no line that looks like it.",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("%q is missing in:\n%s%s", want, out, errOut)
		}
	}
	for _, wrong := range []string{"old/app", "Shop.php:2", "web.php:7", "0123456789ABCDEF"} {
		if strings.Contains(out, wrong) {
			t.Errorf("%q is in:\n%s", wrong, out)
		}
	}
	if strings.LastIndex(out, "Look at:") > strings.Index(out, "found no line") {
		t.Errorf("the changes with a line don't come first:\n%s", out)
	}
	if _, out, _ := oopsdex("", "changes", folder, "--exclude", "routes/"); strings.Contains(out, "web.php") {
		t.Errorf("--exclude:\n%s", out)
	}
	writeIn(t, folder, "api/package-lock.json", `{"lockfileVersion": 3, "packages": {"node_modules/tailwindcss": {"version": "4.1.0"}}}`)
	writeIn(t, folder, "api/index.html", "<a class=\"focus:ring\">\n<a class=\"border\">\n")
	writeIn(t, folder, "api/app.css", "@theme {\n  --default-ring-color: blue;\n}\n")
	_, out, _ = oopsdex("", "changes", folder)
	if !strings.Contains(out, "Your project seems to have the fix: api/app.css:2\n") || strings.Contains(out, "index.html:1") || !strings.Contains(out, "index.html:2") {
		t.Errorf("a project with a fix:\n%s", out)
	}
	_, out, _ = oopsdex("", "changes", folder, "--json")
	if strings.Count(out, `"file": "api/routes/web.php"`) != 7 || !strings.Contains(out, `"places": []`) || !strings.Contains(out, `"searched": true`) {
		t.Errorf("--json:\n%s", out)
	}
}
