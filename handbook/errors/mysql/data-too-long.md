---
title: This text is too long for the column
match: 'Data too long for column '''
example:
  - 'ERROR 1406 (22001): Data too long for column ''name'' at row 1'
  - 'SQLSTATE[22001]: String data, right truncated: 1406 Data too long for column ''name'' at row 1'
links:
  - https://dev.mysql.com/doc/refman/8.4/en/char.html
  - https://dev.mysql.com/doc/refman/8.4/en/alter-table.html
---

## Cause
The column in the message only has room for a certain length, and the new value is longer.
MySQL then saves nothing, so that no text is cut off.

## Fix
1. See how much room there is: `SHOW CREATE TABLE users;`
   `varchar(50)` means 50 characters. `text` has room for 65,535 bytes.
2. Look at the value. Is it really meant for this column? Two values in the wrong order,
   or a whole error page instead of a name, are common reasons.
3. If the text may be this long, make the column bigger:
   `ALTER TABLE users MODIFY name varchar(255) NOT NULL;`
   Write `NOT NULL` and `DEFAULT` again if the column had them. Otherwise they are gone.
   In Laravel, Rails or Django, do it in a migration.
4. If it may not, check the length before you save, and tell the user.
5. A hash of a password needs `varchar(255)`. For long texts, use `text` or `mediumtext`.

Don't switch off the strict mode (`sql_mode`). MySQL then cuts the text off without an
error, and the rest is lost.
