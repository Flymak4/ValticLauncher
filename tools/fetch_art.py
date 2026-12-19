"""Build-time step: download Mojang's official update wallpaper packs from
minecraft.net/collectibles, take the 16:9 and 9:16 images, shrink them to WebP
and write them to frontend/art/ (embedded into the launcher).

Never fails the build: anything that can't be fetched is skipped and the
launcher falls back to patch-note art for that version.
"""
import io, json, os, sys, zipfile, urllib.request
from concurrent.futures import ThreadPoolExecutor
from PIL import Image

BASE = "https://www.minecraft.net/content/dam/minecraftnet/games/minecraft/software/"
PACKS = {
    "26.4": "wallpapers_deep_freeze_drop", "26.3": "wallpapers_wilderness_bound_drop",
    "26.2": "wallpapers_chaos_cubed_drop", "26.1": "wallpapers_tiny_takeover_drop",
    "1.21.11": "wallpapers_mounts_of_mayhem_drop", "1.21.9": "wallpapers_the_copper_age_drop-1",
    "1.21.6": "wallpapers_chase_the_skies_update", "1.21.5": "wallpapers_spring_to_life_update",
    "1.21.4": "wallpapers_the_garden_awakens_update", "1.21.2": "wallpapers_bundles_of_bravery",
    "1.21": "wallpapers_tricky_trials_update2", "1.20": "Minecraft_Trails_and_Tales_.Net",
    "1.19": "wallpaper_minecraft_wild_update", "1.18": "wallpapers_minecraft_caves_cliffs(part2)",
    "1.17": "wallpapers_minecraft_caves_cliffs(part1)", "1.16": "wallpapers_minecraft_nether_update",
    "1.15": "wallpapers_minecraft_buzzybees", "1.14": "wallpapers_minecraft_village_pillage",
    "1.13": "wallpapers_minecraft_update_aquatic", "1.12": "wallpapers_minecraft_world_color",
}
OUT = os.path.join(os.path.dirname(__file__), "..", "frontend", "art")
UA = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0 Safari/537.36"


def images(z):
    names = [n for n in z.namelist() if not n.startswith("__MACOSX") and not n.endswith("/")]
    if names and all(n.lower().endswith(".zip") for n in names):  # pack of packs (Wild Update)
        return images(zipfile.ZipFile(io.BytesIO(z.read(names[0]))))
    return z, [n for n in names if n.lower().endswith((".png", ".jpg", ".jpeg"))]


def pick(names, sizes):
    for s in sizes:
        c = [n for n in names if s in n]
        if c:
            return next((n for n in c if "MCV_SPR26" in n), c[0])


def fit(img, w, h):
    img = img.convert("RGB")
    s = max(w / img.width, h / img.height)
    img = img.resize((round(img.width * s), round(img.height * s)), Image.LANCZOS)
    l, t = (img.width - w) // 2, (img.height - h) // 2
    return img.crop((l, t, l + w, t + h))


def one(item):
    v, pack = item
    try:
        req = urllib.request.Request(BASE + urllib.parse.quote(pack) + ".zip", headers={"User-Agent": UA})
        data = urllib.request.urlopen(req, timeout=120).read()
        z, names = images(zipfile.ZipFile(io.BytesIO(data)))
        key, got = v.replace(".", "_"), []
        for kind, sizes, (w, h) in (("wide", ["1920x1080", "2560x1440", "2058x1440"], (1600, 900)),
                                    ("tall", ["1080x1920"], (480, 720))):
            n = pick(names, sizes)
            if n:
                fit(Image.open(io.BytesIO(z.read(n))), w, h).save(os.path.join(OUT, f"{key}-{kind}.webp"), "WEBP", quality=80, method=6)
                got.append(kind)
        print(v, got, flush=True)
        return v, got
    except Exception as e:  # keep building without this one
        print(v, "skipped:", e, flush=True)
        return v, []


if __name__ == "__main__":
    import urllib.parse
    os.makedirs(OUT, exist_ok=True)
    with ThreadPoolExecutor(6) as ex:
        res = dict(ex.map(one, PACKS.items()))
    index = {v: k for v, k in res.items() if k}
    with open(os.path.join(OUT, "index.json"), "w") as f:
        json.dump(index, f)
    print(f"art: {len(index)}/{len(PACKS)} updates")
    sys.exit(0)
