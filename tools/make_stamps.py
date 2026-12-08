#!/usr/bin/env python3
"""Case-file seal and class stamps.

The seal is the Foundation emblem in black, with the ring text around it.
The class mark is a rubber stamp of the word. Keter carries the skull
stamp from the printed file. No padlocks, no tick-mark gauges, no grey.
"""

from __future__ import annotations

import io
import math
import random
import urllib.request
from pathlib import Path

from PIL import Image, ImageDraw, ImageFilter, ImageFont

ROOT = Path(__file__).resolve().parents[1]
OUT = ROOT / "internal" / "bundle" / "insignia"
FONT = ROOT / "assets" / "fonts" / "PublicSans-Bold.ttf"
INK = (16, 16, 16, 255)


def font(size: int) -> ImageFont.FreeTypeFont:
    return ImageFont.truetype(str(FONT), size)


def fetch_logo() -> Image.Image:
    url = "https://scp-wiki.wdfiles.com/local--files/component:theme/logo.png"
    req = urllib.request.Request(url, headers={"User-Agent": "FoundationTerminal/1.0"})
    data = urllib.request.urlopen(req, timeout=30).read()
    src = Image.open(io.BytesIO(data)).convert("RGBA")
    out = Image.new("RGBA", src.size, (0, 0, 0, 0))
    sp, dp = src.load(), out.load()
    for y in range(src.height):
        for x in range(src.width):
            r, g, b, a = sp[x, y]
            if a < 40 or r + g + b > 420:
                continue
            dp[x, y] = INK
    box = out.getbbox()
    if box:
        out = out.crop(box)
    return out


def crisp(im: Image.Image, size: int) -> Image.Image:
    # Smooth the small source, then cut it back to black ink so the
    # emblem stays the real mark and does not turn into a grey disc.
    big = im.resize((size, size), Image.Resampling.LANCZOS)
    big = big.filter(ImageFilter.GaussianBlur(5.5))
    px = big.load()
    for y in range(size):
        for x in range(size):
            px[x, y] = INK if px[x, y][3] > 128 else (0, 0, 0, 0)
    return big


def paste_glyph(base: Image.Image, ch: str, cx: float, cy: float, ang: float, face: ImageFont.FreeTypeFont) -> None:
    bbox = face.getbbox(ch)
    w, h = bbox[2] - bbox[0] + 10, bbox[3] - bbox[1] + 10
    g = Image.new("L", (w, h), 0)
    ImageDraw.Draw(g).text((5 - bbox[0], 5 - bbox[1]), ch, font=face, fill=255)
    # Tops of the letters point outward. ang is y-down, 0 = east.
    rot = g.rotate(-math.degrees(ang) - 90, expand=True, resample=Image.Resampling.BICUBIC)
    ink = Image.new("RGBA", rot.size, INK)
    base.paste(ink, (int(cx - rot.size[0] / 2), int(cy - rot.size[1] / 2)), rot)


def ring_text(base: Image.Image, text: str, cx: float, cy: float, radius: float, face: ImageFont.FreeTypeFont, start: float, sweep: float) -> None:
    chars = [c for c in text if c != " "]
    gaps = []
    # Preserve spaces as extra angle rather than missing letters.
    weights = []
    for c in text:
        weights.append(1.8 if c == " " else 1.0)
    total = sum(weights) - weights[-1]
    acc = 0.0
    for c, w in zip(text, weights):
        ang = start + sweep * (acc / total)
        if c != " ":
            paste_glyph(base, c, cx + math.cos(ang) * radius, cy + math.sin(ang) * radius, ang, face)
        acc += w


def make_seal() -> None:
    S = 1024
    im = Image.new("RGBA", (S, S), (0, 0, 0, 0))
    d = ImageDraw.Draw(im)
    cx = cy = S / 2
    d.ellipse((16, 16, S - 16, S - 16), outline=INK, width=26)
    d.ellipse((108, 108, S - 108, S - 108), outline=INK, width=8)
    # Top reads upright. Bottom reads upright once the seal is turned.
    ring_text(im, "SCP FOUNDATION", cx, cy, 444, font(62), math.radians(-162), math.radians(144))
    ring_text(im, "SECURE · CONTAIN · PROTECT", cx, cy, 444, font(40), math.radians(18), math.radians(144))
    for ang in (0, math.pi):
        x, y = cx + math.cos(ang) * 444, cy + math.sin(ang) * 444
        d.ellipse((x - 7, y - 7, x + 7, y + 7), fill=INK)
    logo = crisp(fetch_logo(), 620)
    im.alpha_composite(logo, ((S - logo.size[0]) // 2, (S - logo.size[1]) // 2))
    im.save(OUT / "seal-file.png")


def punch(im: Image.Image, draw_fn) -> None:
    mask = Image.new("L", im.size, 0)
    draw_fn(ImageDraw.Draw(mask))
    px, mp = im.load(), mask.load()
    w, h = im.size
    for y in range(h):
        for x in range(w):
            if mp[x, y]:
                px[x, y] = (0, 0, 0, 0)


def draw_skull(im: Image.Image, cx: float, cy: float, s: float) -> None:
    d = ImageDraw.Draw(im)
    d.ellipse((cx - s, cy - s * 1.05, cx + s, cy + s * 0.72), fill=INK)
    d.rounded_rectangle((cx - s * 0.78, cy + s * 0.05, cx + s * 0.78, cy + s * 1.22), radius=int(s * 0.18), fill=INK)
    punch(im, lambda m: m.ellipse((cx - s * 0.62, cy - s * 0.62, cx - s * 0.16, cy - s * 0.08), fill=255))
    punch(im, lambda m: m.ellipse((cx + s * 0.16, cy - s * 0.62, cx + s * 0.62, cy - s * 0.08), fill=255))
    punch(im, lambda m: m.polygon(
        [(cx, cy - s * 0.02), (cx - s * 0.16, cy + s * 0.28), (cx + s * 0.16, cy + s * 0.28)],
        fill=255,
    ))
    top = cy + s * 0.42
    bot = cy + s * 1.02
    gap = s * 0.22
    tooth = s * 0.16
    x = cx - s * 0.62
    while x < cx + s * 0.62:
        punch(im, lambda m, x=x, top=top, bot=bot, tooth=tooth: m.rectangle((x, top, x + tooth, bot), fill=255))
        x += tooth + gap


def distress(im: Image.Image, seed: int) -> None:
    rng = random.Random(seed)
    px = im.load()
    w, h = im.size
    for y in range(h):
        for x in range(w):
            if px[x, y][3] < 20:
                continue
            if rng.random() < 0.035:
                px[x, y] = (0, 0, 0, 0)
    # A few missed strokes, the way a stamp skips.
    d = ImageDraw.Draw(im)
    for _ in range(5):
        x0 = rng.randint(0, w)
        y0 = rng.randint(0, h)
        d.line((x0, y0, x0 + rng.randint(-80, 80), y0 + rng.randint(-14, 14)), fill=(0, 0, 0, 0), width=rng.randint(2, 5))


def fit_word(word: str, max_w: int):
    size = 280
    face = font(size)
    bbox = face.getbbox(word)
    while bbox[2] - bbox[0] > max_w and size > 36:
        size -= 4
        face = font(size)
        bbox = face.getbbox(word)
    return face, bbox


def ring(d: ImageDraw.ImageDraw, box, width: int) -> None:
    d.ellipse(box, outline=INK, width=width)


def make_word_stamp(word: str, tilt: float) -> None:
    S = 900
    im = Image.new("RGBA", (S, S), (0, 0, 0, 0))
    d = ImageDraw.Draw(im)
    ring(d, (28, 28, S - 28, S - 28), 22)
    ring(d, (58, 58, S - 58, S - 58), 8)
    face, bbox = fit_word(word, int(S * 0.78))
    tw, th = bbox[2] - bbox[0], bbox[3] - bbox[1]
    d.text(((S - tw) / 2 - bbox[0], (S - th) / 2 - bbox[1]), word, font=face, fill=INK)
    im = im.rotate(tilt, resample=Image.Resampling.BICUBIC, expand=False)
    distress(im, abs(hash(word)) % 10000)
    im.save(OUT / f"stamp-{word.lower()}.png")


def make_keter() -> None:
    S = 900
    im = Image.new("RGBA", (S, S), (0, 0, 0, 0))
    d = ImageDraw.Draw(im)
    ring(d, (24, 24, S - 24, S - 24), 20)
    ring(d, (52, 52, S - 52, S - 52), 7)
    cx = cy = S / 2
    ring_text(im, "KETER  ·  KETER  ·  KETER  ·  ", cx, cy, 348, font(52), math.radians(-90), math.radians(360))
    draw_skull(im, cx, cy + 18, 188)
    im = im.rotate(4, resample=Image.Resampling.BICUBIC, expand=False)
    distress(im, 76)
    im.save(OUT / "stamp-keter.png")


def main() -> None:
    OUT.mkdir(parents=True, exist_ok=True)
    make_seal()
    print("seal")
    tilts = {
        "SAFE": -6,
        "EUCLID": 5,
        "THAUMIEL": -4,
        "APOLLYON": 6,
        "ARCHON": -5,
        "NEUTRALIZED": 3,
        "EXPLAINED": -3,
        "PENDING": 4,
        "ESOTERIC": -6,
        "UNCLASSIFIED": 2,
        "DECOMMISSIONED": -2,
    }
    for word, tilt in tilts.items():
        make_word_stamp(word, tilt)
        print(word)
    make_keter()
    print("KETER")


if __name__ == "__main__":
    main()
