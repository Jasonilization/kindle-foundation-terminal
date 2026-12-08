#!/usr/bin/env python3
"""Foundation emblem, seal, and the real object-class insignia.

The emblem is the three arrows with no outer ring. That is the mark that
spins while a page is drawing. The seal is the same emblem inside the
motto ring, for the case file. Class marks are the wiki's own insignia,
rendered as black ink.
"""

from __future__ import annotations

import io
import math
from pathlib import Path

import cairosvg
from PIL import Image, ImageDraw, ImageFont

ROOT = Path(__file__).resolve().parents[1]
OUT = ROOT / "internal" / "bundle" / "insignia"
SVG = Path("/tmp/scp-icons")
FONT = ROOT / "assets" / "fonts" / "BarlowCondensed-Bold.ttf"
if not FONT.exists():
    FONT = Path("/tmp/fonts/BarlowCondensed-Bold.ttf")
INK = (16, 16, 16, 255)


def font(size: int) -> ImageFont.FreeTypeFont:
    return ImageFont.truetype(str(FONT), size)


def paste_glyph(base: Image.Image, ch: str, cx: float, cy: float, ang: float, face: ImageFont.FreeTypeFont) -> None:
    bbox = face.getbbox(ch)
    w, h = bbox[2] - bbox[0] + 8, bbox[3] - bbox[1] + 8
    g = Image.new("L", (w, h), 0)
    ImageDraw.Draw(g).text((4 - bbox[0], 4 - bbox[1]), ch, font=face, fill=255)
    rot = g.rotate(-math.degrees(ang) - 90, expand=True, resample=Image.Resampling.BICUBIC)
    ink = Image.new("RGBA", rot.size, INK)
    base.paste(ink, (int(cx - rot.size[0] / 2), int(cy - rot.size[1] / 2)), rot)


def ring_text(base, text, cx, cy, radius, face, start, sweep) -> None:
    weights = [1.7 if c == " " else 1.0 for c in text]
    total = sum(weights) - weights[-1]
    acc = 0.0
    for c, w in zip(text, weights):
        ang = start + sweep * (acc / total)
        if c != " ":
            paste_glyph(base, c, cx + math.cos(ang) * radius, cy + math.sin(ang) * radius, ang, face)
        acc += w


def inward_arrows(d: ImageDraw.ImageDraw, cx: float, cy: float, scale: float) -> None:
    """Three arrows pointing inward. No circle is drawn around them."""
    for i in range(3):
        ang = -math.pi / 2 + i * 2 * math.pi / 3
        px, py = -math.sin(ang), math.cos(ang)
        tip = (cx + math.cos(ang) * 18 * scale, cy + math.sin(ang) * 18 * scale)
        base_r = 78 * scale
        tail_r = 168 * scale
        bx = cx + math.cos(ang) * base_r
        by = cy + math.sin(ang) * base_r
        hw, sw = 54 * scale, 20 * scale
        d.polygon(
            [
                tip,
                (bx + px * hw, by + py * hw),
                (bx - px * hw, by - py * hw),
            ],
            fill=INK,
        )
        d.polygon(
            [
                (bx + px * sw, by + py * sw),
                (bx - px * sw, by - py * sw),
                (cx + math.cos(ang) * tail_r - px * sw, cy + math.sin(ang) * tail_r - py * sw),
                (cx + math.cos(ang) * tail_r + px * sw, cy + math.sin(ang) * tail_r + py * sw),
            ],
            fill=INK,
        )


def make_emblem() -> Image.Image:
    """The wiki badge itself. No motto ring is drawn around it."""
    import urllib.request
    from PIL import ImageFilter

    url = "https://scp-wiki.wdfiles.com/local--files/component:theme/logo.png"
    req = urllib.request.Request(url, headers={"User-Agent": "FoundationTerminal/1.0"})
    raw = urllib.request.urlopen(req, timeout=30).read()
    src = Image.open(io.BytesIO(raw)).convert("RGBA")
    S = 900
    big = src.resize((S, S), Image.Resampling.LANCZOS)
    big = big.filter(ImageFilter.GaussianBlur(2.4))
    out = Image.new("RGBA", (S, S), (0, 0, 0, 0))
    sp, dp = big.load(), out.load()
    for y in range(S):
        for x in range(S):
            r, g, b, a = sp[x, y]
            if a > 80 and r + g + b < 480:
                dp[x, y] = INK
    box = out.getbbox()
    if box:
        pad = 16
        box = (max(0, box[0] - pad), max(0, box[1] - pad), min(S, box[2] + pad), min(S, box[3] + pad))
        out = out.crop(box)
    side = max(out.size)
    canvas = Image.new("RGBA", (side, side), (0, 0, 0, 0))
    canvas.paste(out, ((side - out.size[0]) // 2, (side - out.size[1]) // 2), out)
    return canvas


def make_seal(emblem: Image.Image) -> None:
    S = 1024
    im = Image.new("RGBA", (S, S), (0, 0, 0, 0))
    d = ImageDraw.Draw(im)
    d.ellipse((18, 18, S - 18, S - 18), outline=INK, width=22)
    d.ellipse((92, 92, S - 92, S - 92), outline=INK, width=6)
    cx = cy = S / 2
    ring_text(im, "SCP FOUNDATION", cx, cy, 452, font(58), math.radians(-162), math.radians(144))
    ring_text(im, "SECURE · CONTAIN · PROTECT", cx, cy, 452, font(36), math.radians(18), math.radians(144))
    for ang in (0, math.pi):
        x, y = cx + math.cos(ang) * 452, cy + math.sin(ang) * 452
        d.ellipse((x - 6, y - 6, x + 6, y + 6), fill=INK)
    mark = emblem.resize((560, 560), Image.Resampling.LANCZOS)
    im.alpha_composite(mark, ((S - 560) // 2, (S - 560) // 2))
    im.save(OUT / "seal-file.png")


def ink_from_svg(path: Path) -> Image.Image:
    png = cairosvg.svg2png(url=str(path), output_width=640, output_height=640)
    src = Image.open(io.BytesIO(png)).convert("RGBA")
    out = Image.new("RGBA", src.size, (0, 0, 0, 0))
    sp, dp = src.load(), out.load()
    for y in range(src.height):
        for x in range(src.width):
            r, g, b, a = sp[x, y]
            if a < 40:
                continue
            # The wiki glyphs are black line on white. Keep the ink, drop the paper.
            if r + g + b < 520:
                dp[x, y] = INK
    box = out.getbbox()
    if not box:
        return out
    cropped = out.crop(box)
    side = max(cropped.size) + 48
    canvas = Image.new("RGBA", (side, side), (0, 0, 0, 0))
    canvas.paste(cropped, ((side - cropped.size[0]) // 2, (side - cropped.size[1]) // 2), cropped)
    return canvas.resize((512, 512), Image.Resampling.LANCZOS)


def spin_frames(emblem: Image.Image) -> None:
    dest = OUT / "spin"
    dest.mkdir(parents=True, exist_ok=True)
    base = emblem.resize((520, 520), Image.Resampling.LANCZOS)
    for i in range(12):
        frame = Image.new("RGBA", (640, 640), (0, 0, 0, 0))
        rot = base.rotate(-i * 30, resample=Image.Resampling.BICUBIC, expand=False)
        frame.paste(rot, (60, 60), rot)
        frame.save(dest / f"{i:02d}.png")


def main() -> None:
    OUT.mkdir(parents=True, exist_ok=True)
    emblem = make_emblem()
    emblem.save(OUT / "emblem.png")
    make_seal(emblem)
    spin_frames(emblem)
    names = [
        "safe", "euclid", "keter", "thaumiel", "apollyon", "archon",
        "neutralized", "explained", "pending", "esoteric", "decommissioned",
        "uncontained", "ticonderoga", "cernunnos", "hiemal", "tiamat",
    ]
    for name in names:
        src = SVG / f"{name}.svg"
        if not src.exists():
            print("missing", name)
            continue
        ink_from_svg(src).save(OUT / f"class-{name}.png")
        print(name)
    print("emblem", emblem.size)


if __name__ == "__main__":
    main()
