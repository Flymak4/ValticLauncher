(() => {
const $ = (s, r = document) => r.querySelector(s), $$ = (s, r = document) => [...r.querySelectorAll(s)];
const go = () => window.go.main.App, rt = () => window.runtime;
const st = { session: null, settings: { memoryMB: 4096 }, groups: [], releases: [], notes: {}, instances: [], skins: [],
  target: null, loader: 'vanilla', installed: [], busy: false, slot: 0, build: 0, modInst: null };
const esc = s => String(s ?? '').replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
const day = iso => { const d = new Date(iso); return isNaN(d) ? '' : d.toLocaleDateString('en-GB', { day: 'numeric', month: 'short', year: 'numeric' }); };
const store = (k, v) => { try { localStorage.setItem(k, v); } catch (e) {} };
const load = k => { try { return localStorage.getItem(k); } catch (e) { return null; } };
const LOADERS = { vanilla: 'Vanilla', fabric: 'Fabric', quilt: 'Quilt', forge: 'Forge', neoforge: 'NeoForge' };
const COLORS = ['#3a5bff', '#2fa6a0', '#3fae6a', '#c9a227', '#e2603b', '#d6457a', '#8e5bd6', '#5b6b8a', '#1f2533', '#b5523b'];
const DROPS = { '26.4': 'Deep Freeze', '26.3': 'Wilderness Bound', '26.2': 'Chaos Cubed', '26.1': 'Tiny Takeover', '1.21.11': 'Mounts of Mayhem', '1.21.9': 'The Copper Age', '1.21.10': 'The Copper Age',
  '1.21.6': 'Chase the Skies', '1.21.7': 'Chase the Skies', '1.21.8': 'Chase the Skies', '1.21.5': 'Spring to Life', '1.21.4': 'The Garden Awakens',
  '1.21.2': 'Bundles of Bravery', '1.21.3': 'Bundles of Bravery', '1.21': 'Tricky Trials', '1.21.1': 'Tricky Trials', '1.20': 'Trails & Tales',
  '1.19': 'The Wild Update', '1.18': 'Caves & Cliffs: Part II', '1.17': 'Caves & Cliffs: Part I', '1.16': 'Nether Update', '1.15': 'Buzzy Bees',
  '1.14': 'Village & Pillage', '1.13': 'Update Aquatic', '1.12': 'World of Color', '1.11': 'Exploration Update', '1.10': 'Frostburn Update',
  '1.9': 'Combat Update', '1.8': 'Bountiful Update', '1.7': 'The Update that Changed the World' };
const newerThan = (a, b) => { const x = a.split('.').map(Number), y = b.split('.').map(Number); for (let i = 0; i < 3; i++) { if ((x[i] || 0) !== (y[i] || 0)) return (x[i] || 0) > (y[i] || 0); } return false; };
const groupKey = id => id.split('.').slice(0, 2).join('.');
function dropName(v) {
  if (DROPS[v]) return DROPS[v];
  if (DROPS[groupKey(v)]) return DROPS[groupKey(v)];
  const n = st.notes[v] || st.notes[groupKey(v)]; const m = n && /[:–-]\s*([^:–-]+)$/.exec(n.title || '');
  return m && !/\d/.test(m[1]) ? m[1].trim() : '';
}
// Official drop key art from minecraft.net (loaded at runtime). Patch-note screenshots are the fallback.
const KEYART_BASE = 'https://www.minecraft.net/content/dam/minecraftnet/games/minecraft/';
const KEYART = { 'Deep Freeze': 'key-art/Minecraft_DeepFreeze_NetBlog_1170x500.jpg', 'Wilderness Bound': 'key-art/Minecraft_WildernessBound.Net_1170x500.jpg',
  'Chaos Cubed': 'screenshots/MCV_SummerDropKeyArt_NetBlogEditorial_1170x500.jpg', 'Tiny Takeover': 'key-art/Tiny%20Takeover_keyart_1170x500.jpg',
  'Mounts of Mayhem': 'key-art/MCV_MountsOfMayhem_Launch_editorial_1170x500.jpg', 'The Copper Age': 'key-art/Minecraft_Fall_Drop_Campaign_Key_Art_DotNet_Blog_Editorial_1170x500.jpg',
  'Chase the Skies': 'key-art/MCV_ChaseTheSkies_launch_Header_1170x500.jpg', 'Spring to Life': 'game-updates/MCV_SpringDrop_DotNet_Blog_Editorial_1170x500.jpg',
  'The Garden Awakens': 'key-art/MCV_holidaydrop_editorial_launch_1170x500.jpg', 'Bundles of Bravery': 'key-art/MCV_falldrop_launch_editorial_1170x500.jpg',
  'Tricky Trials': 'game-updates/Editorial_article_TrickyTrials_launch_1170x500.jpg', 'Trails & Tales': 'logos/logo_reveal_1170x500.jpg',
  'The Wild Update': 'key-art/Xbox_Minecraft_WildUpdate_Main_.Net_1170x500.jpg', 'Caves & Cliffs: Part II': 'key-art/CC2_KeyArt_1140x565.jpg',
  'Nether Update': 'key-art/nether-header.jpg' };
const keyArt = v => { const p = KEYART[dropName(v)]; return p ? KEYART_BASE + p : ''; };
const noteArt = v => { const n = [v, groupKey(v)].map(x => st.notes[x]).find(n => n && n.image); if (n) return n.image; const g = st.groups.find(g => g.key === groupKey(v)); return g && g.image; };
// Official update wallpapers, downloaded at build time into art/ (see tools/fetch_art.py).
const localKey = v => { const idx = st.art || {}; if (idx[v]) return v; const d = dropName(v);
  const same = Object.keys(idx).find(k => groupKey(k) === groupKey(v) && dropName(k) === d); return same || (idx[groupKey(v)] && dropName(groupKey(v)) === d ? groupKey(v) : ''); };
const ARTOVERRIDE = { '1.11': KEYART_BASE + KEYART['Tricky Trials'] };
const localArt = (v, kind) => { if (ARTOVERRIDE[groupKey(v)]) return ARTOVERRIDE[groupKey(v)]; const k = localKey(v); return k && (st.art[k] || []).includes(kind) ? `art/${k.replace(/\./g, '_')}-${kind}.webp` : ''; };
const OLDBLOCK = { '1.11': 'obsidian', '1.10': 'ice', '1.9': 'stone', '1.8': 'planks' };
const artFor = v => localArt(v, 'wide') || keyArt(v) || noteArt(v);
// CSS background with fallback: if the key art fails to load, the screenshot underneath shows.
// One <img> per card (bundled art first; web art only if none is bundled),
// trying the next source only if one fails. Stacking several big backgrounds on every card
// ran the WebView out of graphics memory, which blanked lower cards and their text.
const artList = (v, kind = 'wide') => { const l = localArt(v, kind) || localArt(v, 'wide'); return l ? [l] : [keyArt(v), noteArt(v)].filter(Boolean); };
function setArt(card, list) {
  if (!list.length) return;
  const img = document.createElement('img'); img.className = 'art'; img.alt = ''; img.draggable = false;
  let i = 0; img.onerror = () => { if (++i < list.length) img.src = list[i]; else img.remove(); };
  img.src = list[0]; card.prepend(img);
}

function toast(msg) { const t = $('#toast'); t.textContent = msg; t.classList.add('on'); clearTimeout(toast.h); toast.h = setTimeout(() => t.classList.remove('on'), 3800); }

function buildGroups(releases) {
  const map = new Map();
  releases.forEach(v => { const k = groupKey(v.id); if (!map.has(k)) map.set(k, []); map.get(k).push(v); });
  return [...map.entries()].map(([key, list]) => {
    list.sort((a, b) => (b.releaseTime || '').localeCompare(a.releaseTime || ''));
    const art = [key, ...list.map(v => v.id)].map(id => st.notes[id]).find(n => n && n.image);
    return { key, list, latest: list[0], image: art && art.image };
  }).sort((a, b) => (b.latest.releaseTime || '').localeCompare(a.latest.releaseTime || ''));
}
const groupPatch = g => { const p = load('patch:' + g.key); return g.list.some(v => v.id === p) ? p : g.latest.id; };
// Instance picture: a 3D block icon, or the player's own uploaded image (stored as a data URL).
const isPhoto = i => typeof i === 'string' && (i.startsWith('data:image/') || i.startsWith('pack/'));
const iconSrc = i => isPhoto(i) ? i : Blocks.cube(i || 'grass');
const iconTile = (in_, cls) => `<span class="${cls}${isPhoto(in_.icon) ? ' photo' : ''}" style="background:${esc(in_.color || COLORS[0])}"><img src="${esc(iconSrc(in_.icon))}" alt=""></span>`;
// Square-crop and shrink an uploaded picture so instances.json stays small.
function readPicture(file) {
  return new Promise((ok, fail) => {
    if (!file || !/^image\//.test(file.type)) return fail(new Error('Pick an image file (PNG, JPG, GIF or WebP).'));
    const url = URL.createObjectURL(file), img = new Image();
    img.onload = () => {
      const S = 160, c = document.createElement('canvas'); c.width = c.height = S; const x = c.getContext('2d');
      const m = Math.min(img.width, img.height); x.imageSmoothingEnabled = m > S; x.imageSmoothingQuality = 'high';
      x.drawImage(img, (img.width - m) / 2, (img.height - m) / 2, m, m, 0, 0, S, S);
      URL.revokeObjectURL(url); ok(c.toDataURL('image/png'));
    };
    img.onerror = () => { URL.revokeObjectURL(url); fail(new Error('That image could not be opened.')); };
    img.src = url;
  });
}
// Shrink a background picture to at most 1920 px, as a JPEG data URL.
function readBackground(file) {
  return new Promise((ok, fail) => {
    if (!file || !/^image\//.test(file.type)) return fail(new Error('Pick an image file (PNG, JPG, GIF or WebP).'));
    const url = URL.createObjectURL(file), img = new Image();
    img.onload = () => {
      const k = Math.min(1, 1920 / Math.max(img.width, img.height)), c = document.createElement('canvas');
      c.width = Math.max(1, Math.round(img.width * k)); c.height = Math.max(1, Math.round(img.height * k));
      const x = c.getContext('2d'); x.fillStyle = '#111522'; x.fillRect(0, 0, c.width, c.height);
      x.imageSmoothingQuality = 'high'; x.drawImage(img, 0, 0, c.width, c.height);
      URL.revokeObjectURL(url); ok(c.toDataURL('image/jpeg', .9));
    };
    img.onerror = () => { URL.revokeObjectURL(url); fail(new Error('That image could not be opened.')); };
    img.src = url;
  });
}

function setBg(url) {
  const ls = $$('#bg .layer');
  if (!url || (Array.isArray(url) && !url.filter(Boolean).length)) { ls.forEach(l => l.classList.remove('show')); return; }
  st.slot ^= 1; const l = ls[st.slot], o = ls[st.slot ^ 1];
  const urls = [].concat(url).filter(Boolean); let i = 0;
  const img = new Image(); img.onload = () => { l.style.backgroundImage = `url("${img.src}")`; l.classList.add('show'); o.classList.remove('show'); };
  img.onerror = () => { if (++i < urls.length) img.src = urls[i]; }; img.src = urls[0];
}

// ---------- tabs ----------
function tab(name) {
  $$('#tabs button').forEach(b => b.classList.toggle('on', b.dataset.tab === name));
  $$('.page').forEach(p => p.classList.toggle('on', p.id === name));
  document.documentElement.style.setProperty('--solid', name === 'home' ? 0 : 1);
  closePop();
  if (name === 'versions') renderAll();
  if (name === 'mods') renderModsPage();
  if (name === 'wardrobe') openWardrobe();
  if (name === 'settings' && window.renderSettings) renderSettings();
}
$$('#tabs button').forEach(b => b.onclick = () => tab(b.dataset.tab));
$('#moreBtn').onclick = () => $('#library').scrollIntoView({ behavior: 'smooth' });
$('#scrollHint').onclick = () => $('#library').scrollIntoView({ behavior: 'smooth' });
$('#home').addEventListener('scroll', e => document.documentElement.style.setProperty('--solid', Math.min(1, e.target.scrollTop / (e.target.clientHeight * .6))));
$('#wMin').onclick = () => rt().WindowMinimise();
$('#wMax').onclick = () => rt().WindowToggleMaximise();
$('#wClose').onclick = () => rt().Quit();

// ---------- what's selected: a plain version or one of your instances ----------
function selectVersion(g, version) {
  const v = version && g.list.some(x => x.id === version) ? version : groupPatch(g);
  st.target = { kind: 'version', group: g, version: v };
  store('target', 'v:' + v); afterSelect();
}
function selectInstance(in_) { st.target = { kind: 'instance', inst: in_ }; store('target', 'i:' + in_.id); afterSelect(); }
function afterSelect() { refreshHero(); renderShelf(); renderInstances(); markSelected(); }
function curVersion() { const t = st.target; return !t ? '' : t.kind === 'version' ? t.version : t.inst.mc; }

function refreshHero() {
  const t = st.target; if (!t) return;
  const v = curVersion(), installed = st.installed.some(i => i === v || i.endsWith('-' + v));
  $('#drop').textContent = dropName(v);
  if (t.kind === 'version') {
    const r = t.group.list.find(x => x.id === v);
    $('#heroTitle').textContent = v + (st.loader === 'fabric' ? ' Fabric' : '');
    $('#heroSub').textContent = r ? 'Released ' + day(r.releaseTime) : '';
    $('#chips').innerHTML = (st.groups[0] === t.group && v === t.group.latest.id ? '<span class="chip blue">Latest</span>' : '') + (installed ? '<span class="chip">Installed</span>' : '');
  } else {
    $('#heroTitle').textContent = t.inst.name;
    $('#heroSub').textContent = `Minecraft ${t.inst.mc}`;
    $('#chips').innerHTML = `<span class="chip blue">${LOADERS[t.inst.loader]}</span><span class="chip">${t.inst.official ? 'Official modpack' : 'Instance'}</span>`;
  }
  setBg([t.kind === 'instance' && t.inst.banner, localArt(v, 'wide'), keyArt(v), noteArt(v)]);
  if (!st.busy) $('#playLabel').textContent = 'Launch';
}

function versionCard(g, sub, kind) {
  const c = document.createElement('button'); c.className = 'card'; c.dataset.k = 'v:' + g.key;
  const v = groupPatch(g);
  c.innerHTML = `<small>${esc(sub || dropName(v) || 'Minecraft ' + g.key)}</small><b>${esc(v)}</b>`;
  const list = artList(g.latest.id, kind);
  if (list.length) setArt(c, list); else { c.classList.add('noart'); c.insertAdjacentHTML('afterbegin', `<img class="ph" src="${Blocks.icon(OLDBLOCK[g.key] || 'grass')}" alt="">`); }
  c.onclick = () => { selectVersion(g); if (!$('#home').classList.contains('on')) tab('home'); $('#home').scrollTo({ top: 0, behavior: 'smooth' }); };
  c.ondblclick = () => { selectVersion(g); $('#play').click(); };
  return c;
}
function instanceCard(in_) {
  const c = document.createElement('button'); c.className = 'card'; c.dataset.k = 'i:' + in_.id;
  c.innerHTML = `${iconTile(in_, 'ico')}<small>${esc(LOADERS[in_.loader])} · ${esc(in_.mc)}</small><b>${esc(in_.name)}</b>`;
  setArt(c, [in_.banner, ...artList(in_.mc)].filter(Boolean));
  c.onclick = () => selectInstance(in_);
  c.ondblclick = () => { selectInstance(in_); $('#play').click(); };
  return c;
}
function renderShelf() {
  const wrap = $('#cards'); wrap.innerHTML = '';
  const items = [...st.instances.slice(0, 1).map(i => ({ i })), ...st.groups.slice(0, 3).map(g => ({ g }))].slice(0, 3);
  const t = st.target;
  if (t && !items.some(x => (x.g && t.kind === 'version' && x.g === t.group) || (x.i && t.kind === 'instance' && x.i.id === t.inst.id)))
    items[items.length - 1] = t.kind === 'version' ? { g: t.group } : { i: t.inst };
  items.forEach(x => wrap.append(x.g ? versionCard(x.g) : instanceCard(x.i)));
  markSelected();
}
function markSelected() {
  const t = st.target, key = !t ? '' : t.kind === 'version' ? 'v:' + t.group.key : 'i:' + t.inst.id;
  $$('[data-k]').forEach(c => c.classList.toggle('sel', c.dataset.k === key));
}
function renderInstances() {
  const g = $('#instGrid'); g.innerHTML = '';
  if (!st.instances.length) { g.innerHTML = '<p class="empty">No instances yet. Make one to use Forge, Fabric, Quilt or NeoForge with your own mods.</p>'; return; }
  st.instances.forEach(in_ => {
    const b = document.createElement('button'); b.className = 'inst'; b.dataset.k = 'i:' + in_.id;
    b.innerHTML = `${iconTile(in_, 'ico')}<div><b>${esc(in_.name)}</b><small>${esc(LOADERS[in_.loader])} · ${esc(in_.mc)}</small></div>`;
    b.onclick = () => { selectInstance(in_); $('#home').scrollTo({ top: 0, behavior: 'smooth' }); };
    b.ondblclick = () => { selectInstance(in_); $('#play').click(); };
    g.append(b);
  });
  markSelected();
}
function renderHomeVersions() { const w = $('#homeVersions'); w.innerHTML = ''; st.groups.forEach(g => w.append(versionCard(g, dropName(g.latest.id) || day(g.latest.releaseTime), 'tall'))); markSelected(); }
function renderAll() {
  const q = $('#vq').value.trim().toLowerCase(), w = $('#allCards'); w.innerHTML = '';
  st.groups.filter(g => !q || g.list.some(v => v.id.includes(q)) || (dropName(g.latest.id) || '').toLowerCase().includes(q))
    .forEach(g => w.append(versionCard(g, dropName(g.latest.id) || day(g.latest.releaseTime), 'tall')));
  markSelected();
}
$('#vq').oninput = renderAll;

// ---------- options popover ----------
const pop = $('#pop');
function closePop() { pop.classList.remove('on'); $('#opts').classList.remove('on'); }
$('#opts').onclick = e => {
  e.stopPropagation();
  if (pop.classList.contains('on')) return closePop();
  const t = st.target; if (!t) return;
  const isV = t.kind === 'version';
  $('#popVersion').hidden = !isV; $('#popLoader').hidden = !isV; $('#mDelete').hidden = isV || !!(st.target.inst && st.target.inst.official);
  $('#popBg').hidden = $('#mDelete').hidden;
  if (!isV) { $('#iBgClear').hidden = !t.inst.banner; $('#iBg').textContent = t.inst.banner ? 'Change picture' : 'Choose picture'; }
  if (isV) { $('#patch').innerHTML = t.group.list.map(v => `<option value="${esc(v.id)}">${esc(v.id)}</option>`).join(''); $('#patch').value = t.version; }
  $('#mb').value = st.settings.memoryMB || 4096; $('#mbv').textContent = ($('#mb').value / 1024).toFixed(1) + ' GB';
  $('#buildInfo').textContent = st.build ? 'Launcher build ' + st.build : '';
  go().BoostOn().then(on => { $('#boost').checked = on; }).catch(() => {});
  go().HasMenuBackground().then(h => { $('#mBgClear').hidden = !h; $('#mBg').textContent = h ? 'Change picture' : 'Choose picture'; }).catch(() => {});
  const r = $('#opts').getBoundingClientRect(); pop.style.left = r.left + 'px'; pop.style.top = '';
  pop.classList.add('on'); pop.style.top = Math.max(90, r.top - pop.offsetHeight - 10) + 'px'; $('#opts').classList.add('on');
};
pop.onclick = e => e.stopPropagation();
async function saveInstanceBg(id, data) {
  await go().SetInstanceBackground(id, data); await loadInstances();
  const t = st.target, in_ = st.instances.find(x => x.id === id);
  if (in_ && t && t.kind === 'instance' && t.inst.id === id) selectInstance(in_);
}
$('#iBg').onclick = () => $('#iBgFile').click();
$('#iBgFile').onchange = async e => {
  const file = e.target.files[0], t = st.target; e.target.value = '';
  if (!file || !t || t.kind !== 'instance') return;
  try { await saveInstanceBg(t.inst.id, await readBackground(file)); closePop(); toast('Background changed'); } catch (err) { toast(String(err.message || err)); }
};
$('#iBgClear').onclick = async () => { try { await saveInstanceBg(st.target.inst.id, ''); closePop(); toast('Background reset'); } catch (err) { toast(String(err.message || err)); } };
$('#mBg').onclick = async () => { const r = await go().PickMenuBackground(); if (r === 'cancel') return; if (r) toast(r); else { toast('Menu background set. It shows next time you open Minecraft.'); $('#mBgClear').hidden = false; $('#mBg').textContent = 'Change picture'; } };
$('#mBgClear').onclick = async () => { await go().ClearMenuBackground(); $('#mBgClear').hidden = true; $('#mBg').textContent = 'Choose picture'; toast('Menu background reset'); };
document.addEventListener('click', closePop);
$('#patch').onchange = e => { const t = st.target; t.version = e.target.value; store('patch:' + t.group.key, t.version); store('target', 'v:' + t.version); refreshHero(); renderShelf(); };
$$('#loader button').forEach(b => b.onclick = () => { st.loader = b.dataset.l; $$('#loader button').forEach(x => x.classList.toggle('on', x === b)); store('loader', st.loader); refreshHero(); });
$('#rend') && ($('#rend').value = localStorage.getItem('renderer') || 'ask');
if ($('#rend')) $('#rend').onchange = e => { const v = e.target.value; v === 'ask' ? localStorage.removeItem('renderer') : localStorage.setItem('renderer', v); toast('Renderer: ' + e.target.selectedOptions[0].text); };
if ($('#pvon')) { $('#pvon').checked = localStorage.getItem('pv') !== 'off'; $('#pvon').onchange = e => { localStorage.setItem('pv', e.target.checked ? 'on' : 'off'); toast(e.target.checked ? 'Valtic Voice on' : 'Valtic Voice off'); try { go().PvReport(e.target.checked, false, 0); } catch (x) {} }; }
$('#boost').onchange = e => { go().SetBoost(e.target.checked); toast(e.target.checked ? 'Valtic Boost on: performance mods are added next launch.' : 'Valtic Boost off: its mods are removed next launch.'); };
$('#mb').oninput = e => $('#mbv').textContent = (e.target.value / 1024).toFixed(1) + ' GB';
$('#mb').onchange = e => { st.settings.memoryMB = +e.target.value; go().SaveSettings(st.settings); };
$('#mFolder').onclick = () => { const t = st.target; t.kind === 'instance' ? go().OpenInstanceFolder(t.inst.id) : go().OpenGameFolder(t.version); };
$('#mDelete').onclick = () => {
  const in_ = st.target.inst; closePop();
  modal(`<h2>Delete ${esc(in_.name)}?</h2><p>It disappears from the launcher. Its folder (worlds and mods) is kept on your PC.</p><div class="row"><button class="btn" id="dNo">Cancel</button><button class="btn danger" id="dYes">Delete</button></div>`);
  $('#dNo').onclick = closeModal;
  $('#dYes').onclick = async () => { await go().DeleteInstance(in_.id); closeModal(); await loadInstances(); if (st.groups[0]) selectVersion(st.groups[0]); };
};

// ---------- launching ----------
function setProgress(p) {
  const bar = $('#bar2'), fill = $('#bar2 i'), s = $('#status');
  bar.classList.add('on'); s.classList.remove('err');
  s.textContent = p.total > 0 ? `${p.stage} ${p.done}/${p.total}` : p.stage;
  if (p.total > 0) { bar.classList.remove('sweep'); fill.style.width = Math.round(p.done / p.total * 100) + '%'; }
  else { bar.classList.add('sweep'); fill.style.width = ''; }
}
function setBusy(b) { st.busy = b; $('#play').classList.toggle('stop', b); $('#playLabel').textContent = b ? 'Stop' : 'Launch'; }
function showErr(msg) { $('#bar2').classList.remove('on'); const s = $('#status'); s.classList.add('err'); s.textContent = msg; }
$('#play').onclick = async () => {
  if (st.busy) { go().Stop(); return; }
  if (!st.session) { login(); return; }
  const t = st.target; if (!t) return;
  const mc = t.kind === 'instance' ? t.inst.mc : t.version;
  const ld = t.kind === 'instance' ? t.inst.loader : (st.loader === 'fabric' ? 'fabric' : 'vanilla');
  let r = 'opengl';
  if (await go().VulkanOK(mc, ld)) {
    r = localStorage.getItem('renderer') || await askRenderer();
    if (!r) return;
  }
  go().SetRenderer(r);
  setBusy(true); setProgress({ stage: r === 'vulkan' ? 'Preparing Minecraft (Vulkan)…' : 'Preparing Minecraft…', done: 0, total: 0 });
  const err = t.kind === 'instance' ? await go().PlayInstance(t.inst.id) : await go().Play(t.version, st.loader === 'fabric');
  if (err) { setBusy(false); showErr(err); }
};

function askRenderer() {
  return new Promise(res => {
    const m = document.createElement('div'); m.className = 'rpick';
    m.innerHTML = `<div class="rbox"><h3>How do you want to start?</h3>
      <button data-r="vulkan" class="rbtn rec"><b>Vulkan</b><span>Recommended · usually more FPS</span></button>
      <button data-r="opengl" class="rbtn"><b>OpenGL</b><span>Classic renderer · works with every mod and shader</span></button>
      <label class="rrem"><input type="checkbox"> Remember my choice</label>
      <a class="rcancel">Cancel</a></div>`;
    document.body.append(m); requestAnimationFrame(() => m.classList.add('on'));
    const done = v => { if (v && m.querySelector('input').checked) localStorage.setItem('renderer', v); m.classList.remove('on'); setTimeout(() => m.remove(), 200); res(v); };
    m.querySelectorAll('.rbtn').forEach(b => b.onclick = () => done(b.dataset.r));
    m.querySelector('.rcancel').onclick = () => done(null);
    m.onclick = e => { if (e.target === m) done(null); };
  });
}

// ---------- Update now: blue snow on hover (button only exists when an update is ready) ----------
const ub = $('#updateBtn'); let snowTimer;
function flake() {
  const f = document.createElement('i'); f.className = 'flake';
  const size = 2 + Math.random() * 3, dur = 1.1 + Math.random() * 1.1;
  f.style.width = f.style.height = size + 'px'; f.style.left = Math.random() * ub.offsetWidth + 'px';
  f.style.setProperty('--drift', (Math.random() * 14 - 7) + 'px'); f.style.animationDuration = dur + 's';
  if (Math.random() < .3) f.style.background = '#d6e6ff';
  $('.snow', ub).append(f); setTimeout(() => f.remove(), dur * 1000 + 50);
}
ub.onmouseenter = () => { for (let i = 0; i < 4; i++) setTimeout(flake, i * 60); snowTimer = setInterval(flake, 90); };
ub.onmouseleave = () => clearInterval(snowTimer);
ub.onclick = async () => { const msg = await go().InstallUpdate(); if (msg) toast(msg); else { $('.ulabel', ub).textContent = 'Updating…'; ub.disabled = true; } };

// ---------- New Instance ----------
$('#newInst').onclick = () => {
  const d = { name: '', mc: st.releases[0] ? st.releases[0].id : '', loader: 'fabric', icon: Blocks.names[Math.floor(Math.random() * Blocks.names.length)], color: COLORS[Math.floor(Math.random() * COLORS.length)] };
  modal(`<div class="mhead"><h2>New instance</h2><button class="x" id="niX"><svg viewBox="0 0 24 24"><path d="M6 6l12 12M18 6L6 18"/></svg></button></div>
    <div class="ni">
      <div class="niprev"><span class="big" id="niBig"><img id="niImg" alt=""></span><input type="file" id="niFile" accept="image/png,image/jpeg,image/gif,image/webp" hidden><b id="niName">New instance</b></div>
      <div>
        <label class="field">Name<input type="text" id="niN" maxlength="40" placeholder="My modpack"></label>
        <label class="field">Minecraft version<select id="niV">${st.releases.map(v => `<option>${esc(v.id)}</option>`).join('')}</select></label>
        <div class="field">Loader<div class="seg" id="niL">${Object.entries(LOADERS).map(([k, n]) => `<button data-l="${k}">${n}</button>`).join('')}</div></div>
        <div class="field">Picture<div class="icons" id="niI"><button class="upl" id="niUp" title="Use your own image"><svg viewBox="0 0 24 24"><path d="M12 16V5M7 10l5-5 5 5M5 19h14"/></svg><span>Upload</span></button>${Blocks.names.map(n => `<button data-i="${n}" title="${n}"><img src="${Blocks.cube(n)}" alt=""></button>`).join('')}</div></div>
        <div class="field">Picture colour<div class="colors" id="niC">${COLORS.map(c => `<button class="sw" data-c="${c}" style="background:${c}"></button>`).join('')}<button class="btn" id="niR">Random</button></div></div>
        <div class="field">Home background<div class="nibg" id="niBg" hidden></div><div class="colors"><button class="btn" id="niBgPick">Choose picture</button><button class="btn" id="niBgClear" hidden>Reset</button></div><input type="file" id="niBgFile" accept="image/png,image/jpeg,image/gif,image/webp" hidden></div>
      </div>
    </div>
    <div class="row"><button class="btn" id="niCancel">Cancel</button><button class="btn blue" id="niOk">Create instance</button></div>`, 'wide');
  const sync = () => {
    $('#niBig').style.background = d.color; $('#niImg').src = iconSrc(d.icon); $('#niBig').classList.toggle('photo', isPhoto(d.icon)); $('#niName').textContent = d.name || 'New instance';
    $$('#niL button').forEach(b => b.classList.toggle('on', b.dataset.l === d.loader));
    $$('#niI button[data-i]').forEach(b => b.classList.toggle('on', b.dataset.i === d.icon));
    $('#niUp').classList.toggle('on', isPhoto(d.icon)); if (isPhoto(d.icon)) $('#niUp').style.backgroundImage = `url("${d.icon}")`;
    $('#niBg').hidden = $('#niBgClear').hidden = !d.bg; $('#niBg').style.backgroundImage = d.bg ? `url("${d.bg}")` : ''; $('#niBgPick').textContent = d.bg ? 'Change picture' : 'Choose picture';
    $$('#niC .sw').forEach(b => b.classList.toggle('on', b.dataset.c === d.color));
  };
  $('#niV').value = d.mc; sync();
  $('#niN').oninput = e => { d.name = e.target.value; sync(); };
  $('#niV').onchange = e => d.mc = e.target.value;
  $$('#niL button').forEach(b => b.onclick = () => { d.loader = b.dataset.l; sync(); });
  $$('#niI button[data-i]').forEach(b => b.onclick = () => { d.icon = b.dataset.i; sync(); });
  $('#niUp').onclick = () => $('#niFile').click();
  $('#niBig').onclick = () => $('#niFile').click(); $('#niBig').title = 'Click to use your own image';
  $('#niFile').onchange = async e => { try { d.icon = await readPicture(e.target.files[0]); sync(); } catch (err) { toast(err.message); } e.target.value = ''; };
  $$('#niC .sw').forEach(b => b.onclick = () => { d.color = b.dataset.c; sync(); });
  $('#niR').onclick = () => { d.color = '#' + Math.floor(Math.random() * 0xffffff).toString(16).padStart(6, '0'); sync(); };
  $('#niBgPick').onclick = () => $('#niBgFile').click();
  $('#niBgFile').onchange = async e => { const f = e.target.files[0]; e.target.value = ''; if (!f) return; try { d.bg = await readBackground(f); if ($('#niBg')) sync(); } catch (err) { toast(err.message); } };
  $('#niBgClear').onclick = () => { d.bg = ''; sync(); };
  $('#niX').onclick = $('#niCancel').onclick = closeModal;
  $('#niOk').onclick = async () => {
    try { const in_ = await go().CreateInstance(d.name, d.mc, d.loader, d.icon, d.color); closeModal(); let bgErr = ''; if (d.bg) { try { await go().SetInstanceBackground(in_.id, d.bg); } catch (e) { bgErr = String(e); } } await loadInstances(); selectInstance(st.instances.find(x => x.id === in_.id) || in_); $('#home').scrollTo({ top: 0, behavior: 'smooth' }); toast(bgErr ? `${in_.name} is ready, but its background wasn't saved: ${bgErr}` : `${in_.name} is ready. It installs when you first launch it.`); }
    catch (e) { toast(String(e)); }
  };
  setTimeout(() => $('#niN').focus(), 50);
};
async function loadInstances() { try { st.instances = await go().ListInstances() || []; } catch (e) { st.instances = []; } renderInstances(); renderShelf(); }

// ---------- Browse: mods, shader packs, resource packs, data packs ----------
const KINDS = { mod: 'mods', shader: 'shader packs', resourcepack: 'resource packs', datapack: 'data packs' };
st.browse = { kind: 'mod', target: '', world: '' };
function browseTargets() {
  const list = st.instances.map(in_ => ({ id: 'i:' + in_.id, name: in_.name, sub: `${LOADERS[in_.loader]} · ${in_.mc}`, loader: in_.loader, mc: in_.mc, inst: in_ }));
  const t = st.target;
  if (t && t.kind === 'version') list.unshift({ id: 'v:' + t.version, name: t.version, sub: 'Default · Fabric', loader: 'fabric', mc: t.version, version: true });
  return list;
}
function renderModsPage() {
  const b = st.browse, targets = browseTargets(), pick = $('#instPick');
  $$('#kinds button').forEach(x => x.classList.toggle('on', x.dataset.k === b.kind));
  pick.innerHTML = '';
  if (!targets.length) { $('#modHint').textContent = 'Pick a version on Home or make an instance first.'; $('#mgrid').innerHTML = ''; $('#worldPick').hidden = true; return; }
  const cur = st.target && (st.target.kind === 'version' ? 'v:' + st.target.version : 'i:' + st.target.inst.id);
  if (!targets.some(x => x.id === b.target)) b.target = targets.some(x => x.id === cur) ? cur : targets[0].id;
  targets.forEach(x => {
    const el = document.createElement('button'); el.className = 'pickchip' + (x.id === b.target ? ' on' : '');
    el.innerHTML = `${x.inst ? iconTile(x.inst, 'mini') : `<span class="mini" style="background:#2236cc"><img src="${Blocks.cube('grass')}" alt=""></span>`}<span><b>${esc(x.name)}</b><small>${esc(x.sub)}</small></span>`;
    el.onclick = () => { b.target = x.id; b.world = ''; renderModsPage(); };
    pick.append(el);
  });
  const t = targets.find(x => x.id === b.target);
  const wp = $('#worldPick');
  if (b.kind === 'datapack') {
    const worlds = []; wp.hidden = false; wp.innerHTML = '<span class="wlabel">World</span>';
    go().ListWorlds(b.target).then(ws => {
      ws = ws || [];
      if (!ws.length) { wp.innerHTML = '<span class="wlabel">No worlds yet: play this once and make a world, then come back.</span>'; return; }
      if (!ws.includes(b.world)) b.world = ws[0];
      ws.forEach(w => { const c = document.createElement('button'); c.className = 'wchip' + (w === b.world ? ' on' : ''); c.textContent = w; c.onclick = () => { b.world = w; renderModsPage(); }; wp.append(c); });
      searchMods();
    });
  } else wp.hidden = true;
  const where = t.version ? `Minecraft ${t.mc} (launches with Fabric once it has mods)` : t.name;
  $('#modHint').textContent = b.kind === 'mod' ? `${LOADERS[t.loader]} mods for ${t.mc}, straight into ${where}.`
    : b.kind === 'shader' ? `Shader packs for ${t.mc}. The shader mod (Iris or Oculus) is added for you.`
    : b.kind === 'resourcepack' ? `Resource packs for ${t.mc}. Turn them on in Options → Resource Packs in game.`
    : `Data packs for ${t.mc}. They go into the world you pick.`;
  if (b.kind !== 'datapack') searchMods();
}
$$('#kinds button').forEach(x => x.onclick = () => { st.browse.kind = x.dataset.k; renderModsPage(); });
let mt; $('#mq').oninput = () => { clearTimeout(mt); mt = setTimeout(searchMods, 350); };
$('#mInst').onchange = () => searchMods();
// "Installed": everything already in this folder, hover to delete
async function showInstalled() {
  const b = st.browse, grid = $('#mgrid');
  let files = []; try { files = await go().ListContentFiles(b.kind, b.target, b.world) || []; } catch (e) {}
  const q = $('#mq').value.trim().toLowerCase();
  files = files.filter(f => !q || f.name.toLowerCase().includes(q));
  grid.innerHTML = '';
  if (!files.length) { grid.innerHTML = `<p class="hint">No ${KINDS[b.kind]} installed here yet.</p>`; return; }
  files.forEach(f => {
    const d = document.createElement('div'); d.className = 'mod inst';
    d.innerHTML = `<span class="noicon tick"><svg viewBox="0 0 24 24"><path d="M5 12.5l4.5 4.5L19 7.5"/></svg></span><div><b>${esc(f.name)}</b><p>${esc(f.file)}</p>${f.boost ? '<small>Added by Valtic Boost · turn Boost off in settings to remove it</small>' : '<small>Installed</small>'}</div>
      ${f.boost ? '' : '<button class="dl del"><svg viewBox="0 0 24 24"><path d="M4 7h16M9 7V4h6v3M6 7l1 13h10l1-13"/></svg>Delete</button>'}`;
    const del = d.querySelector('.del');
    if (del) del.onclick = async () => {
      if (!del.classList.contains('sure')) { del.classList.add('sure'); del.lastChild.textContent = 'Click to confirm'; setTimeout(() => { if (del.isConnected) { del.classList.remove('sure'); del.lastChild.textContent = 'Delete'; } }, 3000); return; }
      del.disabled = true;
      const e = await go().RemoveContentFile(b.kind, b.target, b.world, f.file);
      if (e) { toast(e); del.disabled = false; return; }
      d.classList.add('gone'); setTimeout(() => d.remove(), 250); toast(f.name + ' deleted');
    };
    grid.append(d);
  });
}
async function searchMods() {
  const b = st.browse; if (!b.target) return;
  if ($('#mInst').checked) { if (b.kind === 'datapack' && !b.world) { $('#mgrid').innerHTML = ''; return; } return showInstalled(); }
  if (b.kind === 'datapack' && !b.world) { $('#mgrid').innerHTML = ''; return; }
  const grid = $('#mgrid'); grid.innerHTML = '<p class="hint">Searching Modrinth…</p>';
  const key = b.kind + b.target + b.world + $('#mq').value; searchMods.key = key;
  let have = []; try { have = await go().InstalledContent(b.kind, b.target, b.world) || []; } catch (e) {}
  try {
    const hits = await go().SearchContent($('#mq').value, b.kind, b.target);
    if (searchMods.key !== key) return;
    grid.innerHTML = '';
    (hits || []).forEach(h => {
      const d = document.createElement('div'); d.className = 'mod';
      const got = have.includes(h.ID);
      d.innerHTML = `${h.Icon ? `<img src="${esc(h.Icon)}" alt="">` : '<span class="noicon"></span>'}<div><b>${esc(h.Title)}</b><p>${esc(h.Description)}</p><small>${(h.Downloads / 1e6 >= 1 ? (h.Downloads / 1e6).toFixed(1) + 'M' : Math.round(h.Downloads / 1e3) + 'K')} downloads</small></div>
        <button class="dl${got ? ' done' : ''}"${got ? ' disabled' : ''}>${got ? 'Installed' : '<svg viewBox="0 0 24 24"><path d="M12 4v11M7 10l5 5 5-5M5 20h14"/></svg>Download'}</button>`;
      const btn = d.querySelector('.dl');
      btn.onclick = async () => {
        btn.disabled = true; btn.textContent = 'Downloading…';
        try {
          const files = await go().InstallContent(h.ID, b.kind, b.target, b.world) || [];
          btn.classList.add('done'); btn.textContent = 'Installed';
          let msg = files.length > 1 && b.kind === 'mod' ? `${h.Title} + ${files.length - 1} required mod${files.length > 2 ? 's' : ''} added` : `${h.Title} added`;
          if (b.target.startsWith('v:') && (b.kind === 'mod' || b.kind === 'shader') && st.loader !== 'fabric') {
            st.loader = 'fabric'; store('loader', 'fabric'); $$('#loader button').forEach(x => x.classList.toggle('on', x.dataset.l === 'fabric')); refreshHero();
            msg += ' · switched to Fabric so it loads';
          }
          toast(msg);
        } catch (e) { btn.disabled = false; btn.innerHTML = '<svg viewBox="0 0 24 24"><path d="M12 4v11M7 10l5 5 5-5M5 20h14"/></svg>Download'; toast(String(e)); }
      };
      grid.append(d);
    });
    if (!hits || !hits.length) grid.innerHTML = `<p class="hint">No ${KINDS[b.kind]} match that.</p>`;
  } catch (e) { grid.innerHTML = `<p class="hint">${esc(/vanilla|pick|need/.test(String(e)) ? String(e).replace(/^Error:\s*/, '') : "Couldn't reach Modrinth.")}</p>`; }
}

// ---------- account ----------
function modal(html, cls) { const b = $('#modalBox'); b.className = 'box' + (cls ? ' ' + cls : ''); b.innerHTML = html; $('#modal').classList.add('on'); }
function closeModal() { $('#modal').classList.remove('on'); if (editViewer) { editViewer.destroy(); editViewer = null; } }
$('#modal').onclick = e => { if (e.target.id === 'modal') closeModal(); };
async function login() {
  try {
    const d = await go().StartLogin();
    modal(`<h2>Sign in with Microsoft</h2><p>Enter this code on Microsoft's page. Your password stays with Microsoft.</p><div class="code">${esc(d.user_code)}</div><div class="row"><button class="btn" id="mOpen">Open page again</button><button class="btn" id="mCancel">Cancel</button></div>`);
    $('#mOpen').onclick = () => go().OpenURL(d.verification_uri); $('#mCancel').onclick = closeModal;
    go().OpenURL(d.verification_uri);
  } catch (e) { toast(String(e)); }
}
function applySession(s) {
  st.session = s; $('#acct').title = s ? s.name : 'Sign in';
  const x = $('#acctHead').getContext('2d'); x.clearRect(0, 0, 8, 8);
  if (s && s.skin) { const img = new Image(); img.crossOrigin = 'anonymous'; img.onload = () => { x.imageSmoothingEnabled = false; x.drawImage(img, 8, 8, 8, 8, 0, 0, 8, 8); x.drawImage(img, 40, 8, 8, 8, 0, 0, 8, 8); }; img.src = s.skin; }
  if ($('#wardrobe').classList.contains('on')) openWardrobe();
}
$('#acct').onclick = () => {
  if (!st.session) return login();
  modal(`<h2>${esc(st.session.name)}</h2><p>Signed in with Microsoft.</p><div class="row"><button class="btn" id="mOut">Sign out</button><button class="btn blue" id="mClose">Close</button></div>`);
  $('#mClose').onclick = closeModal; $('#mOut').onclick = async () => { await go().SignOut(); applySession(null); closeModal(); };
};

// ---------- Wardrobe ----------
let mainViewer = null, editViewer = null;
const activeCape = () => { if (st.vcape) return st.vcape; const s = st.session; const c = s && (s.capes || []).find(c => c.active); return c ? c.url : null; };
async function openWardrobe() {
  const s = st.session;
  $('#wName').textContent = s ? s.name : 'Not signed in';
  try { st.skins = await go().ListSkins() || []; } catch (e) { st.skins = []; }
  const active = st.skins.find(k => k.active);
  const skin = s && s.skin ? s.skin : active && active.data;
  const slim = s ? (s.variant || '').toLowerCase() === 'slim' : active && active.variant === 'slim';
  if (!mainViewer) mainViewer = Skin3D.create($('#viewer'), { skin, slim, cape: activeCape(), scale: 11, drag: true, yaw: -24 });
  else mainViewer.set({ skin, slim, cape: activeCape() });
  renderSkins();
  renderValticCapes();
}
function renderSkins() {
  const q = $('#sq').value.trim().toLowerCase(), g = $('#savedSkins'); g.innerHTML = '';
  const list = st.skins.filter(k => !q || k.name.toLowerCase().includes(q));
  if (!list.length) { g.innerHTML = `<p class="empty">${st.skins.length ? 'No skins match that.' : 'No saved skins yet. Use Add skin to upload a PNG.'}</p>`; return; }
  list.forEach(k => {
    const c = document.createElement('div'); c.className = 'skincard' + (k.active ? ' active' : '');
    c.innerHTML = `${k.active ? '<span class="tick"><svg viewBox="0 0 24 24"><path d="M5 12l5 5 9-10"/></svg></span>' : ''}<div class="mini3d"></div><span class="cap">${esc(k.name)}</span>
      <div class="act">${k.active ? '' : '<button class="use">Use</button>'}<button class="ed">Edit</button></div>`;
    g.append(c);
    Skin3D.create($('.mini3d', c), { skin: k.data, slim: k.variant === 'slim', scale: 6, still: true, yaw: -24, pitch: -4 });
    const use = $('.use', c); if (use) use.onclick = () => applySkin(k.id, k.data, k.variant, currentCapeId(), use);
    $('.ed', c).onclick = () => editSkin(k);
  });
}
$('#sq').oninput = renderSkins;
$$('.sect').forEach(b => b.onclick = () => b.classList.toggle('closed'));
const currentCapeId = () => { const s = st.session; const c = s && s.capes.find(c => c.active); return c ? c.id : ''; };
async function applySkin(id, data, variant, capeId, btn) {
  if (!st.session) { login(); return; }
  if (btn) { btn.disabled = true; btn.textContent = 'Applying…'; }
  try { await go().ApplySkin(id, data, variant, capeId); toast('Skin updated'); await openWardrobe(); }
  catch (e) { toast(String(e)); if (btn) { btn.disabled = false; btn.textContent = 'Use'; } }
}
$('#addSkin').onclick = async () => {
  try { const data = await go().PickSkinFile(); if (!data) return; editSkin({ id: '', name: '', variant: 'classic', data }, true); }
  catch (e) { toast(String(e)); }
};
$('#editCurrent').onclick = e => {
  e.stopPropagation();
  const active = st.skins.find(k => k.active) || st.skins[0];
  if (active) editSkin(active); else $('#addSkin').click();
};

// Edit skin window, laid out like Modrinth's: preview left, texture / arm style / cape right.
function editSkin(k, isNew) {
  const d = { id: k.id, name: k.name, variant: k.variant === 'slim' ? 'slim' : 'classic', data: k.data, cape: currentCapeId() };
  const capes = st.session ? st.session.capes : [];
  modal(`<div class="mhead"><h2>${isNew ? 'Add skin' : 'Editing skin'}</h2><button class="x" id="esX"><svg viewBox="0 0 24 24"><path d="M6 6l12 12M18 6L6 18"/></svg></button></div>
    <div class="es">
      <div><div class="viewer" id="esView"></div><div class="dragnote"><svg viewBox="0 0 24 24"><path d="M5 12h14M5 12l3-3M5 12l3 3M19 12l-3-3M19 12l-3 3"/></svg>Drag to rotate</div></div>
      <div>
        <h3>Name</h3><label class="field"><input type="text" id="esN" maxlength="32" placeholder="My skin" value="${esc(d.name)}"></label>
        <h3>Texture</h3><button class="btn" id="esTex"><svg viewBox="0 0 24 24"><path d="M12 16V4M7 9l5-5 5 5M5 20h14"/></svg>Replace texture</button>
        <h3 style="margin-top:16px">Arm style</h3>
        <div class="radios"><button class="radio" data-v="classic"><i></i>Wide</button><button class="radio" data-v="slim"><i></i>Slim</button></div>
        <h3 style="margin-top:16px">Cape</h3>
        <div class="capegrid" id="esCapes"><button data-c="" class="none-b"><span class="none"><svg viewBox="0 0 24 24"><path d="M6 6l12 12M18 6L6 18"/></svg>None</span></button>${capes.map(c => `<button data-c="${esc(c.id)}" title="${esc(c.alias)}"><canvas width="10" height="16"></canvas></button>`).join('')}</div>
        ${capes.length ? '' : `<p class="hint" style="margin-top:8px">${st.session ? 'This account has no capes.' : 'Sign in to see your capes.'}</p>`}
      </div>
    </div>
    <div class="esfoot"><button class="btn" id="esCancel"><svg viewBox="0 0 24 24"><path d="M6 6l12 12M18 6L6 18"/></svg>Cancel</button><button class="btn blue" id="esSave"><svg viewBox="0 0 24 24"><path d="M5 4h11l3 3v13H5z"/><path d="M8 4v5h7V4M8 20v-6h8v6"/></svg>Save skin</button></div>`, 'skin');
  const capeUrl = id => { const c = capes.find(c => c.id === id); return c ? c.url : null; };
  editViewer = Skin3D.create($('#esView'), { skin: d.data, slim: d.variant === 'slim', cape: capeUrl(d.cape), scale: 10, drag: true });
  capes.forEach((c, i) => { const img = new Image(); img.crossOrigin = 'anonymous'; img.onload = () => { const cx = $$('#esCapes canvas')[i].getContext('2d'); cx.imageSmoothingEnabled = false; cx.drawImage(img, 1, 1, 10, 16, 0, 0, 10, 16); }; img.src = c.url; });
  const sync = () => { $$('.radio').forEach(r => r.classList.toggle('on', r.dataset.v === d.variant)); $$('#esCapes button').forEach(b => b.classList.toggle('on', b.dataset.c === d.cape)); };
  sync();
  $$('.radio').forEach(r => r.onclick = () => { d.variant = r.dataset.v; editViewer.set({ slim: d.variant === 'slim' }); sync(); });
  $$('#esCapes button').forEach(b => b.onclick = () => { d.cape = b.dataset.c; editViewer.set({ cape: capeUrl(d.cape) }); sync(); });
  $('#esTex').onclick = async () => { try { const data = await go().PickSkinFile(); if (data) { d.data = data; editViewer.set({ skin: data }); } } catch (e) { toast(String(e)); } };
  const closeEdit = () => { if (editViewer) { editViewer.destroy(); editViewer = null; } closeModal(); };
  $('#esX').onclick = $('#esCancel').onclick = closeEdit;
  $('#esSave').onclick = async () => {
    const btn = $('#esSave'); btn.disabled = true; btn.lastChild.textContent = 'Saving…';
    try {
      const saved = await go().SaveSkin(d.id, $('#esN').value.trim(), d.variant, d.data);
      if (st.session) await go().ApplySkin(saved.id, d.data, d.variant, d.cape);
      closeEdit(); toast(st.session ? 'Skin saved and applied' : 'Skin saved. Sign in to apply it.'); openWardrobe();
    } catch (e) { toast(String(e)); btn.disabled = false; btn.lastChild.textContent = 'Save skin'; }
  };
}

// ---------- boot ----------
async function init() {
  rt().EventsOn('update', u => {
    if (u.stage === 'downloading') toast(`Updating to build ${u.build}…`);
    if (u.stage === 'restarting') toast('Installing update, restarting…');
    if (u.stage === 'ready') { ub.hidden = false; ub.title = `Build ${u.build} is ready`; }
    if (u.stage === 'failed') { toast('Update failed: ' + u.error); ub.disabled = false; $('.ulabel', ub).textContent = 'Update now'; }
  });
  rt().EventsOn('progress', setProgress);
  rt().EventsOn('running', () => { window.__paused = true; document.body.classList.add('gamerun'); $('#bar2').classList.remove('on'); $('#status').textContent = 'Minecraft is running.'; });
  rt().EventsOn('exited', () => { window.__paused = false; document.body.classList.remove('gamerun'); setBusy(false); $('#bar2').classList.remove('on'); if (!$('#status').classList.contains('err')) $('#status').textContent = ''; });
  rt().EventsOn('error', m => { setBusy(false); showErr(m); });
  rt().EventsOn('login', r => { closeModal(); if (r.error) toast(r.error); else applySession(r.session); });
  try { st.build = await go().BuildNumber(); } catch (e) {}
  const showPending = async () => { try { const n = await go().PendingUpdate(); if (n) { ub.hidden = false; ub.title = `Build ${n} is ready`; } } catch (e) {} };
  showPending(); setInterval(showPending, 60000);
  try { st.art = await (await fetch('art/index.json')).json(); } catch (e) { st.art = {}; }
  const b = await go().Boot(); st.settings = b.settings; st.installed = b.installed || []; applySession(b.session); setBusy(b.busy);
  if (load('loader') === 'fabric') { st.loader = 'fabric'; $$('#loader button').forEach(x => x.classList.toggle('on', x.dataset.l === 'fabric')); }
  const [m, a] = await Promise.allSettled([go().Versions(), go().Art()]);
  if (a.status === 'fulfilled') (a.value || []).forEach(e => { if (e.version && !st.notes[e.version]) st.notes[e.version] = e; });
  if (m.status === 'fulfilled') { st.releases = m.value.versions.filter(v => v.type === 'release' && newerThan(v.id, '1.11.1')).sort((x, y) => (y.releaseTime || '').localeCompare(x.releaseTime || '')); st.groups = buildGroups(st.releases); }
  await loadInstances();
  renderHomeVersions();
  const want = 'i:valtic-smp'; // the official pack is selected every time the launcher opens
  const inst = want.startsWith('i:') && st.instances.find(i => i.id === want.slice(2));
  if (inst) selectInstance(inst);
  else { const v = want.slice(2); const g = st.groups.find(g => g.list.some(x => x.id === v)) || st.groups[0]; if (g) selectVersion(g, v); }
  if (m.status !== 'fulfilled') showErr('Couldn\'t load the version list. Check your connection.');
}
window.VL = { st, toast, esc };
window.addEventListener('DOMContentLoaded', () => (window.go ? Promise.resolve() : new Promise(r => setTimeout(r, 200))).then(init));

// ---------- Valtic capes ----------
const CAPE_NAMES = { og: 'OG Cape', xmas26: 'Christmas 2026' };
const CAPE_FRAMES = { xmas26: 8 };
async function loadValticCape() {
  try {
    const ci = await go().MyCapes();
    st.vcapes = ci; st.vcapeErr = '';
    st.vcape = ci && ci.equipped ? await go().CapeImage(ci.equipped) : null;
  } catch (e) { st.vcapes = null; st.vcape = null; st.vcapeErr = String(e && e.message || e || ''); }
  return st.vcapes;
}
async function renderValticCapes() {
  const g = $('#valticCapes'); if (!g) return;
  const ci = await loadValticCape();
  try { if (mainViewer) mainViewer.set({ cape: activeCape() }); } catch (e) {}
  g.innerHTML = '';
  if (!ci) { g.innerHTML = '<p class="empty">Couldn\'t load your Valtic capes' + (st.vcapeErr ? ' (' + esc(st.vcapeErr) + ')' : '') + '. <a class="replay" id="vcRetry">Try again</a></p>'; const r = $('#vcRetry'); if (r) r.onclick = renderValticCapes; return; }
  if (!ci.owned.length) { g.innerHTML = '<p class="empty">No Valtic capes yet. The first 10 players on Valtic Launcher got the OG Cape.</p>'; return; }
  for (const id of ci.owned) {
    const url = await go().CapeImage(id), on = ci.equipped === id;
    const c = document.createElement('div'); c.className = 'vcape' + (on ? ' on' : '');
    c.innerHTML = `<div class="art" style="background-image:url('${url}')"></div><b>${esc(CAPE_NAMES[id] || id)}</b>${id === 'og' && ci.rank ? `<small>#${ci.rank} of 10</small>` : ''}${id === 'xmas26' ? '<small>Only given out on 25 Dec 2026</small>' : ''}<button class="btn ${on ? '' : 'blue'}">${on ? 'Take off' : 'Equip'}</button>`;
    $('button', c).onclick = async () => { const e = await go().SetValticCape(on ? '' : id); if (e) toast(e); else { toast(on ? 'Cape taken off' : 'Cape equipped'); renderValticCapes(); } };
    if (id === 'og' || id === 'xmas26') { const r = document.createElement('a'); r.className = 'replay'; r.textContent = 'Watch unlock'; r.onclick = () => showCapeUnlock(id, ci, true); c.append(r); }
    if (CAPE_FRAMES[id]) animateCapeArt($('.art', c), id);
    g.append(c);
  }
}
// Animated capes: cycle the frames on the wardrobe card
const capeFrameUrls = {};
async function animateCapeArt(el, id) {
  const n = CAPE_FRAMES[id];
  if (!capeFrameUrls[id]) { capeFrameUrls[id] = []; for (let i = 0; i < n; i++) capeFrameUrls[id].push(await go().CapeImage(id + '_' + i)); }
  let f = 0;
  const t = setInterval(() => { if (!el.isConnected) { clearInterval(t); return; } f = (f + 1) % n; el.style.backgroundImage = `url('${capeFrameUrls[id][f]}')`; }, 180);
}
const CAPE_UNLOCK = {
  og: { key: 'ogCapeSeen2', badge: ci => 'OG #' + (ci.rank || 1) + ' OF 10', title: 'You unlocked the OG Cape', text: 'One of the first 10 players on Valtic Launcher. Only 10 will ever exist, and every Valtic player will see it on your back.' },
  xmas26: { key: 'xmasCapeSeen26', badge: () => 'CHRISTMAS 2026', title: 'You unlocked the Christmas Cape', text: 'Only players who came online on 25 December 2026 get this animated cape. It will never be given out again.' }
};
// The unlock animation the first time you own a cape
async function checkCapeUnlock(tries, force) {
  let ci = null;
  try { ci = await loadValticCape(); } catch (e) {}
  // not signed in to Valtic friends yet: keep checking (it can take a while after start-up)
  if (!ci) { if (!force && (tries || 0) < 120) setTimeout(() => checkCapeUnlock((tries || 0) + 1), 10000); return; }
  for (const id of ['xmas26', 'og']) if (ci.owned.includes(id) && !localStorage.getItem(CAPE_UNLOCK[id].key)) return showCapeUnlock(id, ci);
  // the Christmas cape is granted while you're online on the day: look again in a minute
  if (!ci.owned.includes('xmas26') && (tries || 0) < 60) setTimeout(() => checkCapeUnlock((tries || 0) + 1), 60000);
}
async function showCapeUnlock(id, ci, force) {
  const u = CAPE_UNLOCK[id];
  if (!$('#capeUnlock').hidden) return;
  const box = $('#capeUnlock'); box.hidden = false;
  $('#cuBadge').textContent = u.badge(ci);
  $('#capeUnlock h1').textContent = u.title;
  $('#capeUnlock p').textContent = u.text;
  const s = st.session, active = (st.skins || []).find(k => k.active);
  const capeUrl = await go().CapeImage(id);
  const v = Skin3D.create($('#cuStage'), { skin: s && s.skin ? s.skin : active && active.data, slim: s && (s.variant || '').toLowerCase() === 'slim', cape: capeUrl, scale: 13, drag: true, yaw: 160 });
  const close = () => { box.hidden = true; $('#cuStage').innerHTML = ''; localStorage.setItem(u.key, '1'); if (!force) checkCapeUnlock(0); };
  $('#cuLater').onclick = close;
  $('#cuEquip').onclick = async () => { const e = await go().SetValticCape(id); if (e) toast(e); else toast((CAPE_NAMES[id] || 'Cape') + ' equipped'); close(); renderValticCapes(); };
}
setTimeout(() => checkCapeUnlock(0), 2500);
})();
