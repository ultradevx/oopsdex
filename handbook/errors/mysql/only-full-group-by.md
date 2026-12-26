---
title: A selected column is not part of GROUP BY (MySQL 1055)
match: 'ERROR 1055 \(42000\)'
example: 'ERROR 1055 (42000) at line 1: ''shop.orders.id'' isn''t in GROUP BY'
links: https://dev.mysql.com/doc/refman/8.4/en/group-by-handling.html
---

## Cause
`GROUP BY` makes one row per group, but a column you selected can have many values in a
group, so MySQL does not know which one to show.

## Fix
1. Say which value you want: `SELECT user_id, MAX(id) FROM orders GROUP BY user_id;`
2. Or add the column to the group: `GROUP BY user_id, id`
3. If any value is fine, MySQL has `ANY_VALUE(id)`. MariaDB does not.
4. Do not just switch the mode off, because the results can then be random.
