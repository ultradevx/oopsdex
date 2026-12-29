// Tests what take.sh understands, and what it does then, with a gh that only writes down
// its calls. Run it with: node --test scripts/take.test.js
"use strict";
const { test } = require("node:test");
const assert = require("node:assert/strict");
const { execFileSync } = require("node:child_process");
const fs = require("node:fs");
const os = require("node:os");
const path = require("node:path");

const script = path.join(__dirname, "take.sh");
const what = (comment) => execFileSync(script, ["what"], { encoding: "utf8", env: { ...process.env, COMMENT: comment } }).trim();

test("take.sh understands how people ask for a task", () => {
  for (const comment of [
    "I'd like to take this one. The pull request is coming in a moment.",
    "I’ll take this one with help from a friend.",
    "Hello! A newcomer here! I have read the guide and I'd like to work on this issue.",
    "hi, I want to work on this issue, could you please assign? :)",
    "I'd like to do this. My plan: fuzz tests",
    "Can I take this?",
    "Please assign this to me",
    "could you assign me?",
    "I would love to try this!",
  ]) assert.equal(what(comment), "ask", comment);
  assert.equal(what("/take"), "take");
  assert.equal(what("Hi!\r\n/take\r\n"), "take");
  assert.equal(what("/drop sorry"), "drop");
});

test("take.sh leaves other comments alone", () => {
  for (const comment of [
    "One detail worth including: check the policy before changing it.",
    "How do I do this on Windows?",
    "I'd like to know more. Does this work?",
    "> I'd like to take this one\n\nIs it still free?",
    "Thanks, I fixed it.",
    "See https://example.com/take for this",
    "$(touch /tmp/no) `id` \"; exit 1",
    "",
  ]) assert.equal(what(comment), "nothing", comment);
});

// run starts take.sh with a fake gh, and returns what it asked GitHub to do.
function run({ comment, assignees = [], labels = ["help wanted"], open = 0, known = "NONE" }) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), "take-"));
  try {
    fs.writeFileSync(path.join(dir, "issue.json"), JSON.stringify({ assignees: assignees.map((login) => ({ login })), labels: labels.map((name) => ({ name })) }));
    fs.writeFileSync(path.join(dir, "gh"), `#!/usr/bin/env bash
case "$*" in
  "api repos/o/r/issues/7") cat "${dir}/issue.json" ;;
  *"assignee=ana"*) echo ${open} ;;
  *) echo "$*" >> "${dir}/calls" ;;
esac
`, { mode: 0o755 });
    fs.writeFileSync(path.join(dir, "calls"), "");
    execFileSync(script, { env: { ...process.env, PATH: `${dir}:${process.env.PATH}`, REPO: "o/r", ISSUE: "7", PERSON: "ana", KNOWN: known, COMMENT: comment } });
    return fs.readFileSync(path.join(dir, "calls"), "utf8");
  } finally {
    fs.rmSync(dir, { recursive: true });
  }
}

test("take.sh gives a free task to the person, with a welcome", () => {
  const calls = run({ comment: "Can I take this?", labels: ["help wanted", "new error"] });
  assert.match(calls, /issues\/7\/assignees -f assignees\[\]=ana/);
  assert.match(calls, /Welcome, @ana! It's yours\. 💛 \[Adding an error\]/);
  assert.match(run({ comment: "/take", known: "CONTRIBUTOR" }), /It's yours, @ana! 💛 \[Setup for working/);
});

test("take.sh doesn't give a task away twice, or too many to one person", () => {
  assert.equal(run({ comment: "Can I take this?", assignees: ["ben"] }), "");
  assert.match(run({ comment: "/take", assignees: ["ben"] }), /already working on this one/);
  assert.equal(run({ comment: "/take", assignees: ["ana"] }), "");
  const many = run({ comment: "/take", open: 3 });
  assert.match(many, /finish one of them first/);
  assert.doesNotMatch(many, /assignees/);
});

test("take.sh frees a task, but only for the person who has it", () => {
  assert.match(run({ comment: "/drop", assignees: ["ana"] }), /-X DELETE repos\/o\/r\/issues\/7\/assignees -f assignees\[\]=ana/);
  assert.equal(run({ comment: "/drop", assignees: ["ben"] }), "");
});

test("take.sh keeps a translation for somebody new", () => {
  const labels = ["help wanted", "translation"];
  for (const known of ["OWNER", "MEMBER", "COLLABORATOR"]) {
    const calls = run({ comment: "/take", labels, known });
    assert.match(calls, /for somebody new who speaks the language, @ana/);
    assert.doesNotMatch(calls, /assignees/);
  }
  assert.match(run({ comment: "/take", labels, known: "CONTRIBUTOR" }), /It's yours, @ana! 💛 \[Translating the website\]/);
  assert.match(run({ comment: "/take", known: "COLLABORATOR" }), /It's yours, @ana!/);
});
