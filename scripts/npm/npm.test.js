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
    assert.deepEqual(names, [`oopsdex-${process.platform}-${process.arch}`, "oopsdex"]);

    const app = path.join(work, "app");
    fs.mkdirSync(app);
    fs.writeFileSync(path.join(app, "package.json"), '{ "name": "app", "private": true }');
    const files = names.map((name) => {
      npm(["pack", "--silent", "--pack-destination", ".."], path.join(work, "packages", name));
      return `../packages/${name}-1.2.3.tgz`;
    });
    npm(["install", "--ignore-scripts", "--no-audit", "--no-fund", "--silent", ...files], app);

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
