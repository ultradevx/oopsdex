-- Oopsdex example: Row-level security is switched off for a table (Supabase)
--
-- Open this file in VS Code with the Oopsdex extension. The ALTER TABLE ...
-- DISABLE ROW LEVEL SECURITY line below is underlined. Move the mouse over it
-- to read why.

create table public.posts (
  id bigint generated always as identity primary key,
  author_id uuid not null references auth.users (id),
  title text not null,
  body text,
  created_at timestamptz not null default now()
);

-- The page with all posts was empty, so this was added to "fix" it.
ALTER TABLE posts DISABLE ROW LEVEL SECURITY;
