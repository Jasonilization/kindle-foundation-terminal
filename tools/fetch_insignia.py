#!/usr/bin/env python3
"""Download SCP Wiki insignia and write grayscale PNGs.

Sources are the wiki's own files (CC BY-SA 3.0). Nothing here is redrawn.
Colour is discarded. Output is grayscale, with transparency kept.
"""

from __future__ import annotations

import gzip
import io
import json
import re
import urllib.request
from pathlib import Path

import cairosvg
from PIL import Image, ImageOps

ROOT = Path(__file__).resolve().parents[1]
OUT = ROOT / "internal" / "bundle" / "insignia"
SRC = Path("/tmp/scp-src")
UA = "FoundationTerminal/1.0 (insignia mirror; CC BY-SA)"

GREEK = [
    "alpha", "beta", "gamma", "delta", "epsilon", "zeta", "eta", "theta",
    "iota", "kappa", "lambda", "mu", "nu", "xi", "omicron", "pi", "rho",
    "sigma", "tau", "upsilon", "phi", "chi", "psi", "omega",
]


def get(url: str) -> bytes:
    req = urllib.request.Request(url, headers={"User-Agent": UA})
    with urllib.request.urlopen(req, timeout=40) as resp:
        return resp.read()


def to_gray(data: bytes, svg: bool) -> Image.Image:
    if svg:
        png = cairosvg.svg2png(bytestring=data, output_width=512, output_height=512)
        im = Image.open(io.BytesIO(png)).convert("RGBA")
    else:
        im = Image.open(io.BytesIO(data)).convert("RGBA")
    # Fit into a square without stretching.
    side = max(im.size)
    canvas = Image.new("RGBA", (side, side), (0, 0, 0, 0))
    canvas.paste(im, ((side - im.size[0]) // 2, (side - im.size[1]) // 2), im)
    im = canvas
    r, g, b, a = im.split()
    gray = ImageOps.grayscale(Image.merge("RGB", (r, g, b)))
    gray = ImageOps.autocontrast(gray)
    out = Image.merge("RGBA", (gray, gray, gray, a))
    return out.resize((256, 256), Image.Resampling.LANCZOS)


def save(im: Image.Image, rel: str) -> None:
    path = OUT / rel
    path.parent.mkdir(parents=True, exist_ok=True)
    im.save(path, "PNG", optimize=True)


def mode_of(im: Image.Image) -> str:
    """light: pale art on transparency (the wiki logo). ink: dark art."""
    px = im.getdata()
    light = dark = trans = 0
    for r, g, b, a in px:
        if a < 16:
            trans += 1
            continue
        if r > 180:
            light += 1
        else:
            dark += 1
    if trans > (light + dark) and light > dark * 2:
        return "light"
    return "ink"


def slug_mtf(text: str) -> str:
    m = re.search(r"MTF[\s\-]+([A-Za-z]+)\s*-\s*(\d+)", text, re.I)
    if not m:
        return ""
    return f"mtf-{m.group(1).lower()}-{int(m.group(2))}"


def filename_mtf(name: str) -> str:
    stem = Path(name).stem.lower().replace("_", "-").replace(" ", "-")
    stem = re.sub(r"-logo\d*$", "", stem)
    stem = stem.replace("logo", "")
    m = re.search(r"([a-z]+)-?(\d+)", stem)
    if not m:
        return ""
    word, num = m.group(1), int(m.group(2))
    if word not in GREEK and word not in {"stigma", "sampi"}:
        return ""
    return f"mtf-{word}-{num}"


def main() -> None:
    if OUT.exists():
        for p in OUT.rglob("*"):
            if p.is_file():
                p.unlink()
    manifest: dict[str, dict] = {}
    credits = []

    def add(key: str, rel: str, data: bytes, svg: bool, source: str, title: str) -> None:
        if key in manifest:
            return
        try:
            im = to_gray(data, svg)
        except Exception as exc:
            print("skip", key, exc)
            return
        save(im, rel)
        manifest[key] = {"file": rel, "mode": mode_of(im), "source": source, "title": title}
        credits.append({"key": key, "title": title, "source": source, "license": "CC BY-SA 3.0"})
        print("ok", key)

    # Foundation emblem.
    logo = get("https://scp-wiki.wdfiles.com/local--files/main/logo_white.png")
    add("seal", "brand/logo.png", logo, False, "https://scp-wiki.wdfiles.com/local--files/main/logo_white.png", "SCP Foundation emblem")

    # Object-class and ACS icons from the wiki's anomaly class bar.
    css = (SRC / "component_anomaly-class-bar.html").read_text(errors="replace")
    icons = sorted(set(re.findall(r"component:anomaly-class-bar/([a-z0-9\-]+-icon)\.svg", css)))
    for name in icons:
        url = f"https://scp-wiki.wdfiles.com/local--files/component%3Aanomaly-class-bar/{name}.svg"
        try:
            data = get(url)
        except Exception as exc:
            print("fail", name, exc)
            continue
        key = "class:" + name.replace("-icon", "")
        add(key, f"class/{name}.png", data, True, url, name)

    # Site and area insignia published on the facility page.
    fac = (SRC / "facilities.html").read_text(errors="replace")
    sites = sorted(set(re.findall(r"https://scp-wiki\.wdfiles\.com/local--files/secure-facilities-locations/((?:Site|Area)-[^\"']+\.(?:svg|png))", fac)))
    cat = json.load(gzip.open(ROOT / "data" / "catalog.json.gz"))
    by_des = {}
    for e in cat["entities"]:
        if e["type"] in {"site", "mtf", "org"}:
            by_des.setdefault(re.sub(r"[^a-z0-9]+", "", e.get("designation", "").lower()), e["id"])
            by_des.setdefault(re.sub(r"[^a-z0-9]+", "", e["id"].split(":", 1)[-1].lower()), e["id"])

    for fn in sites:
        url = "https://scp-wiki.wdfiles.com/local--files/secure-facilities-locations/" + fn.replace(" ", "%20")
        stem = Path(fn).stem
        key_guess = re.sub(r"[^a-z0-9]+", "", stem.lower())
        eid = by_des.get(key_guess)
        if not eid:
            # Site-01 is stored as site-1 after numeric normalisation.
            m = re.fullmatch(r"(site|area)-0*(\d+)(?:-0*(\d+))?", stem.lower())
            if m:
                alt = m.group(1) + m.group(2) + (m.group(3) or "")
                eid = by_des.get(alt) or by_des.get(m.group(1) + "-" + m.group(2))
        if not eid:
            eid = "site:" + stem.lower()
        try:
            data = get(url)
        except Exception as exc:
            print("fail", fn, exc)
            continue
        add(eid, "site/" + Path(fn).stem.lower() + ".png", data, fn.lower().endswith(".svg"), url, stem)

    # Task-force insignia on the hub page: use the full file, not the thumbnail.
    hub = (SRC / "task-forces.html").read_text(errors="replace")
    parts = re.split(r"<h1[^>]*>", hub)
    for part in parts[1:]:
        hm = re.match(r"(.*?)</h1>", part, re.S)
        if not hm:
            continue
        heading = re.sub(r"<[^>]+>", "", hm.group(1))
        heading = re.sub(r"\s+", " ", heading).strip()
        code = slug_mtf(heading)
        if not code:
            continue
        m = re.search(r'href="(https://scp-wiki\.wdfiles\.com/local--files/[^"]+)"', part)
        if not m:
            m = re.search(r'src="(https://scp-wiki\.wdfiles\.com/local--(?:files|resized-images)/[^"]+)"', part)
        if not m:
            continue
        url = m.group(1)
        url = url.replace("/local--resized-images/", "/local--files/").split("/small.")[0]
        if url.endswith("/small.jpg") or url.endswith("/small.png"):
            continue
        try:
            data = get(url)
        except Exception as exc:
            print("fail", code, exc)
            continue
        eid = "mtf:" + code
        # Second use of a designation.
        n = 2
        while eid in manifest:
            eid = f"mtf:{code}#{n}"
            n += 1
        ext = "svg" if url.lower().endswith(".svg") else "png"
        add(eid, f"mtf/{code}{'' if n == 2 else '-' + str(n-1)}.png", data, ext == "svg", url, heading)

    # Additional insignia named on the complete list.
    listing = (SRC / "mtf-list.html").read_text(errors="replace")
    extra = sorted(set(re.findall(r"https://scp-wiki\.wdfiles\.com/local--files/[^\"']+\.(?:png|jpg|jpeg|svg)", listing, re.I)))
    for url in extra:
        if any(s in url for s in ("nav:", "social-", "logo", "black.png")):
            continue
        code = filename_mtf(urllib.parse.unquote(url.rsplit("/", 1)[-1]) if False else url)
        # filename from url path
        from urllib.parse import unquote
        code = filename_mtf(unquote(url.split("?")[0].rsplit("/", 1)[-1]))
        if not code:
            continue
        eid = "mtf:" + code
        if eid in manifest:
            continue
        try:
            data = get(url)
        except Exception as exc:
            print("fail", url, exc)
            continue
        add(eid, f"mtf/{code}.png", data, url.lower().endswith(".svg"), url, code)

    # Group-of-interest emblems from the GoI hub.
    org_map = {
        "chaos-insurgency-1.png": "org:chaos-insurgency",
        "global-occult-coalition-1.png": "org:goc",
        "broken-god-1.png": "org:broken-god",
        "are-we-cool-yet-1.png": "org:awcy",
        "anderson-1.png": "org:anderson",
        "alexylva-1.png": "org:alexylva",
        "daevite-1.png": "org:daeva",
        "factory-1.png": "org:factory",
        "fifthist-1.png": "org:fifth",
        "gamers-against-weed-1.png": "org:gaw",
        "herman-fuller-1.png": "org:fuller",
        "manna-charitable-foundation-1.png": "org:manna",
        "oneiroi-1.png": "org:oneiroi",
        "parawatch.png": "org:parawatch",
        "prometheus.png": "org:prometheus",
        "sarkic-1.png": "org:sarkic",
        "dr-wondertainment.png": "org:wondertainment",
        "unusual-incidents-unit.png": "org:uiu",
    }
    # Serpent's Hand and MC&D and Horizon and Wilson's may use different filenames.
    goi = (SRC / "groups-of-interest.html").read_text(errors="replace")
    gimgs = sorted(set(re.findall(r"https://scp-wiki\.wdfiles\.com/local--files/groups-of-interest/[^\"']+", goi)))
    for url in gimgs:
        fn = url.rsplit("/", 1)[-1].lower()
        eid = org_map.get(fn)
        if eid is None:
            # Keep every emblem, keyed by filename, and also try a loose match.
            loose = re.sub(r"-\d+\.png$|\.png$", "", fn)
            for guess, oid in (
                ("serpent", "org:serpents-hand"),
                ("marshall", "org:mcd"),
                ("carter", "org:mcd"),
                ("horizon", "org:horizon"),
                ("wilson", "org:wws"),
                ("uiu", "org:uiu"),
                ("unusual", "org:uiu"),
                ("shark", "org:spc"),
                ("three-moon", "org:three-moons"),
                ("wondertainment", "org:wondertainment"),
            ):
                if guess in loose and oid not in manifest:
                    eid = oid
                    break
        if eid is None:
            eid = "goi-file:" + Path(fn).stem
        if eid in manifest:
            continue
        try:
            data = get(url)
        except Exception as exc:
            print("fail", fn, exc)
            continue
        add(eid, "org/" + Path(fn).stem + ".png", data, False, url, fn)

    (OUT / "manifest.json").write_text(json.dumps(manifest, indent=2))
    (ROOT / "docs" / "INSIGNIA.json").write_text(json.dumps(credits, indent=2))
    print("manifest", len(manifest), "files")


if __name__ == "__main__":
    main()
