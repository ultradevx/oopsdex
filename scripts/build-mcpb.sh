#!/usr/bin/env bash
# Builds dist/oopsdex.mcpb, a bundle that Claude Desktop installs with a double click, and that
# the MCP Registry lists. Run it after build-release.sh. Format: https://github.com/anthropics/mcpb
# Usage: scripts/build-mcpb.sh v0.1.0
set -euo pipefail

version=${1:?give the version, like v0.1.0}
cd "$(dirname "$0")/.."
GOTOOLCHAIN=$(sed -n 's/^toolchain //p' go.mod)
export GOTOOLCHAIN
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

# A bundle chooses a program for each system, but not for each chip. So macOS gets one that
# runs on both chips. Windows on ARM runs the Intel one, and Linux has the Intel one.
mkdir -p "$work/server"
go run ./scripts/universal "$work/server/oopsdex-macos" dist/oopsdex_darwin_amd64 dist/oopsdex_darwin_arm64
cp dist/oopsdex_linux_amd64 "$work/server/oopsdex-linux"
cp dist/oopsdex_windows_amd64.exe "$work/server/oopsdex-windows.exe"
cp .claude-plugin/icon.png "$work/icon.png"

jq -n --arg version "${version#v}" '{
  manifest_version: "0.3",
  name: "oopsdex",
  display_name: "Oopsdex",
  version: $version,
  description: "Finds security problems in your code, and explains errors with the cause and the fix.",
  long_description: "Oopsdex is a handbook of security problems and errors, written and reviewed by developers. Claude can check the code of your project with it for possible security problems like SQL injection or passwords in the code, and look for known security problems in the packages that your project has installed. It can also explain an error or a log, search the handbook, look for the signs of a scam in a message, and look at a file before somebody opens it. If you turn it on in the Oopsdex app, it can also see the requests to the web app that you develop. It only reads, and only the files of the project folder that you choose. Only the check of the packages uses the internet: it sends their names and versions to OSV.dev, and for PHP to Packagist.",
  author: { name: "The Oopsdex contributors", url: "https://github.com/ultradevx/oopsdex" },
  repository: { type: "git", url: "https://github.com/ultradevx/oopsdex" },
  homepage: "https://oopsdex.com/",
  documentation: "https://github.com/ultradevx/oopsdex/blob/main/docs/ai-tools.md",
  support: "https://github.com/ultradevx/oopsdex/issues",
  icon: "icon.png",
  license: "MIT",
  keywords: ["security", "errors", "debugging", "laravel", "django", "node", "python"],
  server: {
    type: "binary",
    entry_point: "server/oopsdex-linux",
    mcp_config: {
      command: "${__dirname}/server/oopsdex-linux",
      args: ["mcp", "${user_config.project}"],
      platform_overrides: {
        darwin: { command: "${__dirname}/server/oopsdex-macos" },
        win32: { command: "${__dirname}/server/oopsdex-windows.exe" }
      }
    }
  },
  user_config: {
    project: {
      type: "directory",
      title: "Project folder",
      description: "The folder of your project. Oopsdex only reads files in this folder.",
      required: true
    }
  },
  tools: [
    { name: "check_project", description: "Finds possible security problems in the code of the project, with file, line, risk and fix." },
    { name: "check_packages", description: "Finds known security problems in the installed packages, with the fixed version. Sends the names and versions of public packages to OSV.dev." },
    { name: "explain_error", description: "Explains an error message, the output of a command, or a log file, with the cause and the fix." },
    { name: "find_cause", description: "Reads a whole CI log, build output or server log, and finds the first real error: the one that made the rest fail." },
    { name: "search_handbook", description: "Finds security checks, errors and services in the handbook with a few words." },
    { name: "get_entry", description: "Returns one entry of the handbook: the cause and the fix, or the risk and the fix." },
    { name: "redact", description: "Hides the passwords, keys, tokens, email addresses and public IP addresses of a log, before it is shared." },
    { name: "security_help", description: "Advice for everybody: what to do after a hack or a scam, and how to protect a computer, a phone and accounts. Our team reviewed the answers, and the most urgent one comes first." },
    { name: "check_message", description: "Looks for the common signs of a scam in an email, an SMS or a chat message, and shows where its links really go. No sign doesn\u0027t prove that a message is real." },
    { name: "explain_malware", description: "Explains the name of a virus that an antivirus program shows: what it does, and what to do now. It says so when many kinds of malware share the name." },
    { name: "check_file", description: "Looks at a file of the project before somebody opens it: what it is, who made it, signs of malware, and what the antivirus program says. It never starts or changes it." },
    { name: "check_computer", description: "Looks at this computer: what starts by itself, what waits for a connection, and whether the antivirus program, the firewall and the updates are on. Only if you allow it with --computer. It changes nothing." },
    { name: "recent_requests", description: "Lists the last requests to the web app that you develop, if you turned that on in the Oopsdex app. It can only look, and passwords and tokens stay hidden." },
    { name: "get_request", description: "Returns one of these requests: what was sent, what came back, and what the app wrote into its log." }
  ],
  compatibility: { platforms: ["darwin", "win32", "linux"] }
}' > "$work/manifest.json"

rm -f dist/oopsdex.mcpb
# With the time of the commit instead of now, so that everybody gets the same file.
go run ./scripts/pack dist/oopsdex.mcpb "$work" "$(git log -1 --format=%ct)"
(cd dist && sha256sum oopsdex.mcpb >> checksums.txt)
echo "dist/oopsdex.mcpb: $(du -h dist/oopsdex.mcpb | cut -f1)"
