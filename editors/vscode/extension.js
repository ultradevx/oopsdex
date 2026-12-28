// The Oopsdex extension for VS Code. It only starts the program oopsdex and shows what it
// prints: the knowledge stays in the handbook. What doesn't need VS Code is in oopsdex.js.
"use strict";

const vscode = require("vscode");
const childProcess = require("node:child_process");
const fs = require("node:fs");
const os = require("node:os");
const oopsdex = require("./oopsdex");

const SOURCE = "Oopsdex";
const DELAY = 500; // ms after the last save, so that "Save all" starts one check
const CHECK_TIMEOUT = 120_000;
const EXPLAIN_TIMEOUT = 30_000;
const MAX_OUTPUT = 64 * 1024 * 1024;
const EXPLANATION = vscode.Uri.from({ scheme: "oopsdex", path: "/Explanation.md" });

let diagnostics;
let output;
let toldMissing = false; // the message about a missing program comes once per session
let lastError = "";
let explanationText = "";
const explanationChanged = new vscode.EventEmitter();

// The files of each folder that have problems now, so that the next check can clear the
// ones that have none anymore.
const owned = new Map();
const pending = new Map(); // folders that wait for a check
let running = false;
let timer;

function activate(context) {
  diagnostics = vscode.languages.createDiagnosticCollection("oopsdex");
  output = vscode.window.createOutputChannel("Oopsdex");
  context.subscriptions.push(
    diagnostics,
    output,
    explanationChanged,
    vscode.workspace.registerTextDocumentContentProvider("oopsdex", {
      onDidChange: explanationChanged.event,
      provideTextDocumentContent: () => explanationText,
    }),
    vscode.commands.registerCommand("oopsdex.explain", explainCommand),
    vscode.commands.registerCommand("oopsdex.check", checkCommand),
    vscode.languages.registerCodeActionsProvider({ scheme: "file" }, { provideCodeActions }, {
      providedCodeActionKinds: [vscode.CodeActionKind.QuickFix],
    }),
    vscode.workspace.onDidSaveTextDocument((doc) => {
      const folder = vscode.workspace.getWorkspaceFolder(doc.uri);
      if (folder && automatic(folder)) {
        schedule(folder, DELAY);
      }
    }),
    vscode.workspace.onDidChangeWorkspaceFolders((e) => {
      for (const folder of e.removed) {
        forget(folder);
      }
      e.added.filter(automatic).forEach((f) => schedule(f, 0));
    }),
    vscode.workspace.onDidChangeConfiguration((e) => {
      if (e.affectsConfiguration("oopsdex")) {
        toldMissing = false;
        checkAll();
      }
    }),
    vscode.workspace.onDidGrantWorkspaceTrust(checkAll),
  );
  checkAll();
}

function deactivate() {
  clearTimeout(timer);
}

// automatic says if a folder is checked without being asked. Not in a folder that isn't
// trusted: the user should decide first.
function automatic(folder) {
  return folder.uri.scheme === "file" && vscode.workspace.isTrusted &&
    vscode.workspace.getConfiguration("oopsdex", folder.uri).get("checkOnSave", true);
}

function checkAll() {
  for (const folder of vscode.workspace.workspaceFolders || []) {
    if (automatic(folder)) {
      schedule(folder, 0);
    }
  }
}

// schedule checks a folder soon. Only one check runs at a time: a save during a check
// starts one more check after it.
function schedule(folder, delay, manual = false) {
  const key = folder.uri.toString();
  const job = pending.get(key) || { folder, manual: false, waiting: [] };
  job.manual = job.manual || manual;
  pending.set(key, job);
  clearTimeout(timer);
  timer = setTimeout(drain, delay);
  return new Promise((resolve) => job.waiting.push(resolve));
}

async function drain() {
  if (running) {
    return; // the running loop takes the new ones too
  }
  running = true;
  try {
    while (pending.size > 0) {
      const [key, job] = pending.entries().next().value;
      pending.delete(key);
      let found;
      try {
        found = await checkFolder(job.folder, job.manual);
      } catch (err) {
        report(`Oopsdex couldn't check ${job.folder.name}: ${err.message}`, job.manual);
      }
      job.waiting.forEach((resolve) => resolve(found));
    }
  } finally {
    running = false;
  }
}

// checkFolder runs oopsdex check for one workspace folder and shows the problems. It returns
// { found, note } with the number of problems, or undefined if the check failed.
async function checkFolder(folder, manual) {
  const program = findProgram();
  if (!program) {
    forget(folder);
    missing(manual);
    return undefined;
  }
  const exclude = vscode.workspace.getConfiguration("oopsdex", folder.uri).get("exclude", []);
  const args = oopsdex.checkArgs(folder.uri.fsPath, Array.isArray(exclude) ? exclude : []);
  const run = await start(program, args, { timeout: CHECK_TIMEOUT });
  if (run.missing) {
    forget(folder);
    missing(manual);
    return undefined;
  }
  const result = oopsdex.parseCheck(run);
  if (!result.ok) {
    report(`Oopsdex couldn't check ${folder.name}: ${result.message}`, manual);
    return undefined;
  }
  if (result.note) {
    output.appendLine(`${folder.name}: ${result.note}`);
    if (manual) {
      vscode.window.showInformationMessage(`Oopsdex ${result.note}.`);
    }
  }
  show(folder, result.problems);
  return { found: result.problems.length, note: result.note };
}

// show replaces the problems of a folder.
function show(folder, problems) {
  const byFile = new Map();
  for (const p of problems) {
    const parts = oopsdex.fileParts(p.file);
    if (!parts) {
      continue;
    }
    const uri = vscode.Uri.joinPath(folder.uri, ...parts);
    const key = uri.toString();
    if (!byFile.has(key)) {
      byFile.set(key, { uri, list: [] });
    }
    const file = byFile.get(key);
    file.lines ??= linesOf(uri);
    file.list.push(toDiagnostic(p, file.lines));
  }
  const key = folder.uri.toString();
  for (const old of owned.get(key) || []) {
    if (!byFile.has(old)) {
      diagnostics.delete(vscode.Uri.parse(old));
    }
  }
  for (const { uri, list } of byFile.values()) {
    diagnostics.set(uri, list);
  }
  owned.set(key, new Set(byFile.keys()));
}

// linesOf returns the lines of a file as oopsdex read them.
function linesOf(uri) {
  try {
    return fs.readFileSync(uri.fsPath, "utf8").replace(/^\uFEFF/, "").split(/\r?\n/);
  } catch {
    return [];
  }
}

function forget(folder) {
  const key = folder.uri.toString();
  for (const old of owned.get(key) || []) {
    diagnostics.delete(vscode.Uri.parse(old));
  }
  owned.delete(key);
}

function toDiagnostic(p, lines) {
  const line = p.line - 1;
  // The underline starts after the spaces at the start of the line.
  const text = lines[line];
  const range = typeof text === "string"
    ? new vscode.Range(line, text.length - text.trimStart().length, line, text.trimEnd().length)
    : new vscode.Range(line, 0, line, 0);
  const d = new vscode.Diagnostic(range, oopsdex.diagnosticMessage(p), vscode.DiagnosticSeverity.Warning);
  d.source = SOURCE;
  const page = oopsdex.pageLink(p.id);
  d.code = page ? { value: p.id, target: vscode.Uri.parse(page) } : p.id;
  return d;
}

// provideCodeActions offers to add oopsdex:ignore to a line with a problem.
function provideCodeActions(doc, range, context) {
  const actions = [];
  const lines = new Set();
  for (const d of context.diagnostics) {
    if (d.source !== SOURCE || lines.has(d.range.start.line)) {
      continue;
    }
    lines.add(d.range.start.line);
    const all = [];
    for (let i = 0; i < doc.lineCount; i++) {
      all.push(doc.lineAt(i).text);
    }
    const edit = oopsdex.ignoreEdit({
      languageId: doc.languageId,
      fileName: doc.fileName,
      lines: all,
      line: d.range.start.line,
      eol: doc.eol === vscode.EndOfLine.CRLF ? "\r\n" : "\n",
    });
    if (!edit) {
      continue;
    }
    const action = new vscode.CodeAction(`Mark this line as fine (${oopsdex.MARK})`, vscode.CodeActionKind.QuickFix);
    action.edit = new vscode.WorkspaceEdit();
    action.edit.insert(doc.uri, new vscode.Position(edit.line, edit.character), edit.text);
    action.diagnostics = context.diagnostics.filter((x) => x.source === SOURCE && x.range.start.line === d.range.start.line);
    actions.push(action);
  }
  return actions;
}

// checkCommand checks every folder now, also in a folder that isn't trusted, because the
// user asked for it. It returns how many problems it found, for the tests.
async function checkCommand() {
  const folders = (vscode.workspace.workspaceFolders || []).filter((f) => f.uri.scheme === "file");
  if (folders.length === 0) {
    vscode.window.showInformationMessage("Open a folder first. Oopsdex checks the code of a project.");
    return undefined;
  }
  let sum = 0;
  let checked = false;
  for (const result of await Promise.all(folders.map((f) => schedule(f, 0, true)))) {
    if (result === undefined) {
      return undefined;
    }
    sum += result.found;
    checked = checked || !result.note;
  }
  if (sum === 0 && checked) {
    vscode.window.showInformationMessage("Oopsdex found no known problems. That doesn't prove the code is secure: " +
      "Oopsdex only finds the patterns in its handbook.");
  }
  return sum;
}

// explainCommand explains the selected text, or asks for it. Tests and other extensions can
// give the text. It returns the Markdown that it shows.
async function explainCommand(given) {
  let text = typeof given === "string" ? given : "";
  const editor = vscode.window.activeTextEditor;
  if (!text && editor) {
    text = editor.selections.map((s) => editor.document.getText(s)).filter((s) => s.trim()).join("\n");
  }
  if (!text.trim()) {
    text = await vscode.window.showInputBox({
      title: "Oopsdex: Explain this error",
      prompt: "Paste the error message. Tip: select it in the editor, then right-click.",
      ignoreFocusOut: true,
    }) || "";
  }
  if (!text.trim()) {
    return undefined;
  }
  const program = findProgram();
  const run = program
    ? await start(program, oopsdex.explainArgs(), { input: text, timeout: EXPLAIN_TIMEOUT })
    : { missing: true };
  if (run.missing) {
    missing(true);
    return undefined;
  }
  const result = oopsdex.parseExplain(run);
  if (!result.ok) {
    report(`Oopsdex couldn't explain it: ${result.message}`, true);
    return undefined;
  }
  explanationText = oopsdex.explanation(text, result.findings);
  explanationChanged.fire(EXPLANATION);
  try {
    await vscode.commands.executeCommand("markdown.showPreviewToSide", EXPLANATION);
  } catch {
    // Without the built-in Markdown extension, the text itself.
    const doc = await vscode.workspace.openTextDocument(EXPLANATION);
    await vscode.window.showTextDocument(doc, { viewColumn: vscode.ViewColumn.Beside, preview: true });
  }
  return explanationText;
}

// findProgram returns the full path of oopsdex, or "". oopsdex.path can only be set in the
// user settings (its scope is "machine"), so an opened project can't choose the program.
function findProgram() {
  return oopsdex.findProgram({
    setting: vscode.workspace.getConfiguration("oopsdex").get("path", ""),
    platform: process.platform,
    env: process.env,
    home: os.homedir(),
    isFile: (file) => {
      try {
        return fs.statSync(file).isFile();
      } catch {
        return false;
      }
    },
  });
}

// start runs the program directly, never through a shell, with a full path and each value
// as its own argument.
function start(program, args, { input, timeout }) {
  return new Promise((resolve) => {
    const child = childProcess.execFile(program, args, {
      shell: false,
      windowsHide: true,
      timeout,
      maxBuffer: MAX_OUTPUT,
      encoding: "utf8",
      cwd: os.homedir(),
    }, (err, stdout, stderr) => {
      if (err && (err.code === "ENOENT" || err.code === "EACCES")) {
        resolve({ missing: true });
        return;
      }
      resolve({
        code: err ? (typeof err.code === "number" ? err.code : -1) : 0,
        stdout,
        stderr: stderr || (err && typeof err.code !== "number" ? err.message : ""),
        timedOut: Boolean(err && err.killed && err.signal),
        tooLong: Boolean(err && err.code === "ERR_CHILD_PROCESS_STDIO_MAXBUFFER"),
      });
    });
    child.stdin.on("error", () => {}); // the program may end before it reads everything
    child.stdin.end(input || "");
  });
}

// missing says once per session that oopsdex isn't there, or every time the user asked for
// something.
async function missing(manual) {
  if (toldMissing && !manual) {
    return;
  }
  toldMissing = true;
  const install = "Install Oopsdex";
  const settings = "Set the path";
  const choice = await vscode.window.showWarningMessage(
    "Oopsdex isn't installed, or VS Code can't find it. Install it, or set oopsdex.path in your user settings.",
    install, settings);
  if (choice === install) {
    vscode.env.openExternal(vscode.Uri.parse(oopsdex.INSTALL));
  } else if (choice === settings) {
    vscode.commands.executeCommand("workbench.action.openSettings", "oopsdex.path");
  }
}

// report writes a problem into the output panel, and shows it if the user asked for
// something or it is new.
async function report(message, manual) {
  output.appendLine(message);
  if (!manual && message === lastError) {
    return;
  }
  lastError = message;
  const choice = await vscode.window.showWarningMessage(message, "Show output");
  if (choice) {
    output.show(true);
  }
}

module.exports = { activate, deactivate };
