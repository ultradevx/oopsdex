// Runs inside VS Code, started by run.js. The open folder is a copy of test/project.
"use strict";

const assert = require("node:assert/strict");
const childProcess = require("node:child_process");
const fs = require("node:fs");
const path = require("node:path");
const vscode = require("vscode");

// waitFor asks until the answer isn't empty, at most for 60 seconds.
async function waitFor(what, ask) {
  for (let i = 0; i < 240; i++) {
    const answer = await ask();
    if (answer) {
      return answer;
    }
    await new Promise((resolve) => setTimeout(resolve, 250));
  }
  throw new Error("Waited too long for " + what);
}

function oopsdexProblems(uri) {
  return vscode.languages.getDiagnostics(uri).filter((d) => d.source === "Oopsdex");
}

// api is what the extension gives to the tests only: VS Code has no API to read the status
// bar or the decorations.
async function api() {
  const ext = vscode.extensions.getExtension("ultradevx.oopsdex");
  const exports = await ext.activate();
  assert.ok(exports && exports.showCheck, "the extension runs in test mode");
  return exports;
}

function hoverText(hovers) {
  return hovers.flatMap((h) => h.contents).map((c) => (typeof c === "string" ? c : c.value)).join("\n");
}

// find returns the row with this label in the view on the left, also below other rows.
function find(rows, label) {
  for (const r of rows) {
    const found = r.label === label ? r : find(r.children, label);
    if (found) {
      return found;
    }
  }
  return undefined;
}

// withPath runs something while only these folders are in the PATH. On Windows, the name can
// be "Path".
async function withPath(folders, run) {
  const key = Object.keys(process.env).find((k) => k.toUpperCase() === "PATH") || "PATH";
  const before = process.env[key];
  process.env[key] = folders;
  try {
    await run();
  } finally {
    process.env[key] = before;
  }
}

const tests = [
  ["the view on the left shows the health, the problems and the errors in the logs", async () => {
    const [folder] = vscode.workspace.workspaceFolders;
    const ext = await api();
    await vscode.commands.executeCommand("oopsdex.health.focus"); // before that, nobody needs oopsdex doctor
    let view = await waitFor("the health and the problems", () => {
      const s = ext.sidebar();
      return s.health.length > 0 && s.problems.length > 0 && s;
    });
    assert.equal(find(view.health, "Code").description, "1 possible security problem");
    assert.equal(find(view.health, "Code").command, "oopsdex.problems.focus");
    assert.equal(find(view.health, "Logs").description, "1 known error");
    assert.equal(find(view.health, "Check online").command, "oopsdex.checkOnline", "nothing asks the internet by itself");
    assert.equal(find(view.health, "Packages"), undefined);
    assert.equal(view.badge, 1);

    // A click on a problem opens its line.
    const place = find(view.problems, "app.py");
    assert.equal(place.description, "line 4");
    assert.equal(place.context, "place", "no Fix it without a certain fix");
    await vscode.commands.executeCommand(place.command, place.row);
    const editor = await waitFor("app.py", () => vscode.window.activeTextEditor?.document.fileName.endsWith("app.py") && vscode.window.activeTextEditor);
    assert.equal(editor.selection.active.line, 3);

    // A click on an error opens the log at its line, and the fix beside it.
    const error = find(view.logs, "Laravel can't reach the database server");
    assert.equal(error.description, "line 2");
    const md = await vscode.commands.executeCommand(error.command, error.row);
    assert.match(md, /^# Laravel can't reach the database server/);
    const log = vscode.window.visibleTextEditors.find((e) => e.document.fileName.endsWith("laravel.log"));
    assert.ok(log, "the log is open");
    assert.equal(log.selection.active.line, 1);

    // The details of an area are what the program prints.
    const text = await vscode.commands.executeCommand("oopsdex.showDetails", { data: { area: "Addresses", folder: { uri: folder.uri } } });
    assert.match(text, /outside address/);
    await vscode.commands.executeCommand("workbench.action.closeAllEditors");
  }],

  ["shows the problem in app.py, and the quick fix marks the line", async () => {
    const [folder] = vscode.workspace.workspaceFolders;
    const uri = vscode.Uri.joinPath(folder.uri, "app.py");
    const [problem] = await waitFor("the problem in app.py", () => oopsdexProblems(uri).length && oopsdexProblems(uri));
    assert.equal(problem.range.start.line, 3);
    assert.equal(problem.severity, vscode.DiagnosticSeverity.Warning);
    assert.equal(problem.message, "Text is run as Python code");
    assert.equal(problem.code.value, "security/python/eval");
    assert.equal(problem.code.target.toString(true), "https://oopsdex.ultradevx.dev/security/python/eval/");

    const doc = await vscode.workspace.openTextDocument(uri);
    await vscode.window.showTextDocument(doc);

    // The hover shows the title, the risk and the fix as Markdown.
    const hovers = await vscode.commands.executeCommand("vscode.executeHoverProvider", uri, problem.range.start);
    const hover = hoverText(hovers);
    assert.match(hover, /\*\*Text is run as Python code\*\*/);
    assert.match(hover, /\*\*Risk:\*\* Whoever controls the text/);
    assert.match(hover, /\*\*Fix:\*\*\n\n1\. To read data, use `json\.loads\(text\)`/);
    assert.match(hover, /\[Open the page on the website\]\(https:\/\/oopsdex\.ultradevx\.dev\/security\/python\/eval\/\)/);

    // The short message at the end of the line, and the number in the status bar.
    const ext = await api();
    assert.deepEqual(ext.inlineMessages(uri), ["⚠ Text is run as Python code"]);
    await waitFor("the status bar", () => ext.status().text === "$(shield) Oopsdex: 1 problem");
    assert.equal(ext.status().command.command, "oopsdex.problems.focus");
    assert.match(ext.status().tooltip, /Last checked at \d\d:\d\d\./);

    const actions = await vscode.commands.executeCommand("vscode.executeCodeActionProvider", uri, problem.range);

    // "Show the full fix" opens the whole entry beside the code.
    const full = actions.find((a) => a.title === "Show the full fix");
    assert.ok(full && full.command, "Show the full fix: " + actions.map((a) => a.title).join(", "));
    const md = await vscode.commands.executeCommand(full.command.command, ...full.command.arguments);
    assert.ok(md.startsWith("# Text is run as Python code\n\n## Risk\n\n"), md);
    assert.match(md, /## Fix/);
    const shown = await vscode.workspace.openTextDocument(vscode.Uri.from({ scheme: "oopsdex", path: "/Explanation.md" }));
    // Another explanation can be open already. VS Code changes its text a moment later.
    await waitFor("the entry in the document", () => shown.getText() === md);
    await waitFor("the preview", () => vscode.window.tabGroups.all.flatMap((g) => g.tabs)
      .some((t) => t.label.includes("Explanation.md")));
    assert.ok(!actions.some((a) => a.title.startsWith("Fix it")), "no Fix it without a certain fix");

    const fix = actions.find((a) => a.title.includes("oopsdex:ignore"));
    assert.ok(fix, "a quick fix: " + actions.map((a) => a.title).join(", "));
    assert.ok(await vscode.workspace.applyEdit(fix.edit));
    assert.equal(doc.lineAt(3).text, 'result = eval(request.args["formula"]) # oopsdex:ignore');
    assert.ok(await doc.save());
    await waitFor("the problem to go away after the save", () => oopsdexProblems(uri).length === 0);
  }],

  ["the hints stay at their lines while somebody types, and follow changes outside of VS Code", async () => {
    const [folder] = vscode.workspace.workspaceFolders;
    const uri = vscode.Uri.joinPath(folder.uri, "moves.py");
    const ext = await api();
    // Nothing in VS Code saves this file, so only a look at the files can find it.
    fs.writeFileSync(uri.fsPath, 'import app\n\nanswer = eval(app.text)\n');
    await waitFor("the problem in a file from outside", () => oopsdexProblems(uri).length === 1);
    const doc = await vscode.workspace.openTextDocument(uri);
    const editor = await vscode.window.showTextDocument(doc);
    const lines = () => oopsdexProblems(uri).map((d) => d.range.start.line);
    assert.deepEqual(lines(), [2]);

    // A new line above: everything moves, and the comment goes to the right line.
    assert.ok(await editor.edit((e) => e.insert(new vscode.Position(0, 0), "# new\n")));
    await waitFor("the hint to move", () => lines()[0] === 3);
    assert.equal(doc.isDirty, true);
    assert.deepEqual(ext.inlineMessages(uri), ["⚠ Text is run as Python code"]);
    const hovers = await vscode.commands.executeCommand("vscode.executeHoverProvider", uri, new vscode.Position(3, 0));
    assert.match(hoverText(hovers), /Text is run as Python code/);
    const actions = await vscode.commands.executeCommand("vscode.executeCodeActionProvider", uri, oopsdexProblems(uri)[0].range);
    const mark = actions.find((a) => a.title.includes("oopsdex:ignore"));
    assert.equal(mark.edit.get(uri)[0].range.start.line, 3);

    // The line itself changes: no hint, until it is the old line again.
    assert.ok(await editor.edit((e) => e.replace(doc.lineAt(3).range, "answer = int(app.text)")));
    await waitFor("the hint to go away", () => lines().length === 0);
    assert.deepEqual(ext.inlineMessages(uri), []);
    await vscode.commands.executeCommand("workbench.action.files.revert");
    await waitFor("the hint to come back", () => lines()[0] === 2);

    // Like git checkout: the file changes on the disk, and nobody saves it here.
    fs.writeFileSync(uri.fsPath, 'import app\n\n\n\nanswer = eval(app.text)\n');
    await waitFor("the hint in the new file", () => lines()[0] === 4);
    await vscode.commands.executeCommand("workbench.action.closeActiveEditor");
    fs.rmSync(uri.fsPath);
    await waitFor("the problem to go away with its file", () => oopsdexProblems(uri).length === 0);
  }],

  ["the command checks the project", async () => {
    assert.equal(await vscode.commands.executeCommand("oopsdex.check"), 0);
    const ext = await api();
    assert.equal(ext.status().text, "$(shield) Oopsdex");
    assert.equal(ext.status().command.command, "oopsdex.check");
  }],

  ["Fix it replaces the line when the problem has a certain fix", async () => {
    const [folder] = vscode.workspace.workspaceFolders;
    const uri = vscode.Uri.joinPath(folder.uri, "fixit.py");
    const ext = await api();
    // The program doesn't give this fix yet, so the test shows a sample output of check.
    const sample = fs.readFileSync(path.join(__dirname, "..", "fixtures", "check-autofix.json"), "utf8");
    ext.showCheck(folder.uri, sample);
    const doc = await vscode.workspace.openTextDocument(uri);
    await vscode.window.showTextDocument(doc);
    const [problem] = oopsdexProblems(uri);
    assert.equal(problem.range.start.line, 2);
    assert.equal(ext.status().text, "$(shield) Oopsdex: 1 problem");

    let actions = await vscode.commands.executeCommand("vscode.executeCodeActionProvider", uri, problem.range);
    const fix = actions.find((a) => a.title === "Fix it: Use ast.literal_eval");
    assert.ok(fix, "Fix it: " + actions.map((a) => a.title).join(", "));
    assert.equal(fix.isPreferred, true);
    assert.ok(await vscode.workspace.applyEdit(fix.edit));
    assert.equal(doc.lineAt(2).text, "result = ast.literal_eval(text)");
    assert.equal(doc.lineAt(0).text, "import ast", "only that line changes");

    // Now the line isn't the one that was checked: no edit anymore.
    actions = await vscode.commands.executeCommand("vscode.executeCodeActionProvider", uri, problem.range);
    assert.ok(!actions.some((a) => a.title.startsWith("Fix it") && a.edit), actions.map((a) => a.title).join(", "));
    await vscode.commands.executeCommand("workbench.action.files.revert");
    assert.equal(await vscode.commands.executeCommand("oopsdex.check"), 0);
    assert.deepEqual(ext.inlineMessages(uri), []);
  }],

  ["Fix all changes the certain ones, and only those", async () => {
    const [folder] = vscode.workspace.workspaceFolders;
    const uri = vscode.Uri.joinPath(folder.uri, "fixit.py");
    const ext = await api();
    ext.showCheck(folder.uri, fs.readFileSync(path.join(__dirname, "..", "fixtures", "check-autofix.json"), "utf8"));
    assert.equal(find(ext.sidebar().problems, "fixit.py").context, "place fix");
    assert.equal(await ext.fixAll(), 1);
    const doc = await vscode.workspace.openTextDocument(uri);
    assert.equal(doc.lineAt(2).text, "result = ast.literal_eval(text)");
    await doc.save();
    await waitFor("the problem to go away", () => ext.sidebar().problems.length === 0 && ext.sidebar().badge === undefined);
    assert.equal(await ext.fixAll(), 0);
  }],

  ["hides the secrets of a log in a copy", async () => {
    const ext = await api();
    const text = await ext.redact({ input: "DB_PASSWORD=Winter2024 for ana.lopez@gmail.com\n" });
    assert.equal(text, "DB_PASSWORD=[hidden] for [email-1]\n");
    assert.equal(vscode.window.activeTextEditor.document.getText(), text);
    assert.equal(vscode.window.activeTextEditor.document.isUntitled, true);
    await vscode.commands.executeCommand("workbench.action.revertAndCloseActiveEditor");
  }],

  ["opens the sample, and shows its problem", async () => {
    assert.equal((await vscode.commands.executeCommand("oopsdex.openSample")).found, 1);
    const doc = vscode.window.activeTextEditor.document;
    assert.ok(doc.fileName.endsWith("app.py"), doc.fileName);
    const [problem] = await waitFor("the problem in the sample", () => oopsdexProblems(doc.uri).length && oopsdexProblems(doc.uri));
    assert.equal(doc.lineAt(problem.range.start.line).text.trim(), 'return str(eval(request.args["formula"]))');
    const hovers = await vscode.commands.executeCommand("vscode.executeHoverProvider", doc.uri, problem.range.start);
    assert.match(hoverText(hovers), /Text is run as Python code/);
    await vscode.commands.executeCommand("workbench.action.closeActiveEditor");
  }],

  ["opens an example from the list, and shows its problem", async () => {
    const open = async (file) => {
      assert.equal((await vscode.commands.executeCommand("oopsdex.openExample", file)).found, 1, file);
      const doc = vscode.window.activeTextEditor.document;
      assert.ok(doc.uri.path.endsWith("/" + file), doc.uri.path);
      const [problem] = await waitFor("the problem in " + file, () => oopsdexProblems(doc.uri).length && oopsdexProblems(doc.uri));
      return { doc, problem };
    };
    const { doc, problem } = await open("python/sql-injection.fastapi.py");
    assert.equal(problem.code.value, "security/python/sql-injection");
    // It is checked again after a save, like the sample.
    const edit = new vscode.WorkspaceEdit();
    edit.delete(doc.uri, doc.lineAt(problem.range.start.line).range);
    assert.ok(await vscode.workspace.applyEdit(edit));
    assert.ok(await doc.save());
    await waitFor("the problem to go away after the save", () => oopsdexProblems(doc.uri).length === 0);
    // A file with a name that starts with a dot, and one whose folder counts for the check.
    await open("php/laravel/debug-mode-in-production/.env.production");
    await open("php/laravel/debug-mode-on/config/app.php");
    await vscode.commands.executeCommand("workbench.action.closeAllEditors");
  }],

  ["explains a known error", async () => {
    const md = await vscode.commands.executeCommand("oopsdex.explain", "CSRF token mismatch.");
    assert.ok(md.startsWith("# Laravel didn't get a valid CSRF token\n"), md);
    assert.match(md, /## Cause/);
    assert.match(md, /## Fix/);
    // VS Code updates the open document a moment after the change, so wait for the new text.
    const doc = await vscode.workspace.openTextDocument(vscode.Uri.from({ scheme: "oopsdex", path: "/Explanation.md" }));
    await waitFor("the new explanation in the document", () => doc.getText() === md);
  }],

  ["explains the error selected in the terminal, and puts the clipboard back", async () => {
    const terminal = vscode.window.createTerminal({ name: "Oopsdex test" });
    terminal.show();
    terminal.sendText("echo 'CSRF token mismatch.'", true);
    // Wait until the terminal shows the text: select all of it and copy it.
    await waitFor("the text in the terminal", async () => {
      await vscode.commands.executeCommand("workbench.action.terminal.selectAll");
      await vscode.commands.executeCommand("workbench.action.terminal.copySelection");
      return (await vscode.env.clipboard.readText()).includes("CSRF token mismatch.");
    });
    await vscode.env.clipboard.writeText("what was in the clipboard");
    await vscode.commands.executeCommand("workbench.action.terminal.selectAll");
    const md = await vscode.commands.executeCommand("oopsdex.explainTerminal");
    assert.ok(md && md.startsWith("# Laravel didn't get a valid CSRF token\n"), md);
    assert.equal(await vscode.env.clipboard.readText(), "what was in the clipboard");
    terminal.dispose();
  }],

  ["installs the program from the newest release, and uses it", async () => {
    const { downloaded, findProgram } = await api();
    const file = downloaded();
    assert.ok(path.isAbsolute(file), `a folder for the download: "${file}"`);
    await withPath("", async () => {
      assert.equal(findProgram(), "");
      await vscode.commands.executeCommand("oopsdex.install");
      assert.ok(fs.existsSync(file), "the program is there");
      assert.equal(findProgram(), file);
      assert.match(childProcess.execFileSync(file, ["version"], { encoding: "utf8" }), /^oopsdex v\d/);
    });
    fs.rmSync(file);
  }],

  ["puts the update of a copy that the user installed into the terminal", async () => {
    const old = process.env.OOPSDEX_OLD; // the folder of a copy that says it is v0.1.0
    assert.ok(old, "OOPSDEX_OLD is set");
    await withPath(old, () => vscode.commands.executeCommand("oopsdex.update"));
    const terminal = await waitFor("the terminal", () => vscode.window.terminals.find((t) => t.name === "Oopsdex update"));
    terminal.show();
    await waitFor("the command in the terminal", async () => {
      await vscode.commands.executeCommand("workbench.action.terminal.selectAll");
      await vscode.commands.executeCommand("workbench.action.terminal.copySelection");
      return /releases\/download\/v[\d.]+\/oopsdex_|oopsdexupdate--install/.test((await vscode.env.clipboard.readText()).replace(/\s+/g, ""));
    });
    terminal.dispose();
  }],

  ["says when an error is unknown", async () => {
    const md = await vscode.commands.executeCommand("oopsdex.explain", "a message that no handbook has, 4711");
    assert.match(md, /^# Oopsdex doesn't know this error yet/);
    assert.match(md, /errors\/\?find=a\+message/);
  }],
];

async function run() {
  for (const [name, fn] of tests) {
    console.log("- " + name);
    await fn();
  }
  console.log(`All ${tests.length} tests passed.`);
}

module.exports = { run };
