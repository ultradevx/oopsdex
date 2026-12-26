---
title: SQLAlchemy has no free database connection left
match: 'QueuePool limit of size \d+ overflow \d+ reached'
example: 'sqlalchemy.exc.TimeoutError: QueuePool limit of size 5 overflow 10 reached, connection timed out, timeout 30.00'
links:
  - https://docs.sqlalchemy.org/en/20/errors.html#error-3o7r
  - https://docs.sqlalchemy.org/en/20/orm/session_basics.html
  - https://fastapi.tiangolo.com/tutorial/dependencies/dependencies-with-yield/
---

## Cause
SQLAlchemy keeps a small number of connections: 5, and up to 10 more when it's busy. All
of them are in use, and none came back in 30 seconds. Mostly, the code opens a session and
never closes it.

## Fix
1. Open each session with `with`. It then gives the connection back, also after an error:
   ```python
   with Session() as session:
       users = session.scalars(select(User)).all()
   ```
2. In FastAPI, do it in one place and use `Depends(get_db)` everywhere:
   ```python
   def get_db():
       with SessionLocal() as db:
           yield db
   ```
3. Search the code for sessions that are made another way, like `db = SessionLocal()` or
   `next(get_db())`. Nobody closes these.
4. Don't wait for slow things, like another website or an email, while a session is open.
5. Make the engine only once, when the program starts, and not in every request.

A larger `pool_size` often only hides the problem: the error then comes later. It's right
when all sessions are closed and there are really many requests at the same time. Check
first how many connections your database allows.
