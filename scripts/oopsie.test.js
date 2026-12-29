// Tests comment.sh, thanks.sh and quiet-pulls.sh, with a gh that only writes down its calls.
// Run it with: node --test scripts/oopsie.test.js
"use strict";
const { test } = require("node:test");
const assert = require("node:assert/strict");
const { spawnSync } = require("node:child_process");
const fs = require("node:fs");
const os = require("node:os");
const path = require("node:path");

const NOW = Date.parse("2026-12-31T12:00:00Z");
const ago = (days) => new Date(NOW - days * 24 * 3600 * 1000).toISOString().replace(".000", "");

// run starts a script. answers has the answer for a part of a call, and -q works like in gh.
function run(script, args, answers, env = {}, files = {}) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), "oopsie-"));
  try {
    for (const [name, text] of Object.entries(files)) fs.writeFileSync(path.join(dir, name), text);
    fs.writeFileSync(path.join(dir, "calls"), "");
    Object.values(answers).forEach((a, i) => fs.writeFileSync(path.join(dir, `answer${i}`), a === null ? "" : JSON.stringify(a)));
    const cases = Object.entries(answers).map(([part, a], i) => `  *"${part}"*) ${a === null ? "exit 1" : `answer "${dir}/answer${i}" "$@"`} ;;`).join("\n");
    fs.writeFileSync(path.join(dir, "gh"), `#!/usr/bin/env bash
answer() {
  local file=$1; shift
  while [ $# -gt 0 ]; do if [ "$1" = -q ]; then exec jq -r "$2" "$file"; fi; shift; done
  cat "$file"
}
case "$*" in
${cases}
  *) echo "$*" >> "${dir}/calls"; for a in "$@"; do case $a in body=@*) cat "\${a#body=@}" >> "${dir}/calls" ;; esac; done ;;
esac
`, { mode: 0o755 });
    const done = spawnSync(path.join(__dirname, script), args.map((a) => a.replace("DIR", dir)), {
      encoding: "utf8", env: { ...process.env, PATH: `${dir}:${process.env.PATH}`, REPO: "o/r", NOW: String(NOW / 1000), ...env },
    });
    return { calls: fs.readFileSync(path.join(dir, "calls"), "utf8"), printed: done.stdout, problem: done.stderr, code: done.status };
  } finally {
    fs.rmSync(dir, { recursive: true });
  }
}

const sign = "<!-- oopsie: test -->";
const comments = (...list) => ({ "/comments?per_page": list.map(([id, type, body]) => ({ id, user: { type }, body })) });
const file = { "new.md": `${sign}\nHello\n` };

test("comment.sh writes a comment, and updates its own", () => {
  assert.match(run("comment.sh", ["7", "DIR/new.md"], comments([1, "User", sign], [2, "Bot", "Another"]), {}, file).calls, /^api repos\/o\/r\/issues\/7\/comments .*\n.*test -->\nHello/);
  const update = run("comment.sh", ["7", "DIR/new.md"], comments([3, "Bot", `${sign}\nOld`]), {}, file).calls;
  assert.match(update, /^api -X PATCH repos\/o\/r\/issues\/comments\/3 /);
  assert.equal(update.match(/^api/gm).length, 1);
  assert.equal(run("comment.sh", ["7", "DIR/new.md", "update"], comments(), {}, file).calls, "");
  assert.equal(run("comment.sh", ["7/x", "DIR/new.md"], comments(), {}, file).code, 2);
  assert.equal(run("comment.sh", ["7", "DIR/new.md"], comments(), {}, { "new.md": "No sign\n" }).code, 2);
});

const merged = (...list) => list.map(([number, login, association = "CONTRIBUTOR", at = "2026-01-01"]) => ({ number, user: { login, type: "User" }, author_association: association, merged_at: at }));
const task = (number, title, ...labels) => ({ number, title, labels: ["help wanted", ...labels].map((name) => ({ name })) });
const thanks = (list, { body = "Closes #5", has = [], free = [], done = task(5, "Add error: A (Go)", "new error") } = {}) =>
  run("thanks.sh", ["try"], {
    "/pulls?state=closed": list, "/pulls/9": { body }, "assignee=ana&": has, "assignee=none": free, "/issues/5": done,
  }, { NUMBER: "9", PERSON: "ana" }).printed;

test("thanks.sh counts people from outside of the team", () => {
  const others = [[1, "ben"], [2, "ben"], [3, "eve"], [4, "boss", "OWNER"], [6, "closed", "NONE", null]];
  assert.match(thanks(merged(...others, [9, "ana"])), /first pull request here is merged, @ana! 🎉 You are \*\*contributor number 3\*\*/);
  assert.match(thanks(merged(...others)), /contributor number 3\*\*/); // GitHub doesn't list it yet
  assert.match(thanks(merged(...others, [8, "ana"], [9, "ana"])), /pull request number \*\*2\*\* here, @ana/);
});

test("thanks.sh shows a similar task", () => {
  const free = [task(5, "Add error: A (Go)", "new error"), task(11, "Small task: x", "go"), task(12, "Add error: B (Go)", "new error"), task(13, "Add error: C (PHP)", "new error"), task(14, "Expert task: D (Go)", "new error")];
  assert.match(thanks([], { free }), /\n- #12\n/);
  assert.match(thanks([], { free, body: null }), /\n- #1[123]\n/);
  assert.match(thanks([], { free, done: null }), /\n- #\d+\n/);
  assert.doesNotMatch(thanks([], { free: [free[0], free[4]] }), /- #/);
  assert.doesNotMatch(thanks([], { free, has: [{ number: 20 }] }), /- #/);
});

const review = (days, state = "changes_requested", login = "boss", association = "OWNER") => ({ event: "reviewed", state, user: { login, type: "User" }, author_association: association, submitted_at: ago(days) });
const commit = (days, parents = 1) => ({ event: "committed", committer: { date: ago(days) }, parents: Array(parents).fill({}) });
const comment = (days, login, type = "User", body = "Hi") => ({ event: "commented", user: { login, type }, created_at: ago(days), body });
const quiet = (timeline, pull = {}, args = []) =>
  run("quiet-pulls.sh", args, { "/pulls?state=open": [{ number: 7, draft: false, user: { login: "ana", type: "User" }, author_association: "NONE", ...pull }], "/issues/7/timeline": timeline });

test("quiet-pulls.sh reminds once, a week after our review", () => {
  assert.equal(quiet([commit(10), review(6)]).calls, "");
  assert.match(quiet([commit(10), review(8)]).calls, /issues\/7\/comments [^]*oopsie: quiet pull request[^]*Hi @ana!/);
  assert.match(quiet([review(8), commit(7, 2)]).calls, /Hi @ana!/); // main was merged into it
  assert.equal(quiet([review(20), comment(12, "oopsie[bot]", "Bot", "<!-- oopsie: quiet pull request -->")]).calls, "");
  assert.match(quiet([review(40), comment(30, "oopsie[bot]", "Bot", "<!-- oopsie: quiet pull request -->"), commit(20), review(9)]).calls, /Hi @ana!/);
  assert.equal(quiet([review(20), comment(3, "boss")]).calls, "");
});

test("quiet-pulls.sh leaves people alone when it's our turn", () => {
  for (const timeline of [[], [commit(30)], [review(20), commit(15)], [review(20), comment(15, "ana")], [review(20), review(18, "approved")],
    [review(20, "commented")], [review(20, "changes_requested", "eve", "NONE")], [review(20), { event: "head_ref_force_pushed" }]]) {
    assert.equal(quiet(timeline).calls, "", JSON.stringify(timeline));
  }
  assert.equal(quiet([review(20)], { draft: true }).calls, "");
  assert.equal(quiet([review(20)], { author_association: "COLLABORATOR" }).calls, "");
  const { calls, printed } = quiet([review(20)], {}, ["try"]);
  assert.equal(calls, "");
  assert.equal(printed, "#7: ask @ana\n");
});
