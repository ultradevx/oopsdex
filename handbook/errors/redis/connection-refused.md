---
title: Nothing answers at the address of Redis
match:
  - 'redis\.exceptions\.ConnectionError: Error (?:111|61|10061) connecting to '
  - 'Could not connect to Redis at \S+: Connection refused'
example:
  - 'redis.exceptions.ConnectionError: Error 111 connecting to localhost:6379. Connection refused.'
  - 'Could not connect to Redis at 127.0.0.1:6379: Connection refused'
links:
  - https://redis.io/docs/latest/operate/oss_and_stack/install/
  - https://redis.io/docs/latest/operate/oss_and_stack/management/security/
---

## Cause
Your program reached the computer in the message, but no Redis listens on this port.
Mostly Redis isn't running, or the address is wrong.

## Fix
1. Ask Redis: `redis-cli ping`
   If it's fine, it answers `PONG`.
2. If not, start it:
   - Ubuntu and Debian: `sudo systemctl start redis-server`
   - Mac: `brew services start redis`
   - Docker: `docker run -d -p 127.0.0.1:6379:6379 redis`
3. If your program runs in Docker too, `localhost` is its own container. Use the name of
   the service from `compose.yaml`, like `redis`.
4. If Redis is on another computer, check the host and the port in your settings.
5. If it stops again and again, read why: `sudo journalctl -u redis-server -n 50`
   Often the memory is full.

Don't open Redis to the whole internet with `bind 0.0.0.0` to fix this. Without a
password, anybody can read and delete everything in it.
