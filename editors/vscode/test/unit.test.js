// Tests for oopsdex.js, without VS Code: node --test test/unit.test.js
// The samples in fixtures/ are real output of oopsdex check, doctor, explain and
// show with --json, and checksums.txt of a release. check-autofix.json is written by hand, in
// the shape of a certain fix ("autofix"), and so are the tests of the fixes ("tests").
"use strict";

const test = require("node:test");
const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const Module = require("node:module");
const o = require("../oopsdex");

// extension.js needs the vscode module, which exists only in VS Code: this is the part it
// uses at load time and in provideCodeActions.
const vscodeStub = {
  CodeAction: class {
    constructor(title, kind) {
      this.title = title;
      this.kind = kind;
    }
  },
  CodeActionKind: { QuickFix: "quickfix" },
  DiagnosticSeverity: { Error: 0, Warning: 1, Information: 2, Hint: 3 },
  Uri: { from: (x) => x },
  EventEmitter: class {},
};

function loadExtension() {
  const load = Module._load;
  Module._load = function (request, ...rest) {
    return request === "vscode" ? vscodeStub : load.call(this, request, ...rest);
  };
  try {
    return require("../extension");
  } finally {
    Module._load = load;
  }
}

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
  assert.equal(find('"/opt/oopsdex/oopsdex"'), "/opt/oopsdex/oopsdex", "in quotes");
  assert.equal(find("/opt/oopsdex"), "/opt/oopsdex/oopsdex", "the folder");
  const win = (setting) => o.findProgram({ setting, platform: "win32", env: {}, isFile: (f) => f === "C:\\Tools\\oopsdex.exe" });
  assert.equal(win('"C:\\Tools\\oopsdex.exe"'), "C:\\Tools\\oopsdex.exe", "as Copy as path gives it");
  assert.equal(win("C:\\Tools\\oopsdex"), "C:\\Tools\\oopsdex.exe", "without .exe");
  assert.equal(win("C:\\Tools"), "C:\\Tools\\oopsdex.exe");
  assert.equal(win("oopsdex.exe"), "", "relative");
});

test("pathProblem says what is wrong with oopsdex.path", () => {
  assert.equal(o.pathProblem("", "linux"), "", "not set: the program isn't installed");
  assert.equal(o.pathProblem(" ", "linux"), "");
  assert.equal(o.pathProblem("/opt/oopsdx", "linux"), 'The setting oopsdex.path is "/opt/oopsdx", but there is no program there. ' +
    "Correct it. Or make it empty, and Oopsdex looks in your PATH.");
  assert.match(o.pathProblem("~/bin/x", "linux"), /there is no program there/);
  assert.match(o.pathProblem('"C:\\Tools\\x.exe"', "win32"), /is "C:\\Tools\\x\.exe", but there is no program/);
  assert.match(o.pathProblem("oopsdex", "linux"), /must be a full path/);
  assert.match(o.pathProblem("$HOME/go/bin/oopsdex", "linux"), /must be a full path/);
});

test("localFolder also knows the name that VS Code gives the folder on a desktop", () => {
  assert.equal(o.localFolder({ scheme: "file", fsPath: "/a/b" }), "/a/b");
  assert.equal(o.localFolder({ scheme: "vscode-userdata", fsPath: "/a/b" }), "/a/b");
  assert.equal(o.localFolder({ scheme: "vscode-vfs", fsPath: "/a/b" }), "", "a folder in the browser");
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
  assert.equal(o.pageLink("security/python/eval"), "https://oopsdex.ultradevx.dev/security/python/eval/");
  assert.equal(o.pageLink("php/laravel/csrf-token-mismatch"),
    "https://oopsdex.ultradevx.dev/errors/php/laravel/csrf-token-mismatch/");
  assert.equal(o.pageLink(""), "");
  assert.equal(o.searchLink("\n  Cannot find module 'x' & more\nline 2"),
    "https://oopsdex.ultradevx.dev/errors/?find=Cannot+find+module+%27x%27+%26+more");
  assert.equal(o.searchLink(" "), "https://oopsdex.ultradevx.dev/errors/");
});

test("an error from TypeScript is explained with its number, as the compiler prints it", () => {
  const ts = { source: "ts", code: 2322, message: "Type 'string' is not assignable to type 'number'." };
  assert.equal(o.compilerText(ts), "error TS2322: Type 'string' is not assignable to type 'number'.");
  assert.equal(o.compilerText({ ...ts, source: "js" }), "error TS2322: Type 'string' is not assignable to type 'number'.");
  assert.equal(o.compilerText({ ...ts, code: { value: 2322, target: null } }), o.compilerText(ts), "code as an object");
  assert.equal(o.compilerText({ source: "eslint", code: "no-undef", message: "'x' is not defined." }), "'x' is not defined.");
});

test("the light bulb offers Explain this error for a TypeScript error, but not for a warning", () => {
  const ext = loadExtension();
  const text = "error TS2322: Type 'string' is not assignable to type 'number'.";
  const error = {
    source: "ts", code: 2322, message: "Type 'string' is not assignable to type 'number'.", severity: 0,
    range: { start: { line: 3, character: 0 }, end: { line: 3, character: 5 } },
  };
  const doc = { uri: "file:///project/a.ts", fileName: "/project/a.ts", languageId: "typescript", eol: 1, lineCount: 5 };
  const explainAction = (diagnostics) => (ext.provideCodeActions?.(doc, error.range, { diagnostics }) ?? [])
    .find((a) => a.title === "Explain this error (Oopsdex)");

  const action = explainAction([error]);
  assert.ok(action, `no "Explain this error (Oopsdex)" action for the error: ${text}`);
  assert.deepEqual(action.command, { command: "oopsdex.explain", title: "Explain this error (Oopsdex)", arguments: [text] });
  assert.deepEqual(action.diagnostics, [error]);
  assert.equal(explainAction([{ ...error, severity: 1 }]), undefined, "a warning gets no action");
});

test("the message of a problem is its title; the hover has the risk and the fix as Markdown", () => {
  const [p] = o.parseCheck({ code: 1, stdout: sample("check.json"), stderr: "" }).problems;
  assert.equal(o.diagnosticMessage(p), "JavaScript puts a variable into the page as HTML (XSS)");
  const md = o.hoverMarkdown([p]);
  assert.ok(md.startsWith("**JavaScript puts a variable into the page as HTML (XSS)**\n\n**Risk:** If a visitor"), md);
  assert.match(md, /\n\n\*\*Fix:\*\*\n\n1\. If it's only text, use `textContent`\./);
  assert.match(md, /\n   ```js\n   const item = document\.createElement\("li"\);\n/, "code blocks stay");
  assert.match(md, /\[Open the page on the website\]\(https:\/\/oopsdex\.ultradevx\.dev\/security\/js\/unescaped-html\/\)/);
  assert.match(md, /`oopsdex:ignore`/);
  assert.doesNotMatch(md, /command:/);
});

test("the labels are the same as in the program", () => {
  const file = path.join(__dirname, "../../../internal/handbook/testdata/labels.json");
  for (const { name, fix, tests, labeled } of JSON.parse(fs.readFileSync(file, "utf8"))) {
    assert.equal(o.withLabels(fix, tests), labeled, name);
  }
});

test("the hover and the pages say which steps of a fix ran on a real app", () => {
  const ran = "   ✓ Fixed it on Linux on 30 Dec 2026, with Python 3.15.3\n2. ";
  const problems = o.parseCheck({ code: 1, stdout: sample("check.json"), stderr: "" }).problems;
  assert.ok(o.hoverMarkdown([problems[1]]).includes(ran));
  assert.match(o.hoverMarkdown([problems[0]]), /\n\n○ Not tested on a real app yet\n\n/);

  const { entry } = o.parseShow({ code: 0, stdout: sample("show.json"), stderr: "" });
  assert.ok(o.entryMarkdown(entry).includes(ran));
  assert.match(o.entryMarkdown(entry), /\n   ○ Not tested yet\n3\. /);
  assert.doesNotMatch(entry.fix, /[✓○]/, "the commands for the terminal come from the fix without labels");

  const { findings } = o.parseExplain({ code: 0, stdout: sample("explain.json"), stderr: "" });
  assert.match(o.explanation("x", findings), /\n\n✓ A part of this fix ran on Linux on 29 Dec 2026, with Laravel 13\.49\.0, PHP 8\.5\.1\n\n## More/);
});

test("without tests from the program, there are no labels", () => {
  const problem = (tests) => o.parseCheck({ code: 1, stderr: "", stdout: JSON.stringify([{ file: "a.js", line: 1, title: "x", fix: "1. Ask.", tests }]) }).problems[0];
  for (const tests of [undefined, null, "yes", {}]) { // an older program has no such field
    assert.doesNotMatch(o.hoverMarkdown([problem(tests)]), /[✓○]/);
  }
  assert.match(o.hoverMarkdown([problem([])]), /1\. Ask\.\n\n○ Not tested on a real app yet/);
  // A test that this version can't read never becomes a label.
  assert.deepEqual(problem([null, 1, {}, { date: "soon" }, { date: "2026-12-30", steps: "1", with: [1, "Go 1.27.5"] }]).tests,
    [{ steps: [], date: "2026-12-30", with: ["Go 1.27.5"] }]);
  const run = { steps: [1], date: "2026-12-30", with: ["Go 1.27.5"] };
  for (const row of [null, 1, {}, { program: "Go", works: "1.27.5" }, { program: 1, works: ["1.27.5"] }]) {
    assert.deepEqual(problem([{ ...run, row }]).tests, [run]);
  }
  const row = { program: "Go", works: ["1.27.5"], fails: ["1.26.0"] };
  assert.match(o.hoverMarkdown([problem([{ ...run, row }])]), /Go 1\.27\.5  \n   ✓ Works with Go 1\.27\.5\. ✗ Doesn't work with 1\.26\.0\./);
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

test("problemsNow finds the lines of the last check in the text of the editor", () => {
  const checked = ["import app", "", "a = eval(x)", "b = 1", "a = eval(x)", ""];
  const problems = [{ line: 3, title: "first" }, { line: 5, title: "second" }];
  const lines = (now) => o.problemsNow(problems, checked, now).map((p) => [p.title, p.line]);
  const both = (first, second) => [["first", first], ["second", second]];

  assert.deepEqual(lines(checked), both(3, 5), "nothing changed");
  assert.deepEqual(lines(["# new", ...checked]), both(4, 6), "a line above");
  assert.deepEqual(lines(checked.slice(1)), both(2, 4), "a line less above");
  assert.deepEqual(lines([...checked, "c = 2"]), both(3, 5), "a line below");
  assert.deepEqual(lines(["import app", "", "a = eval(x)", "new", "b = 1", "a = eval(x)", ""]), both(3, 6), "a line between them");
  assert.deepEqual(lines(["# new", "import app", "", "a = eval(x)", "b = 1", "a = eval(x)", "", "# new"]), both(4, 6), "both ends changed");
  assert.deepEqual(lines(["import app", "", "if y:", "    a = eval(x)", "    b = 1", "    a = eval(x)", ""]), both(4, 6), "moved to the right");
  assert.deepEqual(lines(["import app", "", "a = int(x)", "b = 1", "a = eval(x)", ""]), [["second", 5]], "the first line changed");
  assert.deepEqual(lines(["import app", "", "b = 1", "a = eval(x)", ""]), [["second", 4]], "the first line is gone");
  assert.deepEqual(lines([""]), [], "all gone");
});

test("problemsNow never guesses between two lines that are the same", () => {
  const checked = ["x", "eval(a)", "y", "eval(a)", "z"];
  const now = ["1", "eval(a)", "2"];
  assert.deepEqual(o.problemsNow([{ line: 2 }, { line: 4 }], checked, now), []);
});

test("problemsNow survives a file that is gone, or shorter than the check says", () => {
  assert.deepEqual(o.problemsNow([{ line: 7, title: "t" }], [], ["a"]).map((p) => p.line), [7]);
  assert.deepEqual(o.problemsNow([{ line: 7, title: "t" }], ["a"], ["a"]), []);
});

test("problemsNow is quick in a big file with many problems", () => {
  const checked = Array.from({ length: 50_000 }, (_, i) => (i % 100 ? `line ${i % 700}` : `eval(x${i})`));
  const problems = checked.flatMap((line, i) => (line.startsWith("eval") ? [{ line: i + 1 }] : []));
  const began = Date.now();
  const now = o.problemsNow(problems, checked, ["# new", ...checked.slice(0, -1), "# new"]);
  assert.deepEqual([now.length, now[1].line], [500, 102]);
  assert.ok(Date.now() - began < 2000, `it took ${Date.now() - began} ms`);
});

test("sameLine compares a line with the text that oopsdex check printed", () => {
  const same = [["a = eval(x)", "    a = eval(x)  "], ["key = [hidden]", "key = 'abc'"], ["f([hidden], [hidden])", "f(1, 2)"],
    ["abc…", "  abcdef"], ["a = [hidden], b…", "a = 'x', bcd"]];
  const other = [["a = eval(x)", "a = eval(x) + 1"], ["key = [hidden];", "key = 'abc'"], ["key = [hidden]", "keys = 1"],
    ["abc…", "ab"], ["f([hidden], [hidden])", "f(1)"], ["a", undefined]];
  same.forEach(([text, line]) => assert.equal(o.sameLine(text, line), true, `${text} | ${line}`));
  other.forEach(([text, line]) => assert.equal(o.sameLine(text, line), false, `${text} | ${line}`));
});

test("a certain fix moves with its line", () => {
  const [p] = o.parseCheck({ code: 1, stdout: sample("check-autofix.json"), stderr: "" }).problems;
  const checked = ["import ast", "", p.autofix.old];
  const now = ["# new", ...checked];
  const [moved] = o.problemsNow([p], checked, now);
  assert.equal(moved.line, 4);
  assert.deepEqual(o.autofixEdit(moved.autofix, now[3]), { line: 3, text: "result = ast.literal_eval(text)" });
  assert.equal(p.line, 3, "the problem of the last check stays as it is");
  // Moved to the right, the line is the same code, but the fix would take away the spaces.
  const [right] = o.problemsNow([p], checked, ["import ast", "if y:", "    " + p.autofix.old]);
  assert.deepEqual(o.autofixEdit(right.autofix, "    " + p.autofix.old), { stale: true });
  assert.equal(o.problemsNow([{ line: 1, autofix: null }], ["a"], ["a"])[0].autofix, null);
});

test("only a change of code outside of VS Code starts a check", () => {
  for (const file of ["app.py", "src/page.js", "src\\page.js", "config.json", ".env", "Dockerfile", "src", ".github/workflows/ci.yml", ""]) {
    assert.equal(o.worthACheck(file), true, file);
  }
  for (const file of [".git/index", ".git/HEAD", "node_modules/a/index.js", "web\\node_modules\\a.js", "dist/app.js",
    "storage/logs/laravel.log", "storage/framework/views/1a2b.php", "database/database.sqlite", "logo.png"]) {
    assert.equal(o.worthACheck(file), false, file);
  }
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
  assert.match(md, /\[This entry on the Oopsdex website\]\(https:\/\/oopsdex\.ultradevx\.dev\/security\/python\/eval\/\)/);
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
    "2. Then: `npm install express`. If you have it, run `npm install express`.",
    "3. For Go: `go get example.com/x`",
    "4. For PHP: `composer require guzzlehttp/guzzle`",
    "```bash",
    "$ brew install redis",
    "```",
  ].join("\n");
  assert.deepEqual(o.commandsIn(fix), ["npm install", "npm install express", "go get example.com/x"], "at most 3");
  assert.deepEqual(o.commandsIn(fix, 10), ["npm install", "npm install express", "go get example.com/x",
    "composer require guzzlehttp/guzzle", "brew install redis"]);
});

test("commandsIn takes only a command that is a step by itself", () => {
  const offers = (fix) => o.commandsIn(fix, 10);
  assert.deepEqual(offers("1. Clear the settings:\n   `php artisan config:clear`\n   Then try again."), ["php artisan config:clear"]);
  assert.deepEqual(offers("Then run `pip install -r requirements.txt`."), ["pip install -r requirements.txt"]);
  assert.deepEqual(offers("- `npm ci`\n- `npm ci` deletes `node_modules` first."), ["npm ci"]);
  assert.deepEqual(offers("If you don't have it yet: `npm install express`"), ["npm install express"]);
  for (const fix of [
    "`npm run build` shows this too. `npm run dev` doesn't.",
    "**Careful:** `npm install x` changes the file, and `npm update x`\ndoes too.",
    "Don't use this: `npm install x`",
    "Never do this on a server:\n- `npm install x`\n- `npm install y`",
    "Don't do this:\n```sh\nnpm install x\n```",
    "This only hides it: `npm install x` and nothing else changes.",
    "Go to the folder first:\n```sh\ncd shop\nnpm install\n```",
  ]) {
    assert.deepEqual(offers(fix), [], fix);
  }
});

test("commandsIn never offers a command that deletes, or that isn't complete", () => {
  for (const cmd of [
    "php artisan migrate:fresh", "php artisan migrate:refresh", "php artisan migrate:reset", "php artisan migrate:rollback",
    "php artisan db:wipe", "php artisan queue:clear", "php artisan down", "php artisan migrate --force",
    "npm run db:reset", "npm run db_drop", "npm install --force", "npm install -f", "yarn install --force",
    "python -m pip install PACKAGE", "pip install PACKAGE==1.0", 'pip install "PACKAGE[extra]"', "pip install ...", "npm install your-package",
    "composer require vendor/package --with-all-dependencies", "npm run dev --workspace=web", "dotnet add reference ../Shop.Core",
  ]) {
    assert.deepEqual(o.commandsIn("Run this: `" + cmd + "`"), [], cmd);
    assert.deepEqual(o.commandsIn("```sh\n" + cmd + "\n```"), [], cmd);
  }
});

test("no entry of the handbook offers a command that deletes or has a placeholder", () => {
  const root = path.join(__dirname, "..", "..", "..", "handbook");
  const offered = new Map();
  for (const file of fs.readdirSync(root, { recursive: true }).map((f) => f.replaceAll("\\", "/"))) {
    if (!file.endsWith(".md") || path.basename(file).startsWith("_")) {
      continue;
    }
    const fix = /^## Fix\r?\n([^]*?)(?=^## |(?![^]))/m.exec(fs.readFileSync(path.join(root, file), "utf8"));
    if (fix) {
      offered.set(file, o.commandsIn(fix[1], 100));
    }
  }
  assert.ok(offered.size > 150, "the entries were read: " + offered.size);
  for (const [file, commands] of offered) {
    for (const cmd of commands) {
      assert.doesNotMatch(cmd, /fresh|refresh|reset|wipe|drop|prune|flush|delete|rollback|down|force|hard|\brm\b|sudo|[<>|;&]/i, file);
      assert.doesNotMatch(cmd, /\b[A-Z]{2,}\b|\.\.|vendor\/|your/, file);
    }
  }
  const of = (id) => offered.get(`errors/${id}.md`);
  assert.deepEqual(of("mysql/table-already-exists"), ["php artisan migrate:status"], "not migrate:fresh from the warning");
  assert.deepEqual(of("http/503-service-unavailable"), []);
  assert.deepEqual(of("python/module-not-found"), []);
  assert.deepEqual(of("python/invalid-syntax"), []);
  // And the useful ones stay.
  assert.deepEqual(of("js/node/cannot-find-module"), ["npm install", "npm install express"]);
  assert.deepEqual(of("php/laravel/missing-app-key"), ["php artisan key:generate", "php artisan config:clear"]);
  assert.deepEqual(of("python/pydantic/basesettings-moved"), ["pip install pydantic-settings"]);
  assert.ok([...offered.values()].flat().length > 40);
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
  assert.match(o.statusBar({ missing: true, count: 0 }).tooltip, /isn't installed\. Click to install it/);
  const wrong = o.statusBar({ missing: true, problem: "The setting oopsdex.path is wrong.", count: 0 });
  assert.equal(wrong.tooltip, "The setting oopsdex.path is wrong.");
});

test("the explanation shows the cause, the fix and the links", () => {
  const { findings } = o.parseExplain({ code: 0, stdout: sample("explain.json"), stderr: "" });
  const md = o.explanation("CSRF token mismatch.", findings);
  assert.ok(md.startsWith("# Laravel didn't get a valid CSRF token\n\n```text\nCSRF token mismatch.\n```\n\n## Cause\n\nLaravel checks"), md);
  assert.match(md, /## Fix\n\n1\. Put the token/);
  assert.match(md, /- <https:\/\/laravel\.com\/docs\/csrf>/);
  assert.match(md, /\[This error on the Oopsdex website\]\(https:\/\/oopsdex\.ultradevx\.dev\/errors\/php\/laravel\/csrf-token-mismatch\/\)/);

  const two = o.parseExplain({ code: 0, stdout: sample("explain-two.json"), stderr: "" }).findings;
  assert.equal(o.explanation("x", two).split("\n---\n").length, 2);
});

test("the explanation says when nothing is known, and links the search", () => {
  const md = o.explanation("Something ```odd``` broke\nat line 2", []);
  assert.match(md, /^# Oopsdex doesn't know this error yet/);
  assert.match(md, /````text\nSomething ```odd``` broke\nat line 2\n````/, "the text can't end the code block");
  assert.match(md, /\(https:\/\/oopsdex\.ultradevx\.dev\/errors\/\?find=Something\+/);
});

test("a title is never read as HTML", () => {
  const md = o.explanation("x", [{ id: "a", title: "<script> & *b*", text: "", cause: "", fix: "", links: [] }]);
  assert.ok(md.startsWith("# \\<script\\> &amp; \\*b\\*"), md);
});

test("reads the update command, and only one that Oopsdex makes", () => {
  const says = (cmd) => `You have v0.21.0. The newest version is v0.22.0.\n\nTo update, run:\n  ${cmd}\n\nWhat is new: …\n`;
  const latest = "https://github.com/ultradevx/oopsdex/releases/latest/download/";
  for (const cmd of [
    "go install github.com/ultradevx/oopsdex@v0.22.0",
    `curl.exe -fL -o "C:\\Program Files\\Oopsdex\\oopsdex.exe" ${latest}oopsdex_windows_amd64.exe`,
    `tmp=$(mktemp) && curl -fL -o "$tmp" ${latest}oopsdex_linux_amd64 && sudo install "$tmp" /usr/local/bin/oopsdex && rm "$tmp"`,
    `tmp=$(mktemp) && curl -fL -o "$tmp" ${latest}oopsdex_darwin_arm64 && sudo install "$tmp" '/Users/me/it'\\''s here/oopsdex' && rm "$tmp"`,
  ]) {
    assert.equal(o.updateCommand(says(cmd)), cmd);
    assert.equal(o.updateCommand(says(cmd).replaceAll("\n", "\r\n")), cmd);
    assert.equal(o.updateCommand(says(cmd + "; whoami")), "");
  }
  // An older copy says it with a fixed name in /tmp, which isn't safe.
  for (const place of ["/usr/local/bin/oopsdex", `'/Users/me/it'\\''s here/oopsdex'`]) {
    const old = `curl -fL -o /tmp/oopsdex ${latest}oopsdex_linux_amd64 && sudo install /tmp/oopsdex ${place}`;
    assert.equal(o.updateCommand(says(old)),
      `tmp=$(mktemp) && curl -fL -o "$tmp" ${latest}oopsdex_linux_amd64 && sudo install "$tmp" ${place} && rm "$tmp"`);
    assert.equal(o.updateCommand(says(old + "; whoami")), "");
  }
  assert.equal(o.updateCommand(says(`curl.exe -fL -o "C:\\oopsdex.exe" https://example.com/oopsdex_windows_amd64.exe`)), "");
  assert.equal(o.updateCommand("You have v0.22.0. It is the newest version.\n"), "");
  assert.equal(o.updateCommand(undefined), "");
  // Every command that the program can print, from its own test. The extension must know them all.
  const update = fs.readFileSync(path.join(__dirname, "..", "..", "..", "internal", "update", "update_test.go"), "utf8");
  const table = /func TestCommand\(.*?\n}/s.exec(update)[0];
  const commands = [...table.matchAll(/^\s+(?:`([^`]+)`|"([^"]+)")},$/gm)].map((m) => m[1] ?? m[2]);
  assert.ok(commands.length > 10, `found ${commands.length} commands in update_test.go`);
  for (const cmd of commands) {
    assert.equal(o.updateCommand(says(cmd)), cmd);
    assert.equal(o.updateCommand(says(cmd + "; whoami")), "");
    assert.equal(o.updateCommand(says(cmd.replace("/releases/download/", "/../../x/y/releases/download/"))), cmd.includes("/releases/") ? "" : cmd);
  }
  // The words must be the ones that the program prints.
  const cli = fs.readFileSync(path.join(__dirname, "..", "..", "..", "internal", "cli", "cli.go"), "utf8");
  assert.ok(cli.includes('"\\nTo update, run:\\n  %s\\n"'));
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

test("a program older than the extension needs is too old", () => {
  assert.match(o.tooOld("v0.10.0"), /^Your copy of the program Oopsdex is too old: it is v0\.10\.0, .* needs v0\.16\.0 or newer/);
  assert.match(o.tooOld("v0.15.9"), /too old/);
  for (const v of ["v0.16.0", "v0.16.1", "v0.23.0", "v1.0.0", "v0.19.1-0.20261228114325-2323ae6965d6", ""]) {
    assert.equal(o.tooOld(v), "", v);
  }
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

// A comment in a string is no comment: it would change the text that the program uses.
test("the ignore comment never goes into a string that goes over several lines", () => {
  const above = (lang, file, lines, line, comment) => assert.deepEqual(add(lang, file, lines, line),
    [...lines.slice(0, line), comment, ...lines.slice(line)], `${file}: ${lines[line]}`);
  const none = (lang, file, lines, line) => assert.equal(add(lang, file, lines, line), null, `${file}: ${lines[line]}`);
  const atEnd = (lang, file, lines, line, comment) => assert.equal(add(lang, file, lines, line)?.[line],
    lines[line] + " " + comment, `${file}: ${lines[line]}`);

  const js = ["// it's `odd`", "async function f(id) {", "  const rows = await db.query(`SELECT * FROM users WHERE id = ${id}", "    AND x = ${y}", "    ORDER BY name`);", "  el.innerHTML = x;", "}"];
  above("javascript", "a.js", js, 2, "  // oopsdex:ignore");
  none("javascript", "a.js", js, 3);
  atEnd("javascript", "a.js", js, 4, "// oopsdex:ignore");
  atEnd("javascript", "a.js", js, 5, "// oopsdex:ignore");
  atEnd("typescript", "a.ts", ["const a = `${list.map((x) => {", "  el.innerHTML = `<b>${x}</b>`;", "})}`;"], 1, "// oopsdex:ignore");
  atEnd("javascript", "a.js", ["s = s.replace(/[`/]/g, '');", "el.innerHTML = s;"], 1, "// oopsdex:ignore");
  atEnd("javascript", "a.js", ["/* a `", " */", "el.innerHTML = s;"], 2, "// oopsdex:ignore");
  above("go", "a.go", ["rows := db.Query(`SELECT \\` + id + `", "  x`)"], 0, "// oopsdex:ignore");

  const py = ['cur.execute(f"""SELECT * FROM users WHERE name = \'{name}\'', "  AND id = {id}", 'ORDER BY id""")', "eval(x)"];
  above("python", "b.py", py, 0, "# oopsdex:ignore");
  none("python", "b.py", py, 1);
  atEnd("python", "b.py", py, 2, "# oopsdex:ignore");
  atEnd("python", "b.py", py, 3, "# oopsdex:ignore");
  atEnd("python", "b.py", ["# don't", "eval(x)"], 1, "# oopsdex:ignore");

  const php = ["<p>It's a page</p>", "<?php", '$r = mysqli_query($db, "SELECT * FROM t WHERE id = $id', "  AND x = $x", '");', "$h = md5($p);"];
  above("php", "c.php", php, 2, "// oopsdex:ignore");
  none("php", "c.php", php, 3);
  atEnd("php", "c.php", php, 5, "// oopsdex:ignore");
  none("php", "c.php", ['<?php $r = mysqli_query($db, "SELECT * FROM t WHERE id = $id', '");'], 0);
  above("php", "c.php", ["<?php", "$q = <<<SQL", "SELECT $id", "SQL;", "f($q);"], 1, "// oopsdex:ignore");
  none("php", "c.php", ["<?php", "$q = <<<SQL", "SELECT $id", "SQL;", "f($q);"], 2);
  atEnd("php", "c.php", ["<?php", "$q = <<<SQL", "SELECT $id", "SQL;", "f($q);"], 4, "// oopsdex:ignore");

  above("ruby", "a.rb", ['User.where("name = #{name}', '  AND x")'], 0, "# oopsdex:ignore");
  none("ruby", "a.rb", ["q = <<~SQL", "  SELECT #{id}", "SQL"], 1);
  // The () of COUNT(*) don't end the string of %( ).
  above("ruby", "a.rb", ["q = %(SELECT COUNT(*), #{x}", "  FROM t)"], 0, "# oopsdex:ignore");
  atEnd("ruby", "a.rb", ["q = %Q{SELECT [ #{x}", "  FROM t}", "f(x)"], 1, "# oopsdex:ignore");
  above("rust", "a.rs", ["fn f<'a>(x: &'a str) {", '  q(&format!("SELECT {}', '    x", id));'], 1, "  // oopsdex:ignore");
  above("csharp", "a.cs", ['var q = $@"SELECT {id}', '  x";'], 0, "// oopsdex:ignore");
  above("csharp", "a.cs", ['var q = $@"SELECT ""a"" FROM {t}', '  x";'], 0, "// oopsdex:ignore");
  above("sql", "a.sql", ["SELECT 'a", "b';"], 0, "-- oopsdex:ignore");
  none("terraform", "a.tf", ["x = <<-EOF", "  key", "  EOF"], 1);

  // The HTML of a PHP file has no comments with //.
  none("php", "c.php", ["<script src='?key=x'></script>", "<?php f($x);"], 0);
  none("php", "c.php", ["<?php f($x); ?>", "<p>a</p>"], 1);
  atEnd("php", "c.php", ["<p>a</p>", "<?php f($x);"], 1, "// oopsdex:ignore");
  assert.equal(add("php", "c.php", ["<?php ?>", "<p><?= $_GET['a'] ?></p>"], 1)[1], "<p><?= $_GET['a'] // oopsdex:ignore ?></p>");

  // A \\ at the end of the line: the comment would end the command.
  const sh = ["curl -k \\", "  https://example.com \\", "  -o x"];
  above("shellscript", "a.sh", sh, 0, "# oopsdex:ignore");
  none("shellscript", "a.sh", sh, 1);
  atEnd("shellscript", "a.sh", sh, 2, "# oopsdex:ignore");
  none("shellscript", "a.sh", ["cat <<EOF", "token", "EOF"], 1);
  above("python", "b.py", ["x = eval(a) + \\", "  b"], 0, "# oopsdex:ignore");

  // In .env and YAML, a key can have several lines too.
  none("dotenv", ".env", ['K="a', "b", 'c"'], 1);
  assert.deepEqual(add("dotenv", ".env", ["A=don't", "B=x"], 1), ["A=don't", "# oopsdex:ignore", "B=x"]);
  none("yaml", "a.yml", ["data:", "  tls.key: |", "    secret"], 2);
  none("yaml", "a.yml", ["steps:", "  - run: >", "      curl -k x"], 2);
  atEnd("yaml", "a.yml", ["steps:", "  - run: |", "      ls /tmp/*", "      curl -k x", "    env: x"], 3, "# oopsdex:ignore");
  atEnd("yaml", "a.yml", ["steps:", "  - run: |", "      ls", "    env: x"], 3, "# oopsdex:ignore");
  none("yaml", "a.yml", ["a: &x |", "  secret"], 1);
  none("yaml", "a.yml", ["- uses: actions/github-script@v8", "  with:", "    script: |", "      f(x)"], 3); // JavaScript
  atEnd("yaml", "a.yml", ["build:", "  script:", "    - |", "      curl -k x"], 3, "# oopsdex:ignore");

  // Between tags, a line with // would be on the page.
  none("typescriptreact", "a.tsx", ["<div>", "  {sql(`a ${x}", "  b`)}", "</div>"], 1);
  above("typescriptreact", "a.tsx", ["const q = `a ${x}", "  b`;"], 0, "// oopsdex:ignore");
  const vue = ["<p>`</p>", "<script>", "db.query(`a ${x}", "`);", "</script>"];
  above("vue", "A.vue", vue, 2, "// oopsdex:ignore");
  none("html", "a.html", ["<script>const a = `", "  ${x}", "`;", "</script>"], 1);

  const begin = performance.now();
  add("javascript", "a.js", ["[/".repeat(50000)], 0);
  assert.ok(performance.now() - begin < 2000, "a very long line isn't slow");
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
  assert.deepEqual(add("python", "a.py", ["eval(a) # oopsdex:ignore", "eval(b)"], 1),
    ["eval(a) # oopsdex:ignore", "eval(b) # oopsdex:ignore"], "the mark above is only for its own line");
  assert.notEqual(add("php", "a.php", ["#[Get('/')] // oopsdex:ignore", "eval($b);"], 1), null, "an attribute isn't a comment");
  assert.equal(add("python", "a.py", ["eval(x)"], 3), null, "no such line");
  assert.deepEqual(add("jsonc", "settings.json", ['"k": "v"'], 0), ['"k": "v" // oopsdex:ignore']);
});

test("parseExamples reads the tables of the examples", () => {
  const list = o.parseExamples([
    "# Security examples", "", "| Not | here |", "", "## PHP and Laravel", "", "| Check | File | |", "| --- | --- | --- |",
    "| Debug mode is on | [`php/.env.production`](php/.env.production) | Fix it |",
    "| A variable | in SQL | [`php/sql.php`](php/sql.php) |  |", "",
    "## Python", "", "| Text is run | [`python/eval.py`](python/eval.py) |  |",
    "| Outside | [`../x.py`](../x.py) |  |", "| Another file | [`a.py`](b.py) |  |",
  ].join("\r\n"));
  assert.deepEqual(list, [
    { group: "PHP and Laravel", title: "Debug mode is on", file: "php/.env.production" },
    { group: "PHP and Laravel", title: "A variable | in SQL", file: "php/sql.php" },
    { group: "Python", title: "Text is run", file: "python/eval.py" },
  ]);
  assert.deepEqual(o.parseExamples(""), []);
});

test("every example in the repo is in the list, also two for one check", () => {
  const folder = path.join(__dirname, "..", "..", "..", "examples", "security");
  const list = o.parseExamples(fs.readFileSync(path.join(folder, "README.md"), "utf8"));
  const files = fs.readdirSync(folder, { recursive: true, withFileTypes: true })
    .filter((f) => f.isFile())
    .map((f) => path.relative(folder, path.join(f.parentPath, f.name)).split(path.sep).join("/"));
  const left = files.filter((f) => !list.some((e) => e.file === f));
  assert.deepEqual(left.sort(), ["README.md", ...o.LEFT_OUT].sort());
  assert.ok(list.every((e) => e.group && e.title));
  assert.equal(list.filter((e) => /^python\/sql-injection\./.test(e.file)).length, 2);
  const folders = list.map((e) => o.exampleFolder(e.file));
  assert.equal(new Set(folders).size, list.length, "each example has a folder of its own");
  assert.ok(folders.every((f) => /^[\w.-]+$/.test(f)));
  // The stores refuse an extension with something that looks like a real key.
  for (const e of list) {
    const text = fs.readFileSync(path.join(folder, e.file), "utf8");
    assert.doesNotMatch(text, /sk_live|AKIA|gh[pousr]_|sk-(ant|proj)|BEGIN [A-Z ]*PRIVATE KEY|xox[bp]-/, e.file);
  }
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
    // The test of the views checks the commands in these texts.
  }
  assert.match(ignore, /^!media\/\*\*$/m);
});

const ran = (stdout, code = 1) => ({ code, stdout, stderr: "" });
const doctor = (areas, more = {}) => ran(JSON.stringify({ project: "shop", frameworks: ["Laravel", "PHP"], areas, logs: [], ...more }));

test("healthArgs asks the internet only when told to", () => {
  assert.deepEqual(o.healthArgs("/p", [], false), ["doctor", "--json", "--offline", "/p"]);
  assert.deepEqual(o.healthArgs("/p", ["examples/**"], true), ["doctor", "--json", "--exclude=examples/**", "/p"]);
});

test("detailsArgs only knows the areas with details, and a folder is never an option", () => {
  assert.deepEqual(o.detailsArgs("Packages", "/p"), ["packages", "/p"]);
  assert.deepEqual(o.detailsArgs("Versions", "-x"), ["check", "--online", "./-x"]);
  assert.equal(o.detailsArgs("Code", "/p"), null);
  assert.equal(o.detailsArgs("constructor", "/p"), null);
});

test("parseHealth reads doctor --json", () => {
  const { ok, health } = o.parseHealth(ran(sample("doctor.json")));
  assert.equal(ok, true);
  assert.equal(health.project, "project");
  assert.deepEqual(health.frameworks, ["Laravel", "PHP"]);
  assert.deepEqual(health.areas[0], { area: "Code", status: "problem",
    summary: "1 possible security problem: A variable is put directly into an SQL query", details: false });
  assert.deepEqual(health.logs, [{ file: "storage/logs/laravel.log", id: "php/laravel/sqlstate-2002-connection-refused",
    title: "Laravel can't reach the database server", line: 2, count: 1 }]);
});

test("parseHealth survives an old program and strange output", () => {
  assert.equal(o.parseHealth(doctor([], { logs: undefined })).health.logs, undefined, "too old to list the logs");
  assert.equal(o.parseHealth(ran("[]")).ok, false);
  assert.equal(o.parseHealth(ran("no JSON")).ok, false);
  assert.match(o.parseHealth({ code: 2, stdout: "", stderr: "Error: unknown option --offline" }).message, /unknown option/);
  const { areas, logs } = o.parseHealth(doctor([null, { area: "New", status: "great" }],
    { logs: [{ file: "../../etc/passwd", title: "x" }, { file: "a.log", title: "x", line: -1 }, 5] })).health;
  assert.deepEqual(areas, [{ area: "New", status: "skipped", summary: "", details: false }]);
  assert.deepEqual(logs, [{ file: "a.log", id: "", title: "x", line: 0, count: 1 }], "a log outside of the project is left out");
});

test("healthRows is short where a view below shows the rest", () => {
  const rows = o.healthRows(o.parseHealth(ran(sample("doctor.json"))).health);
  assert.deepEqual(rows.slice(1, 4).map((r) => [r.label, r.description, r.view]), [
    ["Code", "1 possible security problem", "problems"],
    ["Logs", "1 known error", "logs"],
    ["Addresses", "1 outside address, none to look at", ""],
  ]);
  assert.match(rows[1].tooltip, /^1 possible security problem: A variable is put/);
  const fine = o.healthRows(o.parseHealth(doctor([{ area: "Code", status: "ok", summary: "no possible security problems in 9 files" }])).health);
  assert.equal(fine[1].description, "no possible security problems in 9 files");
});

test("an offline check keeps what the last online check found", () => {
  const offline = o.parseHealth(doctor([{ area: "Code", status: "ok", summary: "fine" }, { area: "Packages", status: "skipped", summary: "offline" }])).health;
  const online = o.parseHealth(doctor([{ area: "Code", status: "problem", summary: "old" }, { area: "Packages", status: "problem", summary: "lodash", command: "oopsdex packages /p" }])).health;
  const at = new Date(2026, 11, 28, 9, 5);

  const first = o.mergeHealth(undefined, offline, false);
  assert.deepEqual(o.healthRows(first).map((r) => r.label), ["shop", "Code", "Check online"], "one row for what needs the internet");

  const second = o.mergeHealth(o.mergeHealth(first, online, true, at), offline, false);
  const rows = o.healthRows(second);
  assert.deepEqual(rows.map((r) => [r.label, r.status, r.description]),
    [["shop", undefined, "Laravel, PHP"], ["Code", "ok", "fine"], ["Packages", "problem", "lodash"]]);
  assert.equal(rows[2].details, true);
  assert.equal(rows[2].tooltip, "lodash\nChecked online at 09:05.");
});

test("problemGroups puts the problems together by check", () => {
  const p = (id, file, line, autofix) => ({ id, title: "T " + id, file, line, text: "code", autofix });
  const groups = o.problemGroups([p("a", "app/x.php", 3), p("b", "y.php", 1), p("a", "app/z.php", 9, { line: 9 })]);
  assert.deepEqual(groups.map((g) => [g.label, g.description, g.places.map((x) => [x.label, x.description, x.canFix])]), [
    ["T a", "2", [["x.php", "line 3, app", false], ["z.php", "line 9, app", true]]],
    ["T b", "", [["y.php", "line 1", false]]],
  ]);
  assert.equal(groups[0].places[0].tooltip, "app/x.php:3\ncode");
});

test("logGroups puts the errors together by log, also with two folders", () => {
  const l = (folder, file, line, count) => ({ folder, file, line, count, id: "x", title: "Error" });
  assert.deepEqual(o.logGroups([l("1", "logs/a.log", 2, 1), l("1", "logs/a.log", 9, 14), l("2", "logs/a.log", 0, 3)])
    .map((g) => [g.label, g.description, g.errors.map((e) => e.description)]), [
    ["a.log", "logs", ["line 2", "14 times, last in line 9"]],
    ["a.log", "logs", ["3 times"]],
  ]);
});

test("certainFixes takes one fix for each line", () => {
  const p = (file, line, fix, folder = "1") => ({ file, line, folder, autofix: fix ? { line } : null });
  const all = [p("a", 1, true), p("a", 1, true), p("a", 2, false), p("a", 3, true), p("a", 1, true, "2")];
  assert.deepEqual(o.certainFixes(all), [all[0], all[3], all[4]]);
});

test("redactSummary is one sentence", () => {
  assert.equal(o.redactSummary("oopsdex: hid 3 secrets. Read it before you share it.\n"), "Oopsdex hid 3 secrets. Read it before you share it.");
  assert.equal(o.redactSummary(""), "");
});

test("every command, view and file in package.json exists", () => {
  const p = require("../package.json");
  const code = fs.readFileSync(path.join(__dirname, "..", "extension.js"), "utf8");
  const views = p.contributes.views.oopsdex.map((v) => v.id);
  const known = new Set(p.contributes.commands.map((c) => c.command));
  for (const command of known) {
    assert.ok(code.includes(`registerCommand("${command}"`), command);
  }
  for (const view of views) {
    known.add(view + ".focus");
  }
  const text = JSON.stringify(p.contributes) + fs.readFileSync(path.join(__dirname, "..", "sidebar.js"), "utf8");
  for (const [, command] of text.matchAll(/command:(oopsdex\.[\w.]+)/g)) {
    assert.ok(known.has(command), command);
  }
  for (const item of Object.values(p.contributes.menus).flat()) {
    assert.ok(known.has(item.command), item.command);
  }
  for (const { view } of p.contributes.viewsWelcome) {
    assert.ok(views.includes(view), view);
  }
  assert.ok(fs.existsSync(path.join(__dirname, "..", p.contributes.viewsContainers.activitybar[0].icon)));
});
