#!/usr/bin/env python3
"""Plates for the README front page.

The insignia are black ink on transparency, which is invisible against the
dark theme GitHub serves to half its readers. They are recoloured to a single
mid grey here: one value that carries on both a white page and GitHub's dark
one, without a card, a plate or a plate-coloured rectangle around it. The
shapes are the bundle's own, trimmed and scaled — nothing is redrawn, so the
page and the Kindle binary cannot drift.

Run it after adding a class to internal/bundle/insignia:

    python3 tools/make_readme_art.py
"""

from __future__ import annotations

from pathlib import Path

from PIL import Image

ROOT = Path(__file__).resolve().parents[1]
INSIGNIA = ROOT / "internal" / "bundle" / "insignia"
OUT = ROOT / "docs" / "readme"

# Mid grey: dark enough to read on white, light enough to read on GitHub dark.
GREY = (128, 128, 128, 255)

# The classes the classification view actually lists.
CLASSES = [
    "safe", "euclid", "keter", "thaumiel", "apollyon", "archon",
    "esoteric", "explained", "uncontained", "neutralized",
    "decommissioned", "pending",
]

# Longest edge in pixels, per plate.
SIZES = {"class": 200, "o5-banner": 1100, "emblem": 260}


def trim(im: Image.Image) -> Image.Image:
    box = im.getbbox()
    return im.crop(box) if box else im


def grey(im: Image.Image) -> Image.Image:
    """One ink, the mark's own alpha. No background, no card."""
    out = Image.new("RGBA", im.size, (0, 0, 0, 0))
    src, dst = im.load(), out.load()
    for y in range(im.height):
        for x in range(im.width):
            a = src[x, y][3]
            if a:
                dst[x, y] = (GREY[0], GREY[1], GREY[2], a)
    return out


def scale(im: Image.Image, edge: int) -> Image.Image:
    """Longest edge becomes `edge`, aspect untouched."""
    w, h = im.size
    if w >= h:
        return im.resize((edge, max(1, round(h * edge / w))), Image.Resampling.LANCZOS)
    return im.resize((max(1, round(w * edge / h)), edge), Image.Resampling.LANCZOS)


def write(im: Image.Image, name: str) -> Path:
    OUT.mkdir(parents=True, exist_ok=True)
    out = OUT / name
    im.save(out, optimize=True)
    print(f"{out.relative_to(ROOT)}  {out.stat().st_size / 1024:.0f} KB  {im.size[0]}x{im.size[1]}")
    return out


if __name__ == "__main__":
    for name in CLASSES:
        src = INSIGNIA / f"class-{name}.png"
        if src.is_file():
            write(grey(scale(trim(Image.open(src).convert("RGBA")), SIZES["class"])), f"class-{name}.png")
    for name in ("emblem",):
        src = INSIGNIA / f"{name}.png"
        if src.is_file():
            write(grey(scale(trim(Image.open(src).convert("RGBA")), SIZES["emblem"])), "logo.png")
    src = INSIGNIA / "o5-banner.png"
    if src.is_file():
        write(grey(scale(trim(Image.open(src).convert("RGBA")), SIZES["o5-banner"])), "o5-banner.png")