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
    let parts = {}, raf = 0, t0 = performance.now();

    function build() {
      stage.innerHTML = ''; parts = {};
      if (!state.skin) return;
      const img = new Image();
      img.onload = () => {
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
    function pose(t) {
      if (!parts.root) return;
      parts.root.style.transform = `rotateX(${state.pitch}deg) rotateY(${state.yaw}deg)`;
      if (opts.still) return;
      const s = Math.sin(t / 900), c = Math.cos(t / 1300);
      parts.rArm.style.transform = `rotateZ(${3 + s * 2.5}deg) rotateX(${c * 3}deg)`;
      parts.lArm.style.transform = `rotateZ(${-3 - s * 2.5}deg) rotateX(${-c * 3}deg)`;
      parts.head.style.transform = `translate3d(0,${-6 * k}px,0) rotateY(${Math.sin(t / 2600) * 8}deg) rotateX(${Math.sin(t / 1900) * 3}deg)`;
      parts.body.style.transform = `translateY(${Math.sin(t / 700) * 0.6}px)`;
      if (parts.cape) parts.cape.style.transform = `rotateX(${-10 - (1 + s) * 3}deg)`;
    }
    function loop(now) { pose(now - t0); raf = requestAnimationFrame(loop); }
    if (!opts.still) raf = requestAnimationFrame(loop);

    if (opts.drag) {
      let dragging = false, lx = 0, ly = 0;
      host.addEventListener('pointerdown', e => { dragging = true; lx = e.clientX; ly = e.clientY; host.setPointerCapture(e.pointerId); });
      host.addEventListener('pointermove', e => { if (!dragging) return; state.yaw += (e.clientX - lx) * .6; state.pitch = Math.max(-35, Math.min(35, state.pitch - (e.clientY - ly) * .3)); lx = e.clientX; ly = e.clientY; if (opts.still) pose(0); });
      host.addEventListener('pointerup', () => dragging = false);
    }
    build();
    return {
      set(next) { Object.assign(state, next); build(); },
      destroy() { cancelAnimationFrame(raf); stage.remove(); },
    };
  }
  return { create };
})();
