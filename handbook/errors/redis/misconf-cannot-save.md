---
title: Redis can't save its data to the disk
match: 'MISCONF Redis is configured to save RDB snapshots'
example: '(error) MISCONF Redis is configured to save RDB snapshots, but it''s currently unable to persist to disk.'
links: https://redis.io/docs/latest/operate/oss_and_stack/management/persistence/
---

## Cause
Redis regularly writes its data to a file, and the last try failed. It now refuses all
changes, so you don't lose data without knowing. Reading still works.

## Fix
1. Look for the reason in the log of Redis, for example with `docker logs my-redis` or in
   `/var/log/redis/`. It's in the lines before `Background saving error`.
2. **"No space left on device":** see how full the disk is with `df -h`, and make room.
3. **"Permission denied":** ask Redis for its folder with `redis-cli CONFIG GET dir`. The
   user that runs Redis must be able to write there:
   `sudo chown redis:redis /var/lib/redis`
4. **"Can't save in background: fork":** there isn't enough free memory. On Linux, this
   often helps: `sudo sysctl vm.overcommit_memory=1`
5. Then try it: `redis-cli BGSAVE`
   When it worked, Redis accepts changes again, without a restart.

Many websites say `stop-writes-on-bgsave-error no`. That only hides the problem: nothing
is saved, and after a restart the new data is gone.
