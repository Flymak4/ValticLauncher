// Minimal CSS-3D Minecraft player. No libraries: each body part is a box of six
// divs whose background is the skin texture, offset to the right UV rectangle.
window.Skin3D = (() => {
  const FACES = (u, v, w, h, d) => ({
    front: [u + d, v + d, w, h], back: [u + 2 * d + w, v + d, w, h],
    right: [u, v + d, d, h], left: [u + d + w, v + d, d, h],
    top: [u + d, v, w, d], bottom: [u + d + w, v, w, d],
  });

  function box(k, tex, texH, u, v, w, h, d, inflate, mirror) {
    const el = document.createElement('div'); el.className = 's3-box';
    const uv = FACES(u, v, w, h, d);
    const sx = (w + inflate * 2) / w, sy = (h + inflate * 2) / h, sz = (d + inflate * 2) / d;
    el.style.transform = `scale3d(${sx},${sy},${sz})`;
    const spec = {
      front: [w, h, `rotateY(0deg) translateZ(${d * k / 2}px)`],
      back: [w, h, `rotateY(180deg) translateZ(${d * k / 2}px)`],
      right: [d, h, `rotateY(-90deg) translateZ(${w * k / 2}px)`],
      left: [d, h, `rotateY(90deg) translateZ(${w * k / 2}px)`],
      top: [w, d, `rotateX(90deg) translateZ(${h * k / 2}px)`],
      bottom: [w, d, `rotateX(-90deg) translateZ(${h * k / 2}px) scaleY(-1)`],
    };
    for (const f in spec) {
      const [fw, fh, t] = spec[f]; let [tu, tv] = uv[mirror && (f === 'left' || f === 'right') ? (f === 'left' ? 'right' : 'left') : f];
      const face = document.createElement('div'); face.className = 's3-face';
      face.style.width = fw * k + 'px'; face.style.height = fh * k + 'px';
      face.style.backgroundImage = `url("${tex}")`;
      face.style.backgroundSize = `${64 * k}px ${texH * k}px`;
      face.style.backgroundPosition = `${-tu * k}px ${-tv * k}px`;
      face.style.transform = `translate(-50%,-50%) ${t}${mirror ? ' scaleX(-1)' : ''}`;
      el.append(face);
    }
    return el;
  }
  function at(el, x, y, z) { const g = document.createElement('div'); g.className = 's3-g'; g.style.transform = `translate3d(${x}px,${y}px,${z || 0}px)`; g.append(el); return g; }

  function create(host, opts) {
    const k = opts.scale || 10;
    host.classList.add('s3-host');
    const stage = document.createElement('div'); stage.className = 's3-stage'; host.append(stage);
    let state = { skin: opts.skin, slim: !!opts.slim, cape: opts.cape || null, yaw: opts.yaw ?? -24, pitch: opts.pitch ?? -6 };
    let parts = {}, raf = 0, t0 = performance.now(), gen = 0, act = null, nextAct = 2500 + Math.random() * 2500, dragging = false;

    function build() {
      const my = ++gen;
      if (!state.skin) { stage.innerHTML = ''; parts = {}; return; }
      const img = new Image();
      img.onload = () => {
        if (my !== gen) return; // a newer skin/cape was set while this one loaded
        stage.innerHTML = ''; parts = {};
        const tall = img.height >= 64, H = tall ? 64 : 32, s = state.skin, aw = state.slim ? 3 : 4;
        const root = document.createElement('div'); root.className = 's3-g s3-root'; stage.append(root); parts.root = root;
        const body = document.createElement('div'); body.className = 's3-g'; root.append(body); parts.body = body;
        // head (pivot at neck)
        const head = document.createElement('div'); head.className = 's3-g'; head.style.transform = `translate3d(0,${-6 * k}px,0)`;
        head.append(at(box(k, s, H, 0, 0, 8, 8, 8, 0), 0, -4 * k));
        head.append(at(box(k, s, H, 32, 0, 8, 8, 8, .5), 0, -4 * k));
        body.append(head); parts.head = head;
        body.append(box(k, s, H, 16, 16, 8, 12, 4, 0));
        if (tall) body.append(box(k, s, H, 16, 32, 8, 12, 4, .25));
        const limb = (x, y, u, v, ou, ov, w, mirror, off = 4) => {
          const g = document.createElement('div'); g.className = 's3-g'; g.style.transform = `translate3d(${x * k}px,${y * k}px,0)`;
          const inner = document.createElement('div'); inner.className = 's3-g'; g.append(inner);
          inner.append(at(box(k, s, H, u, v, w, 12, 4, 0, mirror), 0, off * k));
          if (ou != null) inner.append(at(box(k, s, H, ou, ov, w, 12, 4, .25), 0, off * k));
          body.append(g); return inner;
        };
        const ax = 4 + aw / 2;
        parts.rArm = limb(-ax, -4, 40, 16, tall ? 40 : null, 32, aw, false);
        parts.lArm = tall ? limb(ax, -4, 32, 48, 48, 48, aw, false) : limb(ax, -4, 40, 16, null, 0, aw, true);
        parts.rLeg = limb(-2, 6, 0, 16, tall ? 0 : null, 32, 4, false, 6);
        parts.lLeg = tall ? limb(2, 6, 16, 48, 0, 48, 4, false, 6) : limb(2, 6, 0, 16, null, 0, 4, true, 6);
        if (state.cape) {
          const cg = document.createElement('div'); cg.className = 's3-g'; cg.style.transform = `translate3d(0,${-6 * k}px,${-2.6 * k}px)`;
          const ci = document.createElement('div'); ci.className = 's3-g'; cg.append(ci);
          const c = box(k, state.cape, 32, 0, 0, 10, 16, 1, 0); c.style.transform += ' rotateY(180deg)';
          ci.append(at(c, 0, 8 * k)); body.append(cg); parts.cape = ci;
        }
        pose(0);
      };
      img.src = state.skin;
    }
    // Idle animations: gentle breathing plus a random action every few seconds.
    const ACTS = {
      look: { dur: 3200, f: p => ({ head: { y: Math.sin(p * Math.PI * 2) * 42, x: Math.sin(p * Math.PI * 4) * 6 } }) },
      clap: { dur: 2600, f: p => { const o = Math.abs(Math.sin(p * Math.PI * 9)) * 14;
        return { rArm: { x: 72, y: 30 - o, z: 0 }, lArm: { x: 72, y: -30 + o, z: 0 }, head: { x: -4 } }; } },
      dab: { dur: 2200, f: () => ({ rArm: { x: 0, y: 0, z: 128 }, lArm: { x: 100, y: -62, z: -10 }, head: { x: -24, y: -26, z: 16 }, roll: 4 }) },
      jump: { dur: 1100, env: 'raw', f: p => { const h = Math.sin(Math.min(1, p / .8) * Math.PI);
        return { lift: h * 6, rArm: { x: 0, y: 0, z: 10 + h * 25 }, lArm: { x: 0, y: 0, z: -10 - h * 25 }, rLeg: { x: h * 18 }, lLeg: { x: -h * 18 } }; } },
      wave: { dur: 2400, f: p => ({ rArm: { x: 0, y: 0, z: 150 + Math.sin(p * Math.PI * 8) * 18 }, head: { y: -10, z: 5 } }) },
    };
    const NAMES = Object.keys(ACTS);
    const ss = (a, b, x) => { const t = Math.max(0, Math.min(1, (x - a) / (b - a))); return t * t * (3 - 2 * t); };
    const mix = (a, b, e) => a + (b - a) * e;
    function pose(t) {
      if (!parts.root) return;
      parts.root.style.transform = `rotateX(${state.pitch}deg) rotateY(${state.yaw}deg)`;
      if (opts.still) return;
      const s = Math.sin(t / 900), c = Math.cos(t / 1300);
      const P = { rArm: { x: c * 3, y: 0, z: 3 + s * 2.5 }, lArm: { x: -c * 3, y: 0, z: -3 - s * 2.5 }, rLeg: { x: 0 }, lLeg: { x: 0 },
        head: { x: Math.sin(t / 1900) * 3, y: Math.sin(t / 2600) * 8, z: 0 }, lift: 0, roll: 0 };
      if (!act && !dragging && t > nextAct) { const n = NAMES.filter(x => !act || x !== act.name); act = { name: n[Math.floor(Math.random() * n.length)], start: t }; }
      if (act) {
        const A = ACTS[act.name], p = (t - act.start) / A.dur;
        if (p >= 1) { act = null; nextAct = t + 3500 + Math.random() * 4000; }
        else {
          const e = A.env === 'raw' ? 1 : ss(0, .15, p) * (1 - ss(.85, 1, p)), T = A.f(p);
          for (const k in T) {
            if (typeof T[k] === 'number') P[k] = mix(P[k], T[k], e);
            else for (const a in T[k]) P[k][a] = mix(P[k][a] || 0, T[k][a], e);
          }
        }
      }
      const limb = q => `rotateY(${q.y || 0}deg) rotateZ(${q.z || 0}deg) rotateX(${q.x || 0}deg)`;
      parts.rArm.style.transform = limb(P.rArm);
      parts.lArm.style.transform = limb(P.lArm);
      parts.rLeg.style.transform = `rotateX(${P.rLeg.x}deg)`;
      parts.lLeg.style.transform = `rotateX(${P.lLeg.x}deg)`;
      parts.head.style.transform = `translate3d(0,${-6 * k}px,0) rotateY(${P.head.y}deg) rotateX(${P.head.x}deg) rotateZ(${P.head.z}deg)`;
      parts.body.style.transform = `translateY(${Math.sin(t / 700) * 0.6 - P.lift * k}px) rotateZ(${P.roll}deg)`;
      if (parts.cape) parts.cape.style.transform = `rotateX(${-10 - (1 + s) * 3 - P.lift * 3}deg)`;
    }
    function loop(now) { if (!window.__paused) pose(now - t0); raf = requestAnimationFrame(loop); } // paused while the game runs: the GPU is the game's
    if (!opts.still) raf = requestAnimationFrame(loop);

    if (opts.drag) {
      let lx = 0, ly = 0;
      host.addEventListener('pointerdown', e => { if (e.target.closest('button')) return; dragging = true; lx = e.clientX; ly = e.clientY; host.setPointerCapture(e.pointerId); });
      host.addEventListener('pointermove', e => { if (!dragging) return; state.yaw += (e.clientX - lx) * .6; state.pitch = Math.max(-35, Math.min(35, state.pitch - (e.clientY - ly) * .3)); lx = e.clientX; ly = e.clientY; if (opts.still) pose(0); });
      host.addEventListener('pointerup', () => dragging = false);
      host.addEventListener('pointercancel', () => dragging = false);
    }
    build();
    return {
      set(next) { Object.assign(state, next); build(); },
      destroy() { gen++; cancelAnimationFrame(raf); stage.remove(); },
    };
  }
  return { create };
})();
