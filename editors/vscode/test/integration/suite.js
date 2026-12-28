// Runs inside VS Code, started by run.js. The open folder is a copy of test/project.
"use strict";

const assert = require("node:assert/strict");
const vscode = require("vscode");

// waitFor asks until the answer isn't empty, at most for 60 seconds.
async function waitFor(what, ask) {
  for (let i = 0; i < 240; i++) {
    const answer = ask();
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

const tests = [
  ["shows the problem in app.py, and the quick fix marks the line", async () => {
    const [folder] = vscode.workspace.workspaceFolders;
    const uri = vscode.Uri.joinPath(folder.uri, "app.py");
    const [problem] = await waitFor("the problem in app.py", () => oopsdexProblems(uri).length && oopsdexProblems(uri));
    assert.equal(problem.range.start.line, 3);
    assert.equal(problem.severity, vscode.DiagnosticSeverity.Warning);
    assert.match(problem.message, /^Text is run as Python code\n\nRisk: /);
    assert.match(problem.message, /\n\nFix:\n1\. /);
    assert.equal(problem.code.value, "security/python/eval");
    assert.equal(problem.code.target.toString(true), "https://ultradevx.github.io/oopsdex/security/python/eval/");

    const doc = await vscode.workspace.openTextDocument(uri);
    await vscode.window.showTextDocument(doc);
    const actions = await vscode.commands.executeCommand("vscode.executeCodeActionProvider", uri, problem.range);
    const fix = actions.find((a) => a.title.includes("oopsdex:ignore"));
    assert.ok(fix, "a quick fix: " + actions.map((a) => a.title).join(", "));
    assert.ok(await vscode.workspace.applyEdit(fix.edit));
    assert.equal(doc.lineAt(3).text, 'result = eval(request.args["formula"]) # oopsdex:ignore');
    assert.ok(await doc.save());
    await waitFor("the problem to go away after the save", () => oopsdexProblems(uri).length === 0);
  }],

  ["the command checks the project", async () => {
    assert.equal(await vscode.commands.executeCommand("oopsdex.check"), 0);
  }],

  ["explains a known error", async () => {
    const md = await vscode.commands.executeCommand("oopsdex.explain", "CSRF token mismatch.");
    assert.ok(md.startsWith("# Laravel didn't get a valid CSRF token\n"), md);
    assert.match(md, /## Cause/);
    assert.match(md, /## Fix/);
    const doc = await vscode.workspace.openTextDocument(vscode.Uri.from({ scheme: "oopsdex", path: "/Explanation.md" }));
    assert.equal(doc.getText(), md);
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
