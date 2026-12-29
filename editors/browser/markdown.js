// Turns the small part of Markdown that the handbook uses into elements: paragraphs, lists, `code`
// and ``` blocks. Everything else stays plain text. It follows website/markdown.go.

export function node(tag, options = {}, ...children) {
  const element = Object.assign(document.createElement(tag), options);
  element.append(...children);
  return element;
}

const LIST = /^( *)([0-9]+\.|-) /;
// A command at the end of a sentence, like "Create a key: `php artisan key:generate`".
const LAST_COMMAND = /^(.*[^`]:) `([^`]+)`$/;

const inline = (text) => text.split("`").map((part, i) => i % 2 ? node("code", {}, part) : part);
const block = (code) => node("pre", { tabIndex: 0 }, node("code", {}, code));

function paragraph(text) {
  const command = text.match(LAST_COMMAND);
  if (command && command[1].split("`").length % 2) return [node("p", {}, ...inline(command[1])), block(command[2])];
  if (/^`[^`]+`$/.test(text)) return [block(text.slice(1, -1))];
  return [node("p", {}, ...inline(text))];
}

export function markdown(text) {
  const out = document.createDocumentFragment();
  const open = []; // the lists we are in, the outer one first
  let words = [];
  const here = () => open.at(-1)?.item ?? out;
  const flush = () => {
    if (words.length) here().append(...paragraph(words.join(" ")));
    words = [];
  };
  // leave closes the lists that text with this indent isn't part of.
  const leave = (indent) => {
    while (open.length && open.at(-1).indent >= indent) open.pop();
  };

  const lines = text.split("\n");
  for (let i = 0; i < lines.length; i++) {
    const line = lines[i].trimEnd();
    const body = line.trimStart();
    const indent = line.length - body.length;
    const mark = line.match(LIST);
    if (body.startsWith("```")) {
      flush();
      leave(indent);
      const code = [];
      for (i++; i < lines.length && !lines[i].trim().startsWith("```"); i++) {
        const spaces = lines[i].length - lines[i].trimStart().length;
        code.push(lines[i].slice(Math.min(indent, spaces)));
      }
      here().append(block(code.join("\n")));
    } else if (body === "") {
      flush();
    } else if (mark) {
      flush();
      leave(indent + 1);
      const item = node("li");
      if (open.at(-1)?.indent === indent) {
        open.at(-1).list.append(item);
        open.at(-1).item = item;
      } else {
        const list = node(mark[2] === "-" ? "ul" : "ol", {}, item);
        here().append(list);
        open.push({ indent, list, item });
      }
      words = [body.slice(mark[2].length + 1)];
    } else {
      if (!words.length) leave(indent);
      words.push(body);
    }
  }
  flush();
  return out;
}
