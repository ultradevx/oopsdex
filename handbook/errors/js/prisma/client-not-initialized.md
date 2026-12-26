---
title: The Prisma client was not generated yet
match: '@prisma/client did not initialize yet'
example: '@prisma/client did not initialize yet. Please run "prisma generate" and try to import it again.'
links: https://www.prisma.io/docs/orm/prisma-client/setup-and-configuration/generating-prisma-client
---

## Cause
Prisma writes its client code from your `schema.prisma`, and that has not happened yet.

## Fix
1. Generate the client: `npx prisma generate`
2. Run it again after every change to the schema.
3. On a server, in Docker or on Vercel, make it part of the build, for example with
   `"postinstall": "prisma generate"` in the scripts of `package.json`
