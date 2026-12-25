// Prepares #roles: creates the roles that are missing, writes the message with the button, or
// changes the old one, and lets everybody see the channel. Only needed after a change of the
// groups in roles.js:
//
//   DISCORD_TOKEN=... node bot/setup.js
//
// It never deletes a role, and it doesn't touch one that exists.
import { APP, SERVER, discord } from "./discord.js";
import { CHANNEL, board, groups } from "./roles.js";

const HIDDEN = 1n << 10n;

export async function setup(token, log) {
  const ask = (method, path, body) => discord(token, method, path, body, { reason: "Roles that people choose for themselves" });

  const there = await ask("GET", `/guilds/${SERVER}/roles`);
  for (const role of groups.flatMap((group) => group.roles)) {
    const old = there.find((r) => r.name === role.name);
    if (old && old.permissions !== "0") log(`The role ${role.name} has permissions, so nobody can choose it.`);
    if (old) continue;
    await ask("POST", `/guilds/${SERVER}/roles`, { name: role.name, permissions: "0", colors: { primary_color: role.color ?? 0 }, mentionable: false });
    log(`Created the role ${role.name}.`);
  }

  const messages = await ask("GET", `/channels/${CHANNEL}/messages?limit=50`);
  const old = messages.find((m) => m.author.id === APP);
  await (old ? ask("PATCH", `/channels/${CHANNEL}/messages/${old.id}`, board()) : ask("POST", `/channels/${CHANNEL}/messages`, board()));
  log(old ? "Changed the message." : "Wrote the message.");

  const { permission_overwrites: rights } = await ask("GET", `/channels/${CHANNEL}`);
  const everyone = rights.find((r) => r.id === SERVER);
  if (everyone && BigInt(everyone.deny) & HIDDEN) {
    await ask("PUT", `/channels/${CHANNEL}/permissions/${SERVER}`, { type: 0, allow: everyone.allow, deny: String(BigInt(everyone.deny) & ~HIDDEN) });
    log("Everybody can see the channel now.");
  }
}

if (process.argv[1] === import.meta.filename) await setup(process.env.DISCORD_TOKEN, console.log);
