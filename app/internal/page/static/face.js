// Oopsie's face: the drawing of our logo, but it lives. It waves, looks at what somebody types, thinks, gets surprised, stressed,
// sad or happy, and sometimes freaks out. The app and our website use this file, and face.css has the movements.
//
// The face only shows what is going on. It is hidden from screen readers, because the words of the chat say everything. Somebody who was
// hacked needs a calm helper, so there are no jokes then: see grave.
"use strict";

globalThis.oopsieFace = (() => {
  const moods = ["calm", "hi", "look", "think", "wow", "stress", "sad", "cute", "happy", "freak", "sleep"];

  // What somebody writes → how Oopsie feels about it. The first one that fits counts.
  const feels = [
    ["stress", /\b(hack\w*|virus\w*|malware|ransom\w*|trojan|stole\w*|encrypted|scam\w*|blackmail\w*|phishing)\b|هاک|هەک|اختراق|فيروس/i],
    ["sad", /\b(sad|cry|crying|scared|afraid|worried|panic|lost (everything|all)|stupid|idiot|dumb|hate (you|this)|bad bot|useless)\b|[😢😭😞😔😡]/iu],
    ["cute", /\b(thanks?|thx|ty|love|cute|cutie|sweet|best|awesome|amazing|great|good (bot|job|boy)|well done|spas|te[sş]ekk[uü]r\w*|obrigad[oa])\b|شكرا|سوپاس|[❤💛😍🥰😘]/iu],
    ["happy", /\b(lol|lmao|ha(ha)+h?|hehe+|joke|funny|nice|cool|it works?)\b|[😂🤣😄😁🎉]/iu],
    ["freak", /!{3,}|\b(boo+|a{4,}h*|omg|wtf)\b|^[^a-z]*[A-Z]{4,}[^a-z]*$/],
    ["hi", /^\W*(hi+|he+y+|hello|good (morning|evening)|salam|sl[aê]w|merhaba|ol[aá])\b|^\s*(سلام|سڵاو|مرحبا)/i],
  ];
  const moodOf = (text) => (feels.find(([, words]) => words.test(text)) || [""])[0];

  const SVG = "http://www.w3.org/2000/svg";
  function draw(tag, values, ...children) {
    const e = document.createElementNS(SVG, tag);
    for (const [name, value] of Object.entries(values)) e.setAttribute(name, value);
    e.append(...children);
    return e;
  }
  const line = (look, d) => draw("path", { class: look, d, fill: "none", stroke: "#fff", "stroke-width": 21, "stroke-linecap": "round", "stroke-linejoin": "round" });
  const round = (cx, cy, r, fill, look = "") => draw("circle", { cx, cy, r, fill, class: look });
  const inside = "M158.72 98H353.28C428.54 98 472 141.46 472 216.72V327.28C472 402.54 428.54 446 353.28 446H158.72C83.46 446 40 402.54 40 327.28V216.72C40 141.46 83.46 98 158.72 98z";
  const heart = "M0 12C-26 -14 -12 -36 0 -20C12 -36 26 -14 0 12z", drop = "M0 -26C14 -6 18 2 18 10A18 18 0 0 1 -18 10C-18 2 -14 -6 0 -26z";

  const SCENE = 3600; // milliseconds. A feeling stays for one whole scene of face.css, from 3 to 5 seconds

  let count = 0;

  // bubbles makes some short messages out of the parts of an answer, like somebody who writes in a messenger. Steps stay with the sentence
  // before them. A long answer doesn't get more than four.
  function bubbles(parts, isList) {
    const out = [];
    for (const part of parts) {
      if (out.length && (isList(part) || out.length === 4)) out.at(-1).push(part);
      else out.push([part]);
    }
    return out.length ? out : [[]];
  }

  // How long somebody needs for it, in milliseconds. In an emergency, Oopsie doesn't let people wait.
  const thinks = (urgent) => (urgent ? 400 : 1000 + Math.random() * 700);
  const writes = (letters) => Math.min(1300, 500 + letters * 9);

  return { moods, moodOf, bubbles, thinks, writes, make: () => {
    const id = "oopsie-in-" + ++count;
    const pupils = [draw("g", { class: "pupil" }, round(190, 272, 52, "#16171d"), round(209, 252, 17, "#fff")), draw("g", { class: "pupil" }, round(375, 292, 39, "#16171d"), round(389, 277, 13, "#fff"))];
    const face = draw("svg", { viewBox: "-50 -50 612 612", "aria-hidden": "true", class: "face", "data-mood": "calm" },
      draw("defs", {}, draw("clipPath", { id }, draw("path", { d: inside }))),
      draw("g", { class: "hand" }, ...[["#b3261a", 8], ["#ff4a36", 0]].map(([color, y]) => draw("g", { transform: "translate(0 " + y + ")", fill: color, stroke: color, "stroke-width": 30, "stroke-linecap": "round" },
        draw("path", { d: "M522 318L508 262M548 312V244M574 318L590 262M516 346L486 326" }), draw("circle", { cx: 548, cy: 340, r: 27 })))),
      draw("g", { class: "head" },
        draw("path", { fill: "#b3261a", d: "M162.56 90H349.44C447.42 90 504 146.58 504 244.56V347.44C504 445.42 447.42 502 349.44 502H162.56C64.58 502 8 445.42 8 347.44V244.56C8 146.58 64.58 90 162.56 90z" }),
        draw("path", { fill: "#ff4a36", d: "M162.56 66H349.44C447.42 66 504 122.58 504 220.56V323.44C504 421.42 447.42 478 349.44 478H162.56C64.58 478 8 421.42 8 323.44V220.56C8 122.58 64.58 66 162.56 66z" }),
        draw("path", { fill: "#16171d", d: inside }),
        draw("g", { "clip-path": "url(#" + id + ")" },
          draw("g", { class: "eyes" }, round(164, 268, 95, "#fff"), round(358, 288, 71, "#fff"), ...pupils),
          draw("path", { class: "lid one", fill: "#16171d", d: "M54 60H274V233L54 211z" }), draw("path", { class: "lid two", fill: "#16171d", d: "M276 60H440V237L276 262z" }),
          draw("g", { class: "blush", fill: "#ff4a36" }, draw("ellipse", { cx: 112, cy: 372, rx: 38, ry: 20 }), draw("ellipse", { cx: 412, cy: 372, rx: 32, ry: 18 }))),
        draw("g", { class: "closed" }, line("", "M92 262Q164 318 236 262"), line("", "M304 284Q358 328 412 284")),
        draw("g", { class: "smiling" }, line("", "M88 292Q164 196 240 292"), line("", "M300 302Q358 226 416 302")),
        line("mouth smirk", "M234 402Q288 418 322 378"), line("mouth smile", "M206 378Q272 440 336 378"), line("mouth down", "M218 412Q272 366 326 412"), line("mouth wave", "M204 396Q226 374 248 396T292 396T336 396"),
        draw("ellipse", { class: "mouth round", cx: 272, cy: 396, rx: 26, ry: 32, fill: "#fff" }), draw("path", { class: "mouth wide", d: "M206 368H338Q334 436 272 436T206 368z", fill: "#fff" }),
        draw("g", { class: "bolt", transform: "translate(336 14) rotate(8) scale(.94)" }, draw("path", { d: "M58 0L4 92H44L26 168L104 66H62L88 0z", fill: "#16171d", stroke: "#16171d", "stroke-width": 38, "stroke-linejoin": "round" }), draw("path", { class: "light", d: "M58 0L4 92H44L26 168L104 66H62L88 0z", fill: "#ffcb2e", stroke: "#ffcb2e", "stroke-width": 10, "stroke-linejoin": "round" }))),
      draw("g", { transform: "translate(112 372)" }, draw("path", { class: "tear", d: drop, fill: "#6cc4ff" })),
      draw("g", { transform: "translate(470 120)" }, draw("path", { class: "sweat", d: drop, fill: "#6cc4ff" })),
      draw("g", { class: "hearts", fill: "#ff5f8a" }, ...[[30, 60], [500, 90], [256, 0]].map(([x, y]) => draw("g", { transform: "translate(" + x + " " + y + ") scale(1.7)" }, draw("path", { d: heart })))),
      draw("g", { class: "dots", fill: "#8b8fa0" }, round(420, 10, 15, "#8b8fa0"), round(470, -6, 19, "#8b8fa0"), round(530, -14, 24, "#8b8fa0")),
      draw("g", { class: "zzz", fill: "none", stroke: "#8b8fa0", "stroke-width": 14, "stroke-linecap": "round", "stroke-linejoin": "round" }, draw("path", { d: "M440 20h40l-40 44h40" }), draw("path", { d: "M506 -30h30l-30 34h30" })));

    const now = () => performance.now();
    let rest = "calm", until = 0, grave = false, seen = now(), typed = 0, letters = 0, felt = "", blinks = now() + 2000, fidgets = now() + 14_000;

    const show = (name) => { if (face.getAttribute("data-mood") !== name) face.setAttribute("data-mood", name); };
    const look = (x, y) => { for (const pupil of pupils) pupil.style.transform = "translate(" + Math.round(x) + "px, " + Math.round(y) + "px)"; };

    // mood shows a feeling for some time. After that, the face is like before.
    function mood(name, time = SCENE) {
      if (grave && ["freak", "cute", "happy", "hi"].includes(name)) name = "look";
      seen = now();
      until = time === Infinity ? Infinity : seen + time;
      if (name !== "look") look(0, 0);
      show(name);
    }

    // typing looks at the words while somebody writes them. share is where the cursor is in the field, from 0 to 1.
    function typing(text, share) {
      const t = now(), grows = text.length - letters;
      typed = grows > 0 && t - seen < 1200 ? typed * 0.7 + grows : 1; // about how many letters come at once
      letters = text.length;
      const feeling = moodOf(text);
      const feels = feeling && feeling !== felt; // it is new, so a word like "love" counts once
      felt = feeling;
      if (!text) mood("calm", 0);
      else if (grows > 60 || grows < -20) mood("wow"); // somebody pasted or deleted a lot
      else if (feels) mood(feeling);
      else if (typed > 9) mood("freak"); // nobody types that fast
      else if (t > until || face.getAttribute("data-mood") === "look" || face.getAttribute("data-mood") === "hi") mood("look"); // a scene goes on to its end
      if (face.getAttribute("data-mood") === "look") look(8 + share * 22, 26);
    }

    // tick is called four times in a second. So there is no other clock, and nothing moves while nobody sees the face.
    function tick() {
      const t = now();
      face.classList.toggle("blink", t > blinks);
      if (t > blinks) blinks = t + 2200 + Math.random() * 4000;
      if (t < until) return;
      if (until) {
        until = 0;
        look(0, 0);
        show(rest);
      }
      if (!grave && t - seen > 100_000) return show("sleep");
      if (t < fidgets) return;
      fidgets = t + 9000 + Math.random() * 12_000;
      const chance = Math.random(), before = seen;
      if (!grave && chance < 0.14) mood("freak");
      else if (!grave && chance < 0.3) mood("cute");
      else mood("look"), look(chance < 0.65 ? -44 : 20, chance < 0.5 ? -14 : 8);
      seen = before; // nobody was here
    }

    return {
      element: face, mood, typing, tick, moodOf,
      // serious is for somebody who needs help: the face stays calm, and makes no jokes.
      serious: (on) => { grave = on; },
      letters: () => letters,
    };
  } };
})();
