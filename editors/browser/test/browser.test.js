// Tests the extension in a real Chrome and a real Firefox. Run it from the main folder:
//   ./scripts/build-browser.sh v0.0.1 && node --test editors/browser/test/browser.test.js
import assert from "node:assert/strict";
import { execFileSync, spawn } from "node:child_process";
import { existsSync, mkdtempSync, readFileSync, rmSync } from "node:fs";
import { createServer } from "node:http";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { after, before, test } from "node:test";
import { fileURLToPath } from "node:url";

const ZIP = fileURLToPath(new URL("../../../dist/oopsdex-browser.zip", import.meta.url));
const find = (...files) => files.find((file) => file && existsSync(file));
const chrome = find(process.env.CHROME, "/usr/bin/google-chrome", "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome");
const geckodriver = find(process.env.GECKODRIVER, process.env.GECKOWEBDRIVER && join(process.env.GECKOWEBDRIVER, "geckodriver"), "/opt/homebrew/bin/geckodriver");
const skip = (program, name) => !program && !process.env.CI ? `${name} isn't installed here` : false; // in CI, they must run

const ERROR = "SQLSTATE[HY000] [2002] Connection refused";
const TITLE = "Laravel can't reach the database server";
const PAGE = `<!doctype html><title>Log</title><p id="log">Welcome ${"x".repeat(1500)} ${ERROR}</p><p id="other">All is fine</p>`;

const work = mkdtempSync(join(tmpdir(), "oopsdex-browser-"));
const folder = join(work, "extension");
let server, address;
const asked = []; // what the browsers wanted from the internet: nothing may come from the extension
before(async () => {
  execFileSync("unzip", ["-q", ZIP, "-d", folder]);
  server = createServer((request, response) => {
    asked.push(request.url);
    response.setHeader("Content-Type", "text/html").end(PAGE);
  });
  await new Promise((resolve) => server.listen(0, "127.0.0.1", resolve));
  address = `http://127.0.0.1:${server.address().port}/`;
});
after(() => {
  server.close();
  rmSync(work, { recursive: true, force: true, maxRetries: 5 });
});

// until asks again and again until the answer is something.
async function until(what, ask) {
  for (const end = Date.now() + 20_000; Date.now() < end;) {
    const answer = await ask();
    if (answer) return answer;
    await new Promise((resolve) => setTimeout(resolve, 100));
  }
  throw new Error(`no ${what} after 20 seconds`);
}

// startChrome loads the extension. Chrome only takes one from a program over a pipe.
async function startChrome() {
  const browser = spawn(chrome, ["--headless", "--no-sandbox", "--disable-gpu", "--no-first-run", `--user-data-dir=${join(work, "chrome")}`,
    "--remote-debugging-pipe", "--enable-unsafe-extension-debugging", "--host-resolver-rules=MAP * ~NOTFOUND, EXCLUDE 127.0.0.1", "about:blank"],
  { stdio: ["ignore", "ignore", "ignore", "pipe", "pipe"] });
  let number = 0, text = "";
  const open = new Map();
  browser.stdio[4].on("data", (data) => {
    text += data;
    for (let end; (end = text.indexOf("\0")) >= 0; text = text.slice(end + 1)) {
      const { id, result, error } = JSON.parse(text.slice(0, end));
      if (open.has(id)) open.get(id)(error ? Promise.reject(new Error(error.message)) : result);
      open.delete(id);
    }
  });
  const send = (method, params = {}, sessionId) => new Promise((resolve) => {
    open.set(++number, resolve);
    browser.stdio[3].write(`${JSON.stringify({ id: number, method, params, sessionId })}\0`);
  });
  const { id } = await send("Extensions.loadUnpacked", { path: folder });
  const targets = async () => (await send("Target.getTargets")).targetInfos;
  // attach returns a function that runs code in a page or in the background of the extension.
  const attach = async (targetId) => {
    const { sessionId } = await send("Target.attachToTarget", { targetId, flatten: true });
    return async (code) => {
      const { result, exceptionDetails } = await send("Runtime.evaluate", { expression: code, awaitPromise: true, returnByValue: true }, sessionId);
      if (exceptionDetails) throw new Error(exceptionDetails.exception?.description ?? exceptionDetails.text);
      return result.value;
    };
  };
  const close = async () => {
    const closed = new Promise((resolve) => { browser.on("close", resolve); });
    browser.kill();
    await closed;
  };
  return { id, send, targets, attach, close };
}

test("Chrome", { skip: skip(chrome, "Chrome") }, async (t) => {
  const { id, send, targets, attach, close } = await startChrome();
  t.after(close);
  const box = async () => (await targets()).find(({ type, url }) => type === "page" && url.startsWith(`chrome-extension://${id}/box.html`));

  await t.test("the menu opens a window with the answer", async () => {
    const worker = await until("background", async () => (await targets()).find(({ type, url }) => type === "service_worker" && url.includes(id)));
    const background = await attach(worker.targetId);
    await until("start of the background", () => background("Boolean(globalThis.chrome?.contextMenus)"));
    // A program can't click in the menu of Chrome, so this gives the extension the click.
    await background(`chrome.contextMenus.onClicked.dispatch({ menuItemId: "explain", selectionText: ${JSON.stringify(`Welcome ${"x".repeat(1500)} ${ERROR}`)} }, {})`);
    const page = await attach((await until("window", box)).targetId);
    const answer = await until("answer", () => page('document.querySelector("#answer")?.innerText'));
    for (const want of [TITLE, ERROR, "Cause", "Fix", "Check that the database is running."]) assert.ok(answer.includes(want), `want ${want} in ${answer}`);
    assert.ok(!(await box()).url.includes("SQLSTATE"), "the text must not be in the address");
    assert.deepEqual(await background("chrome.permissions.getAll()"), { origins: [], permissions: ["contextMenus"] });
  });

  await t.test("somebody pastes an error", async () => {
    const { targetId } = await send("Target.createTarget", { url: `chrome-extension://${id}/box.html` });
    const page = await attach(targetId);
    const paste = (value) => page(`(async () => {
      const text = document.querySelector("#text"), answer = document.querySelector("#answer");
      answer.replaceChildren(); text.value = ${JSON.stringify(value)}; text.dispatchEvent(new Event("input"));
      for (let i = 0; i < 100 && !answer.innerText; i++) await new Promise((resolve) => setTimeout(resolve, 50));
      return answer.innerText;
    })()`);
    await until("page", () => page('document.readyState === "complete" && Boolean(document.querySelector("#text"))'));
    assert.match(await paste(`first line\n${ERROR}`), /^Laravel can't reach the database server/);
    assert.match(await paste("Error: conection refused by the database server"), /looks similar/);
    assert.match(await paste("qwertz"), /doesn't know this error yet/);
    assert.match(await paste("SQLSTATE[HY000] [2002] <img src=x onerror=alert(1)> Connection refused"), /./);
    assert.equal(await page("document.querySelectorAll('#answer img').length"), 0);

    // The rules in manifest.json are what makes "sends nothing" true, also after a mistake in the code.
    asked.length = 0;
    assert.equal(await page(`fetch("${address}secret").then(() => "sent", () => "refused")`), "refused");
    assert.deepEqual(asked, []);
  });

  await t.test("every entry", async () => {
    const page = await attach((await box()).targetId);
    const problems = await page(`(async () => {
      const [{ markdown }, { explain, prepare }, { parts }] = await Promise.all(["./markdown.js", "./search.js", "./box.js"].map((name) => import(name)));
      const handbook = await (await fetch("handbook.json")).json(), problems = [];
      const { errors } = prepare(handbook);
      for (const entry of handbook.errors) {
        for (const example of entry.found) if (!explain(parts(example), errors).findings.some((found) => found.entry.id === entry.id)) problems.push(entry.id + " isn't found");
        for (const text of [entry.why, entry.fix]) {
          const words = (value) => value.replace(/\`\`\`\\w*|\`/g, "").replace(/[0-9]+\\.|-|\\s+/g, ""); // the marks of a list aren't text
          if (words(markdown(text).textContent) !== words(text)) problems.push(entry.id + " loses text");
        }
      }
      return [handbook.errors.length > 250, problems];
    })()`);
    assert.deepEqual(problems, [true, []]);
  });
});

test("Firefox", { skip: skip(geckodriver, "geckodriver") }, async (t) => {
  const driver = spawn(geckodriver, ["--port", "4455", "--allow-system-access"], { stdio: "ignore" });
  let session = "";
  t.after(async () => {
    if (session) await ask("DELETE", "").catch(() => {}); // closes Firefox
    driver.kill();
  });
  const ask = async (method, path, body) => {
    const response = await fetch(`http://127.0.0.1:4455${session}${path}`, {
      method, headers: { "Content-Type": "application/json" }, body: body && JSON.stringify(body),
    });
    const { value } = await response.json();
    if (!response.ok) throw new Error(`${method} ${path}: ${value.message}`);
    return value;
  };
  await until("geckodriver", () => ask("GET", "/status").then(({ ready }) => ready, () => false));
  const { sessionId } = await ask("POST", "/session", { capabilities: { alwaysMatch: { "moz:firefoxOptions": { args: ["-headless"] } } } });
  session = `/session/${sessionId}`;
  await ask("POST", "/moz/addon/install", { path: ZIP, temporary: true });
  const run = (script, ...args) => ask("POST", "/execute/sync", { script, args });
  const context = (name) => ask("POST", "/moz/context", { context: name });

  asked.length = 0;
  await ask("POST", "/url", { url: address });
  const before = await ask("GET", "/window/handles");
  await run('getSelection().selectAllChildren(document.querySelector("#log"))');
  const element = Object.values(await ask("POST", "/element", { using: "css selector", value: "#log" }))[0];
  await ask("POST", "/actions", { actions: [{ type: "pointer", id: "mouse", actions: [
    { type: "pointerMove", origin: { "element-6066-11e4-a52e-4f735466cecf": element }, x: 0, y: 0 }, { type: "pointerDown", button: 2 }, { type: "pointerUp", button: 2 }] }] });

  // A real click in the real menu, which belongs to Firefox and not to the page
  await context("chrome");
  await until("menu", () => run(`
    const menu = document.querySelector("#contentAreaContextMenu");
    const item = [...menu.querySelectorAll("menuitem")].find(({ label }) => label === "Explain with Oopsdex");
    if (menu.state !== "open" || !item) return false;
    menu.activateItem(item);
    return true;`));
  await context("content");
  const window = await until("window", async () => (await ask("GET", "/window/handles")).find((handle) => !before.includes(handle)));
  await ask("POST", "/window", { handle: window });
  const answer = await until("answer", () => run('return document.querySelector("#answer")?.innerText'));
  for (const want of [TITLE, ERROR, "Cause", "Fix"]) assert.ok(answer.includes(want), `want ${want} in ${answer}`);
  assert.deepEqual(asked.filter((path) => path !== "/" && path !== "/favicon.ico"), []);
});
