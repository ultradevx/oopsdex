---
title: Which ports are open?
asks:
  - 'show open ports'
  - 'what uses port 3000'
  - 'port is already in use'
  - 'kill the program on a port'
  - 'who listens on port 8080'
do: open-ports
page: errors/
---
## Answer
The Oopsdex app has a page for it: each port, its program, and who can reach it. You can also stop your own program there.

In the terminal, `netstat -ano` on Windows or `lsof -i :3000` on Linux and macOS shows who uses a port.

## In the app
The page Ports shows each one, its program, and who can reach it. You can also stop a program of yours there, and I ask you before it ends.
