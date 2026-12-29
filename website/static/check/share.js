// The page share/: hides the secrets of a log with the worker, which runs "oopsdex redact".
// Then it explains the errors in it, with the search of the start page. Nothing leaves the
// browser: the policy of the page blocks every other website.
import { explain, prepare } from "../search.js";
import { t } from "../texts.js";

const $ = (id) => document.getElementById(id);
const [form, log, status, pick, out, summary, more, result] =
  [$("clean"), $("log"), $("status"), $("pick"), $("out"), $("summary"), $("more"), $("cleaned")];
const STAY = t("Stays in your browser. Nothing is sent.");
const SHOWN = 2000; // lines; a longer result is complete in Copy and Download
const BIGGEST = 200 * 1024 * 1024;

// A worker from a blob: address gets the policy of this page. See report.js.
const start = `import(${JSON.stringify(new URL("worker.js", import.meta.url).href)}).catch((e) => postMessage({ broken: e.message }));`;
const worker = new Worker(URL.createObjectURL(new Blob([start], { type: "text/javascript" })), { type: "module" });

const waiting = new Map();
let last = 0;
let notReady;
const ready = new Promise((resolve, reject) => {
  notReady = reject;
  worker.addEventListener("message", ({ data: { ready, broken, id, read, result, error } }) => {
    if (ready) return resolve();
    if (broken) return stop();
    const job = waiting.get(id);
    if (!job || read) return; // read is progress, which this page doesn't need
    waiting.delete(id);
    if (error) job.reject(new Error(error));
    else job.resolve(result);
  });
});
function stop() {
  const error = new Error(t("It stopped. Load this page again, or try another browser."));
  notReady(error);
  for (const { reject } of waiting.values()) reject(error);
  waiting.clear();
}
worker.addEventListener("error", stop);
ready.catch(() => {});

async function ask(job, rest = {}) {
  await ready;
  const id = ++last;
  const answer = new Promise((resolve, reject) => waiting.set(id, { resolve, reject }));
  worker.postMessage({ id, job, ...rest });
  return answer;
}

// The program is big, so it only comes when somebody starts to use the page.
let loading;
const load = () => (loading ??= ask("load").catch((error) => { loading = undefined; throw error; }));
log.addEventListener("focus", () => load().catch(() => {}), { once: true });

let safe = "";
let file = ""; // its name, like "laravel-safe.log"
let busy = false;
async function hide(source) {
  if (busy) return;
  if (source.file?.size > BIGGEST) {
    status.textContent = t("This file is too big for the browser. Use the program: oopsdex redact app.log");
    return;
  }
  if (!source.file && !source.text.trim()) {
    status.textContent = t("Paste a log first, or open a file.");
    log.focus();
    return;
  }
  busy = true;
  form.setAttribute("aria-busy", "true");
  status.textContent = t("Hiding the secrets…");
  try {
    await load();
    const answer = await ask("redact", source);
    show(answer, source.file?.name);
    status.textContent = STAY;
  } catch (error) {
    status.textContent = error.message || t("It stopped. Try again.");
  } finally {
    busy = false;
    form.removeAttribute("aria-busy");
  }
}

// The parts that Oopsdex put in, so people see at once what changed.
const marks = /\[(?:hidden|user|email-\d+|ip-\d+)\]/g;

function show({ text, summary: said }, name) {
  safe = text;
  summary.textContent = said;
  const lines = text.split("\n");
  if (lines.at(-1) === "") lines.pop();
  const shown = lines.slice(0, SHOWN).join("\n");
  more.textContent = lines.length > SHOWN
    ? t("This shows the first {1} of {2} lines. Copy and Download have all of them.", SHOWN.toLocaleString("en"), lines.length.toLocaleString("en"))
    : "";
  // Text from the log is always text here, never HTML.
  const parts = [];
  let at = 0;
  for (const m of shown.matchAll(marks)) {
    parts.push(shown.slice(at, m.index), Object.assign(document.createElement("mark"), { textContent: m[0] }));
    at = m.index + m[0].length;
  }
  parts.push(shown.slice(at));
  result.replaceChildren(...parts);
  file = safeName(name);
  $("save").textContent = t("Download {1}", file);
  explainErrors(text);
  out.hidden = false;
  out.scrollIntoView({ behavior: matchMedia("(prefers-reduced-motion: reduce)").matches ? "auto" : "smooth", block: "start" });
}

// The errors come from the same search as the start page. It only needs to load once.
let searching;
const canRead = (pattern) => {
  try {
    return Boolean(new RegExp(pattern.replace(/^\(\?i\)/, "")));
  } catch {
    return false; // an older browser can't read every pattern
  }
};
const loadSearch = () => (searching ??= fetch(new URL("../search.json", import.meta.url))
  .then((response) => { if (!response.ok) throw new Error(`status ${response.status}`); return response.json(); })
  .then((handbook) => {
    for (const entry of handbook.errors) entry.match = entry.match.filter(canRead);
    return prepare(handbook).errors;
  })
  .catch((error) => { searching = undefined; throw error; }));

// explainErrors lists the known errors of the clean log, with links to their fix. The clean
// log is explained the same way as the original: TestExplainsTheSame makes sure of that.
async function explainErrors(text) {
  const fixes = $("fixes");
  fixes.hidden = true;
  let errors;
  try {
    errors = await loadSearch();
  } catch {
    return; // the clean log is the important part, and it is already there
  }
  if (text !== safe) return; // another log came meanwhile
  const found = explain(text, errors).findings;
  if (!found.length) return;
  $("fixes-title").textContent = found.length === 1 ? t("The error in this log, and how to fix it") : t("{1} errors in this log, and how to fix them", found.length);
  fixes.querySelector("ul").replaceChildren(...found.map(({ entry, line }) => {
    const link = Object.assign(document.createElement("a"), { href: new URL(`../${entry.id}/`, import.meta.url).href, lang: "en", dir: "ltr", textContent: entry.title });
    link.append(Object.assign(document.createElement("code"), { textContent: line }));
    const item = document.createElement("li");
    item.append(link);
    return item;
  }));
  fixes.hidden = false;
}

// safeName turns "laravel.log.gz" into "laravel-safe.log".
function safeName(name) {
  if (!name) return "safe.log";
  const base = name.replace(/\.gz$/i, "").replace(/\.(log|txt)$/i, "");
  return `${base || "log"}-safe.log`;
}

form.addEventListener("submit", (event) => {
  event.preventDefault();
  hide({ text: log.value });
});
$("file").addEventListener("click", () => pick.click());
pick.addEventListener("change", () => {
  const [file] = pick.files;
  if (file) hide({ file });
  pick.value = "";
});
for (const kind of ["dragenter", "dragover"]) {
  form.addEventListener(kind, (event) => { event.preventDefault(); form.classList.add("over"); });
}
form.addEventListener("dragleave", () => form.classList.remove("over"));
form.addEventListener("drop", (event) => {
  event.preventDefault();
  form.classList.remove("over");
  const [file] = event.dataTransfer.files;
  if (file) hide({ file });
});

$("copy").addEventListener("click", async () => {
  const button = $("copy");
  try {
    await navigator.clipboard.writeText(safe);
    button.textContent = t("Copied");
  } catch {
    button.textContent = t("Copy didn't work");
  }
  setTimeout(() => { button.textContent = t("Copy"); }, 2000);
});
$("save").addEventListener("click", () => {
  const link = Object.assign(document.createElement("a"), {
    href: URL.createObjectURL(new Blob([safe], { type: "text/plain" })),
    download: file,
  });
  link.click();
  setTimeout(() => URL.revokeObjectURL(link.href), 1000);
});

const EXAMPLE = `[2026-12-27 10:04:05] production.INFO: Login failed for ana.lopez@gmail.com from 85.12.34.56
[2026-12-27 10:04:07] production.ERROR: SQLSTATE[HY000] [2002] Connection refused (Connection: mysql, Host: 10.0.0.5)
DATABASE_URL=postgresql://shop:Winter2024@10.0.0.5:5432/shop
Authorization: Bearer eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxMjM0In0.c2lnbmF0dXJlLXZhbHVl
GET /reset-password?token=8f2a9c1d7e3b4a5f6c8d9e0f1a2b3c4d HTTP/1.1
    at /home/analopez/shop/app/Http/Controllers/LoginController.php:42`;
$("example").addEventListener("click", (event) => {
  event.preventDefault();
  log.value = EXAMPLE;
  hide({ text: EXAMPLE });
});

document.querySelector("#clean .buttons").hidden = false;
document.querySelector(".share .try").hidden = false;
if (new URLSearchParams(location.search).has("example")) $("example").click();
