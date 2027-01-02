// The light or the dark look. The page follows the computer, until somebody presses the switch at the
// top. Only this browser keeps the choice. This is no module, because a module runs after the first
// picture of the page, and that would have the wrong look for a moment.
(() => {
  const root = document.documentElement;
  // The chat in the small window of another page (page.js). style.css only shows the chat then, from the first picture on.
  if (location.search === "?window") root.dataset.window = "";

  function show(look) {
    root.dataset.look = look;
    // The browser draws its own parts like this: fields, and the bars for scrolling.
    document.querySelector('meta[name="color-scheme"]').content = look;
    // And a phone draws the place above the page like our header: --top in style.css.
    for (const one of document.querySelectorAll('meta[name="theme-color"]')) one.content = look === "dark" ? "#0f1118" : "#f4f5f8";
  }

  function remember() {
    let look;
    try {
      look = localStorage.getItem("look");
    } catch {} // this browser keeps nothing
    if (look === "light" || look === "dark") show(look);
  }
  remember();
  // Another tab can change it too, and the back button shows an old page as it was.
  addEventListener("storage", remember);
  addEventListener("pageshow", remember);

  addEventListener("click", (event) => {
    if (!event.target.closest?.(".look")) return;
    const now = root.dataset.look ?? (matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light");
    const look = now === "dark" ? "light" : "dark";
    show(look);
    try {
      localStorage.setItem("look", look);
    } catch {} // then it only counts for this page
  });
})();
