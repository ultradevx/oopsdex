// Makes letters-*.png and letters.json from letters.html, with Chrome or Edge without a window.
// Set CHROME to the program if it isn't found.
import { execFileSync } from "node:child_process";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
import { pathToFileURL } from "node:url";

const chrome = [process.env.CHROME, "/usr/bin/google-chrome",
  "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
  "C:/Program Files/Google/Chrome/Application/chrome.exe",
  "C:/Program Files (x86)/Microsoft/Edge/Application/msedge.exe"].find((p) => p && fs.existsSync(p));
const profile = fs.mkdtempSync(path.join(os.tmpdir(), "letters-"));
const dom = execFileSync(chrome, ["--headless", "--disable-gpu", "--allow-file-access-from-files",
  `--user-data-dir=${profile}`, "--virtual-time-budget=10000", "--dump-dom",
  pathToFileURL(path.join(import.meta.dirname, "letters.html")).href], { maxBuffer: 1 << 26 }).toString();
const { characters, sizes } = JSON.parse(dom.match(/<pre id="out">(.*?)<\/pre>/s)[1]
  .replaceAll("&lt;", "<").replaceAll("&gt;", ">").replaceAll("&amp;", "&"));
const widths = {};
for (const [size, letters] of Object.entries(sizes)) {
  fs.writeFileSync(path.join(import.meta.dirname, `letters-${size}.png`), Buffer.from(letters.png, "base64"));
  widths[size] = letters.widths;
}
fs.writeFileSync(path.join(import.meta.dirname, "letters.json"), JSON.stringify({ characters, widths }) + "\n");
