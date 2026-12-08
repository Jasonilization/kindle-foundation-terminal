#!/usr/bin/env python3
"""Extract the full readable text of every SCP article.

The terminal has to show the file itself. This keeps headings and paragraphs
from the wiki HTML and drops the markup. The EPUB on a Kindle, when present,
is still the owner's copy; this is the text the case file pages through.
"""

from __future__ import annotations

import json
import re
import zipfile
from html.parser import HTMLParser
from pathlib import Path

SRC = Path("/tmp/scp-src/content")
OUT = Path(__file__).resolve().parents[1] / "internal" / "bundle" / "articles.zip"

SKIP_PREFIX = ("item #", "object class")


class Blocks(HTMLParser):
    def __init__(self) -> None:
        super().__init__(convert_charrefs=True)
        self.parts: list[str] = []
        self.buf: list[str] = []
        self.skip = 0

    def handle_starttag(self, tag, attrs):
        if tag in ("script", "style"):
            self.skip += 1
        if tag in ("p", "div", "h1", "h2", "h3", "h4", "li", "br", "tr", "blockquote"):
            self.flush()

    def handle_endtag(self, tag):
        if tag in ("script", "style") and self.skip:
            self.skip -= 1
        if tag in ("p", "div", "h1", "h2", "h3", "h4", "li", "tr", "blockquote"):
            self.flush()

    def handle_data(self, data):
        if not self.skip:
            self.buf.append(data)

    def flush(self) -> None:
        text = re.sub(r"\s+", " ", "".join(self.buf)).strip()
        self.buf = []
        if text:
            self.parts.append(text)


HEAD = re.compile(
    r"^(special containment procedures|description|addendum\b[^:]{0,60}|appendix\b[^:]{0,40}|interview\b[^:]{0,40}|discovery\b[^:]{0,20}|test log\b[^:]{0,40}|experiment log\b[^:]{0,40}|incident log\b[^:]{0,40}|document\b[^:]{0,40}|recovery log\b[^:]{0,20})\s*:\s*(.*)$",
    re.I,
)


def to_file(html: str) -> str:
    parser = Blocks()
    parser.feed(html or "")
    parser.flush()
    lines: list[str] = []
    for part in parser.parts:
        low = part.lower()
        if low.startswith(SKIP_PREFIX):
            continue
        if low in ("scp foundation", "rating"):
            continue
        m = HEAD.match(part)
        if m:
            lines.append("# " + m.group(1).strip().upper())
            rest = m.group(2).strip()
            if rest:
                lines.append(rest)
            continue
        lines.append(part)
    text = "\n".join(lines).strip()
    text = text.replace("█", "■")
    return text


def main() -> None:
    OUT.parent.mkdir(parents=True, exist_ok=True)
    count = 0
    chars = 0
    with zipfile.ZipFile(OUT, "w", compression=zipfile.ZIP_DEFLATED, compresslevel=6) as z:
        seen = set()
        for path in sorted(SRC.glob("*.json")):
            print(path.name, flush=True)
            data = json.load(path.open())
            for key, it in data.items():
                des = it.get("scp") or key
                if des in seen:
                    continue
                html = it.get("raw_content") or ""
                if not html:
                    continue
                body = to_file(html)
                if len(body) < 40:
                    continue
                seen.add(des)
                z.writestr(des + ".txt", body)
                count += 1
                chars += len(body)
            del data
    print("articles", count, "chars", chars, "zip", OUT.stat().st_size)


if __name__ == "__main__":
    main()
