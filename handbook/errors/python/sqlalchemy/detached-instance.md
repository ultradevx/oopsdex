---
title: SQLAlchemy object used after its session closed
match: 'DetachedInstanceError: (?:Parent )?[Ii]nstance <[^>]+> is not bound to a Session'
example: 'sqlalchemy.orm.exc.DetachedInstanceError: Parent instance <User at 0x7f3a> is not bound to a Session; lazy load operation of attribute ''orders'' cannot proceed'
links: https://docs.sqlalchemy.org/en/20/errors.html#error-bhk3
---

## Cause
The session is closed, and then the code reads something that wasn't loaded yet, such as a
relationship, or a value that `commit()` marked as old.

## Fix
1. Read what you need before the `with Session(...)` block ends.
2. Load the relationship with the query:
   `select(User).options(selectinload(User.orders))`
3. To keep values after `commit()`: `Session(engine, expire_on_commit=False)`
