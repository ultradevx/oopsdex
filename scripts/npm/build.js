// Makes the npm packages from the programs of a release: one for each system, and "oopsdex",
// which starts the right one. npm.yml hands them to npm.
// Usage: node scripts/npm/build.js v0.1.0 <folder with the programs> <new folder>
"use strict";
const fs = require("node:fs");
const path = require("node:path");

// How a release calls each system, and how npm does.
const systems = [
  ["linux", "amd64", "linux", "x64"],
  ["linux", "arm64", "linux", "arm64"],
  ["darwin", "amd64", "darwin", "x64"],
  ["darwin", "arm64", "darwin", "arm64"],
  ["windows", "amd64", "win32", "x64"],
  ["windows", "arm64", "win32", "arm64"],
];

const [, , tag, programs, target] = process.argv;
if (!/^v\d+\.\d+\.\d+$/.test(tag || "") || !programs || !target) {
  console.error("Usage: node scripts/npm/build.js v0.1.0 <folder with the programs> <new folder>");
  process.exit(2);
}
const version = tag.slice(1);
const about = {
  version,
  license: "MIT",
  homepage: "https://oopsdex.com/",
  repository: { type: "git", url: "git+https://github.com/ultradevx/oopsdex.git" },
  bugs: "https://github.com/ultradevx/oopsdex/issues",
  // The program contains the names and patterns of malware, so npm once took it for malware itself. Security tools
  // have to say what they are, here and in the file DISCLOSURE, and may never take it away again:
  // https://docs.npmjs.com/policies/dual-use
  contentPolicy: { class: "dual-use" },
};

function write(name, json, readme) {
  const folder = path.join(target, name);
  fs.mkdirSync(folder, { recursive: true });
  fs.writeFileSync(path.join(folder, "package.json"), JSON.stringify({ name, ...about, ...json }, null, 2) + "\n");
  fs.writeFileSync(path.join(folder, "README.md"), readme);
  fs.copyFileSync(path.join(__dirname, "../../LICENSE"), path.join(folder, "LICENSE"));
  fs.copyFileSync(path.join(__dirname, "DISCLOSURE"), path.join(folder, "DISCLOSURE"));
  return folder;
}

const optionalDependencies = {};
for (const [os, arch, platform, cpu] of systems) {
  const end = os === "windows" ? ".exe" : "";
  const program = path.join(programs, `oopsdex_${os}_${arch}${end}`);
  if (!fs.existsSync(program)) {
    // Only the test makes packages for a single system.
    if (process.env.OOPSDEX_ONE_SYSTEM) continue;
    throw new Error(`${program} is missing`);
  }
  // Not "win32": npm takes a new package with that in its name for spam.
  const name = `oopsdex-${os}-${cpu}`;
  const folder = write(
    name,
    { description: `Oopsdex for ${os} on ${cpu}. Install "oopsdex" instead.`, os: [platform], cpu: [cpu], preferUnplugged: true },
    `# ${name}\n\nThe program of [Oopsdex](https://www.npmjs.com/package/oopsdex) for one system. Install \`oopsdex\` instead: it brings the right one.\n`,
  );
  fs.copyFileSync(program, path.join(folder, "oopsdex" + end));
  fs.chmodSync(path.join(folder, "oopsdex" + end), 0o755);
  optionalDependencies[name] = version;
}

const folder = write(
  "oopsdex",
  {
    description: "Finds security problems in your code and signs of malware on your computer. Explains errors, and how to fix them.",
    keywords: ["security", "malware", "error", "errors", "debugging", "cli", "npm", "laravel", "react", "node", "mcp"],
    bin: { oopsdex: "start.js" },
    engines: { node: ">=18" },
    optionalDependencies,
  },
  fs.readFileSync(path.join(__dirname, "package-readme.md"), "utf8"),
);
fs.copyFileSync(path.join(__dirname, "start.js"), path.join(folder, "start.js"));
fs.chmodSync(path.join(folder, "start.js"), 0o755);
// The packages of the systems come first, so that "oopsdex" never needs one that isn't there yet.
console.log([...Object.keys(optionalDependencies), "oopsdex"].join("\n"));
