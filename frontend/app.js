(() => {
const $ = (s, r = document) => r.querySelector(s), $$ = (s, r = document) => [...r.querySelectorAll(s)];
const go = () => window.go.main.App, rt = () => window.runtime;
const st = { session: null, settings: { memoryMB: 4096 }, groups: [], notes: {}, group: null, sel: null, loader: 'vanilla', installed: [], busy: false, slot: 0, build: 0 };
const esc = s => String(s ?? '').replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
const day = iso => { const d = new Date(iso); return isNaN(d) ? '' : d.toLocaleDateString('en-GB', { day: 'numeric', month: 'short', year: 'numeric' }); };
const strip = html => { const d = document.createElement('div'); d.innerHTML = html || ''; return d.textContent.trim(); };
const SWATCH = ['#e2603b', '#3c8dde', '#3fae6a', '#c9a227', '#8e5bd6', '#d6457a', '#2fa6a0', '#d97b2b'];

function toast(msg) { const t = $('#toast'); t.textContent = msg; t.classList.add('on'); clearTimeout(toast.h); toast.h = setTimeout(() => t.classList.remove('on'), 3600); }

// "26.4.1" and "26.4" share group "26.4"; "1.21.4" goes in "1.21".
const groupKey = id => id.split('.').slice(0, 2).join('.');

function buildGroups(releases) {
  const map = new Map();
  releases.forEach(v => { const k = groupKey(v.id); if (!map.has(k)) map.set(k, []); map.get(k).push(v); });
  return [...map.entries()].map(([key, list], i) => {
    list.sort((a, b) => (b.releaseTime || '').localeCompare(a.releaseTime || ''));
    const withImg = [key, ...list.map(v => v.id)].map(id => st.notes[id]).find(n => n && n.image);
    return { key, list, latest: list[0], note: st.notes[key] || st.notes[list[0].id] || withImg, image: withImg && withImg.image, colour: SWATCH[i % SWATCH.length] };
  }).sort((a, b) => (b.latest.releaseTime || '').localeCompare(a.latest.releaseTime || ''));
}

function setBg(url) {
  const ls = $$('#bg .layer'), art = $('#sideArt');
  if (!url) { ls.forEach(l => l.classList.remove('show')); return; }
  st.slot ^= 1; const l = ls[st.slot], o = ls[st.slot ^ 1];
  const img = new Image(); img.onload = () => { l.style.backgroundImage = `url("${url}")`; l.classList.add('show'); o.classList.remove('show'); }; img.src = url;
}

function tab(name) {
  $$('#tabs button').forEach(b => b.classList.toggle('on', b.dataset.tab === name));
  $$('.page').forEach(p => p.classList.toggle('on', p.id === name));
  $('.search').style.visibility = name === 'home' ? 'visible' : 'hidden';
  if (name === 'browse') { $('#mtarget').textContent = st.sel ? `Installs into ${st.sel} with Fabric` : ''; if (!$('#mgrid').children.length) searchMods(); }
  if (name === 'wardrobe') drawWardrobe();
}
$$('#tabs button').forEach(b => b.onclick = () => tab(b.dataset.tab));
$('#wMin').onclick = () => rt().WindowMinimise();
$('#wMax').onclick = () => rt().WindowToggleMaximise();
$('#wClose').onclick = () => rt().Quit();

const isInstalled = v => st.installed.some(i => i === v || i.endsWith('-' + v));

function renderCards() {
  const q = $('#vq').value.trim().toLowerCase(), wrap = $('#cards'); wrap.innerHTML = '';
  st.groups.filter(g => !q || g.key.includes(q) || g.list.some(v => v.id.includes(q))).forEach(g => {
    const c = document.createElement('button'); c.className = 'card' + (st.group === g ? ' sel' : '');
    const n = g.list.length;
    c.innerHTML = `<div class="pic${g.image ? '' : ' noimg'}" style="${g.image ? `background-image:url('${esc(g.image)}')` : `background:${g.colour}`}">${g.image ? '' : esc(g.key)}</div>
      <div class="label"><span><b>Minecraft ${esc(g.key)}</b><small>${n > 1 ? `${n} versions · ` : ''}${esc(day(g.latest.releaseTime))}</small></span><span class="go"><svg viewBox="0 0 24 24"><path d="M7 4.5v15l12-7.5z" fill="currentColor" stroke="none"/></svg></span></div>`;
    c.onclick = () => pickGroup(g);
    c.ondblclick = () => { pickGroup(g); $('#play').click(); };
    wrap.append(c);
  });
}
$('#vq').oninput = renderCards;

function pickGroup(g, version) {
  st.group = g;
  const sel = $('#patch'); sel.innerHTML = g.list.map(v => `<option value="${esc(v.id)}">${esc(v.id)}${isInstalled(v.id) ? '  ✓' : ''}</option>`).join('');
  sel.value = version && g.list.some(v => v.id === version) ? version : g.latest.id;
  setBg(g.image); $('#sideArt').style.background = g.image ? '' : g.colour;
  $('#heroTitle').textContent = 'Minecraft ' + g.key;
  $('#notes').textContent = g.note ? strip(g.note.text) : '';
  choose(sel.value);
  $$('.card').forEach((c, i) => c.classList.toggle('sel', c.querySelector('b').textContent === 'Minecraft ' + g.key));
}
function choose(v) {
  st.sel = v; const r = st.group.list.find(x => x.id === v);
  $('#heroSub').textContent = [r && 'Released ' + day(r.releaseTime), isInstalled(v) ? 'Installed' : 'Not downloaded yet'].filter(Boolean).join(' · ');
  if (!st.busy) $('#playLabel').textContent = 'Launch ' + v;
  try { localStorage.setItem('sel', v); } catch (e) {}
}
$('#patch').onchange = e => choose(e.target.value);
$$('#loader button').forEach(b => b.onclick = () => { st.loader = b.dataset.l; $$('#loader button').forEach(x => x.classList.toggle('on', x === b)); try { localStorage.setItem('loader', st.loader); } catch (e) {} });

function setProgress(p) {
  const bar = $('#bar2'), fill = $('#bar2 i'), s = $('#status');
  bar.classList.add('on'); s.classList.remove('err');
  s.textContent = p.total > 0 ? `${p.stage} ${p.done}/${p.total}` : p.stage;
  if (p.total > 0) { bar.classList.remove('sweep'); fill.style.width = Math.round(p.done / p.total * 100) + '%'; }
  else { bar.classList.add('sweep'); fill.style.width = ''; }
}
function setBusy(b) { st.busy = b; $('#play').classList.toggle('stop', b); $('#playLabel').textContent = b ? 'Stop' : 'Launch ' + (st.sel || ''); }
function showErr(msg) { $('#bar2').classList.remove('on'); const s = $('#status'); s.classList.add('err'); s.textContent = msg; }
$('#play').onclick = async () => {
  if (st.busy) { go().Stop(); return; }
  if (!st.session) { login(); return; }
  if (!st.sel) return;
  setBusy(true); setProgress({ stage: 'Preparing Minecraft…', done: 0, total: 0 });
  const err = await go().Play(st.sel, st.loader === 'fabric');
  if (err) { setBusy(false); showErr(err); }
};

// ---- Update now button with sparks ----
const ub = $('#updateBtn');
let sparkTimer;
function spark() {
  const s = document.createElement('i'); s.className = 'spark';
  const w = ub.offsetWidth, h = ub.offsetHeight, x = Math.random() * w, y = Math.random() * h;
  const ang = Math.random() * Math.PI * 2, dist = 14 + Math.random() * 22;
  s.style.left = x + 'px'; s.style.top = y + 'px';
  s.style.setProperty('--dx', Math.cos(ang) * dist + 'px'); s.style.setProperty('--dy', Math.sin(ang) * dist - 10 + 'px');
  if (Math.random() < .35) s.style.background = '#ffffff';
  $('.sparks', ub).append(s); setTimeout(() => s.remove(), 950);
}
ub.onmouseenter = () => { for (let i = 0; i < 6; i++) spark(); sparkTimer = setInterval(() => { spark(); spark(); }, 70); };
ub.onmouseleave = () => clearInterval(sparkTimer);
ub.onclick = async () => {
  const msg = await go().InstallUpdate();
  if (msg) toast(msg); else { $('.ulabel', ub).textContent = 'Updating…'; ub.disabled = true; }
};

// ---- mods ----
let mt; $('#mq').oninput = () => { clearTimeout(mt); mt = setTimeout(searchMods, 350); };
async function searchMods() {
  const grid = $('#mgrid'); grid.innerHTML = '<p class="hint">Searching…</p>';
  try {
    const hits = await go().SearchMods($('#mq').value, st.sel || '');
    grid.innerHTML = '';
    (hits || []).forEach(h => {
      const d = document.createElement('div'); d.className = 'mod';
      d.innerHTML = `<img src="${esc(h.Icon)}" alt=""><div><b>${esc(h.Title)}</b><p>${esc(h.Description)}</p></div><button class="btn">Install</button>`;
      d.querySelector('button').onclick = async e => {
        e.target.textContent = 'Installing…';
        try { const f = await go().InstallMod(h.ID, st.sel); e.target.textContent = 'Installed'; toast(f + ' added'); }
        catch (err) { e.target.textContent = 'Install'; toast(String(err)); }
      };
      grid.append(d);
    });
    if (!hits || !hits.length) grid.innerHTML = `<p class="hint">No Fabric mods for ${esc(st.sel)} match that.</p>`;
  } catch (e) { grid.innerHTML = '<p class="hint">Couldn\'t reach Modrinth.</p>'; }
}

// ---- account / settings ----
function modal(html) { $('#modalBox').innerHTML = html; $('#modal').classList.add('on'); }
function closeModal() { $('#modal').classList.remove('on'); }
$('#modal').onclick = e => { if (e.target.id === 'modal') closeModal(); };
async function login() {
  try {
    const d = await go().StartLogin();
    modal(`<h2>Sign in</h2><p>Enter this code on Microsoft's page. Your password stays with Microsoft.</p><div class="code">${esc(d.user_code)}</div><div class="row"><button class="btn" id="mOpen">Open page again</button><button class="btn" id="mCancel">Cancel</button></div>`);
    $('#mOpen').onclick = () => go().OpenURL(d.verification_uri); $('#mCancel').onclick = closeModal;
    go().OpenURL(d.verification_uri);
  } catch (e) { toast(String(e)); }
}
const imgCache = {};
function skinImg(url) { return imgCache[url] || (imgCache[url] = new Promise((ok, no) => { const i = new Image(); i.crossOrigin = 'anonymous'; i.onload = () => ok(i); i.onerror = no; i.src = url; })); }
function applySession(s) {
  st.session = s; $('#acctName').textContent = s ? s.name : 'Sign in';
  const x = $('#acctHead').getContext('2d'); x.clearRect(0, 0, 8, 8);
  if (s && s.skin) skinImg(s.skin).then(img => { x.imageSmoothingEnabled = false; x.drawImage(img, 8, 8, 8, 8, 0, 0, 8, 8); x.drawImage(img, 40, 8, 8, 8, 0, 0, 8, 8); }).catch(() => {});
  if ($('#wardrobe').classList.contains('on')) drawWardrobe();
}
$('#acct').onclick = () => {
  if (!st.session) return login();
  modal(`<h2>${esc(st.session.name)}</h2><p>Signed in with Microsoft.</p><div class="row"><button class="btn" id="mOut">Sign out</button><button class="btn" id="mClose">Close</button></div>`);
  $('#mClose').onclick = closeModal; $('#mOut').onclick = async () => { await go().SignOut(); applySession(null); closeModal(); };
};
function settings() {
  const mb = st.settings.memoryMB || 4096;
  modal(`<h2>Settings</h2><p>Memory for Minecraft: <b id="mbv">${(mb / 1024).toFixed(1)} GB</b></p><input class="slider" id="mb" type="range" min="1024" max="16384" step="512" value="${mb}"><p class="hint">Ember build ${st.build || 'dev'} · updates install automatically</p><div class="row"><button class="btn" id="mFolder">Open game folder</button><button class="btn sel" id="mSave">Save</button></div>`);
  $('#mb').oninput = e => $('#mbv').textContent = (e.target.value / 1024).toFixed(1) + ' GB';
  $('#mFolder').onclick = () => go().OpenGameFolder(st.sel);
  $('#mSave').onclick = async () => { st.settings.memoryMB = +$('#mb').value; await go().SaveSettings(st.settings); closeModal(); };
}
$('#gear').onclick = settings; $('#gearRail').onclick = settings;

// ---- wardrobe ----
async function drawWardrobe() {
  const s = st.session, c = $('#skin'), x = c.getContext('2d'); x.clearRect(0, 0, c.width, c.height);
  $('#wName').textContent = s ? s.name : 'Not signed in';
  const capes = $('#capes'); capes.innerHTML = '';
  if (!s) { capes.innerHTML = '<p class="hint">Sign in to see your skin and capes.</p>'; return; }
  $$('#variant button').forEach(b => b.classList.toggle('on', b.dataset.v === (s.variant || 'classic').toLowerCase()));
  try {
    const img = await skinImg(s.skin); x.imageSmoothingEnabled = false; const k = 10, big = img.height >= 64;
    const part = (sx, sy, w, h, dx, dy) => x.drawImage(img, sx, sy, w, h, dx * k, dy * k, w * k, h * k);
    const arm = (s.variant || '').toLowerCase() === 'slim' ? 3 : 4;
    part(8, 8, 8, 8, 4, 0); part(20, 20, 8, 12, 4, 8); part(44, 20, arm, 12, 4 - arm, 8); part(big ? 36 : 44, big ? 52 : 20, arm, 12, 12, 8);
    part(4, 20, 4, 12, 4, 20); part(big ? 20 : 4, big ? 52 : 20, 4, 12, 8, 20); part(40, 8, 8, 8, 4, 0);
    if (big) { part(20, 36, 8, 12, 4, 8); part(44, 36, arm, 12, 4 - arm, 8); part(52, 52, arm, 12, 12, 8); part(4, 36, 4, 12, 4, 20); part(4, 52, 4, 12, 8, 20); }
  } catch (e) {}
  const add = (label, id, on, url) => {
    const b = document.createElement('button'); b.className = 'cape' + (on ? ' on' : ''); b.innerHTML = '<canvas width="10" height="16"></canvas>' + esc(label);
    b.onclick = () => go().SetCape(id).catch(e => toast(String(e))); capes.append(b);
    if (url) skinImg(url).then(im => { const cx = b.querySelector('canvas').getContext('2d'); cx.imageSmoothingEnabled = false; cx.drawImage(im, 1, 1, 10, 16, 0, 0, 10, 16); }).catch(() => {});
  };
  add('None', '', !s.capes.some(k => k.active));
  s.capes.forEach(k => add(k.alias, k.id, k.active, k.url));
}
$$('#variant button').forEach(b => b.onclick = () => $$('#variant button').forEach(x => x.classList.toggle('on', x === b)));
$('#upload').onclick = async () => { try { const msg = await go().PickSkin($('#variant .on').dataset.v); toast(msg || 'Skin updated'); } catch (e) { toast(String(e)); } };

// ---- boot ----
async function init() {
  rt().EventsOn('update', u => {
    if (u.stage === 'downloading') toast(`Updating Ember to build ${u.build}…`);
    if (u.stage === 'restarting') toast('Installing update, restarting…');
    if (u.stage === 'ready') { ub.hidden = false; ub.title = `Ember build ${u.build} is ready`; }
    if (u.stage === 'failed') { toast('Update failed: ' + u.error); ub.disabled = false; $('.ulabel', ub).textContent = 'Update now'; }
  });
  rt().EventsOn('progress', setProgress);
  rt().EventsOn('running', () => { $('#bar2').classList.remove('on'); $('#status').textContent = 'Minecraft is running.'; });
  rt().EventsOn('exited', () => { setBusy(false); $('#bar2').classList.remove('on'); if (!$('#status').classList.contains('err')) $('#status').textContent = ''; });
  rt().EventsOn('error', m => { setBusy(false); showErr(m); });
  rt().EventsOn('login', r => { closeModal(); if (r.error) toast(r.error); else applySession(r.session); });
  try { st.build = await go().BuildNumber(); } catch (e) {}
  const b = await go().Boot(); st.settings = b.settings; st.installed = b.installed || []; applySession(b.session); setBusy(b.busy);
  try { const l = localStorage.getItem('loader'); if (l) $(`#loader [data-l="${l}"]`).click(); } catch (e) {}
  const [m, a] = await Promise.allSettled([go().Versions(), go().Art()]);
  if (a.status === 'fulfilled') (a.value || []).forEach(e => { if (e.version && !st.notes[e.version]) st.notes[e.version] = e; });
  if (m.status === 'fulfilled') st.groups = buildGroups(m.value.versions.filter(v => v.type === 'release'));
  renderCards();
  let want = null; try { want = localStorage.getItem('sel'); } catch (e) {}
  const g = st.groups.find(g => g.list.some(v => v.id === want)) || st.groups[0];
  if (g) pickGroup(g, want);
  if (m.status !== 'fulfilled') showErr('Couldn\'t load the version list. Check your connection.');
}
window.addEventListener('DOMContentLoaded', () => (window.go ? Promise.resolve() : new Promise(r => setTimeout(r, 200))).then(init));
})();
