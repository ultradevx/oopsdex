// Starts VS Code with the extension and runs suite.js in it: node test/integration/run.js
// It downloads VS Code the first time. oopsdex must be in the PATH, and OOPSDEX_OLD must be
// a folder with a copy that says it is old (see .github/workflows/vscode.yml). On Linux without a
// screen, start it with xvfb-run -a.
"use strict";

const fs = require("node:fs");
const os = require("node:os");
const path = require("node:path");
const { runTests } = require("@vscode/test-electron");

async function main() {
  // A copy of the project, in a folder with a strange name: it must reach oopsdex as one
  // argument, and never run a command. Windows allows no " in names.
  const parent = fs.mkdtempSync(path.join(os.tmpdir(), "oopsdex-test-"));
  const project = path.join(parent, "my project; echo it's & (odd) $HOME");
  fs.cpSync(path.join(__dirname, "..", "project"), project, { recursive: true });
  try {
    await runTests({
      extensionDevelopmentPath: path.join(__dirname, "..", ".."),
      extensionTestsPath: path.join(__dirname, "suite.js"),
      launchArgs: [project, "--disable-extensions"],
    });
  } finally {
    fs.rmSync(parent, { recursive: true, force: true });
  }
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
