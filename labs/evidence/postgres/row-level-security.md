# A PostgreSQL rule doesn't allow this row

Tested on 2026-12-30 with PostgreSQL 19.0.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
start_postgres
# The role and the function auth.uid() are like in Supabase.
write tables.sql <<'E'
CREATE ROLE authenticated;
CREATE SCHEMA auth;
CREATE FUNCTION auth.uid() RETURNS uuid STABLE LANGUAGE sql
  AS $$ SELECT current_setting('request.jwt.claim.sub')::uuid $$;
GRANT USAGE ON SCHEMA auth TO authenticated;
CREATE TABLE posts (user_id uuid, title text);
GRANT INSERT, SELECT ON posts TO authenticated;
ALTER TABLE posts ENABLE ROW LEVEL SECURITY;
E
psql -v ON_ERROR_STOP=1 -f tables.sql
````

## 2. Run the app
````sh
add_post 11111111-1111-1111-1111-111111111111
````

It fails with the real error:
````text
SET
SET
ERROR:  new row violates row-level security policy for table "posts"
````

## 3. What Oopsdex says
````text
❌ A PostgreSQL rule doesn't allow this row
   new row violates row-level security policy for table "posts"
````

## 4. Steps 2 and 4 of the fix

> 2. If there is none for `INSERT`, add one. In Supabase, so people can only add own posts:
>    ```sql
>    CREATE POLICY "Add own posts" ON posts FOR INSERT TO authenticated
>    WITH CHECK (auth.uid() = user_id);
>    ```

> 4. If you also read the new row, like with `.insert(...).select()` or `RETURNING`, you
>    need a policy for `SELECT` too.

````sh
psql -c 'CREATE POLICY "Add own posts" ON posts FOR INSERT TO authenticated
  WITH CHECK (auth.uid() = user_id)'
# That isn't enough yet, because the app also reads the new row.
{ add_post 11111111-1111-1111-1111-111111111111 2>&1 || true; } | grep 'violates row-level security policy'
psql -c 'CREATE POLICY "See own posts" ON posts FOR SELECT TO authenticated
  USING (auth.uid() = user_id)'
````

Ran with PostgreSQL 19.0.
The error is gone:
````text
SET
SET
     title     
---------------
 My first post
(1 row)
INSERT 0 1
````
