"""Build-time step: draw original artwork for updates that have no official
wallpaper (1.8 Bountiful, 1.9 Combat, 1.10 Frostburn, 1.11 Exploration).

Each scene is a small voxel diorama rendered in isometric view, in the bright,
chunky style of the modern update art. Writes frontend/art/<v>-wide.webp and
<v>-tall.webp and adds them to frontend/art/index.json.
"""
import json, math, os, random
from PIL import Image, ImageDraw, ImageFilter, ImageChops

OUT = os.path.join(os.path.dirname(__file__), "..", "frontend", "art")


def hexc(h):
    h = h.lstrip("#")
    return tuple(int(h[i:i + 2], 16) for i in (0, 2, 4))


def clamp(v):
    return max(0, min(255, int(v)))


class Scene:
    def __init__(self, seed):
        self.v = {}       # (x,y,z) -> (rgb, emissive, jitter)
        self.r = random.Random(seed)

    def put(self, x, y, z, col, glow=False, jit=0.07):
        self.v[(x, y, z)] = (hexc(col) if isinstance(col, str) else col, glow, jit)

    def box(self, x0, y0, z0, x1, y1, z1, col, **k):
        for x in range(x0, x1 + 1):
            for y in range(y0, y1 + 1):
                for z in range(z0, z1 + 1):
                    c = col(x, y, z) if callable(col) else col
                    if c:
                        self.put(x, y, z, c, **k)

    def clear(self, x0, y0, z0, x1, y1, z1):
        for x in range(x0, x1 + 1):
            for y in range(y0, y1 + 1):
                for z in range(z0, z1 + 1):
                    self.v.pop((x, y, z), None)

    def render(self, W=40, light=(1.0, 0.82, 0.64)):
        """Return an RGBA image of the scene (and a glow mask)."""
        H = W * 0.58
        faces = []
        for (x, y, z), (col, glow, jit) in self.v.items():
            for kind, n in (("top", (0, 0, 1)), ("px", (1, 0, 0)), ("py", (0, 1, 0))):
                if (x + n[0], y + n[1], z + n[2]) in self.v:
                    continue
                if kind == "top":
                    d = (x + .5) + (y + .5) + (z + 1)
                elif kind == "px":
                    d = (x + 1) + (y + .5) + (z + .5)
                else:
                    d = (x + .5) + (y + 1) + (z + .5)
                faces.append((d, kind, x, y, z, col, glow, jit))
        faces.sort(key=lambda f: f[0])

        def P(x, y, z):
            return ((x - y) * W / 2, (x + y) * W / 4 - z * H)

        pts = [P(x + dx, y + dy, z + dz) for (_, _, x, y, z, *_r) in faces for dx in (0, 1) for dy in (0, 1) for dz in (0, 1)]
        minx = min(p[0] for p in pts) - 4; maxx = max(p[0] for p in pts) + 4
        miny = min(p[1] for p in pts) - 4; maxy = max(p[1] for p in pts) + 4
        w, h = int(maxx - minx), int(maxy - miny)
        img = Image.new("RGBA", (w, h), (0, 0, 0, 0))
        glow = Image.new("L", (w, h), 0)
        dr, dg = ImageDraw.Draw(img), ImageDraw.Draw(glow)
        N = 4  # each face is split into 4x4 "pixels" for a textured look
        for d, kind, x, y, z, col, em, jit in faces:
            shade = 1.0 if em else {"top": light[0], "py": light[1], "px": light[2]}[kind]
            for i in range(N):
                for j in range(N):
                    a, b = i / N, j / N
                    a2, b2 = (i + 1) / N, (j + 1) / N
                    if kind == "top":
                        q = [P(x + a, y + b, z + 1), P(x + a2, y + b, z + 1), P(x + a2, y + b2, z + 1), P(x + a, y + b2, z + 1)]
                    elif kind == "px":
                        q = [P(x + 1, y + a, z + 1 - b), P(x + 1, y + a2, z + 1 - b), P(x + 1, y + a2, z + 1 - b2), P(x + 1, y + a, z + 1 - b2)]
                    else:
                        q = [P(x + a, y + 1, z + 1 - b), P(x + a2, y + 1, z + 1 - b), P(x + a2, y + 1, z + 1 - b2), P(x + a, y + 1, z + 1 - b2)]
                    q = [(px - minx, py - miny) for px, py in q]
                    hsh = math.sin(x * 12.9898 + y * 78.233 + z * 37.719 + i * 4.1 + j * 7.3 + (len(kind))) * 43758.5453
                    n = (hsh - math.floor(hsh)) - .5
                    f = shade * (1 + n * jit * 2)
                    c = tuple(clamp(ch * f) for ch in col)
                    dr.polygon(q, fill=c + (255,))
                    if em:
                        dg.polygon(q, fill=255)
        return img, glow


def sky(w, h, top, bottom, horizon=None):
    img = Image.new("RGB", (w, h))
    t, b = hexc(top), hexc(bottom)
    hz = hexc(horizon) if horizon else None
    d = ImageDraw.Draw(img)
    for y in range(h):
        k = y / (h - 1)
        if hz:
            c = tuple(clamp(t[i] + (hz[i] - t[i]) * (k / .6)) for i in range(3)) if k < .6 else tuple(clamp(hz[i] + (b[i] - hz[i]) * ((k - .6) / .4)) for i in range(3))
        else:
            c = tuple(clamp(t[i] + (b[i] - t[i]) * k) for i in range(3))
        d.line([(0, y), (w, y)], fill=c)
    return img


def compose(bg, scene_img, glow, scale, cx, cy, glow_col):
    sw, sh = int(scene_img.width * scale), int(scene_img.height * scale)
    s = scene_img.resize((sw, sh), Image.LANCZOS)
    g = glow.resize((sw, sh), Image.LANCZOS)
    x, y = int(cx - sw / 2), int(cy - sh / 2)
    # soft drop shadow under the diorama
    sh_layer = Image.new("RGBA", bg.size, (0, 0, 0, 0))
    a = s.split()[3].point(lambda v: v * .45)
    sh_layer.paste((0, 0, 0, 255), (x + int(sw * .02), y + int(sh * .04)), a)
    sh_layer = sh_layer.filter(ImageFilter.GaussianBlur(max(6, sw // 40)))
    out = Image.alpha_composite(bg.convert("RGBA"), sh_layer)
    out.alpha_composite(s, (x, y))
    # emissive bloom
    gl = Image.new("L", bg.size, 0)
    gl.paste(g, (x, y))
    gl = gl.filter(ImageFilter.GaussianBlur(max(8, sw // 30)))
    tint = Image.new("RGB", bg.size, hexc(glow_col))
    bloom = ImageChops.multiply(tint, Image.merge("RGB", (gl, gl, gl)))
    return ImageChops.add(out.convert("RGB"), bloom)


def specks(img, n, col, size, seed, area=None, alpha=255):
    r = random.Random(seed)
    d = ImageDraw.Draw(img, "RGBA")
    w, h = img.size
    x0, y0, x1, y1 = area or (0, 0, w, h)
    c = hexc(col)
    for _ in range(n):
        x, y = r.uniform(x0, x1), r.uniform(y0, y1)
        s = r.uniform(size[0], size[1])
        d.rectangle([x, y, x + s, y + s], fill=c + (int(alpha * r.uniform(.4, 1)),))


# ---------------------------------------------------------------- scenes
def bountiful():
    S = Scene(8)
    sand = lambda x, y, z: "#d8c98a" if (x * 3 + y) % 5 else "#cbb97a"
    S.box(0, 0, 0, 15, 15, 0, sand)
    S.box(1, 1, 1, 14, 14, 1, sand)
    pr = lambda x, y, z: ("#4f9f8f" if (x + y + z) % 3 else "#3d8578")
    dark = "#2f5c58"
    # ocean monument: stepped prismarine pyramid
    S.box(3, 3, 2, 12, 12, 3, pr)
    S.box(4, 4, 4, 11, 11, 5, pr)
    S.box(5, 5, 6, 10, 10, 7, dark)
    S.box(6, 6, 8, 9, 9, 9, pr)
    for (x, y) in ((3, 12), (12, 3), (12, 12), (7, 12), (12, 7)):
        S.box(x, y, 2, x, y, 5, dark)
    for (x, y, z) in ((7, 12, 4), (12, 7, 4), (9, 9, 9), (6, 9, 9), (9, 6, 9), (11, 11, 5), (8, 11, 6), (11, 8, 6)):
        S.put(x, y, z, "#d6f4ff", glow=True, jit=.02)   # sea lanterns
    S.clear(7, 11, 2, 8, 12, 3)  # doorway
    # guardian
    gx, gy, gz = 15, 1, 11
    S.box(gx, gy, gz, gx + 2, gy + 2, gz + 2, lambda x, y, z: "#5fa79a" if (x + z) % 2 else "#e0884a")
    S.put(gx + 1, gy + 3, gz + 1, "#f2f2e6", jit=0)
    S.put(gx + 1, gy + 3, gz + 1, "#f2f2e6")
    for dx, dy, dz in ((-1, 1, 1), (3, 1, 1), (1, 1, 3), (1, 1, -1), (1, -1, 1)):
        S.put(gx + dx, gy + dy, gz + dz, "#f3d7a6")
    S.box(gx + 3, gy + 1, gz + 1, gx + 3, gy + 1, gz + 1, "#5fa79a")
    return S, ("#1c7f9a", "#0b2a4a", "#14587a"), "#bff4ff", "bubbles"


def combat():
    S = Scene(9)
    es = lambda x, y, z: "#e6e6a8" if (x * 7 + y * 3 + z) % 4 else "#d4d491"
    r = random.Random(3)
    for x in range(0, 16):
        for y in range(0, 16):
            dd = math.hypot(x - 7.5, y - 7.5)
            if dd < 8:
                depth = int(4 - dd / 2.2 + r.random())
                S.box(x, y, 3 - depth, x, y, 3, es)
    pp = lambda x, y, z: "#a877a8" if (x + y + z) % 3 else "#946594"
    # end city tower
    S.box(5, 5, 4, 10, 10, 11, pp)
    S.clear(6, 6, 5, 9, 9, 11)
    S.box(4, 4, 12, 11, 11, 12, "#7b4f7b")
    S.box(6, 6, 13, 9, 9, 17, pp)
    S.box(5, 5, 18, 10, 10, 18, "#7b4f7b")
    S.clear(7, 10, 5, 8, 10, 7)
    for (x, y, z) in ((7, 10, 9), (10, 7, 9), (7, 9, 15), (9, 7, 15)):
        S.put(x, y, z, "#ffd2ff", glow=True)
    for (x, y) in ((5, 5), (10, 5), (5, 10), (10, 10)):
        S.box(x, y, 19, x, y, 21, "#f4f4ff", glow=True, jit=0)  # end rods
    # chorus plants
    for (x, y, h) in ((13, 3, 5), (2, 12, 4), (13, 12, 6)):
        S.box(x, y, 4, x, y, 3 + h, "#6b4a7b")
        S.box(x - 1, y, 3 + h - 1, x + 1, y, 3 + h - 1, "#6b4a7b")
        S.put(x, y, 4 + h, "#c9a6e8")
        S.put(x - 1, y, 3 + h, "#c9a6e8"); S.put(x + 1, y, 3 + h, "#c9a6e8")
    # shield standing on the island
    sx, sy = 11, 14
    S.box(sx, sy, 4, sx + 2, sy, 7, lambda x, y, z: "#c9c9c9" if x in (sx, sx + 2) or z in (4, 7) else "#8c5a2e")
    return S, ("#160a2a", "#3a1f5a", None), "#ffccff", "stars"


def frostburn():
    S = Scene(10)
    snow = lambda x, y, z: "#f4f8ff" if (x + y) % 4 else "#e3ecf8"
    ice = lambda x, y, z: "#9cc6f2" if (x + y + z) % 3 else "#88b6e8"
    S.box(0, 0, 0, 15, 15, 0, lambda x, y, z: "#5b3b2a")
    S.box(0, 0, 1, 15, 15, 2, lambda x, y, z: snow(x, y, z) if (x < 2 or y < 2 or (x * 5 + y * 3) % 11 < 2) else ice(x, y, z))
    # magma crack glowing through the ice
    for (x, y) in ((11, 9), (12, 9), (12, 10), (13, 10), (13, 11), (14, 11), (14, 12), (15, 12), (11, 8), (15, 13)):
        S.clear(x, y, 2, x, y, 2)
        S.put(x, y, 1, "#ff7a1f" if (x + y) % 2 else "#e0461a", glow=True, jit=.12)
    # hills
    # spruce tree
    S.box(1, 13, 3, 1, 13, 8, "#4a3320")
    for z, rr in ((6, 1), (7, 1), (8, 1), (9, 0)):
        S.box(1 - rr, 13 - rr, z, 1 + rr, 13 + rr, z, lambda x, y, zz: "#2f5a3a" if (x + y + zz) % 2 else "#eef4ff")
    # polar bear (big enough that one-block eyes and nose look right), facing the viewer
    bx, by = 4, 3
    wh = lambda x, y, z: "#fbf6e8" if (x + y + z) % 3 else "#ece3cc"
    for lx in (bx, bx + 3):
        for ly in (by, by + 6):
            S.box(lx, ly, 3, lx + 1, ly + 1, 4, "#e2d8c0")          # legs
    S.box(bx, by, 5, bx + 4, by + 7, 8, wh)                       # body
    S.box(bx + 1, by + 7, 6, bx + 3, by + 10, 9, wh)              # head
    S.box(bx + 1, by + 11, 6, bx + 3, by + 11, 7, "#ece3cc")      # snout
    S.put(bx + 2, by + 12, 7, "#2a2a2a")                          # nose
    S.put(bx + 1, by + 11, 9, "#2a2a2a"); S.put(bx + 3, by + 11, 9, "#2a2a2a")  # eyes
    S.put(bx + 1, by + 9, 10, "#e2d8c0"); S.put(bx + 3, by + 9, 10, "#e2d8c0")  # ears
    # fossil
    for z in range(3, 6):
        S.put(13, 3, z, "#e8e0c8")
    S.box(12, 3, 5, 14, 3, 5, "#e8e0c8")
    return S, ("#7fb7ea", "#dbeeff", None), "#ff8a3a", "snow"


def exploration():
    S = Scene(11)
    grass = lambda x, y, z: "#4f8f36" if (x * 3 + y * 5) % 4 else "#437e2d"
    S.box(0, 0, 0, 17, 15, 0, lambda x, y, z: "#6a4a2c")
    S.box(0, 0, 1, 17, 15, 1, grass)
    do = lambda x, y, z: "#4a3220" if (x + y) % 2 else "#3f2a1a"
    cob = lambda x, y, z: "#7d7d7d" if (x * 3 + z) % 4 else "#686868"
    # woodland mansion
    S.box(1, 1, 2, 9, 8, 2, cob)
    S.box(1, 1, 3, 9, 8, 8, lambda x, y, z: "#c9b28a" if (x in (1, 9) or y in (1, 8)) and z % 3 else do(x, y, z))
    S.clear(2, 2, 3, 8, 7, 8)
    S.box(1, 1, 9, 9, 8, 9, do)
    S.box(2, 2, 10, 8, 7, 10, "#2e2015")
    S.box(3, 3, 11, 7, 6, 11, "#2e2015")
    for (x, y, z) in ((3, 8, 5), (6, 8, 5), (9, 3, 5), (9, 6, 5), (3, 8, 7), (6, 8, 7), (9, 3, 7), (9, 6, 7)):
        S.put(x, y, z, "#ffd27a", glow=True, jit=.03)
    S.clear(4, 8, 3, 5, 8, 4)
    # dark oak trees
    for (x, y) in ((13, 1), (15, 6), (1, 12)):
        S.box(x, y, 2, x + 1, y + 1, 6, "#3a281a")
        S.box(x - 2, y - 2, 6, x + 3, y + 3, 8, lambda a, b, c: "#2f5c27" if (a + b + c) % 3 else "#3b6b2f")
        S.clear(x - 2, y - 2, 8, x - 2, y - 2, 8); S.clear(x + 3, y + 3, 8, x + 3, y + 3, 8)
    # llamas
    for (lx, ly, col) in ((10, 11, "#f1e6c8"), (14, 12, "#b8865a")):
        S.box(lx, ly, 2, lx + 1, ly + 2, 2, col)
        S.clear(lx, ly + 1, 2, lx + 1, ly + 1, 2)
        S.box(lx, ly, 3, lx + 1, ly + 2, 4, col)
        S.box(lx, ly + 2, 5, lx + 1, ly + 2, 7, col)
        S.put(lx, ly + 3, 7, col); S.put(lx + 1, ly + 3, 7, col)
        S.box(lx, ly, 4, lx + 1, ly + 1, 4, "#c0392b")  # carpet
    return S, ("#f59a5a", "#5a3a6e", "#e8734a"), "#ffc46a", "fireflies"


SCENES = {"1.8": bountiful, "1.9": combat, "1.10": frostburn, "1.11": exploration}


def draw(fn, w, h, tall):
    S, (top, bottom, hz), glow_col, fx = fn()
    img, glow = S.render(W=48)
    bg = sky(w, h, top, bottom, hz)
    if fx == "stars":
        specks(bg, int(w * h / 2500), "#ffffff", (1, 3), 5)
    elif fx == "bubbles":
        specks(bg, int(w * h / 4000), "#bff4ff", (2, 6), 6, alpha=150)
        rays = Image.new("L", (w, h), 0); d = ImageDraw.Draw(rays)
        for i in range(5):
            x = w * (.15 + .18 * i)
            d.polygon([(x, 0), (x + w * .05, 0), (x + w * .2, h), (x + w * .1, h)], fill=40)
        rays = rays.filter(ImageFilter.GaussianBlur(w / 40))
        bg = ImageChops.add(bg, Image.merge("RGB", (rays, rays, rays)))
    elif fx == "snow":
        specks(bg, int(w * h / 1800), "#ffffff", (2, 5), 7, alpha=220)
    elif fx == "fireflies":
        sun = Image.new("L", (w, h), 0)
        ImageDraw.Draw(sun).ellipse([w * .62, h * .12, w * .62 + h * .22, h * .34], fill=230)
        sun = sun.filter(ImageFilter.GaussianBlur(h / 40))
        bg = ImageChops.add(bg, Image.merge("RGB", (sun, sun.point(lambda v: v * .85), sun.point(lambda v: v * .55))))
    scale = min(w * (.98 if tall else .62) / img.width, h * (.62 if tall else .86) / img.height)
    out = compose(bg, img, glow, scale, w / 2, h * (.47 if tall else .54), glow_col)
    if fx == "fireflies":
        specks(out, int(w * h / 9000), "#fff2a0", (2, 4), 8, area=(0, h * .4, w, h), alpha=230)
    if fx == "snow":
        specks(out, int(w * h / 5000), "#ffffff", (2, 4), 9, alpha=200)
    return out


if __name__ == "__main__":
    os.makedirs(OUT, exist_ok=True)
    idx_path = os.path.join(OUT, "index.json")
    try:
        idx = json.load(open(idx_path))
    except Exception:
        idx = {}
    for v, fn in SCENES.items():
        if v in idx:
            continue  # an official wallpaper exists, keep it
        key = v.replace(".", "_")
        draw(fn, 1600, 900, False).save(os.path.join(OUT, f"{key}-wide.webp"), "WEBP", quality=82, method=6)
        draw(fn, 480, 720, True).save(os.path.join(OUT, f"{key}-tall.webp"), "WEBP", quality=85, method=6)
        idx[v] = ["wide", "tall"]
        print("drew", v)
    json.dump(idx, open(idx_path, "w"))
