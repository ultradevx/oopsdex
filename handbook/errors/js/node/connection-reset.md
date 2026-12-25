---
title: The other side closed the connection
match:
  - 'read ECONNRESET'
  - 'Error: socket hang up'
example:
  - 'Error: read ECONNRESET'
  - 'Error: socket hang up'
links:
  - https://nodejs.org/api/errors.html#common-system-errors
  - https://nodejs.org/api/net.html#class-netsocket
---

## Cause
Your program was connected to a server, and the connection was closed in the middle. The
server may have crashed or started again, a proxy or firewall stopped it, or the
connection was open for too long without use.

## Fix
1. If the server is your own, read its log at this time. It has often crashed on exactly
   this request.
2. Check the address. If you use `http://` for a port that wants `https://`, the server
   closes the connection.
3. If it happens only sometimes, wait a moment and try again:
   ```js
   async function load(url, tries = 3) {
     try {
       return await fetch(url);
     } catch (error) {
       if (tries === 1) throw error;
       await new Promise((resolve) => setTimeout(resolve, 500));
       return load(url, tries - 1);
     }
   }
   ```
   Do this only for requests that may run twice, like reading. The server may have done
   the work already, and nobody wants to pay twice.
4. For a database, use a pool instead of one connection that stays open forever. The pool
   opens a new one when it's needed.
5. If this error stops your whole program, a connection has no function for errors:
   `socket.on("error", (error) => console.error(error));`
