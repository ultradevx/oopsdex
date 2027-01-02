// Looks for the signs of a scam in a message, for our online MCP server. internal/scam does the same in Go for the program. If
// you change one, change both: bot.test.js compares what they find. The signs are in handbook/scam/, and the lists with words and
// names come from internal/scam, both with handbook.json.
//
// It only reads the text: it opens no link, asks nobody, and keeps nothing. No sign doesn't mean that a message is real, so nothing
// here ever says that.

export const MOST = 10_000; // bytes of a message. A longer text is an article, or a log
const MOST_LINKS = 100; // no message has more
const MOST_FOUND = 50; // places of one pattern
const MOST_CLAIMS = 5;

const SPACE = "\\t\\n\\f\\r "; // what \s means in Go
const LONG = "\u017f\u212a"; // an old s and the sign for Kelvin. Go reads them as another s and k

// exact makes a pattern of Go that reads big and small letters the same. JavaScript has a flag for it, but then it reads \b, \s and
// a point differently from Go. So each letter becomes a small set: "ok" is [oO][kKK].
function exact(source, flags = "g") {
  let out = "", set = false;
  for (let i = 0; i < source.length; i++) {
    const c = source[i];
    if (c === "\\") {
      const next = source[++i];
      if (next === "s") out += set ? SPACE : `[${SPACE}]`;
      else if (next === "S") out += `[^${SPACE}]`;
      else if (next === "w" && !set) out += `[\\w${LONG}]`;
      else if (next === "W" && !set) out += `[^\\w${LONG}]`;
      else if (next === "p") out += source[i + 1] === "{" ? "\\p" : `\\p{${source[++i]}}`;
      else out += /[bdwDWnrt]/.test(next) || /[\^$\\.*+?()[\]{}|/-]/.test(next) ? c + next : next;
      if (next === "p" && source[i + 1] === "{") {
        const end = source.indexOf("}", i);
        out += source.slice(i + 1, end + 1);
        i = end;
      }
    } else if (/[a-z]/i.test(c)) {
      const both = c.toLowerCase() + c.toUpperCase() + ({ s: "\u017f", k: "\u212a" }[c.toLowerCase()] ?? "");
      out += set ? both : `[${both}]`;
    } else {
      if (c === "[" || c === "]") set = c === "[";
      out += c === "." && !set ? "[^\\n]" : c;
    }
  }
  return new RegExp(out, flags + "u");
}

// pattern is exact for a pattern of the handbook. Each one begins with (?i).
const pattern = (text, flags) => exact(text.replace(/^\(\?i\)/, ""), flags);
const literal = (text) => text.replace(/[\^$\\.*+?()[\]{}|/]/g, "\\$&");

// lower and raised change one letter after the other, like Go. So "İ" becomes one letter, and "ß" stays.
const ascii = (text) => /^[\x00-\x7f]*$/.test(text);
const lower = (text) => (ascii(text) ? text.toLowerCase() : [...text].map((c) => (c === "\u0130" ? "i" : c.toLowerCase())).join(""));
const raised = (c) => ([...c.toUpperCase()].length === 1 ? c.toUpperCase() : /[\u1f80-\u1f87\u1f90-\u1f97\u1fa0-\u1fa7\u1fb3\u1fc3\u1ff3]/.test(c) ? "" : c);

// bytes writes each byte of a text as one sign, because some lengths in Go are in bytes.
const bytes = (text) => (ascii(text) ? text : String.fromCharCode(...new TextEncoder().encode(text)));
const size = (text) => (ascii(text) ? text.length : new TextEncoder().encode(text).length);

// These letters have no width. Criminals put them into words so that no program finds them.
const UNSEEN = /[\u200b\u200c\u200d\u2060\ufeff\u00ad\u00a0\u2019\u2018]|\r\n/g;
const SEEN = { "\u00a0": " ", "\u2019": "'", "\u2018": "'", "\r\n": "\n" };

function plain(text) {
  text = text.replace(UNSEEN, (c) => SEEN[c] ?? "");
  const space = /\p{White_Space}/u;
  let from = 0, to = text.length;
  while (from < to && space.test(text[from])) from++;
  while (to > from && space.test(text[to - 1])) to--;
  return text.slice(from, to).toWellFormed();
}

const trimEnd = (text, signs) => {
  let to = text.length;
  while (to > 0 && signs.includes(text[to - 1])) to--;
  return text.slice(0, to);
};
const trim = (text, signs) => {
  let from = 0;
  while (from < text.length && signs.includes(text[from])) from++;
  return trimEnd(text.slice(from), signs);
};
// around cuts a text at the first sign. Without it, the second part is null.
const around = (text, sign) => {
  const at = text.indexOf(sign);
  return at < 0 ? [text, null] : [text.slice(0, at), text.slice(at + sign.length)];
};
const cut = (text, most) => ([...text].length > most ? [...text].slice(0, most).join("") + "…" : text);
const cutStart = (text, most) => ([...text].length > most ? "…" + [...text].slice(-most).join("") : text);

// ---- Where an address begins and ends ----

const WEB = exact("\\b(?:https?|hxxps?):/{1,3}[^\\s<>\"]+");
const REST = exact("(?::\\d+)?(?:/[^\\s<>\"]*)?", "y");
const RUN = /[\p{L}\p{N}-]+/gu, RUN_HERE = /[\p{L}\p{N}-]+/uy;
const LETTER = /[\p{L}\p{N}]/u, STARTS = /^[\p{L}\p{N}]/u, ENDS = /[\p{L}\p{N}]$/u, IN_MAIL = /[\p{L}\p{N}._%+-]/u;
const LINK_END = ".,;:!?)]}'*_";
// What is between the text of a link and its address: "paypal.com <https://x.top>", [paypal.com](https://x.top), or
// <a href="https://x.top">paypal.com</a>.
const SHOWN = exact("^(?:\\s*[<(]\\s*|\\]\\()$", ""), TAG = exact("^\"?[^<>]{0,300}>\\s*$", "");

const at = (re, text, from) => {
  re.lastIndex = from;
  return re.exec(text);
};

// nameFrom reads a name with points, like shop.example.com. from is its first letter, and run is the part until the first point.
// end is -1 if it is none. Then no other one begins before next. In Go, this is one pattern. Here, it would be slow for a long text.
function nameFrom(text, from, run) {
  let end = -1, next = from + run.length, label = run;
  while (STARTS.test(label) && ENDS.test(label) && text[next] === ".") {
    const more = at(RUN_HERE, text, next + 1);
    if (!more) break;
    label = more[0];
    next += 1 + label.length;
    if (label.length > 3 || [...label].length > 1) end = next;
  }
  return { end, next };
}

function webPlaces(text) {
  const out = [];
  for (const m of text.matchAll(WEB)) out.push([m.index, m.index + m[0].length]);
  return out;
}

// mailPlaces also gives where the part behind the @ begins.
function mailPlaces(text) {
  const out = [];
  let done = 0;
  for (let sign = text.indexOf("@"); sign >= 0; sign = text.indexOf("@", Math.max(sign + 1, done))) {
    let from = sign;
    while (from > done) {
      const one = from > done + 1 && /[\udc00-\udfff]/.test(text[from - 1]) ? text.slice(from - 2, from) : text[from - 1];
      if (!IN_MAIL.test(one)) break;
      from -= one.length;
    }
    const run = from < sign && at(RUN_HERE, text, sign + 1);
    if (!run || !STARTS.test(run[0])) continue;
    const { end } = nameFrom(text, sign + 1, run[0]);
    if (end < 0) continue;
    out.push([from, end, sign + 1]);
    done = end;
  }
  return out;
}

function barePlaces(text) {
  const out = [];
  for (let from = 0, m; (m = at(RUN, text, from)); ) {
    const first = m[0].search(LETTER);
    if (first < 0) {
      from = m.index + m[0].length;
      continue;
    }
    const { end, next } = nameFrom(text, m.index + first, m[0].slice(first));
    from = next;
    if (end < 0) continue;
    from = end + at(REST, text, end)[0].length;
    out.push([m.index + first, from]);
  }
  return out;
}

// ---- One address ----

// unescaped reads %41 as A. What is no letter becomes the sign for that, once for each byte.
function unescaped(text) {
  return text.replace(/(?:%[0-9a-f]{2})+/gi, (codes) => {
    let out = "";
    for (let i = 0; i < codes.length; ) {
      const first = parseInt(codes.slice(i + 1, i + 3), 16), long = first < 0x80 ? 1 : first < 0xe0 ? 2 : first < 0xf0 ? 3 : 4;
      try {
        out += decodeURIComponent(codes.slice(i, i + 3 * long));
        i += 3 * long;
      } catch {
        out += "\ufffd";
        i += 3;
      }
    }
    return out;
  });
}

const ipv4 = (text) => (/^(?:0|[1-9]\d{0,2})(?:\.(?:0|[1-9]\d{0,2})){3}$/.test(text) && text.split(".").every((n) => n < 256) ? text.split(".").map(Number) : null);

// ipOf gives the numbers of an IP address: 4, or 8 for the new ones. null if it is none.
function ipOf(text) {
  const old = ipv4(text);
  if (old || !text.includes(":")) return old;
  const halves = text.split("::");
  if (halves.length > 2) return null;
  const [start, end] = halves.map((half) => (half === "" ? [] : half.split(":"))), last = end ?? start;
  if (last.length && last.at(-1).includes(".")) {
    const four = ipv4(last.pop());
    if (!four) return null;
    last.push((four[0] * 256 + four[1]).toString(16), (four[2] * 256 + four[3]).toString(16));
  }
  const all = [...start, ...(end ?? [])];
  if (!all.every((n) => /^[0-9a-f]{1,4}$/i.test(n)) || (end ? all.length > 7 : all.length !== 8)) return null;
  const numbers = (list) => list.map((n) => parseInt(n, 16));
  return [...numbers(start), ...Array(8 - all.length).fill(0), ...numbers(end ?? [])];
}

// atHome says that an IP address is in the own network, like the router.
function atHome(ip) {
  if (ip.length === 8 && ip.slice(0, 5).every((n) => n === 0) && ip[5] === 0xffff) ip = [ip[6] >> 8, ip[6] & 255, ip[7] >> 8, ip[7] & 255];
  if (ip.length === 4) return ip[0] === 10 || ip[0] === 127 || (ip[0] === 172 && ip[1] >> 4 === 1) || (ip[0] === 192 && ip[1] === 168) || (ip[0] === 169 && ip[1] === 254);
  return ip[0] >> 9 === 0x7e || (ip[0] & 0xffc0) === 0xfe80 || (ip.slice(0, 7).every((n) => n === 0) && ip[7] === 1);
}

// readable writes an address with its real letters. Browsers show аpple.com with a Russian а as xn--pple-43d.com.
const readable = (host) => host.split(".").map((part) => (part.startsWith("xn--") ? punycode(part.slice(4)) ?? part : part)).join(".");

// punycode reads the letters behind xn--, as RFC 3492 says.
function punycode(code) {
  const base = 36, tMin = 1, tMax = 26, skew = 38, damp = 700;
  let n = 128, i = 0, bias = 72, out = [];
  const dash = code.lastIndexOf("-");
  if (dash >= 0) {
    out = [...code.slice(0, dash)];
    code = code.slice(dash + 1);
  }
  if (size(code) > 63) return null;
  while (code) {
    const before = i;
    for (let k = base, weight = 1; ; k += base) {
      if (!/^[a-z0-9]/.test(code)) return null;
      const digit = code[0] >= "a" ? code.charCodeAt(0) - 97 : Number(code[0]) + 26;
      code = code.slice(1);
      i += digit * weight;
      const t = Math.min(Math.max(k - bias, tMin), tMax);
      if (digit < t) break;
      weight *= base - t;
      if (weight > 2 ** 30 || i > 2 ** 30) return null;
    }
    const length = out.length + 1;
    let delta = Math.floor(before === 0 ? i / damp : (i - before) / 2), k = 0;
    delta += Math.floor(delta / length);
    for (; delta > ((base - tMin) * tMax) / 2; k += base) delta = Math.floor(delta / (base - tMin));
    bias = k + Math.floor(((base - tMin + 1) * delta) / (delta + skew));
    n += Math.floor(i / length);
    i %= length;
    if (n > 0x10ffff || (n >= 0xd800 && n < 0xe000)) return null;
    out.splice(i++, 0, String.fromCodePoint(n));
  }
  return out.join("");
}

// mixed says that a word in an address has letters of more than one alphabet.
const mixed = (host) => host.split(/[.-]/).some((word) => /\p{Script=Latin}/u.test(word) && /[\p{Script=Cyrillic}\p{Script=Greek}\p{Script=Armenian}]/u.test(word));

// bigI says that a host has a big i between small letters, where it looks like a small L: paypaI.com.
const bigI = (written) => (written.includes("I") && [...written].some((c) => raised(c) !== c) ? lower(written.replaceAll("I", "l")) : null);

const DOCUMENT = exact("(invoice|receipt|document|photo|image|picture|scan|statement|resume|_cv|order|\\.(pdf|docx?|xlsx?|jpe?g|png))", "");
const PROGRAM = exact("\\.(exe|msi|scr|bat|cmd|ps1|vbs|js|jse|hta|lnk|iso|img|apk|dmg|pkg|jar|reg|msix|appx)$", "");

// oneOff says that two words differ in one letter: another one, one too much, one missing, or two that changed places.
function oneOff(a, b) {
  if (a === b || Math.abs(a.length - b.length) > 1) return false;
  let i = 0;
  while (i < a.length && i < b.length && a[i] === b[i]) i++;
  if (a.length > b.length) return a.slice(i + 1) === b.slice(i);
  if (a.length < b.length) return a.slice(i) === b.slice(i + 1);
  return a.slice(i + 1) === b.slice(i + 1) || (i + 1 < a.length && a[i] === b[i + 1] && a[i + 1] === b[i] && a.slice(i + 2) === b.slice(i + 2));
}

// ---- The finder ----

// scamFinder makes look from what export_guard.go writes. That takes some milliseconds, so make it at the first use, and keep it.
// look gives { level: "none", "careful" or "scam", foreign, check, signs: [{ title, why, strong, in }], links: [{ before, site, after,
// strange, not, mail }], parts: [{ text, signs }] }. in has the words of the message, and site is who gets what somebody types.
export function scamFinder({ signs: known, lists }) {
  const set = Object.fromEntries(["english", "endings", "words", "cheap", "short", "free", "second", "behind"].map((name) => [name, new Set(lists[name])]));
  const alike = new Map();
  for (let i = 0; i < lists.alike.length; i += 2) if (!alike.has(lists.alike[i])) alike.set(lists.alike[i], lists.alike[i + 1]);
  const ALIKE = new RegExp([...alike.keys()].map(literal).join("|"), "gu");
  const looksLike = (word) => word.replace(ALIKE, (c) => alike.get(c));
  const oneLine = (word) => looksLike(word).replaceAll("i", "l"); // nobody sees the difference in dlscord.com

  const signs = known.map((s) => ({ sign: { title: s.title, why: s.why, strong: Boolean(s.strong) }, check: s.check ?? "", match: s.match.map((m) => pattern(m)), except: (s.except ?? []).map((m) => pattern(m, "")) }));
  const names = lists.names.map((n) => {
    const name = literal(n.name);
    return {
      ...n, own: new Set(n.own ?? []), lines: n.words.map(oneLine), small: lower(n.name),
      claims: exact(`\\b(?:this is|here is|from|by|your|dear|at)(?: the)? (${name})(?:$|[^\\pL\\pN.])` +
        `|\\b(${name}) (?:support|team|security|account|customer|service|help|alert|center|notice|delivery|parcel|package)\\b` +
        `|(?:^|\\n)\\W{0,3}(${name})(?: [\\pL]+)?\\s?[:!-]`, "gd"),
    };
  });

  // isOwn says whether a site belongs to a company: amazon.de, amazon.com and amazon.co.uk. But not amazon.top, because nobody needs to
  // be Amazon for that.
  function isOwn(n, site) {
    if (n.own.has(site)) return true;
    const [first, more] = around(site, "."), rest = bytes(more ?? "");
    return Boolean(n.everywhere) && n.words.includes(first) && (rest === "com" || (rest.length === 2 && !set.cheap.has(rest)) || (rest.length > 4 && rest.length <= 6 && rest.at(-3) === "."));
  }

  function has(n, part, word) {
    if (part === word) return true;
    if (!n.alone) return part.includes(word);
    return part.startsWith(word) && (set.behind.has(part.slice(word.length)) || /^[0-9]*$/.test(part.slice(word.length)));
  }

  const parted = (host) => ({ host, looks: looksLike(host), parts: host.split(/[._-]/).filter(Boolean).map((part) => ({ part, looks: looksLike(part), line: oneLine(part), bytes: bytes(part) })) });

  // written finds the word of a company in an address. It gives "" if it is written right, "letters" if not, and null if it isn't there.
  function written(n, { host, looks, parts }) {
    for (const p of parts) {
      for (const [w, word] of n.words.entries()) {
        if (has(n, p.part, word)) return "";
        if ((p.looks !== p.part && has(n, p.looks, word)) || has(n, p.line, n.lines[w])) return "letters";
        if (((n.near && w === 0) || word.length >= 10) && p.bytes.length >= 6 && oneOff(p.bytes, word)) return "letters";
      }
    }
    return !n.alone && looks !== host && n.words.some((word) => looks.includes(word)) ? "letters" : null; // rn looks like m, over the whole host
  }

  // siteOf is the part of a host that somebody can buy: that is who gets the data.
  function siteOf(host) {
    const parts = host.split("."), n = parts.length;
    const three = n > 2 && ((size(parts[n - 1]) === 2 && set.second.has(parts[n - 2])) || set.free.has(parts.slice(-2).join(".")));
    return parts.slice(three ? -3 : -2).join(".");
  }

  // isAddress says whether something with points is an address, and not the end of a sentence or the name of a file.
  function isAddress(raw) {
    const [place, path] = around(raw, "/"), host = around(lower(place), ":")[0], ending = host.slice(host.lastIndexOf(".") + 1);
    if (host.startsWith("www.") || ending.startsWith("xn--")) return true;
    return set.words.has(ending) ? Boolean(path) : set.endings.has(ending);
  }

  // readLink takes an address apart. It gives null if it is none, or if it is in the own network.
  function readLink(raw) {
    let rest = around(raw, ":")[1];
    if (rest === null) return null;
    rest = rest.replace(/^[/\\]+/, "");
    const end = rest.search(/[/?#\\]/);
    let place = end < 0 ? rest : rest.slice(0, end), who = "", port = "";
    const path = end < 0 ? "" : rest.slice(end), sign = place.lastIndexOf("@");
    if (sign >= 0) { // everything in front of it is only a name
      who = place.slice(0, sign);
      place = place.slice(sign + 1);
    }
    const colon = place.lastIndexOf(":");
    if (colon >= 0 && !place.endsWith("]")) {
      port = place.slice(colon);
      place = place.slice(0, colon);
    }
    if (/%(?![0-9a-f]{2})/i.test(place)) return null;
    place = unescaped(place).replace(/\.$/, "");
    if (!place || /[ %]/.test(place)) return null;
    const host = readable(lower(place)), ip = ipOf(trim(host, "[]"));
    let number = false;
    if (ip) {
      if (atHome(ip)) return null;
      number = true;
    } else if (/^[0-9][.x0-9a-f]*$/.test(host) && (host.startsWith("0x") || !/[a-w]/.test(host.slice(host.lastIndexOf(".") + 1)))) {
      number = true; // in an unusual way, like 3405803800 or 0xcb.0x0.0x71.0x18
    } else if (!host.includes(".")) return null; // a name in the own network
    const site = number ? host : siteOf(host);
    let before = number ? "" : host.slice(0, host.length - site.length);
    if (who) before = `${who}@${before}`;
    return { before: cutStart(before, 60), site, after: cut(port + path, 60), strange: false, not: "", mail: false, host, written: place, path, who, ip: number, shows: "" };
  }

  const inside = (links, from, to) => links.some((l) => from < l.to && to > l.from);

  function findLinks(text) {
    const out = [];
    for (const [from, to] of webPlaces(text)) {
      const raw = trimEnd(text.slice(from, to), LINK_END), l = readLink(raw);
      if (l) out.push(Object.assign(l, { from, to: from + raw.length }));
    }
    for (const [from, to, behind] of mailPlaces(text)) {
      const l = !inside(out, from, to) && readLink("https://" + text.slice(behind, to));
      if (l && !l.ip) out.push(Object.assign(l, { from, to, mail: true, before: text.slice(from, behind) + l.before }));
    }
    for (const [from, to] of barePlaces(text)) {
      const raw = trimEnd(text.slice(from, to), LINK_END), l = !inside(out, from, to) && isAddress(raw) && readLink("https://" + raw);
      if (l && !l.ip) out.push(Object.assign(l, { from, to: from + raw.length }));
    }
    out.sort((a, b) => a.from - b.from);
    out.length = Math.min(out.length, MOST_LINKS);
    // A link that shows another address than the one it goes to.
    for (let i = 1; i < out.length; i++) {
      const a = out[i - 1], b = out[i], between = text.slice(a.to, b.from);
      if (a.mail || b.mail || a.site === b.site) continue;
      if (SHOWN.test(between)) b.shows = a.site;
      else if (TAG.test(between) && lower(trimEnd(text.slice(Math.max(0, a.from - 12), a.from), "\"'")).endsWith("href=")) a.shows = b.site;
    }
    return out;
  }

  // says finds the companies that the message claims to be from, like "this is PayPal" or "your Netflix account". Only a name isn't
  // enough: somebody can write about Amazon and send a link to a newspaper.
  function says(text) {
    const out = [], small = text.replaceAll("\u017f", "s").replaceAll("\u212a", "k").toLowerCase();
    for (const who of names) {
      if (!small.includes(who.small)) continue;
      let n = 0;
      for (const m of text.matchAll(who.claims)) {
        const [from, to] = m.indices.slice(1).find(Boolean);
        out.push({ who, from, to });
        if (++n === MOST_CLAIMS) break;
      }
    }
    return out;
  }

  const visit = (n) => `Open ${n.name} yourself: write its address, or use its app. If something is wrong, you see it there.`;

  // linkMarks says what is strange about the links.
  function linkMarks(text, links) {
    const out = [], claimed = links.length ? says(text) : [];
    for (const l of links) {
      const what = l.mail ? "address" : "link";
      const add = (strong, title, why, check = "") => {
        l.strange = true;
        out.push({ from: l.from, to: l.to, sign: { title, why, strong }, check });
      };
      const it = l.ip ? "Nobody can see who has it." : `The ${what} belongs to ${l.site}.`;
      const owner = names.some((n) => isOwn(n, l.site));
      if (l.shows) add(true, `The link shows ${l.shows}, but goes somewhere else`, `It goes to ${l.site}. Nobody good hides this.`);
      if (l.who) add(true, "The link hides its real address", `Everything in front of the @ is only there to trick you. ${it}`);
      if (!owner) {
        const host = parted(l.host), looks = bigI(l.written), other = looks !== null && parted(looks);
        for (const n of names) {
          const how = written(n, host) ?? (other && written(n, other) !== null ? "letters" : null);
          if (how === null) continue;
          l.not = n.name;
          add(true, `The ${what} looks like ${n.name}, but is somebody else`, how ? `Some letters are wrong, and only look right. ${it}` : it, visit(n));
          break;
        }
      }
      const c = !l.not && !owner && claimed.find((one) => one.from >= l.to || one.to <= l.from);
      if (c) {
        Object.assign(l, { not: c.who.name, strange: true });
        const sign = { title: `It says ${c.who.name}, but the ${what} is somebody else`, why: it, strong: true }, check = visit(c.who);
        out.push({ from: c.from, to: c.to, sign, check }, { from: l.from, to: l.to, sign, check });
      }
      if (!l.not && mixed(l.host)) add(true, `The ${what} mixes two alphabets`, "Some letters only look like normal ones, so it is not the address that you read.");
      if (l.ip) add(true, "The link is only a number", "A real company has a name in its address. Here, nobody can see who it is.");
      const ending = l.site.slice(l.site.lastIndexOf(".") + 1);
      if (!l.mail && !l.ip) {
        if (set.short.has(l.site)) add(false, "The link hides where it goes", "It is a short address, and it can lead to every page. Ask for the real one.");
        else if (!l.not && set.free.has(l.host.split(".").slice(-2).join("."))) add(false, "Everybody can make such a page for free", "It takes some minutes, and nobody checks who it is. A bank or a shop has its own address.");
        else if (!l.not && set.cheap.has(ending)) add(false, `The link ends with .${ending}`, "Such addresses cost nearly nothing, so criminals use many of them.");
      }
      const path = around(l.path, "?")[0];
      if (!l.mail && PROGRAM.test(path)) {
        if (DOCUMENT.test(path.slice(path.lastIndexOf("/") + 1))) add(true, "The link is a program that pretends to be a document", "No invoice and no photo ends like this. It can do everything on your computer if you open it.");
        else add(false, "The link is a program, and not a page", "It can do everything on your computer if you open it. Check the file first.");
      }
    }
    return out;
  }

  // places gives where a sign is in a text. A point in 1.99 ends no sentence, so it is a comma here.
  function places({ match, except }, text) {
    const out = [];
    for (const re of match) {
      let n = 0;
      for (const m of text.matchAll(re)) {
        const from = m.index, to = from + m[0].length;
        let start = from, end = to;
        while (start > 0 && !".!?\n".includes(text[start - 1])) start--;
        while (end < text.length && !".!?\n".includes(text[end])) end++;
        if (!except.length || !except.some((no) => no.test(text.slice(start, end)))) out.push([from, to]);
        if (++n === MOST_FOUND) break;
      }
    }
    return out;
  }

  // foreign says that a text has enough words to know that it isn't in English.
  function foreign(text) {
    const words = lower(text).split(/[^\p{L}\p{M}']+/u).filter(Boolean);
    if (words.length < 5) return words.some((word) => /[^\P{L}\p{Script=Latin}]/u.test(word)); // letters of another alphabet say it with one word
    return words.filter((word) => set.english.has(word)).length * 12 < words.length;
  }

  return function look(message) {
    const text = plain(message), links = findLinks(text), marks = [];
    if (size(text) <= MOST) {
      const read = text.replace(/\.(\d)/g, ",$1");
      for (const s of signs) for (const [from, to] of places(s, read)) if (!inside(links, from, to)) marks.push({ from, to, sign: s.sign, check: s.check }); // the words in an address are no sentence
    }
    marks.push(...linkMarks(text, links));
    marks.sort((a, b) => a.from - b.from || b.to - a.to);

    // Cut the message into parts with and without signs, and give each sign its number. Signs can be on the same words.
    const found = [], parts = [];
    const number = ({ title, why, strong }) => {
      const n = found.findIndex((s) => s.title === title && s.why === why && s.strong === strong);
      return n >= 0 ? n : found.push({ title, why, strong, in: [] }) - 1;
    };
    let done = 0;
    for (let i = 0; i < marks.length; ) {
      const from = marks[i].from, has = [];
      let to = marks[i].to;
      for (; i < marks.length && marks[i].from < to; i++) { // the ones that touch each other are one part
        to = Math.max(to, marks[i].to);
        const n = number(marks[i].sign);
        if (!has.includes(n)) has.push(n);
      }
      if (from > done) parts.push({ text: text.slice(done, from), signs: [] });
      parts.push({ text: text.slice(from, to), signs: has });
      for (const n of has) if (!found[n].in.includes(parts.at(-1).text)) found[n].in.push(parts.at(-1).text);
      done = to;
    }
    if (done < text.length) parts.push({ text: text.slice(done), signs: [] });

    // The advice is from the strongest sign that has one.
    const advice = (strong) => found.filter((s) => s.strong === strong).map((s) => marks.find((m) => m.check && m.sign.title === s.title && m.sign.why === s.why && m.sign.strong === strong)?.check).find(Boolean);
    const level = found.length > 1 || found.some((s) => s.strong) ? "scam" : found.length ? "careful" : "none";
    const order = (l) => (l.not ? 0 : l.strange ? 1 : l.mail ? 3 : 2), shown = new Map();
    for (const { before, site, after, strange, not, mail } of links) {
      const one = { before, site, after, strange, not, mail };
      shown.set(JSON.stringify(one), one);
    }
    return { level, foreign: foreign(text), check: advice(true) ?? advice(false) ?? "", signs: found, links: [...shown.values()].sort((a, b) => order(a) - order(b)), parts };
  };
}
