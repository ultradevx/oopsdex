# The port is already used by another program

Tested on 2026-12-30 with Node.js 26.15.1, npm 11.21.3, express 5.3.0, react 19.3.1, react-dom 19.3.1, @electric-sql/pglite 0.6.4, webpack 5.114.5, z3-solver 5.5.0, typescript 7.1.2.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
# An earlier run of the shop that is still open.
node server.js >/dev/null 2>&1 &
echo $! >"$APP/../earlier.pid"
page / --retry 10 --retry-connrefused
echo 'npm start' >start.sh
````

## 2. Run the app
````sh
# Stop after 5 seconds. A shop that is still open then has started well.
timeout 5 bash start.sh || [ $? -eq 124 ]
````

It fails with the real error:
````text
> app@1.0.0 start
> node server.js
file:///app/server.js:7
  if (error) throw error;
             ^
Error: listen EADDRINUSE: address already in use 0.0.0.0:17502
    at Server.setupListenHandle [as _listen2] (node:net:2392:16)
    at listenInCluster (node:net:2506:12)
    at Server.listen (node:net:2631:7)
    at app.listen (/app/node_modules/express/lib/application.js:605:24)
    at file:///app/server.js:6:5
    at #evaluateSync (node:internal/modules/esm/module_job:702:24)
    at ModuleJobSync.runSync (node:internal/modules/esm/module_job:717:43)
    at node:internal/modules/esm/loader:383:11
    at TracingChannel.traceSync (node:diagnostics_channel:557:14)
    at ModuleLoader.importForEntryPoint (node:internal/modules/esm/loader:372:21) {
  code: 'EADDRINUSE',
  errno: -98,
  syscall: 'listen',
  address: '0.0.0.0',
  port: 17502
}
Node.js v26.15.1
````

## 3. What Oopsdex says
````text
❌ The port is already used by another program
   EADDRINUSE: address already in use 0.0.0.0:17502
````

## 4. Steps 1 and 2 of the fix

> 1. Find the program (here for port 3000):
>    - macOS and Linux: `lsof -i :3000`
>    - Windows: `netstat -ano | findstr :3000`

> 2. Stop it, using the process ID (PID) from step 1:
>    - macOS and Linux: `kill PID`
>    - Windows: `taskkill /PID PID /F`

````sh
lsof -i ":$PORT"
kill "$(lsof -t -i ":$PORT")"
rm "$APP/../earlier.pid"
````

Ran with Node.js 26.15.1, npm 11.21.3, express 5.3.0.
The error is gone:
````text
> app@1.0.0 start
> node server.js
The shop is open on port 17502
````

## 5. Step 3 of the fix

> 3. Or use another port. Many apps read it from `PORT`: `PORT=3001 npm start`

````sh
echo "PORT=$((PORT + 1)) npm start" >start.sh
````

Ran with Node.js 26.15.1, npm 11.21.3, express 5.3.0.
The error is gone:
````text
> app@1.0.0 start
> node server.js
The shop is open on port 17503
````
