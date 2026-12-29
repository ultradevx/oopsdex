// Tests what quiet.sh does with a task that somebody took, with a gh that only writes down its
// calls. Run it with: node --test scripts/quiet.test.js
"use strict";
const { test } = require("node:test");
const assert = require("node:assert/strict");
const { execFileSync } = require("node:child_process");
const fs = require("node:fs");
const os = require("node:os");
const path = require("node:path");

const script = path.join(__dirname, "quiet.sh");
const NOW = Date.parse("2026-12-31T12:00:00Z");
const ago = (days) => new Date(NOW - days * 24 * 3600 * 1000).toISOString().replace(".000", "");

const assigned = (days, login = "ana") => ({ event: "assigned", assignee: { login }, created_at: ago(days) });
const comment = (days, login = "ana", type = "User", body = "Hi") => ({ event: "commented", user: { login, type }, body, created_at: ago(days) });
const question = (days, login = "ana") => comment(days, "oopsie[bot]", "Bot", `<!-- oopsie: quiet @${login} -->\nHow is it going?`);

// run starts quiet.sh with a fake gh, and returns what it changed and what it printed.
function run(timeline, { busy = "ben", permission = "read", args = [] } = {}) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), "quiet-"));
  try {
    fs.writeFileSync(path.join(dir, "timeline.json"), JSON.stringify(timeline));
    fs.writeFileSync(path.join(dir, "calls"), "");
    fs.writeFileSync(path.join(dir, "gh"), `#!/usr/bin/env bash
case "$*" in
  *"/pulls?state=open"*) echo "${busy}" ;;
  *"/issues?state=open"*) echo "7 ana" ;;
  *"/collaborators/ana/permission"*) ${permission ? `echo ${permission}` : "exit 1"} ;;
  *"/issues/7/timeline"*) cat "${dir}/timeline.json" ;;
  *) echo "$*" >> "${dir}/calls" ;;
esac
`, { mode: 0o755 });
    const printed = execFileSync(script, args, { encoding: "utf8", env: { ...process.env, PATH: `${dir}:${process.env.PATH}`, REPO: "o/r", NOW: String(NOW / 1000) } });
    return { calls: fs.readFileSync(path.join(dir, "calls"), "utf8"), printed };
  } finally {
    fs.rmSync(dir, { recursive: true });
  }
}

test("quiet.sh asks after a quiet week, and only once", () => {
  assert.equal(run([assigned(6)]).calls, "");
  assert.match(run([assigned(8)]).calls, /issues\/7\/comments -f body=<a [^\n]*logo\.png[^\n]*Oopsie\*\*\n\n<!-- oopsie: quiet @ana -->\nHi @ana! 💛 How is it going/);
  assert.equal(run([assigned(12), question(4)]).calls, "");
});

test("every comment of a person starts the week again", () => {
  assert.equal(run([assigned(20), comment(3)]).calls, "");
  assert.equal(run([assigned(20), comment(3, "maintainer")]).calls, "");
  assert.equal(run([assigned(30), question(20), comment(5)]).calls, "");
  assert.match(run([assigned(30), question(20), comment(8)]).calls, /How is it going/);
  assert.match(run([assigned(9), comment(2, "github-actions[bot]", "Bot", "It's yours")]).calls, /How is it going/);
});

test("quiet.sh frees the task after another quiet week", () => {
  const { calls } = run([assigned(15), question(7)]);
  assert.match(calls, /-X DELETE repos\/o\/r\/issues\/7\/assignees -f assignees\[\]=ana/);
  assert.match(calls, /free again/);
  // Somebody else can't write our question.
  assert.match(run([assigned(20), comment(9, "eve", "User", "<!-- oopsie: quiet @ana -->")]).calls, /How is it going/);
  // It was a question for the person who had it before.
  assert.match(run([assigned(30, "ben"), question(20, "ben"), assigned(8)]).calls, /How is it going/);
});

test("quiet.sh leaves the team and people with a pull request alone", () => {
  assert.equal(run([assigned(30)], { permission: "write" }).calls, "");
  assert.equal(run([assigned(30)], { busy: "ben\nana" }).calls, "");
  assert.match(run([assigned(30)], { permission: "" }).calls, /How is it going/);
});

test("quiet.sh try changes nothing", () => {
  for (const timeline of [[assigned(8)], [assigned(15), question(7)]]) {
    const { calls, printed } = run(timeline, { args: ["try"] });
    assert.equal(calls, "");
    assert.match(printed, /^#7: /);
  }
});
