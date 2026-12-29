// The texts of the scripts, in the language of the page. languages.go finds every t("…") and puts
// its translation into the page. Without one, the text stays in English.
const texts = JSON.parse(document.getElementById("texts")?.textContent || "{}");

// t translates a text. {1} is the first of the values, and so on.
export function t(english, ...values) {
  return (texts[english] || english).replace(/\{(\d)\}/g, (_, number) => values[number - 1]);
}

// around puts an element around the part of a text that is between <1> and </1>.
export function around(text, element) {
  const [before, inside, after] = text.split(/<\/?1>/);
  element.append(inside);
  return [before, element, after];
}
