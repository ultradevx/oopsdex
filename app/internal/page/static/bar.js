// The bar at the top, where the system doesn't draw one. Go says it in the address of the page.
import { Window } from "/wails/runtime.js"; // also needed so that Go can call refresh()

const kind = new URLSearchParams(location.search).get("bar");
const bar = document.getElementById("bar");
bar.hidden = kind === null;
bar.classList.toggle("mac", kind === "mac");
if (kind === "own") {
  document.getElementById("controls").hidden = false;
  document.getElementById("minimise").onclick = () => Window.Minimise();
  document.getElementById("maximise").onclick = () => Window.ToggleMaximise();
  document.getElementById("close").onclick = () => Window.Close();
}
