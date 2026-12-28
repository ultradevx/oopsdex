#!/bin/sh
# Oopsdex example: A key for OpenAI or Anthropic is in the code
#
# Open this file in VS Code with the Oopsdex extension. The line with the
# Anthropic key below is underlined. Move the mouse over it to read why.

set -e

export ANTHROPIC_API_KEY=sk-ant-0123456789abcdefghij

curl https://api.anthropic.com/v1/messages \
  -H "x-api-key: $ANTHROPIC_API_KEY" \
  -H "anthropic-version: 2023-06-01" \
  -H "content-type: application/json" \
  -d '{"model": "claude-sonnet-5-6", "max_tokens": 200,
       "messages": [{"role": "user", "content": "Write a short release note."}]}'
