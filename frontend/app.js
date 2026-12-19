(() => {
const $ = (s, r = document) => r.querySelector(s), $$ = (s, r = document) => [...r.querySelectorAll(s)];
const go = () => window.go.main.App;
const rt = () => window.runtime;
const st = { session: null, settings: { memoryMB: 4096 }, manifest: null, art: [], sel: null, installed: [], busy: false, vtype: 'release', bgSlot: 0 };

function toast(msg) { const t = $('#toast'); t.textContent = msg; t.classList.add('on'); clearTimeout(toast.h); toast.h = setTimeout(() => t.classList.remove('on'), 3800); }

// ---------- background (official Mojang art, fetched on this PC) ----------
function setBg(url) {
  if (!url) return;
  const layers = $$('#bg .layer'); st.bgSlot ^= 1;
  const l = layers[st.bgSlot], o = layers[st.bgSlot ^ 1];
  const img = new Image();
  img.onload = () => { l.style.backgroundImage = `url("${url}")`; l.classList.add('show'); o.classList.remove('show'); };
  img.src = url;
}

// ---------- tabs ----------
function tab(name) {
  $$('#tabs button').forEach(b => b.classList.toggle('on', b.dataset.tab === name));
  $$('.page').forEach(p => p.classList.toggle('on', p.id === name));
  if (name === 'versions') renderVersions();
  if (name === 'browse') { $('#mtarget').textContent = 'Installing for ' + (st.sel || '—') + ' (Fabric)'; if (!$('#mgrid').children.length) searchMods(); }
  if (name === 'wardrobe') drawWardrobe();
}
$$('#tabs button').forEach(b => b.onclick = () => tab(b.dataset.tab));
$('#wMin').onclick = () => rt().WindowMinimise();
$('#wMax').onclick = () => rt().WindowToggleMaximise();
$('#wClose').onclick = () => rt().Quit();

// ---------- selection / home ----------
function artFor(v) { return (st.art.find(a => a.version === v) || {}).image; }
function select(v) {
  st.sel = v; $('#heroTitle').textContent = v;
  const e = st.manifest && st.manifest.versions.find(x => x.id === v);
  $('#heroSub').textContent = (e && e.type === 'snapshot' ? 'Snapshot' : 'Release') + (st.installed.some(i => i.includes(v)) ? ' · installed' : '');
  $$('.card').forEach(c => c.classList.toggle('sel', c.dataset.v === v));
  setBg(artFor(v) || (st.art[0] && st.art[0].image));
  try { localStorage.setItem('sel', v); } catch (e) {}
}
function renderCards() {
  const wrap = $('#cards'); wrap.innerHTML = '';
  const seen = new Set();
  const list = st.art.filter(a => a.type === 'release' || a.type === 'snapshot').filter(a => !seen.has(a.version) && seen.add(a.version)).slice(0, 14);
  list.forEach(a => {
    const c = document.createElement('button'); c.className = 'card'; c.dataset.v = a.version;
    c.innerHTML = `<i style="background-image:url('${a.image}')"></i><span><b>${a.version}</b><small>${a.type === 'snapshot' ? 'Snapshot' : 'Release'}</small></span>`;
    c.onclick = () => select(a.version); wrap.append(c);
  });
  if (!list.length && st.manifest) st.manifest.versions.filter(v => v.type === 'release').slice(0, 10).forEach(v => {
    const c = document.createElement('button'); c.className = 'card'; c.dataset.v = v.id; c.innerHTML = `<i></i><span><b>${v.id}</b><small>Release</small></span>`; c.onclick = () => select(v.id); wrap.append(c);
  });
}

// ---------- play ----------
function setProgress(p) {
  const bar = $('#bar2'), fill = $('#bar2 i');
  bar.classList.add('on'); $('#status').classList.remove('err'); $('#status').textContent = p.stage;
  if (p.total > 0) { bar.classList.remove('sweep'); fill.style.width = Math.round(p.done / p.total * 100) + '%'; }
  else { bar.classList.add('sweep'); fill.style.width = ''; }
}
function setBusy(b) {
  st.busy = b; const p = $('#play');
  p.textContent = b ? 'Stop' : 'Play'; p.classList.toggle('stop', b);
}
$('#play').onclick = async () => {
  if (st.busy) { go().Stop(); return; }
  if (!st.session) { login(); return; }
  if (!st.sel) return;
  setBusy(true); setProgress({ stage: 'Preparing Minecraft…', done: 0, total: 0 });
  const err = await go().Play(st.sel, $('#fabric').checked);
  if (err) { setBusy(false); showErr(err); }
};
function showErr(msg) { $('#bar2').classList.remove('on'); const s = $('#status'); s.classList.add('err'); s.textContent = msg; }

// ---------- versions ----------
function renderVersions() {
  if (!st.manifest) return;
  const q = $('#vq').value.trim().toLowerCase(), wrap = $('#vlist'); wrap.innerHTML = '';
  st.manifest.versions.filter(v => v.type === st.vtype && v.id.toLowerCase().includes(q)).slice(0, 200).forEach(v => {
    const r = document.createElement('div'); r.className = 'item';
    r.innerHTML = `<span><b>${v.id}</b><small>${(v.releaseTime || '').slice(0, 10)}</small></span><button class="btn ${st.sel === v.id ? 'sel' : ''}">${st.sel === v.id ? 'Selected' : 'Select'}</button>`;
    r.lastChild.onclick = () => { select(v.id); renderVersions(); tab('home'); };
    wrap.append(r);
  });
}
$('#vq').oninput = renderVersions;
$$('#vtype button').forEach(b => b.onclick = () => { st.vtype = b.dataset.t; $$('#vtype button').forEach(x => x.classList.toggle('on', x === b)); renderVersions(); });

// ---------- mods ----------
let mt; $('#mq').oninput = () => { clearTimeout(mt); mt = setTimeout(searchMods, 350); };
async function searchMods() {
  const grid = $('#mgrid'); grid.innerHTML = '<p class="hint">Searching…</p>';
  try {
    const hits = await go().SearchMods($('#mq').value, st.sel || '');
    grid.innerHTML = '';
    (hits || []).forEach(h => {
      const d = document.createElement('div'); d.className = 'mod';
      d.innerHTML = `<img src="${h.Icon || ''}" alt=""><div><b></b><p></p><button class="btn">Install</button></div>`;
      $('b', d).textContent = h.Title; $('p', d).textContent = h.Description;
      $('button', d).onclick = async e => {
        e.target.textContent = 'Installing…';
        try { const f = await go().InstallMod(h.ID, st.sel); e.target.textContent = 'Installed'; toast(f + ' added'); }
        catch (err) { e.target.textContent = 'Install'; toast(String(err)); }
      };
      grid.append(d);
    });
    if (!hits || !hits.length) grid.innerHTML = '<p class="hint">No Fabric mods found for this version.</p>';
  } catch (e) { grid.innerHTML = '<p class="hint">Could not reach Modrinth. Check your connection.</p>'; }
}

// ---------- account ----------
function modal(html) { $('#modalBox').innerHTML = html; $('#modal').classList.add('on'); }
function closeModal() { $('#modal').classList.remove('on'); }
$('#modal').onclick = e => { if (e.target.id === 'modal') closeModal(); };
async function login() {
  try {
    const d = await go().StartLogin();
    modal(`<h2>Sign in with Microsoft</h2><p>Open the page below and enter this code. Your password never goes into Valtic.</p><div class="code">${d.user_code}</div><div class="row"><button class="btn" id="mOpen">Open ${d.verification_uri.replace('https://', '')}</button><button class="btn" id="mCancel">Cancel</button></div>`);
    $('#mOpen').onclick = () => go().OpenURL(d.verification_uri); $('#mCancel').onclick = closeModal;
    go().OpenURL(d.verification_uri);
  } catch (e) { toast(String(e)); }
}
function applySession(s) {
  st.session = s;
  $('#acctName').textContent = s ? s.name : 'Sign in';
  const c = $('#acctHead'); const x = c.getContext('2d'); x.clearRect(0, 0, 8, 8);
  if (s && s.skin) skinImg(s.skin).then(img => { x.imageSmoothingEnabled = false; x.drawImage(img, 8, 8, 8, 8, 0, 0, 8, 8); x.drawImage(img, 40, 8, 8, 8, 0, 0, 8, 8); });
  drawWardrobe();
}
$('#acct').onclick = () => {
  if (!st.session) return login();
  modal(`<h2>${st.session.name}</h2><p>Signed in with Microsoft.</p><div class="row"><button class="btn" id="mOut">Sign out</button><button class="btn" id="mClose">Close</button></div>`);
  $('#mClose').onclick = closeModal; $('#mOut').onclick = async () => { await go().SignOut(); applySession(null); closeModal(); };
};

// ---------- settings ----------
$('#gear').onclick = () => {
  const mb = st.settings.memoryMB || 4096;
  modal(`<h2>Settings</h2><p>Memory for Minecraft: <b id="mbv">${(mb / 1024).toFixed(1)} GB</b></p><input class="slider" id="mb" type="range" min="1024" max="16384" step="512" value="${mb}"><div class="row"><button class="btn" id="mFolder">Open game folder</button><button class="btn sel" id="mSave">Save</button></div>`);
  $('#mb').oninput = e => $('#mbv').textContent = (e.target.value / 1024).toFixed(1) + ' GB';
  $('#mFolder').onclick = () => go().OpenGameFolder(st.sel);
  $('#mSave').onclick = async () => { st.settings.memoryMB = +$('#mb').value; await go().SaveSettings(st.settings); closeModal(); };
};

// ---------- wardrobe ----------
const imgCache = {};
function skinImg(url) { return imgCache[url] || (imgCache[url] = new Promise((ok, no) => { const i = new Image(); i.crossOrigin = 'anonymous'; i.onload = () => ok(i); i.onerror = no; i.src = url; })); }
async function drawWardrobe() {
  const s = st.session, c = $('#skin'), x = c.getContext('2d'); x.clearRect(0, 0, c.width, c.height);
  $('#wName').textContent = s ? s.name : 'Not signed in';
  const capes = $('#capes'); capes.innerHTML = '';
  if (!s) { capes.innerHTML = '<p class="hint">Sign in to see your skin and capes.</p>'; return; }
  $$('#variant button').forEach(b => b.classList.toggle('on', b.dataset.v === (s.variant || 'classic').toLowerCase()));
  try {
    const img = await skinImg(s.skin); x.imageSmoothingEnabled = false;
    const k = 10, ox = 0, oy = 0, big = img.height >= 64;
    const part = (sx, sy, w, h, dx, dy) => { x.drawImage(img, sx, sy, w, h, ox + dx * k, oy + dy * k, w * k, h * k); };
    const arm = (s.variant || '').toLowerCase() === 'slim' ? 3 : 4;
    part(8, 8, 8, 8, 4, 0); part(20, 20, 8, 12, 4, 8);
    part(44, 20, arm, 12, 4 - arm, 8); part(big ? 36 : 44, big ? 52 : 20, arm, 12, 12, 8);
    part(4, 20, 4, 12, 4, 20); part(big ? 20 : 4, big ? 52 : 20, 4, 12, 8, 20);
    part(40, 8, 8, 8, 4, 0);
    if (big) { part(20, 36, 8, 12, 4, 8); part(44, 36, arm, 12, 4 - arm, 8); part(52, 52, arm, 12, 12, 8); part(4, 36, 4, 12, 4, 20); part(4, 52, 4, 12, 8, 20); }
  } catch (e) { x.fillStyle = '#5b3fa0'; x.fillRect(40, 0, 80, 320); }
  const none = document.createElement('button'); none.className = 'cape' + (s.capes.some(k => k.active) ? '' : ' on'); none.innerHTML = '<canvas width="10" height="16"></canvas>None';
  none.onclick = () => go().SetCape('').catch(e => toast(String(e))); capes.append(none);
  s.capes.forEach(async k => {
    const b = document.createElement('button'); b.className = 'cape' + (k.active ? ' on' : ''); b.innerHTML = '<canvas width="10" height="16"></canvas>' + k.alias;
    capes.append(b); b.onclick = () => go().SetCape(k.id).catch(e => toast(String(e)));
    try { const im = await skinImg(k.url); const cx = $('canvas', b).getContext('2d'); cx.imageSmoothingEnabled = false; cx.drawImage(im, 1, 1, 10, 16, 0, 0, 10, 16); } catch (e) {}
  });
}
$$('#variant button').forEach(b => b.onclick = () => $$('#variant button').forEach(x => x.classList.toggle('on', x === b)));
$('#upload').onclick = async () => {
  const v = $('#variant .on').dataset.v;
  try { const msg = await go().PickSkin(v); if (msg) toast(msg); else toast('Skin updated'); } catch (e) { toast(String(e)); }
};

// ---------- boot ----------
async function init() {
  rt().EventsOn('progress', setProgress);
  rt().EventsOn('running', () => { $('#bar2').classList.remove('on'); $('#status').textContent = 'Game running.'; });
  rt().EventsOn('exited', () => { setBusy(false); $('#bar2').classList.remove('on'); if (!$('#status').classList.contains('err')) $('#status').textContent = 'Ready'; });
  rt().EventsOn('error', m => { setBusy(false); showErr(m); });
  rt().EventsOn('login', r => { if (r.error) { closeModal(); toast(r.error); } else { applySession(r.session); closeModal(); } });
  const b = await go().Boot(); st.settings = b.settings; st.installed = b.installed || []; applySession(b.session); setBusy(b.busy);
  const [m, a] = await Promise.allSettled([go().Versions(), go().Art()]);
  if (m.status === 'fulfilled') st.manifest = m.value;
  if (a.status === 'fulfilled') st.art = a.value || [];
  renderCards();
  let want = null; try { want = localStorage.getItem('sel'); } catch (e) {}
  select(want || (st.manifest && st.manifest.latest.release) || (st.art[0] && st.art[0].version) || '1.21');
  if (m.status !== 'fulfilled') showErr('Could not load the version list. Check your internet connection.');
}
window.addEventListener('DOMContentLoaded', () => { (window.go ? Promise.resolve() : new Promise(r => setTimeout(r, 200))).then(init); });
})();
