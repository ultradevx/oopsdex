---
title: Expo needs an answer but cannot prompt in this shell
match:
  - 'Input is required, but ''npx expo'' is in non-interactive mode'
  - 'Port \d+ is unavailable and ''npx expo'' is running in non-interactive mode'
example:
  - 'CommandError: Input is required, but ''npx expo'' is in non-interactive mode.'
  - 'CommandError: Port 8081 is unavailable and ''npx expo'' is running in non-interactive mode, so it can''t prompt to use another port.'
links:
  - https://docs.expo.dev/build/building-on-ci/
  - https://docs.expo.dev/eas/cli/
  - https://docs.expo.dev/accounts/programmatic-access/
---

## Cause

Expo CLI needs an answer, but the command is running without an interactive terminal.
This often happens in CI, build scripts, agents, or when standard input is piped.
The lines below the error, after `Required input:`, show what Expo wanted to ask.

## Fix

1. Read the lines below this error and find the question that Expo could not ask.
   Run the same command in a terminal, answer that question, and save the resulting
   project configuration. Do not guess at a choice that changes the app.
2. When a command offers a flag for the requested choice, pass it explicitly in
   automation. For example, use `npx expo start --port 8082` when the prompt is
   only asking to use port 8082 because the default port is already in use.
3. For an EAS build, finish the first project setup interactively before moving it
   to CI. Commit the generated `eas.json`, the EAS project ID in `extra.eas.projectId`,
   and the app identifiers in your Expo app config. Then use the documented EAS
   non-interactive command in CI.
4. If the lines say to use `EXPO_TOKEN`, make a token on expo.dev and save it as the
   secret `EXPO_TOKEN` on the build server. Never put it into Git.
5. For another missing setting, add it to `app.json` or `app.config.js`, or pass
   the matching CLI flag. `CI=1` and non-interactive flags stop prompts; they do
   not supply a missing value or repair an incomplete configuration.
