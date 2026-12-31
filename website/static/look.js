// The light or the dark look. The page follows the computer, until somebody presses the switch at the
// top. Only this browser keeps the choice. This is no module, because a module runs after the first
// picture of the page, and that would have the wrong look for a moment.
(() => {
  const COLORS = { light: "#ffffff", dark: "#0f1118" }; // --page in style.css
  const root = document.documentElement;

  function show(look) {
    root.dataset.look = look;
    // The browser draws its own parts like this: fields, the bars for scrolling, and its frame on a phone.
    document.querySelector('meta[name="color-scheme"]').content = look;
    for (const color of document.querySelectorAll('meta[name="theme-color"]')) color.content = COLORS[look];
  }

  function remember() {
    let look;
    try {
      look = localStorage.getItem("look");
    } catch {} // this browser keeps nothing
    if (Object.hasOwn(COLORS, look)) show(look);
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
