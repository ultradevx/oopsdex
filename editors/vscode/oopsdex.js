// The part of the extension that doesn't need VS Code: it finds the program, builds its
// arguments, reads what it prints and writes the texts. The tests run it with node --test.
"use strict";

const path = require("node:path");

const WEBSITE = "https://oopsdex.ultradevx.dev/";
const INSTALL = WEBSITE + "install/";
const NEW_ENTRY = "https://github.com/ultradevx/oopsdex/issues/new/choose";
const MARK = "oopsdex:ignore";

// programName is the name of the program on this system.
function programName(platform) {
  return platform === "win32" ? "oopsdex.exe" : "oopsdex";
}

// findProgram returns the full path of oopsdex, or "" if it isn't there. setting is
// oopsdex.path. Without it, it looks in the folders of PATH, but only in full paths: a
// relative one like "." would start a program that the open project contains. downloaded
// is the copy that the extension downloaded, used only when nothing else is there. A wrong
// setting gives "", and pathProblem says why: another program than the one that the user
// chose would be a surprise.
function findProgram({ setting, platform, env, home, isFile, downloaded }) {
  const p = platform === "win32" ? path.win32 : path.posix;
  setting = cleanPath(setting);
  if (setting) {
    if (home && (setting === "~" || setting.startsWith("~/") || setting.startsWith("~\\"))) {
      setting = p.join(home, setting.slice(1));
    }
    // Also the folder of the program, and on Windows its name without .exe.
    const files = [setting, p.join(setting, programName(platform)), ...(platform === "win32" ? [setting + ".exe"] : [])];
    return p.isAbsolute(setting) && files.find(isFile) || "";
  }
  // On Windows, the name can be "Path".
  const key = Object.keys(env).find((k) => (platform === "win32" ? k.toUpperCase() === "PATH" : k === "PATH"));
  const name = programName(platform);
  for (let dir of (key ? env[key] : "").split(p.delimiter)) {
    dir = dir.trim().replace(/^"(.*)"$/, "$1");
    if (dir && p.isAbsolute(dir) && isFile(p.join(dir, name))) {
      return p.join(dir, name);
    }
  }
  return downloaded && p.isAbsolute(downloaded) && isFile(downloaded) ? downloaded : "";
}

// cleanPath takes away the quotes that "Copy as path" on Windows puts around a path.
function cleanPath(setting) {
  return String(setting || "").trim().replace(/^(["'])(.*)\1$/, "$2").trim();
}

// pathProblem says what is wrong with oopsdex.path when findProgram found nothing with it.
// "" if the setting is empty: then the program isn't installed.
function pathProblem(setting, platform) {
  setting = cleanPath(setting);
  if (!setting) {
    return "";
  }
  const p = platform === "win32" ? path.win32 : path.posix;
  const full = p.isAbsolute(setting) || /^~([\\/]|$)/.test(setting);
  return `The setting oopsdex.path is "${setting}", but ` + (full ? "there is no program there." : "it must be a full path.") +
    " Correct it. Or make it empty, and Oopsdex looks in your PATH.";
}

// localFolder is where an extension folder of VS Code is on this disk, or "". On a desktop,
// VS Code names it vscode-userdata:/…, and not file:/….
function localFolder(uri) {
  return ["file", "vscode-userdata"].includes(uri.scheme) ? uri.fsPath : "";
}

// checkArgs are the arguments for checking a folder. Each value is one argument, and the
// program is started without a shell, so a folder name can't run a command.
function checkArgs(folder, exclude) {
  const args = ["check", "--json"];
  for (const pattern of exclude || []) {
    if (typeof pattern === "string" && pattern.trim()) {
      args.push("--exclude=" + pattern.trim());
    }
  }
  // The folder always comes from VS Code as a full path. If not, a name that starts
  // with "-" would be read as an option.
  args.push(folderArg(folder));
  return args;
}

// explainArgs are the arguments for explaining an error. The text goes to standard input.
function explainArgs() {
  return ["explain", "--json"];
}

// result turns what the program did into { ok, list } or { ok: false, message }. codes are
// the exit codes that still print JSON. A missing program is handled before this.
function result(run, codes) {
  if (run.timedOut) {
    return { ok: false, message: "Oopsdex took too long and was stopped." };
  }
  if (run.tooLong) {
    return { ok: false, message: "Oopsdex printed more than the extension can read." };
  }
  if (!codes.includes(run.code)) {
    const said = String(run.stderr || "").trim().replace(/^Error:\s*/, "");
    return { ok: false, message: said || `Oopsdex stopped with exit code ${run.code}.` };
  }
  let list;
  try {
    list = JSON.parse(run.stdout);
  } catch {
    list = undefined;
  }
  if (!Array.isArray(list)) {
    return { ok: false, message: "Oopsdex didn't print JSON. Is oopsdex.path the right program, and is it up to date?" };
  }
  return { ok: true, list: list.filter((item) => item && typeof item === "object") };
}

// parseCheck reads the output of check --json. Exit code 0 means nothing found, 1 means
// possible problems. A folder without code is no error here: there is just nothing to show.
function parseCheck(run) {
  const r = result(run, [0, 1]);
  if (!r.ok) {
    if (r.message.startsWith("found no code in ")) {
      return { ok: true, problems: [], note: r.message };
    }
    return r;
  }
  const problems = r.list
    .filter((p) => typeof p.file === "string" && p.file && Number.isInteger(p.line) && p.line > 0)
    .map((p) => ({
      file: p.file,
      line: p.line,
      text: str(p.text),
      id: str(p.id),
      title: str(p.title) || "Possible security problem",
      risk: str(p.risk),
      fix: str(p.fix),
      tests: tests(p.tests),
      links: strings(p.links),
      autofix: autofix(p.autofix),
    }));
  return { ok: true, problems };
}

// parseExplain reads the output of explain --json. Exit code 0 means explained, 1 means
// no known error found.
function parseExplain(run) {
  const r = result(run, [0, 1]);
  if (!r.ok) {
    return r;
  }
  const findings = r.list
    .filter((f) => typeof f.title === "string" && f.title)
    .map((f) => ({
      id: str(f.id),
      title: f.title,
      text: str(f.text),
      cause: str(f.cause),
      fix: str(f.fix),
      tests: tests(f.tests),
      links: strings(f.links),
    }));
  return { ok: true, findings };
}

// autofix reads the certain fix of a problem: { title, line, old, new }, where old and new
// are the whole line before and after. null if there is none or it isn't complete.
function autofix(v) {
  if (!v || typeof v !== "object" || typeof v.title !== "string" || !v.title.trim() ||
    !Number.isInteger(v.line) || v.line < 1 || typeof v.old !== "string" || typeof v.new !== "string" ||
    /[\r\n]/.test(v.old + v.new) || v.old === v.new) {
    return null;
  }
  return { title: v.title.trim(), line: v.line, old: v.old, new: v.new };
}

// tests reads what ran on a real app: [{ steps, date, with, row }]. It is undefined if nobody knows:
// an older program doesn't say it, and neither does the check of a plugin.
function tests(v) {
  if (!Array.isArray(v)) {
    return undefined;
  }
  return v.filter((t) => t && typeof t === "object" && /^\d{4}-\d\d-\d\d$/.test(t.date))
    .map((t) => ({ steps: Array.isArray(t.steps) ? t.steps.filter(Number.isInteger) : [], date: t.date, with: strings(t.with), ...row(t.row) }));
}

// row reads which other versions of a program ran: { program, works, fails }. Most tests have none.
function row(v) {
  const works = strings(v?.works);
  return works.length && str(v.program) ? { row: { program: v.program, works, fails: strings(v.fails) } } : {};
}

// autofixEdit says what "Fix it" does with the line as it is in the editor now: { line, text }
// to replace line (from 0) with text, { stale: true } if the line isn't the one that was
// checked anymore, or null without a certain fix.
function autofixEdit(fix, current) {
  if (!fix) {
    return null;
  }
  if (current !== fix.old) {
    return { stale: true };
  }
  return { line: fix.line - 1, text: fix.new };
}

// problemsNow returns the problems with the lines that they have in the editor now. before are
// the lines of the file that was checked, now the ones in the editor. A line that changed
// since the check has no problem until the next check. The text of a problem can't say that:
// it is shortened, and without passwords.
function problemsNow(problems, before, now) {
  const at = lineMap(before, now);
  const moved = (line) => {
    const to = at(line - 1);
    return to === undefined ? undefined : to + 1;
  };
  return problems.map((p) => ({
    ...p,
    line: moved(p.line),
    autofix: p.autofix && { ...p.autofix, line: moved(p.autofix.line) ?? p.autofix.line },
  })).filter((p) => p.line !== undefined);
}

// sameLine says if a line can be the one of this text, as oopsdex check printed it: without the
// spaces around it, a long line cut with "…", and secrets written as [hidden].
function sameLine(text, line) {
  const current = String(line ?? "").trim();
  const cut = text.endsWith("…");
  const parts = (cut ? text.slice(0, -1) : text).split("[hidden]");
  if (!current.startsWith(parts[0])) {
    return false;
  }
  let at = parts[0].length;
  for (const part of parts.slice(1)) {
    const found = current.indexOf(part, at);
    if (found < 0) {
      return false;
    }
    at = found + part.length;
  }
  return cut || (parts.length === 1 ? current === parts[0] : current.endsWith(parts[parts.length - 1]));
}

// lineMap returns a function that finds a line of before in now (both from 0), or undefined.
// The lines above the first change and below the last one are the same, only moved. Between
// them, a line is still there if its text is there as often as before.
function lineMap(before, now) {
  if (before.length === 0) {
    return (line) => line; // the file couldn't be read, so nothing says where the line is
  }
  const shorter = Math.min(before.length, now.length);
  let above = 0;
  while (above < shorter && before[above] === now[above]) {
    above++;
  }
  let below = 0;
  while (below < shorter - above && before[before.length - 1 - below] === now[now.length - 1 - below]) {
    below++;
  }
  // Without the spaces around it: a line that only moved to the right is the same code.
  const places = (lines) => {
    const found = new Map();
    for (let i = above; i < lines.length - below; i++) {
      const text = lines[i].trim();
      if (!found.has(text)) {
        found.set(text, []);
      }
      found.get(text).push(i);
    }
    return found;
  };
  let old, there; // only made if they are needed, and once for all problems of a file
  return (line) => {
    if (line < above) {
      return line;
    }
    if (line >= before.length - below) {
      return line < before.length ? line + now.length - before.length : undefined;
    }
    old ??= places(before);
    there ??= places(now);
    const text = before[line].trim();
    const [was, is] = [old.get(text), there.get(text)];
    return was.length === is?.length ? is[was.indexOf(line)] : undefined;
  };
}

// SKIPPED are folders that oopsdex check never reads and that tools write to all the time.
// internal/project/project.go has the whole list.
const SKIPPED = new Set([".git", "node_modules", "vendor", ".venv", "venv", "__pycache__", "dist", "build", "target",
  "coverage", ".next", ".nuxt", "Pods", "DerivedData", ".gradle", ".dart_tool", "obj"]);

// worthACheck says if a change of this file outside of VS Code can change what the check
// finds. file is relative to the project. A log or a database changes all the time, and has no
// code. Without an ending, it can be a whole folder that came or went.
function worthACheck(file) {
  const parts = String(file).split(/[\\/]/);
  if (parts.some((p) => SKIPPED.has(p)) || /(^|\/)storage\/framework\//.test(parts.join("/"))) {
    return false;
  }
  const base = parts[parts.length - 1];
  return !path.extname(base) || /\.json$/i.test(base) || commentStyle("", base) !== null;
}

// showArgs are the arguments to print one entry of the handbook. null for an ID that
// could be read as an option or isn't one.
function showArgs(id) {
  if (typeof id !== "string" || !/^[a-z0-9][a-z0-9._/-]*$/i.test(id) || id.includes("..")) {
    return null;
  }
  return ["show", "--json", id];
}

// parseShow reads the output of show --json: one entry. Exit code 0 means found.
function parseShow(run) {
  if (run.timedOut || run.tooLong || run.code !== 0) {
    return result(run, [0]);
  }
  let e;
  try {
    e = JSON.parse(run.stdout);
  } catch {
    e = undefined;
  }
  if (!e || typeof e !== "object" || Array.isArray(e) || typeof e.title !== "string" || !e.title) {
    return { ok: false, message: "Oopsdex didn't print an entry. Is it up to date?" };
  }
  return {
    ok: true,
    entry: {
      id: str(e.id), kind: str(e.kind), title: e.title, cause: str(e.cause), risk: str(e.risk),
      fix: str(e.fix), tests: tests(e.tests), links: strings(e.links),
    },
  };
}

// AREAS are the lines of oopsdex doctor. Those with online need the internet, so they are
// only checked when the user asks for it. details are the arguments that show the whole
// result of a line, in front of the folder.
const AREAS = {
  Code: { view: "problems" },
  Logs: { view: "logs" },
  Addresses: { details: ["watch"] },
  Packages: { details: ["packages"], online: true },
  Versions: { details: ["check", "--online"], online: true },
  Services: { details: ["scan"], online: true },
  Oopsdex: { online: true },
};

// folderArg keeps a folder name from being read as an option.
function folderArg(folder) {
  return folder.startsWith("-") ? "./" + folder : folder;
}

// healthArgs are the arguments for looking at a project from every side.
function healthArgs(folder, exclude, online) {
  const args = ["doctor", "--json"];
  if (!online) {
    args.push("--offline");
  }
  // The same as for check: --exclude=… and the folder.
  return [...args, ...checkArgs(folder, exclude).slice(2)];
}

// detailsArgs are the arguments that show everything about one area, or null.
function detailsArgs(area, folder) {
  const args = Object.hasOwn(AREAS, area) && AREAS[area].details;
  return args ? [...args, folderArg(folder)] : null;
}

// parseHealth reads the output of doctor --json. logs is undefined if the program is too
// old to list the errors in the logs.
function parseHealth(run) {
  if (run.timedOut || run.tooLong || ![0, 1].includes(run.code)) {
    return result(run, []);
  }
  let d;
  try {
    d = JSON.parse(run.stdout);
  } catch {
    d = undefined;
  }
  if (!d || typeof d !== "object" || !Array.isArray(d.areas)) {
    return { ok: false, message: "Oopsdex didn't print the health of the project. Is it up to date?" };
  }
  const areas = d.areas
    .filter((a) => a && typeof a.area === "string" && a.area)
    .map((a) => ({
      area: a.area,
      status: ["ok", "warning", "problem"].includes(a.status) ? a.status : "skipped",
      summary: str(a.summary),
      details: Boolean(str(a.command)) && Boolean(detailsArgs(a.area, "/")),
    }));
  const logs = Array.isArray(d.logs)
    ? d.logs
      .filter((l) => l && typeof l.file === "string" && fileParts(l.file) && typeof l.title === "string" && l.title)
      .map((l) => ({
        file: l.file,
        id: str(l.id),
        title: l.title,
        line: Number.isInteger(l.line) && l.line > 0 ? l.line : 0,
        count: Number.isInteger(l.count) && l.count > 0 ? l.count : 1,
      }))
    : undefined;
  return { ok: true, health: { project: str(d.project), frameworks: strings(d.frameworks), areas, logs } };
}

// mergeHealth takes over what the last online check said about the areas that an offline
// check leaves out, so that a save doesn't clear them. online is when that was.
function mergeHealth(old, fresh, online, now) {
  if (online) {
    return { ...fresh, online: now };
  }
  if (!old || !old.online) {
    return { ...fresh, online: undefined };
  }
  const before = new Map(old.areas.map((a) => [a.area, a]));
  return {
    ...fresh,
    online: old.online,
    areas: fresh.areas.map((a) => (AREAS[a.area]?.online && before.has(a.area) ? before.get(a.area) : a)),
  };
}

// healthRows are the rows of "Project health" for one folder.
function healthRows(health) {
  const rows = [{
    kind: "project",
    label: health.project || "This project",
    description: health.frameworks.join(", "),
    tooltip: health.frameworks.length > 0 ? "What Oopsdex found in this project." : "Oopsdex knows no framework in this project.",
  }];
  for (const a of health.areas) {
    const online = Boolean(AREAS[a.area]?.online);
    if (online && !health.online) {
      continue; // one row below stands for all of them
    }
    rows.push({
      kind: "area",
      area: a.area,
      status: a.status,
      label: a.area,
      // A view below lists what comes after the number.
      description: AREAS[a.area]?.view ? a.summary.replace(/^(\d+ [^:]*?)(:| in ).*$/s, "$1") : a.summary,
      tooltip: a.summary + (online ? `\nChecked online at ${time(health.online)}.` : ""),
      details: a.details,
      view: AREAS[a.area]?.view || "",
    });
  }
  if (!health.online) {
    rows.push({
      kind: "online",
      label: "Check online",
      description: "packages, versions and services",
      tooltip: "These need the internet, so Oopsdex only checks them when you ask for it.",
    });
  }
  return rows;
}

// shortPlace splits a file into its name and its folder, for a row.
function shortPlace(file) {
  const dir = path.posix.dirname(file);
  return { name: path.posix.basename(file), dir: dir === "." ? "" : dir };
}

// problemGroups puts the problems of all folders together by check, in the order they come.
// Each place keeps its problem and what the caller added to it, like the folder.
function problemGroups(problems) {
  const groups = new Map();
  for (const p of problems) {
    const key = p.id || p.title;
    if (!groups.has(key)) {
      groups.set(key, { id: p.id, label: p.title, places: [] });
    }
    const { name, dir } = shortPlace(p.file);
    groups.get(key).places.push({
      problem: p,
      label: name,
      description: `line ${p.line}` + (dir ? `, ${dir}` : ""),
      tooltip: `${p.file}:${p.line}\n${p.text}`.trim(),
      canFix: Boolean(p.autofix),
    });
  }
  return [...groups.values()].map((g) => ({ ...g, description: g.places.length > 1 ? String(g.places.length) : "" }));
}

// logGroups puts the known errors of the logs together by file.
function logGroups(logs) {
  const files = new Map();
  for (const l of logs) {
    const key = JSON.stringify([l.folder ? String(l.folder) : "", l.file]);
    if (!files.has(key)) {
      const { name, dir } = shortPlace(l.file);
      files.set(key, { label: name, description: dir, tooltip: l.file, errors: [] });
    }
    const often = l.count > 1 ? `${l.count} times` : "";
    const where = l.line ? `${l.count > 1 ? "last in " : ""}line ${l.line}` : "";
    files.get(key).errors.push({ log: l, label: l.title, description: [often, where].filter(Boolean).join(", "), tooltip: l.title });
  }
  return [...files.values()];
}

// certainFixes are the problems that "Fix all" changes: the ones with a certain fix, at most
// one for each line. Another one on the same line comes with the next check.
function certainFixes(problems) {
  const seen = new Set();
  return problems.filter((p) => {
    const key = p.autofix && JSON.stringify([p.folder ? String(p.folder) : "", p.file, p.autofix.line]);
    if (!key || seen.has(key)) {
      return false;
    }
    seen.add(key);
    return true;
  });
}

// redactSummary is what redact says at the end, without the name of the program.
function redactSummary(stderr) {
  const last = String(stderr).trim().split(/\r?\n/).filter(Boolean).pop() || "";
  const text = last.replace(/^oopsdex:\s*/, "").trim();
  return text ? "Oopsdex " + text : "";
}

function str(v) {
  return typeof v === "string" ? v : "";
}

function strings(v) {
  return Array.isArray(v) ? v.filter((s) => typeof s === "string" && s) : [];
}

// fileParts splits a file name from check, which is relative and uses "/", into its parts.
// It returns null for a name that leaves the folder.
function fileParts(file) {
  const parts = file.split("/").filter((s) => s && s !== ".");
  if (parts.length === 0 || parts.includes("..") || path.posix.isAbsolute(file) || /^[a-zA-Z]:/.test(file)) {
    return null;
  }
  return parts;
}

// LEFT_OUT are examples that aren't in the extension. The keys in them aren't real, but they look
// real, and the stores for extensions refuse a file with a key. The .env needs a Git repository
// around it, so alone it has no problem.
const LEFT_OUT = new Set(["ai-service-key.sh", "aws-access-key.js", "aws-access-key.tf", "github-token.sh",
  "private-key.json", "stripe-live-key.php", "settings-file-in-git/.env"].map((file) => `secrets/${file}`));

// parseExamples reads the tables in examples/security/README.md: { group, title, file } for
// each example, where group is the heading above the table.
function parseExamples(readme) {
  const examples = [];
  let group = "";
  for (const line of readme.split(/\r?\n/)) {
    group = line.match(/^## (.+)$/)?.[1] ?? group;
    const row = line.match(/^\| (.+?) \| \[`(.+?)`\]\(\2\) \|/);
    if (row && fileParts(row[2]) && !LEFT_OUT.has(row[2])) {
      examples.push({ group, title: row[1], file: row[2] });
    }
  }
  return examples;
}

// exampleFolder is the name of the folder for one example, so that each is checked alone.
function exampleFolder(file) {
  return file.replace(/[^\w.-]+/g, "-");
}

// pageLink is the address of an entry on the website. Security checks have IDs that start
// with "security/", errors don't.
function pageLink(id) {
  if (!id) {
    return "";
  }
  const where = id.startsWith("security/") ? id : "errors/" + id;
  return WEBSITE + where.split("/").map(encodeURIComponent).join("/") + "/";
}

// searchLink searches the website for the first line of a text.
function searchLink(text) {
  const first = String(text).split(/\r?\n/).map((s) => s.trim()).find(Boolean) || "";
  const words = first.slice(0, 100).trim();
  return WEBSITE + "errors/" + (words ? "?" + new URLSearchParams({ find: words }) : "");
}

// diagnosticMessage is what VS Code shows for a problem in the Problems panel: the title.
// The risk and the fix are in the hover.
function diagnosticMessage(p) {
  return p.title;
}

// compilerText is the text of an error from another tool, as the tool prints it, so that
// the handbook can match it: TypeScript and JavaScript give the number and the message in
// two parts, and the handbook has them together, like "error TS2322: ...". code can be a
// number, a string, or an object with the number in value, as some extensions give it.
function compilerText({ source, code, message }) {
  const value = code && typeof code === "object" ? code.value : code;
  const text = String(message || "").trim();
  if ((source === "ts" || source === "js") && value !== undefined && value !== null && value !== "") {
    return `error TS${value}: ${text}`;
  }
  return text;
}

// hoverMarkdown is the hover of the problems on one line: the title, the risk, the fix and
// a link to the page. It is shown without trust and without HTML, so the handbook text
// can't run commands.
function hoverMarkdown(problems) {
  return problems.map((p) => {
    const parts = [`**${escape(p.title)}**`];
    if (p.risk) {
      parts.push("**Risk:** " + p.risk);
    }
    if (p.fix) {
      parts.push("**Fix:**\n\n" + withLabels(p.fix, p.tests));
    }
    const page = pageLink(p.id);
    const more = [];
    if (page) {
      more.push(`[Open the page on the website](${page})`);
    }
    more.push(`If this line is fine, add a comment with \`${MARK}\` and the reason.`);
    parts.push(more.join(" · "));
    return parts.join("\n\n");
  }).join("\n\n---\n\n");
}

// inlineText is the short message at the end of a line with problems.
function inlineText(problems) {
  if (problems.length === 0) {
    return "";
  }
  let text = "⚠ " + problems[0].title.replace(/\s+/g, " ").trim();
  if (text.length > 90) {
    text = text.slice(0, 89).trimEnd() + "…";
  }
  return problems.length > 1 ? `${text} (and ${problems.length - 1} more)` : text;
}

// statusBar is the text, tooltip and kind of click of the status bar item. state has
// running, missing, problem (what is wrong with oopsdex.path), count (problems in all folders)
// and checked (a Date, or undefined).
function statusBar({ running, missing, problem, count, checked }) {
  if (running) {
    return { text: "$(sync~spin) Oopsdex", tooltip: "Oopsdex is checking the project…", click: "none" };
  }
  if (missing) {
    return { text: "$(warning) Oopsdex", tooltip: problem || "The program oopsdex isn't installed. Click to install it.",
      click: "install" };
  }
  const when = checked ? `Last checked at ${time(checked)}.` : "Not checked yet.";
  if (count > 0) {
    const n = count === 1 ? "1 problem" : `${count} problems`;
    return { text: `$(shield) Oopsdex: ${n}`, tooltip: `Oopsdex found ${n}. ${when} Click to see them.`,
      click: "problems" };
  }
  return { text: "$(shield) Oopsdex", tooltip: `${checked ? "Oopsdex found no known problems. " : ""}${when} ` +
    "Click to check the project.", click: "check" };
}

function time(d) {
  return [d.getHours(), d.getMinutes()].map((n) => String(n).padStart(2, "0")).join(":");
}

// fence returns ``` or longer, so that the text can't end the code block.
function fence(text) {
  let longest = 0;
  for (const run of String(text).match(/`+/g) || []) {
    longest = Math.max(longest, run.length);
  }
  return "`".repeat(Math.max(3, longest + 1));
}

function codeBlock(text) {
  const f = fence(text);
  return `${f}text\n${text}\n${f}`;
}

// escape keeps a title from being read as Markdown or HTML.
function escape(text) {
  return String(text).replace(/[\\`*_{}[\]<>#|&]/g, (c) => (c === "&" ? "&amp;" : "\\" + c));
}

const STEP = /^([0-9]+)\. /;
const MONTHS = ["Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"];

// withLabels adds a line below each step of a fix: when it fixed the problem on a real app and with
// which versions, or that it isn't tested yet. WithLabels in internal/handbook/tested.go does the same
// for the terminal. Both must pass the examples in internal/handbook/testdata/labels.json.
function withLabels(fix, tests) {
  if (!tests) {
    return fix;
  }
  const withSteps = tests.filter((t) => t.steps?.length);
  if (withSteps.length === 0) {
    return `${fix}\n\n${tests.length ? `✓ A part of this fix ran${ranOn(tests[0])}` : "○ Not tested on a real app yet"}`;
  }
  const lines = fix.split("\n");
  const steps = []; // each with its number, its first line and the line after its last one
  let open = false;
  lines.forEach((line, i) => {
    const start = STEP.exec(line);
    if (start) {
      steps.push({ number: Number(start[1]), indent: start[0].length, first: i, end: i + 1 });
      open = true;
    } else if (line.startsWith(" ") && open) {
      steps.at(-1).end = i + 1;
    } else if (line) {
      open = false;
    }
  });
  const out = [];
  let next = 0; // the first line that isn't in out yet
  for (const s of steps) {
    out.push(...lines.slice(next, s.end));
    next = s.end;
    if (!out.at(-1).trim().startsWith("```")) {
      if (lines.slice(s.first, s.end).some((line) => /^ +([0-9]+\.|-) /.test(line))) {
        out.push(""); // or Markdown would make the label a part of the last item
      } else {
        out[out.length - 1] += "  "; // in Markdown, this starts a new line
      }
    }
    out.push(stepLabel(s.number, withSteps).map((line) => " ".repeat(s.indent) + line).join("  \n"));
  }
  return [...out, ...lines.slice(next)].join("\n");
}

// stepLabel gives the line for one step, and a second one if it ran with several versions. If a step
// ran in several tests, the one with the fewest other steps says the most about it. When several
// steps ran together, the second line only stands below the last one, because it is about all of them.
function stepLabel(number, tests) {
  const [best] = tests.filter((t) => t.steps.includes(number)).sort((a, b) => a.steps.length - b.steps.length);
  if (!best) {
    return ["○ Not tested yet"];
  }
  const more = best.row && number === Math.max(...best.steps) ? [rowLabel(best.row)] : [];
  const others = best.steps.filter((n) => n !== number);
  if (others.length === 0) {
    return [`✓ Fixed it${ranOn(best)}`, ...more];
  }
  return [`✓ Fixed it together with step${others.length > 1 ? "s" : ""} ${together(others)}${ranOn(best)}`, ...more];
}

// rowLabel is like "✓ Works with Node.js 20.11.0 and 22.24.0. ✗ Doesn't work with 21.1.0."
function rowLabel({ program, works, fails }) {
  return `✓ Works with ${program} ${together(works)}.${fails?.length ? ` ✗ Doesn't work with ${together(fails)}.` : ""}`;
}

// together is like "1, 3 and 4".
const together = (list) => [list.slice(0, -1).join(", "), list.at(-1)].filter(Boolean).join(" and ");

function ranOn(test) {
  const [year, month, day] = test.date.split("-").map(Number);
  return ` on Linux on ${day} ${MONTHS[month - 1]} ${year}, with ${test.with.join(", ")}`;
}

// entryMarkdown is the page for one whole entry of the handbook, from show --json.
function entryMarkdown(e) {
  const parts = [`# ${escape(e.title)}`];
  if (e.risk) {
    parts.push("## Risk\n\n" + e.risk);
  }
  if (e.cause) {
    parts.push("## Cause\n\n" + e.cause);
  }
  if (e.fix) {
    parts.push("## Fix\n\n" + withLabels(e.fix, e.tests));
  }
  const more = e.links.map((l) => `- <${l}>`);
  const page = pageLink(e.id);
  if (page) {
    more.push(`- [This entry on the Oopsdex website](${page})`);
  }
  if (e.kind === "security") {
    more.push(`- If a line is fine, add a comment with \`${MARK}\` and the reason.`);
  }
  if (more.length) {
    parts.push("## More\n\n" + more.join("\n"));
  }
  return parts.join("\n\n") + "\n";
}

// The commands that a fix may give to paste into the terminal. Only installs and tools of
// a project, never anything that deletes or needs sudo.
const COMMANDS = [
  /^npm (install|i|ci|uninstall|update|rebuild|run) /, /^npm (install|ci|rebuild)$/, /^(pnpm|yarn) (add|remove) /,
  /^(pnpm|yarn) install( |$)/, /^(pip|pip3) install /, /^python3? -m pip install /,
  /^composer (require|install|update|dump-autoload)( |$)/,
  /^php artisan ((config|route|view|event|cache|optimize):(cache|clear|list)|config:publish|optimize|about|migrate|migrate:status|key:generate|storage:link)( |$)/,
  /^go (get|install|mod tidy|mod download)( |$)/, /^cargo (add|install|update) /,
  /^brew (install|upgrade) /, /^gem install /, /^bundle (install|update|add)( |$)/, /^dotnet add /,
];
const UNSAFE = /\bsudo\b|\brm\b|[|><;&`]|\$\(|\\/;

// DELETES are words of commands that delete something or stop the app, also as the name of a
// script like "npm run db:reset".
const DELETES = /(?<![a-z])(drop|prune|purge|wipe|truncate|flush|destroy|delete|reset|fresh|refresh|rollback|down)(?![a-z])|--(force|hard)\b|\s-f\b/i;

// PLACEHOLDER finds what the user must replace first, like PACKAGE, vendor/package or "...".
const PLACEHOLDER = /(?<![\w.-])[A-Z][A-Z_]+(?![\w.-])|\bvendor\/package\b|\.\.\.|…|[{}]|\byour[-_]|^dotnet add reference |--workspace=/;

// WARNING finds a sentence that says what not to do. "If you don't have it" isn't one.
const WARNING = /(?<!\b(?:I|you|we|they) )\b(don't|do not)\b|\b(never|avoid|careful|instead of)\b/i;

// commandsIn finds up to max commands in a fix that are safe to paste into the terminal. They
// are pasted, never run: the user presses Enter. Only a command that is a step by itself
// counts: after a colon, after "run", alone in its paragraph or in a block. In the middle of a
// sentence it can be a warning, like "migrate:fresh deletes all tables", or only one part of
// the step.
function commandsIn(markdown, max = 3) {
  const found = [];
  const read = (cmd) => cmd.trim().replace(/^\$\s+/, "").replace(/\s+/g, " ");
  const safe = (cmd) => cmd.length <= 200 && COMMANDS.some((re) => re.test(cmd)) &&
    ![UNSAFE, DELETES, PLACEHOLDER].some((re) => re.test(cmd));
  const add = (cmd) => found.includes(cmd) || found.push(cmd);

  let before = ""; // the sentence that ends with a colon in front of a list or a block
  let para = "";
  const flush = () => {
    if (!para) {
      return;
    }
    for (const m of para.matchAll(/(?<!`)(`+)(?!`)(.+?)(?<!`)\1(?!`)/g)) {
      const lead = para.slice(0, m.index).trimEnd();
      const rest = para.slice(m.index + m[0].length).trim();
      const alone = /(:|\brun)$/i.test(lead) ? /^($|[.,;(A-Z"`*])/.test(rest) : !lead && /^\.?$/.test(rest);
      const cmd = read(m[2]);
      if (alone && safe(cmd) && !WARNING.test(before + lastSentence(lead))) {
        add(cmd);
      }
    }
    before = para.endsWith(":") ? lastSentence(para) + " " : "";
    para = "";
  };

  let code = null;
  for (const line of String(markdown).split(/\r?\n/)) {
    const trimmed = line.trim();
    const open = /^(`{3,}|~{3,})\s*([\w-]*)/.exec(trimmed);
    if (code !== null) {
      if (open && trimmed.startsWith(code.fence) && !open[2]) {
        // One line of a block alone, like "npm install" without the "cd" above it, isn't the step.
        if (code.shell && code.lines.every(safe) && !WARNING.test(code.before)) {
          code.lines.forEach(add);
        }
        code = null;
      } else if (trimmed && !trimmed.startsWith("#")) {
        code.lines.push(read(trimmed));
      }
      continue;
    }
    if (open) {
      flush();
      code = { fence: open[1], lines: [], before, shell: ["", "sh", "bash", "shell", "zsh", "console", "terminal", "powershell", "ps", "cmd"]
        .includes(open[2].toLowerCase()) };
      before = "";
      continue;
    }
    const item = /^([-*+]|\d+[.)])\s+/.exec(trimmed);
    if (item) {
      const above = before;
      flush();
      before ||= above; // the sentence above a list is for all of its items
    }
    if (trimmed) {
      para += (para ? " " : "") + (item ? trimmed.slice(item[0].length) : trimmed);
    } else {
      flush();
    }
  }
  flush();
  return found.slice(0, max);
}

// lastSentence is the sentence that a text ends with. "." in a name like .env ends none.
function lastSentence(text) {
  return text.split(/(?<=[.!?])\s+/).pop();
}

// explanation is the Markdown page for explain: the cause and the fix of each known error,
// or a link to the search on the website.
function explanation(text, findings) {
  if (findings.length === 0) {
    const shown = String(text).split(/\r?\n/).slice(0, 20).join("\n").trim();
    return [
      "# Oopsdex doesn't know this error yet",
      codeBlock(shown),
      "The handbook has no entry for it. Maybe a similar one helps: " +
        `[search the website](${searchLink(text)}).`,
      `Solved it? Help the next developer by adding it: <${NEW_ENTRY}>`,
      "(Remove passwords, keys and personal data before you share an error.)",
      "",
    ].join("\n\n");
  }
  const pages = findings.map((f) => {
    const parts = [`# ${escape(f.title)}`];
    if (f.text) {
      parts.push(codeBlock(f.text));
    }
    if (f.cause) {
      parts.push("## Cause\n\n" + f.cause);
    }
    if (f.fix) {
      parts.push("## Fix\n\n" + withLabels(f.fix, f.tests));
    }
    const more = f.links.map((l) => `- <${l}>`);
    const page = pageLink(f.id);
    if (page) {
      more.push(`- [This error on the Oopsdex website](${page})`);
    }
    if (more.length) {
      parts.push("## More\n\n" + more.join("\n"));
    }
    return parts.join("\n\n");
  });
  return pages.join("\n\n---\n\n") + "\n";
}

// Comment styles. "above" puts the comment on a new line above, for files where a comment
// at the end of a line would become part of the value, like in .env or Dockerfile.
const STYLES = {
  slash: { start: "// ", end: "" },
  hash: { start: "# ", end: "" },
  hashAbove: { start: "# ", end: "", above: true },
  semicolonAbove: { start: "; ", end: "", above: true },
  dash: { start: "-- ", end: "" },
  markup: { start: "<!-- ", end: " -->", markup: true },
  markdown: { start: "<!-- ", end: " -->" },
  blade: { start: "{{-- ", end: " --}}" },
  erb: { start: "<%# ", end: " %>" },
  css: { start: "/* ", end: " */" },
  php: { start: "// ", end: "", php: true },
  jsx: { start: "// ", end: "", jsx: true },
  web: { web: true }, // HTML, Vue or Svelte: depends on the part of the file
};

// These end with the line, so where they stand counts.
const LINE_COMMENTS = Object.values(STYLES).filter((s) => s.end === "");

const LANGUAGES = {
  slash: [
    "javascript", "typescript", "go", "rust", "java", "kotlin", "swift", "dart", "csharp", "c", "cpp",
    "objective-c", "objective-cpp", "scala", "groovy", "jsonc", "fsharp", "less", "scss", "proto3", "prisma",
  ],
  hash: [
    "python", "ruby", "shellscript", "yaml", "perl", "r", "powershell", "toml", "coffeescript", "elixir",
    "julia", "nix", "terraform", "hcl", "graphql", "dockercompose", "github-actions-workflow", "starlark",
  ],
  hashAbove: ["dotenv", "properties", "dockerfile", "makefile", "ignore"],
  semicolonAbove: ["ini"],
  dash: ["sql", "lua", "haskell", "pgsql", "mysql"],
  markup: ["xml", "xsl", "svg"],
  markdown: ["markdown"],
  blade: ["blade"],
  erb: ["erb", "html.erb"],
  css: ["css"],
  php: ["php"],
  jsx: ["javascriptreact", "typescriptreact"],
  web: ["html", "vue", "svelte", "astro"],
};

const EXTENSIONS = {
  slash: [".js", ".mjs", ".cjs", ".ts", ".mts", ".cts", ".go", ".rs", ".java", ".kt", ".kts", ".swift", ".dart",
    ".cs", ".c", ".h", ".cpp", ".hpp", ".scala", ".groovy", ".gradle", ".jsonc"],
  hash: [".py", ".rb", ".sh", ".bash", ".zsh", ".yml", ".yaml", ".pl", ".r", ".ps1", ".toml", ".ex", ".exs", ".tf"],
  hashAbove: [".conf", ".cfg", ".properties", ".env"],
  semicolonAbove: [".ini"],
  dash: [".sql", ".lua", ".hs"],
  markup: [".xml", ".svg"],
  markdown: [".md"],
  erb: [".erb"],
  css: [".css"],
  php: [".php"],
  jsx: [".jsx", ".tsx"],
  web: [".html", ".htm", ".vue", ".svelte", ".astro"],
};

function lookup(table, value) {
  for (const [style, values] of Object.entries(table)) {
    if (values.includes(value)) {
      return STYLES[style];
    }
  }
  return null;
}

// commentStyle chooses the comment for a file, by its name first, then by the language
// that VS Code gave it, then by its extension. null means it has no comments, like JSON.
function commentStyle(languageId, fileName) {
  const base = path.basename(String(fileName).replace(/\\/g, "/")).toLowerCase();
  if (base.endsWith(".blade.php")) {
    return STYLES.blade;
  }
  if (/^\.env(\.|$)/.test(base) || base.endsWith(".env")) {
    return STYLES.hashAbove;
  }
  if (base === "dockerfile" || base.startsWith("dockerfile.") || base.endsWith(".dockerfile") ||
    base === "makefile" || base.endsWith(".conf")) {
    return STYLES.hashAbove;
  }
  return lookup(LANGUAGES, languageId) || lookup(EXTENSIONS, path.extname(base));
}

// The strings that can go over several lines, by language. In close, $1 is what the group of
// open found. raw: a backslash means nothing in it. code: ${ } in it is code again. doc: it
// starts on the next line and ends at a line with this word. bracket: it ends at the bracket
// that belongs to the one of open.
const TRIPLE = [{ open: /"""/y, close: '"""' }, { open: /'''/y, close: "'''" }];
const QUOTES = [{ open: /"/y, close: '"' }, { open: /'/y, close: "'" }];
const HEREDOC = { open: /(?<!<)<<[-~]?(["'`]?)([A-Za-z_]\w*)\1/y, close: "$2", doc: true };
const BRACKETS = { "(": ")", "[": "]", "{": "}" };
const STRINGS = {
  js: [{ open: /`/y, close: "`", code: true }],
  go: [{ open: /`/y, close: "`", raw: true }],
  rust: [{ open: /\bb?r(#*)"/y, close: '"$1', raw: true }, QUOTES[0]],
  csharp: [TRIPLE[0], { open: /@\$?"|\$@"/y, close: '"', raw: true }],
  php: [{ open: /<<<[ \t]*(["']?)([A-Za-z_]\w*)\1/y, close: "$2", doc: true }, ...QUOTES, { open: /`/y, close: "`" }],
  ruby: [HEREDOC, { open: /%[qQwWiIrx]?([([{])/y, bracket: true }, ...QUOTES],
  shell: [{ ...HEREDOC, open: /(?<!<)<<-?[ \t]*(["']?)([A-Za-z_]\w*)\1/y }, QUOTES[0], { open: /'/y, close: "'", raw: true }],
  sql: [{ open: /'/y, close: "'", raw: true }],
  hcl: [HEREDOC],
  env: [{ open: /(?<==\s*)"/y, close: '"' }, { open: /(?<==\s*)'/y, close: "'", raw: true }],
};

// The language of STRINGS for the languages of VS Code and the extensions of files. The
// others have only TRIPLE, like Python, Java and Kotlin, or none at all.
const STRINGS_OF = {
  js: ["javascript", "typescript", "javascriptreact", "typescriptreact", ".js", ".mjs", ".cjs", ".ts", ".mts", ".cts", ".jsx", ".tsx",
    "vue", "svelte", "astro", "html", ".vue", ".svelte", ".astro", ".html", ".htm"],
  go: ["go", ".go"],
  rust: ["rust", ".rs"],
  csharp: ["csharp", ".cs"],
  php: ["php", ".php"],
  ruby: ["ruby", ".rb"],
  shell: ["shellscript", ".sh", ".bash", ".zsh"],
  sql: ["sql", "pgsql", "mysql", ".sql"],
  hcl: ["terraform", "hcl", ".tf"],
  env: ["dotenv", ".env"],
};

function stringsOf(languageId, fileName) {
  const base = path.basename(String(fileName).replace(/\\/g, "/")).toLowerCase();
  const find = (name) => Object.keys(STRINGS_OF).find((k) => STRINGS_OF[k].includes(name));
  return find(languageId) || find(/^\.env(\.|$)/.test(base) ? ".env" : path.extname(base)) || "";
}

// insideString says if the start and the end of a line are inside a string that goes over
// several lines. It reads the file from the top, but only as well as this needs: comments,
// strings, and regular expressions like /`/. hash and dash say that comments start with # or --.
function insideString(lines, line, language, { hash = false, dash = false } = {}) {
  const rules = [...(STRINGS[language] || TRIPLE), ...QUOTES.map((q) => ({ ...q, short: true }))];
  const comment = language === "php" ? /\/\/|#(?!\[)/y : language === "shell" ? /(?<!\S)#/y : hash ? /#/y : dash ? /--/y : /\/\//y;
  const regex = /(?<=(^|[(,=:[!&|?{};+*%~^]|\breturn|=>)\s*)\/(?![*/])(\\.|\[(\\.|[^\]\\]){0,200}\]|[^/\\[])+\//y;
  const hit = (re, text, at) => {
    re.lastIndex = at;
    return re.exec(text);
  };
  const open = []; // the strings around this place, and between them { depth } for the code in ${ }
  // A PHP file starts with HTML. There, an apostrophe is only a letter.
  let html = language === "php" && lines.some((l) => /<\?(php|=)/i.test(l));
  let next = []; // the <<EOF of this line: they start on the next one
  let start = false;
  for (let n = 0; n <= line; n++) {
    const text = lines[n];
    let top = open.at(-1);
    start = html || Boolean(top?.close) && !top.remark; // in HTML, a comment of PHP is text
    let i = 0;
    if (top?.doc) {
      if (text.trim().match(/^\w*/)[0] !== top.close) {
        continue;
      }
      i = text.indexOf(top.close) + top.close.length;
      open.pop();
    }
    for (; i < text.length; i++) {
      top = open.at(-1);
      if (html) {
        const m = hit(/<\?/y, text, i);
        html = !m;
      } else if (top?.close) {
        if (text[i] === "\\" && !top.raw) {
          i++;
        } else if (text[i] === top.bracket) {
          open.push(top); // one more to close, like the () of COUNT(*) in %(…)
        } else if (language === "csharp" && top.close === '"' && top.raw && text.startsWith('""', i)) {
          i++; // a quote in the text
        } else if (text.startsWith(top.close, i)) {
          i += top.close.length - 1;
          open.pop();
        } else if (top.code && text.startsWith("${", i)) {
          open.push({ depth: 0 });
          i++;
        }
      } else if (language === "php" && text.startsWith("?>", i)) {
        html = true;
      } else if (text[i] === "\\") {
        i++;
      } else if (hit(comment, text, i)) {
        const end = language === "php" ? text.indexOf("?>", i) : -1; // it ends the comment too
        if (end < 0) {
          break;
        }
        i = end - 1;
      } else if (!hash && text.startsWith("/*", i)) {
        open.push({ close: "*/", raw: true, remark: true });
        i++;
      } else if (top && (text[i] === "{" || text[i] === "}")) {
        top.depth += text[i] === "{" ? 1 : -1;
        if (top.depth < 0) {
          open.pop();
        }
      } else if (language === "rust" && hit(/'(?!\\|.')/y, text, i)) {
        continue; // 'a is a lifetime
      } else {
        const re = (language === "js" || language === "ruby") && text[i] === "/" && hit(regex, text, i);
        if (re) {
          i += re[0].length - 1;
          continue;
        }
        for (const rule of rules) {
          const m = hit(rule.open, text, i);
          if (m) {
            const close = rule.bracket ? BRACKETS[m[1]] : rule.close.replace(/\$(\d)/g, (_, k) => m[k]);
            (rule.doc ? next : open).push({ ...rule, close, bracket: rule.bracket && m[1] });
            i += m[0].length - 1;
            break;
          }
        }
      }
    }
    if (open.at(-1)?.short && !text.endsWith("\\")) {
      open.pop(); // it can't go on. Probably it was only an apostrophe
    }
    open.push(...next.reverse());
    next = [];
  }
  const top = open.at(-1);
  // At the end of HTML, // would be on the page. But before a ?> on the line there is PHP.
  return { start, end: html ? !lines[line].includes("?>") : Boolean(top?.close) && !top.remark };
}

// yamlBlock finds the block of text (key: |) around a line of YAML: { from, shell }, with its
// first line, or null. shell says that it is a script, where # is a comment too.
function yamlBlock(lines, line) {
  const indent = (n) => lines[n].search(/\S/);
  let inside = indent(line);
  for (let n = line - 1; n >= 0 && inside > 0; n--) {
    if (indent(n) < 0 || indent(n) >= inside) {
      continue;
    }
    inside = indent(n);
    const m = /^\s*(?:- +)*(?:["']?([\w./-]+)["']?: +)?(?:[&!]\S+ +)?([|>])[-+\d]*\s*(#.*)?$/.exec(lines[n]);
    if (m) {
      let key = m[1];
      for (let k = n - 1; k >= 0 && !key; k--) {
        key = indent(k) >= 0 && indent(k) <= inside && !/^\s*-/.test(lines[k]) ? /^\s*([\w.-]+):/.exec(lines[k])?.[1] || "?" : "";
      }
      // Under "with:" of a GitHub action, script: is JavaScript.
      let up = n - 1;
      while (up >= 0 && (indent(up) < 0 || indent(up) >= inside)) {
        up--;
      }
      if (key === "script" && /^\s*(?:- +)?with:/.test(lines[up] || "")) {
        key = "";
      }
      return { from: n + 1, shell: m[2] === "|" && /^(run|script|before_script|after_script)$/.test(key) };
    }
  }
  return null;
}

// ignorePlaces says where a comment can go: at the end of a line, and on its own line above.
// Inside a string it would change the text that the program uses, and after a \ at the end of
// a line it would end the command.
function ignorePlaces({ languageId, fileName, lines, line, style }) {
  const language = stringsOf(languageId, fileName);
  const goesOn = (text) => text.trimEnd().endsWith("\\");
  let inside = { start: false, end: false };
  if (languageId === "yaml" || languageId === "dockercompose" || languageId === "github-actions-workflow" ||
    /\.ya?ml$/i.test(fileName)) {
    const block = yamlBlock(lines, line);
    if (block) {
      inside = block.shell ? insideString(lines.slice(block.from), line - block.from, "shell", { hash: true }) : { start: true, end: true };
    }
  } else if (!style.above || language === "env") {
    inside = insideString(lines, line, language, { hash: style.start === "# ", dash: style.start === "-- " });
  }
  // In a Dockerfile, a comment can stand between the lines of one command.
  const docker = /dockerfile/i.test(languageId + path.basename(String(fileName)));
  return {
    end: !inside.end && !goesOn(lines[line]),
    above: !inside.start && (docker || line === 0 || !goesOn(lines[line - 1])),
  };
}

// webPart says if a line of an HTML, Vue or Svelte file is inside <script>, inside <style>,
// or in the markup, and gives the lines of that part above it.
function webPart(lines, line) {
  let part = "markup";
  let from = 0;
  const before = lines.slice(0, line).join("\n");
  const re = /<(\/?)(script|style)\b[^>]*>/gi;
  let m;
  while ((m = re.exec(before)) !== null) {
    part = m[1] ? "markup" : m[2].toLowerCase();
    from = re.lastIndex;
  }
  return { part, above: before.slice(from).split("\n") };
}

// A line with only a comment, and the mark in it.
const MARK_ALONE = /^\s*(?:(?:\/\/|\/\*|\* |# |--|;+ |<!--|\{\{--|\{\/\*|<%#).*|[^\w\s)\]},]*)oopsdex:ignore/;

// ignoreEdit returns the text to add so that check leaves a line out: { line, character,
// text }, or null if there is no safe way. lines are the lines of the file, line counts
// from 0. internal/project/code.go accepts the mark on the line, or in a comment alone on the
// line above.
function ignoreEdit({ languageId, fileName, lines, line, eol = "\n" }) {
  const text = lines[line];
  if (typeof text !== "string" || text.includes(MARK) || (line > 0 && MARK_ALONE.test(lines[line - 1]))) {
    return null;
  }
  let style = commentStyle(languageId, fileName);
  if (!style) {
    return null;
  }
  let before = lines.slice(0, line);
  if (style.web) {
    const { part, above } = webPart(lines, line);
    before = above;
    style = part === "script" ? STYLES.slash : part === "style" ? STYLES.css : STYLES.markup;
  }
  const comment = style.start + MARK + style.end;
  const content = text.trimEnd();

  const above = { line, character: 0, text: text.match(/^\s*/)[0] + comment + eol };
  if (LINE_COMMENTS.includes(style)) {
    const can = ignorePlaces({ languageId, fileName, lines: [...before, ...lines.slice(line)], line: before.length, style });
    if (style.above || !can.end) {
      // Between tags, // would become text on the page.
      const tags = style.jsx && (/^\s*[<{]/.test(text) || /(^|[^=])>\s*$/.test(lines[line - 1] || ""));
      return can.above && !tags ? above : null;
    }
  }
  if (style.markup) {
    // A comment can't go inside a tag, so only after one that ends on this line.
    if (!/[>}]$/.test(content)) {
      return null;
    }
    return { line, character: content.length, text: " " + comment };
  }
  if (style.php) {
    // In PHP, // ends at ?>, so the comment goes before the last ?> of the line.
    const close = content.lastIndexOf("?>");
    if (close >= 0) {
      return { line, character: close, text: comment + " " };
    }
  }
  if (style.jsx && content.endsWith(">") && !content.endsWith("=>")) {
    // Probably JSX: after the tag, // would become text on the page. Inside a tag, /* */ is
    // allowed, so it goes after the name of the first tag, or before the > that ends one.
    const tag = /<[A-Za-z][\w.:-]*/.exec(content);
    const at = tag ? tag.index + tag[0].length : content.length - (content.endsWith("/>") ? 2 : 1);
    const space = /\s$/.test(content.slice(0, at)) ? "" : " ";
    return { line, character: at, text: space + "/* " + MARK + " */" + (tag ? "" : " ") };
  }
  return { line, character: content.length, text: " " + comment };
}

// The download of the program, from the releases on GitHub.
const RELEASES = "https://github.com/ultradevx/oopsdex/releases/";
const LATEST = RELEASES + "latest";
const DOWNLOAD_HOSTS = ["github.com", "objects.githubusercontent.com", "release-assets.githubusercontent.com"];

// releaseName is the name of the release file for a system, like oopsdex_linux_amd64, or
// "" if there is none. The names come from scripts/build-release.sh.
function releaseName(platform, arch) {
  const os = { linux: "linux", darwin: "darwin", win32: "windows" }[platform];
  const cpu = { x64: "amd64", arm64: "arm64" }[arch];
  if (!os || !cpu) {
    return "";
  }
  return `oopsdex_${os}_${cpu}` + (os === "windows" ? ".exe" : "");
}

// tagFrom reads the version from where github.com/…/releases/latest leads, like
// https://github.com/ultradevx/oopsdex/releases/tag/v0.20.0. "" if it isn't that.
function tagFrom(location) {
  const m = /^https:\/\/github\.com\/ultradevx\/oopsdex\/releases\/tag\/(v\d+\.\d+\.\d+[0-9A-Za-z.+-]*)$/.exec(String(location));
  return m ? m[1] : "";
}

// releaseUrl is the address of one file of a release.
function releaseUrl(tag, name) {
  return `${RELEASES}download/${encodeURIComponent(tag)}/${encodeURIComponent(name)}`;
}

// allowedDownload says if the download may go to an address: https only, and only to
// GitHub. The first address must be a release of Oopsdex.
function allowedDownload(address, first) {
  let u;
  try {
    u = new URL(address);
  } catch {
    return false;
  }
  if (u.protocol !== "https:" || u.username || u.password || (u.port && u.port !== "443")) {
    return false;
  }
  if (first) {
    return u.hostname === "github.com" && u.pathname.startsWith("/ultradevx/oopsdex/releases/");
  }
  return DOWNLOAD_HOSTS.includes(u.hostname);
}

// parseChecksums reads checksums.txt, as sha256sum writes it, into a Map of name to hash.
function parseChecksums(text) {
  const sums = new Map();
  for (const line of String(text).split(/\r?\n/)) {
    const m = /^([0-9a-fA-F]{64}) [ *]?(\S+)\s*$/.exec(line);
    if (m) {
      sums.set(m[2], m[1].toLowerCase());
    }
  }
  return sums;
}

// versionFrom reads the version from what "oopsdex version" prints, like "oopsdex v0.20.0".
function versionFrom(stdout) {
  const m = /^oopsdex (v?\d+\.\d+\.\d+\S*)/m.exec(String(stdout));
  return m ? (m[1].startsWith("v") ? m[1] : "v" + m[1]) : "";
}

// OLDEST is the first version that has everything the extension uses, like doctor and redact.
const OLDEST = "v0.16.0";

// tooOld says what to do if a version of the program is older than OLDEST. "" if it isn't,
// or if it is a copy without a version, like one that was built from the code.
function tooOld(version) {
  const parts = (v) => (/^v(\d+)\.(\d+)\.(\d+)/.exec(v) || []).slice(1).map(Number);
  const [have, need] = [parts(version), parts(OLDEST)];
  const i = have.findIndex((n, k) => n !== need[k]);
  return i >= 0 && have[i] < need[i]
    ? `Your copy of the program Oopsdex is too old: it is ${version}, and this extension needs ${OLDEST} or newer. Update it.`
    : "";
}

// updateCommand reads the command from what "oopsdex update" prints. "" if there is none,
// or if it isn't one that Oopsdex makes (see Command in internal/update).
function updateCommand(stdout) {
  const m = /^To update, run:\r?\n {2}(.+?)\r?$/m.exec(String(stdout));
  const file = String.raw`https://github\.com/ultradevx/oopsdex/releases/latest/download/oopsdex_[a-z0-9_]+`;
  const place = String.raw`([A-Za-z0-9/._-]+|'([^']|'\\'')+')`;
  // The file, and a check of it with checksums.txt from the same release. \k is the same text again.
  const checked = new RegExp(String.raw`^tmp=(\$\(mktemp\)|\$\(mktemp -d\)/oopsdex\.rpm) && curl -fL -o "\$tmp" `
    + String.raw`(?<from>https://github\.com/ultradevx/oopsdex/releases/download/v\d+\.\d+\.\d+)/(?<name>oopsdex[a-z0-9._-]+)`
    + String.raw` && curl -fsL \k<from>/checksums\.txt \| sed -n "s\|  \k<name>\$\|  \$tmp\|p" \| (sha256sum|shasum -a 256) -c`
    + String.raw` && sudo (install "\$tmp" ${place}|dpkg -i "\$tmp"|dnf install "\$tmp") && rm "\$tmp"$`);
  const known = [
    checked,
    /^(oopsdex update --install|brew upgrade oopsdex|yay -S oopsdex-bin|nix profile upgrade oopsdex)$/,
    /^(npx oopsdex@latest|npm install -g oopsdex@latest|docker pull ghcr\.io\/ultradevx\/oopsdex)$/,
    /^(scoop update oopsdex|winget upgrade ultradevx\.oopsdex)$/,
    /^go install github\.com\/ultradevx\/oopsdex@v\d+\.\d+\.\d+$/,
    new RegExp(`^curl\\.exe -fL -o "[^"]+" ${file}\\.exe$`),
    new RegExp(`^tmp=\\$\\(mktemp\\) && curl -fL -o "\\$tmp" ${file} && sudo install "\\$tmp" ${place} && rm "\\$tmp"$`),
  ];
  if (!m) {
    return "";
  }
  // Older copies use a fixed name, which another user of the computer could take first.
  const old = new RegExp(`^curl -fL -o /tmp/oopsdex (${file}) && sudo install /tmp/oopsdex ${place}$`).exec(m[1]);
  if (old) {
    return `tmp=$(mktemp) && curl -fL -o "$tmp" ${old[1]} && sudo install "$tmp" ${old[2]} && rm "$tmp"`;
  }
  return known.some((re) => re.test(m[1])) ? m[1] : "";
}

module.exports = {
  INSTALL,
  LATEST,
  MARK,
  WEBSITE,
  allowedDownload,
  autofixEdit,
  certainFixes,
  checkArgs,
  commandsIn,
  compilerText,
  commentStyle,
  detailsArgs,
  exampleFolder,
  diagnosticMessage,
  entryMarkdown,
  explainArgs,
  explanation,
  fileParts,
  findProgram,
  healthArgs,
  healthRows,
  hoverMarkdown,
  ignoreEdit,
  inlineText,
  localFolder,
  logGroups,
  mergeHealth,
  pageLink,
  parseCheck,
  parseExamples,
  LEFT_OUT,
  parseChecksums,
  parseExplain,
  parseHealth,
  parseShow,
  pathProblem,
  problemGroups,
  problemsNow,
  sameLine,
  programName,
  redactSummary,
  releaseName,
  releaseUrl,
  searchLink,
  showArgs,
  statusBar,
  tagFrom,
  tooOld,
  updateCommand,
  versionFrom,
  withLabels,
  worthACheck,
};
