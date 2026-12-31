// Installs the npm packages like a user does, with the program of this system, and starts it.
// Run it with: node --test scripts/npm/npm.test.js
"use strict";
const { test } = require("node:test");
const assert = require("node:assert/strict");
const { execFileSync, spawnSync } = require("node:child_process");
const fs = require("node:fs");
const os = require("node:os");
const path = require("node:path");

const windows = process.platform === "win32";
const npm = (args, cwd) => execFileSync("npm", args, { cwd, encoding: "utf8", shell: windows, stdio: ["ignore", "pipe", "inherit"] });

test("npm installs Oopsdex and starts it, without install scripts", () => {
  const work = fs.mkdtempSync(path.join(os.tmpdir(), "oopsdex npm "));
  try {
    const go = { win32: "windows" }[process.platform] || process.platform;
    const arch = { x64: "amd64" }[process.arch] || process.arch;
    fs.mkdirSync(path.join(work, "programs"));
    execFileSync("go", ["build", "-ldflags", "-X main.version=v1.2.3", "-o", path.join(work, "programs", `oopsdex_${go}_${arch}${windows ? ".exe" : ""}`), "."], {
      cwd: path.join(__dirname, "../.."),
      stdio: "inherit",
    });
    const names = execFileSync(process.execPath, [path.join(__dirname, "build.js"), "v1.2.3", path.join(work, "programs"), path.join(work, "packages")], {
      encoding: "utf8",
      env: { ...process.env, OOPSDEX_ONE_SYSTEM: "1" },
    }).trim().split("\n");
    assert.deepEqual(names, [`oopsdex-${go}-${process.arch}`, "oopsdex"]);

    // npm blocks a security tool that doesn't say so, and also a later version that leaves it out.
    for (const name of names) {
      const { contentPolicy, scripts } = JSON.parse(fs.readFileSync(path.join(work, "packages", name, "package.json"), "utf8"));
      assert.deepEqual([contentPolicy, scripts], [{ class: "dual-use" }, undefined], name);
    }

    const app = path.join(work, "app");
    fs.mkdirSync(app);
    fs.writeFileSync(path.join(app, "package.json"), '{ "name": "app", "private": true }');
    const files = names.map((name) => {
      npm(["pack", "--silent", "--pack-destination", ".."], path.join(work, "packages", name));
      return `../packages/${name}-1.2.3.tgz`;
    });
    npm(["install", "--ignore-scripts", "--no-audit", "--no-fund", "--silent", ...files], app);

    for (const name of names) {
      assert.match(fs.readFileSync(path.join(app, "node_modules", name, "DISCLOSURE"), "utf8"), /^Oopsdex is a security tool/, name);
    }

    const run = (...args) => spawnSync("npx", ["--no-install", "oopsdex", ...args], { cwd: app, encoding: "utf8", shell: windows });
    assert.match(run("version").stdout, /^oopsdex v1\.2\.3/);
    fs.writeFileSync(path.join(app, "error.log"), "npm error code ERESOLVE\nnpm error ERESOLVE unable to resolve dependency tree\n");
    const known = run("explain", "error.log");
    assert.equal(known.status, 0, known.stderr);
    assert.match(known.stdout, /Fix:/);
    const failed = run("run", "--", "node", "missing.js");
    assert.equal(failed.status, 1, "the exit code of the program is passed on");

    fs.rmSync(path.join(app, "node_modules", names[0]), { recursive: true });
    const missing = run("version");
    assert.equal(missing.status, 2);
    assert.match(missing.stderr, /isn't installed/);
  } finally {
    fs.rmSync(work, { recursive: true, force: true });
  }
});

// The real npm reads the folders here, as it reads "a/b" as a repository on GitHub. It only
// packs them: the npm and the curl in front of it make sure that nothing is published.
test("publish.sh gives npm the folders, publishes nothing directly, and leaves out what npm already has", { skip: windows }, () => {
  const work = fs.mkdtempSync(path.join(os.tmpdir(), "oopsdex npm "));
  try {
    for (const name of ["first", "second", "third"]) {
      fs.mkdirSync(path.join(work, "packages", name), { recursive: true });
      fs.writeFileSync(path.join(work, "packages", name, "package.json"), JSON.stringify({ name, version: "1.2.3" }));
    }
    fs.writeFileSync(path.join(work, "names.txt"), "first\nsecond\nthird\n");
    const real = execFileSync("which", ["npm"], { encoding: "utf8" }).trim();
    fs.mkdirSync(path.join(work, "bin"));
    fs.writeFileSync(path.join(work, "bin/npm"), `#!/usr/bin/env bash
[ "$1 $2" = "stage publish" ] || exit 1
echo "options: \${*:4}"
cat # like a program that asks something
exec "${real}" pack --dry-run --silent "$3"
`, { mode: 0o755 });
    fs.writeFileSync(path.join(work, "bin/curl"), `#!/usr/bin/env bash
case "$*" in */second/1.2.3) printf 200 ;; *) printf 404 ;; esac
`, { mode: 0o755 });
    const out = execFileSync(path.join(__dirname, "publish.sh"), ["names.txt", "packages"], {
      cwd: work,
      encoding: "utf8",
      env: { ...process.env, PATH: `${path.join(work, "bin")}:${process.env.PATH}`, HOME: work, NPM_TOKEN: "" },
    });
    assert.deepEqual(out.trim().split("\n"), [
      "options: --access public --provenance", "first-1.2.3.tgz",
      "second 1.2.3 is already on npm.",
      "options: --access public --provenance", "third-1.2.3.tgz",
    ]);
  } finally {
    fs.rmSync(work, { recursive: true, force: true });
  }
});
