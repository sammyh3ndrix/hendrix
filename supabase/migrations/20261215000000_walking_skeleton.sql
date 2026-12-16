-- Walking skeleton: chat messages, simulation runs and AI turns.
-- Messages and runs belong to an idea, so access follows the idea's owner.

create table public.messages (
  id          uuid primary key default gen_random_uuid(),
  seq         bigint generated always as identity, -- stable order within an idea
  idea_id     uuid not null references public.ideas (id) on delete cascade,
  role        text not null check (role in ('user', 'assistant')),
  content     text not null check (char_length(content) between 1 and 40000),
  created_at  timestamptz not null default now()
);
create index messages_idea_seq_idx on public.messages (idea_id, seq);

-- Everything needed to reproduce a result: assumptions, seed and engine version.
create table public.simulation_runs (
  id              uuid primary key default gen_random_uuid(),
  seq             bigint generated always as identity,
  idea_id         uuid not null references public.ideas (id) on delete cascade,
  assumptions     jsonb not null,
  seed            bigint not null,
  engine_version  text not null,
  result          jsonb not null,
  created_at      timestamptz not null default now()
);
create index simulation_runs_idea_seq_idx on public.simulation_runs (idea_id, seq desc);

-- One row per AI reply: limits and cost tracking. Written only by the server, and kept
-- when an idea is deleted, so deleting an idea can't reset someone's allowance.
create table public.ai_turns (
  id                 uuid primary key default gen_random_uuid(),
  owner_id           uuid not null references auth.users (id) on delete cascade,
  idea_id            uuid references public.ideas (id) on delete set null,
  model              text not null,
  status             text not null default 'running' check (status in ('running', 'done', 'failed')),
  input_tokens       bigint not null default 0,
  output_tokens      bigint not null default 0,
  cache_read_tokens  bigint not null default 0,
  created_at         timestamptz not null default now(),
  finished_at        timestamptz
);
create index ai_turns_owner_created_idx on public.ai_turns (owner_id, created_at);
create index ai_turns_idea_id_idx on public.ai_turns (idea_id);

alter table public.messages enable row level security;
alter table public.simulation_runs enable row level security;
alter table public.ai_turns enable row level security;

create policy "messages: idea owner can read"
  on public.messages for select to authenticated
  using (exists (select 1 from public.ideas i
                 where i.id = idea_id and i.owner_id = (select auth.uid())));

create policy "messages: idea owner can add"
  on public.messages for insert to authenticated
  with check (exists (select 1 from public.ideas i
                      where i.id = idea_id and i.owner_id = (select auth.uid())));

create policy "simulation_runs: idea owner can read"
  on public.simulation_runs for select to authenticated
  using (exists (select 1 from public.ideas i
                 where i.id = idea_id and i.owner_id = (select auth.uid())));

create policy "simulation_runs: idea owner can add"
  on public.simulation_runs for insert to authenticated
  with check (exists (select 1 from public.ideas i
                      where i.id = idea_id and i.owner_id = (select auth.uid())));

create policy "ai_turns: owner can read"
  on public.ai_turns for select to authenticated
  using ((select auth.uid()) = owner_id);

-- Grant only what each table needs. History is append-only for users.
revoke all on public.messages, public.simulation_runs, public.ai_turns from anon, authenticated;
grant select, insert on public.messages, public.simulation_runs to authenticated;
grant select on public.ai_turns to authenticated;
