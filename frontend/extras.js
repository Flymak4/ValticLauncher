// News tab, screenshot gallery and the live "playing now" count.
(() => {
  const $ = (s, r = document) => r.querySelector(s), $$ = (s, r = document) => [...r.querySelectorAll(s)];
  const go = () => window.go.main.App, toast = m => window.VL && window.VL.toast(m);
  const esc = s => String(s == null ? '' : s).replace(/[&<>"]/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' }[c]));
  const VLOGO = '<svg viewBox="0 0 32 32"><rect width="32" height="32" rx="7.2" fill="#3a5bff"/><path d="M7.8 8.2h4.8L16 19.1l3.4-10.9h4.8l-6 16.6h-4.4z" fill="#fff"/></svg>';
  const when = d => {
    const t = new Date(d); if (isNaN(t)) return '';
    const s = (Date.now() - t) / 1000;
    if (s < 3600) return Math.max(1, Math.round(s / 60)) + 'm ago';
    if (s < 86400) return Math.round(s / 3600) + 'h ago';
    if (s < 86400 * 7) return Math.round(s / 86400) + 'd ago';
    return t.toLocaleDateString(undefined, { day: 'numeric', month: 'short', year: 'numeric' });
  };

  // hook the tab switcher
  const oldTab = window.tab;
  document.querySelectorAll('#tabs button').forEach(b => {
    const prev = b.onclick;
    b.onclick = () => { prev && prev(); if (b.dataset.tab === 'news') renderNews(); if (b.dataset.tab === 'shots') renderShots(); };
  });

  // ---------- live count ----------
  async function playing() {
    try {
      const c = await go().PlayingNow();
      const el = $('#playing'); if (!el) return;
      const n = c.playing || 0, on = c.online || 0;
      el.hidden = on === 0 && n === 0;
      $('#playingN').textContent = n;
      $('#playingL').textContent = n === 1 ? 'playing now' : 'playing now';
      el.title = `${n} in Minecraft and ${on} on Valtic Launcher right now`;
    } catch (e) {}
  }
  setTimeout(playing, 1500); setInterval(playing, 30000);

  // ---------- news ----------
  let newsKind = 'valtic', mcNews = null;
  $$('#newsKinds button').forEach(b => b.onclick = () => {
    newsKind = b.dataset.n; $$('#newsKinds button').forEach(x => x.classList.toggle('on', x === b)); renderNews();
  });
  async function renderNews() {
    const box = $('#newsList');
    if (newsKind === 'valtic') {
      box.innerHTML = '<div class="empty">Loading…</div>';
      let posts = [];
      try { posts = await go().ValticNews(); } catch (e) {}
      if (newsKind !== 'valtic') return;
      if (!posts || !posts.length) { box.innerHTML = '<div class="empty">No news yet.</div>'; return; }
      box.innerHTML = posts.map(p => {
        const lines = String(p.text || '').split('\n'), title = lines.shift() || 'Valtic', body = lines.join('\n').trim();
        return `<article class="post"><div class="ph">${VLOGO}<div><div class="tag">Valtic</div><h3>${esc(title)}</h3></div><time>${esc(when(p.created_at))}</time></div>${body ? `<p>${esc(body)}</p>` : ''}</article>`;
      }).join('');
    } else {
      if (!mcNews) { box.innerHTML = '<div class="empty">Loading…</div>'; try { mcNews = await go().News(); } catch (e) { mcNews = []; } }
      if (newsKind !== 'mc') return;
      if (!mcNews.length) { box.innerHTML = '<div class="empty">Couldn\'t load Minecraft news.</div>'; return; }
      box.innerHTML = mcNews.slice(0, 30).map(a => `<article class="post mc" style="cursor:default"><img src="${esc(a.image)}" alt="" loading="lazy"><div><div class="tag">Minecraft</div><h3>${esc(a.title)}</h3><p>${esc(a.text)}</p><time style="margin:0">${esc(a.date ? new Date(a.date).toLocaleDateString(undefined, { day: 'numeric', month: 'short', year: 'numeric' }) : '')}</time></div></article>`).join('');
    }
  }

  // ---------- screenshots ----------
  let shots = [], shown = [], viewing = -1;
  async function renderShots() {
    const grid = $('#shotGrid');
    try { shots = await go().Screenshots() || []; } catch (e) { shots = []; }
    const sel = $('#shotInst'), cur = sel.value;
    const insts = [...new Set(shots.map(s => s.instance))];
    sel.innerHTML = '<option value="">All versions</option>' + insts.map(i => `<option${i === cur ? ' selected' : ''}>${esc(i)}</option>`).join('');
    shown = shots.filter(s => !sel.value || s.instance === sel.value);
    $('#shotCount').textContent = shown.length ? shown.length + (shown.length === 1 ? ' screenshot' : ' screenshots') : '';
    if (!shown.length) { grid.innerHTML = '<div class="empty" style="grid-column:1/-1">No screenshots yet. Press F2 in game to take one.</div>'; return; }
    grid.innerHTML = shown.map((s, i) => `<div class="shot" data-i="${i}"><img alt=""><span>${esc(s.instance)} · ${esc(new Date(s.time).toLocaleString(undefined, { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' }))}</span></div>`).join('');
    // load thumbnails as they scroll into view
    const io = new IntersectionObserver(es => es.forEach(async e => {
      if (!e.isIntersecting) return; io.unobserve(e.target);
      const s = shown[+e.target.dataset.i]; if (!s) return;
      const img = e.target.querySelector('img');
      try { const u = await go().ScreenshotThumb(s.path); if (u) { img.onload = () => img.classList.add('ok'); img.src = u; } } catch (er) {}
    }), { root: grid, rootMargin: '300px' });
    grid.querySelectorAll('.shot').forEach(el => { io.observe(el); el.onclick = () => openShot(+el.dataset.i); });
  }
  $('#shotInst').onchange = renderShots;
  $('#shotRefresh').onclick = renderShots;

  async function openShot(i) {
    if (i < 0 || i >= shown.length) return;
    viewing = i;
    const s = shown[i], v = $('#shotView');
    v.hidden = false;
    $('#shotName').textContent = `${s.name}  ·  ${s.instance}`;
    const img = $('#shotImg'); img.src = '';
    try { img.src = await go().ScreenshotFull(s.path); } catch (e) {}
  }
  const closeShot = () => { $('#shotView').hidden = true; $('#shotImg').src = ''; viewing = -1; };
  $('#shotClose').onclick = closeShot;
  $('#shotPrev').onclick = () => openShot(Math.max(0, viewing - 1));
  $('#shotNext').onclick = () => openShot(Math.min(shown.length - 1, viewing + 1));
  $('#shotShow').onclick = () => { const s = shown[viewing]; if (s) go().ShowScreenshot(s.path); };
  $('#shotDel').onclick = async () => {
    const s = shown[viewing]; if (!s) return;
    if (!confirm('Delete this screenshot?')) return;
    const r = await go().DeleteScreenshot(s.path);
    if (r) { toast(r); return; }
    toast('Screenshot deleted');
    const i = viewing; closeShot(); await renderShots(); if (shown.length) openShot(Math.min(i, shown.length - 1));
  };
  $('#shotView').addEventListener('click', e => { if (e.target.id === 'shotView') closeShot(); });
  document.addEventListener('keydown', e => {
    if ($('#shotView').hidden) return;
    if (e.key === 'Escape') closeShot();
    if (e.key === 'ArrowLeft') $('#shotPrev').click();
    if (e.key === 'ArrowRight') $('#shotNext').click();
  });
})();
