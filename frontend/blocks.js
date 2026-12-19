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
    glass(px, r) { for (let y = 0; y < 16; y++) for (let x = 0; x < 16; x++) px(x, y, x === 0 || y === 0 || x === 15 || y === 15 ? [210, 235, 240] : (x - y === 4 || x - y === 5) && x > 4 ? [235, 250, 255] : [150, 200, 215]); },
  };
  const cache = {};
  function icon(name) {
    if (cache[name]) return cache[name];
    const c = document.createElement('canvas'); c.width = c.height = 16; const x = c.getContext('2d');
    const px = (a, b, col) => { x.fillStyle = `rgb(${col[0]},${col[1]},${col[2]})`; x.fillRect(a, b, 1, 1); };
    (DEF[name] || DEF.grass)(px, rng(name.split('').reduce((s, ch) => s + ch.charCodeAt(0) * 31, 7)));
    return cache[name] = c.toDataURL();
  }
  return { names: Object.keys(DEF), icon };
})();
