// The roles that people choose for themselves, with the button in #roles or with /news.
import { SERVER, discord } from "./discord.js";
import { say } from "./reply.js";

export const CHANNEL = "1585996401102299260"; // #roles

// To add a role, add a line and run setup.js. Discord allows 25 in a group and 5 groups. The
// color is for the name of the person.
export const groups = [
  {
    id: "notify",
    title: "Notifications",
    about: "We mention you when there is something new",
    roles: [
      { name: "News", emoji: "🔔", about: "New versions and security problems" },
      { name: "Tasks", emoji: "🌱", about: "New beginner tasks for Oopsdex" },
    ],
  },
  {
    id: "build",
    title: "What do you build with?",
    about: "So others know who to ask",
    roles: [
      { name: "PHP", emoji: "🐘", about: "Laravel, Symfony, WordPress", color: 0x8993be },
      { name: "JavaScript", emoji: "🟨", about: "TypeScript, React, Vue, Node.js", color: 0xf0db4f },
      { name: "Python", emoji: "🐍", about: "Django, Flask, FastAPI", color: 0x5a9fd4 },
      { name: "Go", emoji: "🐹", about: "The language of Oopsdex", color: 0x00add8 },
      { name: "Rust", emoji: "🦀", about: "Axum, Actix Web, Tauri", color: 0xdea584 },
      { name: "Java", emoji: "☕", about: "Spring Boot", color: 0xe76f00 },
      { name: "C#", emoji: "🟣", about: ".NET, ASP.NET Core", color: 0xb07cd8 },
      { name: "Mobile", emoji: "📱", about: "Android, iPhone, Flutter, React Native", color: 0x3ddc84 },
      { name: "DevOps", emoji: "🐳", about: "Docker, servers, CI/CD", color: 0x2496ed },
    ],
  },
  {
    id: "about",
    title: "About you",
    about: "Choose what fits, or nothing",
    roles: [
      { name: "Student", emoji: "🎓", about: "I'm learning" },
      { name: "Developer", emoji: "💻", about: "It's my job, or I do it a lot" },
      { name: "Designer", emoji: "🎨", about: "I make things look and work well" },
      { name: "Security", emoji: "🔐", about: "I look for security problems" },
    ],
  },
];

const all = groups.flatMap((group) => group.roles);
const names = (list) => list.map((role) => `${role.emoji} **${role.name}**`).join(", ");

// chosen are the roles of the server that people may have. Only names from the list above count,
// and only without any permission. So nobody can become a Maintainer here, also not if somebody
// gives another role the name "Go" or gives this one more rights.
export function chosen(serverRoles) {
  return new Map(serverRoles
    .filter((role) => role.permissions === "0" && !role.managed && all.some((r) => r.name === role.name))
    .map((role) => [role.name, role.id]));
}

// Discord waits three seconds for an answer, so the roles are remembered for some minutes.
let known = { ids: new Map(), until: 0 };

async function roleIds(token) {
  if (Date.now() > known.until) {
    const ids = chosen(await discord(token, "GET", `/guilds/${SERVER}/roles`, null, { wait: 1200 }));
    known = { ids, until: Date.now() + 5 * 60 * 1000 };
  }
  return known.ids;
}

// The tests start with nothing remembered.
export const forget = () => { known = { ids: new Map(), until: 0 }; };

// openWindow shows all groups. What the person already has is selected.
export async function openWindow(member, token) {
  const ids = await roleIds(token);
  const components = groups
    .map((group) => ({ ...group, roles: group.roles.filter((role) => ids.has(role.name)) }))
    .filter((group) => group.roles.length > 0)
    .map((group) => ({
      type: 18, // a label with a list
      label: group.title,
      description: group.about,
      component: {
        type: 3,
        custom_id: group.id,
        placeholder: "Nothing chosen",
        required: false,
        min_values: 0,
        max_values: group.roles.length,
        options: group.roles.map((role) => ({
          label: role.name, value: role.name, description: role.about, emoji: { name: role.emoji },
          default: member.roles.includes(ids.get(role.name)),
        })),
      },
    }));
  if (components.length === 0) return say("There are no roles to choose yet. Please tell a Maintainer.");
  return { type: 9, data: { custom_id: "roles", title: "Choose your roles", components } };
}

// save gives the person what is selected in the window, and removes the others of its lists.
export async function save(member, components, token) {
  const ids = await roleIds(token);
  const wanted = new Map(all.filter((role) => member.roles.includes(ids.get(role.name))).map((role) => [role.name, true]));
  for (const { component } of components) {
    const group = groups.find((g) => g.id === component?.custom_id);
    for (const role of group?.roles ?? []) wanted.set(role.name, (component.values ?? []).includes(role.name));
  }
  const mine = all.filter((role) => wanted.get(role.name) && ids.has(role.name));
  await change(member, new Set(mine.map((role) => ids.get(role.name))), ids, token);
  return say(mine.length === 0 ? "Saved. You have no roles from this list now." : `Saved! You have: ${names(mine)}`);
}

// toggleNews gives the role News, or takes it away.
export async function toggleNews(member, token) {
  const ids = await roleIds(token);
  const news = ids.get("News");
  if (!news) return say("The role News doesn't exist at the moment. Please tell a Maintainer.");
  const has = member.roles.includes(news);
  const mine = new Set(member.roles.filter((id) => id !== news));
  if (!has) mine.add(news);
  await change(member, mine, ids, token);
  return say(has
    ? "🔕 You don't get notifications for news any more. Type `/news` to get them again."
    : "🔔 You now get a notification for new versions and security problems. Type `/news` again to stop.");
}

// change sets the roles from our list to these. All other roles stay as they are.
async function change(member, mine, ids, token) {
  const ours = new Set(ids.values());
  const roles = [...member.roles.filter((id) => !ours.has(id)), ...[...mine].filter((id) => ours.has(id))];
  if (roles.length === member.roles.length && roles.every((id) => member.roles.includes(id))) return;
  await discord(token, "PATCH", `/guilds/${SERVER}/members/${member.user.id}`, { roles },
    { wait: 1500, reason: "The person chose their roles" });
}

// problem says what went wrong, or passes on what isn't about Discord.
export function problem(error) {
  if (error.status === 403) return say("I'm not allowed to give roles at the moment. Please tell a Maintainer.");
  if (error.status || error.name === "TimeoutError") return say("Discord didn't save it. Please try it again in a minute.");
  throw error;
}

// board is the message in #roles.
export function board() {
  const text = (content) => ({ type: 10, content });
  const line = { type: 14 };
  return {
    flags: 1 << 15, // it is made of parts
    allowed_mentions: { parse: [] },
    components: [{
      type: 17,
      accent_color: 0xffcf33,
      components: [
        text("## Choose your roles\nTell us what you want to hear about and what you build with. You can change it at any time."),
        ...groups.flatMap((group) => [line, text(`### ${group.title}\n${group.id === "notify"
          ? group.roles.map((role) => `${role.emoji} **${role.name}** ${role.about}`).join("\n")
          : group.roles.map((role) => `${role.emoji}\u00a0${role.name}`).join("  ")}`)]),
        line,
        {
          type: 1,
          components: [
            { type: 2, style: 1, custom_id: "roles", label: "Choose my roles" },
            { type: 2, style: 2, custom_id: "news", label: "News on or off", emoji: { name: "🔔" } },
          ],
        },
        text("-# Only you see your choices in the window. Others see your roles in your profile."),
      ],
    }],
  };
}
