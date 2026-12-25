// Friends panel: friends, groups, chat, join, voice calls.
(() => {
const $ = (s, r = document) => r.querySelector(s);
const go = () => window.go.main.App;
// chosen input/output devices (Settings > Voice)
function micConstraints() {
  const c = { echoCancellation: true, noiseSuppression: true, autoGainControl: true };
  try { const id = localStorage.getItem('micId'); if (id) c.deviceId = { ideal: id }; } catch (e) {}
  return c;
}
function speakerId() { try { return localStorage.getItem('spkId') || ''; } catch (e) { return ''; } }
function mkAC() {
  const ac = new AudioContext();
  const id = speakerId(); if (id && ac.setSinkId) ac.setSinkId(id).catch(() => {});
  return ac;
}
const esc = s => String(s ?? '').replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
const head = u => 'https://mc-heads.net/avatar/' + encodeURIComponent(u || 'MHF_Steve') + '/40';
const F = { open: false, tab: 'friends', state: null, groups: [], chat: null, last: 0, timer: 0, ctimer: 0, me: '' };
const I = {
  chat: '<svg viewBox="0 0 24 24"><path d="M4 5h16v11H9l-5 4z"/></svg>',
  call: '<svg viewBox="0 0 24 24"><path d="M5 4h4l2 5-2.5 1.5a11 11 0 0 0 5 5L15 13l5 2v4a2 2 0 0 1-2 2A16 16 0 0 1 3 6a2 2 0 0 1 2-2z"/></svg>',
  mic: '<svg viewBox="0 0 24 24"><rect x="9" y="3" width="6" height="11" rx="3"/><path d="M5 11a7 7 0 0 0 14 0M12 18v3"/></svg>',
  micoff: '<svg viewBox="0 0 24 24"><rect x="9" y="3" width="6" height="11" rx="3"/><path d="M5 11a7 7 0 0 0 14 0M12 18v3M4 4l16 16"/></svg>',
  ear: '<svg viewBox="0 0 24 24"><path d="M4 14v-2a8 8 0 0 1 16 0v2"/><rect x="3" y="14" width="4" height="6" rx="1.5"/><rect x="17" y="14" width="4" height="6" rx="1.5"/></svg>',
  earoff: '<svg viewBox="0 0 24 24"><path d="M4 14v-2a8 8 0 0 1 16 0v2"/><rect x="3" y="14" width="4" height="6" rx="1.5"/><rect x="17" y="14" width="4" height="6" rx="1.5"/><path d="M3 3l18 18"/></svg>',
  hang: '<svg viewBox="0 0 24 24"><path d="M3 14c5-5 13-5 18 0l-2 3-4-1v-3a9 9 0 0 0-6 0v3l-4 1z"/></svg>',
};

function toast(m) { const t = $('#toast'); t.textContent = m; t.classList.add('on'); clearTimeout(toast.h); toast.h = setTimeout(() => t.classList.remove('on'), 3500); }

function where(f) {
  if (!f.online) return 'Offline';
  if (f.call_room) return 'In a call';
  if (f.join_code) return 'Hosting a world · ' + (f.version || '');
  if (f.server) return 'On ' + f.server + (f.version ? ' · ' + f.version : '');
  return f.activity || 'Online';
}
const friendById = id => (F.state ? F.state.friends : []).find(f => f.id === id);
function nameOf(id) {
  const f = friendById(id); if (f) return f.name;
  for (const g of F.groups) { const m = g.members.find(m => m.id === id); if (m) return m.name; }
  return 'Someone';
}
function uuidOf(id) {
  const f = friendById(id); if (f) return f.mc_uuid;
  for (const g of F.groups) { const m = g.members.find(m => m.id === id); if (m) return m.mc_uuid; }
  return '';
}

// ---------- rendering ----------
function render() {
  const s = F.state;
  const fr = s ? s.friends : [];
  const unread = fr.reduce((n, f) => n + (f.unread || 0), 0) + fr.filter(f => f.status === 'incoming').length + F.groups.reduce((n, g) => n + (g.unread || 0), 0);
  const badge = $('#frBadge'); badge.textContent = unread; badge.hidden = !unread;
  if (!F.open) return;
  $('#frTabs').innerHTML = ['friends', 'groups'].map(t => {
    const n = t === 'groups' ? F.groups.reduce((a, g) => a + (g.unread || 0), 0) : fr.reduce((a, f) => a + (f.unread || 0), 0) + fr.filter(f => f.status === 'incoming').length;
    return `<button data-tab="${t}" class="${F.tab === t ? 'on' : ''}">${t === 'friends' ? 'Friends' : 'Groups'}${n ? `<em>${n}</em>` : ''}</button>`;
  }).join('');
  $('#frAdd').hidden = F.tab !== 'friends';
  $('#frNewGroup').hidden = F.tab !== 'groups';
  if (!s) { $('#frList').innerHTML = '<p class="frempty">Connecting…</p>'; return; }
  $('#frMe').innerHTML = s.me ? `<img src="${head(s.me.mc_uuid)}"><div><b>${esc(s.me.name)}</b><span>${esc(CALL.room ? 'In a call' : s.me.activity || 'Online')}</span></div>` : '';
  $('#frHint').textContent = F.hotkey ? (document.body.classList.contains('overlay') ? 'Ctrl+Shift+F or Esc to go back to the game' : 'Tip: press Ctrl+Shift+F in-game to open this') : '';
  if (F.tab === 'groups') return renderGroups();
  const sec = (title, items) => items.length ? `<h4>${title} <i>${items.length}</i></h4>` + items.map(row).join('') : '';
  const on = fr.filter(f => f.status === 'accepted' && f.online), off = fr.filter(f => f.status === 'accepted' && !f.online);
  $('#frList').innerHTML = sec('Requests', fr.filter(f => f.status === 'incoming')) + sec('Online', on) + sec('Offline', off) +
    sec('Sent', fr.filter(f => f.status === 'outgoing')) ||
    '<p class="frempty">No friends yet.<br>Add someone by their Minecraft name.<br><small>They need to have opened Valtic once.</small></p>';
}

function row(f) {
  const can = f.status === 'accepted' && f.online && (f.join_code || f.server);
  let btns = '';
  if (f.status === 'incoming') btns = `<button class="fb ok" data-a="accept">Accept</button><button class="fb" data-a="remove" title="Decline">✕</button>`;
  else if (f.status === 'outgoing') btns = `<button class="fb" data-a="remove">Cancel</button>`;
  else btns = (can ? `<button class="fb ok" data-a="join">Join</button>` : '') +
    (f.online ? `<button class="fb ic" data-a="call" title="Call">${I.call}</button>` : '') +
    `<button class="fb ic" data-a="chat" title="Message">${I.chat}${f.unread ? `<em>${f.unread}</em>` : ''}</button>`;
  return `<div class="frow ${f.online ? 'on' : ''}" data-id="${esc(f.id)}"><div class="fh"><img src="${head(f.mc_uuid)}"><s></s></div>
    <div class="fn"><b>${esc(f.name)}</b><span>${esc(f.status === 'incoming' ? 'Wants to be friends' : f.status === 'outgoing' ? 'Request sent' : where(f))}</span></div>${btns}</div>`;
}

function renderGroups() {
  const l = $('#frList');
  if (!F.groups.length) { l.innerHTML = '<p class="frempty">No groups yet.<br>Make one to chat and call with a few friends at once.</p>'; return; }
  l.innerHTML = F.groups.map(g => {
    const on = g.members.filter(m => m.online).length;
    const heads = g.members.slice(0, 4).map(m => `<img src="${head(m.mc_uuid)}">`).join('');
    const live = g.members.some(m => m.call_room === 'g:' + g.id && m.id !== F.me);
    return `<div class="frow on grow" data-g="${esc(g.id)}"><div class="gh">${heads}</div>
      <div class="fn"><b>${esc(g.name)}</b><span>${live ? 'Call in progress' : `${g.members.length} members · ${on} online`}</span></div>
      <button class="fb ic ${live ? 'ok' : ''}" data-a="gcall" title="${live ? 'Join call' : 'Start call'}">${I.call}</button>
      <button class="fb ic" data-a="gchat" title="Open chat">${I.chat}${g.unread ? `<em>${g.unread}</em>` : ''}</button></div>`;
  }).join('');
}

async function refresh() {
  try {
    const [s, g] = await Promise.all([go().Friends(), go().Groups().catch(() => F.groups)]);
    F.state = s; F.groups = g || [];
    if (!F.me) F.me = await go().MyID();
  } catch (e) {
    if (F.open) $('#frList').innerHTML = `<p class="frempty">${esc(String(e).includes('sign in') ? 'Sign in with Microsoft to use friends.' : 'Can\'t reach friends right now.')}</p>`;
    return;
  }
  render();
}

async function act(id, a) {
  const f = friendById(id);
  if (a === 'chat') return openChat({ kind: 'dm', id: f.id, name: f.name, uuid: f.mc_uuid, sub: where(f) });
  if (a === 'call') return CALL.start('dm:' + [F.me, f.id].sort().join(':'), [f.id], f.name);
  if (a === 'join') { const e = await go().JoinFriend(id); if (e) toast(e); else { toast('Joining ' + f.name + '…'); toggle(false); } return; }
  if (a === 'remove' && f.status === 'accepted' && !window.confirm('Remove ' + f.name + ' from friends?')) return;
  const e = a === 'accept' ? await go().AcceptFriend(id) : await go().RemoveFriend(id);
  if (e) toast(e);
  refresh();
}

function actGroup(gid, a) {
  const g = F.groups.find(x => x.id === gid);
  if (a === 'gchat') return openChat({ kind: 'group', id: g.id, name: g.name, group: g, sub: g.members.map(m => m.name).join(', ') });
  if (a === 'gcall') return CALL.start('g:' + g.id, g.members.map(m => m.id).filter(id => id !== F.me), g.name);
}

// ---------- chat ----------
function openChat(c) {
  F.chat = c; F.last = 0;
  const pic = c.kind === 'dm' ? `<img src="${head(c.uuid)}">` : `<div class="gh sm">${c.group.members.slice(0, 4).map(m => `<img src="${head(m.mc_uuid)}">`).join('')}</div>`;
  const right = c.kind === 'dm' ? `<button class="fb ic" id="frCallBtn" title="Call">${I.call}</button><button class="fb rm" id="frRm">Remove</button>`
    : `<button class="fb ic" id="frCallBtn" title="Call">${I.call}</button><button class="fb" id="frGAdd" title="Add friend">+</button><button class="fb rm" id="frRm">${c.group.owner === F.me ? 'Delete' : 'Leave'}</button>`;
  $('#frChatHead').innerHTML = `<button id="frBack">‹</button>${pic}<div><b>${esc(c.name)}</b><span>${esc(c.sub)}</span></div>${right}`;
  $('#frBack').onclick = closeChat;
  $('#frCallBtn').onclick = () => c.kind === 'dm' ? act(c.id, 'call') : actGroup(c.id, 'gcall');
  $('#frRm').onclick = async () => {
    if (c.kind === 'dm') { if (window.confirm('Remove ' + c.name + ' from friends?')) { await go().RemoveFriend(c.id); closeChat(); } return; }
    if (!window.confirm((c.group.owner === F.me ? 'Delete ' : 'Leave ') + c.name + '?')) return;
    const e = await go().LeaveGroup(c.id); if (e) toast(e); closeChat();
  };
  if ($('#frGAdd')) $('#frGAdd').onclick = () => pickFriends('Add to ' + c.name, c.group.members.map(m => m.id), async ids => {
    for (const id of ids) { const e = await go().AddToGroup(c.id, id); if (e) toast(e); }
    refresh();
  });
  $('#frMsgs').innerHTML = '';
  $('#friends').classList.add('chatting');
  $('#frInput').focus();
  pull(); clearInterval(F.ctimer); F.ctimer = setInterval(pull, 2500);
}
function closeChat() { F.chat = null; clearInterval(F.ctimer); $('#friends').classList.remove('chatting'); refresh(); }

async function pull() {
  const c = F.chat; if (!c) return;
  let ms; try { ms = await (c.kind === 'dm' ? go().Messages(c.id, F.last) : go().GroupMessages(c.id, F.last)) || []; } catch (e) { return; }
  if (!ms.length || F.chat !== c) return;
  const box = $('#frMsgs'), first = F.last === 0, stick = box.scrollHeight - box.scrollTop - box.clientHeight < 60;
  ms.forEach(m => {
    F.last = Math.max(F.last, m.id);
    const t = new Date(m.created_at), mine = m.sender === F.me;
    const who = c.kind === 'group' && !mine ? `<small>${esc(nameOf(m.sender))}</small>` : '';
    box.insertAdjacentHTML('beforeend', `<div class="msg ${mine ? 'me' : ''}">${who}<p>${esc(m.body)}</p><time>${t.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })}</time></div>`);
  });
  if (stick || first) box.scrollTop = box.scrollHeight;
}

async function send() {
  const i = $('#frInput'), v = i.value.trim(), c = F.chat;
  if (!v || !c) return;
  i.value = '';
  const e = await (c.kind === 'dm' ? go().SendMessage(c.id, v) : go().SendGroupMessage(c.id, v));
  if (e) { toast(e); i.value = v; return; }
  pull();
}

// ---------- friend picker (new group / add members) ----------
function pickFriends(title, exclude, done, withName) {
  const fr = (F.state ? F.state.friends : []).filter(f => f.status === 'accepted' && !exclude.includes(f.id));
  if (!fr.length) return toast('No friends to add.');
  const box = document.createElement('div');
  box.className = 'frpick';
  box.innerHTML = `<div class="frpickbox"><h3>${esc(title)}</h3>${withName ? '<input id="pkName" placeholder="Group name" maxlength="40">' : ''}
    <div class="pklist">${fr.map(f => `<label><input type="checkbox" value="${esc(f.id)}"><img src="${head(f.mc_uuid)}"><span>${esc(f.name)}</span></label>`).join('')}</div>
    <div class="pkbtns"><button class="fb" data-x>Cancel</button><button class="fb ok" data-ok>${withName ? 'Create' : 'Add'}</button></div></div>`;
  $('#friends').append(box);
  if (withName) $('#pkName').focus();
  box.querySelector('[data-x]').onclick = () => box.remove();
  box.querySelector('[data-ok]').onclick = async () => {
    const ids = [...box.querySelectorAll('input[type=checkbox]:checked')].map(x => x.value);
    const name = withName ? $('#pkName').value.trim() : '';
    if (withName && !name) return toast('Give the group a name');
    if (!ids.length) return toast('Pick at least one friend');
    box.remove(); await done(ids, name);
  };
}

// ---------- voice calls (WebRTC, peer to peer) ----------
const ICE = [{ urls: 'stun:stun.l.google.com:19302' }, { urls: 'stun:stun.cloudflare.com:3478' }];
const CALL = {
  room: '', title: '', stream: null, peers: new Map(), muted: false, deaf: false, ringing: null, ringTimer: 0, ac: null,

  async mic() {
    if (this.stream) return this.stream;
    try {
      this.stream = await navigator.mediaDevices.getUserMedia({ audio: micConstraints(), video: false });
    } catch (e) { toast('Couldn\'t use your microphone: ' + (e.message || e.name)); throw e; }
    this.stream.getAudioTracks().forEach(t => t.enabled = !this.muted);
    this.watch('me', this.stream);
    return this.stream;
  },

  async start(room, targets, title) {
    if (this.room === room) return toast('You\'re already in this call');
    if (this.room) await this.hangup();
    try { await this.mic(); } catch (e) { return; }
    this.room = room; this.title = title;
    go().SetCallRoom(room);
    // People already in a group call get a join, everyone else gets a ring.
    const g = room.startsWith('g:') && F.groups.find(x => 'g:' + x.id === room);
    const inCall = new Set(g ? g.members.filter(m => m.call_room === room && m.id !== F.me).map(m => m.id) : []);
    for (const t of targets) go().SendSignal(t, room, inCall.has(t) ? 'join' : 'ring', title);
    this.draw();
    clearTimeout(this.ringTimer);
    this.ringTimer = setTimeout(() => { if (this.room === room && !this.peers.size && !room.startsWith('g:')) { toast('No answer'); this.hangup(); } }, 35000);
  },

  async accept() {
    const r = this.ringing; if (!r) return;
    this.stopRing();
    if (this.room) await this.hangup();
    try { await this.mic(); } catch (e) { return; }
    this.room = r.room; this.title = r.title;
    go().SetCallRoom(r.room);
    go().SendSignal(r.from, r.room, 'join', '');
    if (r.room.startsWith('g:')) {
      const g = F.groups.find(x => 'g:' + x.id === r.room);
      if (g) g.members.filter(m => m.id !== F.me && m.id !== r.from && m.call_room === r.room).forEach(m => go().SendSignal(m.id, r.room, 'join', ''));
    }
    this.draw();
  },

  decline() { const r = this.ringing; if (!r) return; this.stopRing(); go().SendSignal(r.from, r.room, 'decline', ''); },

  peer(id) {
    let p = this.peers.get(id);
    if (p) return p;
    const pc = new RTCPeerConnection({ iceServers: ICE });
    const audio = new Audio(); audio.autoplay = true; audio.muted = this.deaf; if (speakerId() && audio.setSinkId) audio.setSinkId(speakerId()).catch(() => {});
    p = { pc, audio, id };
    this.stream.getTracks().forEach(t => pc.addTrack(t, this.stream));
    pc.ontrack = e => { audio.srcObject = e.streams[0]; audio.play().catch(() => {}); this.watch(id, e.streams[0]); };
    pc.onconnectionstatechange = () => {
      if (['failed', 'closed'].includes(pc.connectionState)) {
        if (pc.connectionState === 'failed') toast('Couldn\'t connect to ' + nameOf(id) + ' (network blocked the call)');
        this.drop(id);
      }
      this.draw();
    };
    this.peers.set(id, p);
    this.draw();
    return p;
  },

  async gathered(pc) {
    if (pc.iceGatheringState === 'complete') return;
    await new Promise(res => {
      const t = setTimeout(res, 2500);
      pc.addEventListener('icegatheringstatechange', () => { if (pc.iceGatheringState === 'complete') { clearTimeout(t); res(); } });
    });
  },

  async onSignal(s) {
    if (s.kind === 'ring') {
      if (this.room === s.room) return go().SendSignal(s.sender, s.room, 'join', '');
      if (this.ringing) return;
      this.ringing = { from: s.sender, room: s.room, title: s.room.startsWith('g:') ? s.payload : nameOf(s.sender) };
      return this.showRing();
    }
    if (s.kind === 'decline') { if (s.room === this.room) { toast(nameOf(s.sender) + ' declined'); if (!this.peers.size && !this.room.startsWith('g:')) this.hangup(); } return; }
    if (s.kind === 'leave') {
      if (this.ringing && this.ringing.room === s.room && this.ringing.from === s.sender) { this.stopRing(); toast('Missed call from ' + nameOf(s.sender)); }
      if (s.room === this.room) { this.drop(s.sender); if (!this.peers.size && !this.room.startsWith('g:')) { toast('Call ended'); this.hangup(true); } }
      return;
    }
    if (s.room !== this.room) return;
    if (s.kind === 'join') {
      clearTimeout(this.ringTimer);
      if (this.peers.has(s.sender)) this.drop(s.sender);
      const p = this.peer(s.sender);
      await p.pc.setLocalDescription(await p.pc.createOffer());
      await this.gathered(p.pc);
      go().SendSignal(s.sender, this.room, 'offer', JSON.stringify(p.pc.localDescription));
    } else if (s.kind === 'offer') {
      if (this.peers.has(s.sender)) this.drop(s.sender);
      const p = this.peer(s.sender);
      await p.pc.setRemoteDescription(JSON.parse(s.payload));
      await p.pc.setLocalDescription(await p.pc.createAnswer());
      await this.gathered(p.pc);
      go().SendSignal(s.sender, this.room, 'answer', JSON.stringify(p.pc.localDescription));
    } else if (s.kind === 'answer') {
      const p = this.peers.get(s.sender);
      if (p && p.pc.signalingState === 'have-local-offer') await p.pc.setRemoteDescription(JSON.parse(s.payload));
    }
  },

  drop(id) {
    const p = this.peers.get(id); if (!p) return;
    this.peers.delete(id);
    try { p.pc.close(); } catch (e) {}
    p.audio.srcObject = null;
    this.draw();
  },

  async hangup(quiet) {
    const room = this.room; if (!room) return;
    clearTimeout(this.ringTimer);
    const notify = new Set(this.peers.keys());
    if (!quiet && room.startsWith('dm:')) room.slice(3).split(':').forEach(id => id !== F.me && notify.add(id));
    notify.forEach(id => go().SendSignal(id, room, 'leave', ''));
    [...this.peers.keys()].forEach(id => this.drop(id));
    if (this.stream) { this.stream.getTracks().forEach(t => t.stop()); this.stream = null; }
    this.room = ''; this.title = '';
    go().SetCallRoom('');
    this.draw();
  },

  toggleMute() { this.muted = !this.muted; if (this.stream) this.stream.getAudioTracks().forEach(t => t.enabled = !this.muted); this.draw(); },
  toggleDeaf() { this.deaf = !this.deaf; this.peers.forEach(p => p.audio.muted = this.deaf); if (this.deaf && !this.muted) this.toggleMute(); else this.draw(); },

  // speaking rings
  levels: new Map(),
  watch(id, stream) {
    try {
      this.ac = this.ac || mkAC();
      const an = this.ac.createAnalyser(); an.fftSize = 256;
      this.ac.createMediaStreamSource(stream).connect(an);
      this.levels.set(id, an);
      if (!this.loop) this.loop = setInterval(() => this.meter(), 120);
    } catch (e) {}
  },
  report(force) {
    const now = Date.now(); if (!force && now - (this.lastReport || 0) < 500) return; this.lastReport = now;
    const talking = id => { const el = document.querySelector(`#callBar [data-p="${id}"]`); return !!(el && el.classList.contains('talk')); };
    try {
      go().SetCallState({ inCall: !!this.room, title: this.title || '', muted: this.muted, ring: this.ringing ? this.ringing.title : '',
        members: this.room ? [{ name: F.state && F.state.me ? F.state.me.name : 'You', talking: talking('me') }, ...[...this.peers.keys()].map(id => ({ name: nameOf(id), talking: talking(id) }))] : [] });
    } catch (e) {}
  },
  meter() {
    this.report();
    const buf = new Uint8Array(128);
    this.levels.forEach((an, id) => {
      an.getByteTimeDomainData(buf);
      let peak = 0; for (const v of buf) peak = Math.max(peak, Math.abs(v - 128));
      const el = document.querySelector(`#callBar [data-p="${id}"]`);
      if (el) el.classList.toggle('talk', peak > 10 && !(id === 'me' && this.muted));
    });
  },

  draw() {
    const bar = $('#callBar');
    document.body.classList.toggle('incall', !!this.room);
    this.lastReport = 0; this.report();
    if (!this.room) { bar.classList.remove('on'); render(); return; }
    const people = [{ id: 'me', uuid: F.state && F.state.me ? F.state.me.mc_uuid : '', name: 'You' },
      ...[...this.peers.keys()].map(id => ({ id, uuid: uuidOf(id), name: nameOf(id), st: this.peers.get(id).pc.connectionState }))];
    const waiting = !this.peers.size;
    bar.innerHTML = `<div class="cbtop"><b>${esc(this.title || 'Call')}</b><span>${waiting ? (this.room.startsWith('g:') ? 'Waiting for others…' : 'Ringing…') : this.peers.size + 1 + ' in call'}</span></div>
      <div class="cbppl">${people.map(p => `<div class="cbp ${p.st && p.st !== 'connected' ? 'conn' : ''}" data-p="${esc(p.id)}" title="${esc(p.name)}"><img src="${head(p.uuid)}"></div>`).join('')}</div>
      <div class="cbbtns"><button class="cbb ${this.muted ? 'off' : ''}" data-c="mute" title="${this.muted ? 'Unmute' : 'Mute'}">${this.muted ? I.micoff : I.mic}</button>
      <button class="cbb ${this.deaf ? 'off' : ''}" data-c="deaf" title="${this.deaf ? 'Undeafen' : 'Deafen'}">${this.deaf ? I.earoff : I.ear}</button>
      <button class="cbb end" data-c="hang" title="Leave call">${I.hang}</button></div>`;
    bar.classList.add('on');
    render();
  },

  showRing() {
    const r = this.ringing, el = $('#ringBox');
    el.innerHTML = `<img src="${head(r.room.startsWith('g:') ? uuidOf(r.from) : uuidOf(r.from))}"><div><b>${esc(r.title)}</b><span>${r.room.startsWith('g:') ? esc(nameOf(r.from)) + ' started a group call' : 'Incoming call'}</span></div>
      <button class="cbb end" data-r="no" title="Decline">${I.hang}</button><button class="cbb yes" data-r="yes" title="Accept">${I.call}</button>`;
    el.classList.add('on');
    this.report(true);
    this.tone(true);
    clearTimeout(this.ringOff);
    this.ringOff = setTimeout(() => { if (this.ringing === r) { this.stopRing(); toast('Missed call from ' + nameOf(r.from)); } }, 35000);
  },
  stopRing() { this.ringing = null; $('#ringBox').classList.remove('on'); this.tone(false); this.report(true); },
  tone(on) {
    clearInterval(this.toneTimer);
    if (!on) return;
    const beep = () => {
      try {
        this.ac = this.ac || mkAC();
        [0, 0.25].forEach(d => {
          const o = this.ac.createOscillator(), g = this.ac.createGain();
          o.frequency.value = 660 + d * 400; g.gain.setValueAtTime(0.0001, this.ac.currentTime + d);
          g.gain.exponentialRampToValueAtTime(0.12, this.ac.currentTime + d + 0.02);
          g.gain.exponentialRampToValueAtTime(0.0001, this.ac.currentTime + d + 0.2);
          o.connect(g).connect(this.ac.destination); o.start(this.ac.currentTime + d); o.stop(this.ac.currentTime + d + 0.22);
        });
      } catch (e) {}
    };
    beep(); this.toneTimer = setInterval(beep, 1800);
  },
};

// ---------- Valtic Voice: proximity chat in game, only between Valtic Launcher players ----------
const PV = {
  server: '', room: '', me: '', stream: null, ac: null, peers: new Map(), pos: null, others: new Map(), muted: false, asked: new Map(),
  ptt: false, talk: false, vols: {},
  micOn() { return !this.muted && (!this.ptt || this.talk); },
  applyMic() { if (this.stream) this.stream.getAudioTracks().forEach(t => t.enabled = this.micOn()); },
  vol(id) { const o = this.others.get(id), n = o && o.profiles && o.profiles.name ? o.profiles.name.toLowerCase() : ''; const v = this.vols[n]; return v == null ? 1 : v / 100; },
  on() { try { return localStorage.getItem('pv') !== 'off'; } catch (e) { return true; } },

  async mic() {
    if (this.stream) return this.stream;
    this.stream = await navigator.mediaDevices.getUserMedia({ audio: micConstraints(), video: false });
    this.applyMic();
    this.listen('me', this.stream);
    return this.stream;
  },

  // who is speaking, for the icon the game shows over their heads
  meters: new Map(),
  listen(id, stream) {
    try {
      this.ac = this.ac || mkAC();
      const an = this.ac.createAnalyser(); an.fftSize = 256;
      this.ac.createMediaStreamSource(stream).connect(an);
      this.meters.set(id, { an, until: 0 });
      if (!this.speakLoop) this.speakLoop = setInterval(() => this.speaking(), 150);
    } catch (e) {}
  },
  speaking() {
    const buf = new Uint8Array(128), now = Date.now(), names = [];
    let me = false;
    this.meters.forEach((m, id) => {
      m.an.getByteTimeDomainData(buf);
      let peak = 0; for (const v of buf) peak = Math.max(peak, Math.abs(v - 128));
      if (peak > 10) m.until = now + 400; // hold briefly so the icon doesn't flicker between words
      if (m.until <= now) return;
      if (id === 'me') { me = this.micOn(); return; }
      const o = this.others.get(id), n = o && o.profiles && o.profiles.name;
      if (n) names.push(n);
    });
    const key = (me ? '1' : '0') + names.sort().join(',');
    if (key === this._talkKey && now - (this._talkAt || 0) < 2000) return;
    this._talkKey = key; this._talkAt = now;
    try { go().PvTalking(names, me); } catch (e) {}
  },

  async update(d) {
    if (!d.server || !this.on()) return this.stop();
    if (d.server !== this.server) { this.stop(); this.server = d.server; this.room = ('pv:' + d.server).slice(0, 80); toast('Valtic Voice on: players with Valtic nearby can hear you (V to mute)'); }
    this.me = d.me;
    const seen = new Set();
    for (const o of d.peers || []) { this.others.set(o.user_id, o); seen.add(o.user_id); }
    for (const id of [...this.others.keys()]) if (!seen.has(id)) { this.others.delete(id); this.drop(id, true); }
    const mine = this.pos; if (!mine) return;
    for (const [id, o] of this.others) {
      const d2 = this.dist(mine, o), near = o.dim === mine.dim && d2 < (this.peers.has(id) ? 72 : 64);
      if (near && !this.peers.has(id)) {
        try { await this.mic(); } catch (e) { toast('Valtic Voice couldn\'t use your microphone'); return; }
        const last = this.asked.get(id) || 0;
        if (this.me < id && Date.now() - last > 10000) { this.asked.set(id, Date.now()); go().SendSignal(id, this.room, 'join', ''); }
      } else if (!near && this.peers.has(id)) this.drop(id, true);
    }
    this.mix();
  },

  // "in range" = close enough to hear each other (sound fades out at 24 blocks)
  inRange() {
    const me = this.pos; if (!me) return 0;
    let n = 0;
    for (const id of this.peers.keys()) { const o = this.others.get(id); if (o && o.dim === me.dim && this.dist(me, o) < 24) n++; }
    return n;
  },
  report() {
    const n = this.inRange();
    if (n === this._lastN && this.on() === this._lastOn && this.muted === this._lastM) return;
    this._lastN = n; this._lastOn = this.on(); this._lastM = this.muted;
    try { go().PvReport(this.on(), this.muted, n); } catch (e) {}
  },

  dist(a, b) { return Math.hypot(a.x - b.x, a.y - b.y, a.z - b.z); },

  // volume by distance (full within 4 blocks, silent at 24) and left/right by where they are
  mix() {
    const me = this.pos; if (!me) return;
    for (const [id, p] of this.peers) {
      const o = this.others.get(id); if (!o || !p.gain) continue;
      const d = this.dist(me, o);
      const v = o.dim !== me.dim ? 0 : Math.max(0, Math.min(1, 1 - (d - 4) / 20));
      p.gain.gain.setTargetAtTime(v * v * this.vol(id), this.ac.currentTime, 0.08);
      const yaw = me.yaw * Math.PI / 180, dx = o.x - me.x, dz = o.z - me.z, len = Math.hypot(dx, dz) || 1;
      const pan = (dx * -Math.cos(yaw) + dz * -Math.sin(yaw)) / len;
      p.pan.pan.setTargetAtTime(Math.max(-1, Math.min(1, pan * 0.8)), this.ac.currentTime, 0.08);
    }
  },

  peer(id) {
    let p = this.peers.get(id); if (p) return p;
    const pc = new RTCPeerConnection({ iceServers: ICE });
    const audio = new Audio(); audio.muted = true; // Chrome needs the element; sound goes through Web Audio
    p = { pc, audio, id };
    this.stream.getTracks().forEach(t => pc.addTrack(t, this.stream));
    pc.ontrack = e => {
      audio.srcObject = e.streams[0]; audio.play().catch(() => {});
      this.ac = this.ac || mkAC();
      const src = this.ac.createMediaStreamSource(e.streams[0]);
      p.gain = this.ac.createGain(); p.gain.gain.value = 0; p.pan = this.ac.createStereoPanner();
      src.connect(p.gain).connect(p.pan).connect(this.ac.destination);
      this.listen(id, e.streams[0]);
      this.mix();
    };
    pc.onconnectionstatechange = () => { if (['failed', 'closed'].includes(pc.connectionState)) this.drop(id); };
    this.peers.set(id, p);
    return p;
  },

  async onSignal(s) {
    if (s.room !== this.room || !this.on()) return;
    if (s.kind === 'leave') return this.drop(s.sender);
    if (s.kind === 'join') {
      try { await this.mic(); } catch (e) { return; }
      if (this.peers.has(s.sender)) this.drop(s.sender);
      const p = this.peer(s.sender);
      await p.pc.setLocalDescription(await p.pc.createOffer());
      await CALL.gathered(p.pc);
      go().SendSignal(s.sender, this.room, 'offer', JSON.stringify(p.pc.localDescription));
    } else if (s.kind === 'offer') {
      try { await this.mic(); } catch (e) { return; }
      if (this.peers.has(s.sender)) this.drop(s.sender);
      const p = this.peer(s.sender);
      await p.pc.setRemoteDescription(JSON.parse(s.payload));
      await p.pc.setLocalDescription(await p.pc.createAnswer());
      await CALL.gathered(p.pc);
      go().SendSignal(s.sender, this.room, 'answer', JSON.stringify(p.pc.localDescription));
    } else if (s.kind === 'answer') {
      const p = this.peers.get(s.sender);
      if (p && p.pc.signalingState === 'have-local-offer') await p.pc.setRemoteDescription(JSON.parse(s.payload));
    }
  },

  drop(id, tell) {
    const p = this.peers.get(id); if (!p) return;
    this.peers.delete(id); this.asked.delete(id); this.meters.delete(id);
    if (tell) go().SendSignal(id, this.room, 'leave', '');
    try { p.pc.close(); } catch (e) {}
    p.audio.srcObject = null;
  },

  stop() {
    [...this.peers.keys()].forEach(id => this.drop(id, true));
    this.meters.clear();
    if (this.stream) { this.stream.getTracks().forEach(t => t.stop()); this.stream = null; }
    this.server = ''; this.room = ''; this.others.clear();
    this.report();
  },

  toggleMute() {
    this.muted = !this.muted;
    this.applyMic();
    toast(this.muted ? 'Valtic Voice: mic off' : 'Valtic Voice: mic on');
    this.report();
  },
};

async function onSignals(list) {
  for (const s of list || []) { try { await (s.room.startsWith('pv:') ? PV.onSignal(s) : CALL.onSignal(s)); } catch (e) { console.log('signal', e); } }
}

function toggle(open) {
  F.open = open ?? !F.open;
  $('#friends').classList.toggle('on', F.open);
  $('#frBtn').classList.toggle('on', F.open);
  if (F.open) { render(); refresh(); }
  else if (F.chat) closeChat();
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
      <div class="frtabs" id="frTabs"></div>
      <form class="fradd" id="frAdd"><input id="frName" placeholder="Add friend by Minecraft name" maxlength="16" autocomplete="off"><button>Add</button></form>
      <div class="fradd" id="frNewGroup" hidden><button class="newg" id="frNewGroupBtn">+ New group</button></div>
      <div class="frscroll" id="frList"></div>
      <div class="frhint" id="frHint"></div>
    </div>
    <div class="frchat"><div class="frchead" id="frChatHead"></div><div class="frmsgs" id="frMsgs"></div>
      <form class="frsend" id="frSend"><input id="frInput" placeholder="Message" maxlength="1000" autocomplete="off"><button>Send</button></form></div>`;
  document.body.append(p);
  const bar = document.createElement('div'); bar.id = 'callBar'; document.body.append(bar);
  const ring = document.createElement('div'); ring.id = 'ringBox'; document.body.append(ring);
  bar.onclick = e => { const c = e.target.closest('[data-c]'); if (!c) return; ({ mute: () => CALL.toggleMute(), deaf: () => CALL.toggleDeaf(), hang: () => CALL.hangup() })[c.dataset.c](); };
  ring.onclick = e => { const r = e.target.closest('[data-r]'); if (r) r.dataset.r === 'yes' ? CALL.accept() : CALL.decline(); };
  $('#frClose').onclick = () => document.body.classList.contains('overlay') ? go().ToggleOverlay() : toggle(false);
  $('#frTabs').onclick = e => { const t = e.target.closest('[data-tab]'); if (t) { F.tab = t.dataset.tab; render(); } };
  $('#frAdd').onsubmit = async e => {
    e.preventDefault();
    const n = $('#frName').value.trim(); if (!n) return;
    const err = await go().AddFriend(n);
    toast(err || 'Friend request sent to ' + n);
    if (!err) $('#frName').value = '';
    refresh();
  };
  $('#frNewGroupBtn').onclick = () => pickFriends('New group', [], async (ids, name) => {
    try { await go().CreateGroup(name, ids); toast('Group created'); } catch (e) { toast(String(e)); }
    refresh();
  }, true);
  $('#frSend').onsubmit = e => { e.preventDefault(); send(); };
  $('#frList').onclick = e => {
    const btn = e.target.closest('[data-a]'); if (!btn) return;
    const r = btn.closest('.frow');
    if (r.dataset.g) actGroup(r.dataset.g, btn.dataset.a); else act(r.dataset.id, btn.dataset.a);
  };
  document.addEventListener('keydown', e => { if (e.key === 'Escape' && F.open && !document.querySelector('.frpick')) { if (document.body.classList.contains('overlay')) go().ToggleOverlay(); else toggle(false); } });
  window.addEventListener('beforeunload', () => CALL.hangup());
  refresh();
  F.timer = setInterval(refresh, 8000);
  const rt = window.runtime;
  rt.EventsOn('signals', onSignals);
  rt.EventsOn('pv-peers', d => PV.update(d));
  rt.EventsOn('pv-pos', p => { PV.pos = p; PV.mix(); PV.report(); });
  rt.EventsOn('pv-mute', () => PV.toggleMute());
  rt.EventsOn('pv-ptt', a => {
    if (a === 'talk') PV.talk = true; else if (a === 'quiet') PV.talk = false;
    else if (a === 'mode:1') PV.ptt = true; else if (a === 'mode:0') { PV.ptt = false; PV.talk = false; }
    PV.applyMic();
  });
  rt.EventsOn('pv-vol', d => { if (d.pct === 100) delete PV.vols[d.name]; else PV.vols[d.name] = d.pct; PV.mix(); });
  go().VoiceVolumes().then(v => { PV.vols = v || {}; }).catch(() => {});
  rt.EventsOn('pv-set', on => {
    try { localStorage.setItem('pv', on ? 'on' : 'off'); } catch (e) {}
    if (!on) PV.stop();
    const cb = document.querySelector('#pvon'); if (cb) cb.checked = on;
    toast(on ? 'Valtic Voice on' : 'Valtic Voice off');
    PV.report();
  });
  PV.report();
  rt.EventsOn('call-action', a => {
    if (a === 'mute') CALL.toggleMute();
    else if (a === 'hangup') CALL.hangup();
    else if (a === 'accept') CALL.accept();
    else if (a === 'decline') CALL.decline();
    else if (a.startsWith('call:')) {   // from the in-game friends screen: call:<id>:<name>
      const [, id, ...rest] = a.split(':');
      CALL.start('dm:' + [F.me, id].sort().join(':'), [id], rest.join(':') || nameOf(id));
    }
  });
  rt.EventsOn('friends-update', () => { refresh(); if (F.chat) pull(); });
  rt.EventsOn('overlay', on => {
    document.body.classList.toggle('overlay', on);
    if (on) { F.open = false; toggle(true); }
  });
  go().HotkeyReady().then(ok => { F.hotkey = ok; render(); }).catch(() => {});
}

window.PV = PV;
window.micConstraints = micConstraints;
window.addEventListener('DOMContentLoaded', () => setTimeout(() => window.go && build(), 600));
})();
