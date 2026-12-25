---
title: A foreign key stops the change (MySQL)
match: 'a foreign key constraint fails'
example:
  - 'ERROR 1452 (23000) at line 1: Cannot add or update a child row: a foreign key constraint fails (`shop`.`orders`, CONSTRAINT `fk_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`))'
  - 'SQLSTATE[23000]: Integrity constraint violation: 1451 Cannot delete or update a parent row: a foreign key constraint fails (`shop`.`orders`, CONSTRAINT `fk_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`))'
links: https://dev.mysql.com/doc/refman/8.4/en/create-table-foreign-keys.html
---

## Cause
One table points to a row in another. 1452 means that row does not exist. 1451 means you
want to delete a row that others still point to.

## Fix
1. The end of the message names the column and the table it points to.
2. For 1452, add the missing row first, or use an id that exists.
3. For 1451, delete the rows that point to it first.
4. If they should go together, define the key with `ON DELETE CASCADE`
