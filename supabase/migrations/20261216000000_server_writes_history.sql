-- Only the API writes messages and simulation runs. Anyone can reach the database's REST API with
-- the public key and their own session, so letting users insert here would skip the API's limits,
-- let them forge assistant replies, and pad the history that every AI reply pays to read.

drop policy "messages: idea owner can add" on public.messages;
drop policy "simulation_runs: idea owner can add" on public.simulation_runs;
revoke insert on public.messages, public.simulation_runs from authenticated;
