// The card that AI apps like Claude and ChatGPT show for an answer of our MCP server: an error with its fix, the possible
// problems in a piece of code, or a list of entries. It is an MCP App, see
// https://modelcontextprotocol.io/seps/1865-mcp-apps-interactive-user-interfaces-for-mcp
//
// The app shows it in a closed frame. It loads nothing, sends nothing to us, and saves nothing. A button only writes into the
// chat or opens a page after a click, and the app can ask the person first. An AI app without cards gets the same text as before.

export const CARD = {
  uri: "ui://oopsdex/card",
  name: "oopsdex-card",
  title: "Oopsdex",
  description: "Shows an error with its fix, possible security problems, help after a hack or a scam, the signs in a message, what a virus does, or entries of the handbook.",
  mimeType: "text/html;profile=mcp-app",
};

// What the app needs to know: no address is loaded or asked, and the card has its own border.
export const CARD_RULES = { ui: { csp: { connectDomains: [], resourceDomains: [] }, permissions: { clipboardWrite: {} }, prefersBorder: false } };

const STYLE = `
:root{color-scheme:light;--t:#16171d;--q:#55565e;--c:#fff;--line:#dcdfe6;--edge:#b4b7c1;--on:#eceef3;--red:#c42c19;--ok:#1c7d3d}
:root[data-theme=dark]{color-scheme:dark;--t:#eceef3;--q:#acafbb;--c:#20232c;--line:#383b47;--edge:#5b5f6e;--on:#2d313d;--red:#ff7a66;--ok:#58c27d}
*{box-sizing:border-box;margin:0}
body{font:15px/1.5 var(--font-sans,system-ui,-apple-system,"Segoe UI",sans-serif);color:var(--t);background:none}
#card{border:1px solid var(--line);border-radius:14px;background:var(--c);overflow:hidden}
.top{display:flex;align-items:center;gap:11px;padding:12px 16px;border-bottom:1px solid var(--line)}
.top svg{width:30px;height:30px;flex:none}
.top b{font-size:16px;font-weight:650}
.top span{margin-left:auto;color:var(--q);font-size:13.5px}
.in{padding:16px;min-width:0}
h2{font-size:19px;line-height:1.3;font-weight:700;overflow-wrap:anywhere}
h3{margin:16px 0 4px;font-size:13.5px;font-weight:600;color:var(--q)}
p,li{overflow-wrap:anywhere}
p+p{margin-top:8px}
code{font:.88em ui-monospace,SFMono-Regular,Consolas,monospace;background:var(--on);border-radius:4px;padding:1px 5px;overflow-wrap:anywhere}
.code{margin:8px 0 4px;border-radius:9px;background:#0f1118;color:#f2f2f4;overflow:hidden}
.code pre{padding:10px 13px;overflow-x:auto;font:13px/1.6 ui-monospace,SFMono-Regular,Consolas,monospace;white-space:pre-wrap;overflow-wrap:anywhere}
.code div{display:flex;justify-content:space-between;align-items:center;padding:5px 7px 0 13px;color:#a9acb8;font-size:12.5px}
.code button{min-height:0;padding:2px 10px;border-color:#4a4e5d;background:none;color:#eceef3;font-size:12.5px}
ol{list-style:none;padding:0;counter-reset:n}
ol>li{position:relative;padding:6px 0 6px 36px;counter-increment:n}
ol>li::before{content:counter(n);position:absolute;left:0;top:6px;width:24px;height:24px;border-radius:50%;background:var(--t);color:var(--c);display:grid;place-items:center;font-weight:700;font-size:12.5px}
.points{margin:4px 0;padding-left:18px}
.sign{display:grid;grid-template-columns:20px minmax(0,1fr);gap:10px;padding:10px 0;border-bottom:1px solid var(--line)}
.sign svg{width:18px;height:18px;margin-top:3px;color:var(--red)}
.sign p{color:var(--q);font-size:14px;margin:0}
.words{display:table;margin:4px 0;font-size:14px;background:var(--on);border-radius:5px;padding:1px 7px;overflow-wrap:anywhere}
.goes{margin:8px 0;padding:9px 13px;border:1px solid var(--line);border-radius:9px;overflow-wrap:anywhere}
.goes b{display:block}
.goes .bad{color:var(--red)}
.quiet{color:var(--q);font-size:14px}
.ok{color:var(--ok);font-weight:600;font-size:13.5px}
.not{color:var(--q);font-size:13.5px}
.in>.not,.in>.ok{margin-top:10px}
.two{display:grid;grid-template-columns:236px minmax(0,1fr)}
.list{padding:8px;border-right:1px solid var(--line)}
.list button{display:block;width:100%;min-height:0;padding:9px 11px;border:0;background:none;text-align:left;font-weight:600;line-height:1.3}
.list button+button{margin-top:2px}
.list button[aria-pressed=true]{background:var(--on)}
.list small,.hits small{display:block;margin-top:2px;color:var(--q);font-size:13px;font-weight:400}
.hits{list-style:none;padding:4px 16px}
.hits li{display:flex;align-items:center;gap:12px;padding:10px 0;border-bottom:1px solid var(--line)}
.hits li:last-child{border:0}
.acts+.hits{border-top:1px solid var(--line)}
.hits div{flex:1;min-width:0;font-weight:600}
.acts{display:flex;flex-wrap:wrap;align-items:center;gap:8px;padding:12px 16px;border-top:1px solid var(--line)}
.acts small{margin-left:auto;color:var(--q);font-size:13px}
button{min-height:36px;padding:6px 14px;border:1px solid var(--edge);border-radius:8px;background:var(--c);color:inherit;font-family:inherit;font-size:14px;font-weight:600;line-height:1.3;cursor:pointer}
button:hover{background:var(--on)}
button.main{background:#ffcf33;border-color:#cf9f00;color:#16171d}
button.main:hover{background:#ffd95c}
button:disabled{opacity:.6;cursor:default}
:focus-visible{outline:2px solid var(--t);outline-offset:2px}
@media(max-width:560px){.two{display:block}.list{border-right:0;border-bottom:1px solid var(--line)}.top span{display:none}.acts button{flex:1 1 100%}}
`;

const SCRIPT = String.raw`
"use strict";
(() => {
  const root = document.getElementById("card"), logo = document.getElementById("logo").content, warn = document.getElementById("warn").content;
  const TICK = "\x60", FENCE = /^\x60{3}(\w*)/, ALONE = /^\x60([^\x60]+)\x60$/; // this file is in a text with ticks around it
  const waiting = new Map();
  let last = 0, input = {}, can = {}, chosen = 0, result = null, back = null;

  // ---- What the AI app and the card say to each other ----

  const send = (message) => parent.postMessage({ jsonrpc: "2.0", ...message }, "*");
  const ask = (method, params) => new Promise((done, fails) => {
    waiting.set(++last, { done, fails });
    send({ id: last, method, params });
  });

  addEventListener("message", (e) => {
    const m = e.data;
    if (e.source !== parent || !m || m.jsonrpc !== "2.0") return;
    if (m.method === undefined) {
      const one = waiting.get(m.id);
      waiting.delete(m.id);
      if (one) m.error ? one.fails(m.error) : one.done(m.result || {});
      return;
    }
    const p = m.params || {};
    if (m.method === "ui/notifications/tool-input") input = p.arguments || {};
    else if (m.method === "ui/notifications/tool-result") { result = p; chosen = 0; back = null; draw(); }
    else if (m.method === "ui/notifications/tool-cancelled") note("Nothing was looked up.");
    else if (m.method === "ui/notifications/host-context-changed") look(p);
    else if (m.id !== undefined) send({ id: m.id, result: {} }); // ping, and the end of the card
  });

  function look(context) {
    if (context.theme) document.documentElement.dataset.theme = context.theme;
    const own = context.styles && context.styles.variables || {};
    if (own["--font-sans"]) document.documentElement.style.setProperty("--font-sans", own["--font-sans"]);
  }

  // ---- The parts of a card. Every text goes in as a text, so nothing in it can run ----

  function make(tag, look, ...children) {
    const e = document.createElement(tag);
    if (look) e.className = look;
    e.append(...children.filter((c) => c !== null && c !== ""));
    return e;
  }

  function button(text, look, does) {
    const b = make("button", look, text);
    b.type = "button";
    b.onclick = () => does(b);
    return b;
  }

  // say writes into the chat, as the person who clicked. Some apps ask them first.
  const say = (text) => async (b) => {
    const was = b.textContent;
    b.disabled = true;
    try {
      await ask("ui/message", { role: "user", content: { type: "text", text } });
      b.textContent = "Sent to the chat";
    } catch {
      b.disabled = false;
      b.textContent = "Ask it in the chat";
      setTimeout(() => (b.textContent = was), 4000);
    }
  };

  const open = (url) => () => ask("ui/open-link", { url }).catch(() => {});

  async function copy(text, b) {
    let done = false;
    try {
      await navigator.clipboard.writeText(text);
      done = true;
    } catch { // not every app allows it, so try the old way
      const t = make("textarea", "");
      t.value = text;
      t.style.position = "fixed";
      t.style.opacity = "0";
      document.body.append(t);
      t.select();
      done = document.execCommand("copy");
      t.remove();
    }
    b.textContent = done ? "Copied" : "Select it";
    setTimeout(() => (b.textContent = "Copy"), 2000);
  }

  const code = (text, name) => make("div", "code", make("div", "", make("span", "", name || ""), button("Copy", "", (b) => copy(text, b))), make("pre", "", text));

  // inline reads code between two ticks in a sentence, and bold words.
  const inline = (text) => text.split(TICK).flatMap((part, n) => (n % 2 ? [make("code", "", part)] : part.split("**").map((words, m) => (m % 2 ? make("b", "", words) : words)))).filter((part) => part !== "");

  // block reads the small part of Markdown that the handbook uses: paragraphs, and code.
  function block(text) {
    const out = [];
    let words = [], points = null, point = null;
    const flush = () => { // a point of a list, or a paragraph
      if (words.length && point) point.append(...inline(words.join(" ")));
      else if (words.length) out.push(make("p", "", ...inline(words.join(" "))));
      words = [];
      point = null;
    };
    const lines = text.split("\n");
    for (let i = 0; i < lines.length; i++) {
      const line = lines[i].trim(), fence = FENCE.exec(line), alone = ALONE.exec(line);
      if (fence) {
        flush();
        const deep = lines[i].length - lines[i].trimStart().length, own = [];
        while (++i < lines.length && !FENCE.test(lines[i].trim())) own.push(lines[i].slice(0, deep).trim() ? lines[i] : lines[i].slice(deep));
        out.push(code(own.join("\n"), fence[1]));
      } else if (alone && /[:.]$/.test((words[words.length - 1] || "").trim() || ":")) {
        flush();
        out.push(code(alone[1]));
      } else if (!line) {
        flush();
      } else if (/^[-*] /.test(line)) {
        flush();
        if (!points) out.push(points = make("ul", "points"));
        point = make("li", "");
        points.append(point);
        words.push(line.slice(2));
      } else {
        words.push(line);
      }
    }
    flush();
    return out;
  }

  // steps reads a fix, and says what somebody tried on a real app. The text for the AI says the same, see tested.go.
  function steps(text, tests) {
    const ran = new Set(tests.flatMap((t) => t.steps || [])), parts = text.split(/^\d+\. +/m);
    const end = ran.size && parts.length > 1 ? [] : [tests.length ? make("p", "ok", "✓ A part of this fix ran on a real app") : make("p", "not", "○ Not tested on a real app yet")];
    if (parts.length < 2) return [...block(text), ...end];
    const list = make("ol", "", ...parts.slice(1).map((part, n) => make("li", "", ...block(part), ran.has(n + 1) ? make("p", "ok", "✓ Somebody tried this on a real app") : ran.size ? make("p", "not", "○ Not tested yet") : null)));
    return [...(parts[0].trim() ? block(parts[0]) : []), list, ...end];
  }

  // advice reads an answer for everybody. What comes after the last step isn't a part of this step.
  function advice(text) {
    const parts = text.split(/^\d+\. +/m), [last, ...rest] = parts.length > 1 ? parts.pop().split("\n\n") : [""];
    if (!last) return block(text);
    return [...(parts[0].trim() ? block(parts[0]) : []), make("ol", "", ...[...parts.slice(1), last].map((part) => make("li", "", ...block(part)))), ...block(rest.join("\n\n"))];
  }

  const top = (title, about) => make("div", "top", logo.cloneNode(true), make("b", "", title), about ? make("span", "", about) : null);
  const acts = (...all) => make("div", "acts", ...all.filter(Boolean));

  function show(...parts) {
    root.replaceChildren(...parts.filter(Boolean));
    size();
  }

  const note = (text) => show(top("Oopsdex"), make("div", "in", make("p", "", text)));

  // ---- The cards ----

  const names = { php: "PHP", js: "JavaScript", python: "Python", go: "Go", rust: "Rust", java: "Java", csharp: "C#" };
  const isCheck = (e) => e.risk !== undefined;

  // lineOf finds the number of a line in the code that somebody gave.
  function lineOf(e) {
    if (!e.text || typeof input.code !== "string") return 0;
    return input.code.split("\n").findIndex((line) => line.trim() === e.text.trim()) + 1;
  }

  function entry(e) {
    const n = lineOf(e);
    return make("div", "in",
      make("h2", "", e.title),
      e.text ? code(e.text.trim(), n ? "Line " + n : isCheck(e) ? "Your code" : "Your error") : null,
      make("h3", "", isCheck(e) ? "What can happen" : "Why it happens"), ...block(e.risk || e.cause || ""),
      make("h3", "", isCheck(e) ? "Write it like this" : "How to fix it"), ...steps(e.fix || "", e.tests || []));
  }

  const tell = (e) => "\"" + e.title + "\"" + (e.text ? " in this line: " + e.text.trim() : "") + " (" + e.page + ")";

  const backToList = () => (back ? button("Back to the list", "", () => { const b = back; back = null; result = b; chosen = 0; draw(); }) : null);

  function entryActs(e, all) {
    const check = isCheck(e), more = all.length > 1;
    return acts(
      button(more ? "Fix all " + all.length + " for me" : "Fix it for me", "main", say((check ? "Please fix " + (more ? "these possible security problems" : "this possible security problem") : "Please fix " + (more ? "these errors" : "this error")) + " with the steps of Oopsdex:\n" + all.map((one) => "- " + tell(one)).join("\n"))),
      more ? button("Fix only this one", "", say("Please fix only this one, with the steps of Oopsdex: " + tell(e))) : null,
      check ? null : button("It didn't help", "", say("The fix of Oopsdex for \"" + e.title + "\" didn't help. Please look for another cause."))  ,
      button("Open the page", "", open(e.page)),
      backToList(),
      check ? make("small", "", "Possible, not certain") : null);
  }

  function entries(title, about, all) {
    const e = all[chosen] || all[0];
    if (all.length === 1) return show(top(title, about), entry(e), entryActs(e, all));
    const list = make("div", "list", ...all.map((one, n) => {
      const line = lineOf(one), b = button(one.title, "", () => { chosen = n; draw(); root.querySelectorAll(".list button")[n].focus(); });
      b.setAttribute("aria-pressed", String(one === e));
      if (line) b.append(make("small", "", "Line " + line));
      return b;
    }));
    show(top(title, about), make("div", "two", list, entry(e)), entryActs(e, all));
  }

  // help shows advice about a hack, a scam or protection.
  function help(all) {
    const a = all[chosen] || all[0];
    show(top(a.urgent ? "Do this now" : "Oopsdex can help"), make("div", "in", make("h2", "", a.title), ...advice(a.answer)),
      acts(button("Go through it with me", "main", say("Please go through this with me, one step at a time, and wait for me after each one: \"" + a.title + "\" (" + a.page + ")")),
        button("Not what I mean", "", say("That isn't quite what I mean. Please ask me what happened, one question at a time.")), button("Open the page", "", open(a.page)), backToList()),
      all.length > 1 ? make("ul", "hits", ...all.map((one, n) => (one === a ? null : make("li", "", make("div", "", one.title), button("Show it", "", () => { chosen = n; draw(); }))))) : null);
  }

  const LEVELS = { scam: "This looks like a scam", careful: "Be careful with this message", none: "Oopsdex found no sign of a scam" };

  // message shows the signs of a scam. An address in it is only a text, and never a link.
  function message({ level, signs, links, what_to_do: todo, limits }) {
    const strange = links.filter((l) => l.strange);
    show(top(LEVELS[level], signs.length ? signs.length + (signs.length === 1 ? " sign" : " signs") : ""), make("div", "in",
      ...signs.map((s) => make("div", "sign", warn.cloneNode(true), make("div", "", make("b", "", s.title), ...s.in_message.map((w) => make("span", "words", w)), make("p", "", s.why)))),
      strange.length ? make("h3", "", "Where it really goes") : null,
      ...strange.map((l) => make("div", "goes", make("code", "", l.address), make("b", "bad", l.goes_to + (l.pretends_to_be ? ", and not " + l.pretends_to_be : "")))),
      make("h3", "", "What to do"), make("ol", "", ...todo.map((t) => make("li", "", t))), make("p", "quiet", limits)),
    acts(level === "none" ? null : button("I already clicked", "main", say("I already clicked, answered or paid. Please go through what to do now with me, one step at a time.")),
      button(level === "none" ? "Something feels wrong" : "Help me to check it", level === "none" ? "main" : "", say("Please help me to find out if this message is real, without using the link or the number in it."))));
  }

  // malware explains a name. If it can mean several, the person sees all of them.
  function malware({ sure, families }) {
    if (!families.length) return show(top("Oopsdex doesn't know this name"), make("div", "in", make("p", "", "Antivirus programs also use names that many kinds of malware share, like Agent. So do what your antivirus program says.")));
    if (!sure && chosen < 1 && families.length > 1) return show(top("It can be one of these"), make("ul", "hits", ...families.map((f, n) => make("li", "", make("div", "", f.title, make("small", "", f.systems.join(", "))), button("Show it", "", () => { chosen = n + 1; draw(); })))));
    const f = families[chosen ? chosen - 1 : 0];
    show(top(f.shared ? "Many things have this name" : "What this name means", f.systems.join(", ")), make("div", "in", make("h2", "", f.title), f.names.length ? make("p", "quiet", "Also called " + f.names.slice(0, 6).join(", ")) : null,
      ...advice(f.about), ...f.parts.flatMap((p) => [make("h3", "", p.title), ...advice(p.text)])),
    acts(button("My antivirus found it", "main", say("My antivirus program found " + f.title + ". Please go through what to do now with me, one step at a time.")), button("Open the page", "", open(f.page))));
  }

  async function openEntry(one, b) {
    if (!can.serverTools) return open(one.page)();
    b.disabled = true;
    try {
      const answer = await ask("tools/call", { name: "get_entry", arguments: { id: one.id } });
      if (!answer.structuredContent) throw new Error("no entry");
      back = result;
      result = answer;
      chosen = 0;
      draw();
    } catch {
      b.disabled = false;
      open(one.page)();
    }
  }

  const hits = (all) => make("ul", "hits", ...all.map((one) => make("li", "", make("div", "", one.title, make("small", "", one.id.startsWith("security/") ? "Security" : one.id.startsWith("errors/") ? "Error" : "Help")), button("Show it", "", (b) => openEntry(one, b)))));

  function draw() {
    const data = result && result.structuredContent;
    if (!result) return;
    if (!data) return note((result.content || []).map((c) => c.text || "").join("\n") || "There is no answer.");
    if (data.answers && data.answers.length) return help(data.answers);
    if (data.level) return message(data);
    if (data.families) return malware(data);
    if (data.problems) {
      const about = [names[input.language], typeof input.code === "string" ? input.code.split("\n").length + (input.code.includes("\n") ? " lines" : " line") : ""].filter(Boolean).join(" · ");
      if (!data.problems.length) return show(top("Code check", about), make("div", "in", make("h2", "", "Oopsdex found nothing"), make("p", "", "That doesn't prove that the code is secure. Oopsdex only knows the patterns in its handbook.")));
      return entries(data.problems.length === 1 ? "1 possible problem" : data.problems.length + " possible problems", about, data.problems);
    }
    if (data.findings && data.findings.length) return entries(data.findings.length === 1 ? "Oopsdex knows this error" : "Oopsdex knows " + data.findings.length + " of these errors", "", data.findings);
    if (data.findings) return show(top("Oopsdex doesn't know this error yet"), ...(data.similar.length ? [make("div", "in", make("p", "", "These look similar. Check if they are really the same:")), hits(data.similar)] : [make("div", "in", make("p", "", "Nobody wrote it down yet. If you solve it, you can add it, and help the next person."))]), acts(button("Add this error", "", open("https://oopsdex.com/contribute/"))));
    if (data.results) return data.results.length ? show(top("The handbook", input.query ? "“" + input.query + "”" : ""), hits(data.results)) : note("The handbook has nothing about that.");
    if (data.id) return entries(isCheck(data) ? "A security check" : "An error", "", [data]);
    note("There is no answer.");
  }

  // ---- The start ----

  let high = 0;
  function size() {
    const height = Math.ceil(root.getBoundingClientRect().height);
    if (height === high) return;
    high = height;
    send({ method: "ui/notifications/size-changed", params: { width: Math.ceil(root.getBoundingClientRect().width), height } });
  }

  if (matchMedia("(prefers-color-scheme: dark)").matches) document.documentElement.dataset.theme = "dark";
  ask("ui/initialize", { protocolVersion: "2026-01-26", appInfo: { name: "oopsdex", version: "1" }, appCapabilities: { availableDisplayModes: ["inline"] } }).then((host) => {
    can = host.hostCapabilities || {};
    look(host.hostContext || {});
    send({ method: "ui/notifications/initialized", params: {} });
    new ResizeObserver(size).observe(root);
  }, () => {});
})();
`;

const LOGO = `<svg aria-hidden="true" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 512 512"><title>Oopsdex</title><defs><clipPath id="l"><path d="M40 210L268 232V430H40z"/></clipPath><clipPath id="q"><path d="M272 262L476 232V430H272z"/></clipPath><mask id="cut" maskUnits="userSpaceOnUse" x="0" y="0" width="512" height="512"><rect width="512" height="512" fill="#fff"/><g transform="translate(336 14) rotate(8) scale(.94)"><path d="M58 0L4 92H44L26 168L104 66H62L88 0z" fill="#000" stroke="#000" stroke-width="38" stroke-linejoin="round"/></g></mask></defs><g mask="url(#cut)"><path d="M162.56 90H349.44C447.42 90 504 146.58 504 244.56V347.44C504 445.42 447.42 502 349.44 502H162.56C64.58 502 8 445.42 8 347.44V244.56C8 146.58 64.58 90 162.56 90z" fill="#b3261a"/><path d="M162.56 66H349.44C447.42 66 504 122.58 504 220.56V323.44C504 421.42 447.42 478 349.44 478H162.56C64.58 478 8 421.42 8 323.44V220.56C8 122.58 64.58 66 162.56 66z" fill="#ff4a36"/><path d="M158.72 98H353.28C428.54 98 472 141.46 472 216.72V327.28C472 402.54 428.54 446 353.28 446H158.72C83.46 446 40 402.54 40 327.28V216.72C40 141.46 83.46 98 158.72 98z" fill="#16171d"/></g><g clip-path="url(#l)"><path fill-rule="evenodd" fill="#fff" d="M69 268a95 95 0 1 0 190 0a95 95 0 1 0 -190 0zM138 272a52 52 0 1 0 104 0a52 52 0 1 0 -104 0z"/><circle cx="209" cy="252" r="17" fill="#fff"/></g><g clip-path="url(#q)"><path fill-rule="evenodd" fill="#fff" d="M287 288a71 71 0 1 0 142 0a71 71 0 1 0 -142 0zM336 292a39 39 0 1 0 78 0a39 39 0 1 0 -78 0z"/><circle cx="389" cy="277" r="13" fill="#fff"/></g><path d="M234 402Q288 418 322 378" fill="none" stroke="#fff" stroke-width="21" stroke-linecap="round"/><g transform="translate(336 14) rotate(8) scale(.94)"><path d="M58 0L4 92H44L26 168L104 66H62L88 0z" fill="#ffcb2e" stroke="#ffcb2e" stroke-width="10" stroke-linejoin="round"/></g></svg>`;

export const CARD_PAGE = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>Oopsdex</title>
<style>${STYLE}</style>
</head>
<body>
<template id="logo">${LOGO}</template>
<template id="warn"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M12 3 2.5 20h19zM12 10v4M12 17.2v.1"/></svg></template>
<main id="card" aria-live="polite"></main>
<script>${SCRIPT}</script>
</body>
</html>
`;
