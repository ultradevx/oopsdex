package project

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestFrameworks(t *testing.T) {
	root := t.TempDir()
	for name, text := range map[string]string{
		"composer.json":             `{"require": {"laravel/framework": "^12.0"}}`,
		"package.json":              `{"dependencies": {"react": "^19.0.0", "react-dom": "^19.0.0"}}`,
		"tools/requirements.txt":    "requests",
		"tools/pyproject.toml":      "",
		"node_modules/vue/go.mod":   "module x",
		"node_modules/a/Cargo.toml": "",
		"node_modules/a/manage.py":  "DJANGO_SETTINGS_MODULE",
		"scripts/manage.py":         "print('not Django')",
	} {
		file := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := Frameworks(root, nil)
	want := []string{"Laravel", "PHP", "React", "Node.js", "Python"}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("got %v, %v, want %v", got, err, want)
	}
}

func TestIs(t *testing.T) {
	for name, want := range map[string]bool{
		"package.json": true, "Shop.csproj": true, ".git/HEAD": true, ".git": true, "go.mod": true,
		"photo.jpg": false, "sub/package.json": false, "package.json/x": false, "setup.exe": false,
	} {
		root := t.TempDir()
		put(t, root, name, "x")
		if Is(root) != want {
			t.Errorf("a folder with %s: got %v", name, !want)
		}
	}
	if Is(filepath.Join(t.TempDir(), "gone")) {
		t.Error("a missing folder is a project")
	}
}

func TestFrameworksOfApps(t *testing.T) {
	for _, test := range []struct{ file, text, want string }{
		{"package.json", `{"dependencies": {"react": "19.0.0", "react-native": "0.86.0"}}`, "React, React Native, Node.js"},
		{"package.json", `{"dependencies": {"@angular/core": "^21.0.0"}}`, "Angular, Node.js"},
		{"package.json", `{"dependencies": {"react-native-web": "1", "@nestjs/common": "11"}}`, "Node.js"},
		{"pubspec.yaml", "dependencies:\n  flutter:\n    sdk: flutter\n", "Flutter"},
		{"pubspec.yaml", "name: only_dart\n", ""},
		{"app/build.gradle.kts", `plugins { alias(libs.plugins.android.application) }`, "Android"},
		{"android/app/build.gradle", `apply plugin: "com.android.application"`, "Android"},
		{"pom.xml", `<groupId>org.springframework.boot</groupId>`, "Spring Boot"},
		{"build.gradle", `id 'org.springframework.boot' version '4.0.0'`, "Spring Boot"},
		{"Shop.csproj", `<UseMaui>true</UseMaui>`, ".NET MAUI, .NET"},
		{"Gemfile", `gem "rails", "~> 8.1"`, "Ruby on Rails, Ruby"},
		{"Gemfile", `gem "rails-i18n"`, "Ruby"},
		{"Cargo.toml", "[dependencies]\naxum = \"0.8\"\n", "Axum, Rust"},
		{"Cargo.toml", "[dependencies]\nactix-web = \"4\"\n", "Actix Web, Rust"},
		{"src-tauri/Cargo.toml", "[dependencies]\ntauri = { version = \"2\" }\n", "Tauri, Rust"},
		{"Cargo.toml", "[dependencies]\ntauri-build = \"2\"\n", "Rust"},
		{"ios/Pods/x/package.json", `{}`, ""},
	} {
		root := t.TempDir()
		file := filepath.Join(root, filepath.FromSlash(test.file))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(test.text), 0o644); err != nil {
			t.Fatal(err)
		}
		got, err := Frameworks(root, nil)
		if err != nil || strings.Join(got, ", ") != test.want {
			t.Errorf("%s with %s: got %v, %v, want %s", test.file, test.text, got, err, test.want)
		}
	}
}

func TestIsGenerated(t *testing.T) {
	for name, want := range map[string]bool{
		"lib/user.g.dart": true, "lib/user.freezed.dart": true, "lib/user.dart": false, "js/app.min.js": true, "js/app.js": false,
	} {
		if IsGenerated(name) != want {
			t.Errorf("IsGenerated(%q) = %v", name, !want)
		}
	}
}

func TestIsTestFile(t *testing.T) {
	for name, want := range map[string]bool{
		"main_test.go": true, "main.go": false, "test_views.py": true, "latest.py": false,
		"UserTest.php": true, "User.php": false, "a.test.tsx": true, "a.spec.js": true, "contest.js": false,
		"UserTest.kt": true, "CartTests.cs": true, "CartTests.swift": true, "Contest.java": false, "Latest.kt": false,
		"cart_test.dart": true, "cart.dart": false, "user_spec.rb": true, "user.rb": false,
		"user.e2e-spec.ts": true, "playwright.config.ts": true, "vite.config.ts": false,
	} {
		if IsTestFile(name) != want {
			t.Errorf("IsTestFile(%q) = %v", name, !want)
		}
	}
}

// TestReadsOnlyNormalFiles uses files with names that Oopsdex reads. A project from the
// internet can have links with these names.
func TestReadsOnlyNormalFiles(t *testing.T) {
	root := t.TempDir()
	put(t, root, "big", strings.Repeat("x", 100))
	if data, err := ReadFile(filepath.Join(root, "big"), 100); err != nil || len(data) != 100 {
		t.Errorf("a normal file: %d bytes, %v", len(data), err)
	}
	if _, err := ReadFile(filepath.Join(root, "big"), 99); err == nil {
		t.Error("a file that is too big was read")
	}
	if _, err := ReadFile(root, 100); err == nil {
		t.Error("a folder was read")
	}

	put(t, root, "package.json", `{"react": "19"}`+strings.Repeat(" ", MaxFile))
	if got, err := Frameworks(root, nil); err != nil || strings.Join(got, ", ") != "Node.js" {
		t.Errorf("a package.json that is too big: got %v, %v", got, err)
	}
	put(t, root, ".git/info/exclude", "secret.txt\n"+strings.Repeat("#", MaxFile))
	if NewIgnored(root).Has("secret.txt") {
		t.Error("a list of Git that is too big was read")
	}

	// Git doesn't follow a link called .gitignore, so the files in it are shared.
	put(t, root, "rules", "secret.txt\n")
	os.Remove(filepath.Join(root, ".git", "info", "exclude"))
	if err := os.Symlink("rules", filepath.Join(root, ".gitignore")); err != nil {
		t.Skip(err)
	}
	if NewIgnored(root).Has("secret.txt") {
		t.Error("a link called .gitignore was read")
	}
	if _, err := os.Stat("/dev/zero"); err != nil {
		t.Skip("this system has no /dev/zero")
	}
	endless := t.TempDir()
	for _, name := range []string{".gitignore", ".git/info/exclude", "package.json"} {
		link := filepath.Join(endless, filepath.FromSlash(name))
		os.MkdirAll(filepath.Dir(link), 0o755)
		if err := os.Symlink("/dev/zero", link); err != nil {
			t.Fatal(err)
		}
	}
	if NewIgnored(endless).Has("a.txt") {
		t.Error("nothing is ignored")
	}
	if got, err := Frameworks(endless, nil); err != nil || len(got) != 0 {
		t.Errorf("got %v, %v", got, err)
	}
}
