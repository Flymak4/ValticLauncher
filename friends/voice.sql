-- Valtic Voice: proximity voice between Valtic Launcher players on the same server
create table if not exists public.voice_pos (
  user_id uuid primary key references public.profiles(id) on delete cascade,
  server text not null check (char_length(server) <= 120),
  dim text default '',
  x double precision default 0, y double precision default 0, z double precision default 0,
  yaw real default 0,
  updated_at timestamptz default now()
);
create index if not exists voice_pos_server on public.voice_pos (server, updated_at);
alter table public.voice_pos enable row level security;

create or replace function public.my_voice_server() returns text
language sql stable security definer set search_path = public as $$
  select server from public.voice_pos where user_id = auth.uid() $$;

drop policy if exists vp_sel on public.voice_pos;
create policy vp_sel on public.voice_pos for select to authenticated using (server = public.my_voice_server());
drop policy if exists vp_ins on public.voice_pos;
create policy vp_ins on public.voice_pos for insert to authenticated with check (user_id = auth.uid());
drop policy if exists vp_upd on public.voice_pos;
create policy vp_upd on public.voice_pos for update to authenticated using (user_id = auth.uid()) with check (user_id = auth.uid());
drop policy if exists vp_del on public.voice_pos;
create policy vp_del on public.voice_pos for delete to authenticated using (user_id = auth.uid());
grant select, insert, update, delete on public.voice_pos to authenticated;

-- signalling for voice: players on the same server (seen in the last 30 s) may connect
create or replace function public.can_call(x uuid, y uuid, r text) returns boolean
language sql stable security definer set search_path = public as $$
  select public.is_friend(x, y) or (
    r like 'g:%' and public.is_member(substr(r, 3)::uuid, x) and public.is_member(substr(r, 3)::uuid, y)) or (
    r like 'pv:%' and exists (select 1 from public.voice_pos a join public.voice_pos b on a.server = b.server
      where a.user_id = can_call.x and b.user_id = can_call.y and ('pv:' || a.server) like r || '%'
        and a.updated_at > now() - interval '30 seconds' and b.updated_at > now() - interval '30 seconds'));
$$;
