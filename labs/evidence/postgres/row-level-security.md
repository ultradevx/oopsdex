# A PostgreSQL rule doesn't allow this row

Tested on 2026-12-25 with PostgreSQL 19.0.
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
GRANT INSERT ON posts TO authenticated;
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

## 4. Apply the fix
````sh
psql -c "SELECT policyname, cmd, qual, with_check FROM pg_policies WHERE tablename = 'posts'"
psql -c 'CREATE POLICY "Add own posts" ON posts FOR INSERT TO authenticated
  WITH CHECK (auth.uid() = user_id)'
# Ana must not be able to add a post for somebody else.
if add_post 22222222-2222-2222-2222-222222222222; then return 1; fi
````

## 5. Run it again
The error is gone:
````text
SET
SET
INSERT 0 1
````
