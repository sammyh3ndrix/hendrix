-- Hendrix foundation migration.
-- Rule from day one: every table in `public` has RLS on and explicit policies.
-- CI fails if any table doesn't (supabase/tests/00_rls_everywhere.test.sql).

create extension if not exists vector with schema extensions;

-- Shared trigger: keep updated_at current.
create or replace function public.set_updated_at()
returns trigger
language plpgsql
set search_path = ''
as $$
begin
  new.updated_at := now();
  return new;
end;
$$;

-- Ideas: the first user-owned table. Branches, messages and canvas states will hang off it.
create table public.ideas (
  id          uuid primary key default gen_random_uuid(),
  owner_id    uuid not null default auth.uid() references auth.users (id) on delete cascade,
  title       text not null default 'Untitled idea' check (char_length(title) <= 200),
  created_at  timestamptz not null default now(),
  updated_at  timestamptz not null default now()
);

create index ideas_owner_id_idx on public.ideas (owner_id);

create trigger ideas_set_updated_at
  before update on public.ideas
  for each row execute function public.set_updated_at();

alter table public.ideas enable row level security;

-- `(select auth.uid())` is evaluated once per query instead of once per row.
create policy "ideas: owner can read"
  on public.ideas for select to authenticated
  using ((select auth.uid()) = owner_id);

create policy "ideas: owner can create"
  on public.ideas for insert to authenticated
  with check ((select auth.uid()) = owner_id);

create policy "ideas: owner can update"
  on public.ideas for update to authenticated
  using ((select auth.uid()) = owner_id)
  with check ((select auth.uid()) = owner_id);

create policy "ideas: owner can delete"
  on public.ideas for delete to authenticated
  using ((select auth.uid()) = owner_id);

-- Nothing for anon: guests sign in anonymously and get the `authenticated` role.
revoke all on public.ideas from anon;
