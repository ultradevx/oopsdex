---
title: Redis needs a password
match: 'NOAUTH Authentication required'
example:
  - '(error) NOAUTH Authentication required.'
  - 'ReplyError: NOAUTH Authentication required.'
links:
  - https://redis.io/docs/latest/operate/oss_and_stack/management/security/
  - https://redis.io/docs/latest/develop/tools/cli/
---

## Cause
The Redis server has a password, but your app or `redis-cli` didn't send one. With a wrong
password, the message would be `WRONGPASS`.

## Fix
1. In your app, put the password into the address: `redis://default:password@host:6379`
   `default` is the normal user. If the password contains characters like `@`, `/` or `#`,
   encode them. `@` becomes `%40`.
2. Many frameworks have their own setting, like `REDIS_PASSWORD` in the `.env` of Laravel.
   Restart the app after the change.
3. In `redis-cli`, connect first and then type `AUTH password`. This way, the password
   isn't saved in the history of your terminal.
4. If you don't know the password, look for `requirepass` in `redis.conf` or in your
   `docker-compose.yml`. With a hosted Redis, it's on the page of the database.

Don't remove the password to fix this. Anybody who reaches the server could read and
delete everything.
