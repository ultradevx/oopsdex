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
// is the copy that the extension downloaded, used only when nothing else is there.
function findProgram({ setting, platform, env, home, isFile, downloaded }) {
  const p = platform === "win32" ? path.win32 : path.posix;
  setting = (setting || "").trim();
  if (setting) {
    if (home && (setting === "~" || setting.startsWith("~/") || setting.startsWith("~\\"))) {
      setting = p.join(home, setting.slice(1));
    }
    return p.isAbsolute(setting) && isFile(setting) ? setting : "";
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
      fix: str(e.fix), links: strings(e.links),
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
      parts.push("**Fix:**\n\n" + p.fix);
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
// running, missing, count (problems in all folders) and checked (a Date, or undefined).
function statusBar({ running, missing, count, checked }) {
  if (running) {
    return { text: "$(sync~spin) Oopsdex", tooltip: "Oopsdex is checking the project…", click: "none" };
  }
  if (missing) {
    return { text: "$(warning) Oopsdex", tooltip: "The program oopsdex isn't installed. Click to install it.",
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
    parts.push("## Fix\n\n" + e.fix);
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
  /^npm (install|i|ci|uninstall|update|rebuild|run) /, /^npm (install|ci|rebuild)$/, /^(pnpm|yarn) (add|install|remove)( |$)/,
  /^(pip|pip3) install /, /^python3? -m pip install /, /^composer (require|install|update|dump-autoload)( |$)/,
  /^php artisan [a-z]/, /^go (get|install|mod tidy|mod download)( |$)/, /^cargo (add|install|update) /,
  /^brew (install|upgrade) /, /^gem install /, /^bundle (install|update|add)( |$)/, /^dotnet add /,
];
const UNSAFE = /\bsudo\b|\brm\b|[|><;&`]|\$\(|\\/;

// commandsIn finds up to max commands in the code of a fix that are safe to paste into
// the terminal. They are pasted, never run: the user presses Enter.
function commandsIn(markdown, max = 3) {
  const found = [];
  const add = (cmd) => {
    cmd = cmd.trim().replace(/^\$\s+/, "").replace(/\s+/g, " ");
    if (cmd.length > 0 && cmd.length <= 200 && !UNSAFE.test(cmd) && COMMANDS.some((re) => re.test(cmd)) &&
      !found.includes(cmd)) {
      found.push(cmd);
    }
  };
  let code = null;
  for (const line of String(markdown).split(/\r?\n/)) {
    const trimmed = line.trim();
    const open = /^(`{3,}|~{3,})\s*([\w-]*)/.exec(trimmed);
    if (code !== null) {
      if (open && trimmed.startsWith(code.fence) && !open[2]) {
        code = null;
      } else if (code.shell) {
        add(trimmed);
      }
      continue;
    }
    if (open) {
      code = { fence: open[1], shell: ["", "sh", "bash", "shell", "zsh", "console", "terminal", "powershell", "ps", "cmd"]
        .includes(open[2].toLowerCase()) };
      continue;
    }
    for (const m of line.matchAll(/(?<!`)(`+)(?!`)(.+?)(?<!`)\1(?!`)/g)) {
      add(m[2]);
    }
  }
  return found.slice(0, max);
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
      parts.push("## Fix\n\n" + f.fix);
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

// webPart says if a line of an HTML, Vue or Svelte file is inside <script>, inside <style>,
// or in the markup.
function webPart(lines, line) {
  let part = "markup";
  const before = lines.slice(0, line).join("\n");
  const re = /<(\/?)(script|style)\b[^>]*>/gi;
  let m;
  while ((m = re.exec(before)) !== null) {
    part = m[1] ? "markup" : m[2].toLowerCase();
  }
  return part;
}

// ignoreEdit returns the text to add so that check leaves a line out: { line, character,
// text }, or null if there is no safe way. lines are the lines of the file, line counts
// from 0. internal/project/code.go accepts the mark anywhere on the line or the line above.
function ignoreEdit({ languageId, fileName, lines, line, eol = "\n" }) {
  const text = lines[line];
  if (typeof text !== "string" || text.includes(MARK) || (line > 0 && String(lines[line - 1]).includes(MARK))) {
    return null;
  }
  let style = commentStyle(languageId, fileName);
  if (!style) {
    return null;
  }
  if (style.web) {
    const part = webPart(lines, line);
    style = part === "script" ? STYLES.slash : part === "style" ? STYLES.css : STYLES.markup;
  }
  const comment = style.start + MARK + style.end;
  const content = text.trimEnd();

  if (style.above) {
    const indent = text.match(/^\s*/)[0];
    return { line, character: 0, text: indent + comment + eol };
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

// updateCommand reads the command from what "oopsdex update" prints. "" if there is none,
// or if it isn't one that Oopsdex makes (see Command in internal/update).
function updateCommand(stdout) {
  const m = /^To update, run:\r?\n {2}(.+?)\r?$/m.exec(String(stdout));
  const file = String.raw`https://github\.com/ultradevx/oopsdex/releases/latest/download/oopsdex_[a-z0-9_]+`;
  const known = [
    /^go install github\.com\/ultradevx\/oopsdex@v\d+\.\d+\.\d+$/,
    new RegExp(`^curl\\.exe -fL -o "[^"]+" ${file}\\.exe$`),
    new RegExp(`^curl -fL -o /tmp/oopsdex ${file} && sudo install /tmp/oopsdex ([A-Za-z0-9/._-]+|'([^']|'\\\\'')+')$`),
  ];
  return m && known.some((re) => re.test(m[1])) ? m[1] : "";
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
  commentStyle,
  detailsArgs,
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
  logGroups,
  mergeHealth,
  pageLink,
  parseCheck,
  parseChecksums,
  parseExplain,
  parseHealth,
  parseShow,
  problemGroups,
  programName,
  redactSummary,
  releaseName,
  releaseUrl,
  searchLink,
  showArgs,
  statusBar,
  tagFrom,
  updateCommand,
  versionFrom,
};
