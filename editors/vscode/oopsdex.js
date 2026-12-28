// The part of the extension that doesn't need VS Code: it finds the program, builds its
// arguments, reads what it prints and writes the texts. The tests run it with node --test.
"use strict";

const path = require("node:path");

const WEBSITE = "https://ultradevx.github.io/oopsdex/";
const INSTALL = WEBSITE + "install/";
const NEW_ENTRY = "https://github.com/ultradevx/oopsdex/issues/new/choose";
const MARK = "oopsdex:ignore";

// programName is the name of the program on this system.
function programName(platform) {
  return platform === "win32" ? "oopsdex.exe" : "oopsdex";
}

// findProgram returns the full path of oopsdex, or "" if it isn't there. setting is
// oopsdex.path. Without it, it looks in the folders of PATH, but only in full paths: a
// relative one like "." would start a program that the open project contains.
function findProgram({ setting, platform, env, home, isFile }) {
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
  return "";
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
  args.push(folder.startsWith("-") ? "./" + folder : folder);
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

// plain turns handbook Markdown into text for a hover, like the command line prints it:
// without the ``` lines, and with the lines of a paragraph joined.
function plain(markdown) {
  const out = [];
  let code = false;
  let joinable = false;
  for (const line of String(markdown).split(/\r?\n/)) {
    const trimmed = line.trim();
    if (trimmed.startsWith("```")) {
      code = !code;
      joinable = false;
      continue;
    }
    if (code) {
      out.push(line);
      joinable = false;
    } else if (!trimmed) {
      out.push("");
      joinable = false;
    } else if (joinable && !/^([-*+]|\d+[.)])\s/.test(trimmed)) {
      out[out.length - 1] += " " + trimmed;
    } else {
      out.push(line.trimEnd());
      joinable = true;
    }
  }
  return out.join("\n").trim();
}

// diagnosticMessage is what VS Code shows for a problem: the title, the risk and the fix.
function diagnosticMessage(p) {
  const parts = [p.title];
  if (p.risk) {
    parts.push("Risk: " + plain(p.risk));
  }
  if (p.fix) {
    parts.push("Fix:\n" + plain(p.fix));
  }
  parts.push(`If this line is fine, add a comment with ${MARK} and the reason.`);
  return parts.join("\n\n");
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

module.exports = {
  INSTALL,
  MARK,
  WEBSITE,
  checkArgs,
  commentStyle,
  diagnosticMessage,
  explainArgs,
  explanation,
  fileParts,
  findProgram,
  ignoreEdit,
  pageLink,
  parseCheck,
  parseExplain,
  plain,
  programName,
  searchLink,
};
