package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/ultradevx/oopsdex/internal/cause"
)

// The page check/ runs Oopsdex in the browser. For that, it needs the program in browser/,
// the security checks of the handbook, and an example. The pages share/ and the start page use
// the same program for a log.

// pagePolicy is a rule for the browser. The search box on every page says "Nothing is sent", and
// this makes sure of it: a page can only load files from our own website, and reach nothing else. The chat is a page of its own
// with its own rule, and can open in a small window over this one.
const pagePolicy = "default-src 'none'; script-src 'self'; connect-src 'self'; " +
	"style-src 'self'; img-src 'self'; media-src 'self'; font-src 'self'; base-uri 'none'; form-action 'none'" + chatWindow

// chatWindow lets a page show the chat in a small window. The pages check/ and share/ never get it: people trust them with their
// code and their logs, so nothing that can reach a server may be in them. Their button opens the chat in a new tab.
const chatWindow = "; frame-src 'self'"

// donatePolicy is for the page donate/. It is the same, but the page can also send the name of
// somebody who bought a tea to our bot (bot/tea.js), and ask it for the thank-you list, and only there.
const donatePolicy = "default-src 'none'; script-src 'self'; connect-src 'self' https://mcp.oopsdex.com/tea https://mcp.oopsdex.com/tea/look https://mcp.oopsdex.com/teas; " +
	"style-src 'self'; img-src 'self'; media-src 'self'; font-src 'self'; base-uri 'none'; form-action 'none'" + chatWindow

// oopsiePolicy is for the page oopsie/, the chat. It is the same as for other pages, but a question that the handbook can't answer
// goes to the AI on our server (bot/chat.js), and a message to our support too.
const oopsiePolicy = "default-src 'none'; script-src 'self'; connect-src 'self' https://mcp.oopsdex.com/ask https://mcp.oopsdex.com/mail; " +
	"style-src 'self'; img-src 'self'; media-src 'self'; font-src 'self'; base-uri 'none'; form-action 'none'"

// checkPolicy is the rule of the page check/: it blocks requests to other websites, except to the two
// lists of security problems. Never add an address without a very good reason, because people
// trust this page with their code.
const checkPolicy = "default-src 'none'; script-src 'self' 'wasm-unsafe-eval'; worker-src blob:; " +
	"connect-src 'self' https://api.osv.dev https://packagist.org; " +
	"style-src 'self'; img-src 'self'; media-src 'self'; font-src 'self'; base-uri 'none'; form-action 'none'"

// sharePolicy is for the page share/. It is the same, but it can't reach any other website at
// all: it only hides the secrets of a log, and the log must never leave the device.
const sharePolicy = "default-src 'none'; script-src 'self' 'wasm-unsafe-eval'; worker-src blob:; connect-src 'self'; " +
	"style-src 'self'; img-src 'self'; font-src 'self'; base-uri 'none'; form-action 'none'"

// startPolicy is for the start page. It is the same as for share/, because a long log goes into the same
// program. The page only has videos and the window of the chat too.
const startPolicy = sharePolicy + "; media-src 'self'" + chatWindow

// buildProgram compiles the program in browser/ to WebAssembly. It needs the go command, which
// is there because "go run" started us.
func buildProgram() (map[string][]byte, error) {
	dir, err := os.MkdirTemp("", "oopsdex")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	file := filepath.Join(dir, "program.wasm")
	// Without the Git commit in it, the program only changes when its code does.
	build := exec.Command("go", "build", "-buildvcs=false", "-trimpath", "-ldflags", "-s -w", "-o", file, "./website/browser")
	build.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm")
	if out, err := build.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("can't build the program for the page check/: %w\n%s", err, out)
	}
	program, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	var packed bytes.Buffer
	w, err := gzip.NewWriterLevel(&packed, gzip.BestCompression)
	if err != nil {
		return nil, err
	}
	if _, err := w.Write(program); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}

	// This script must be from the same version of Go as the program.
	root, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		return nil, err
	}
	script, err := os.ReadFile(filepath.Join(strings.TrimSpace(string(root)), "lib", "wasm", "wasm_exec.js"))
	if err != nil {
		return nil, err
	}
	return map[string][]byte{"check/program.wasm.gz": packed.Bytes(), "check/wasm_exec.js": script}, nil
}

// checkData has the security checks as files, because the program reads them like that, and
// the example project.
func (s *site) checkData() ([]byte, error) {
	data := struct {
		Handbook map[string]string `json:"handbook"`
		Example  map[string]string `json:"example"`
	}{map[string]string{}, s.example()}
	if err := s.addFiles(data.Handbook, "handbook/security"); err != nil {
		return nil, err
	}
	return json.Marshal(data)
}

// causeData has what the program needs to find the first error in a log, besides the security
// checks. It is a file of its own, because the pages check/ and share/ don't need it.
func (s *site) causeData() ([]byte, error) {
	data := map[string]map[string]string{"handbook": {}}
	err := errors.Join(s.addFiles(data["handbook"], "handbook/errors"), s.addFiles(data["handbook"], cause.File))
	if err != nil {
		return nil, err
	}
	return json.Marshal(data)
}

// addFiles reads a file, or all files in a folder.
func (s *site) addFiles(to map[string]string, name string) error {
	return fs.WalkDir(s.files, name, func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		text, err := fs.ReadFile(s.files, name)
		to[name] = string(text)
		return err
	})
}

// exampleFiles are the files of the example project, a small shop. {security/…} becomes the
// risky line from that check. The lists of packages are only here and not in files, because
// GitHub warns about old packages in a repository.
var exampleFiles = map[string]string{
	"app/Http/Controllers/PaymentController.php": `<?php

namespace App\Http\Controllers;

class PaymentController extends Controller
{
    public function pay(Request $request)
    {
        {security/secrets/stripe-live-key}

        return $stripe->charges->create(['amount' => $request->cart()->total()]);
    }
}
`,
	"app/Http/Controllers/ProductController.php": `<?php

namespace App\Http\Controllers;

class ProductController extends Controller
{
    public function index(Request $request)
    {
        {security/php/sql-injection}
    }
}
`,
	"config/app.php": `<?php

return [
    'name' => 'My shop',
    {security/php/laravel/debug-mode-on}
];
`,
	"resources/js/upload.js": `import { S3Client } from "@aws-sdk/client-s3";

{security/secrets/aws-access-key}
`,
	"composer.json": `{"require": {"laravel/framework": "^10.0", "guzzlehttp/psr7": "^2.0"}}`,
	"composer.lock": `{"packages": [
  {"name": "guzzlehttp/psr7", "version": "2.4.3", "notification-url": "https://packagist.org/downloads/"},
  {"name": "laravel/framework", "version": "v10.48.0", "notification-url": "https://packagist.org/downloads/"},
  {"name": "monolog/monolog", "version": "3.9.0", "notification-url": "https://packagist.org/downloads/"}
], "packages-dev": []}`,
	"package-lock.json": `{"lockfileVersion": 3, "packages": {
  "node_modules/axios": {"version": "1.6.0", "resolved": "https://registry.npmjs.org/axios/-/axios-1.6.0.tgz"},
  "node_modules/lodash": {"version": "4.17.15", "resolved": "https://registry.npmjs.org/lodash/-/lodash-4.17.15.tgz"},
  "node_modules/vue": {"version": "3.5.13", "resolved": "https://registry.npmjs.org/vue/-/vue-3.5.13.tgz"}
}}`,
}

func (s *site) example() map[string]string {
	var lines []string
	for _, c := range s.Checks {
		lines = append(lines, "{"+c.Path+"}", c.Unsafe[0])
	}
	fill := strings.NewReplacer(lines...)
	out := map[string]string{}
	for name, text := range exampleFiles {
		out[name] = fill.Replace(text)
	}
	return out
}
