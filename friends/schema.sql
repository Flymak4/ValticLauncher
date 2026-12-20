-- Valtic friends schema
create table if not exists public.profiles (
  id uuid primary key references auth.users on delete cascade,
  mc_uuid text unique not null,
  name text not null,
  activity text default '',
  server text default '',
  join_code text default '',
  last_seen timestamptz default now()
);
create index if not exists profiles_name_idx on public.profiles (lower(name));

create table if not exists public.friendships (
  a uuid not null references public.profiles(id) on delete cascade,
  b uuid not null references public.profiles(id) on delete cascade,
  status text not null default 'pending' check (status in ('pending','accepted')),
  created_at timestamptz default now(),
  primary key (a, b),
  check (a <> b)
);

create table if not exists public.groups (
  id uuid primary key default gen_random_uuid(),
  name text not null check (char_length(name) between 1 and 40),
  owner uuid not null references public.profiles(id) on delete cascade,
  created_at timestamptz default now()
);

create table if not exists public.group_members (
  group_id uuid references public.groups(id) on delete cascade,
  user_id uuid references public.profiles(id) on delete cascade,
  primary key (group_id, user_id)
);

create table if not exists public.messages (
  id bigint generated always as identity primary key,
  sender uuid not null references public.profiles(id) on delete cascade,
  recipient uuid references public.profiles(id) on delete cascade,
  group_id uuid references public.groups(id) on delete cascade,
  body text not null check (char_length(body) between 1 and 1000),
  created_at timestamptz default now(),
  check ((recipient is null) <> (group_id is null))
);
create index if not exists messages_dm_idx on public.messages (sender, recipient, created_at);
create index if not exists messages_group_idx on public.messages (group_id, created_at);

create or replace function public.is_friend(x uuid, y uuid) returns boolean
language sql stable security definer set search_path = public as $$
  select exists (select 1 from friendships
    where status = 'accepted' and ((a = x and b = y) or (a = y and b = x)));
$$;

create or replace function public.is_member(g uuid, u uuid) returns boolean
language sql stable security definer set search_path = public as $$
  select exists (select 1 from group_members where group_id = g and user_id = u);
$$;

alter table public.profiles enable row level security;
alter table public.friendships enable row level security;
alter table public.groups enable row level security;
alter table public.group_members enable row level security;
alter table public.messages enable row level security;

drop policy if exists p_sel on public.profiles;
create policy p_sel on public.profiles for select to authenticated using (true);
drop policy if exists p_upd on public.profiles;
create policy p_upd on public.profiles for update to authenticated using (id = auth.uid()) with check (id = auth.uid());

drop policy if exists f_sel on public.friendships;
create policy f_sel on public.friendships for select to authenticated using (auth.uid() in (a, b));
drop policy if exists f_ins on public.friendships;
create policy f_ins on public.friendships for insert to authenticated with check (a = auth.uid() and status = 'pending');
drop policy if exists f_upd on public.friendships;
create policy f_upd on public.friendships for update to authenticated using (b = auth.uid()) with check (b = auth.uid());
drop policy if exists f_del on public.friendships;
create policy f_del on public.friendships for delete to authenticated using (auth.uid() in (a, b));

drop policy if exists g_sel on public.groups;
create policy g_sel on public.groups for select to authenticated using (public.is_member(id, auth.uid()) or owner = auth.uid());
drop policy if exists g_ins on public.groups;
create policy g_ins on public.groups for insert to authenticated with check (owner = auth.uid());
drop policy if exists g_upd on public.groups;
create policy g_upd on public.groups for update to authenticated using (owner = auth.uid());
drop policy if exists g_del on public.groups;
create policy g_del on public.groups for delete to authenticated using (owner = auth.uid());

drop policy if exists gm_sel on public.group_members;
create policy gm_sel on public.group_members for select to authenticated using (public.is_member(group_id, auth.uid()));
drop policy if exists gm_ins on public.group_members;
create policy gm_ins on public.group_members for insert to authenticated with check (
  exists (select 1 from public.groups g where g.id = group_id and g.owner = auth.uid())
  and (user_id = auth.uid() or public.is_friend(auth.uid(), user_id)));
drop policy if exists gm_del on public.group_members;
create policy gm_del on public.group_members for delete to authenticated using (
  user_id = auth.uid() or exists (select 1 from public.groups g where g.id = group_id and g.owner = auth.uid()));

drop policy if exists m_sel on public.messages;
create policy m_sel on public.messages for select to authenticated using (
  sender = auth.uid() or recipient = auth.uid() or (group_id is not null and public.is_member(group_id, auth.uid())));
drop policy if exists m_ins on public.messages;
create policy m_ins on public.messages for insert to authenticated with check (
  sender = auth.uid() and (
    (recipient is not null and public.is_friend(auth.uid(), recipient)) or
    (group_id is not null and public.is_member(group_id, auth.uid()))));

grant select, update on public.profiles to authenticated;
grant select, insert, update, delete on public.friendships, public.groups, public.group_members to authenticated;
grant select, insert on public.messages to authenticated;

do $$ begin
  alter publication supabase_realtime add table public.messages, public.friendships, public.profiles, public.group_members;
exception when others then null; end $$;

-- ValticBot can only be messaged by Flymak
alter table public.profiles add column if not exists version text default '';
create or replace function public.can_message(s uuid, r uuid) returns boolean language sql stable security definer set search_path=public as $$
  select r <> '00000000-0000-0000-0000-00000000b075'::uuid
      or s = '7167002b-3602-4a1d-8d2a-fdd81ee4d151'::uuid $$;
drop policy if exists m_ins on public.messages;
create policy m_ins on public.messages for insert to authenticated with check (
  sender = auth.uid() and (
    (recipient is not null and public.is_friend(auth.uid(), recipient) and public.can_message(auth.uid(), recipient)) or
    (group_id is not null and public.is_member(group_id, auth.uid()))));
