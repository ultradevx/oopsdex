---
title: A password is written into a Docker image
files:
  - 'Dockerfile'
  - 'Dockerfile.*'
  - '*.dockerfile'
match: '^\s*(?:ENV|ARG)\s+\w*(?:PASSWORD|SECRET|TOKEN|API_KEY|ACCESS_KEY|PRIVATE_KEY)\w*[\s=]+(["'']?[^\s"''$<{][^\s]{2,})'
except: '(?i)^\s*(?:ENV|ARG)\s+\w+[\s=]+["'']?(?:(?:null|none|true|false|secret|password)\b|build|dummy|placeholder|fake|x{4}|change_?me|/run/secrets/)'
unsafe:
  - 'ENV DB_PASSWORD=Winter2024'
  - 'ARG NPM_TOKEN="abcd1234"'
  - 'ENV SECRET_KEY=Winter2024'
  - 'ENV PASSWORD=Winter2024'
  - 'ENV API_TOKEN=Winter2024 NODE_ENV=build'
safe:
  - 'ARG NPM_TOKEN'
  - 'ENV SECRET_KEY=dummy-only-for-the-build'
  - 'RUN --mount=type=secret,id=npm_token npm ci'
  - 'ENV POSTGRES_PASSWORD=password'
  - 'ENV AUTH_SECRET=build_time_secret'
  - 'ENV TOKENIZERS_PARALLELISM=false'
  - 'ENV SECRET_KEY_FILE=/run/secrets/key'
links: https://docs.docker.com/build/building/secrets/
---

## Risk
Everybody who can download the image can read the value: `docker history` shows it. Also
`ARG` stays visible there.

## Fix
1. Change the password, because old images still have it.
2. If the app needs it while it runs, pass it at the start and not in the image:
   `docker run --env-file .env my-app`
3. If only the build needs it, use a build secret. It is never saved in the image:
   `docker build --secret id=npm_token,env=NPM_TOKEN .`
