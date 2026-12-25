entry=postgres/row-level-security

cause() {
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
}

# add_post <user> adds a post of this user. Ana is logged in.
add_post() {
  psql -v ON_ERROR_STOP=1 -v user="$1" <<'E'
  SET ROLE authenticated;
  SET request.jwt.claim.sub = '11111111-1111-1111-1111-111111111111';
  INSERT INTO posts VALUES (:'user', 'My first post');
E
}

try() {
  add_post 11111111-1111-1111-1111-111111111111
}

fix() {
  psql -c "SELECT policyname, cmd, qual, with_check FROM pg_policies WHERE tablename = 'posts'"
  psql -c 'CREATE POLICY "Add own posts" ON posts FOR INSERT TO authenticated
    WITH CHECK (auth.uid() = user_id)'
  # Ana must not be able to add a post for somebody else.
  if add_post 22222222-2222-2222-2222-222222222222; then return 1; fi
}
