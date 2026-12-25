---
title: This Redis key holds another kind of value
match: 'WRONGTYPE Operation against a key holding the wrong kind of value'
example:
  - '(error) WRONGTYPE Operation against a key holding the wrong kind of value'
  - 'ReplyError: WRONGTYPE Operation against a key holding the wrong kind of value'
links:
  - https://redis.io/docs/latest/commands/type/
  - https://redis.io/docs/latest/develop/data-types/
---

## Cause
Each key in Redis has one type, like string, list, set or hash. The command is for another
type, for example `LPUSH` (a list) on a key that holds a string.

## Fix
1. See what the key really is: `TYPE mykey`
2. Use the command for that type:
   - string: `GET mykey`
   - list: `LRANGE mykey 0 -1`
   - hash: `HGETALL mykey`
   - set: `SMEMBERS mykey`
   - zset: `ZRANGE mykey 0 -1`
3. If two parts of the app use the same name, give each its own prefix, like `cart:42` and
   `session:42`.
4. If an older version of the app saved it in another way, move the old value to the side:
   `RENAME mykey mykey:old`
   Delete it with `DEL` only when you are sure that nobody needs it.
