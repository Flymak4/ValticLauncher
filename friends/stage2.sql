-- Stage 2: groups helpers, calls signalling
alter table public.profiles add column if not exists call_room text default '';

create table if not exists public.call_signals (
  id bigint generated always as identity primary key,
  sender uuid not null references public.profiles(id) on delete cascade,
  recipient uuid not null references public.profiles(id) on delete cascade,
  room text not null check (char_length(room) <= 80),
  kind text not null check (kind in ('ring','join','offer','answer','ice','leave','decline')),
  payload text default '' check (char_length(payload) <= 20000),
  created_at timestamptz default now()
);
create index if not exists call_signals_rcpt on public.call_signals (recipient, id);
alter table public.call_signals enable row level security;

create or replace function public.can_call(x uuid, y uuid, r text) returns boolean
language sql stable security definer set search_path = public as $$
  select public.is_friend(x, y) or (
    r like 'g:%' and public.is_member(substr(r, 3)::uuid, x) and public.is_member(substr(r, 3)::uuid, y));
$$;

drop policy if exists cs_ins on public.call_signals;
create policy cs_ins on public.call_signals for insert to authenticated
  with check (sender = auth.uid() and public.can_call(auth.uid(), recipient, room));
drop policy if exists cs_sel on public.call_signals;
create policy cs_sel on public.call_signals for select to authenticated using (recipient = auth.uid() or sender = auth.uid());
drop policy if exists cs_del on public.call_signals;
create policy cs_del on public.call_signals for delete to authenticated using (recipient = auth.uid() or sender = auth.uid());
grant select, insert, delete on public.call_signals to authenticated;
grant all on public.call_signals to service_role;

-- create a group with members in one go (members must be friends)
create or replace function public.create_group(gname text, members uuid[]) returns uuid
language plpgsql security definer set search_path = public as $$
declare g uuid; m uuid;
begin
  if auth.uid() is null then raise exception 'not signed in'; end if;
  insert into groups (name, owner) values (left(trim(gname), 40), auth.uid()) returning id into g;
  insert into group_members values (g, auth.uid());
  foreach m in array coalesce(members, '{}') loop
    if public.is_friend(auth.uid(), m) then
      insert into group_members values (g, m) on conflict do nothing;
    end if;
  end loop;
  return g;
end $$;
revoke all on function public.create_group(text, uuid[]) from public;
grant execute on function public.create_group(text, uuid[]) to authenticated;

-- members can see each other's profiles already; they also need to see the group row
drop policy if exists g_sel on public.groups;
create policy g_sel on public.groups for select to authenticated using (public.is_member(id, auth.uid()) or owner = auth.uid());

-- old signals clean themselves up
create or replace function public.cleanup_signals() returns trigger
language plpgsql security definer set search_path = public as $$
begin
  delete from call_signals where created_at < now() - interval '10 minutes';
  return null;
end $$;
drop trigger if exists cleanup_signals on public.call_signals;
create trigger cleanup_signals after insert on public.call_signals for each statement execute function public.cleanup_signals();

do $$ begin
  alter publication supabase_realtime add table public.call_signals;
exception when others then null; end $$;
do $$ begin
  alter publication supabase_realtime add table public.groups;
exception when others then null; end $$;
