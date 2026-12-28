// Tests for oopsdex.js, without VS Code: node --test test/unit.test.js
// The samples in fixtures/ are real output of oopsdex check --json and explain --json.
"use strict";

const test = require("node:test");
const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const o = require("../oopsdex");

const sample = (name) => fs.readFileSync(path.join(__dirname, "fixtures", name), "utf8");

test("the program has its Windows name on Windows", () => {
  assert.equal(o.programName("win32"), "oopsdex.exe");
  assert.equal(o.programName("linux"), "oopsdex");
  assert.equal(o.programName("darwin"), "oopsdex");
});

test("findProgram looks in the full paths of PATH only", () => {
  const files = new Set(["/usr/local/bin/oopsdex", "./oopsdex", "/project/oopsdex"]);
  const isFile = (f) => files.has(f);
  const find = (PATH) => o.findProgram({ setting: "", platform: "linux", env: { PATH }, home: "/home/me", isFile });
  assert.equal(find("/usr/bin:/usr/local/bin"), "/usr/local/bin/oopsdex");
  assert.equal(find(".:/usr/local/bin"), "/usr/local/bin/oopsdex", "a relative folder is skipped");
  assert.equal(find("::bin:/usr/bin"), "", "not found");
  assert.equal(o.findProgram({ setting: "", platform: "linux", env: {}, isFile }), "", "no PATH");
});

test("findProgram finds oopsdex.exe on Windows, also with Path and quotes", () => {
  const isFile = (f) => f === "C:\\Users\\me\\AppData\\Local\\Microsoft\\WindowsApps\\oopsdex.exe";
  const env = { Path: 'C:\\Windows;"C:\\Users\\me\\AppData\\Local\\Microsoft\\WindowsApps";.' };
  assert.equal(o.findProgram({ setting: "", platform: "win32", env, isFile }),
    "C:\\Users\\me\\AppData\\Local\\Microsoft\\WindowsApps\\oopsdex.exe");
  assert.equal(o.findProgram({ setting: "", platform: "win32", env, isFile: (f) => f === ".\\oopsdex.exe" }), "");
});

test("findProgram uses oopsdex.path, if it exists and is a full path", () => {
  const isFile = (f) => f === "/opt/oopsdex/oopsdex" || f === "/home/me/bin/oopsdex";
  const find = (setting) => o.findProgram({ setting, platform: "linux", env: { PATH: "/usr/bin" }, home: "/home/me", isFile });
  assert.equal(find("/opt/oopsdex/oopsdex"), "/opt/oopsdex/oopsdex");
  assert.equal(find("  /opt/oopsdex/oopsdex "), "/opt/oopsdex/oopsdex");
  assert.equal(find("~/bin/oopsdex"), "/home/me/bin/oopsdex");
  assert.equal(find("/opt/missing"), "", "missing");
  assert.equal(find("bin/oopsdex"), "", "relative");
  assert.equal(o.findProgram({ setting: "C:\\Tools\\oopsdex.exe", platform: "win32", env: {}, isFile: () => true }),
    "C:\\Tools\\oopsdex.exe");
});

test("checkArgs gives each value as one argument", () => {
  const folder = "/home/me/my app; rm -rf ~ 'x' \"y\" $(id)";
  assert.deepEqual(o.checkArgs(folder, []), ["check", "--json", folder]);
  assert.deepEqual(o.checkArgs("C:\\Users\\me\\a b&c", ["examples/**", " ", "-x", 3]),
    ["check", "--json", "--exclude=examples/**", "--exclude=-x", "C:\\Users\\me\\a b&c"]);
  assert.deepEqual(o.checkArgs("--help", undefined), ["check", "--json", "./--help"]);
  assert.deepEqual(o.explainArgs(), ["explain", "--json"]);
});

test("parseCheck reads the real output of check", () => {
  const r = o.parseCheck({ code: 1, stdout: sample("check.json"), stderr: "" });
  assert.equal(r.ok, true);
  assert.equal(r.problems.length, 2);
  const [js, py] = r.problems;
  assert.equal(js.file, "src/page.js");
  assert.equal(js.line, 1);
  assert.equal(js.id, "security/js/unescaped-html");
  assert.match(js.title, /XSS/);
  assert.match(js.risk, /cross-site scripting/);
  assert.match(js.fix, /textContent/);
  assert.deepEqual(js.links, ["https://developer.mozilla.org/en-US/docs/Web/API/Element/innerHTML"]);
  assert.equal(py.file, "src/app.py");
  assert.equal(py.line, 3);
});

test("parseCheck: nothing found, no code, errors and output that isn't JSON", () => {
  assert.deepEqual(o.parseCheck({ code: 0, stdout: "[]\n", stderr: "" }), { ok: true, problems: [] });
  const none = o.parseCheck({ code: 2, stdout: "", stderr: sample("check-no-code.txt") });
  assert.equal(none.ok, true);
  assert.deepEqual(none.problems, []);
  assert.match(none.note, /^found no code in/);
  assert.deepEqual(o.parseCheck({ code: 2, stdout: "", stderr: 'Error: there is no folder called "x"\n' }),
    { ok: false, message: 'there is no folder called "x"' });
  assert.equal(o.parseCheck({ code: 3, stdout: "", stderr: "" }).message, "Oopsdex stopped with exit code 3.");
  assert.match(o.parseCheck({ code: 1, stdout: "⚠️  Possible problem: …", stderr: "" }).message, /didn't print JSON/);
  assert.match(o.parseCheck({ code: 0, stdout: "{}", stderr: "" }).message, /didn't print JSON/);
  assert.match(o.parseCheck({ code: -1, stdout: "", stderr: "", timedOut: true }).message, /too long/);
  assert.match(o.parseCheck({ code: -1, stdout: "", stderr: "", tooLong: true }).message, /more than/);
});

test("parseCheck leaves out entries without a file and line, like the versions of --online", () => {
  const stdout = JSON.stringify([
    { title: "PHP 8.0 has no security fixes anymore", risk: "r", fix: "f" },
    { file: "a.py", line: 0, title: "t" },
    { file: "a.py", line: 2.5, title: "t" },
    { file: "a.py", line: 4 },
    null,
  ]);
  const r = o.parseCheck({ code: 1, stdout, stderr: "" });
  assert.equal(r.problems.length, 1);
  assert.equal(r.problems[0].title, "Possible security problem");
});

test("parseExplain reads the real output of explain", () => {
  const r = o.parseExplain({ code: 0, stdout: sample("explain.json"), stderr: "" });
  assert.equal(r.ok, true);
  assert.equal(r.findings.length, 1);
  const f = r.findings[0];
  assert.equal(f.id, "php/laravel/csrf-token-mismatch");
  assert.equal(f.title, "Laravel didn't get a valid CSRF token");
  assert.equal(f.text, "CSRF token mismatch.");
  assert.match(f.cause, /session/);
  assert.match(f.fix, /@csrf/);
  assert.deepEqual(f.links, ["https://laravel.com/docs/csrf"]);

  assert.deepEqual(o.parseExplain({ code: 1, stdout: sample("explain-none.json"), stderr: "" }), { ok: true, findings: [] });
  assert.equal(o.parseExplain({ code: 0, stdout: sample("explain-two.json"), stderr: "" }).findings.length, 2);
  assert.equal(o.parseExplain({ code: 2, stdout: "", stderr: "Error: boom" }).message, "boom");
});

test("fileParts keeps the names inside the folder", () => {
  assert.deepEqual(o.fileParts("src/app.py"), ["src", "app.py"]);
  assert.deepEqual(o.fileParts("a b/c;d.js"), ["a b", "c;d.js"]);
  assert.equal(o.fileParts("../x.js"), null);
  assert.equal(o.fileParts("/etc/passwd"), null);
  assert.equal(o.fileParts("C:/x.js"), null);
  assert.equal(o.fileParts(""), null);
});

test("links to the website", () => {
  assert.equal(o.pageLink("security/python/eval"), "https://ultradevx.github.io/oopsdex/security/python/eval/");
  assert.equal(o.pageLink("php/laravel/csrf-token-mismatch"),
    "https://ultradevx.github.io/oopsdex/errors/php/laravel/csrf-token-mismatch/");
  assert.equal(o.pageLink(""), "");
  assert.equal(o.searchLink("\n  Cannot find module 'x' & more\nline 2"),
    "https://ultradevx.github.io/oopsdex/errors/?find=Cannot+find+module+%27x%27+%26+more");
  assert.equal(o.searchLink(" "), "https://ultradevx.github.io/oopsdex/errors/");
});

test("the message of a problem has the title, the risk and the fix as text", () => {
  const [p] = o.parseCheck({ code: 1, stdout: sample("check.json"), stderr: "" }).problems;
  const m = o.diagnosticMessage(p);
  assert.ok(m.startsWith("JavaScript puts a variable into the page as HTML (XSS)\n\nRisk: If a visitor can write the text, they can add code that runs in other people's browsers."), m);
  assert.match(m, /\n\nFix:\n1\. If it's only text, use `textContent`\./);
  assert.match(m, /\n   const item = document\.createElement\("li"\);\n/, "code keeps its lines");
  assert.doesNotMatch(m, /```/);
  assert.match(m, /oopsdex:ignore/);
});

test("plain joins the lines of a paragraph, but not list items", () => {
  assert.equal(o.plain("One\ntwo.\n\n1. A\n   b\n2. C"), "One two.\n\n1. A b\n2. C");
});

test("the explanation shows the cause, the fix and the links", () => {
  const { findings } = o.parseExplain({ code: 0, stdout: sample("explain.json"), stderr: "" });
  const md = o.explanation("CSRF token mismatch.", findings);
  assert.ok(md.startsWith("# Laravel didn't get a valid CSRF token\n\n```text\nCSRF token mismatch.\n```\n\n## Cause\n\nLaravel checks"), md);
  assert.match(md, /## Fix\n\n1\. Put the token/);
  assert.match(md, /- <https:\/\/laravel\.com\/docs\/csrf>/);
  assert.match(md, /\[This error on the Oopsdex website\]\(https:\/\/ultradevx\.github\.io\/oopsdex\/errors\/php\/laravel\/csrf-token-mismatch\/\)/);

  const two = o.parseExplain({ code: 0, stdout: sample("explain-two.json"), stderr: "" }).findings;
  assert.equal(o.explanation("x", two).split("\n---\n").length, 2);
});

test("the explanation says when nothing is known, and links the search", () => {
  const md = o.explanation("Something ```odd``` broke\nat line 2", []);
  assert.match(md, /^# Oopsdex doesn't know this error yet/);
  assert.match(md, /````text\nSomething ```odd``` broke\nat line 2\n````/, "the text can't end the code block");
  assert.match(md, /\(https:\/\/ultradevx\.github\.io\/oopsdex\/errors\/\?find=Something\+/);
});

test("a title is never read as HTML", () => {
  const md = o.explanation("x", [{ id: "a", title: "<script> & *b*", text: "", cause: "", fix: "", links: [] }]);
  assert.ok(md.startsWith("# \\<script\\> &amp; \\*b\\*"), md);
});

// add applies an edit of ignoreEdit to the lines.
function add(languageId, fileName, lines, line) {
  const e = o.ignoreEdit({ languageId, fileName, lines, line });
  if (!e) {
    return null;
  }
  const copy = lines.slice();
  const text = copy[e.line];
  copy[e.line] = text.slice(0, e.character) + e.text + text.slice(e.character);
  return copy.join("\n").split("\n");
}

test("the ignore comment uses the comment of each language", () => {
  const cases = [
    ["python", "app.py", "result = eval(x)", "result = eval(x) # oopsdex:ignore"],
    ["javascript", "a.js", "  el.innerHTML = name;  ", "  el.innerHTML = name; // oopsdex:ignore  "],
    ["typescript", "a.ts", "x.innerHTML = y", "x.innerHTML = y // oopsdex:ignore"],
    ["go", "main.go", 'db.Query("x" + id)', 'db.Query("x" + id) // oopsdex:ignore'],
    ["ruby", "a.rb", "eval(x)", "eval(x) # oopsdex:ignore"],
    ["yaml", "ci.yml", "token: ghp_x", "token: ghp_x # oopsdex:ignore"],
    ["sql", "a.sql", "ALTER TABLE t DISABLE ROW LEVEL SECURITY;", "ALTER TABLE t DISABLE ROW LEVEL SECURITY; -- oopsdex:ignore"],
    ["css", "a.css", "a { }", "a { } /* oopsdex:ignore */"],
    ["markdown", "README.md", "postgres://u:p@h/db", "postgres://u:p@h/db <!-- oopsdex:ignore -->"],
    ["php", "a.php", "$h = md5($password);", "$h = md5($password); // oopsdex:ignore"],
    ["php", "a.php", "<p><?= $_GET['x'] ?></p>", "<p><?= $_GET['x'] // oopsdex:ignore ?></p>"],
    ["blade", "a.blade.php", "{!! $html !!}", "{!! $html !!} {{-- oopsdex:ignore --}}"],
    ["php", "views/a.blade.php", "{!! $html !!}", "{!! $html !!} {{-- oopsdex:ignore --}}"],
    ["plaintext", "app.rs", "let k = \"sk_live_x\";", "let k = \"sk_live_x\"; // oopsdex:ignore"],
    ["javascriptreact", "a.jsx", "const x = y.innerHTML = z;", "const x = y.innerHTML = z; // oopsdex:ignore"],
    ["typescriptreact", "a.tsx", "<div dangerouslySetInnerHTML={{ __html: h }} />",
      "<div /* oopsdex:ignore */ dangerouslySetInnerHTML={{ __html: h }} />"],
    ["typescriptreact", "a.tsx", "  dangerouslySetInnerHTML={{ __html: h }}>",
      "  dangerouslySetInnerHTML={{ __html: h }} /* oopsdex:ignore */ >"],
    ["javascriptreact", "a.jsx", "items.map((x) =>", "items.map((x) => // oopsdex:ignore"],
    ["xml", "AndroidManifest.xml", '<application android:usesCleartextTraffic="true">',
      '<application android:usesCleartextTraffic="true"> <!-- oopsdex:ignore -->'],
  ];
  for (const [lang, file, line, want] of cases) {
    assert.deepEqual(add(lang, file, [line], 0), [want], `${lang} ${file}`);
  }
});

test("in .env, Dockerfile and config files, the comment goes on its own line above", () => {
  assert.deepEqual(add("dotenv", ".env", ["A=1", "DB=postgres://u:p@h"], 1), ["A=1", "# oopsdex:ignore", "DB=postgres://u:p@h"]);
  assert.deepEqual(add("plaintext", ".env.production", ["K=sk_live_x"], 0), ["# oopsdex:ignore", "K=sk_live_x"]);
  assert.deepEqual(add("plaintext", "redis.conf", ["protected-mode no"], 0), ["# oopsdex:ignore", "protected-mode no"]);
  assert.deepEqual(add("plaintext", "/etc/postgresql/pg_hba.conf", ["host all all 0.0.0.0/0 trust"], 0),
    ["# oopsdex:ignore", "host all all 0.0.0.0/0 trust"]);
  assert.deepEqual(add("dockerfile", "Dockerfile", ["  ENV KEY=sk_live_x"], 0), ["  # oopsdex:ignore", "  ENV KEY=sk_live_x"]);
  const e = o.ignoreEdit({ languageId: "dotenv", fileName: ".env", lines: ["K=x"], line: 0, eol: "\r\n" });
  assert.deepEqual(e, { line: 0, character: 0, text: "# oopsdex:ignore\r\n" });
});

test("in HTML, Vue and Svelte, the comment depends on the part of the file", () => {
  const vue = ["<template>", '  <div v-html="raw"></div>', "</template>", "<script>", "el.innerHTML = x;", "</script>",
    "<style>", "a { }", "</style>"];
  assert.equal(add("vue", "A.vue", vue, 1)[1], '  <div v-html="raw"></div> <!-- oopsdex:ignore -->');
  assert.equal(add("vue", "A.vue", vue, 4)[4], "el.innerHTML = x; // oopsdex:ignore");
  assert.equal(add("vue", "A.vue", vue, 7)[7], "a { } /* oopsdex:ignore */");
  assert.equal(add("svelte", "A.svelte", ["<p>{@html html}</p>"], 0)[0], "<p>{@html html}</p> <!-- oopsdex:ignore -->");
  const html = ['<script type="module">', "box.innerHTML = msg;", "</script>"];
  assert.equal(add("html", "index.html", html, 1)[1], "box.innerHTML = msg; // oopsdex:ignore");
  // Inside a tag that goes over several lines, a comment isn't possible.
  assert.equal(add("vue", "A.vue", ["<div", '  v-html="raw"', "/>"], 1), null);
  assert.equal(add("xml", "AndroidManifest.xml", ["<application", '  android:usesCleartextTraffic="true"'], 1), null);
});

test("no ignore comment where it isn't safe or isn't needed", () => {
  assert.equal(add("json", "tauri.conf.json", ['"csp": null'], 0), null, "JSON has no comments");
  assert.equal(add("plaintext", "key.pem", ["-----BEGIN PRIVATE KEY-----"], 0), null, "unknown files");
  assert.equal(add("python", "a.py", ["eval(x)  # oopsdex:ignore it's fine"], 0), null, "already marked");
  assert.equal(add("python", "a.py", ["# oopsdex:ignore", "eval(x)"], 1), null, "marked above");
  assert.equal(add("python", "a.py", ["eval(x)"], 3), null, "no such line");
  assert.deepEqual(add("jsonc", "settings.json", ['"k": "v"'], 0), ['"k": "v" // oopsdex:ignore']);
});

test("the comment style follows the file name before the language", () => {
  assert.equal(o.commentStyle("php", "resources/views/home.blade.php").start, "{{-- ");
  assert.equal(o.commentStyle("plaintext", "C:\\app\\.env.local").above, true);
  assert.equal(o.commentStyle("plaintext", "notes.txt"), null);
  assert.equal(o.commentStyle("shellscript", "deploy.sh").start, "# ");
});

test("package.json keeps oopsdex.path out of the workspace settings", () => {
  const pkg = JSON.parse(fs.readFileSync(path.join(__dirname, "..", "package.json"), "utf8"));
  const props = pkg.contributes.configuration.properties;
  assert.equal(props["oopsdex.path"].scope, "machine", "a cloned project must not choose the program");
  assert.equal(pkg.capabilities.untrustedWorkspaces.supported, "limited");
  assert.deepEqual(Object.keys(pkg.dependencies || {}), [], "no runtime dependencies");
  assert.equal(pkg.main, "./extension.js");
});
