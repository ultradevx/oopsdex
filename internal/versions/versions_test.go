package versions

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRead(t *testing.T) {
	root := t.TempDir()
	for name, text := range map[string]string{
		"Dockerfile":              "FROM --platform=linux/amd64 php:8.4.20-fpm-alpine AS app\nFROM app\nFROM bitnami/php:8.3.1\nfrom node:22\nFROM php:${VERSION}\nFROM php:latest\n",
		"docker/web.Dockerfile":   "FROM docker.io/library/php:8.4.20@sha256:abc\n",
		"docker-compose.yml":      "services:\n  db:\n    image: \"postgres:17.2-alpine\" # the database\n  cache:\n    image: 'redis:8'\n  other:\n    image: example.com/mysql:9\n",
		"compose.prod.yaml":       "services: {}\n",
		".nvmrc":                  "v22.1.0\n",
		"app/.nvmrc":              "lts/*\n",
		".ruby-version":           "ruby-3.4.1\r\n",
		".tool-versions":          "# comment\npython 3.12.1 system\nunknown 1.2\ngolang 1.25.1\n",
		"node_modules/a/.nvmrc":   "10.0.0\n",
		"tests/Dockerfile":        "FROM php:5.6\n",
		"notes/my-Dockerfile.txt": "FROM php:5.5\n",
	} {
		file := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	list, err := Read(root, nil)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, v := range list {
		got = append(got, fmt.Sprintf("%s %s %s", v.Product, v.Number, strings.Join(v.Where, "+")))
	}
	want := `Node.js 22.1.0 .nvmrc
Ruby 3.4.1 .ruby-version
Python 3.12.1 .tool-versions
Go 1.25.1 .tool-versions
PHP 8.4.20 Dockerfile+docker/web.Dockerfile
Node.js 22 Dockerfile
PostgreSQL 17.2 docker-compose.yml
Redis 8 docker-compose.yml`
	if strings.Join(got, "\n") != want {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), want)
	}
	if _, err := Read(filepath.Join(root, "nope"), nil); err == nil {
		t.Error("a missing folder must be an error")
	}
}

// TestInstalled uses the Go that runs this test.
func TestInstalled(t *testing.T) {
	list := WithInstalled(nil, []string{"Go", "Laravel"})
	if len(list) != 1 || list[0].Product != "Go" || !strings.HasPrefix(list[0].Number, "1.") || list[0].Where[0] != Here {
		t.Errorf("got %+v", list)
	}
}

func TestFromSystem(t *testing.T) {
	for _, tt := range []struct {
		path, system string
		want         bool
	}{
		{"/usr/bin/no-such-php", "linux", true}, {"/usr/local/bin/no-such-php", "linux", false}, {"/opt/homebrew/bin/no-such-php", "darwin", false},
		{`C:\php\php.exe`, "windows", false}, {"/usr/bin/no-such-php", "windows", false},
	} {
		if got := fromSystem(tt.path, tt.system); got != tt.want {
			t.Errorf("%s on %s: got %v", tt.path, tt.system, got)
		}
	}
}
