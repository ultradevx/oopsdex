---
title: Deno doesn't allow this program to use the network
match: 'Requires net access to "'
example:
  - 'error: Uncaught (in promise) NotCapable: Requires net access to "example.com:443", run again with the --allow-net flag'
  - 'error: Uncaught (in promise) PermissionDenied: Requires net access to "example.com:443", run again with the --allow-net flag'
links: https://docs.deno.com/runtime/fundamentals/security/
---

## Cause
A program in Deno can't use the network until you allow it. The message has the address
that it wants to reach, or the port that it wants to open as a server.

## Fix
1. Allow only the address in the message:
   `deno run --allow-net=example.com main.ts`
   Several addresses need a comma: `--allow-net=example.com,localhost:5432`
2. For a server, allow its port: `deno run --allow-net=:8000 main.ts`
3. The flag must stand before the name of the file. After it, Deno gives the flag to your
   program and still blocks the network.
4. To not type it each time, write a task into `deno.json`, and start it with
   `deno task dev`:
   ```json
   {
     "tasks": {
       "dev": "deno run --allow-net=example.com main.ts"
     }
   }
   ```

Don't use `-A` for code that you don't trust. It allows everything: your files, the
network, and starting other programs.
