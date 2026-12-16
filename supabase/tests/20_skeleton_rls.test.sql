-- Messages, runs and AI turns: owners only, append-only, and nobody can touch their own usage log.
begin;
create extension if not exists pgtap with schema extensions;
select plan(13);

insert into auth.users (id, email) values
  ('00000000-0000-0000-0000-00000000000a', 'a@test.local'),
  ('00000000-0000-0000-0000-00000000000b', 'b@test.local');
insert into public.ideas (id, owner_id, title) values
  ('10000000-0000-0000-0000-00000000000a', '00000000-0000-0000-0000-00000000000a', 'A idea'),
  ('10000000-0000-0000-0000-00000000000b', '00000000-0000-0000-0000-00000000000b', 'B idea');
insert into public.messages (idea_id, role, content) values
  ('10000000-0000-0000-0000-00000000000a', 'user', 'A says'),
  ('10000000-0000-0000-0000-00000000000b', 'user', 'B says');
insert into public.simulation_runs (idea_id, assumptions, seed, engine_version, result) values
  ('10000000-0000-0000-0000-00000000000a', '{"who":"a"}', 1, 't', '{}'),
  ('10000000-0000-0000-0000-00000000000b', '{"who":"b"}', 1, 't', '{}');
insert into public.ai_turns (owner_id, idea_id, model) values
  ('00000000-0000-0000-0000-00000000000a', '10000000-0000-0000-0000-00000000000a', 'model-a'),
  ('00000000-0000-0000-0000-00000000000b', '10000000-0000-0000-0000-00000000000b', 'model-b');

set local role authenticated;
select set_config('request.jwt.claims', '{"sub":"00000000-0000-0000-0000-00000000000a","role":"authenticated"}', true);

select results_eq('select content from public.messages', $$ values ('A says'::text) $$,
  'A reads only their own messages');
select results_eq($$ select assumptions->>'who' from public.simulation_runs $$, $$ values ('a'::text) $$,
  'A reads only their own runs');
select results_eq('select model from public.ai_turns', $$ values ('model-a'::text) $$,
  'A reads only their own AI turns');

select throws_ok(
  $$ insert into public.messages (idea_id, role, content)
     values ('10000000-0000-0000-0000-00000000000a', 'assistant', 'forged') $$,
  '42501', null, 'only the API adds messages, even to your own idea');
select throws_ok(
  $$ insert into public.messages (idea_id, role, content)
     values ('10000000-0000-0000-0000-00000000000b', 'user', 'planted') $$,
  '42501', null, 'A cannot add a message to B''s idea');
select throws_ok(
  $$ insert into public.simulation_runs (idea_id, assumptions, seed, engine_version, result)
     values ('10000000-0000-0000-0000-00000000000a', '{}', 1, 't', '{}') $$,
  '42501', null, 'only the API adds runs, even to your own idea');

select throws_ok($$ update public.messages set content = 'rewritten' $$, '42501', null, 'messages cannot be edited');
select throws_ok('delete from public.messages', '42501', null, 'messages cannot be deleted one by one');
select throws_ok($$ insert into public.ai_turns (owner_id, model)
                    values ('00000000-0000-0000-0000-00000000000a', 'x') $$,
  '42501', null, 'users cannot write AI turns');
select throws_ok('delete from public.ai_turns', '42501', null, 'users cannot clear their usage');

-- Deleting an idea removes its messages but not the usage log.
delete from public.ideas where id = '10000000-0000-0000-0000-00000000000a';
select is((select count(*)::int from public.messages), 0, 'deleting an idea deletes its messages');
select is((select count(*)::int from public.ai_turns), 1, 'deleting an idea keeps its AI turns');

reset role;
set local role anon;
select throws_ok('select * from public.messages', '42501', null, 'anon has no access to messages');

select * from finish();
rollback;
