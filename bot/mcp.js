// The online MCP server of Oopsdex, at /mcp. AI tools like the Claude app, ChatGPT or Cursor
// connect to it with a link, and use the handbook with it. It speaks the Model Context
// Protocol over HTTP, like internal/mcp does over standard input and output: the newest
// version without a handshake, and the older ones with "initialize".
//
// It only reads the handbook, so it needs no login. It saves nothing, and never logs what
// people send: an error or code can contain names, paths or passwords.

import { CARD, CARD_PAGE, CARD_RULES } from "./card.js";

const SITE = "https://oopsdex.com";
export const VERSIONS = ["2026-07-28", "2025-11-25", "2025-06-18", "2025-03-26"];
const STATELESS = "2026-07-28"; // the first version without a handshake
const VERSION_KEY = "io.modelcontextprotocol/protocolVersion";
const CARDS = "io.modelcontextprotocol/ui"; // the extension for cards, see card.js
const SERVER = {
  name: "oopsdex", title: "Oopsdex", version: "online", websiteUrl: SITE,
  // For AI tools that show a picture next to us. Others look for /favicon.ico, see worker.js.
  icons: [{ src: `${SITE}/icon.png`, mimeType: "image/png", sizes: ["512x512"] }],
};
const MAX_REQUEST = 100_000; // bytes. Enough for a long error, but not for a whole log file
const CACHE_TOOLS = 3_600_000; // milliseconds that a client may keep the list of tools

// The languages of the security checks. The checks for passwords and keys are left out: the
// program hides what they find, but here it would be sent back.
const LANGUAGES = ["php", "js", "python", "go", "rust", "java", "csharp"];

const INSTRUCTIONS = `Oopsdex is a handbook of security problems and errors, written and reviewed by developers.
- check_code looks for possible security problems in a piece of code. Each result is possible, not certain.
- explain_error is for a command, a build, a test or an app that fails. Give it the error message or the end of the output. Developers reviewed its fixes.
- In a fix, a line with "✓ " says that the step above it fixed the problem on a real app, when and with which versions. A second line with "✓ Works with" and "✗ Doesn't work with" says how it went with other versions. "A part of this fix ran" is about the whole fix: nobody wrote down which steps. A line with "○ " says that nobody tested it there yet: it comes from experience or the official docs.
- security_help is for everybody, not only for developers: somebody was hacked, got a strange message, opened a bad file, or wants to protect a computer, a phone or an account. Our team reviewed its answers. Explain them in the language and the words of the person, and start with what is urgent. If no topic fits, say that the answer is not from Oopsdex.
- search_handbook finds entries by a few words. get_entry gives the whole entry.
This online version can't read files.`;

// CORS lets AI tools in the browser call it too, like the MCP Inspector or Glama's test.
const CORS = {
  "Access-Control-Allow-Origin": "*",
  "Access-Control-Allow-Methods": "POST, OPTIONS",
  "Access-Control-Allow-Headers": "Content-Type, Accept, MCP-Protocol-Version, Mcp-Session-Id",
  "Access-Control-Max-Age": "86400",
};

const json = (body, status = 200) => Response.json(body, { status, headers: CORS });
const rpcError = (id, code, message, data) => ({ jsonrpc: "2.0", id: id ?? null, error: { code, message, ...(data && { data }) } });

// serve answers one HTTP request to /mcp. handbook is what prepare in search.js returns, and
// explain and check are its functions.
// Shows Glama that this connector is ours. The claim is public on purpose: it only proves that
// whoever listed the connector on Glama can change what this address returns.
export const GLAMA = "/mcp/.well-known/glama.json";
const CLAIM = { $schema: "https://glama.ai/mcp/schemas/connector.json", claim: "glama_claim_zsJfjZDzPiIF0758EJ2nJr9dJ1JTJDX-" };

export async function serve(request, { handbook, explain, check }) {
  if (new URL(request.url).pathname === GLAMA && (request.method === "GET" || request.method === "HEAD")) {
    return Response.json(CLAIM, { headers: CORS });
  }
  if (request.method === "OPTIONS") return new Response(null, { status: 204, headers: CORS });
  if (request.method !== "POST") {
    // No stream for messages from the server, and no sessions: each request stands alone.
    return new Response(`This is the MCP server of Oopsdex. Add this address to your AI tool as a connector. ${SITE}/install/#ai\n`,
      { status: 405, headers: { ...CORS, Allow: "POST, OPTIONS" } });
  }
  const length = Number(request.headers.get("Content-Length") ?? 0);
  const body = await request.text();
  if (length > MAX_REQUEST || body.length > MAX_REQUEST) {
    return json(rpcError(null, -32600, `The request is larger than ${MAX_REQUEST / 1000} KB. Send only the error and a few lines around it.`), 413);
  }
  let message;
  try {
    message = JSON.parse(body);
  } catch {
    return json(rpcError(null, -32700, "This isn't a JSON-RPC message."), 400);
  }
  if (Array.isArray(message) || typeof message !== "object" || message === null) {
    return json(rpcError(null, -32600, "Send one JSON-RPC message per request."), 400);
  }
  if (message.id === undefined || !message.method) {
    return new Response(null, { status: 202, headers: CORS }); // a notification, or an answer to nothing we asked
  }
  if (message.jsonrpc !== "2.0") return json(rpcError(message.id, -32600, '"jsonrpc" must be "2.0".'));

  // Each request may name its version in a header, and since 2026-07-28 also in _meta. The
  // two must be the same.
  const header = request.headers.get("MCP-Protocol-Version");
  const named = message.params?._meta?.[VERSION_KEY];
  for (const version of [header, named]) {
    if (version && !VERSIONS.includes(version)) {
      return json(rpcError(message.id, -32022, `Unsupported protocol version ${version}.`, { supported: VERSIONS, requested: version }), 400);
    }
  }
  if (header && named && header !== named) {
    return json(rpcError(message.id, -32600, "The header MCP-Protocol-Version and the version in _meta are different."), 400);
  }
  const modern = (named ?? "") >= STATELESS;

  let result;
  try {
    result = call(message, modern, { handbook, explain, check });
  } catch (error) {
    if (error.rpc) return json(rpcError(message.id, error.rpc, error.message));
    console.error("MCP failed:", error.name); // not the message, which could contain what somebody sent
    return json(rpcError(message.id, -32603, "Something went wrong on our side. Please tell us: https://github.com/ultradevx/oopsdex/issues"));
  }
  if (modern) Object.assign(result, { resultType: "complete", _meta: { "io.modelcontextprotocol/serverInfo": SERVER } });
  return json({ jsonrpc: "2.0", id: message.id, result });
}

function call({ method, params = {} }, modern, tools) {
  const capabilities = { tools: {}, resources: {}, extensions: { [CARDS]: { mimeTypes: [CARD.mimeType] } } };
  switch (method) {
    case "initialize": { // only older clients
      const older = VERSIONS.slice(1);
      const version = older.includes(params.protocolVersion) ? params.protocolVersion : older[0];
      return { protocolVersion: version, capabilities, serverInfo: SERVER, instructions: INSTRUCTIONS };
    }
    case "server/discover":
      return { supportedVersions: VERSIONS, capabilities, instructions: INSTRUCTIONS, ttlMs: CACHE_TOOLS, cacheScope: "public" };
    case "ping":
      return {};
    case "tools/list":
      return { tools: TOOLS.map(({ run, ...tool }) => ({ ...tool, inputSchema: typeof tool.inputSchema === "function" ? tool.inputSchema(tools.handbook) : tool.inputSchema, _meta: { ui: { resourceUri: CARD.uri }, "ui/resourceUri": CARD.uri } })), ...(modern && { ttlMs: CACHE_TOOLS, cacheScope: "public" }) };
    case "resources/list":
      return { resources: [CARD], ...(modern && { ttlMs: CACHE_TOOLS, cacheScope: "public" }) };
    case "resources/templates/list":
      return { resourceTemplates: [] };
    case "resources/read":
      if (params.uri !== CARD.uri) throw Object.assign(new Error("There is no such resource."), { rpc: -32602 });
      return { contents: [{ uri: CARD.uri, mimeType: CARD.mimeType, text: CARD_PAGE, _meta: CARD_RULES }], ...(modern && { ttlMs: CACHE_TOOLS, cacheScope: "public" }) };
    case "tools/call": {
      const tool = TOOLS.find((t) => t.name === params.name);
      if (!tool) throw Object.assign(new Error(`There is no tool called ${params.name}.`), { rpc: -32602 });
      const answer = tool.run(params.arguments ?? {}, tools);
      return {
        content: [{ type: "text", text: answer.text }],
        isError: Boolean(answer.error),
        ...(answer.data && { structuredContent: answer.data }),
      };
    }
  }
  throw Object.assign(new Error(`This server doesn't know the method ${method}.`), { rpc: -32601 });
}

const failed = (text) => ({ text, error: true });
const page = (id) => `${SITE}/${id}/`;
const string = (description) => ({ type: "string", description });
const schema = (properties, ...required) => ({ type: "object", properties, required, additionalProperties: false });
const readOnly = (title) => ({ title, readOnlyHint: true, openWorldHint: false });

// text reads one argument, and says what is wrong with it.
function text(args, name, { optional = false } = {}) {
  const value = args[name];
  if (value === undefined && optional) return "";
  if (value === undefined) throw failed(`"${name}" is missing. It must be a text.`);
  if (typeof value !== "string" || value.trim() === "") throw failed(`"${name}" must be a text, and not empty.`);
  return value;
}

// labeled is the fix with what ran on a real app. export.go writes it for each entry with a test.
const labeled = (entry) => entry.labeled ?? `${entry.fix}\n\n○ Not tested on a real app yet`;

// entryText writes an entry like the program does, for the AI to read.
function entryText(entry, line) {
  const kind = entry.id.startsWith("security/") ? "Risk" : "Cause";
  return [
    `${entry.id.startsWith("security/") ? "⚠️  Possible problem:" : "❌"} ${entry.title}`,
    ...(line ? [`   ${line}`] : []),
    "", `${kind}:`, entry.why, "", "Fix:", labeled(entry),
    ...(entry.links?.length ? ["", "More:", ...entry.links] : []),
    "", `Page: ${page(entry.id)}`,
  ].join("\n");
}

const entryData = (entry) => ({
  id: entry.id, title: entry.title, page: page(entry.id),
  [entry.id.startsWith("security/") ? "risk" : "cause"]: entry.why, fix: entry.fix, tests: entry.tests ?? [], links: entry.links ?? [],
});
const short = (entry) => ({ id: entry.id, title: entry.title, page: page(entry.id) });

// topicsOf gives what security_help can answer. The AI chooses from their titles, so it works in every language, and the story of
// the person never comes to us.
const topicsOf = (handbook) => handbook.oopsie.topics.filter((topic) => !topic.chat);
const nameOf = (topic) => topic.id.replace("oopsie/", "");
const MOST_TOPICS = 3;

const LIMITS = "Oopsdex can't see the computer, the phone or the account. So nobody can say from here that they are clean.";

// A description only says what its own tool does and when it helps. Claude's directory doesn't
// allow texts about other tools, or about how the AI should behave.
const TOOLS = [
  {
    name: "explain_error",
    title: "Explain an error",
    description: "Finds known errors in an error message or the output of a command, and returns the cause and a reviewed fix for each one. " +
      "Use it when a command, a build, a test or an app fails. Give the error message, or the last lines of the output. " +
      "If nothing is known, it says so and may name similar entries, which are only guesses.",
    inputSchema: schema({ text: string("The error message, or the output that contains it. Several lines are fine.") }, "text"),
    annotations: readOnly("Explain an error"),
    run(args, { handbook, explain }) {
      const input = text(args, "text");
      const { findings, unknown } = explain(input, handbook.errors);
      const similar = findings.length ? [] : handbook.similar(input);
      let answer;
      if (findings.length) answer = findings.map(({ entry, line }) => entryText(entry, line)).join("\n\n");
      else if (similar.length) answer = "No known error found. These look similar, but check that they are really the same:\n" +
        similar.map((e) => `- ${e.id}: ${e.title}`).join("\n") + "\n\nget_entry gives the whole entry of an ID.";
      else answer = "No known error found." + (unknown.length ? " These lines look like errors, but they aren't in the handbook yet:\n" +
        unknown.map((line) => `- ${line}`).join("\n") : "");
      return {
        text: answer,
        data: {
          found: findings.length > 0,
          findings: findings.map(({ entry, line }) => ({ ...entryData(entry), text: line })),
          similar: similar.map(short),
          unknown,
        },
      };
    },
  },
  {
    name: "security_help",
    title: "Help with hacks, scams and protection",
    description: "Gives reviewed advice about hacks, scams and protection for everybody, not only for developers: after somebody was hacked or lost money, for a stolen password, a strange link, file, call or message, " +
      "and for how to protect a computer, a phone, accounts, children or the Wi-Fi at home. Also how the free Oopsdex app works. Use it when somebody is worried about something like that, or asks how to stay protected. " +
      "Choose the topics that fit. Returns what to do for each, the most urgent first, with its page.",
    inputSchema: (handbook) => schema({
      topics: {
        type: "array", minItems: 1, maxItems: MOST_TOPICS, items: { type: "string", enum: topicsOf(handbook).map(nameOf) },
        description: "One to three topics, the most important one first:\n" + topicsOf(handbook).map((topic) => `${nameOf(topic)}: ${topic.title}`).join("\n"),
      },
    }, "topics"),
    annotations: readOnly("Help with hacks, scams and protection"),
    run({ topics }, { handbook }) {
      if (!Array.isArray(topics) || !topics.length || topics.length > MOST_TOPICS) return failed(`"topics" must be a list with 1 to ${MOST_TOPICS} topics.`);
      const all = topicsOf(handbook), chosen = [...new Set(topics)].map((name) => all.find((topic) => nameOf(topic) === name));
      if (chosen.includes(undefined)) return failed("There is no such topic. These exist:\n" + all.map((topic) => `- ${nameOf(topic)}: ${topic.title}`).join("\n"));
      const urgent = (topic) => (topic.first ? 2 : topic.urgent ? 1 : 0);
      const answers = chosen.sort((a, b) => urgent(b) - urgent(a)).map((t) => ({ id: nameOf(t), title: t.title, urgent: Boolean(t.urgent), answer: t.answer, page: page((t.page || "oopsie/").slice(0, -1)) }));
      return {
        text: [...answers.map((a) => `${a.title}${a.urgent ? " (urgent)" : ""}\n\n${a.answer}\n\nPage: ${a.page}`), LIMITS].join("\n\n---\n\n"),
        data: { answers },
      };
    },
  },
  {
    name: "search_handbook",
    title: "Search the handbook",
    description: "Searches the handbook of security checks and errors with a few words, like \"laravel csrf\" or \"python circular import\". " +
      "Use it to find what the handbook has about a topic. Returns the best matching entries, each with its ID, title and page.",
    inputSchema: schema({ query: string("A few words, like the name of a framework and of the problem.") }, "query"),
    annotations: readOnly("Search the handbook"),
    run(args, { handbook, explain }) {
      const query = text(args, "query");
      const found = [...explain(query, handbook.errors).findings.map((f) => f.entry), ...handbook.similarInAll(query)];
      const results = [...new Map(found.map((e) => [e.id, e])).values()].slice(0, 8);
      if (!results.length) return { text: `The handbook has nothing for ${query}.`, data: { results: [] } };
      return {
        text: results.map((e) => `${e.id}: ${e.title}`).join("\n") + "\n\nget_entry gives the whole entry of an ID.",
        data: { results: results.map(short) },
      };
    },
  },
  {
    name: "get_entry",
    title: "Get a handbook entry",
    description: "Returns one entry of the handbook: for an error its cause and fix, for a security check its risk and fix. " +
      "Use it when the ID of an entry is known. The last part of an ID is enough if only one entry ends with it.",
    inputSchema: schema({ id: string('The ID, like "errors/php/laravel/missing-app-key" or "security/js/predictable-token".') }, "id"),
    annotations: readOnly("Get a handbook entry"),
    run(args, { handbook }) {
      const want = text(args, "id").trim().replace(/\.md$/, "").replace(/^\/+|\/+$/g, "");
      const all = [...handbook.errors, ...handbook.checks];
      const exact = all.find((e) => e.id === want || e.id === `errors/${want}`);
      const matches = exact ? [exact] : all.filter((e) => e.id.endsWith(`/${want}`));
      if (matches.length === 0) return failed(`There is no entry "${want}". search_handbook finds the IDs.`);
      if (matches.length > 1) return failed(`"${want}" can mean several entries. Give the whole ID:\n` + matches.map((e) => `- ${e.id}`).join("\n"));
      return { text: entryText(matches[0]), data: entryData(matches[0]) };
    },
  },
  {
    name: "check_code",
    title: "Check code for security problems",
    description: "Finds possible security problems in a piece of code, like SQL injection, unescaped HTML or system commands built from input. " +
      "Use it for new or changed code. Returns each problem with the line, the risk and the fix. Each result is possible, not certain, " +
      "and nothing found doesn't prove that the code is secure. It reads only the code that it gets, not files.",
    inputSchema: schema({
      code: string("The code to check, or the part of it that handles input."),
      language: { type: "string", enum: LANGUAGES, description: "The language: php (also Laravel and Blade), js (also TypeScript and React), python, go, rust, java or csharp." },
    }, "code", "language"),
    annotations: readOnly("Check code for security problems"),
    run(args, { handbook, check }) {
      const code = text(args, "code");
      const language = text(args, "language");
      if (!LANGUAGES.includes(language)) return failed(`language must be one of ${LANGUAGES.join(", ")}.`);
      const problems = check(code, language, handbook.checks);
      if (!problems.length) {
        return { text: "Nothing found. That doesn't prove that the code is secure: Oopsdex only knows the patterns in its handbook.", data: { problems: [] } };
      }
      return {
        text: problems.map(({ entry, line }) => entryText(entry, line)).join("\n\n"),
        data: { problems: problems.map(({ entry, line }) => ({ ...entryData(entry), text: line })) },
      };
    },
  },
];

// A wrong argument comes back as an answer that the AI can read, not as a crash.
for (const tool of TOOLS) {
  const run = tool.run;
  tool.run = (args, tools) => {
    try {
      return run(typeof args === "object" && args !== null ? args : {}, tools);
    } catch (problem) {
      if (problem.error) return problem;
      throw problem;
    }
  };
}
