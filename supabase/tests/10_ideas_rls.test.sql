-- Proves user A can't see, change or delete user B's ideas, and anon sees nothing.
begin;
create extension if not exists pgtap with schema extensions;
select plan(8);

insert into auth.users (id, email) values
  ('00000000-0000-0000-0000-00000000000a', 'a@test.local'),
  ('00000000-0000-0000-0000-00000000000b', 'b@test.local');

insert into public.ideas (id, owner_id, title) values
  ('10000000-0000-0000-0000-00000000000a', '00000000-0000-0000-0000-00000000000a', 'A idea'),
  ('10000000-0000-0000-0000-00000000000b', '00000000-0000-0000-0000-00000000000b', 'B idea');

-- Act as user A.
set local role authenticated;
select set_config('request.jwt.claims', '{"sub":"00000000-0000-0000-0000-00000000000a","role":"authenticated"}', true);

select results_eq(
  'select title from public.ideas',
  $$ values ('A idea'::text) $$,
  'A sees only their own idea'
);

select lives_ok(
  $$ insert into public.ideas (title) values ('A second') $$,
  'A can create an idea (owner defaults to A)'
);

select throws_ok(
  $$ insert into public.ideas (owner_id, title)
     values ('00000000-0000-0000-0000-00000000000b', 'planted') $$,
  '42501', null,
  'A cannot create an idea owned by B'
);

update public.ideas set title = 'hacked' where id = '10000000-0000-0000-0000-00000000000b';
delete from public.ideas where id = '10000000-0000-0000-0000-00000000000b';

select is(
  (select count(*)::int from public.ideas where title = 'hacked'),
  0,
  'A cannot rename B''s idea'
);

-- Check B's row survived, as B.
select set_config('request.jwt.claims', '{"sub":"00000000-0000-0000-0000-00000000000b","role":"authenticated"}', true);

select results_eq(
  'select title from public.ideas',
  $$ values ('B idea'::text) $$,
  'B''s idea is intact and B sees only it'
);

select throws_ok(
  $$ update public.ideas set owner_id = '00000000-0000-0000-0000-00000000000a'
     where id = '10000000-0000-0000-0000-00000000000b' $$,
  '42501', null,
  'B cannot hand an idea to someone else'
);

-- Anonymous (not signed in) sees nothing and can't write.
reset role;
set local role anon;
select set_config('request.jwt.claims', '{"role":"anon"}', true);

select throws_ok(
  'select * from public.ideas',
  '42501', null,
  'anon has no access to ideas'
);

select throws_ok(
  $$ insert into public.ideas (title) values ('x') $$,
  '42501', null,
  'anon cannot create ideas'
);

select * from finish();
rollback;
