// Reads a log in the same way as the agent of Azure Pipelines, and prints its commands as JSON.
// https://github.com/microsoft/azure-pipelines-agent/blob/master/src/Microsoft.VisualStudio.Services.Agent/Command.cs
// Usage: node ci/test/azure.mjs < log
import fs from "node:fs";

const unescape = (text) => text.replaceAll("%3B", ";").replaceAll("%0D", "\r").replaceAll("%0A", "\n").replaceAll("%5D", "]").replaceAll("%AZP25", "%");

const commands = [];
for (const line of fs.readFileSync(0, "utf8").split(/\r?\n/)) {
  const start = line.indexOf("##vso["); // anywhere in the line
  const end = line.indexOf("]", start);
  if (start < 0 || end < 0) continue;
  const inside = line.slice(start + 6, end);
  const space = inside.indexOf(" ");
  const command = { name: space < 0 ? inside : inside.slice(0, space), message: unescape(line.slice(end + 1)) };
  for (const pair of space < 0 ? [] : inside.slice(space + 1).split(";").filter(Boolean)) {
    const equals = pair.indexOf("=");
    command[pair.slice(0, equals)] = unescape(pair.slice(equals + 1));
  }
  commands.push(command);
}
console.log(JSON.stringify(commands, null, 2));
