// "Is this a scam?": somebody pastes a message or a link, and sees what is strange about it. Go looks at it, see
// internal/scams. Nothing of it is kept, and no address becomes a link here: nobody can click on it by mistake.
"use strict";

let scam = null; // the answer. null is the field for the message

pages.scam = () => part("scam", scam, () => {
  const v = scam, found = v && v.level !== "none", n = v ? v.signs.length : 0;
  $("scam-title").textContent = !v ? "Is this a scam?" : { scam: "This looks like a scam", careful: "Be careful with this", none: "I found no sign of a scam" }[v.level];
  $("scam-says").textContent = !v ? "Paste a message, an email or a link. I show you what is strange about it."
    : v.level === "scam" ? "I found " + (n === 1 ? "1 clear sign" : n + " signs") + ". Don't " + (v.links.length ? "click on the link, and don't answer." : "answer, and don't pay.")
    : v.level === "careful" ? "I found 1 sign. Real messages can have it too, so check it first."
    : "That doesn't prove that it is real. I only know the common tricks, and many scams get through.";
  $("scam-ask").hidden = !!v;
  $("scam-answer").hidden = !v;
  if (v) {
    fill($("scam-message"), v.text.flatMap((p) => (p.signs.length ? [make("mark", "", p.text), ...p.signs.map((s) => make("sup", "", s))] : [p.text])));
    fill($("scam-links"), v.links.map(scamLink));
    $("scam-foreign").hidden = !v.foreign;
    $("scam-strange").textContent = found ? "What is strange" : "Check it like this";
    fill($("scam-why"), found ? v.signs.map((s, i) => make("li", "", make("i", "", i + 1), make("div", "", make("b", "", s.title), make("span", "q", s.why)))) : howToCheck.map(([who, how]) => make("li", "", make("div", "", make("b", "", who), make("span", "q", how)))));
    $("scam-sure").hidden = !found;
    fill($("scam-sure"), [make("b", "", "Are you not sure? "), v.check || "Don't use the link or the number in the message. Look for the real website or the real number yourself."]);
  }
  $("scam-note").textContent = v ? "It stays on this computer. Nothing was sent." : "It stays on this computer. Nothing is sent, and no link is opened.";
  fill($("scam-foot"), !v ? [button("Back", "", leaveScam)]
    : [...(found ? [button("I already clicked or answered", "main", scamHappened), button("Check another one", "", openScam)] : [button("Check another one", "main", openScam)]), button("Back", "", leaveScam)]);
});

// What somebody can do if Oopsdex found nothing.
const howToCheck = [
  ["A friend or your family?", "Call the old number that you know."],
  ["A bank, the post or a shop?", "Open its app, or write its address yourself."],
  ["Money, a code or a password?", "Then stop, also if everything looks real."],
];

// scamLink writes where a link goes. The part that counts is red if it is strange.
function scamLink(l) {
  const it = l.mail ? "This address" : "This link";
  return make("div", l.strange ? "addr strange" : "addr",
    make("p", "", l.not ? it + (l.mail ? " isn't " + l.not + ". It belongs to:" : " doesn't go to " + l.not + ". It goes to:") : it + (l.mail ? " belongs to:" : " goes to:")),
    make("code", "", l.before, make("b", "", l.site), l.after),
    l.before ? make("p", "", "Only the ", make("strong", "", l.strange ? "red part" : "dark part"), " counts. Anybody can write anything in front of it.") : null);
}

function forgetScam() {
  scam = null;
  $("scam-text").value = "";
}

function openScam() {
  forgetScam();
  go("scam");
  $("scam-text").focus();
}

async function lookAtScam() {
  const v = await sendText("scam/look", $("scam-text").value);
  if (!v) return;
  scam = v;
  go("scam"); // a screen reader reads the answer
}

async function pasteScam() {
  const v = await sendText("scam/paste", "");
  if (!v) return;
  $("scam-text").value = v.text;
  await lookAtScam();
}

function leaveScam() {
  forgetScam();
  go("home");
}

// scamHappened goes on with the steps for somebody who was hacked.
function scamHappened() {
  forgetScam();
  asking = true;
  go("hacked");
}

// withAddresses writes the real address behind each link that hides it. An email shows "paypal.com" and goes somewhere
// else, and a normal paste loses that. The document of DOMParser loads nothing and runs nothing.
function withAddresses(html) {
  const page = new DOMParser().parseFromString(html, "text/html");
  let hides = false;
  for (const a of page.querySelectorAll("a[href]")) {
    const to = a.getAttribute("href"), shows = a.textContent.trim();
    if (!/^https?:/i.test(to) || !shows || to.replace(/\/$/, "") === shows.replace(/\/$/, "")) continue;
    a.append(" <" + to + ">");
    hides = true;
  }
  if (!hides) return "";
  for (const e of page.querySelectorAll("style, script, title")) e.remove();
  for (const e of page.querySelectorAll("br, p, div, tr, li, h1, h2, h3")) e.append("\n"), e.tagName === "BR" && e.replaceWith("\n");
  return page.body.textContent.replace(/[ \t]+/g, " ").replace(/\s*\n\s*/g, "\n").trim();
}

$("scam-look").onclick = lookAtScam;
$("scam-paste").onclick = pasteScam;
$("scam-text").onkeydown = (e) => sendsText(e, lookAtScam);
$("scam-text").onpaste = (e) => {
  const html = e.clipboardData.getData("text/html"), text = html && withAddresses(html);
  if (!text) return;
  e.preventDefault();
  const field = $("scam-text");
  field.setRangeText(text, field.selectionStart, field.selectionEnd, "end");
};
