// The Oopsdex extension for VS Code. It only starts the program oopsdex and shows what it
// prints: the knowledge stays in the handbook. What doesn't need VS Code is in oopsdex.js.
"use strict";

const vscode = require("vscode");
const childProcess = require("node:child_process");
const crypto = require("node:crypto");
const fs = require("node:fs");
const https = require("node:https");
const os = require("node:os");
const path = require("node:path");
const oopsdex = require("./oopsdex");
const { Sidebar } = require("./sidebar");

const SOURCE = "Oopsdex";
const DELAY = 500; // ms after the last save, so that "Save all" starts one check
const OUTSIDE_DELAY = 1000; // ms after the last change outside of VS Code, like git checkout
const CHECK_TIMEOUT = 120_000;
const EXPLAIN_TIMEOUT = 30_000;
const MAX_OUTPUT = 64 * 1024 * 1024;
const MAX_DOWNLOAD = 100 * 1024 * 1024; // the program is about 10 MB
const DOWNLOAD_TIMEOUT = 5 * 60_000;
const EXPLANATION = vscode.Uri.from({ scheme: "oopsdex", path: "/Explanation.md" });

let context;
let diagnostics;
let output;
let status;
let inline;
let toldMissing = false; // the message about a missing program comes once per session
let missingNow = false;
let lastError = "";
let lastChecked;
let sidebar;
const texts = new Map(); // what the read-only documents of this extension say, by path
let allExamples; // the list for "Open an example"
let installing;
let stopWaiting; // ends the wait for an update that the user runs in the terminal
let lastFound; // what findProgram found the last time, for the Getting Started page
const explanationChanged = new vscode.EventEmitter();

// The files of each folder that have problems now, so that the next check can clear the
// ones that have none anymore. details has { uri, lines, problems, now } for each file: its
// lines and problems in the last check, and the problems where they are in the editor now,
// for the hover, the message at the end of the line and the quick fixes. counts has the
// number per folder.
const owned = new Map();
const details = new Map();
const counts = new Map();
const results = new Map(); // folder → its problems, for the view on the left
const healths = new Map(); // folder → what oopsdex doctor said, for the view on the left
const stale = new Set(); // folders that were checked again after that
const looking = new Map(); // folder → its running oopsdex doctor, so that only one runs at a time
const pending = new Map(); // folders that wait for a check
const saved = new Map(); // files saved in VS Code → when, as the disk says it
const changed = new Map(); // folders with files that changed outside of VS Code
let running = false;
let timer;
let outsideTimer;
let lastTook = 0; // how many ms the last check took

function activate(ctx) {
  context = ctx;
  diagnostics = vscode.languages.createDiagnosticCollection("oopsdex");
  output = vscode.window.createOutputChannel("Oopsdex");
  status = vscode.window.createStatusBarItem("oopsdex.status", vscode.StatusBarAlignment.Left, 0);
  status.name = "Oopsdex";
  inline = vscode.window.createTextEditorDecorationType({
    after: {
      margin: "0 0 0 2em",
      color: new vscode.ThemeColor("editorCodeLens.foreground"),
      fontStyle: "italic",
    },
    rangeBehavior: vscode.DecorationRangeBehavior.ClosedClosed,
  });
  sidebar = new Sidebar(sidebarFolders, () => looking.size > 0);
  context.subscriptions.push(
    sidebar,
    sidebar.onNeedsHealth(lookAtAll),
    diagnostics,
    output,
    status,
    inline,
    explanationChanged,
    vscode.workspace.registerTextDocumentContentProvider("oopsdex", {
      onDidChange: explanationChanged.event,
      provideTextDocumentContent: (uri) => texts.get(uri.path) || "",
    }),
    vscode.commands.registerCommand("oopsdex.explain", explainCommand),
    vscode.commands.registerCommand("oopsdex.explainTerminal", explainTerminalCommand),
    vscode.commands.registerCommand("oopsdex.check", checkCommand),
    vscode.commands.registerCommand("oopsdex.showEntry", showEntryCommand),
    vscode.commands.registerCommand("oopsdex.install", () => installCommand(false)),
    vscode.commands.registerCommand("oopsdex.update", () => installCommand(true)),
    vscode.commands.registerCommand("oopsdex.openSample", sampleCommand),
    vscode.commands.registerCommand("oopsdex.openExample", exampleCommand),
    vscode.commands.registerCommand("oopsdex.refresh", refreshCommand),
    vscode.commands.registerCommand("oopsdex.checkOnline", checkOnlineCommand),
    vscode.commands.registerCommand("oopsdex.showDetails", (row) => showDetails(row?.data)),
    vscode.commands.registerCommand("oopsdex.openPlace", openPlaceCommand),
    vscode.commands.registerCommand("oopsdex.openLog", openLogCommand),
    vscode.commands.registerCommand("oopsdex.showRowEntry", (row) => showEntryCommand(row?.data?.id)),
    vscode.commands.registerCommand("oopsdex.fixRow", (row) => row?.data?.problem && fix([row.data.problem])),
    vscode.commands.registerCommand("oopsdex.fixAll", () => fixAllCommand(true)),
    vscode.commands.registerCommand("oopsdex.redact", redactCommand),
    vscode.languages.registerCodeActionsProvider({ scheme: "file" }, { provideCodeActions }, {
      providedCodeActionKinds: [vscode.CodeActionKind.QuickFix],
    }),
    vscode.languages.registerHoverProvider({ scheme: "file" }, { provideHover }),
    vscode.window.onDidChangeVisibleTextEditors(() => decorate()),
    // The hints move with their lines while somebody types. A file can also open with text that
    // was never saved, and close without saving it.
    vscode.workspace.onDidChangeTextDocument((e) => e.contentChanges.length > 0 && followFile(e.document.uri)),
    vscode.workspace.onDidOpenTextDocument((doc) => followFile(doc.uri)),
    vscode.workspace.onDidCloseTextDocument((doc) => followFile(doc.uri)),
    ...watchFiles(),
    vscode.workspace.onDidSaveTextDocument((doc) => {
      if (doc.uri.scheme === "file") {
        saved.set(doc.uri.toString(), changedAt(doc.uri));
      }
      const folder = vscode.workspace.getWorkspaceFolder(doc.uri);
      if (folder && automatic(folder)) {
        schedule(folder, DELAY);
      } else if (!folder && ownFolder(doc.uri)) {
        schedule(ownFolder(doc.uri), DELAY);
      }
    }),
    vscode.workspace.onDidChangeWorkspaceFolders((e) => {
      for (const folder of e.removed) {
        forget(folder);
      }
      e.added.filter(automatic).forEach((f) => schedule(f, 0));
      updateStatus();
    }),
    vscode.workspace.onDidChangeConfiguration((e) => {
      if (e.affectsConfiguration("oopsdex.inlineMessages")) {
        decorate();
      }
      if (e.affectsConfiguration("oopsdex.path") || e.affectsConfiguration("oopsdex.checkOnSave") ||
        e.affectsConfiguration("oopsdex.exclude")) {
        toldMissing = false;
        checkAll();
      }
    }),
    vscode.workspace.onDidGrantWorkspaceTrust(checkAll),
  );
  findProgram(); // for the Getting Started page
  updateStatus();
  checkAll();
  if (context.extensionMode === vscode.ExtensionMode.Test) {
    // Only for the tests in test/integration: they show a sample output of check, and look
    // at what VS Code has no API to read.
    return {
      showCheck(folderUri, stdout) {
        const folder = vscode.workspace.getWorkspaceFolder(folderUri);
        const result = oopsdex.parseCheck({ code: 1, stdout, stderr: "" });
        show(folder, result.problems);
        lastChecked = new Date();
        updateStatus();
      },
      inlineMessages: (uri) => inlineFor(uri).map((d) => d.renderOptions.after.contentText),
      status: () => ({ text: status.text, tooltip: status.tooltip, command: status.command }),
      sidebar: () => sidebar.snapshot(),
      lookAt: (online) => Promise.all(localFolders().map((f) => lookAt(f, { online, manual: true }))),
      fixAll: () => fixAllCommand(false),
      redact: redactText,
      downloaded,
      findProgram,
    };
  }
  return undefined;
}

function deactivate() {
  stopWaiting?.();
  clearTimeout(timer);
  clearTimeout(outsideTimer);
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

// watchFiles checks a folder again when its files change outside of VS Code, like with git
// checkout, a formatter or an AI tool.
function watchFiles() {
  const watcher = vscode.workspace.createFileSystemWatcher("**/*");
  return [watcher, watcher.onDidCreate(outsideChange), watcher.onDidChange(outsideChange), watcher.onDidDelete(outsideChange)];
}

// outsideChange waits until the files are quiet, so that a big change starts one check. In a
// project where a check takes long, it waits as long as one takes: a tool that writes
// files all the time must not keep the computer busy.
function outsideChange(uri) {
  const folder = vscode.workspace.getWorkspaceFolder(uri);
  if (!folder || !automatic(folder) || !oopsdex.worthACheck(path.relative(folder.uri.fsPath, uri.fsPath))) {
    return;
  }
  // VS Code tells about its own saves too, and those already start a check.
  const when = saved.get(uri.toString());
  if (when !== undefined && when === changedAt(uri)) {
    return;
  }
  changed.set(folder.uri.toString(), folder);
  clearTimeout(outsideTimer);
  outsideTimer = setTimeout(() => {
    const folders = [...changed.values()];
    changed.clear();
    folders.filter(automatic).forEach((f) => schedule(f, 0));
  }, Math.max(OUTSIDE_DELAY, lastTook));
}

// changedAt is when a file changed the last time, or undefined if it is gone.
function changedAt(uri) {
  return fs.statSync(uri.fsPath, { throwIfNoEntry: false })?.mtimeMs;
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
  updateStatus();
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
    updateStatus();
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
  const began = Date.now();
  const run = await start(program, args, { timeout: CHECK_TIMEOUT });
  lastTook = Date.now() - began;
  if (run.missing) {
    forget(folder);
    missing(manual);
    return undefined;
  }
  missingNow = false;
  stale.add(folder.uri.toString());
  if (sidebar.needsHealth) {
    lookAt(folder, {});
  }
  const result = oopsdex.parseCheck(run);
  if (!result.ok) {
    failed(program, `Oopsdex couldn't check ${folder.name}: ${result.message}`, manual);
    return undefined;
  }
  if (result.note) {
    output.appendLine(`${folder.name}: ${result.note}`);
    if (manual) {
      vscode.window.showInformationMessage(`Oopsdex ${result.note}.`);
    }
  }
  show(folder, result.problems, began);
  lastChecked = new Date();
  return { found: result.problems.length, note: result.note };
}

// show replaces the problems of a folder. began is when their check started: a file that was
// saved since then can have other lines, and only keeps the problems that still fit. Another
// check follows such a save, and finds the rest again.
function show(folder, problems, began = Infinity) {
  const byFile = new Map();
  for (const p of problems) {
    const parts = oopsdex.fileParts(p.file);
    if (!parts) {
      continue;
    }
    const uri = vscode.Uri.joinPath(folder.uri, ...parts);
    const key = uri.toString();
    if (!byFile.has(key)) {
      byFile.set(key, { uri, lines: linesOf(uri), problems: [], now: [], changed: changedSince(uri, began) });
    }
    const file = byFile.get(key);
    if (!file.changed || oopsdex.sameLine(p.text, file.lines[p.line - 1])) {
      file.problems.push(p);
    }
  }
  const key = folder.uri.toString();
  for (const old of owned.get(key) || []) {
    if (!byFile.has(old)) {
      diagnostics.delete(vscode.Uri.parse(old));
      details.delete(old);
    }
  }
  let count = 0;
  for (const [key, file] of byFile) {
    details.set(key, file);
    underline(file);
    count += file.problems.length;
  }
  owned.set(key, new Set(byFile.keys()));
  counts.set(key, count);
  results.set(key, problems.filter((p) => oopsdex.fileParts(p.file)));
  decorate();
  updateStatus();
}

// openLines are the lines of a file as they are in the editor now, or undefined if the file
// isn't open.
function openLines(uri) {
  const doc = vscode.workspace.textDocuments.find((d) => !d.isClosed && d.uri.toString() === uri.toString());
  return doc?.getText().split(/\r\n|\n|\r/);
}

// underline shows the problems of a file at the lines where they are now.
function underline(file) {
  const lines = openLines(file.uri) || file.lines;
  file.now = oopsdex.problemsNow(file.problems, file.lines, lines);
  diagnostics.set(file.uri, file.now.map((p) => toDiagnostic(p, lines)));
}

// followFile moves the hints of a file after its text changed.
function followFile(uri) {
  const file = details.get(uri.toString());
  if (file) {
    underline(file);
    decorate();
  }
}

// lineNow is the line (from 1) where a problem of the last check is now.
function lineNow(uri, problem) {
  const file = details.get(uri.toString());
  const lines = file && openLines(uri);
  return lines ? oopsdex.problemsNow([problem], file.lines, lines)[0]?.line : undefined;
}

// localFolders are the open folders that Oopsdex can read.
function localFolders() {
  return (vscode.workspace.workspaceFolders || []).filter((f) => f.uri.scheme === "file");
}

// sidebarFolders is what the view on the left shows.
function sidebarFolders() {
  return localFolders().map((f) => {
    const key = f.uri.toString();
    return { key, name: f.name, uri: f.uri, problems: results.get(key), health: healths.get(key) };
  });
}

// lookAtAll runs oopsdex doctor for the folders where the view on the left shows nothing or
// something old. It is called when somebody opens the view: before that, nobody needs it.
function lookAtAll() {
  for (const folder of localFolders()) {
    const key = folder.uri.toString();
    if (automatic(folder) && (stale.has(key) || !healths.has(key))) {
      lookAt(folder, {});
    }
  }
}

// lookAt runs oopsdex doctor for one folder and shows the result on the left. Only online
// asks the internet, and only a click starts that.
function lookAt(folder, { online = false, manual = false }) {
  const key = folder.uri.toString();
  const next = (looking.get(key) || Promise.resolve())
    .then(() => {
      // The run before this one may have seen everything already.
      if (online || manual || stale.has(key) || !healths.has(key)) {
        return askDoctor(folder, online, manual);
      }
      return undefined;
    })
    .catch((err) => report(`Oopsdex couldn't look at ${folder.name}: ${err.message}`, manual))
    .finally(() => {
      if (looking.get(key) === next) {
        looking.delete(key);
      }
      sidebar.update();
    });
  looking.set(key, next);
  sidebar.update();
  return next;
}

async function askDoctor(folder, online, manual) {
  const program = findProgram();
  if (!program) {
    return;
  }
  const key = folder.uri.toString();
  stale.delete(key);
  const exclude = vscode.workspace.getConfiguration("oopsdex", folder.uri).get("exclude", []);
  const run = await start(program, oopsdex.healthArgs(folder.uri.fsPath, Array.isArray(exclude) ? exclude : [], online),
    { timeout: CHECK_TIMEOUT });
  if (run.missing || !localFolders().some((f) => f.uri.toString() === key)) {
    return;
  }
  const result = oopsdex.parseHealth(run);
  if (!result.ok) {
    failed(program, `Oopsdex couldn't look at ${folder.name}: ${result.message}`, manual);
    return;
  }
  healths.set(key, oopsdex.mergeHealth(healths.get(key), result.health, online, new Date()));
}

// refreshCommand is the button on the left: it checks everything again, without a message.
async function refreshCommand() {
  await Promise.all(localFolders().flatMap((f) => [schedule(f, 0, true), sidebar.needsHealth && lookAt(f, { manual: true })]));
}

// checkOnlineCommand also checks what needs the internet. The first time, it says what is
// sent, because the names of the packages leave the computer.
async function checkOnlineCommand() {
  const KEY = "oopsdex.onlineIsFine";
  if (!context.globalState.get(KEY)) {
    const choice = await vscode.window.showInformationMessage("Check online?", {
      modal: true,
      detail: "Oopsdex sends the names and versions of your packages to OSV.dev, which knows their security " +
        "problems. It also reads the security news and the newest version of Oopsdex, and the status pages of the " +
        "services that the project uses. Your code stays on this computer.",
    }, "Check online");
    if (!choice) {
      return;
    }
    await context.globalState.update(KEY, true);
  }
  await vscode.window.withProgress({ location: { viewId: "oopsdex.health" } }, () =>
    Promise.all(localFolders().map((f) => lookAt(f, { online: true, manual: true }))));
}

// showDetails opens what oopsdex says about one area, like the packages, as a text.
async function showDetails(data) {
  const args = data?.folder && oopsdex.detailsArgs(data.area, data.folder.uri.fsPath);
  const program = args && findProgram();
  if (!program) {
    return undefined;
  }
  const run = await vscode.window.withProgress({ location: { viewId: "oopsdex.health" } }, () =>
    start(program, args, { timeout: CHECK_TIMEOUT }));
  if (run.missing || !run.stdout.trim()) {
    failed(program, `Oopsdex couldn't show the details: ${run.stderr.trim() || "it printed nothing"}`, true);
    return undefined;
  }
  const uri = vscode.Uri.from({ scheme: "oopsdex", path: `/${data.area}.txt` });
  texts.set(uri.path, run.stdout);
  explanationChanged.fire(uri);
  await vscode.window.showTextDocument(await vscode.workspace.openTextDocument(uri), { preview: true });
  return run.stdout;
}

// openLine opens a file at a line (from 1), or at its start. vscode.open also opens a log
// that is too big for extensions.
async function openLine(uri, line) {
  if (!uri) {
    return;
  }
  const at = new vscode.Position(Math.max(0, (line || 1) - 1), 0);
  await vscode.commands.executeCommand("vscode.open", uri, { selection: new vscode.Range(at, at), preview: true });
}

// openPlaceCommand opens the line of a problem in the view on the left. In a file with changes
// that aren't saved, the line can be somewhere else now.
async function openPlaceCommand(row) {
  const uri = row?.item?.resourceUri;
  const problem = row?.data?.problem;
  return openLine(uri, (uri && problem && lineNow(uri, problem)) ?? row?.data?.line);
}

// openLogCommand opens the log at the error, and the cause and the fix beside it.
async function openLogCommand(row) {
  await openLine(row?.data?.uri, row?.data?.line);
  return showEntryCommand(row?.data?.id);
}

// fixAllCommand makes every certain fix of the project, after asking.
async function fixAllCommand(ask) {
  const all = oopsdex.certainFixes(sidebarFolders().flatMap((f) => (f.problems || []).map((p) => ({ ...p, folder: f.key }))));
  if (all.length === 0) {
    vscode.window.showInformationMessage("Oopsdex has no certain fix for the problems in this project. " +
      "\"Show the full fix\" says what to do.");
    return 0;
  }
  const lines = all.length === 1 ? "1 line" : `${all.length} lines`;
  if (ask) {
    const list = all.slice(0, 10).map((p) => `${p.file}, line ${p.line}: ${p.autofix.title}`);
    if (all.length > list.length) {
      list.push(`and ${all.length - list.length} more`);
    }
    const choice = await vscode.window.showWarningMessage(`Fix ${lines}?`, { modal: true, detail: list.join("\n") }, `Fix ${lines}`);
    if (!choice) {
      return 0;
    }
  }
  return fix(all);
}

// fix changes the lines of these problems, if each line is still the one that was checked.
// VS Code saves the files if the user's settings say so (files.refactoring.autoSave).
async function fix(problems) {
  const edit = new vscode.WorkspaceEdit();
  let fixed = 0;
  for (const p of problems) {
    const uri = vscode.Uri.joinPath(vscode.Uri.parse(p.folder), ...oopsdex.fileParts(p.file));
    let doc;
    try {
      doc = await vscode.workspace.openTextDocument(uri);
    } catch {
      continue; // the file is gone since the last check
    }
    const file = details.get(uri.toString());
    const [now] = file ? oopsdex.problemsNow([p], file.lines, openLines(uri) || file.lines) : [p];
    const autofix = now?.autofix;
    const current = autofix && autofix.line <= doc.lineCount ? doc.lineAt(autofix.line - 1) : undefined;
    const change = oopsdex.autofixEdit(autofix, current?.text);
    if (change && !change.stale) {
      edit.replace(uri, current.range, change.text);
      fixed++;
    }
  }
  if (fixed > 0 && !(await vscode.workspace.applyEdit(edit, { isRefactoring: true }))) {
    fixed = 0;
  }
  const left = problems.length - fixed;
  if (left > 0) {
    vscode.window.showWarningMessage(`Oopsdex didn't change ${left === 1 ? "1 line" : `${left} lines`}: ` +
      "the code isn't the same as in the last check. Save your files and check again.");
  }
  return fixed;
}

// redactCommand makes a copy of a log without secrets, in a new editor. The log itself
// never changes.
async function redactCommand() {
  // An explanation beside the log can have the focus. Then the log is still the open file.
  const editor = vscode.window.activeTextEditor ||
    vscode.window.visibleTextEditors.find((e) => e.document.uri.scheme === "file");
  const open = editor && { label: "$(file) " + (editor.document.fileName.split(/[\\/]/).pop() || "This editor"), description: "the open file" };
  const file = { label: "$(folder-opened) Choose a file…" };
  const clipboard = { label: "$(clippy) What you copied", description: "the text in the clipboard" };
  const choice = await vscode.window.showQuickPick([...(open ? [open] : []), file, clipboard],
    { title: "Oopsdex: Hide secrets in a log", placeHolder: "Which log? It stays as it is: you get a copy." });
  if (!choice) {
    return undefined;
  }
  if (choice === file) {
    const [uri] = await vscode.window.showOpenDialog({ title: "Hide the secrets in this log", openLabel: "Hide secrets" }) || [];
    return uri && redactText({ file: uri.fsPath });
  }
  return redactText({ input: choice === clipboard ? await vscode.env.clipboard.readText() : editor.document.getText() });
}

async function redactText({ file, input = "" }) {
  if (!file && !input.trim()) {
    vscode.window.showInformationMessage("There is no text to hide secrets in.");
    return undefined;
  }
  const program = findProgram();
  const run = program
    ? await start(program, ["redact", file || "-"], { input, timeout: CHECK_TIMEOUT })
    : { missing: true };
  if (run.missing) {
    missing(true);
    return undefined;
  }
  if (run.code !== 0) {
    failed(program, `Oopsdex couldn't hide the secrets: ${run.stderr.trim().replace(/^Error:\s*/, "")}`, true);
    return undefined;
  }
  await vscode.window.showTextDocument(await vscode.workspace.openTextDocument({ language: "log", content: run.stdout }));
  vscode.window.showInformationMessage(oopsdex.redactSummary(run.stderr) || "Oopsdex found no secrets in it.");
  return run.stdout;
}

// linesOf returns the lines of a file as oopsdex read them.
function linesOf(uri) {
  try {
    return fs.readFileSync(uri.fsPath, "utf8").replace(/^\uFEFF/, "").split(/\r?\n/);
  } catch {
    return [];
  }
}

function changedSince(uri, time) {
  try {
    return fs.statSync(uri.fsPath).mtimeMs >= time;
  } catch {
    return true;
  }
}

function forget(folder) {
  const key = folder.uri.toString();
  for (const old of owned.get(key) || []) {
    diagnostics.delete(vscode.Uri.parse(old));
    details.delete(old);
  }
  owned.delete(key);
  counts.delete(key);
  results.delete(key);
  healths.delete(key);
  stale.delete(key);
  decorate();
  updateStatus();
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

// problemsAt returns the problems of a line (from 0) of a file, as it is in the editor now.
function problemsAt(uri, line) {
  return (details.get(uri.toString())?.now || []).filter((p) => p.line - 1 === line);
}

// provideHover shows the title, the risk and the fix of the problems on a line. The
// Markdown isn't trusted and has no HTML, so the text of the handbook can't run commands.
function provideHover(doc, position) {
  const found = problemsAt(doc.uri, position.line);
  if (found.length === 0) {
    return undefined;
  }
  const md = new vscode.MarkdownString(oopsdex.hoverMarkdown(found));
  md.isTrusted = false;
  md.supportHtml = false;
  md.supportThemeIcons = false;
  return new vscode.Hover(md, doc.lineAt(position.line).range);
}

// inlineFor returns the messages at the end of the lines with problems, for one file.
function inlineFor(uri) {
  if (!vscode.workspace.getConfiguration("oopsdex", uri).get("inlineMessages", true)) {
    return [];
  }
  const byLine = new Map();
  for (const p of details.get(uri.toString())?.now || []) {
    byLine.set(p.line - 1, [...(byLine.get(p.line - 1) || []), p]);
  }
  const doc = vscode.workspace.textDocuments.find((d) => d.uri.toString() === uri.toString());
  const out = [];
  for (const [line, found] of byLine) {
    if (doc && line >= doc.lineCount) {
      continue;
    }
    const end = doc ? doc.lineAt(line).range.end : new vscode.Position(line, Number.MAX_SAFE_INTEGER);
    out.push({
      range: new vscode.Range(end, end),
      renderOptions: { after: { contentText: oopsdex.inlineText(found) } },
    });
  }
  return out;
}

// decorate puts the short messages at the end of the lines in the visible editors.
function decorate() {
  for (const editor of vscode.window.visibleTextEditors) {
    editor.setDecorations(inline, editor.document.uri.scheme === "file" ? inlineFor(editor.document.uri) : []);
  }
}

// updateStatus shows the number of problems in the status bar, or the spinner during a
// check. Without a folder, there is nothing to show.
function updateStatus() {
  const folders = localFolders();
  sidebar.update();
  let count = 0;
  for (const [key, n] of counts) {
    if (folders.some((f) => f.uri.toString() === key)) {
      count += n;
    }
  }
  const s = oopsdex.statusBar({ running, missing: missingNow, problem: missingNow && pathProblem(), count, checked: lastChecked });
  status.text = s.text;
  status.tooltip = s.tooltip;
  status.command = {
    install: { command: "oopsdex.install", title: "Install Oopsdex" },
    problems: { command: "oopsdex.problems.focus", title: "Show the problems" },
    check: { command: "oopsdex.check", title: "Check the project" },
    none: undefined,
  }[s.click];
  if (folders.length > 0) {
    status.show();
  } else {
    status.hide();
  }
}

// provideCodeActions offers, for a line with a problem: "Fix it" when the problem has a
// certain fix, to add oopsdex:ignore to the line, and to show the whole entry.
function provideCodeActions(doc, range, context) {
  const actions = [];
  const lines = new Set();
  for (const d of context.diagnostics) {
    if (d.source !== SOURCE || lines.has(d.range.start.line)) {
      continue;
    }
    lines.add(d.range.start.line);
    const ours = context.diagnostics.filter((x) => x.source === SOURCE && x.range.start.line === d.range.start.line);
    const found = problemsAt(doc.uri, d.range.start.line);
    if (found.length === 0) {
      continue; // the line changed a moment ago, and this hint is on its way out
    }

    for (const p of found) {
      const fix = p.autofix;
      if (!fix) {
        continue;
      }
      const current = fix.line <= doc.lineCount ? doc.lineAt(fix.line - 1).text : undefined;
      const edit = oopsdex.autofixEdit(fix, current);
      const action = new vscode.CodeAction(`Fix it: ${fix.title}`, vscode.CodeActionKind.QuickFix);
      action.diagnostics = ours;
      if (edit.stale) {
        action.disabled = { reason: "The line changed since the last check. Save the file to check it again." };
      } else {
        action.isPreferred = true;
        action.edit = new vscode.WorkspaceEdit();
        action.edit.replace(doc.uri, doc.lineAt(edit.line).range, edit.text);
      }
      actions.push(action);
    }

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
    if (edit) {
      const action = new vscode.CodeAction(`Mark this line as fine (${oopsdex.MARK})`, vscode.CodeActionKind.QuickFix);
      action.edit = new vscode.WorkspaceEdit();
      action.edit.insert(doc.uri, new vscode.Position(edit.line, edit.character), edit.text);
      action.diagnostics = ours;
      actions.push(action);
    }

    const ids = [...new Set(found.map((p) => p.id).filter(Boolean))];
    for (const id of ids) {
      const title = ids.length > 1 ? `Show the full fix: ${found.find((p) => p.id === id).title}` : "Show the full fix";
      const action = new vscode.CodeAction(title, vscode.CodeActionKind.QuickFix);
      action.command = { command: "oopsdex.showEntry", title, arguments: [id] };
      action.diagnostics = ours;
      actions.push(action);
    }
  }

  // An error from another tool, like TypeScript: one action that explains it. Only errors, not
  // warnings or hints, so that the menu stays short.
  const other = context.diagnostics.find((d) => d.source !== SOURCE && d.severity === vscode.DiagnosticSeverity.Error);
  const text = other && oopsdex.compilerText({ source: other.source, code: other.code, message: other.message });
  if (text) {
    const title = "Explain this error (Oopsdex)";
    const action = new vscode.CodeAction(title, vscode.CodeActionKind.QuickFix);
    action.command = { command: "oopsdex.explain", title, arguments: [text] };
    action.diagnostics = [other];
    actions.push(action);
  }
  return actions;
}

// checkCommand checks every folder now, also in a folder that isn't trusted, because the
// user asked for it. It returns how many problems it found, for the tests.
async function checkCommand() {
  const folders = localFolders();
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
  return explain(text);
}

// explainTerminalCommand explains the text selected in the terminal. VS Code has no stable
// API to read it, so it copies the selection and puts back the text that was in the
// clipboard. The menu item is only there when the terminal has a selection.
async function explainTerminalCommand() {
  const before = await vscode.env.clipboard.readText();
  let text = "";
  try {
    await vscode.commands.executeCommand("workbench.action.terminal.copySelection");
    text = await vscode.env.clipboard.readText();
  } catch {
    text = "";
  }
  if (before && text !== before) {
    await vscode.env.clipboard.writeText(before);
  }
  return explain(text);
}

async function explain(text) {
  if (!text.trim()) {
    text = await vscode.window.showInputBox({
      title: "Oopsdex: Explain this error",
      prompt: "Paste the error message. Tip: select it in the editor or the terminal, then right-click.",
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
    failed(program, `Oopsdex couldn't explain it: ${result.message}`, true);
    return undefined;
  }
  const md = oopsdex.explanation(text, result.findings);
  await showMarkdown(md);
  offerCommands(result.findings.map((f) => f.fix));
  return md;
}

// showEntryCommand opens the whole entry of a problem beside the code: "Show the full fix".
// It returns the Markdown that it shows.
async function showEntryCommand(id) {
  const args = oopsdex.showArgs(id);
  if (!args) {
    return undefined;
  }
  const program = findProgram();
  const run = program ? await start(program, args, { timeout: EXPLAIN_TIMEOUT }) : { missing: true };
  if (run.missing) {
    missing(true);
    return undefined;
  }
  const result = oopsdex.parseShow(run);
  if (!result.ok) {
    failed(program, `Oopsdex couldn't show ${id}: ${result.message}`, true);
    return undefined;
  }
  const md = oopsdex.entryMarkdown(result.entry);
  await showMarkdown(md);
  offerCommands([result.entry.fix]);
  return md;
}

async function showMarkdown(md) {
  texts.set(EXPLANATION.path, md);
  explanationChanged.fire(EXPLANATION);
  try {
    await vscode.commands.executeCommand("markdown.showPreviewToSide", EXPLANATION);
  } catch {
    // Without the built-in Markdown extension, the text itself.
    const doc = await vscode.workspace.openTextDocument(EXPLANATION);
    await vscode.window.showTextDocument(doc, { viewColumn: vscode.ViewColumn.Beside, preview: true });
  }
}

// offerCommands offers to paste the commands of a fix into the terminal. They are only
// pasted: nothing runs until the user presses Enter.
async function offerCommands(fixes) {
  const commands = oopsdex.commandsIn(fixes.join("\n\n"));
  if (commands.length === 0) {
    return;
  }
  const labels = commands.map((c) => "Paste: " + (c.length > 50 ? c.slice(0, 49) + "…" : c));
  const choice = await vscode.window.showInformationMessage(
    "The fix has a command for the terminal. Paste it there? It only runs when you press Enter.", ...labels);
  const i = labels.indexOf(choice);
  if (i < 0) {
    return;
  }
  const terminal = vscode.window.activeTerminal || vscode.window.createTerminal({ name: "Oopsdex" });
  terminal.show();
  terminal.sendText(commands[i], false);
}

// The sample is a small file with a problem, in the extension's own folder, for the
// Getting Started page.
const SAMPLE = `from flask import Flask, request

app = Flask(__name__)


@app.route("/calc")
def calc():
    # Oopsdex underlines the next line. Move the mouse over it, or press Ctrl+. (Cmd+. on a Mac).
    return str(eval(request.args["formula"]))
`;

// The address is always file:/…, because the hover and the quick fixes are only for those.
function sampleFolder() {
  const folder = oopsdex.localFolder(context.globalStorageUri);
  return folder ? { uri: vscode.Uri.file(path.join(folder, "sample")), name: "the sample" } : undefined;
}

// exampleFolder is the folder of one file from examples/security. Each example has its own:
// some checks go by the name of the folder too, and the problems of one that was opened
// before would be in the way.
function exampleFolder(file) {
  const folder = oopsdex.localFolder(context.globalStorageUri);
  return folder ? { uri: vscode.Uri.file(path.join(folder, "examples", oopsdex.exampleFolder(file))), name: "the example" } : undefined;
}

// ownFolder returns the folder of the sample or of an example, if this file is in one.
function ownFolder(uri) {
  const inside = (folder) => folder && uri.toString().startsWith(folder.uri.toString() + "/");
  return [sampleFolder(), ...examples().map((e) => exampleFolder(e.file))].find(inside);
}

// examples reads the list that scripts/examples.js has written: { group, title, file, text }.
function examples() {
  try {
    allExamples ??= JSON.parse(fs.readFileSync(path.join(context.extensionPath, "examples.json"), "utf8"));
  } catch (err) {
    output.appendLine(`Oopsdex can't read its examples: ${err.message}`);
    allExamples = []; // a copy of the repo, before npm run examples
  }
  return allExamples;
}

// exampleCommand shows the list of examples and opens one of them. given is the name of a
// file, for the tests.
async function exampleCommand(given) {
  const all = examples();
  if (all.length === 0) {
    vscode.window.showWarningMessage("Oopsdex can't find its examples. In a copy of the repo, run npm run examples in editors/vscode first.");
    return undefined;
  }
  let example = typeof given === "string" ? all.find((e) => e.file === given) : undefined;
  if (!example) {
    const items = [];
    for (const e of all) {
      if (items.at(-1)?.example.group !== e.group) {
        items.push({ label: e.group, kind: vscode.QuickPickItemKind.Separator, example: e });
      }
      items.push({ label: e.title, description: e.file, example: e });
    }
    const choice = await vscode.window.showQuickPick(items, {
      title: "Oopsdex: Open an example",
      placeHolder: "One small file for each security check. Type to search, like \"sql\" or \"react\".",
      matchOnDescription: true,
    });
    example = choice?.example;
  }
  return example && openOwn(exampleFolder(example.file), example.file, example.text);
}

async function sampleCommand() {
  return openOwn(sampleFolder(), "app.py", SAMPLE);
}

// openOwn writes a file into a folder of the extension, opens it and checks it.
async function openOwn(folder, name, text) {
  if (!folder) {
    vscode.window.showWarningMessage("Oopsdex can't open the file: VS Code has no folder on this computer for it.");
    return undefined;
  }
  const file = vscode.Uri.joinPath(folder.uri, ...oopsdex.fileParts(name));
  fs.mkdirSync(path.dirname(file.fsPath), { recursive: true });
  fs.writeFileSync(file.fsPath, text);
  const doc = await vscode.workspace.openTextDocument(file);
  await vscode.window.showTextDocument(doc);
  return schedule(folder, 0, true);
}

// downloaded is where the extension keeps the program that it downloaded, or "".
function downloaded() {
  const folder = oopsdex.localFolder(context.globalStorageUri);
  return folder && path.join(folder, "bin", oopsdex.programName(process.platform));
}

// installCommand downloads the program from the newest release on GitHub, checks it with
// checksums.txt of the same release, and uses it from then on. With update, it does that
// only if the downloaded copy is older than the release.
function installCommand(update) {
  if (!findProgram() && pathProblem()) {
    return missing(true); // a download doesn't help: oopsdex.path comes first
  }
  installing ??= vscode.window.withProgress({
    location: vscode.ProgressLocation.Notification,
    title: "Oopsdex",
    cancellable: true,
  }, (progress, token) => install(update, progress, token)).then((message) => {
    if (message) {
      vscode.window.showInformationMessage(message);
    }
  }, (err) => {
    output.appendLine(`Installing Oopsdex failed: ${err.message}`);
    vscode.window.showErrorMessage(`Oopsdex couldn't be installed: ${err.message}`, "Open the install page")
      .then((choice) => choice && vscode.env.openExternal(vscode.Uri.parse(oopsdex.INSTALL)));
  }).finally(() => {
    installing = undefined;
  });
  return installing;
}

async function install(update, progress, token) {
  const name = oopsdex.releaseName(process.platform, process.arch);
  const target = downloaded();
  const controller = new AbortController();
  const stop = setTimeout(() => controller.abort(), DOWNLOAD_TIMEOUT);
  token.onCancellationRequested(() => controller.abort());
  try {
    const program = findProgram();
    if (program && !update) {
      return `Oopsdex is already installed: ${program}.`;
    }
    if (program && program !== target) {
      progress.report({ message: "Looking for the newest version…" });
      return await updateInTerminal(program);
    }
    if (!name) {
      throw new Error(`there is no download for ${process.platform} ${process.arch}`);
    }
    if (!target) {
      throw new Error("VS Code has no folder on this computer for it");
    }
    progress.report({ message: "Looking for the newest version…" });
    const tag = await latestTag(controller.signal);
    if (update && program === target) {
      const run = await start(target, ["version"], { timeout: EXPLAIN_TIMEOUT });
      if (oopsdex.versionFrom(run.stdout) === tag) {
        return `Oopsdex ${tag} is the newest version.`;
      }
    }
    progress.report({ message: `Downloading ${tag}…` });
    const sums = oopsdex.parseChecksums(
      (await download(oopsdex.releaseUrl(tag, "checksums.txt"), 64 * 1024, controller.signal)).toString("utf8"));
    const want = sums.get(name);
    if (!want) {
      throw new Error(`checksums.txt of ${tag} has no ${name}`);
    }
    fs.mkdirSync(path.dirname(target), { recursive: true });
    const temp = target + ".download";
    try {
      const got = await download(oopsdex.releaseUrl(tag, name), MAX_DOWNLOAD, controller.signal, temp);
      if (got !== want) {
        throw new Error(`the download of ${name} doesn't match checksums.txt, so it was deleted`);
      }
      if (process.platform !== "win32") {
        fs.chmodSync(temp, 0o755);
      }
      fs.renameSync(temp, target);
    } finally {
      fs.rmSync(temp, { force: true });
    }
    const run = await start(target, ["version"], { timeout: EXPLAIN_TIMEOUT });
    if (run.missing || run.code !== 0) {
      fs.rmSync(target, { force: true });
      throw new Error("the downloaded program doesn't start");
    }
    output.appendLine(`Installed ${oopsdex.versionFrom(run.stdout) || tag} in ${target}`);
    toldMissing = false;
    missingNow = false;
    updateStatus();
    checkAll();
    const used = findProgram();
    return used === target
      ? `Oopsdex ${tag} is installed. VS Code uses it from now on.`
      : `Oopsdex ${tag} is downloaded, but VS Code uses the one in ${used}.`;
  } catch (err) {
    if (token.isCancellationRequested) {
      return ""; // the user stopped it
    }
    throw err;
  } finally {
    clearTimeout(stop);
  }
}

// updateInTerminal updates a copy that the user installed. The program knows the command
// for that. It is only pasted into the terminal: nothing runs until the user presses Enter.
async function updateInTerminal(program) {
  const run = await start(program, ["update"], { timeout: EXPLAIN_TIMEOUT });
  const command = oopsdex.updateCommand(run.stdout);
  if (!command) {
    const line = (run.stdout.trim() || run.stderr.trim()).split(/\r?\n/)[0];
    if (run.code === 0 && line) {
      return line; // like "You have v0.22.0. It is the newest version."
    }
    throw new Error(line || `${program} didn't say how to update it`);
  }
  const terminal = vscode.window.createTerminal({ name: "Oopsdex update" });
  terminal.show();
  terminal.sendText(command, false);
  waitForUpdate(program);
  return "The command for the update is in the terminal. Press Enter there to run it.";
}

// waitForUpdate checks everything again when the file of the program has changed, for at
// most 15 minutes.
function waitForUpdate(program) {
  stopWaiting?.();
  let done;
  const changed = (now) => {
    clearTimeout(done);
    if (now.size === 0) {
      return;
    }
    // The download writes the file bit by bit. It is complete when it stops changing.
    done = setTimeout(async () => {
      const run = await start(program, ["version"], { timeout: EXPLAIN_TIMEOUT });
      const version = run.code === 0 && oopsdex.versionFrom(run.stdout);
      if (version) {
        stopWaiting?.();
        output.appendLine(`Updated ${program} to ${version}`);
        vscode.window.showInformationMessage(`Oopsdex ${version} is installed.`);
        refreshCommand();
      }
    }, 3000);
  };
  fs.watchFile(program, { interval: 1000 }, changed);
  const end = setTimeout(() => stopWaiting?.(), 15 * 60_000);
  stopWaiting = () => {
    clearTimeout(done);
    clearTimeout(end);
    fs.unwatchFile(program, changed);
    stopWaiting = undefined;
  };
}

// latestTag asks GitHub for the version of the newest release: releases/latest leads to
// the page of its tag.
async function latestTag(signal) {
  const res = await get(oopsdex.LATEST, signal);
  res.resume();
  const tag = oopsdex.tagFrom(res.headers.location ? new URL(res.headers.location, oopsdex.LATEST).toString() : "");
  if (!tag) {
    throw new Error(`GitHub didn't say which release is the newest (status ${res.statusCode})`);
  }
  return tag;
}

// download gets a file of a release, following the redirects to GitHub's servers only. It
// returns the file, or with file, writes it there and returns its sha256.
async function download(address, limit, signal, file) {
  for (let hop = 0; hop < 5; hop++) {
    if (!oopsdex.allowedDownload(address, hop === 0)) {
      throw new Error(`the download went to ${new URL(address).host}, which isn't GitHub`);
    }
    const res = await get(address, signal);
    if ([301, 302, 303, 307, 308].includes(res.statusCode) && res.headers.location) {
      res.resume();
      address = new URL(res.headers.location, address).toString();
      continue;
    }
    if (res.statusCode !== 200) {
      res.resume();
      throw new Error(`GitHub answered ${res.statusCode} for ${path.posix.basename(new URL(address).pathname)}`);
    }
    if (Number(res.headers["content-length"]) > limit) {
      res.destroy();
      throw new Error("the file is too big");
    }
    const hash = crypto.createHash("sha256");
    const chunks = [];
    const out = file ? fs.openSync(file, "w") : undefined;
    try {
      let size = 0;
      for await (const chunk of res) {
        size += chunk.length;
        if (size > limit) {
          res.destroy();
          throw new Error("the file is too big");
        }
        hash.update(chunk);
        if (out === undefined) {
          chunks.push(chunk);
        } else {
          fs.writeSync(out, chunk);
        }
      }
    } finally {
      if (out !== undefined) {
        fs.closeSync(out);
      }
    }
    return file ? hash.digest("hex") : Buffer.concat(chunks);
  }
  throw new Error("too many redirects");
}

function get(address, signal) {
  return new Promise((resolve, reject) => {
    const req = https.get(address, {
      headers: { "User-Agent": "oopsdex-vscode", Accept: "*/*" },
      timeout: 30_000,
      signal,
    }, resolve);
    req.on("timeout", () => req.destroy(new Error("GitHub didn't answer in time")));
    req.on("error", (err) => reject(err.name === "AbortError" ? new Error("stopped") : err));
  });
}

// findProgram returns the full path of oopsdex, or "". oopsdex.path can only be set in the
// user settings (its scope is "machine"), so an opened project can't choose the program.
// The downloaded copy is used only without oopsdex.path and when there is none in PATH.
function findProgram() {
  const found = oopsdex.findProgram({
    setting: pathSetting(),
    platform: process.platform,
    env: process.env,
    home: os.homedir(),
    downloaded: downloaded(),
    isFile: (file) => {
      try {
        return fs.statSync(file).isFile();
      } catch {
        return false;
      }
    },
  });
  if (found !== lastFound) {
    lastFound = found;
    vscode.commands.executeCommand("setContext", "oopsdex.found", Boolean(found));
  }
  return found;
}

function pathSetting() {
  return vscode.workspace.getConfiguration("oopsdex").get("path", "");
}

function pathProblem() {
  return oopsdex.pathProblem(pathSetting(), process.platform);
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
  missingNow = true;
  updateStatus();
  if (toldMissing && !manual) {
    return;
  }
  toldMissing = true;
  const forMe = "Install it for me";
  const page = "Open the install page";
  const settings = "Set the path";
  const problem = pathProblem();
  const buttons = problem ? [settings]
    : oopsdex.releaseName(process.platform, process.arch) && downloaded() ? [forMe, page, settings] : [page, settings];
  const choice = await vscode.window.showWarningMessage(problem ||
    "Oopsdex isn't installed, or VS Code can't find it. Install it, or set oopsdex.path in your user settings.",
    ...buttons);
  if (choice === forMe) {
    installCommand(false);
  } else if (choice === page) {
    vscode.env.openExternal(vscode.Uri.parse(oopsdex.INSTALL));
  } else if (choice === settings) {
    vscode.commands.executeCommand("workbench.action.openSettings", "oopsdex.path");
  }
}

// failed reports that the program couldn't do something. If the program is too old for it,
// that is the reason, and what to do is the update.
async function failed(program, message, manual) {
  const run = await start(program, ["version"], { timeout: EXPLAIN_TIMEOUT });
  const old = oopsdex.tooOld(oopsdex.versionFrom(run.stdout));
  if (!old) {
    return report(message, manual);
  }
  output.appendLine(message);
  return report(old, manual, "Update the program", () => installCommand(true));
}

// report writes a problem into the output panel, and shows its first line if the user asked
// for something or it is new.
async function report(message, manual, button = "Show output", click = () => output.show(true)) {
  output.appendLine(message);
  if (!manual && message === lastError) {
    return;
  }
  lastError = message;
  const choice = await vscode.window.showWarningMessage(message.split(/\r?\n/)[0], button);
  if (choice) {
    click();
  }
}

module.exports = { activate, deactivate, provideCodeActions };
