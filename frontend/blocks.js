// Small original pixel-art block icons for instance pictures, drawn in code.
window.Blocks = (() => {
  const rng = seed => () => { seed = (seed * 16807) % 2147483647; return seed / 2147483647; };
  const mix = (a, b, t) => a.map((x, i) => Math.round(x + (b[i] - x) * t));
  const hex = h => [1, 3, 5].map(i => parseInt(h.slice(i, i + 2), 16));
  const noise = (px, base, spread, r) => { for (let y = 0; y < 16; y++) for (let x = 0; x < 16; x++) px(x, y, mix(hex(base[0]), hex(base[1]), r() * spread)); };
  const DEF = {
    grass(px, r) { noise(px, ['#7a5233', '#5c3b22'], 1, r); for (let x = 0; x < 16; x++) { const h = 3 + Math.floor(r() * 3); for (let y = 0; y < h; y++) px(x, y, mix(hex('#5fae3a'), hex('#3f8a28'), r())); } },
    dirt(px, r) { noise(px, ['#8a5a36', '#5c3b22'], 1, r); },
    stone(px, r) { noise(px, ['#8d8d8d', '#6b6b6b'], 1, r); for (let i = 0; i < 6; i++) { const x = Math.floor(r() * 14), y = Math.floor(r() * 15); px(x, y, [96, 96, 96]); px(x + 1, y, [96, 96, 96]); } },
    log(px, r) { for (let y = 0; y < 16; y++) for (let x = 0; x < 16; x++) px(x, y, mix(hex(x % 4 === 0 ? '#4a3420' : '#6b4b2c'), hex('#5a3f25'), r() * .5)); },
    planks(px, r) { for (let y = 0; y < 16; y++) for (let x = 0; x < 16; x++) px(x, y, y % 4 === 3 || (x === (y < 4 ? 3 : y < 8 ? 11 : y < 12 ? 6 : 14) ) ? hex('#7a5a30') : mix(hex('#b8894f'), hex('#a17742'), r())); },
    diamond(px, r) { DEF.stone(px, r); for (let i = 0; i < 7; i++) { const x = 1 + Math.floor(r() * 13), y = 1 + Math.floor(r() * 13); px(x, y, [104, 232, 225]); px(x + 1, y, [64, 200, 205]); px(x, y + 1, [180, 250, 245]); } },
    gold(px, r) { for (let y = 0; y < 16; y++) for (let x = 0; x < 16; x++) px(x, y, x === 0 || y === 0 ? hex('#fff3a0') : x === 15 || y === 15 ? hex('#c98a12') : mix(hex('#f7d33b'), hex('#e8b820'), r())); },
    tnt(px, r) { for (let y = 0; y < 16; y++) for (let x = 0; x < 16; x++) px(x, y, y >= 5 && y <= 10 ? (x > 2 && x < 13 && (y === 7 || y === 8) ? [30, 30, 30] : [235, 235, 235]) : mix(hex('#d63a2a'), hex('#a82a1e'), (x % 3 === 0) ? .8 : r() * .3)); },
    ice(px, r) { noise(px, ['#a8d2ff', '#7fb2ee'], 1, r); for (let i = 0; i < 5; i++) { const x = Math.floor(r() * 14), y = Math.floor(r() * 14); px(x, y, [230, 245, 255]); px(x + 1, y + 1, [230, 245, 255]); } },
    sand(px, r) { noise(px, ['#e9dca0', '#d6c47f'], 1, r); },
    netherrack(px, r) { noise(px, ['#8a2f2f', '#5e1c1c'], 1, r); },
    obsidian(px, r) { noise(px, ['#2a1840', '#140b22'], 1, r); for (let i = 0; i < 5; i++) px(Math.floor(r() * 16), Math.floor(r() * 16), [92, 62, 140]); },
    emerald(px, r) { DEF.stone(px, r); for (let i = 0; i < 5; i++) { const x = 1 + Math.floor(r() * 13), y = 1 + Math.floor(r() * 13); px(x, y, [60, 220, 110]); px(x, y + 1, [30, 160, 80]); } },
    redstone(px, r) { DEF.stone(px, r); for (let i = 0; i < 8; i++) px(1 + Math.floor(r() * 14), 1 + Math.floor(r() * 14), [220, 30, 30]); },
    pumpkin(px, r) { for (let y = 0; y < 16; y++) for (let x = 0; x < 16; x++) px(x, y, x % 4 === 0 ? hex('#c96b12') : mix(hex('#e8861e'), hex('#d97716'), r())); },
    cobble(px, r) { noise(px, ['#8a8a8a', '#5d5d5d'], 1, r); for (let y = 0; y < 16; y++) for (let x = 0; x < 16; x++) if ((x * 7 + y * 3) % 11 === 0 || (x + y * 5) % 13 === 0) px(x, y, [70, 70, 70]); },
    bookshelf(px, r) { DEF.planks(px, r); const C = [[180, 40, 40], [40, 90, 170], [50, 140, 60], [190, 150, 40], [120, 60, 150]]; for (const row of [2, 10]) for (let x = 1; x < 15; x++) { const c = C[Math.floor(r() * C.length)]; for (let y = row; y < row + 5; y++) px(x, y, mix(c, [20, 20, 20], y === row ? 0 : r() * .3)); } },
    glowstone(px, r) { for (let y = 0; y < 16; y++) for (let x = 0; x < 16; x++) px(x, y, mix(hex('#f7d06a'), hex('#a8722a'), r() * r() * 1.6)); },
    purpur(px, r) { for (let y = 0; y < 16; y++) for (let x = 0; x < 16; x++) px(x, y, (x % 8 === 0 || y % 8 === 0) ? hex('#8a5f8a') : mix(hex('#b98ab9'), hex('#a679a6'), r())); },
    prismarine(px, r) { for (let y = 0; y < 16; y++) for (let x = 0; x < 16; x++) px(x, y, mix(hex('#63a99a'), hex('#3d7f78'), (Math.sin(x * .9 + r()) + Math.cos(y * .7)) * .25 + r() * .5)); },
    slime(px, r) { for (let y = 0; y < 16; y++) for (let x = 0; x < 16; x++) { const edge = x < 2 || y < 2 || x > 13 || y > 13; px(x, y, edge ? hex('#5fbf4a') : (x > 3 && x < 12 && y > 3 && y < 12) ? mix(hex('#8fe07a'), hex('#6fcf5a'), r()) : hex('#7ad464')); } },
    melon(px, r) { for (let y = 0; y < 16; y++) for (let x = 0; x < 16; x++) px(x, y, x % 5 === 0 ? hex('#a8c437') : mix(hex('#5e8f22'), hex('#4c7a1a'), r())); },
    lapis(px, r) { DEF.stone(px, r); for (let i = 0; i < 9; i++) { const x = 1 + Math.floor(r() * 13), y = 1 + Math.floor(r() * 13); px(x, y, [40, 80, 200]); px(x + 1, y, [30, 60, 160]); } },
    copper(px, r) { for (let y = 0; y < 16; y++) for (let x = 0; x < 16; x++) px(x, y, (x + y) % 7 === 0 ? hex('#e8a07a') : mix(hex('#c46b45'), hex('#a8573a'), r())); },
    glass(px, r) { for (let y = 0; y < 16; y++) for (let x = 0; x < 16; x++) px(x, y, x === 0 || y === 0 || x === 15 || y === 15 ? [210, 235, 240] : (x - y === 4 || x - y === 5) && x > 4 ? [235, 250, 255] : [150, 200, 215]); },
  };
  // Top faces that differ from the sides.
  const TOP = {
    grass(px, r) { noise(px, ['#6dbb43', '#4c9230'], 1, r); },
    log(px, r) { for (let y = 0; y < 16; y++) for (let x = 0; x < 16; x++) { const d = Math.max(Math.abs(x - 7.5), Math.abs(y - 7.5)); px(x, y, d > 6.5 ? hex('#5a3f25') : Math.floor(d) % 2 ? hex('#b58f5a') : hex('#9c7646')); } },
    tnt(px, r) { for (let y = 0; y < 16; y++) for (let x = 0; x < 16; x++) px(x, y, Math.hypot(x - 7.5, y - 7.5) < 2.5 ? [40, 40, 40] : mix(hex('#d63a2a'), hex('#a82a1e'), r() * .4)); },
    pumpkin(px, r) { DEF.pumpkin(px, r); for (let y = 6; y < 10; y++) for (let x = 6; x < 10; x++) px(x, y, hex('#5a7a2a')); },
    bookshelf(px, r) { DEF.planks(px, r); },
    melon(px, r) { noise(px, ['#7aa82c', '#5e8f22'], 1, r); },
  };
  const cache = {};
  function icon(name) {
    if (cache[name]) return cache[name];
    const c = document.createElement('canvas'); c.width = c.height = 16; const x = c.getContext('2d');
    const px = (a, b, col) => { x.fillStyle = `rgb(${col[0]},${col[1]},${col[2]})`; x.fillRect(a, b, 1, 1); };
    (DEF[name] || DEF.grass)(px, rng(name.split('').reduce((s, ch) => s + ch.charCodeAt(0) * 31, 7)));
    return cache[name] = c.toDataURL();
  }
  function tex(name, top) {
    const c = document.createElement('canvas'); c.width = c.height = 16; const x = c.getContext('2d');
    const px = (a, b, col) => { x.fillStyle = `rgb(${col[0]},${col[1]},${col[2]})`; x.fillRect(a, b, 1, 1); };
    const f = (top && TOP[name]) || DEF[name] || DEF.grass;
    f(px, rng(name.split('').reduce((s, ch) => s + ch.charCodeAt(0) * 31, 7) + (top ? 99 : 0)));
    return c;
  }
  // Isometric 3D block, like an inventory icon: textured top/left/right faces with shading.
  function cube(name) {
    const k = 'cube:' + name; if (cache[k]) return cache[k];
    const S = 128, c = document.createElement('canvas'); c.width = c.height = S; const x = c.getContext('2d');
    x.imageSmoothingEnabled = false;
    const side = tex(name, false), top = tex(name, true), u = S * 0.44 / 16, h = S * 0.5 / 16;
    const cx = S / 2, ty = S * 0.06, mid = ty + u * 8; // top corner y, top-face middle
    const face = (img, m, shade) => {
      x.setTransform(...m); x.drawImage(img, 0, 0, 16, 16);
      if (shade) { x.fillStyle = `rgba(0,0,0,${shade})`; x.fillRect(0, 0, 16, 16); }
    };
    // left side, right side, then top (slightly oversized to hide seams)
    face(side, [u * 1.001, u * 0.5, 0, h, cx - u * 16, mid], 0.18);
    face(side, [u * 1.001, -u * 0.5, 0, h, cx, mid + u * 8], 0.36);
    face(top, [u, -u * 0.5, u, u * 0.5, cx - u * 16, mid], 0);
    x.setTransform(1, 0, 0, 1, 0, 0);
    return cache[k] = c.toDataURL();
  }
  return { names: Object.keys(DEF), icon, cube };
})();
