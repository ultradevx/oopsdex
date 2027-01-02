// Finds errors and possible security problems in text that somebody pasted. It
// follows the same rules as internal/explain and internal/check. The tests compare
// both, so a pattern that works only in Go can't slip through.

// regexp turns a pattern of the handbook into one for JavaScript, which writes (?i) as a flag.
const regexp = (text) => text.startsWith("(?i)") ? new RegExp(text.slice(4), "i") : new RegExp(text);

// prepare makes the handbook ready for searching.
export function prepare(handbook) {
  const ready = (entry) => ({
    ...entry,
    match: entry.match.map(regexp),
    except: (entry.except ?? []).map(regexp),
  });
  const inErrors = similarTo(handbook.errors), inChecks = similarTo(handbook.checks);
  return {
    errors: handbook.errors.map(ready),
    checks: handbook.checks.map(ready),
    oopsie: handbook.oopsie,
    scam: handbook.scam, // for scamFinder in scam.js
    malware: handbook.malware, // for malwareFinder in malware.js
    similar: (text) => best(inErrors(text)),
    // For a few words like "api key", which can be about an error or about security.
    similarInAll: (text) => best([...inErrors(text), ...inChecks(text)]),
  };
}

// Some patterns become slow on extremely long lines. The start is enough here.
const MAX_LINE = 1000;

const split = (text) => text.split(/\r\n|\r|\n/);

const clean = (line) =>
  line
    .replace(/\x1b\[[^@-~]*[@-~]?/g, "") // terminal colors
    .replace(/[\x00-\x08\x0b-\x1f\x7f-\x9f]/g, "")
    .slice(0, MAX_LINE);

const lines = (text) => split(text).map(clean);

// textsIn returns every line of the texts in a line that is a JSON object, as Docker, pino and
// winston write their logs. The same as jsonTexts in internal/explain/json.go.
function textsIn(line, depth = 3) {
  line = line.trim();
  if (depth === 0 || !line.startsWith("{") || !line.endsWith("}")) return [];
  let object;
  try {
    object = JSON.parse(line);
  } catch {
    return [];
  }
  const found = [];
  const next = [object]; // a list, because JSON can have thousands of levels
  while (next.length) {
    const value = next.pop();
    if (typeof value === "string") {
      if (!value.includes(" ")) continue;
      for (const part of value.split("\n")) {
        found.push(clean(part));
        for (const text of textsIn(part, depth - 1)) found.push(text);
      }
    } else if (value !== null && typeof value === "object") {
      const inside = Array.isArray(value) ? value : Object.entries(value).flat();
      for (let i = inside.length - 1; i >= 0; i--) next.push(inside[i]);
    }
  }
  return found;
}

// find returns where an entry starts in a line, or -1.
function find(entry, line) {
  for (const pattern of entry.match) {
    const at = line.search(pattern);
    if (at >= 0) return at;
  }
  return -1;
}

// The same as looksLikeError in internal/explain/explain.go.
const ERROR_WORDS = ["error", "Error", "ERR", "xception", "fatal", "Fatal", "FATAL", "panic:", "SQLSTATE"];
const MISSING_CLASS = /Class \S+ not found/;
// Text that has the word "error", but says nothing about one: "0 errors", or the name of a log.
const HEALTHY = /\b(?:(?:0|zero)\s+errors|no\s+errors?|[a-z0-9_-]*errors?[._]log)\b/gi;
const hasErrorWord = (line) => ERROR_WORDS.some((word) => line.includes(word));
const looksLikeError = (line) => hasErrorWord(line.replace(HEALTHY, " ")) || MISSING_CLASS.test(line);

// explain returns the known errors in the order they appear. If there are none,
// unknown has up to three lines that look like an error.
export function explain(text, errors) {
  const found = new Map();
  const unknown = new Set();
  for (const raw of split(text)) {
    const line = clean(raw);
    for (const part of [line, ...textsIn(raw)]) {
      for (const entry of errors) {
        if (found.has(entry)) continue;
        const at = find(entry, part);
        if (at >= 0) found.set(entry, part.slice(at));
      }
    }
    if (looksLikeError(line)) unknown.add(line.trim());
  }
  return {
    findings: [...found].map(([entry, line]) => ({ entry, line })),
    unknown: found.size > 0 ? [] : [...unknown].slice(0, 3),
  };
}

// Finds errors that look similar, for text that no pattern matches. It works like a search
// engine: a word that few entries have, like "circular", says more than one that many have.
// internal/explain/similar.go does the same in Go. If you change one, change both.

// Words that say nothing about an error, because they are everywhere.
const COMMON = new Set(("a an the of to in on is are was be by for with and or not it this that from at as has have " +
  "can cannot cant could no my your you after they its does doesn don t s if when " +
  "error errors exception fatal failed warning problem something nothing app code page test pass").split(" "));

// wordsOf returns the words of a text: "java.lang.NullPointerException" is one word, and
// also gives java, lang, null and pointer.
function wordsOf(text) {
  const parts = text.replace(/([a-z])([A-Z])/g, "$1 $2").toLowerCase().match(/[a-z0-9]+/g) ?? [];
  const whole = text.toLowerCase().match(/[a-z0-9_.]*[a-z0-9]/g) ?? [];
  // A number like 12 is in many texts by chance. One like 404 says more.
  const words = [...parts, ...whole].filter((word) => word.length > 1 && !COMMON.has(word) && !/^\d\d$/.test(word));
  // "passed" and "tests" become "pass" and "test", which are common too.
  return new Set(words.map((word) => word.length > 4 ? word.replace(/(ing|ed|es|s)$/, "") : word)
    .filter((word) => !COMMON.has(word)));
}

// sameWithTypo says whether only one letter is wrong, missing, extra or swapped.
function sameWithTypo(a, b) {
  if (Math.min(a.length, b.length) < 5 || Math.abs(a.length - b.length) > 1) return false;
  let i = 0;
  while (i < a.length && a[i] === b[i]) i++;
  const x = a.slice(i), y = b.slice(i);
  return x.slice(1) === y || x === y.slice(1) || x.slice(1) === y.slice(1) ||
    (x[0] === y[1] && x[1] === y[0] && x.slice(2) === y.slice(2));
}

const MAX_SIMILAR = 3;
const MAX_WORDS = 60; // of one line
const ENOUGH = 0.45; // how much of the text must be in the entry, from 0 to 1

function similarTo(errors) {
  // Where a word is in an entry says how much it counts.
  const entries = errors.map((entry) => {
    const words = new Map();
    const add = (text, weight) => {
      for (const word of wordsOf(text)) words.set(word, Math.max(weight, words.get(word) ?? 0));
    };
    add(entry.match.join(" ").replace(/\\./g, " "), 1);
    add(entry.found.join(" "), 0.9);
    add(`${entry.title} ${entry.id.replace(/[/-]/g, " ")}`, 0.8);
    add(`${entry.why} ${entry.fix}`, 0.35);
    return { entry, words };
  });
  const count = new Map(); // how many entries have a word
  for (const { words } of entries) {
    for (const word of words.keys()) count.set(word, (count.get(word) ?? 0) + 1);
  }
  const known = [...count.keys()];
  const rare = (word) => Math.log(1 + entries.length / (count.get(word) ?? 0.6));

  // similar returns the entries that fit, each with its score.
  return function similar(text) {
    const all = lines(text).filter((line) => line.trim() !== "");
    const pieces = [...new Set(all.filter(looksLikeError).map((line) => line.trim()))].slice(0, 3);
    if (all.length <= 5) pieces.push(all.map((line) => line.trim()).join(" ")); // people also search with a few words
    const found = new Map();
    for (const piece of pieces) {
      const words = [...wordsOf(piece)].slice(0, MAX_WORDS).map((word) =>
        count.has(word) ? [word, 1] : [known.find((other) => sameWithTypo(word, other)) ?? word, 0.8]);
      const total = words.reduce((sum, [word]) => sum + rare(word), 0);
      for (const { entry, words: has } of entries) {
        const score = words.reduce((sum, [word, sure]) => sum + (has.get(word) ?? 0) * sure * rare(word), 0) / total;
        if (score >= ENOUGH && score > (found.get(entry) ?? 0)) found.set(entry, score);
      }
    }
    return [...found];
  };
}

// best returns up to three entries, the best one first.
function best(scores) {
  const sorted = scores.sort((a, b) => b[1] - a[1]);
  return sorted.filter(([, score]) => score > sorted[0][1] * 0.6).slice(0, MAX_SIMILAR).map(([entry]) => entry);
}

// The same as in internal/project/code.go. Of the languages here, only Python has comments
// that start with "#" and no space after it.
const COMMENTS = [["//"], ["/*", "*/"], ["* "], ["# "], ["<!--", "-->"], ["{{--", "--}}"], ["{/*", "*/}"]];
const IGNORE = "oopsdex:ignore";
const IGNORE_ALONE = /^\s*(?:(?:--|;+|%+|rem) |<%#|(?:#+|--|;+|%+|-#|<%--|@\*|\{[#-]-?|\{\{!(?:--)?|<\?php\s+(?:#|\/\/|\/\*))?\s*oopsdex:ignore)/i;

function isComment(line, language) {
  const text = line.trim();
  if (text.startsWith("#") && language === "python") return true;
  const comment = COMMENTS.find(([start]) => text.startsWith(start));
  if (!comment) return false;
  const [start, end] = comment;
  const at = end ? text.indexOf(end, start.length) : -1;
  if (at < 0) return true;
  const rest = text.slice(at + end.length).trim();
  return rest === "" || isComment(rest, language);
}

// check returns the possible security problems in code. language is the folder in
// handbook/security, like "php".
export function check(code, language, checks) {
  const use = checks.filter((entry) => entry.id.startsWith(`security/${language}/`));
  const found = new Map();
  let ignoreNext = false;
  for (const line of lines(code)) {
    const ignore = ignoreNext;
    const comment = isComment(line, language);
    const ignoreThis = line.includes(IGNORE);
    ignoreNext = ignoreThis && (comment || IGNORE_ALONE.test(line));
    if (ignore || ignoreThis || comment) continue;
    for (const entry of use) {
      if (found.has(entry) || find(entry, line) < 0 || entry.except.some((e) => e.test(line))) continue;
      found.set(entry, line.trim());
    }
  }
  return [...found].map(([entry, line]) => ({ entry, line }));
}
