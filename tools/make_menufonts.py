"""Makes the TTF fonts the in-game menu renderer embeds (Inter + Pixelify Sans).
Uses npm packages (woff2) and fontTools to convert. Run from the repo root."""
import os, subprocess, tarfile, glob, tempfile
from fontTools.ttLib import TTFont

out = os.path.join("internal", "core", "menufonts")
os.makedirs(out, exist_ok=True)
tmp = tempfile.mkdtemp()
for pkg in ["inter-ui@4.1.1", "@fontsource/pixelify-sans@5.3.1"]:
    subprocess.run(["npm", "pack", pkg, "--silent"], cwd=tmp, check=True, shell=(os.name == "nt"))
for t in glob.glob(os.path.join(tmp, "*.tgz")):
    with tarfile.open(t) as z:
        z.extractall(os.path.join(tmp, os.path.basename(t)[:-4]))

def conv(src, dst):
    f = TTFont(src)
    f.flavor = None
    f.save(os.path.join(out, dst))
    print("made", dst)

inter = glob.glob(os.path.join(tmp, "inter-ui-*", "package", "web-latin"))[0]
for w, n in [("Regular", 400), ("Medium", 500), ("SemiBold", 600), ("Bold", 700)]:
    conv(os.path.join(inter, f"Inter-{w}-subset.woff2"), f"inter-{n}.ttf")
pix = glob.glob(os.path.join(tmp, "fontsource-pixelify-sans-*", "package", "files", "pixelify-sans-latin-700-normal.woff2"))[0]
conv(pix, "pixelify-700.ttf")
