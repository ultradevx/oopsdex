---
title: MySQL could not read your SQL (1064)
match: 'You have an error in your SQL syntax'
example:
  - 'ERROR 1064 (42000) at line 2: You have an error in your SQL syntax; check the manual that corresponds to your MariaDB server version for the right syntax to use near ''order from t'' at line 1'
  - 'SQLSTATE[42000]: Syntax error or access violation: 1064 You have an error in your SQL syntax; check the manual that corresponds to your MySQL server version for the right syntax to use near ''order from orders'' at line 1'
links: https://dev.mysql.com/doc/refman/8.4/en/keywords.html
---

## Cause
The statement has a mistake. It is at, or just before, the text after `near`.

## Fix
1. Look at the text after `near` in the message.
2. Check for a missing comma or bracket just before it.
3. A column named like a reserved word, such as `order`, needs a
   backtick right before and right after it.
