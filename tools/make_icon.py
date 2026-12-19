"""Build-time step: draw the Valtic "V" app icon (build/appicon.png + build/windows/icon.ico)."""
import os
from PIL import Image, ImageChops, ImageDraw, ImageFilter, ImageOps

ROOT = os.path.join(os.path.dirname(__file__), "..", "build")
S, N = 4, 4096
h = Image.linear_gradient("L").rotate(90).resize((N, N))
v = Image.linear_gradient("L").resize((N, N))
diag = ImageChops.add(h, v, scale=2)  # 0 at top-left, 255 at bottom-right
tile = ImageOps.colorize(diag, black=(0x5C, 0x7A, 0xFF), white=(0x22, 0x36, 0xCC)).convert("RGBA")
mask = Image.new("L", (N, N), 0)
ImageDraw.Draw(mask).rounded_rectangle((0, 0, N - 1, N - 1), radius=230 * S, fill=255)
img = Image.new("RGBA", (N, N), (0, 0, 0, 0))
img.paste(tile, (0, 0), mask)
V = [(250, 262), (404, 262), (512, 612), (620, 262), (774, 262), (582, 792), (442, 792)]
sh = Image.new("RGBA", (N, N), (0, 0, 0, 0))
ImageDraw.Draw(sh).polygon([(x * S, (y + 18) * S) for x, y in V], fill=(10, 20, 90, 110))
sh = sh.filter(ImageFilter.GaussianBlur(14 * S))
img = Image.alpha_composite(img, Image.composite(sh, Image.new("RGBA", (N, N), (0, 0, 0, 0)), mask))
ImageDraw.Draw(img).polygon([(x * S, y * S) for x, y in V], fill=(255, 255, 255, 255))
img = img.resize((1024, 1024), Image.LANCZOS)
os.makedirs(os.path.join(ROOT, "windows"), exist_ok=True)
img.save(os.path.join(ROOT, "appicon.png"))
img.save(os.path.join(ROOT, "windows", "icon.ico"), sizes=[(256, 256), (128, 128), (64, 64), (48, 48), (32, 32), (24, 24), (16, 16)])
print("icon written")
