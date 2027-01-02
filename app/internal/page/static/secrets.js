// The page Hide secrets: somebody pastes a log, and gets it back without passwords and keys. Go does it, see
// internal/secrets, and has all of the result. So the page only says "copy it".
"use strict";

let hidden = null, hiddenAsked = 0, hiddenTimer = 0;

pages.secrets = async () => {
  const mine = ++hiddenAsked;
  clearTimeout(hiddenTimer);
  let v;
  try {
    v = await (await fetch("/api/secrets")).json();
  } catch {
    return; // the program is ending
  }
  if (mine !== hiddenAsked) return;
  hidden = v;
  drawSecrets();
  if (v.state === "running" && page === "secrets" && !document.hidden) hiddenTimer = setTimeout(pages.secrets, 1000);
};

const keeps = () => ["emails", "ips", "users"].filter((what) => !$("secrets-" + what).checked).map((what) => what + "=keep").join("&");

async function hideSecrets() {
  const mine = ++hiddenAsked;
  const v = await sendText("secrets/hide?" + keeps(), $("secrets-text").value);
  if (!v || mine !== hiddenAsked) return;
  hidden = v;
  drawSecrets();
}

function drawSecrets() {
  drawDone("secrets");
  if (!hidden) return;
  const v = hidden;
  $("secrets-stop").hidden = v.state !== "running";
  part("secrets-result", [v.state, v.title, v.says], () => {
    $("secrets-result").hidden = v.state === "ready";
    fill($("secrets-result"), [v.state === "done" ? mark(v.text ? "info" : "ask") : "", make("div", "", make("b", "", v.title), make("p", "", v.says))]);
  });
  details("secrets", v.text, () => [
    acts(copier("Copy it", () => ask("secrets/copy")), button("Save as a file", "", () => ask("secrets/save")), button("Forget it", "", forgetSecrets)),
    make("code", "box log", v.text), v.more ? make("p", "q", "This is only the start. Copy it and Save as a file have all of it.") : "",
  ]);
}

// forgetSecrets is for somebody who leaves the computer: the log with its passwords is in the field too.
function forgetSecrets() {
  $("secrets-text").value = "";
  return askAndSay("secrets/forget", "Oopsdex forgot this log.", "It is gone from this window too. If you saved it as a file, that file is still there.");
}

$("secrets-hide").onclick = hideSecrets;
$("secrets-open").onclick = () => ask("secrets/open?" + keeps());
$("secrets-stop").onclick = () => ask("secrets/stop");
$("secrets-text").onkeydown = (e) => sendsText(e, hideSecrets);
