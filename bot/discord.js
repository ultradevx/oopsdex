// Asks Discord to do something, with the token of the bot.
export const APP = "1585292250471071817";
export const SERVER = "1585292852852957276";

export async function discord(token, method, path, body, { wait = 10_000, reason } = {}) {
  const headers = { Authorization: `Bot ${token}`, "Content-Type": "application/json", "User-Agent": "DiscordBot (https://github.com/ultradevx/oopsdex, 1)" };
  if (reason) headers["X-Audit-Log-Reason"] = reason;
  const response = await fetch(`https://discord.com/api/v10${path}`, {
    method, headers, body: body && JSON.stringify(body), signal: AbortSignal.timeout(wait),
  });
  if (!response.ok) throw Object.assign(new Error(`Discord said ${response.status}`), { status: response.status });
  return response.status === 204 ? null : response.json();
}
