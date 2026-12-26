---
title: Python connection refused by the server
match: '\bConnectionRefusedError: \[(?:Errno (?:111|61)|WinError 10061)\]'
example:
  - 'ConnectionRefusedError: [Errno 111] Connection refused'
  - 'ConnectionRefusedError: [WinError 10061] No connection could be made'
links:
  - https://docs.python.org/3/library/exceptions.html#ConnectionRefusedError
---

## Cause
No program is listening at that address and port. The server isn't running, or the host
or port is wrong. Inside Docker, `localhost` means the container itself.

## Fix
1. Start the server or database that your code connects to, and check that it stays
   running.
2. Compare the host and port in your code with the ones the server shows when it starts.
3. In Docker Compose, use the name of the service as the host, such as `db`, not
   `localhost`.
4. If the server needs a moment to start, wait and try again.
