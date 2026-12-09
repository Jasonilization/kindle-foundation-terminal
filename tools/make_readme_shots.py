#!/usr/bin/env python3
"""README plates for the repository front page.

The README has to show the interface, and the only honest way to show it is to
run it. The dump tool draws every screen at the panel's own 1236x1648, so this
script picks the frames that describe the interface best and writes each one as
a black-and-white plate: two levels, no cream, no tint. Nothing is redrawn or
recoloured — the reader sees the same frame the Kindle draws, minus the pixels
the page does not need and minus the paper colour the Kindle panel does not
have.

    go build -o /tmp/ft-host ./cmd/terminal
    /tmp/ft-host -dump docs/shots     # the full set, not committed
    python3 tools/make_readme_shots.py
"""

from __future__ import annotations

from pathlib import Path

from PIL import Image

ROOT = Path(__file__).resolve().parents[1]
SRC = ROOT / "docs" / "shots"
OUT = ROOT / "docs" / "readme" / "shots"

# Width on the page, and the pixel width written to disk, for retina.
PLATES = {
    "home": 390,
    "case": 390,
    "database": 390,
    "classes": 390,
    "council": 390,
    "photo": 390,
    "lookup": 390,
}

RETINA = 2

# Frames from the dump, and the page widths they are written at.
FRAMES = {
    "home": ("04-home", 390),
    "case": ("07-scp-173", 390),
    "database": ("05-database", 390),
    "classes": ("21-classes", 390),
    "council": ("29b-o5-brief", 390),
    "photo": ("38-photo", 390),
    "lookup": ("04a-scp-lookup", 390),
}

# The panel's own paper is a warm cream and its ink a set of greys. This page
# is black and white, so everything at or below the midway grey becomes ink and
# everything above it becomes paper. The values on a frame sit far apart — the
# paper reads 244, the dimmest ink 16 — so the threshold lands on either side
# of them without touching a stroke.
THRESHOLD = 128


def twotone(im: Image.Image) -> Image.Image:
    grey = im.convert("L")
    return grey.point(lambda v: 255 if v > THRESHOLD else 0).convert("1")


if __name__ == "__main__":
    OUT.mkdir(parents=True, exist_ok=True)
    total = 0
    for name, (frame, width) in FRAMES.items():
        im = Image.open(SRC / f"{frame}.png").convert("RGB")
        w = width * RETINA
        h = max(1, round(im.height * w / im.width))
        im = im.resize((w, h), Image.Resampling.LANCZOS)
        out = OUT / f"{name}.png"
        twotone(im).save(out, optimize=True)
        total += out.stat().st_size
        print(f"{out.relative_to(ROOT)}  {out.stat().st_size / 1024:.0f} KB  {w}x{h}")
    print(f"total {total / 1024 / 1024:.2f} MB")