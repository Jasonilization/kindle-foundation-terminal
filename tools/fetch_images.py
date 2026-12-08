#!/usr/bin/env python3
"""One photograph per SCP, sized for the full panel.

The picture is the first real image on the article. Avatars, rating
widgets, and component icons are not photographs. Articles with no
picture are left out: a blank file is not given a made-up plate.
"""

from __future__ import annotations

import io
import json
import re
import zipfile
from concurrent.futures import ThreadPoolExecutor, as_completed
from pathlib import Path
from urllib.request import Request, urlopen

from PIL import Image

Image.MAX_IMAGE_PIXELS = 250_000_000

ROOT = Path(__file__).resolve().parents[1]
WIKI = Path("/tmp/scp-src/content")
EPUB = Path("/tmp/scp-epub/complete.epub")
STAGING = Path("/tmp/scp-img")
OUT_DIR = ROOT / "internal" / "bundle"
KINDLE = ROOT / "kindle" / "extensions" / "foundation_terminal" / "bin"
DES = re.compile(r"^(SCP-\d+(?:-[A-Za-z0-9]+)?)$", re.I)
IMG = re.compile(r'<img[^>]+src="([^"]+)"', re.I)
SKIP = (
    "avatar.php",
    "rating",
    "/icon",
    "component:",
    "local--theme",
    "twemoji",
    "emoji",
    "spacer",
    "transparent.gif",
)
PART_LIMIT = 85_000_000


def ok_url(url: str) -> bool:
    low = url.lower()
    if not low.startswith("http"):
        return False
    if any(s in low for s in SKIP):
        return False
    host = low.split("/")[2] if "/" in low[8:] else ""
    if any(h in host for h in ("wdfiles.com", "wikidot.com", "wikimedia.org", "flickr.com", "scpwiki.com")):
        return True
    path = low.split("?")[0]
    return any(path.endswith(ext) for ext in (".jpg", ".jpeg", ".png", ".gif", ".webp", ".jfif", ".bmp"))


def add(found: dict[str, list[str]], des: str, url: str) -> None:
    if not DES.match(des) or not ok_url(url):
        return
    urls = found.setdefault(des, [])
    if url not in urls and len(urls) < 6:
        urls.append(url)


def collect() -> dict[str, list[str]]:
    found: dict[str, list[str]] = {}
    if WIKI.exists():
        for path in sorted(WIKI.glob("*.json")):
            data = json.loads(path.read_text())
            for key, it in data.items():
                if not isinstance(it, dict):
                    continue
                des = (it.get("scp") or key or "").upper()
                for raw in it.get("images") or []:
                    if isinstance(raw, str):
                        add(found, des, raw.replace("&amp;", "&"))
                html = it.get("raw_content") or ""
                for raw in IMG.findall(html):
                    add(found, des, raw.replace("&amp;", "&"))
            del data
    if EPUB.exists():
        z = zipfile.ZipFile(EPUB)
        names = set(z.namelist())
        for name in z.namelist():
            if not name.endswith(".xhtml"):
                continue
            raw = z.read(name).decode("utf-8", "replace")
            title = re.search(r"<title>(.*?)</title>", raw)
            if not title:
                continue
            plain = re.sub("<[^>]+>", "", title.group(1)).strip()
            m = re.match(r"(SCP-\d+(?:-[A-Za-z0-9]+)?)", plain, re.I)
            if not m:
                continue
            des = m.group(1).upper()
            for src in IMG.findall(raw):
                src = src.replace("&amp;", "&")
                for candidate in (src.lstrip("./"), "images/" + Path(src).name, src):
                    hit = candidate if candidate in names else None
                    if hit is None and ("../" + candidate) in names:
                        hit = "../" + candidate
                    if hit:
                        add(found, des, "epub:" + hit)
                        break
    return found


def squash(data: bytes) -> bytes | None:
    try:
        im = Image.open(io.BytesIO(data))
        im = im.convert("L")
    except Exception:
        return None
    if min(im.size) < 64 or max(im.size) < 120:
        return None
    im.thumbnail((1100, 1500), Image.Resampling.LANCZOS)
    buf = io.BytesIO()
    im.save(buf, format="JPEG", quality=62, optimize=True)
    out = buf.getvalue()
    if len(out) < 800:
        return None
    return out


def fetch_one(des: str, urls: list[str]) -> tuple[str, bytes | None]:
    dest = STAGING / f"{des}.jpg"
    if dest.exists() and dest.stat().st_size > 800:
        return des, dest.read_bytes()
    epub = None
    for url in urls:
        try:
            if url.startswith("epub:"):
                if epub is None:
                    epub = zipfile.ZipFile(EPUB)
                data = epub.read(url[5:])
            else:
                req = Request(url, headers={"User-Agent": "FoundationTerminal/1.0 (archival; grayscale thumbnail)"})
                with urlopen(req, timeout=40) as resp:
                    data = resp.read(20_000_000)
            if len(data) >= 20_000_000:
                continue
            jpg = squash(data)
            if jpg:
                dest.write_bytes(jpg)
                return des, jpg
        except Exception:
            continue
    return des, None


def pack() -> None:
    files = sorted(STAGING.glob("SCP-*.jpg"))
    OUT_DIR.mkdir(parents=True, exist_ok=True)
    KINDLE.mkdir(parents=True, exist_ok=True)
    for old in list(OUT_DIR.glob("images*.zip")) + list(KINDLE.glob("images*.zip")):
        old.unlink()
    part = 1
    used = PART_LIMIT
    z = None
    for path in files:
        data = path.read_bytes()
        if used + len(data) > PART_LIMIT:
            if z is not None:
                z.close()
            name = f"images-{part}.zip"
            z = zipfile.ZipFile(OUT_DIR / name, "w", compression=zipfile.ZIP_DEFLATED, compresslevel=6)
            used = 0
            part += 1
        z.writestr(path.name, data)
        used += len(data)
    if z is not None:
        z.close()
    for src in OUT_DIR.glob("images-*.zip"):
        (KINDLE / src.name).write_bytes(src.read_bytes())
    print("parts", part - 1, "files", len(files), flush=True)


def main() -> None:
    STAGING.mkdir(parents=True, exist_ok=True)
    found = collect()
    print("candidates", len(found), flush=True)
    ok = 0
    with ThreadPoolExecutor(max_workers=8) as pool:
        futs = [pool.submit(fetch_one, d, u) for d, u in found.items()]
        for n, fut in enumerate(as_completed(futs), 1):
            des, jpg = fut.result()
            if jpg:
                ok += 1
            if n % 250 == 0:
                print("progress", n, "of", len(found), "kept", ok, flush=True)
    print("kept", ok, flush=True)
    pack()


if __name__ == "__main__":
    main()
