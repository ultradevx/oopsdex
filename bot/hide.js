// Hides passwords, keys and card numbers in what somebody writes to Oopsie, on our website before it is sent, and on our server
// once more. The desktop app and the page share/ have much better rules (internal/redact), but those need the program in Go.
export const HIDDEN = "[hidden]";

const KEYS = [
  /-----BEGIN [A-Z0-9 ]*PRIVATE KEY(?: BLOCK)?-----[^]*?(?:-----END [A-Z0-9 ]*PRIVATE KEY(?: BLOCK)?-----|$)/g,
  /\b(?:sk|pk|rk|whsec)[-_][A-Za-z0-9_-]{16,}/g, // Stripe, and keys for an AI
  /\b(?:gh[oprsu]_|github_pat_|glpat-|xox[abeprs]-|npm_|AIza)[A-Za-z0-9_-]{10,}/g,
  /\b(?:AKIA|ASIA)[A-Z0-9]{16}\b/g,
  /\beyJ[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}(?:\.[A-Za-z0-9_-]*)?/g, // JWT
];
const NAME = "(?:pass(?:word|wort|code|phrase|wd)?|pwd|pin|secret|token|api[ _-]?key|access[ _-]?key|private[ _-]?key|recovery code|şifre|parola|senha|contraseña|mot de passe)";
// After ":" or "=", everything is a secret. After "is", only a word that looks like one, or "my password is stolen" would lose its end.
const NAMED = new RegExp(`(\\b${NAME}\\b["']?\\s*[:=]\\s*["']?)([^\\s"',;]+)`, "giu");
const SAID = new RegExp(`(\\b${NAME}\\b\\s+(?:is|was)\\s+["']?)(?=[^\\s"']*[\\d!@#$%^&*_])([^\\s"']{4,})`, "giu");
const CARD = /(?<![\d.])\d(?:[ -]?\d){12,18}(?![\d.])/g;

// luhn says whether the last digit fits, like on every card.
const luhn = (digits) => [...digits].reverse().reduce((sum, digit, at) => {
  const n = Number(digit) * (at % 2 ? 2 : 1);
  return sum + (n > 9 ? n - 9 : n);
}, 0) % 10 === 0;

export function hide(text) {
  for (const key of KEYS) text = text.replace(key, HIDDEN);
  return text
    .replace(CARD, (card) => (luhn(card.replace(/\D/g, "")) ? HIDDEN : card))
    .replace(NAMED, (_, name) => name + HIDDEN)
    .replace(SAID, (_, name) => name + HIDDEN);
}
