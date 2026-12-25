---
title: MySQL refused the user name or password (1045)
match:
  - 'ERROR 1045 \(28000\): Access denied for user'
  - 'Error: (\(1045, ")?Access denied for user '''
example:
  - 'ERROR 1045 (28000): Access denied for user ''shop''@''localhost'' (using password: YES)'
  - 'Error: Access denied for user ''shop''@''localhost'' (using password: YES)'
  - 'pymysql.err.OperationalError: (1045, "Access denied for user ''shop''@''localhost'' (using password: YES)")'
links: https://dev.mysql.com/doc/refman/8.4/en/problems-connecting.html
---

## Cause
The user name, the password or the host you connect from does not match an account.

## Fix
1. `using password: NO` means no password was sent. Add `-p` to the command, or set it
   in your app's settings.
2. `using password: YES` means the password or the user is wrong. Check both.
3. `'shop'@'localhost'` and `'shop'@'%'` are two different accounts. Create the one that
   matches the host in the message.
