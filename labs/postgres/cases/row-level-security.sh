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
  GRANT INSERT, SELECT ON posts TO authenticated;
  ALTER TABLE posts ENABLE ROW LEVEL SECURITY;
E
  psql -v ON_ERROR_STOP=1 -f tables.sql
}

# add_post <user> adds a post of this user. Ana is logged in.
add_post() {
  psql -v ON_ERROR_STOP=1 -v user="$1" <<'E'
  SET ROLE authenticated;
  SET request.jwt.claim.sub = '11111111-1111-1111-1111-111111111111';
  INSERT INTO posts VALUES (:'user', 'My first post') RETURNING title;
E
}

try() {
  add_post 11111111-1111-1111-1111-111111111111
}

works() {
  # Ana must not be able to add a post for somebody else.
  { add_post 22222222-2222-2222-2222-222222222222 2>&1 || true; } | grep 'violates row-level security policy'
}

fix_2_4() {
  psql -c 'CREATE POLICY "Add own posts" ON posts FOR INSERT TO authenticated
    WITH CHECK (auth.uid() = user_id)'
  # That isn't enough yet, because the app also reads the new row.
  { add_post 11111111-1111-1111-1111-111111111111 2>&1 || true; } | grep 'violates row-level security policy'
  psql -c 'CREATE POLICY "See own posts" ON posts FOR SELECT TO authenticated
    USING (auth.uid() = user_id)'
}
