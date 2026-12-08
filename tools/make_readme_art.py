#!/usr/bin/env python3
"""README plates for the repository front page.

The insignia are black ink on transparency, which is exactly right on the
GitHub page: it sits on the white body like a stamp on a file. This script
only trims the transparent margin and downsamples to twice the display size
for retina — the ink is never recoloured or redrawn, so the README shows the
same artwork the Kindle binary draws. Anything composited here would be a
second, drifting copy of the same mark.

    python3 tools/make_readme_art.py
"""

from __future__ import annotations

from pathlib import Path

from PIL import Image

ROOT = Path(__file__).resolve().parents[1]
INSIGNIA = ROOT / "internal" / "bundle" / "insignia"
OUT = ROOT / "docs" / "readme"

# Display width in the README, and the pixel width written to disk.
WIDTHS = {
    "o5-banner": 620,
    "stamp-safe": 82,
    "stamp-euclid": 82,
    "stamp-keter": 82,
    "stamp-thaumiel": 82,
    "stamp-apollyon": 82,
    "stamp-archon": 82,
    "stamp-explained": 82,
    "stamp-esoteric": 82,
    "stamp-unclassified": 82,
    "stamp-neutralized": 82,
    "stamp-pending": 82,
    "stamp-decommissioned": 82,
}

RETINA = 2


def prepare(name: str, display: int) -> Path:
    src = Image.open(INSIGNIA / f"{name}.png").convert("RGBA")
    box = src.getbbox()
    if box:
        src = src.crop(box)
    # Fit inside the target pixel width, keeping the mark's own aspect.
    w = display * RETINA
    h = max(1, round(src.height * w / src.width))
    src = src.resize((w, h), Image.Resampling.LANCZOS)
    out = OUT / f"{name}.png"
    out.parent.mkdir(parents=True, exist_ok=True)
    src.save(out, optimize=True)
    return out


if __name__ == "__main__":
    total = 0
    for name, display in WIDTHS.items():
        src = INSIGNIA / f"{name}.png"
        if not src.is_file():
            print(f"skip {name}: not in the bundle")
            continue
        out = prepare(name, display)
        total += out.stat().st_size
        print(f"{out.relative_to(ROOT)}  {out.stat().st_size/1024:.0f} KB  {out.name}")
    print(f"total {total/1024:.0f} KB")