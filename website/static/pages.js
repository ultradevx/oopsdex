// The links "Back 1 … 4 5 6 … 18 Next" below a long list.
import { t } from "./texts.js";

// pageLinks makes them for the page number page. address gives the address of a page.
export function pageLinks(page, last, address) {
  const link = (number, text, props = {}) => {
    const a = Object.assign(document.createElement("a"), { href: address(number), textContent: text, ...props });
    a.dataset.page = number;
    return a;
  };
  const links = [];
  if (page > 1) links.push(link(page - 1, t("Back"), { rel: "prev" }));
  let before = 0;
  for (let n = 1; n <= last; n++) {
    if (n !== 1 && n !== last && Math.abs(n - page) > 1) continue;
    if (n - before > 1) links.push(Object.assign(document.createElement("span"), { ariaHidden: "true", textContent: "…" }));
    const a = link(n, String(n), { ariaLabel: t("Page {1}", n) });
    if (n === page) {
      a.setAttribute("aria-current", "page");
      a.dataset.of = last; // for a phone
    }
    links.push(a);
    before = n;
  }
  if (page < last) links.push(link(page + 1, t("Next"), { rel: "next" }));
  return links;
}
