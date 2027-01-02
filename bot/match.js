// Finds the answer to a question in handbook/oopsie/, for our website and our server. internal/oopsie/match.go does the same in
// Go for the desktop app. If you change one, change both: internal/oopsie/testdata/questions.json is for the tests of both.

export const MOST = 2000; // bytes of a question. A longer text is a log or a message
const SURE = 0.62; // from here, it is the answer
const MAYBE = 0.34; // and from here, it is worth a question
const SHORT = 10; // words of a clear question
const MOST_MAYBE = 3;
const MOST_WORDS = 80;
const CLOSE = 0.06; // how much the small words count, like in "I have been hacked" and "am I hacked"
const UNKNOWN = 0.45; // how much a word counts that is in no topic, compared with a rare one

// Words that turn a sentence around. "can't" isn't one: "I can't open my files" is a problem.
const DENIALS = new Set(["not", "never", "didnt", "wasnt", "isnt", "arent", "havent", "hasnt"]);
const CUTS = /[.!?;,\n]+|\s(?:and|but|then|because|so)\s/i; // between the sentences and their parts

const fields = (text) => text.toLowerCase().replace(/['’]/g, "").match(/[\p{L}\p{M}\p{N}]+/gu) ?? [];

// worth says whether a text can be a question at all. "???" and "aaaaaaaaaaaaaa" never go to the AI.
export function worth(text) {
  const letters = text.toLowerCase().match(/\p{L}/gu) ?? [], different = new Set(letters).size;
  return different >= 2 && (letters.length <= 12 || different >= 5);
}

const size = (text) => new TextEncoder().encode(text).length;

// matcher gives a function that finds topics: { topic } for the answer, or { maybe } with what somebody can mean.
export function matcher({ topics, words: { common, same } }) {
  const quiet = new Set(common), means = new Map(same.flatMap((group) => group.map((word) => [stem(word), stem(group[0])])));

  // plain is the word that stands for all that mean the same.
  const plain = (word) => means.get(stem(word)) ?? stem(word);

  // wordsOf gives the words of a text that say something, and every word. Each one is there once.
  const wordsOf = (text) => {
    const say = [], every = [];
    for (const word of fields(text)) {
      const one = plain(word);
      if (every.includes(one)) continue;
      every.push(one);
      if (!quiet.has(word)) say.push(one);
      if (every.length === MOST_WORDS) break;
    }
    return { say, every };
  };

  // denied gives the words that come right after a "not".
  const denied = (text) => {
    const out = new Set();
    let left = 0;
    for (const word of fields(text)) {
      if (DENIALS.has(word)) left = 3;
      else if (left-- > 0) out.add(plain(word));
    }
    return out;
  };

  const asks = [], inTopics = new Map();
  topics.forEach((topic, at) => {
    const has = new Set();
    for (const text of [topic.title, ...topic.asks]) {
      const words = wordsOf(text);
      asks.push({ at, ...words, not: fields(text).some((word) => DENIALS.has(word)) });
      for (const word of words.say) has.add(word);
    }
    for (const word of has) inTopics.set(word, (inTopics.get(word) ?? 0) + 1);
  });
  const weight = new Map([...inTopics].map(([word, n]) => [word, Math.log(1 + topics.length / n)]));
  const most = Math.log(1 + topics.length);

  // score says how well a question fits one way to ask, from 0 to 1.
  const score = (question, ask) => {
    let both = 0, all = 0;
    const want = ask.reduce((sum, word) => sum + weight.get(word), 0);
    for (const word of question) {
      const known = weight.get(word);
      const found = ask.includes(word) ? word : known ? undefined : ask.find((one) => typo(one, word));
      if (found !== undefined) both += weight.get(found);
      all += found !== undefined ? weight.get(found) : known ?? most * UNKNOWN;
    }
    return want && all ? both / (0.4 * all + 0.6 * want) : 0;
  };

  // scoresOf says how well a text fits each topic, and how many words it has.
  const scoresOf = (text) => {
    const { say, every } = wordsOf(text), not = denied(text), scores = topics.map(() => 0);
    for (const ask of asks) {
      const close = share(every, ask.every);
      // The same words are always right, also if all of them are small, like in "What can you do?".
      let points = Math.max(score(say, ask.say) + CLOSE * close, every.length > 0 && close === 1 ? 1 + CLOSE : 0);
      if (points >= SURE && !ask.not && ask.say.some((word) => not.has(word))) points = (SURE + MAYBE) / 2; // "I was not hacked"
      scores[ask.at] = Math.max(scores[ask.at], points);
    }
    return { scores, count: every.length };
  };

  const byId = (a, b) => (topics[a].id < topics[b].id ? -1 : 1);

  return {
    // find reads a message: the whole text, and then each part alone. What is urgent comes first, and small talk only counts alone.
    // It gives { topic, clear, also, maybe }, see Found in Go.
    find(text) {
      const found = { topic: null, clear: false, also: [], maybe: [] };
      if (size(text) > MOST) return found;
      const { scores: whole, count } = scoresOf(text), best = [...whole], parts = text.split(CUTS).filter((part) => part.trim());
      if (parts.length > 1) for (const part of parts) scoresOf(part).scores.forEach((points, at) => { best[at] = Math.max(best[at], points); });
      const something = topics.some((topic, at) => best[at] >= MAYBE && !topic.small);
      const urgent = (at) => (best[at] < SURE || !topics[at].urgent ? 0 : topics[at].first ? 2 : 1), fits = (at) => whole[at] >= SURE && count <= SHORT; // the whole text is this question
      const order = [...topics.keys()].filter((at) => best[at] >= MAYBE && !(topics[at].small && something && !fits(at))).sort((a, b) => {
        if (urgent(a) !== urgent(b) && !fits(a) && !fits(b)) return urgent(b) - urgent(a); // in a story
        if (fits(a) !== fits(b)) return fits(a) ? -1 : 1;
        return best[b] - best[a] || byId(a, b);
      });
      order.slice(0, MOST_MAYBE).forEach((at, n) => {
        if (n === 0 && best[at] >= SURE) Object.assign(found, { topic: topics[at], clear: fits(at) });
        else if (!found.topic) topics[at].small || found.maybe.push(topics[at]); // nobody means "Hello" when they ask something else
        else if (best[at] >= SURE && !found.clear) found.also.push(topics[at]);
      });
      return found;
    },
    // near gives the topics that can help the AI, also if they fit badly.
    near(text, most) {
      const best = topics.map(() => 0);
      for (const part of [text, ...text.split(CUTS)]) scoresOf(part).scores.forEach((points, at) => { best[at] = Math.max(best[at], points); });
      return [...topics.keys()].filter((at) => best[at] > 0.15 && !topics[at].small).sort((a, b) => best[b] - best[a] || byId(a, b)).slice(0, most).map((at) => topics[at]);
    },
  };
}

// share says how many words two texts share, from 0 to 1.
function share(a, b) {
  const both = a.filter((word) => b.includes(word)).length;
  return both && (2 * both) / (a.length + b.length);
}

// stem makes "scanning", "scanned" and "scans" the same word. It is only for English, and doesn't have to be a real word.
function stem(word) {
  if (/[^a-z]/.test(word)) return word;
  const end = ["ing", "ed", "s"].find((one) => word.endsWith(one) && word.length - one.length >= 3);
  if (end) word = word.slice(0, -end.length);
  if (word.length > 3) word = word.replace(/e$/, "");
  return word.length > 3 && word.at(-1) === word.at(-2) ? word.slice(0, -1) : word;
}

// typo says whether only one letter is wrong, missing, extra or swapped.
function typo(x, y) {
  let a = [...x], b = [...y], i = 0;
  if (Math.min(a.length, b.length) < 5 || Math.abs(a.length - b.length) > 1) return false;
  while (i < a.length && i < b.length && a[i] === b[i]) i++;
  a = a.slice(i);
  b = b.slice(i);
  const rest = (list, n) => list.slice(n).join("");
  return rest(a, 1) === rest(b, 0) || rest(a, 0) === rest(b, 1) || rest(a, 1) === rest(b, 1) ||
    (a.length > 1 && b.length > 1 && a[0] === b[1] && a[1] === b[0] && rest(a, 2) === rest(b, 2));
}
