// Settings tab: memory (default + per instance), voice devices, theme, in-game options, launcher.
(() => {
  const $ = (q, r = document) => r.querySelector(q), $$ = (q, r = document) => [...r.querySelectorAll(q)];
  const go = () => window.go.main.App;
  const st = window.VL.st, toast = m => window.VL.toast(m), esc = s => window.VL.esc(s);
  const PV = { get stream() { return window.PV && window.PV.stream; }, set stream(v) { if (window.PV) window.PV.stream = v; }, stop() { window.PV && window.PV.stop(); } };
  const micConstraints = () => (window.micConstraints ? window.micConstraints() : true);
  const ACCENTS = {
    blue: ['#3a5bff', '#5574ff', 'Blue'], purple: ['#7c4dff', '#9670ff', 'Purple'], cyan: ['#0aa5c8', '#22c3e6', 'Cyan'],
    green: ['#1fae6a', '#2fcf85', 'Green'], orange: ['#f07a1a', '#ff9440', 'Orange'], red: ['#e5484d', '#ff6369', 'Red'],
    pink: ['#e0449a', '#ff5fb4', 'Pink'],
  };
  const BASES = {
    midnight: ['#0b0d14', '#141824', '#1b2030', 'Midnight'],
    black: ['#000000', '#0c0c0f', '#15151a', 'Black'],
    slate: ['#11151c', '#1a202b', '#232b39', 'Slate'],
    navy: ['#070b1a', '#0f1630', '#17203f', 'Navy'],
  };
  const get = (k, d) => { try { return localStorage.getItem(k) ?? d; } catch (e) { return d; } };
  const put = (k, v) => { try { v == null ? localStorage.removeItem(k) : localStorage.setItem(k, v); } catch (e) {} };

  function hexA(h, a) {
    const n = parseInt(h.slice(1), 16);
    return `rgba(${n >> 16 & 255},${n >> 8 & 255},${n & 255},${a})`;
  }

  function applyTheme() {
    const a = ACCENTS[get('accent', 'blue')] || ACCENTS.blue;
    const b = BASES[get('base', 'midnight')] || BASES.midnight;
    const r = document.documentElement.style;
    r.setProperty('--blue', a[0]); r.setProperty('--blue2', a[1]); r.setProperty('--accentSoft', hexA(a[0], 0.25));
    r.setProperty('--bg', b[0]); r.setProperty('--panel', b[1]); r.setProperty('--panel2', b[2]);
    document.body.classList.toggle('reduceMotion', get('motion', 'on') === 'off');
  }
  applyTheme();

  const gb = mb => (mb / 1024).toFixed(1) + ' GB';
  let meter = null;

  function card(title, desc, body) {
    return `<div class="scard"><div class="shead"><h3>${title}</h3>${desc ? `<p>${desc}</p>` : ''}</div>${body}</div>`;
  }
  function row(label, hint, ctrl) {
    return `<div class="srow"><div class="sl"><b>${label}</b>${hint ? `<span>${hint}</span>` : ''}</div><div class="sc">${ctrl}</div></div>`;
  }
  const toggle = (id, on) => `<label class="sw"><input type="checkbox" id="${id}" ${on ? 'checked' : ''}><i></i></label>`;

  function memRows() {
    const def = st.settings.memoryMB || 4096, im = st.settings.instMemory || {};
    const list = (st.instances || []).filter(i => !i.official).map(i => [i.id, i.name, i.mc + (i.loader && i.loader !== 'vanilla' ? ' · ' + i.loader : '')]);
    if (!list.length) return '<p class="snote">Make an instance on Home to give it its own memory.</p>';
    return list.map(([id, name, sub]) => {
      const own = im[id] >= 1024;
      return `<div class="srow inst" data-id="${esc(id)}"><div class="sl"><b>${esc(name)}</b><span>${esc(sub)}</span></div>
        <div class="sc"><div class="seg sm"><button data-m="def" class="${own ? '' : 'on'}">Default</button><button data-m="own" class="${own ? 'on' : ''}">Custom</button></div>
        <input type="range" class="imb" min="1024" max="16384" step="512" value="${own ? im[id] : def}" ${own ? '' : 'disabled'}><b class="val">${gb(own ? im[id] : def)}</b></div></div>`;
    }).join('');
  }

  async function devices() {
    let ds = [];
    try { ds = await navigator.mediaDevices.enumerateDevices(); } catch (e) {}
    return { mics: ds.filter(d => d.kind === 'audioinput'), spks: ds.filter(d => d.kind === 'audiooutput') };
  }

  window.renderSettings = async function () {
    const w = $('#setWrap');
    const s = st.settings;
    const accent = get('accent', 'blue'), base = get('base', 'midnight');
    let boostOn = false;
    try { boostOn = await go().BoostOn(); } catch (e) {}
    const { mics, spks } = await devices();
    const named = mics.some(m => m.label);
    const micId = get('micId', ''), spkId = get('spkId', '');
    const opt = (list, cur, def) => `<option value="">${def}</option>` + list.filter(d => d.deviceId && d.deviceId !== 'default' && d.deviceId !== 'communications')
      .map((d, i) => `<option value="${esc(d.deviceId)}" ${d.deviceId === cur ? 'selected' : ''}>${esc(d.label || 'Device ' + (i + 1))}</option>`).join('');

    w.innerHTML = `
      <nav class="snav">${['Game', 'Voice', 'Appearance', 'In game', 'Launcher'].map((n, i) => `<button data-go="s${i}" class="${i ? '' : 'on'}">${n}</button>`).join('')}</nav>
      <div class="scol">
      <div id="s0">${card('Memory', 'How much RAM Minecraft gets. More helps big modpacks and shaders; most players need 4–6 GB.',
        row('Default for every instance', 'Used by every version and instance unless you give it its own amount below',
          `<input type="range" id="sMem" min="1024" max="16384" step="512" value="${s.memoryMB || 4096}"><b class="val" id="sMemV">${gb(s.memoryMB || 4096)}</b>`) +
        `<div class="ssub">Per instance</div>` + memRows())}
      ${card('Game', '',
        row('Renderer', 'Vulkan usually gives more FPS on Fabric and vanilla; OpenGL works with every mod and shader',
          `<select id="sRend"><option value="ask">Ask every launch</option><option value="vulkan">Vulkan</option><option value="opengl">OpenGL</option></select>`) +
        row('Performance mods', 'Adds tested performance mods to Fabric versions and tunes Java', toggle('sBoost', boostOn)) +
        row('Java arguments', 'Advanced. Added when Minecraft starts', `<input id="sJava" class="tin" placeholder="-XX:+UseZGC" value="${esc(s.javaArgs || '')}">`))}</div>

      <div id="s1">${card('Valtic Voice', "Proximity voice chat with other Valtic players, on any server. Valtic's own voice chat: nothing to install on the server.",
        row('Proximity voice chat', 'Off means nobody can hear you and you hear nobody', toggle('sPv', get('pv', 'on') !== 'off')) +
        row('Microphone', named ? '' : 'Allow the microphone once to see device names',
          `<select id="sMic">${opt(mics, micId, 'System default')}</select>${named ? '' : '<button class="btn sm" id="sAllow">Allow</button>'}`) +
        row('Speakers / headphones', '', `<select id="sSpk">${opt(spks, spkId, 'System default')}</select>`) +
        row('Test your mic', 'Talk and watch the bar', `<button class="btn sm" id="sTest">Test</button><div class="meter"><i id="sLvl"></i></div>`) +
        row('Mute key in game', 'Press V in game to mute or unmute. Right Shift has a voice switch too', '<span class="kbd">V</span>'))}</div>

      <div id="s2">${card('Theme', 'Colours for the launcher.',
        row('Accent colour', '', `<div class="swatches" id="sAcc">${Object.entries(ACCENTS).map(([k, v]) => `<button data-a="${k}" title="${v[2]}" class="${k === accent ? 'on' : ''}" style="--c:${v[0]}"></button>`).join('')}</div>`) +
        row('Background', '', `<div class="seg" id="sBase">${Object.entries(BASES).map(([k, v]) => `<button data-b="${k}" class="${k === base ? 'on' : ''}">${v[3]}</button>`).join('')}</div>`) +
        row('Animations', 'Turn off for a calmer, faster feel', toggle('sMotion', get('motion', 'on') !== 'off')))}</div>

      <div id="s3">${card('In-game menu', "Valtic's menu inside Minecraft. Right Shift opens Valtic mods and friends.",
        row('Menu background', 'Your own picture behind the in-game menu', `<button class="btn sm" id="sBg">Choose picture</button><button class="btn sm" id="sBgClear">Reset</button>`) +
        row('Right Shift menu', '24 mods: FPS, keystrokes, CPS, armour, potions, zoom, toggle sprint and more. Move and style them in game', '<span class="kbd">Right Shift</span>'))}</div>

      <div id="s4">${card('Launcher', '',
        row('Launcher folder', 'Versions, instances, skins and settings', `<button class="btn sm" id="sData">Open folder</button>`) +
        row('Version', '', `<span class="snote">${st.build ? 'Build ' + esc(String(st.build)) : ''}</span>`))}</div>
      </div>`;

    // ---- wire up
    $('#sRend').value = get('renderer', 'ask');
    $$('.snav button').forEach(b => b.onclick = () => {
      $$('.snav button').forEach(x => x.classList.toggle('on', x === b));
      $('#' + b.dataset.go).scrollIntoView({ behavior: 'smooth', block: 'start' });
    });
    const save = () => go().SaveSettings(st.settings);
    $('#sMem').oninput = e => { $('#sMemV').textContent = gb(+e.target.value); $$('.srow.inst').forEach(r => { if (r.querySelector('.imb').disabled) { r.querySelector('.imb').value = e.target.value; r.querySelector('.val').textContent = gb(+e.target.value); } }); };
    $('#sMem').onchange = e => { st.settings.memoryMB = +e.target.value; save(); if ($('#mb')) $('#mb').value = e.target.value; toast('Default memory: ' + gb(+e.target.value)); };
    $$('.srow.inst').forEach(r => {
      const id = r.dataset.id, rng = r.querySelector('.imb'), val = r.querySelector('.val');
      r.querySelectorAll('.seg button').forEach(b => b.onclick = () => {
        r.querySelectorAll('.seg button').forEach(x => x.classList.toggle('on', x === b));
        st.settings.instMemory = st.settings.instMemory || {};
        if (b.dataset.m === 'own') { rng.disabled = false; st.settings.instMemory[id] = +rng.value; }
        else { rng.disabled = true; delete st.settings.instMemory[id]; rng.value = st.settings.memoryMB || 4096; val.textContent = gb(+rng.value); }
        save();
      });
      rng.oninput = () => val.textContent = gb(+rng.value);
      rng.onchange = () => { st.settings.instMemory = st.settings.instMemory || {}; st.settings.instMemory[id] = +rng.value; save(); };
    });
    $('#sRend').onchange = e => { const v = e.target.value; put('renderer', v === 'ask' ? null : v); if ($('#rend')) $('#rend').value = v; toast('Renderer: ' + e.target.selectedOptions[0].text); };
    $('#sBoost').onchange = e => { go().SetBoost(e.target.checked); if ($('#boost')) $('#boost').checked = e.target.checked; toast(e.target.checked ? 'Performance mods are added next launch' : 'Performance mods are removed next launch'); };
    $('#sJava').onchange = e => { st.settings.javaArgs = e.target.value.trim(); save(); toast('Java arguments saved'); };
    $('#sPv').onchange = e => {
      put('pv', e.target.checked ? 'on' : 'off');
      if (!e.target.checked) PV.stop();
      if ($('#pvon')) $('#pvon').checked = e.target.checked;
      try { go().PvReport(e.target.checked, false, 0); } catch (x) {}
      toast(e.target.checked ? 'Valtic Voice on' : 'Valtic Voice off');
    };
    const restartMic = () => { try { if (PV.stream) { PV.stream.getTracks().forEach(t => t.stop()); PV.stream = null; } } catch (e) {} };
    $('#sMic').onchange = e => { put('micId', e.target.value || null); restartMic(); toast('Microphone changed'); };
    $('#sSpk').onchange = e => { put('spkId', e.target.value || null); toast('Speakers changed (applies to new voice connections)'); };
    if ($('#sAllow')) $('#sAllow').onclick = async () => {
      try { const s2 = await navigator.mediaDevices.getUserMedia({ audio: true }); s2.getTracks().forEach(t => t.stop()); renderSettings(); } catch (e) { toast('Microphone not allowed'); }
    };
    $('#sTest').onclick = async () => {
      if (meter) { meter.stop(); return; }
      try {
        const s2 = await navigator.mediaDevices.getUserMedia({ audio: micConstraints() });
        const ac = new AudioContext(), an = ac.createAnalyser(); an.fftSize = 512;
        ac.createMediaStreamSource(s2).connect(an);
        const buf = new Uint8Array(512); let raf;
        const tick = () => { an.getByteTimeDomainData(buf); let p = 0; for (const v of buf) p = Math.max(p, Math.abs(v - 128)); const el = $('#sLvl'); if (!el) return meter.stop(); el.style.width = Math.min(100, p / 1.1) + '%'; raf = requestAnimationFrame(tick); };
        meter = { stop() { cancelAnimationFrame(raf); s2.getTracks().forEach(t => t.stop()); ac.close(); meter = null; if ($('#sTest')) $('#sTest').textContent = 'Test'; if ($('#sLvl')) $('#sLvl').style.width = '0'; } };
        $('#sTest').textContent = 'Stop'; tick();
      } catch (e) { toast('Couldn\'t use the microphone'); }
    };
    $$('#sAcc button').forEach(b => b.onclick = () => { put('accent', b.dataset.a); $$('#sAcc button').forEach(x => x.classList.toggle('on', x === b)); applyTheme(); });
    $$('#sBase button').forEach(b => b.onclick = () => { put('base', b.dataset.b); $$('#sBase button').forEach(x => x.classList.toggle('on', x === b)); applyTheme(); });
    $('#sMotion').onchange = e => { put('motion', e.target.checked ? 'on' : 'off'); applyTheme(); };
    go().HasMenuBackground().then(h => { $('#sBgClear').hidden = !h; $('#sBg').textContent = h ? 'Change picture' : 'Choose picture'; }).catch(() => {});
    $('#sBg').onclick = async () => { const r = await go().PickMenuBackground(); if (r === 'cancel') return; if (r) toast(r); else { toast('Menu background set'); $('#sBgClear').hidden = false; $('#sBg').textContent = 'Change picture'; } };
    $('#sBgClear').onclick = async () => { await go().ClearMenuBackground(); $('#sBgClear').hidden = true; $('#sBg').textContent = 'Choose picture'; toast('Menu background reset'); };
    $('#sData').onclick = () => go().OpenDataFolder();
  };
})();
