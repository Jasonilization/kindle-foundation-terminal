#!/usr/bin/env python3
"""Build the reading copy from the Complete Collection, then fill gaps.

The book is the text that gets shown. Author notes, collab credits, and
license boxes are not part of a file. Supplements linked from an article
(the interview, the incident, the document) are appended to that article.
A neighbouring SCP is not. Articles the book does not contain fall back
to the wiki HTML with those same notes removed.
"""

from __future__ import annotations

import json
import re
import zipfile
from html.parser import HTMLParser
from pathlib import Path

EPUB = Path("/tmp/scp-epub/complete.epub")
WIKI = Path("/tmp/scp-src/content")
OUT = Path(__file__).resolve().parents[1] / "internal" / "bundle" / "articles.zip"

SCP_TITLE = re.compile(r"^(SCP-\d+(?:-[A-Za-z0-9]+)?)\b", re.I)
HEAD = re.compile(
    r"^(item\s*#|object\s*class|special\s+containment\s+procedures|description|"
    r"addendum\b[^:]{0,80}|appendix\b[^:]{0,40}|interview\b[^:]{0,60}|"
    r"discovery\b[^:]{0,30}|test\s+log\b[^:]{0,40}|experiment\b[^:]{0,50}|"
    r"incident\b[^:]{0,50}|document\b[^:]{0,50}|recovery\b[^:]{0,30}|"
    r"audio\s+log\b[^:]{0,60}|video\s+log\b[^:]{0,40}|exploration\b[^:]{0,40})\s*:?\s*(.*)$",
    re.I,
)
JUNK = re.compile(
    r"(licensing / citation|cite this page|more by this author|for information on how to use this component|"
    r"licensed under cc by-sa|filename:|this is a collab|huge thanks to|f\.a\.q\.|\{\$)",
    re.I,
)


class Blocks(HTMLParser):
    def __init__(self) -> None:
        super().__init__(convert_charrefs=True)
        self.parts: list[str] = []
        self.buf: list[str] = []
        self.skip = 0
        self.links: list[str] = []

    def handle_starttag(self, tag, attrs):
        attrs = dict(attrs)
        if tag in ("script", "style"):
            self.skip += 1
        if tag == "a" and attrs.get("href"):
            self.links.append(attrs["href"])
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


def clean_line(text: str) -> str:
    text = text.replace("\xa0", " ").replace("█", "■").replace("█", "■")
    text = text.replace("█", "■")
    text = re.sub(r"[█▇▆▅▄]{1,}", "■", text)
    return text.strip()


def to_lines(parts: list[str], drop_title: str = "") -> list[str]:
    lines: list[str] = []
    started = False
    for part in parts:
        part = clean_line(part)
        if not part or JUNK.search(part):
            if JUNK.search(part) and "licens" in part.lower():
                break
            if JUNK.search(part):
                continue
        if drop_title and part.lower() == drop_title.lower():
            continue
        m = HEAD.match(part)
        if m:
            started = True
            lines.append("# " + m.group(1).strip().upper())
            rest = m.group(2).strip()
            if rest:
                lines.append(rest)
            continue
        # Wiki extracts sometimes arrive with no label until a heading we already marked.
        if not started and len(part) < 80 and part.lower() in ("scp foundation", "rating"):
            continue
        started = True
        lines.append(part)
    # Drop a trailing license that used a different wording.
    while lines and JUNK.search(lines[-1]):
        lines.pop()
    return lines


def parse_xhtml(raw: str) -> tuple[str, list[str], list[str]]:
    title_m = re.search(r"<title>(.*?)</title>", raw, re.S)
    title = clean_line(re.sub(r"<[^>]+>", "", title_m.group(1))) if title_m else ""
    parser = Blocks()
    parser.feed(raw)
    parser.flush()
    return title, to_lines(parser.parts, title), parser.links


def wiki_lines(html: str) -> list[str]:
    parser = Blocks()
    parser.feed(html or "")
    parser.flush()
    lines = to_lines(parser.parts)
    # Anything before the first real section is an author note on the wiki extract.
    first = next((i for i, ln in enumerate(lines) if ln.startswith("# ")), None)
    if first is not None:
        lines = lines[first:]
    return lines


def designation(title: str) -> str:
    m = SCP_TITLE.match(title.strip())
    if not m:
        return ""
    return m.group(1).upper()


def main() -> None:
    book: dict[str, str] = {}
    if EPUB.exists():
        z = zipfile.ZipFile(EPUB)
        pages = {}
        for name in z.namelist():
            if not name.endswith(".xhtml"):
                continue
            title, lines, links = parse_xhtml(z.read(name).decode("utf-8", "replace"))
            pages[name] = (title, lines, links)
        by_file = {Path(n).name: n for n in pages}
        for name, (title, lines, links) in pages.items():
            des = designation(title)
            if not des or not lines:
                continue
            body = list(lines)
            for href in links:
                other_name = by_file.get(Path(href).name)
                if not other_name or other_name == name:
                    continue
                ot, ol, _ = pages[other_name]
                if designation(ot):
                    continue
                if not ol:
                    continue
                body.append("# " + ot.upper())
                body.extend(ol)
            text = "\n".join(body).strip()
            prev = book.get(des, "")
            if len(text) > len(prev):
                book[des] = text
        print("epub articles", len(book))

    wiki: dict[str, str] = {}
    if WIKI.exists():
        for path in sorted(WIKI.glob("*.json")):
            data = json.loads(path.read_text())
            for key, it in data.items():
                des = (it.get("scp") or key or "").upper()
                if not des.startswith("SCP-") or des in book:
                    continue
                html = it.get("raw_content") or ""
                if not html:
                    continue
                lines = wiki_lines(html)
                text = "\n".join(lines).strip()
                if len(text) < 40:
                    continue
                prev = wiki.get(des, "")
                if len(text) > len(prev):
                    wiki[des] = text
            del data
        print("wiki fallback", len(wiki))

    OUT.parent.mkdir(parents=True, exist_ok=True)
    with zipfile.ZipFile(OUT, "w", compression=zipfile.ZIP_DEFLATED, compresslevel=6) as z:
        for des, text in book.items():
            z.writestr(des + ".txt", text)
        for des, text in wiki.items():
            z.writestr(des + ".txt", text)
    print("zip", OUT.stat().st_size, "files", len(book) + len(wiki))
    sample = book.get("SCP-096", "")
    print("096 from", "epub" if "SCP-096" in book else "wiki", "chars", len(sample))
    print("\n".join(sample.splitlines()[:12]))


if __name__ == "__main__":
    main()
