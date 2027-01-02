// Starts website.yml every hour, which looks for news and updates our Discord server. GitHub
// has a timer too, but it often starts late or not at all.
export const EVERY_HOUR = "47 * * * *"; // the same as in wrangler.toml

const START = "https://api.github.com/repos/ultradevx/oopsdex/actions/workflows/website.yml/dispatches";

// inputs are a payment, the name for it, and when the owner said so, see tea.js.
export async function updateWebsite(key, inputs, wait = 10_000) {
  const response = await fetch(START, {
    method: "POST",
    headers: { Authorization: `Bearer ${key}`, Accept: "application/vnd.github+json", "User-Agent": "oopsdex-discord-bot" },
    body: JSON.stringify({ ref: "main", inputs }),
    signal: AbortSignal.timeout(wait),
  });
  // Cloudflare shows the error in the logs of the Worker. 401 means that the key is wrong or too old.
  if (!response.ok) throw new Error(`GitHub said ${response.status}`);
}
