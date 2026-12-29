// Our GitHub App: it explains a failed run of GitHub Actions in the pull request. GitHub sends a
// web request when a run ends. The App then reads the end of the failed step, and writes the cause
// and the fix from the handbook in one comment. If it doesn't know the error, it says nothing.
//
// The comment never has a word from the log, so no secret of the log can get into it. The log is
// only in memory while it is read, and nothing is saved.
import { bytes } from "./hex.js";
import { flow } from "./reply.js";
import { explain } from "./search.js";

const API = "https://api.github.com";
const SITE = "https://oopsdex.ultradevx.dev";
const WRONG = "https://github.com/ultradevx/oopsdex/issues/new/choose";

const MAX_LOG = 256 * 1024; // bytes from the end of a log
const MAX_TEXT = 25_000; // letters to search in, for all jobs of a run together: Cloudflare gives us little time
const MAX_JOBS = 5; // of one run: more of them mostly fail for the same reason
const MAX_ERRORS = 3; // in one comment
const MAX_PAGES = 10; // of 100 comments, to find our own

const encode = (text) => new TextEncoder().encode(text);

// receive answers GitHub at once and does the work afterwards, because GitHub waits only for a
// few seconds.
export async function receive(request, env, context, errors) {
  if (!env.EXPLAIN_APP_ID || !env.EXPLAIN_APP_KEY || !env.EXPLAIN_APP_SECRET) {
    return new Response("The GitHub App isn't set up. See bot/README.md.\n", { status: 503 });
  }
  const body = await request.text();
  if (!(await fromGitHub(body, request.headers.get("X-Hub-Signature-256"), env.EXPLAIN_APP_SECRET))) {
    return new Response("This request isn't from GitHub.\n", { status: 401 });
  }
  if (request.headers.get("X-GitHub-Event") === "workflow_run") {
    const { action, workflow_run: run, repository, installation } = JSON.parse(body);
    if (action === "completed" && run.event === "pull_request" && ["failure", "success"].includes(run.conclusion)) {
      // The message only has a number. The name of a private project doesn't belong in our log.
      context.waitUntil(work(env, run, repository, installation, errors)
        .catch((error) => console.error("Failed to explain a run:", error.message)));
    }
  }
  return new Response(null, { status: 202 });
}

async function fromGitHub(body, signature, secret) {
  const sent = bytes(signature?.replace(/^sha256=/, ""));
  if (!sent) return false;
  const key = await crypto.subtle.importKey("raw", encode(secret), { name: "HMAC", hash: "SHA-256" }, false, ["verify"]);
  return crypto.subtle.verify("HMAC", key, sent, encode(body));
}

async function work(env, run, repository, installation, errors) {
  const app = client(await sign(env.EXPLAIN_APP_ID, env.EXPLAIN_APP_KEY));
  // This key is for one hour, only for this repository, and only for what we need.
  const { token } = await app("POST", `/app/installations/${installation.id}/access_tokens`, {
    repository_ids: [repository.id], permissions: { actions: "read", pull_requests: "write" },
  });
  await explainRun(client(token), env.EXPLAIN_APP_ID, run, repository, errors);
}

// client sends requests to GitHub. An answer that only leads to another address, like the one for a
// log, gives that address.
function client(token) {
  return async (method, path, body) => {
    const response = await fetch(API + path, {
      method,
      headers: { Authorization: `Bearer ${token}`, Accept: "application/vnd.github+json", "User-Agent": "oopsdex-explain" },
      body: body && JSON.stringify(body),
      redirect: "manual",
      signal: AbortSignal.timeout(10_000),
    });
    if (response.status === 302) return response.headers.get("Location");
    if (!response.ok) throw Object.assign(new Error(`GitHub said ${response.status}`), { status: response.status });
    return response.json();
  };
}

// explainRun writes, updates or leaves out the comment for a run that ended.
export async function explainRun(github, app, run, repository, errors) {
  const repo = `/repos/${repository.full_name}`;
  // The run doesn't name its pull request if that comes from a fork. After a newer commit, its
  // result is old news.
  const head = encodeURIComponent(`${run.head_repository?.owner.login}:${run.head_branch}`);
  const pulls = await github("GET", `${repo}/pulls?state=open&head=${head}`);
  const pull = pulls.find((one) => one.head.sha === run.head_sha);
  if (!pull) return;

  const found = run.conclusion === "failure" ? await known(github, repo, run, errors) : [];
  const mark = `<!-- oopsdex: workflow ${run.workflow_id} -->`;
  const old = await ours(github, `${repo}/issues/${pull.number}/comments`, app, mark);
  if (found.length === 0 && !old) return;
  const body = `${mark}\n${write(run, found)}`;
  if (!old) await github("POST", `${repo}/issues/${pull.number}/comments`, { body });
  else if (old.body !== body) await github("PATCH", `${repo}/issues/comments/${old.id}`, { body });
}

// ours finds the comment that we wrote about this workflow before.
async function ours(github, path, app, mark) {
  for (let page = 1; page <= MAX_PAGES; page++) {
    const comments = await github("GET", `${path}?per_page=100&page=${page}`);
    const old = comments.find((one) => String(one.performed_via_github_app?.id) === String(app) && one.body.startsWith(mark));
    if (old || comments.length < 100) return old;
  }
}

// known returns the errors of the handbook in a run, each with the jobs that have it.
async function known(github, repo, run, errors) {
  const { jobs } = await github("GET", `${repo}/actions/runs/${run.id}/attempts/${run.run_attempt}/jobs?per_page=100`);
  // Without a failed step, the job took too long, for example.
  const failed = jobs.map((job) => ({ job, step: job.steps?.find((one) => one.conclusion === "failure") }))
    .filter(({ job, step }) => job.conclusion === "failure" && step).slice(0, MAX_JOBS);
  const found = new Map();
  for (const { job, step } of failed) {
    const log = await end(await address(github, `${repo}/actions/jobs/${job.id}/logs`));
    for (const { entry } of explain(tail(output(log, step), MAX_TEXT / failed.length), errors).findings) {
      found.set(entry, [...(found.get(entry) ?? []), { job, step }]);
    }
  }
  return [...found].map(([entry, places]) => ({ entry, places }));
}

// tail returns the last lines of a text. The error that stopped a command is mostly there.
export function tail(text, most) {
  return text.length <= most ? text : text.slice(text.indexOf("\n", text.length - most) + 1 || -most);
}

async function address(github, path) {
  try {
    return await github("GET", path);
  } catch (error) {
    if ([404, 410].includes(error.status)) return null; // GitHub deleted the log
    throw error;
  }
}

// end reads only the end of a log, because some are very big. The server doesn't know "the last
// 1000 bytes", so the first answer is one byte, and says how long the log is.
async function end(url) {
  if (!url) return "";
  const part = async (range) => {
    const response = await fetch(url, { headers: { Range: `bytes=${range}` }, signal: AbortSignal.timeout(10_000) });
    if (response.status === 206) return response;
    await response.body?.cancel();
  };
  const first = await part("0-0");
  if (!first) return "";
  await first.arrayBuffer();
  const size = Number(first.headers.get("Content-Range")?.split("/")[1]);
  const last = await part(`${Math.max(size - MAX_LOG, 0)}-`);
  return last ? last.text() : "";
}

const STAMP = /^\uFEFF?(\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d)\.\d+Z /;

// output returns what a failed step printed. The log is the one of the whole job, but each line has
// its time. Another step can run in the same second, so it is the last command with an "##[error]".
// GitHub first repeats the command and its settings, up to the first "##[endgroup]".
export function output(log, step) {
  const [from, to] = [step.started_at, step.completed_at].map((time) => time.slice(0, 19));
  const commands = [[]];
  for (const line of log.split("\n")) {
    const time = line.match(STAMP);
    if (!time || time[1] < from || time[1] > to) continue;
    const text = line.slice(time[0].length).trimEnd();
    if (text.startsWith("##[group]Run ")) commands.push([]);
    commands.at(-1).push(text);
  }
  const isError = (line) => line.startsWith("##[error]");
  const lines = commands.findLast((command) => command.some(isError)) ?? [];
  const start = lines[0]?.startsWith("##[group]Run ") ? lines.indexOf("##[endgroup]") + 1 : 0;
  return lines.slice(start, lines.findLastIndex(isError) + 1).map((line) => line.replace("##[error]", "")).join("\n");
}

// A name can come from a stranger, and could mention people or look like a link.
const name = (text) => "`" + text.replace(/[`\s]+/g, " ").trim().slice(0, 100) + "`";

function write(run, found) {
  const title = `[${name(run.name)}](${run.html_url})`;
  if (run.conclusion === "success") return `${title} passes now. 🎉\n`;
  if (found.length === 0) return `${title} still fails, but not with the error that was explained here before.\n`;
  const parts = found.slice(0, MAX_ERRORS).map(({ entry, places }) => [
    `### ${entry.title}`,
    `In ${places.map(({ job, step }) => `[${name(job.name)}](${job.html_url}), step ${name(step.name)}`).join("; ")}`,
    `**Cause**\n\n${flow(entry.why)}`,
    `**Fix**\n\n${flow(entry.fix)}`,
    `[This error on the Oopsdex website](${SITE}/${entry.id}/)`,
  ].join("\n\n"));
  const more = found.length - parts.length;
  return `${title} failed. Oopsdex knows ${found.length === 1 ? "this error" : "these errors"}:\n\n${parts.join("\n\n")}\n\n---\n\n` +
    (more > 0 ? `There ${more === 1 ? "is one more known error" : `are ${more} more known errors`} in the log.\n\n` : "") +
    `<sub>From the [Oopsdex handbook](${SITE}), which developers write and review. This comment changes ` +
    `after the next run. Is it wrong? [Tell us](${WRONG}).</sub>\n`;
}

// sign proves to GitHub that we are the App, with its private key.
async function sign(app, pem) {
  const algorithm = { name: "RSASSA-PKCS1-v1_5", hash: "SHA-256" };
  const key = await crypto.subtle.importKey("pkcs8", pkcs8(pem), algorithm, false, ["sign"]);
  const now = Math.floor(Date.now() / 1000);
  const text = [{ alg: "RS256", typ: "JWT" }, { iat: now - 60, exp: now + 300, iss: String(app) }]
    .map((part) => base64url(encode(JSON.stringify(part)))).join(".");
  return `${text}.${base64url(new Uint8Array(await crypto.subtle.sign(algorithm, key, encode(text))))}`;
}

const base64url = (data) => btoa(String.fromCharCode(...data)).replaceAll("+", "-").replaceAll("/", "_").replace(/=+$/, "");

// pkcs8 reads the file with the private key. GitHub writes it in an older format (PKCS #1), and
// Workers only know the newer one, which is the same with a few more bytes at the start.
function pkcs8(pem) {
  const key = Uint8Array.from(atob(pem.replace(/-----[^-]+-----|\s/g, "")), (letter) => letter.charCodeAt(0));
  if (!pem.includes("BEGIN RSA PRIVATE KEY")) return key;
  const long = (type, length) => [type, 0x82, length >> 8, length & 0xff];
  const rsa = [0x02, 1, 0, 0x30, 13, 6, 9, 0x2a, 0x86, 0x48, 0x86, 0xf7, 13, 1, 1, 1, 5, 0];
  return Uint8Array.from([...long(0x30, rsa.length + 4 + key.length), ...rsa, ...long(0x04, key.length), ...key]);
}
