#!/usr/bin/env bash
# Writes dist/server.json, the entry of Oopsdex in the MCP Registry, for a release that is
# already on GitHub with dist/oopsdex.mcpb. release.yml publishes it with mcp-publisher.
# Format: https://github.com/modelcontextprotocol/registry
# Usage: scripts/registry.sh v0.1.0
set -euo pipefail

version=${1:?give the version, like v0.1.0}
cd "$(dirname "$0")/.."
sha=$(sha256sum dist/oopsdex.mcpb | cut -d' ' -f1)

jq -n --arg version "${version#v}" --arg tag "$version" --arg sha "$sha" '{
  "$schema": "https://static.modelcontextprotocol.io/schemas/2025-12-11/server.schema.json",
  name: "io.github.ultradevx/oopsdex",
  title: "Oopsdex",
  description: "Explains errors, with the cause and the fix, and finds security problems in your code.",
  version: $version,
  repository: { url: "https://github.com/ultradevx/oopsdex", source: "github" },
  websiteUrl: "https://oopsdex.ultradevx.dev/",
  icons: [{
    src: "https://raw.githubusercontent.com/ultradevx/oopsdex/main/.claude-plugin/icon.png",
    mimeType: "image/png",
    sizes: ["512x512"]
  }],
  remotes: [{ type: "streamable-http", url: "https://oopsie.oopsdex.workers.dev/mcp" }],
  packages: [{
    registryType: "mcpb",
    identifier: ("https://github.com/ultradevx/oopsdex/releases/download/" + $tag + "/oopsdex.mcpb"),
    fileSha256: $sha,
    transport: { type: "stdio" }
  }]
}' > dist/server.json
echo "dist/server.json for $version"
