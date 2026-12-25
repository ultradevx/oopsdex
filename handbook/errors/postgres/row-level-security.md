---
title: A PostgreSQL rule doesn't allow this row
match: 'new row violates row-level security policy'
example: 'ERROR:  new row violates row-level security policy for table "posts"'
links:
  - https://www.postgresql.org/docs/current/ddl-rowsecurity.html
  - https://supabase.com/docs/guides/database/postgres/row-level-security
---

## Cause
The table is protected with row-level security, which Supabase uses a lot. A policy must
allow each change, and none allows this one.

## Fix
1. See which policies the table has:
   `SELECT policyname, cmd, qual, with_check FROM pg_policies WHERE tablename = 'posts';`
2. If there is none for `INSERT`, add one. In Supabase, so people can only add own posts:
   ```sql
   CREATE POLICY "Add own posts" ON posts FOR INSERT TO authenticated
   WITH CHECK (auth.uid() = user_id);
   ```
3. If there is one, check what you send. Is the user logged in, and is `user_id` their ID?
4. If you also read the new row, like with `.insert(...).select()` or `RETURNING`, you
   need a policy for `SELECT` too.

Don't switch the protection off, and don't use `WITH CHECK (true)` just to make it work.
In Supabase, then everybody with the public key of your app could write to the table. The
`service_role` key ignores all policies, so it must never be in the browser.
