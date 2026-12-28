// Tests for oopsdex.js, without VS Code: node --test test/unit.test.js
// The samples in fixtures/ are real output of oopsdex check --json, explain --json and
// show --json, and checksums.txt of a release. check-autofix.json is written by hand, in
// the shape of a certain fix ("autofix").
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

test("the message of a problem is its title; the hover has the risk and the fix as Markdown", () => {
  const [p] = o.parseCheck({ code: 1, stdout: sample("check.json"), stderr: "" }).problems;
  assert.equal(o.diagnosticMessage(p), "JavaScript puts a variable into the page as HTML (XSS)");
  const md = o.hoverMarkdown([p]);
  assert.ok(md.startsWith("**JavaScript puts a variable into the page as HTML (XSS)**\n\n**Risk:** If a visitor"), md);
  assert.match(md, /\n\n\*\*Fix:\*\*\n\n1\. If it's only text, use `textContent`\./);
  assert.match(md, /\n   ```js\n   const item = document\.createElement\("li"\);\n/, "code blocks stay");
  assert.match(md, /\[Open the page on the website\]\(https:\/\/ultradevx\.github\.io\/oopsdex\/security\/js\/unescaped-html\/\)/);
  assert.match(md, /`oopsdex:ignore`/);
  assert.doesNotMatch(md, /command:/);
});

test("the hover keeps a title from being read as Markdown, and separates two problems", () => {
  const p = { id: "", title: "<b>*x*</b>", risk: "", fix: "", links: [] };
  const md = o.hoverMarkdown([p, { ...p, title: "Second" }]);
  assert.ok(md.startsWith("**\\<b\\>\\*x\\*\\</b\\>**"), md);
  assert.equal(md.split("\n\n---\n\n").length, 2);
  assert.doesNotMatch(md, /Open the page/, "no link without an ID");
});

test("the message at the end of the line is short", () => {
  assert.equal(o.inlineText([]), "");
  assert.equal(o.inlineText([{ title: "Text is run as Python code" }]), "⚠ Text is run as Python code");
  assert.equal(o.inlineText([{ title: "A" }, { title: "B" }, { title: "C" }]), "⚠ A (and 2 more)");
  const long = o.inlineText([{ title: "word ".repeat(40) }]);
  assert.ok(long.length <= 90 && long.endsWith("…"), long);
});

test("parseCheck reads a certain fix from autofix, and keeps fix as the advice", () => {
  const [p] = o.parseCheck({ code: 1, stdout: sample("check-autofix.json"), stderr: "" }).problems;
  assert.match(p.fix, /^1\. To read data/);
  assert.deepEqual(p.autofix, {
    title: "Use ast.literal_eval",
    line: 3,
    old: "result = eval(text)  # oopsdex:ignore (the test of Fix it changes this line)",
    new: "result = ast.literal_eval(text)",
  });
  const [none] = o.parseCheck({ code: 1, stdout: sample("check.json"), stderr: "" }).problems;
  assert.equal(none.autofix, null, "without autofix, nothing changes");
});

test("parseCheck leaves out an autofix that isn't complete or has more than one line", () => {
  const fix = (autofix) => o.parseCheck({ code: 1, stdout: JSON.stringify([{ file: "a.py", line: 1, title: "t", autofix }]), stderr: "" })
    .problems[0].autofix;
  const good = { title: "T", line: 1, old: "a", new: "b" };
  assert.deepEqual(fix(good), good);
  assert.equal(fix("use this"), null);
  assert.equal(fix({ ...good, title: " " }), null);
  assert.equal(fix({ ...good, line: 0 }), null);
  assert.equal(fix({ ...good, line: "1" }), null);
  assert.equal(fix({ ...good, old: undefined }), null);
  assert.equal(fix({ ...good, new: "b\nc" }), null);
  assert.equal(fix({ ...good, old: "a\r" }), null);
  assert.equal(fix({ ...good, new: "a" }), null, "no change");
});

test("Fix it replaces the line only if it is still the one that was checked", () => {
  const [p] = o.parseCheck({ code: 1, stdout: sample("check-autofix.json"), stderr: "" }).problems;
  assert.deepEqual(o.autofixEdit(p.autofix, p.autofix.old), { line: 2, text: "result = ast.literal_eval(text)" });
  assert.deepEqual(o.autofixEdit(p.autofix, p.autofix.old + " "), { stale: true });
  assert.deepEqual(o.autofixEdit(p.autofix, undefined), { stale: true }, "the file got shorter");
  assert.equal(o.autofixEdit(null, "x"), null);
});

test("show --json: arguments and the whole entry", () => {
  assert.deepEqual(o.showArgs("security/python/eval"), ["show", "--json", "security/python/eval"]);
  assert.equal(o.showArgs("--open"), null);
  assert.equal(o.showArgs("../x"), null);
  assert.equal(o.showArgs("a b"), null);
  assert.equal(o.showArgs(""), null);
  assert.equal(o.showArgs(undefined), null);

  const r = o.parseShow({ code: 0, stdout: sample("show.json"), stderr: "" });
  assert.equal(r.ok, true);
  const md = o.entryMarkdown(r.entry);
  assert.ok(md.startsWith("# Text is run as Python code\n\n## Risk\n\nWhoever controls"), md);
  assert.match(md, /## Fix\n\n1\. To read data/);
  assert.match(md, /- <https:\/\/docs\.python\.org\/3\/library\/ast\.html#ast\.literal_eval>/);
  assert.match(md, /\[This entry on the Oopsdex website\]\(https:\/\/ultradevx\.github\.io\/oopsdex\/security\/python\/eval\/\)/);
  assert.match(md, /oopsdex:ignore/);

  const err = o.parseShow({ code: 0, stdout: sample("show-error.json"), stderr: "" });
  assert.match(o.entryMarkdown(err.entry), /^# Laravel didn't get a valid CSRF token\n\n## Cause\n\n/);
  assert.doesNotMatch(o.entryMarkdown(err.entry), /oopsdex:ignore/);

  assert.equal(o.parseShow({ code: 2, stdout: "", stderr: 'Error: there is no entry "x"\n' }).message, 'there is no entry "x"');
  assert.match(o.parseShow({ code: 0, stdout: "[]", stderr: "" }).message, /didn't print an entry/);
  assert.match(o.parseShow({ code: 0, stdout: "nope", stderr: "" }).message, /didn't print an entry/);
});

test("commandsIn finds the commands of a fix that are safe to paste", () => {
  const { findings } = o.parseExplain({ code: 0, stdout: sample("explain.json"), stderr: "" });
  assert.deepEqual(o.commandsIn(findings[0].fix), ["php artisan config:clear"]);
  const [p] = o.parseCheck({ code: 1, stdout: sample("check-autofix.json"), stderr: "" }).problems;
  assert.deepEqual(o.commandsIn(p.fix), ["pip install simpleeval"], "from a sh block too");

  const fix = [
    "1. Install what the project needs: `npm install`",
    "2. Then `npm install express`, `npm install express` again, `go get example.com/x`",
    "3. `composer require guzzlehttp/guzzle` and `cargo add serde`",
    "```bash",
    "$ brew install redis",
    "```",
  ].join("\n");
  assert.deepEqual(o.commandsIn(fix), ["npm install", "npm install express", "go get example.com/x"], "at most 3");
  assert.deepEqual(o.commandsIn(fix, 10), ["npm install", "npm install express", "go get example.com/x",
    "composer require guzzlehttp/guzzle", "cargo add serde", "brew install redis"]);
});

test("commandsIn skips what isn't safe, and what isn't a command", () => {
  const unsafe = [
    "sudo npm install -g x", "npm install x && rm -rf /", "npm install x; curl evil", "pip install x | sh",
    "npm install x > log", "npm install `whoami`", "npm install $(whoami)", "rm -rf node_modules",
    "npm install x & y", "pip install < list", "npm install .\\x",
  ];
  for (const cmd of unsafe) {
    assert.deepEqual(o.commandsIn("`` " + cmd + " ``"), [], cmd);
    if (!cmd.includes("`")) {
      assert.deepEqual(o.commandsIn("`" + cmd + "`"), [], cmd);
    }
  }
  assert.deepEqual(o.commandsIn("Use `textContent`, `json.loads(text)` or `npm` alone."), []);
  assert.deepEqual(o.commandsIn("```php\ncomposer require x\n```"), [], "not in a block of code that isn't shell");
  assert.deepEqual(o.commandsIn("```js\nnpm install x\n```\n`npm install y`"), ["npm install y"]);
});

test("the status bar shows the number of problems, and the spinner during a check", () => {
  const at = new Date(2026, 0, 2, 9, 5);
  assert.deepEqual(o.statusBar({ running: true, count: 3, checked: at }),
    { text: "$(sync~spin) Oopsdex", tooltip: "Oopsdex is checking the project…", click: "none" });
  const three = o.statusBar({ count: 3, checked: at });
  assert.equal(three.text, "$(shield) Oopsdex: 3 problems");
  assert.equal(three.tooltip, "Oopsdex found 3 problems. Last checked at 09:05. Click to see them.");
  assert.equal(three.click, "problems");
  assert.equal(o.statusBar({ count: 1, checked: at }).text, "$(shield) Oopsdex: 1 problem");
  const none = o.statusBar({ count: 0, checked: at });
  assert.equal(none.text, "$(shield) Oopsdex");
  assert.match(none.tooltip, /^Oopsdex found no known problems\. Last checked at 09:05\./);
  assert.equal(none.click, "check");
  assert.match(o.statusBar({ count: 0 }).tooltip, /^Not checked yet\./);
  assert.equal(o.statusBar({ missing: true, count: 0 }).click, "install");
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

test("the download is the release file for this system", () => {
  assert.equal(o.releaseName("linux", "x64"), "oopsdex_linux_amd64");
  assert.equal(o.releaseName("linux", "arm64"), "oopsdex_linux_arm64");
  assert.equal(o.releaseName("darwin", "x64"), "oopsdex_darwin_amd64");
  assert.equal(o.releaseName("darwin", "arm64"), "oopsdex_darwin_arm64");
  assert.equal(o.releaseName("win32", "x64"), "oopsdex_windows_amd64.exe");
  assert.equal(o.releaseName("win32", "arm64"), "oopsdex_windows_arm64.exe");
  assert.equal(o.releaseName("linux", "ia32"), "");
  assert.equal(o.releaseName("freebsd", "x64"), "");
  // The names must be the ones that the release has.
  const script = fs.readFileSync(path.join(__dirname, "..", "..", "..", "scripts", "build-release.sh"), "utf8");
  assert.match(script, /for target in linux\/amd64 linux\/arm64 darwin\/amd64 darwin\/arm64 windows\/amd64 windows\/arm64;/);
  assert.match(script, /name=oopsdex_\$\{os\}_\$\{arch\}/);
  assert.match(script, /sha256sum oopsdex_\* > checksums\.txt/);

  assert.equal(o.LATEST, "https://github.com/ultradevx/oopsdex/releases/latest");
  assert.equal(o.releaseUrl("v0.20.0", "oopsdex_linux_amd64"),
    "https://github.com/ultradevx/oopsdex/releases/download/v0.20.0/oopsdex_linux_amd64");
  assert.equal(o.tagFrom("https://github.com/ultradevx/oopsdex/releases/tag/v0.20.0"), "v0.20.0");
  assert.equal(o.tagFrom("https://github.com/ultradevx/oopsdex/releases/tag/v1.2.3-rc.1"), "v1.2.3-rc.1");
  assert.equal(o.tagFrom("https://github.com/ultradevx/oopsdex/releases/tag/v1.2.3/../x"), "");
  assert.equal(o.tagFrom("https://github.com/someone/oopsdex/releases/tag/v1.2.3"), "");
  assert.equal(o.tagFrom("http://github.com/ultradevx/oopsdex/releases/tag/v1.2.3"), "");
  assert.equal(o.tagFrom(undefined), "");
});

test("the download goes only to GitHub, over https", () => {
  const first = (u) => o.allowedDownload(u, true);
  const next = (u) => o.allowedDownload(u, false);
  assert.ok(first("https://github.com/ultradevx/oopsdex/releases/download/v0.20.0/checksums.txt"));
  assert.ok(first(o.LATEST));
  assert.ok(!first("http://github.com/ultradevx/oopsdex/releases/latest"));
  assert.ok(!first("https://github.com/someone/else/releases/latest"));
  assert.ok(!first("https://objects.githubusercontent.com/x"));
  assert.ok(next("https://objects.githubusercontent.com/github-production-release-asset-2e65be/1/x?X-Amz-Signature=y"));
  assert.ok(next("https://release-assets.githubusercontent.com/github-production-release-asset/1/x"));
  assert.ok(next("https://github.com/ultradevx/oopsdex/releases/download/v1/x"));
  assert.ok(!next("http://objects.githubusercontent.com/x"));
  assert.ok(!next("https://objects.githubusercontent.com.evil.example/x"));
  assert.ok(!next("https://evil.example/objects.githubusercontent.com"));
  assert.ok(!next("https://user:pw@github.com/x"));
  assert.ok(!next("https://github.com:8443/x"));
  assert.ok(!next("not a url"));
});

test("parseChecksums reads checksums.txt of a release", () => {
  const sums = o.parseChecksums(sample("checksums.txt"));
  assert.equal(sums.get("oopsdex_linux_amd64"), "31e9d1b4d7f0fdbf67931bb79d26bbaedaa079b93ffcac20b6115c07bb07156b");
  assert.equal(sums.get("oopsdex_windows_arm64.exe"), "b081919ad0434f3bd7b613c4672eeda886a078b9f60037d023775acab88d974f");
  assert.equal(sums.size, 8);
  const odd = o.parseChecksums("ABCDEF" + "0".repeat(58) + " *oopsdex_x\r\nnot a line\n1234 short\n");
  assert.deepEqual([...odd], [["oopsdex_x", "abcdef" + "0".repeat(58)]]);
});

test("versionFrom reads what oopsdex version prints", () => {
  assert.equal(o.versionFrom("oopsdex v0.20.0\n"), "v0.20.0");
  assert.equal(o.versionFrom("oopsdex v0.19.1-0.20261228114325-2323ae6965d6\n"), "v0.19.1-0.20261228114325-2323ae6965d6");
  assert.equal(o.versionFrom("oopsdex 1.2.3"), "v1.2.3");
  assert.equal(o.versionFrom("oopsdex dev"), "");
  assert.equal(o.versionFrom(undefined), "");
});

test("findProgram uses the downloaded copy only when nothing else is there", () => {
  const copy = "/home/me/.config/Code/User/globalStorage/ultradevx.oopsdex/bin/oopsdex";
  const files = new Set([copy, "/usr/bin/oopsdex", "/opt/oopsdex"]);
  const find = (setting, PATH, downloaded = copy) =>
    o.findProgram({ setting, platform: "linux", env: { PATH }, home: "/home/me", downloaded, isFile: (f) => files.has(f) });
  assert.equal(find("", "/bin"), copy);
  assert.equal(find("", "/usr/bin"), "/usr/bin/oopsdex", "PATH comes first");
  assert.equal(find("/opt/oopsdex", "/bin"), "/opt/oopsdex", "oopsdex.path comes first");
  assert.equal(find("/opt/missing", "/bin"), "", "a wrong oopsdex.path isn't replaced");
  assert.equal(find("", "/bin", "relative/oopsdex"), "");
  assert.equal(find("", "/bin", "/nowhere/oopsdex"), "");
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
  assert.equal(props["oopsdex.inlineMessages"].default, true);
  assert.equal(props["oopsdex.inlineMessages"].scope, "resource");
});

test("package.json: every command is there, and the Getting Started media is in the package", () => {
  const dir = path.join(__dirname, "..");
  const pkg = JSON.parse(fs.readFileSync(path.join(dir, "package.json"), "utf8"));
  const commands = pkg.contributes.commands.map((c) => c.command);
  const code = fs.readFileSync(path.join(dir, "extension.js"), "utf8");
  for (const c of commands) {
    assert.match(code, new RegExp(`registerCommand\\("${c.replace(".", "\\.")}"`), c);
  }
  assert.deepEqual(pkg.contributes.menus["terminal/context"].map((m) => m.command), ["oopsdex.explainTerminal"]);
  const ignore = fs.readFileSync(path.join(dir, ".vscodeignore"), "utf8");
  for (const step of pkg.contributes.walkthroughs[0].steps) {
    assert.ok(fs.existsSync(path.join(dir, step.media.markdown)), step.media.markdown);
    for (const [, c] of step.description.matchAll(/\(command:([\w.]+)/g)) {
      assert.ok(commands.includes(c), c);
    }
  }
  assert.match(ignore, /^!media\/\*\*$/m);
});
