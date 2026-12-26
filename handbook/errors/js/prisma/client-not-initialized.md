---
title: The Prisma client was not generated yet
match:
  - '@prisma/client did not initialize yet'
  - 'Cannot find module ''\.prisma/client/default'''
example:
  - '@prisma/client did not initialize yet. Please run "prisma generate" and try to import it again.'
  - 'Error: Cannot find module ''.prisma/client/default'''
links: https://www.prisma.io/docs/orm/prisma-client/setup-and-configuration/generating-prisma-client
---

## Cause
Prisma writes its client code from your `schema.prisma`, and that has not happened yet.

## Fix
1. Generate the client: `npx prisma generate`
2. Run it again after every change to the schema.
3. On a server, in Docker or on Vercel, make it part of the build, for example with
   `"postinstall": "prisma generate"` in the scripts of `package.json`
4. If it says that `prisma generate` isn't available in Prisma 8, the `prisma` command is
   newer than `@prisma/client`. Install the same main version, then generate again:
   `npm install --save-dev prisma@7`
