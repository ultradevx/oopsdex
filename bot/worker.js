// Oopsie, our Discord bot. It runs on Cloudflare Workers: Discord sends each command
// as a web request, and the answer goes back in the response. Nothing about people is saved, except the
// name of somebody who wants to buy us a tea, for some days (queue.js). Our
// GitHub App (github.js), the online MCP server (mcp.js), the chat for our website and the app (chat.js), the names for the thank-you list (tea.js) and the
// list itself (thanks.js) are here too.
import handbook from "./handbook.json" with { type: "json" };
import { serve as serveChat } from "./chat.js";
import { check, explain, prepare } from "./search.js";
import { receive } from "./github.js";
import { bytes } from "./hex.js";
import { GLAMA, serve as serveMCP, warm } from "./mcp.js";
import { checked, explained, form, say, task } from "./reply.js";
import { openWindow, problem, save, toggleNews } from "./roles.js";
import { decide, lost, receive as receiveTea, sweep } from "./tea.js";
import { serve as serveTeas } from "./thanks.js";
import { EVERY_HOUR, updateWebsite } from "./website.js";
import { welcomeAll } from "./welcome.js";

const ready = prepare(handbook);
warm(ready);
const { errors, checks, similar } = ready;
const explainText = (text) => explained({ ...explain(text, errors), similar: similar(text) });

// AI tools show an icon next to our server, and look for it at the address of the server.
const WEBSITE = "https://oopsdex.com/";
const ICONS = { "/favicon.ico": "favicon.ico", "/icon.png": "icon.png" };
const PAGE = `<!DOCTYPE html>
<html lang="en">
<meta charset="utf-8">
<meta name="viewport" content="width=device-width">
<title>Oopsdex for AI tools</title>
<link rel="icon" href="/icon.png" type="image/png" sizes="512x512">
<p>I'm Oopsie, the Discord bot of <a href="${WEBSITE}">Oopsdex</a>. AI tools can use the handbook at /mcp:
<a href="${WEBSITE}install/#ai">how to add it</a>.</p>
</html>
`;

export { Counter } from "./counter.js"; // Cloudflare looks for it here

export default {
  async fetch(request, env, context) {
    // The online MCP server for AI tools. See mcp.js.
    const { pathname } = new URL(request.url);
    if (["/mcp", GLAMA].includes(pathname)) return serveMCP(request, { handbook: ready, explain, check });
    if (["/tea", "/tea/look"].includes(pathname)) return receiveTea(request, env);
    if (["/ask", "/mail"].includes(pathname)) return serveChat(request, env, handbook.oopsie);
    if (pathname === "/teas") return serveTeas(request, env);
    if (Object.hasOwn(ICONS, pathname)) return fetch(WEBSITE + ICONS[pathname]);
    // AI tools look for a sign-in at addresses like /.well-known/oauth-protected-resource and
    // /register. We have none, and only a 404 tells them so.
    if (!["/", "/github"].includes(pathname)) return new Response("There is nothing at this address.\n", { status: 404 });
    if (request.method !== "POST") {
      return new Response(PAGE, { headers: { "Content-Type": "text/html; charset=utf-8" } });
    }
    if (pathname === "/github") return receive(request, env, context, errors);
    const body = await request.text();
    if (!(await fromDiscord(request, body, env.DISCORD_PUBLIC_KEY))) {
      return new Response("This request isn't from Discord.\n", { status: 401 });
    }
    let reply;
    try {
      reply = await respond(JSON.parse(body), env, (work) => context?.waitUntil(work));
    } catch (error) {
      // The name says enough. The message could contain what somebody pasted.
      console.error("Failed to answer:", error.name);
      reply = say("Oops, something went wrong on my side. Please tell a Maintainer.");
    }
    return Response.json(reply);
  },

  // Every minute, and once more every hour. Without the token and the key, Oopsie still
  // answers the other commands.
  async scheduled({ cron, scheduledTime }, env) {
    if (cron === EVERY_HOUR) {
      if (env.WEBSITE_KEY) await updateAll(env);
      return;
    }
    if (!env.DISCORD_BOT_TOKEN) return;
    // Every ten minutes, it looks at the teas too. A problem there doesn't stop the welcome.
    const teas = new Date(scheduledTime).getUTCMinutes() % 10 === 5 && sweep(env).catch((error) => {
      console.error("Failed to look at the teas:", error.message); // the next time tries it again
    });
    try {
      await welcomeAll(env.DISCORD_BOT_TOKEN);
    } finally {
      await teas; // a problem with the welcome doesn't stop the teas either
    }
  },
};

// updateAll starts the update of the website, or once for each name that it has lost.
async function updateAll(env) {
  let names = [];
  try {
    if (env.DISCORD_BOT_TOKEN) names = await lost(env);
  } catch (error) {
    console.error("Failed to check the names:", error.message); // the next hour tries it again
  }
  for (const inputs of names.length > 0 ? names : [undefined]) await updateWebsite(env.WEBSITE_KEY, inputs);
}

// fromDiscord checks the signature. Without this, anybody could pretend to be Discord.
async function fromDiscord(request, body, publicKey) {
  const signature = bytes(request.headers.get("X-Signature-Ed25519"));
  const time = request.headers.get("X-Signature-Timestamp");
  if (!signature || !time) return false;
  const key = await crypto.subtle.importKey("raw", bytes(publicKey), "Ed25519", false, ["verify"]);
  return crypto.subtle.verify("Ed25519", key, signature, new TextEncoder().encode(time + body));
}

const PING = 1, COMMAND = 2, BUTTON = 3, FORM = 5;

export async function respond(interaction, env = {}, later = () => {}) {
  const token = env.DISCORD_BOT_TOKEN;
  const { type, data, member } = interaction;
  if (type === PING) return { type: 1 };
  if ([BUTTON, FORM].includes(type) && data.custom_id.startsWith("tea-")) return decide(interaction, env, later);
  const roles = { [COMMAND]: { news: toggleNews }, [BUTTON]: { news: toggleNews, roles: openWindow }, [FORM]: { roles: save } }[type];
  const action = roles?.[type === COMMAND ? data.name : data.custom_id];
  if (action) {
    if (!member || !token) return say("This only works in our server, and not at the moment. Please tell a Maintainer.");
    try {
      return await (action === save ? save(member, data.components, token) : action(member, token));
    } catch (error) {
      console.error("Failed to change roles:", error.message);
      return problem(error);
    }
  }
  if (type === COMMAND) {
    const option = (name) => data.options?.find((o) => o.name === name)?.value;
    switch (data.name) {
      case "explain":
        if (option("error")) return explainText(option("error"));
        return form("explain", "Explain an error", "Paste the error or a part of the log",
          "Remove passwords, keys and names first.", "npm error code ERESOLVE");
      case "check":
        return form(`check:${option("language")}`, "Check code", "Paste the code",
          "Remove passwords, keys and names first.", "The lines that you want to check");
      case "contribute":
        return task(await beginnerTask());
      case "Explain this error":
        return explainText(textOf(data.resolved.messages[data.target_id]));
    }
  }
  if (type === FORM) {
    const text = data.components.map((c) => c.component?.value ?? "").join("\n");
    const [name, language] = data.custom_id.split(":");
    if (name === "explain") return explainText(text);
    if (name === "check") return checked(check(text, language, checks));
  }
  return say("I don't know this command. Maybe it is new, and I'm not updated yet.");
}

// textOf also reads the cards in a message, where many bots put their text.
function textOf(message) {
  const cards = (message.embeds ?? []).flatMap((e) => [e.title, e.description]);
  return [message.content, ...cards].filter(Boolean).join("\n");
}

// beginnerTask picks an open task that nobody works on. GitHub allows only a few
// requests without an account, and Discord waits three seconds. So if there is no
// answer in time, it returns nothing, and Oopsie shows the link to all tasks.
let known = { tasks: [], until: 0 };

// Everybody can open an issue, so only the ones of the team count.
const TEAM = ["OWNER", "MEMBER", "COLLABORATOR"];

async function beginnerTask() {
  if (Date.now() > known.until) {
    try {
      const response = await fetch(
        "https://api.github.com/repos/ultradevx/oopsdex/issues?labels=good%20first%20issue&state=open&assignee=none&per_page=100",
        { headers: { "User-Agent": "oopsdex-discord-bot", Accept: "application/vnd.github+json" }, signal: AbortSignal.timeout(1500) },
      );
      if (response.ok) {
        const tasks = (await response.json()).filter((issue) => !issue.pull_request && TEAM.includes(issue.author_association));
        known = { tasks, until: Date.now() + 10 * 60 * 1000 };
      }
    } catch {
      // Older tasks are better than none.
    }
  }
  return known.tasks[Math.floor(Math.random() * known.tasks.length)];
}
