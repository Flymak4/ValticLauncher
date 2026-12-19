// Friends panel: list, requests, chat, join.
(() => {
const $ = (s, r = document) => r.querySelector(s);
const go = () => window.go.main.App;
const esc = s => String(s ?? '').replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
const head = u => 'https://mc-heads.net/avatar/' + encodeURIComponent(u || 'MHF_Steve') + '/40';
const F = { open: false, state: null, chat: null, msgs: [], last: 0, timer: 0, ctimer: 0 };

function toast(m) { const t = $('#toast'); t.textContent = m; t.classList.add('on'); clearTimeout(toast.h); toast.h = setTimeout(() => t.classList.remove('on'), 3500); }

function where(f) {
  if (!f.online) return 'Offline';
  if (f.join_code) return 'Hosting a world · ' + (f.version || '');
  if (f.server) return 'On ' + f.server + (f.version ? ' · ' + f.version : '');
  return f.activity || 'Online';
}

function render() {
  const s = F.state, list = $('#frList');
  const fr = s ? s.friends : [];
  const unread = fr.reduce((n, f) => n + (f.unread || 0), 0) + fr.filter(f => f.status === 'incoming').length;
  const badge = $('#frBadge'); badge.textContent = unread; badge.hidden = !unread;
  if (!F.open) return;
  if (!s) { list.innerHTML = '<p class="frempty">Connecting…</p>'; return; }
  $('#frMe').innerHTML = s.me ? `<img src="${head(s.me.mc_uuid)}"><div><b>${esc(s.me.name)}</b><span>${esc(s.me.activity || 'Online')}</span></div>` : '';
  const sec = (title, items) => items.length ? `<h4>${title} <i>${items.length}</i></h4>` + items.map(row).join('') : '';
  const on = fr.filter(f => f.status === 'accepted' && f.online), off = fr.filter(f => f.status === 'accepted' && !f.online);
  list.innerHTML = sec('Requests', fr.filter(f => f.status === 'incoming')) + sec('Online', on) + sec('Offline', off) +
    sec('Sent', fr.filter(f => f.status === 'outgoing')) ||
    '<p class="frempty">No friends yet.<br>Add someone by their Minecraft name.<br><small>They need to have opened Valtic once.</small></p>';
}

function row(f) {
  const can = f.status === 'accepted' && f.online && (f.join_code || f.server);
  let btns = '';
  if (f.status === 'incoming') btns = `<button class="fb ok" data-a="accept">Accept</button><button class="fb" data-a="remove" title="Decline">✕</button>`;
  else if (f.status === 'outgoing') btns = `<button class="fb" data-a="remove">Cancel</button>`;
  else btns = (can ? `<button class="fb ok" data-a="join">Join</button>` : '') + `<button class="fb" data-a="chat" title="Message">💬${f.unread ? `<em>${f.unread}</em>` : ''}</button>`;
  return `<div class="frow ${f.online ? 'on' : ''}" data-id="${esc(f.id)}"><div class="fh"><img src="${head(f.mc_uuid)}"><s></s></div>
    <div class="fn"><b>${esc(f.name)}</b><span>${esc(f.status === 'incoming' ? 'Wants to be friends' : f.status === 'outgoing' ? 'Request sent' : where(f))}</span></div>${btns}</div>`;
}

async function refresh() {
  try { F.state = await go().Friends(); } catch (e) { if (F.open) $('#frList').innerHTML = `<p class="frempty">${esc(String(e).includes('sign in') ? 'Sign in with Microsoft to use friends.' : 'Can\'t reach friends right now.')}</p>`; return; }
  render();
}

async function act(id, a) {
  const f = F.state.friends.find(x => x.id === id);
  if (a === 'chat') return openChat(f);
  if (a === 'join') { const e = await go().JoinFriend(id); if (e) toast(e); else { toast('Joining ' + f.name + '…'); toggle(false); } return; }
  if (a === 'remove' && f.status === 'accepted' && !confirmRemove(f)) return;
  const e = a === 'accept' ? await go().AcceptFriend(id) : await go().RemoveFriend(id);
  if (e) toast(e);
  refresh();
}
function confirmRemove(f) { return window.confirm('Remove ' + f.name + ' from friends?'); }

// ---- chat ----
function openChat(f) {
  F.chat = f; F.msgs = []; F.last = 0;
  $('#frChatHead').innerHTML = `<button id="frBack">‹</button><img src="${head(f.mc_uuid)}"><div><b>${esc(f.name)}</b><span>${esc(where(f))}</span></div>
    <button class="fb rm" id="frRm" title="Remove friend">Remove</button>`;
  $('#frBack').onclick = closeChat;
  $('#frRm').onclick = () => { if (confirmRemove(f)) go().RemoveFriend(f.id).then(() => { closeChat(); refresh(); }); };
  $('#frMsgs').innerHTML = '';
  $('#friends').classList.add('chatting');
  $('#frInput').focus();
  pull(); clearInterval(F.ctimer); F.ctimer = setInterval(pull, 3000);
}
function closeChat() { F.chat = null; clearInterval(F.ctimer); $('#friends').classList.remove('chatting'); refresh(); }

async function pull() {
  if (!F.chat) return;
  let ms; try { ms = await go().Messages(F.chat.id, F.last) || []; } catch (e) { return; }
  if (!ms.length) return;
  const box = $('#frMsgs'), stick = box.scrollHeight - box.scrollTop - box.clientHeight < 60;
  const me = F.state && F.state.me ? F.state.me.id : '';
  ms.forEach(m => {
    F.last = Math.max(F.last, m.id);
    const t = new Date(m.created_at);
    box.insertAdjacentHTML('beforeend', `<div class="msg ${m.sender === me ? 'me' : ''}"><p>${esc(m.body)}</p><time>${t.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })}</time></div>`);
  });
  if (stick || F.msgs.length === 0) box.scrollTop = box.scrollHeight;
  F.msgs.push(...ms);
}

async function send() {
  const i = $('#frInput'), v = i.value.trim();
  if (!v || !F.chat) return;
  i.value = '';
  const e = await go().SendMessage(F.chat.id, v);
  if (e) { toast(e); i.value = v; return; }
  pull();
}

function toggle(open) {
  F.open = open ?? !F.open;
  $('#friends').classList.toggle('on', F.open);
  $('#frBtn').classList.toggle('on', F.open);
  if (F.open) { render(); refresh(); }
  else closeChat();
}

function build() {
  const tr = $('#top .tr');
  const b = document.createElement('button');
  b.id = 'frBtn'; b.className = 'win frbtn'; b.title = 'Friends';
  b.innerHTML = '<svg viewBox="0 0 24 24"><circle cx="9" cy="8" r="3.5"/><path d="M2.5 19c.6-3.4 3.2-5.5 6.5-5.5s5.9 2.1 6.5 5.5"/><circle cx="17" cy="9" r="2.6"/><path d="M16.5 13.6c2.7.2 4.5 2 5 4.9"/></svg><span id="frBadge" hidden></span>';
  tr.insertBefore(b, $('#acct'));
  b.onclick = () => toggle();
  const p = document.createElement('aside');
  p.id = 'friends';
  p.innerHTML = `<div class="frlist">
      <div class="frtop"><h3>Friends</h3><button class="win" id="frClose"><svg viewBox="0 0 16 16"><path d="M3.5 3.5l9 9M12.5 3.5l-9 9"/></svg></button></div>
      <div class="frme" id="frMe"></div>
      <form class="fradd" id="frAdd"><input id="frName" placeholder="Add friend by Minecraft name" maxlength="16" autocomplete="off"><button>Add</button></form>
      <div class="frscroll" id="frList"></div>
    </div>
    <div class="frchat"><div class="frchead" id="frChatHead"></div><div class="frmsgs" id="frMsgs"></div>
      <form class="frsend" id="frSend"><input id="frInput" placeholder="Message" maxlength="1000" autocomplete="off"><button>Send</button></form></div>`;
  document.body.append(p);
  $('#frClose').onclick = () => toggle(false);
  $('#frAdd').onsubmit = async e => {
    e.preventDefault();
    const n = $('#frName').value.trim(); if (!n) return;
    const err = await go().AddFriend(n);
    toast(err || 'Friend request sent to ' + n);
    if (!err) $('#frName').value = '';
    refresh();
  };
  $('#frSend').onsubmit = e => { e.preventDefault(); send(); };
  $('#frList').onclick = e => { const btn = e.target.closest('[data-a]'); if (btn) act(btn.closest('.frow').dataset.id, btn.dataset.a); };
  document.addEventListener('keydown', e => { if (e.key === 'Escape' && F.open) toggle(false); });
  refresh();
  F.timer = setInterval(refresh, 15000);
}

window.addEventListener('DOMContentLoaded', () => setTimeout(() => window.go && build(), 600));
})();
