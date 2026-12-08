#!/usr/bin/env python3
"""Pull the two document sections the case file actually shows.

Special Containment Procedures and Description, from the wiki source.
Not the addenda and not the experiment logs. Colour is not stored.
"""

from __future__ import annotations

import gzip
import json
import re
from pathlib import Path

SRC = Path("/tmp/scp-src/content")
OUT = Path(__file__).resolve().parents[1] / "internal" / "bundle" / "documents.json.gz"


def strip(s: str) -> str:
    s = re.sub(r"\[\[/?[^\]]*\]\]", " ", s)
    s = re.sub(r"\[\[module[^\]]*\]\]", " ", s, flags=re.I)
    s = re.sub(r"\[https?://\S+\s+([^\]]+)\]", r"\1", s)
    s = re.sub(r"\[\[\[(?:[^]|]+\|)?([^\]]+)\]\]\]", r"\1", s)
    s = re.sub(r"\*\*|__|\[\[|\]\]|##|@@", "", s)
    s = re.sub(r"<[^>]+>", " ", s)
    s = s.replace("\xa0", " ")
    s = re.sub(r"[ \t]+", " ", s)
    s = re.sub(r"\n{3,}", "\n\n", s)
    return s.strip()


def section(src: str, label: str) -> str:
    m = re.search(r"\*\*\s*" + re.escape(label) + r"\s*:\*\*\s*", src, re.I)
    if not m:
        m = re.search(r"<strong>\s*" + re.escape(label) + r"\s*:\s*</strong>\s*", src, re.I)
        if not m:
            return ""
    rest = src[m.end():]
    cuts = []
    m2 = re.search(r"\n\s*\*\*[^*\n]{2,80}:\*\*", rest)
    m3 = re.search(r"<strong>[^<]{2,80}:</strong>", rest)
    if m2:
        cuts.append(m2.start())
    if m3:
        cuts.append(m3.start())
    end = min(cuts) if cuts else min(len(rest), 6000)
    text = strip(rest[:end])
    if len(text) > 4500:
        text = text[:4500].rsplit(" ", 1)[0] + "…"
    return text


def main() -> None:
    docs = {}
    for path in sorted(SRC.glob("*.json")):
        print(path.name, flush=True)
        data = json.load(path.open())
        for key, it in data.items():
            src = it.get("raw_source") or it.get("raw_content") or ""
            des = it.get("scp") or key
            c = section(src, "Special Containment Procedures")
            d = section(src, "Description")
            if not c and not d:
                continue
            docs["scp:" + des] = {"c": c, "d": d}
        del data
    OUT.parent.mkdir(parents=True, exist_ok=True)
    raw = json.dumps(docs, ensure_ascii=False, separators=(",", ":")).encode()
    with gzip.open(OUT, "wb", compresslevel=6) as f:
        f.write(raw)
    print("docs", len(docs), "gz", OUT.stat().st_size)


if __name__ == "__main__":
    main()
