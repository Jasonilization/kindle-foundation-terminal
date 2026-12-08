#!/usr/bin/env python3
"""Build the local Foundation archive from SCP Wiki metadata and article source.

The EPUB the owner keeps on the Kindle stays the reading copy. This catalog
stores designations, titles, short excerpts, and the cross-reference graph.
It does not store full articles.

Source text is CC BY-SA 3.0, SCP Wiki contributors.
https://scp-wiki.wikidot.com/licensing-guide
Metadata dump: https://scp-data.tedivm.com/
"""

from __future__ import annotations

import gzip
import html
import json
import os
import re
import urllib.request
from collections import defaultdict
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
SRC = Path(os.environ.get("SCP_SRC", "/tmp/scp-src"))
OUT = ROOT / "data" / "catalog.json.gz"

RETRIEVED = "2026-11-28"
WIKI = "https://scp-wiki.wikidot.com/"
LICENSE = "CC BY-SA 3.0"

CLASS_TAGS = [
    ("apollyon", "Apollyon"),
    ("archon", "Archon"),
    ("thaumiel", "Thaumiel"),
    ("keter", "Keter"),
    ("euclid", "Euclid"),
    ("safe", "Safe"),
    ("neutralised", "Neutralized"),
    ("neutralized", "Neutralized"),
    ("explained", "Explained"),
    ("decommissioned", "Decommissioned"),
    ("pending", "Pending"),
]

CONF_RANK = {
    "documented": 4,
    "extracted": 3,
    "literature": 3,
    "fictional-interface": 2,
    "inferred": 1,
    "unknown": 0,
}

SKIP_SLUG_PREFIXES = (
    "component:",
    "fragment:",
    "nav:",
    "forum:",
    "system:",
    "css:",
    "theme:",
    "javascript:",
    "http://",
    "https://",
    "*http",
    "user:",
)
SKIP_SLUGS = {
    "",
    "licensing-guide",
    "license-box",
    "how-to-write-an-scp",
    "guide-hub",
    "guide-for-newbies",
    "scp-series",
    "scp-series-2",
    "scp-series-3",
    "scp-series-4",
    "scp-series-5",
    "scp-series-6",
    "scp-series-7",
    "scp-series-8",
    "scp-series-9",
    "scp-series-10",
    "main",
    "top",
    "side",
    "footer",
}

# Codename aliases distinctive enough to scan for. Inferred, not official assignment.
MTF_ALIASES = {
    "nine-tailed fox": "epsilon-11",
    "red right hand": "alpha-1",
    "hammer down": "nu-7",
    "maz hatters": "beta-7",
    "mole rats": "zeta-9",
    "pandora's box": "omega-7",
    "see no evil": "eta-10",
    "red herrings": "gamma-5",
    "white rabbits": "lambda-5",
    "damn feds": "iota-10",
    "highest bidders": "mu-3",
    "samsara": "tau-5",
}

LITERATURE = [
    ("person:gears", "Dr. Gears", ["dr. gears", "doctor gears"]),
    ("person:clef", "Dr. Alto Clef", ["dr. clef", "alto clef", "doctor clef"]),
    ("person:glass", "Dr. Simon Glass", ["dr. glass", "simon glass", "dr. simon glass"]),
    ("person:light", "Dr. Sophia Light", ["sophia light", "dr. light"]),
    ("person:kondraki", "Dr. Benjamin Kondraki", ["kondraki"]),
    ("person:crow", "Dr. Kain Pathos Crow", ["pathos crow", "kain pathos"]),
]


def unescape(s: str) -> str:
    return html.unescape(s or "").replace("\xa0", " ").replace("\u200b", "")


def clean_ws(s: str) -> str:
    return re.sub(r"\s+", " ", s).strip()


def strip_markup(s: str) -> str:
    s = unescape(s)
    s = re.sub(r"\[\[/?[^\]]*\]\]", " ", s)
    s = re.sub(r"\[\[module[^\]]*\]\]", " ", s, flags=re.I)
    s = re.sub(r"\[https?://\S+\s+([^\]]+)\]", r"\1", s)
    s = re.sub(r"\[\[\[(?:[^]|]+\|)?([^\]]+)\]\]\]", r"\1", s)
    s = re.sub(r"\*\*|__|\[\[|\]\]|##|@@", "", s)
    s = re.sub(r"<[^>]+>", " ", s)
    return clean_ws(s)


def clip(s: str, n: int = 280) -> str:
    s = clean_ws(s)
    if len(s) <= n:
        return s
    cut = s[: n - 1].rsplit(" ", 1)[0]
    return (cut or s[: n - 1]).rstrip(".,;:") + "…"


def section(src: str, label: str) -> str:
    m = re.search(r"\*\*\s*" + re.escape(label) + r"\s*:\*\*\s*", src, re.I)
    if not m:
        # HTML fallback
        m = re.search(
            r"<strong>\s*" + re.escape(label) + r"\s*:\s*</strong>\s*",
            src,
            re.I,
        )
        if not m:
            return ""
    rest = src[m.end() :]
    m2 = re.search(r"\n\s*\*\*[^*\n]{2,80}:\*\*", rest)
    m3 = re.search(r"<strong>[^<]{2,80}:</strong>", rest)
    end = len(rest)
    if m2:
        end = min(end, m2.start())
    if m3:
        end = min(end, m3.start())
    return strip_markup(rest[:end])


def slug_key(slug: str) -> str:
    slug = unescape(slug).strip().lower()
    slug = slug.split("|", 1)[0].strip()
    slug = slug.split("#", 1)[0].strip()
    slug = slug.split("?", 1)[0].strip()
    if slug.startswith("/"):
        slug = slug[1:]
    if "wikidot.com/" in slug:
        slug = slug.split("wikidot.com/", 1)[1]
    slug = slug.strip("/")
    return slug


def skip_slug(slug: str) -> bool:
    if not slug or slug in SKIP_SLUGS:
        return True
    if any(slug.startswith(p) for p in SKIP_SLUG_PREFIXES):
        return True
    if "author-page" in slug or "author page" in slug or slug.endswith("-s-proposal") and False:
        return True
    if "author" in slug and "page" in slug:
        return True
    if " " in slug:
        return True
    return False


def norm_site_label(label: str) -> str:
    m = re.search(r"\b(Site|Area)-([A-Za-z0-9θ\-]+)", label or "", re.I)
    if not m:
        return ""
    kind = m.group(1).title()
    suf = m.group(2)
    m2 = re.fullmatch(r"0*(\d+)(?:-0*(\d+))?", suf)
    if m2 and m2.group(2):
        suf = f"{int(m2.group(1))}-{int(m2.group(2))}"
    elif re.fullmatch(r"\d+", suf):
        suf = str(int(suf))
    return f"{kind}-{suf}"


def site_id(label: str) -> str:
    n = norm_site_label(label)
    if not n:
        return ""
    return "site:" + n.lower()


def norm_mtf_label(label: str) -> str:
    m = re.search(r"MTF[\s\-]+([A-Za-z]+)\s*-\s*(\d+)", label or "", re.I)
    if not m:
        return ""
    return f"mtf-{m.group(1).lower()}-{int(m.group(2))}"


def mtf_id_for(label: str) -> str:
    n = norm_mtf_label(label)
    return ("mtf:" + n) if n else ""


def titles_from_html(text: str) -> dict[str, str]:
    out = {}
    for m in re.finditer(
        r'<a href="/([^"]+)">\s*(SCP-[^<]+)</a>\s*(?:-|–|—)\s*(.*?)(?=</li>|</p>)',
        text,
        re.I | re.S,
    ):
        slug = slug_key(m.group(1))
        rest = strip_markup(m.group(3))
        rest = re.sub(r"\s+-\s+The Original\s*$", "", rest, flags=re.I)
        rest = re.sub(
            r"\s+-\s+(Safe|Euclid|Keter|Thaumiel|Neutralized|Neutralised|Explained|Apollyon|Archon|Pending|Decommissioned)\s*$",
            "",
            rest,
            flags=re.I,
        )
        rest = clean_ws(rest.strip(" -"))
        if slug and rest and rest.lower() not in {"n/a", "[blocked]", "awaiting de-classification [blocked]"}:
            out[slug] = rest
    return out


def proposals_from_html(text: str) -> list[dict]:
    found = []
    for m in re.finditer(
        r'<a href="/([^"]+)">\s*CODE NAME:\s*([^<]+)</a>\s*(?:-|–|—)\s*([^<]+)',
        text,
        re.I,
    ):
        found.append(
            {
                "slug": slug_key(m.group(1)),
                "author": clean_ws(unescape(m.group(2))),
                "title": clean_ws(unescape(m.group(3))),
            }
        )
    return found


def classes_from_tags(tags: list[str]) -> tuple[str, list[str], bool]:
    tagset = {t.lower() for t in tags or []}
    found = []
    for tag, name in CLASS_TAGS:
        if tag in tagset and name not in found:
            found.append(name)
    esoteric = "esoteric-class" in tagset
    if not found and esoteric:
        primary = "Esoteric"
    elif not found:
        primary = "Unclassified"
    elif len(found) == 1:
        primary = found[0]
    else:
        primary = " / ".join(found)
    return primary, found, esoteric


def load_json(path: Path):
    print("load", path.name, flush=True)
    with path.open() as f:
        return json.load(f)


class Graph:
    def __init__(self):
        self.entities: dict[str, dict] = {}
        self.edges: dict[tuple, dict] = {}
        self.slug_to_id: dict[str, str] = {}

    def add_entity(self, ent: dict) -> None:
        self.entities[ent["id"]] = ent

    def alias(self, slug: str, eid: str) -> None:
        if slug:
            self.slug_to_id[slug_key(slug)] = eid

    def edge(self, src: str, dst: str, typ: str, confidence: str, evidence: str) -> None:
        if not src or not dst or src == dst:
            return
        if src not in self.entities or dst not in self.entities:
            return
        key = (src, dst, typ)
        prev = self.edges.get(key)
        if prev and CONF_RANK.get(prev["confidence"], 0) >= CONF_RANK.get(confidence, 0):
            return
        self.edges[key] = {
            "from": src,
            "to": dst,
            "type": typ,
            "confidence": confidence,
            "evidence": evidence,
        }


def field(label: str, value: str, confidence: str) -> dict | None:
    value = clean_ws(value or "")
    if not value:
        return None
    return {"label": label, "value": value, "confidence": confidence}


def main() -> None:
    g = Graph()
    items_raw = load_json(SRC / "items.json")
    items = {}
    for key, it in items_raw.items():
        items[key] = {
            "key": key,
            "link": it.get("link") or "",
            "title": it.get("title") or key,
            "scp": it.get("scp") or key,
            "number": it.get("scp_number"),
            "series": it.get("series") or "",
            "rating": it.get("rating") or 0,
            "creator": it.get("creator") or "",
            "created": it.get("created_at") or "",
            "tags": it.get("tags") or [],
            "url": it.get("url") or (WIKI + (it.get("link") or "")),
            "hubs": it.get("hubs") or [],
            "references": it.get("references") or [],
        }
    del items_raw

    titles: dict[str, str] = {}
    for path in sorted((SRC / "series").glob("*.html")):
        titles.update(titles_from_html(path.read_text(errors="replace")))
    for path in (SRC / "lists").glob("*.html"):
        if path.stat().st_size > 0:
            titles.update(titles_from_html(path.read_text(errors="replace")))
    prop_html = (SRC / "scp-001.html").read_text(errors="replace") if (SRC / "scp-001.html").exists() else ""
    proposals = proposals_from_html(prop_html)

    # --- SCP items ---
    for key, it in items.items():
        slug = slug_key(it["link"]) or key.lower()
        primary, found, esoteric = classes_from_tags(it["tags"])
        title = titles.get(slug) or titles.get(key.lower()) or ""
        if title.lower().startswith("scp-"):
            title = ""
        if not title:
            # tag-derived nickname only when it is clearly a name tag, not a category
            title = it["scp"]
            named = False
        else:
            named = True
        eid = "scp:" + it["scp"]
        # 001 proposals that collided into one index row are handled below; keep the row.
        tags = [t for t in it["tags"] if not t.startswith("_") and t != "scp"]
        fields = []
        for f in (
            field("Object class", primary, "extracted"),
            field("Series", str(it["series"]), "extracted"),
            field("Wiki page creator", it["creator"], "extracted"),
            field("Created", it["created"][:10], "extracted"),
            field("Wiki rating", str(it["rating"]) if it["rating"] else "", "extracted"),
        ):
            if f:
                fields.append(f)
        if esoteric:
            fields.append(
                {
                    "label": "Esoteric class",
                    "value": "This article uses an esoteric or article-specific class. This terminal does not assign that tag a universal definition.",
                    "confidence": "documented",
                }
            )
        if len(found) > 1:
            fields.append(
                {
                    "label": "Class tags",
                    "value": ", ".join(found),
                    "confidence": "extracted",
                }
            )
        ent = {
            "id": eid,
            "type": "scp",
            "designation": it["scp"],
            "title": title if named else it["scp"],
            "untitled": not named,
            "class": primary,
            "summary": "",
            "excerpt": "",
            "author": it["creator"],
            "tags": tags[:24],
            "url": it["url"],
            "source": "SCP Wiki item metadata and page source",
            "confidence": "extracted",
            "canon": "",
            "rating": int(it["rating"] or 0),
            "series": str(it["series"]),
            "fields": fields,
            "stub": False,
        }
        g.add_entity(ent)
        g.alias(slug, eid)
        g.alias(key, eid)
        g.alias(it["scp"], eid)

    # Author entities from page-creator field. Not biographies.
    author_ids = {}
    for ent in list(g.entities.values()):
        if ent["type"] != "scp":
            continue
        name = ent.get("author") or ""
        if not name:
            continue
        aid = "author:" + re.sub(r"[^a-z0-9]+", "-", name.lower()).strip("-")
        author_ids.setdefault(
            aid,
            {
                "id": aid,
                "type": "author",
                "designation": "AUTHOR",
                "title": name,
                "class": "",
                "summary": "Wiki account recorded as the page creator. This is not a byline and not a personnel file.",
                "excerpt": "",
                "author": "",
                "tags": [],
                "url": WIKI + "system:members",
                "source": "SCP Data archive creator field",
                "confidence": "extracted",
                "canon": "",
                "rating": 0,
                "series": "",
                "fields": [field("Record kind", "Wiki page creator", "extracted")],
                "stub": False,
            },
        )
    for ent in author_ids.values():
        ent["fields"] = [f for f in ent["fields"] if f]
        g.add_entity(ent)
    for ent in list(g.entities.values()):
        if ent["type"] != "scp" or not ent.get("author"):
            continue
        aid = "author:" + re.sub(r"[^a-z0-9]+", "-", ent["author"].lower()).strip("-")
        g.edge(ent["id"], aid, "authored-by", "extracted", "Wiki page creator field")

    # --- content pass: excerpts, class line, links, mentions ---
    content_dir = SRC / "content"
    link_re = re.compile(r"\[\[\[([^]|#\]]+)")
    scp_re = re.compile(r"\bSCP-(\d{1,5})(-[A-Za-z0-9]+)?\b", re.I)
    site_re = re.compile(r"\b(?:Site|Area)-\d{1,4}(?:-\d+)?\b", re.I)
    mtf_re = re.compile(r"\bMTF[\s\-]+[A-Za-z]+\s*-\s*\d+\b", re.I)
    pending_slugs: dict[str, list[str]] = defaultdict(list)  # slug -> list of from-ids

    def resolve_scp_token(raw: str) -> str:
        raw = raw.upper().replace(" ", "")
        m = re.fullmatch(r"SCP-(\d+)(-[A-Z0-9]+)?", raw)
        if not m:
            return ""
        num = str(int(m.group(1)))
        suf = (m.group(2) or "").upper()
        candidates = [f"scp-{num}{suf.lower()}", f"scp-{num.zfill(3)}{suf.lower()}"]
        for c in candidates:
            if c in g.slug_to_id:
                return g.slug_to_id[c]
        # direct designation
        des = f"SCP-{num}{suf}"
        eid = "scp:" + des
        if eid in g.entities:
            return eid
        # common index key SCP-173
        return ""

    def ensure_external(slug: str) -> str:
        slug = slug_key(slug)
        if not slug or skip_slug(slug):
            return ""
        if slug in g.slug_to_id:
            return g.slug_to_id[slug]
        # SCP stub
        m = re.fullmatch(r"scp-(\d+)(-[a-z0-9]+)?", slug)
        if m:
            des = f"SCP-{int(m.group(1))}{(m.group(2) or '').upper()}"
            eid = "scp:" + des
            if eid not in g.entities:
                g.add_entity(
                    {
                        "id": eid,
                        "type": "scp",
                        "designation": des,
                        "title": des,
                        "untitled": True,
                        "class": "Unclassified",
                        "summary": "Linked from a local record, but this designation was not in the metadata extract.",
                        "excerpt": "",
                        "author": "",
                        "tags": [],
                        "url": WIKI + slug,
                        "source": "Cross-reference",
                        "confidence": "unknown",
                        "canon": "",
                        "rating": 0,
                        "series": "",
                        "fields": [field("Local record", "Not in the metadata extract", "unknown")],
                        "stub": True,
                    }
                )
                g.entities[eid]["fields"] = [f for f in g.entities[eid]["fields"] if f]
            g.alias(slug, eid)
            g.alias(des, eid)
            return eid
        eid = "doc:" + slug
        if eid not in g.entities:
            pretty = clean_ws(slug.replace("-", " ")).title()
            g.add_entity(
                {
                    "id": eid,
                    "type": "document",
                    "designation": "DOC",
                    "title": pretty,
                    "untitled": False,
                    "class": "",
                    "summary": "A wiki page linked from the local archive. Body text was not extracted.",
                    "excerpt": "",
                    "author": "",
                    "tags": [],
                    "url": WIKI + slug,
                    "source": "Outbound wikilink",
                    "confidence": "extracted",
                    "canon": "",
                    "rating": 0,
                    "series": "",
                    "fields": [field("Slug", slug, "extracted")],
                    "stub": True,
                }
            )
        g.alias(slug, eid)
        return eid

    supplement_slugs = set()

    for path in sorted(content_dir.glob("*.json")):
        print("content", path.name, flush=True)
        data = load_json(path)
        for key, it in data.items():
            src_txt = it.get("raw_source") or ""
            html_txt = it.get("raw_content") or ""
            blob = src_txt if src_txt else html_txt
            scp_des = it.get("scp") or key
            eid = g.slug_to_id.get(slug_key(it.get("link") or "")) or g.slug_to_id.get(key.lower())
            if not eid and scp_des:
                eid = "scp:" + scp_des if ("scp:" + scp_des) in g.entities else ""
            if not eid or eid not in g.entities:
                continue
            ent = g.entities[eid]
            containment = section(src_txt or html_txt, "Special Containment Procedures")
            description = section(src_txt or html_txt, "Description")
            class_line = section(src_txt or html_txt, "Object Class")
            if containment and not ent.get("excerpt"):
                ent["excerpt"] = clip(containment, 320)
                ent["fields"].append(
                    {
                        "label": "Containment excerpt",
                        "value": ent["excerpt"],
                        "confidence": "excerpt",
                    }
                )
            if description:
                ent["fields"].append(
                    {
                        "label": "Description excerpt",
                        "value": clip(description, 320),
                        "confidence": "excerpt",
                    }
                )
                if ent.get("untitled") and description:
                    ent["summary"] = clip(description, 180)
            elif ent.get("excerpt") and not ent.get("summary"):
                ent["summary"] = clip(ent["excerpt"], 180)
            if class_line:
                short = clip(class_line, 80)
                if short and short.lower() != ent.get("class", "").lower():
                    ent["fields"].append(
                        {"label": "Class line", "value": short, "confidence": "extracted"}
                    )

            linked_ids = set()
            for m in link_re.finditer(src_txt):
                slug = slug_key(m.group(1))
                if skip_slug(slug):
                    continue
                if "experiment-log" in slug or slug.startswith("incident"):
                    supplement_slugs.add(slug)
                tid = g.slug_to_id.get(slug) or ""
                if not tid:
                    pending_slugs[slug].append(eid)
                    continue
                linked_ids.add(tid)
                g.edge(eid, tid, "references", "extracted", "Wikilink in page source")

            # HTML hrefs catch links the wikitext regex missed
            for href in re.findall(r'href="(?:https?://scp-wiki\.wikidot\.com)?/([^"#?]+)"', html_txt):
                slug = slug_key(href)
                if skip_slug(slug):
                    continue
                tid = g.slug_to_id.get(slug) or ""
                if tid:
                    linked_ids.add(tid)
                    g.edge(eid, tid, "references", "extracted", "Hyperlink in page HTML")

            plain_ids = set()
            for m in scp_re.finditer(blob):
                token = f"SCP-{int(m.group(1))}{(m.group(2) or '').upper()}"
                tid = resolve_scp_token(token)
                if tid:
                    plain_ids.add(tid)
            for tid in plain_ids - linked_ids:
                g.edge(eid, tid, "mentioned", "inferred", "Designation appears in page text and is not a wikilink")

            for m in site_re.finditer(blob):
                sid = site_id(m.group(0))
                # site entities are added later; queue via pending using a synthetic alias after sites exist
                pending_slugs["@site:" + norm_site_label(m.group(0))].append(eid)

            for m in mtf_re.finditer(blob):
                pending_slugs["@mtf:" + norm_mtf_label(m.group(0))].append(eid)

            low = blob.lower()
            for phrase, code in MTF_ALIASES.items():
                if phrase in low:
                    pending_slugs["@mtfalias:" + code].append(eid)
            for pid, _name, phrases in LITERATURE:
                if any(p in low for p in phrases):
                    pending_slugs["@person:" + pid].append(eid)

            # index references field, in case source was empty
            for ref in it.get("references") or []:
                slug = slug_key(ref)
                if skip_slug(slug):
                    continue
                tid = g.slug_to_id.get(slug)
                if tid:
                    g.edge(eid, tid, "references", "extracted", "Metadata reference list")
                else:
                    pending_slugs[slug].append(eid)
        del data

    # --- tales: title + outbound references, no body ---
    tales = load_json(SRC / "tales.json")
    for key, it in tales.items():
        slug = slug_key(it.get("link") or key)
        eid = "tale:" + slug
        title = unescape(it.get("title") or slug)
        title = re.sub(r"\s+-\s+SCP Foundation\s*$", "", title).strip()
        g.add_entity(
            {
                "id": eid,
                "type": "tale",
                "designation": "TALE",
                "title": title or slug,
                "untitled": False,
                "class": "",
                "summary": "Tale indexed from the SCP Wiki. Body text is not stored.",
                "excerpt": "",
                "author": it.get("creator") or "",
                "tags": [t for t in (it.get("tags") or []) if not str(t).startswith("_")][:16],
                "url": it.get("url") or (WIKI + slug),
                "source": "SCP Data tale index",
                "confidence": "extracted",
                "canon": "Tale. Canon scope depends on the story.",
                "rating": int(it.get("rating") or 0),
                "series": str(it.get("year") or ""),
                "fields": [f for f in [field("Wiki page creator", it.get("creator") or "", "extracted")] if f],
                "stub": False,
            }
        )
        g.alias(slug, eid)
        for ref in it.get("references") or []:
            slug2 = slug_key(ref)
            if skip_slug(slug2):
                continue
            tid = g.slug_to_id.get(slug2)
            if tid:
                g.edge(eid, tid, "references", "extracted", "Tale metadata reference list")
            else:
                pending_slugs[slug2].append(eid)
    del tales

    # --- hubs ---
    hubs = load_json(SRC / "hubs.json")
    for key, it in hubs.items():
        slug = slug_key(it.get("link") or key)
        eid = "hub:" + slug
        title = re.sub(r"\s+-\s+SCP Foundation\s*$", "", unescape(it.get("title") or slug)).strip()
        g.add_entity(
            {
                "id": eid,
                "type": "hub",
                "designation": "HUB",
                "title": title or slug,
                "untitled": False,
                "class": "",
                "summary": "Wiki hub. A thematic or canon grouping, not proof that every linked page shares one continuity.",
                "excerpt": "",
                "author": it.get("creator") or "",
                "tags": [t for t in (it.get("tags") or []) if not str(t).startswith("_")][:12],
                "url": it.get("url") or (WIKI + slug),
                "source": "SCP Data hub index",
                "confidence": "extracted",
                "canon": "Hub membership is editorial, not a single canon.",
                "rating": int(it.get("rating") or 0),
                "series": "",
                "fields": [],
                "stub": False,
            }
        )
        g.alias(slug, eid)
        for ref in it.get("references") or []:
            slug2 = slug_key(str(ref))
            if skip_slug(slug2):
                continue
            tid = g.slug_to_id.get(slug2)
            if tid:
                g.edge(eid, tid, "indexes", "extracted", "Listed on the hub")
            else:
                pending_slugs[slug2].append(eid)
    del hubs

    # --- GOI articles, links only ---
    if (SRC / "goi-content.json").exists():
        goi = load_json(SRC / "goi-content.json")
        for key, it in goi.items():
            slug = slug_key(it.get("link") or key)
            eid = "goi-article:" + slug
            title = re.sub(r"\s+-\s+SCP Foundation\s*$", "", unescape(it.get("title") or slug)).strip()
            tags = [t for t in (it.get("tags") or []) if not str(t).startswith("_")]
            g.add_entity(
                {
                    "id": eid,
                    "type": "goi-article",
                    "designation": "GOI",
                    "title": title or slug,
                    "untitled": False,
                    "class": "",
                    "summary": "Group-of-Interest format article. Body text is not stored. Canon varies by article.",
                    "excerpt": "",
                    "author": it.get("creator") or "",
                    "tags": tags[:16],
                    "url": it.get("url") or (WIKI + slug),
                    "source": "SCP Data GOI archive",
                    "confidence": "extracted",
                    "canon": "Canon-dependent",
                    "rating": int(it.get("rating") or 0),
                    "series": "",
                    "fields": [],
                    "stub": False,
                }
            )
            g.alias(slug, eid)
            src_txt = it.get("raw_source") or ""
            for m in link_re.finditer(src_txt):
                slug2 = slug_key(m.group(1))
                if skip_slug(slug2):
                    continue
                tid = g.slug_to_id.get(slug2)
                if tid:
                    g.edge(eid, tid, "references", "extracted", "Wikilink in GOI article")
                else:
                    pending_slugs[slug2].append(eid)
            for ref in it.get("references") or []:
                slug2 = slug_key(str(ref))
                if skip_slug(slug2):
                    continue
                tid = g.slug_to_id.get(slug2)
                if tid:
                    g.edge(eid, tid, "references", "extracted", "GOI metadata reference list")
        del goi

    # --- 001 proposals as their own records ---
    for prop in proposals:
        slug = prop["slug"]
        eid = g.slug_to_id.get(slug)
        if eid and eid in g.entities and g.entities[eid]["type"] == "scp":
            ent = g.entities[eid]
            ent["title"] = prop["title"]
            ent["untitled"] = False
            ent["fields"].append(
                {
                    "label": "Proposal",
                    "value": f"{prop['author']} — one of several incompatible SCP-001 proposals, not the single official 001.",
                    "confidence": "documented",
                }
            )
            ent["canon"] = "SCP-001 proposal. Proposals contradict each other."
            continue
        eid = "proposal:" + slug
        g.add_entity(
            {
                "id": eid,
                "type": "proposal",
                "designation": "SCP-001",
                "title": prop["title"],
                "untitled": False,
                "class": "",
                "summary": f"SCP-001 proposal attributed on the proposal index to {prop['author']}. Proposals are mutually incompatible. Body text is not stored.",
                "excerpt": "",
                "author": prop["author"],
                "tags": ["001-proposal"],
                "url": WIKI + slug,
                "source": "scp-wiki.wikidot.com/scp-001",
                "confidence": "documented",
                "canon": "One SCP-001 proposal among several. Not a single canonical object.",
                "rating": 0,
                "series": "001",
                "fields": [
                    field("Proposal author", prop["author"], "documented"),
                    field("Designation", "SCP-001", "documented"),
                ],
                "stub": False,
            }
        )
        g.entities[eid]["fields"] = [f for f in g.entities[eid]["fields"] if f]
        g.alias(slug, eid)

    # Mark the blocked series-list placeholder if we still have a bare SCP-001 titled as itself
    if "scp:SCP-001" in g.entities:
        ent = g.entities["scp:SCP-001"]
        ent["canon"] = "SCP-001 is a contested slot with multiple proposals. Do not treat one proposal as the designation."
        if ent.get("untitled") or ent["title"] in {"SCP-001", "Awaiting De-classification [Blocked]"}:
            ent["title"] = "SCP-001 proposals"
            ent["untitled"] = False
            ent["summary"] = "The designation SCP-001 is a list of competing proposals, not one object. Open the proposal records."

    # --- facilities ---
    fac_html = (SRC / "facilities.html").read_text(errors="replace") if (SRC / "facilities.html").exists() else ""
    sections = re.split(r"<h1[^>]*>", fac_html)[1:]
    site_alias = {}
    for sec in sections:
        hm = re.match(r"(.*?)</h1>", sec, re.S)
        if not hm:
            continue
        heading = strip_markup(hm.group(1))
        if not re.search(r"\b(Site|Area)-", heading):
            continue
        label = norm_site_label(heading)
        if not label:
            continue
        eid = site_id(label)
        loc_m = re.search(r"Location:\s*</strong>\s*([^<]+)", sec, re.I)
        if not loc_m:
            loc_m = re.search(r"<strong>\s*Location:\s*</strong>\s*([^<]+)", sec, re.I)
        location = clean_ws(unescape(loc_m.group(1))) if loc_m else ""
        # first paragraph after the location line
        paras = re.findall(r"<p>(.*?)</p>", sec, re.S)
        excerpt = ""
        for p in paras:
            plain = strip_markup(p)
            if plain.lower().startswith("location:"):
                continue
            if len(plain) < 40:
                continue
            excerpt = clip(plain, 420)
            break
        kind = "Area" if label.lower().startswith("area-") else "Site"
        ent = {
            "id": eid,
            "type": "site",
            "designation": label if not label.startswith("Site-1") or label == "Site-19" else heading_designation(heading, label),
            "title": heading,
            "untitled": False,
            "class": kind,
            "summary": excerpt,
            "excerpt": excerpt,
            "author": "",
            "tags": [kind.lower()],
            "url": WIKI + "secure-facilities-locations",
            "source": "scp-wiki.wikidot.com/secure-facilities-locations",
            "confidence": "documented",
            "canon": "Facility dossier. The page itself warns that compartmentalization, redaction, and database error produce inconsistencies.",
            "rating": 0,
            "series": "",
            "fields": [f for f in [
                field("Facility", heading, "documented"),
                field("Location", location or "Not stated on the facility page", "documented" if location else "unknown"),
                field("Kind", kind, "documented"),
                field("Excerpt", excerpt, "excerpt") if excerpt else None,
            ] if f],
            "stub": False,
        }
        # Prefer the heading's own designation spelling when it includes a leading zero (Site-01).
        shown = designation_from_heading(heading) or label
        ent["designation"] = shown
        g.add_entity(ent)
        site_alias[label.lower()] = eid
        site_alias[norm_site_label(shown).lower()] = eid
        g.alias(shown, eid)

        # contained objects tables — only inside the contained-objects region
        region = sec
        low = sec.lower()
        cut = low.find("contained")
        if cut >= 0:
            region = sec[cut:]
            end = region.lower().find("notable incident")
            if end > 0:
                region = region[:end]
        else:
            region = ""
        for row in re.finditer(r"<tr>(.*?)</tr>", region, re.S):
            cells = re.findall(r"<td>(.*?)</td>", row.group(1), re.S)
            if len(cells) < 1:
                continue
            id_html = cells[0]
            sm = re.search(r"SCP-\d+(?:-[A-Za-z0-9]+)?", strip_markup(id_html), re.I)
            if not sm:
                continue
            token = sm.group(0).upper()
            tid = resolve_scp_token(token)
            if not tid:
                continue
            former = "formerly" in strip_markup(id_html).lower()
            listed = strip_markup(cells[1]) if len(cells) > 1 else ""
            typ = "formerly-contained-at" if former else "contained-at"
            g.edge(
                tid,
                eid,
                typ,
                "documented",
                "Listed on Secure Facilities Locations"
                + (f"; class column: {listed}" if listed else ""),
            )

        # notable incidents: links after the phrase
        inc_at = low.find("notable incident")
        if inc_at >= 0:
            inc_html = sec[inc_at : inc_at + 6000]
            for a in re.finditer(r'<a href="/([^"]+)">([^<]+)</a>', inc_html):
                slug = slug_key(a.group(1))
                if skip_slug(slug) or slug.startswith("scp-"):
                    continue
                name = strip_markup(a.group(2))
                if not name or name.lower().startswith("scp-"):
                    continue
                tid = g.slug_to_id.get(slug)
                if not tid:
                    tid = "incident:" + slug
                    if tid not in g.entities:
                        g.add_entity(
                            {
                                "id": tid,
                                "type": "incident",
                                "designation": "INCIDENT",
                                "title": name,
                                "untitled": False,
                                "class": "",
                                "summary": "Title listed under notable incidents on the facility page. The story text is not stored.",
                                "excerpt": "",
                                "author": "",
                                "tags": [],
                                "url": WIKI + slug,
                                "source": "secure-facilities-locations",
                                "confidence": "documented",
                                "canon": "Listed by the facility page. The incident's canonicity is that of its own article.",
                                "rating": 0,
                                "series": "",
                                "fields": [field("Listed at", shown, "documented")],
                                "stub": False,
                            }
                        )
                        g.alias(slug, tid)
                g.edge(tid, eid, "occurred-at", "documented", "Notable incidents list on the facility page")

    # fictional redacted facility — interface only, no invented contents
    if "site:site-redacted" not in g.entities:
        g.add_entity(
            {
                "id": "site:site-redacted",
                "type": "site",
                "designation": "Site-██",
                "title": "Redacted facility",
                "untitled": False,
                "class": "Interface",
                "summary": "Not a documented facility. An interface category for the restricted-terminal theme. No containment assignments are invented for it.",
                "excerpt": "",
                "author": "",
                "tags": ["fictional-interface"],
                "url": "",
                "source": "Foundation Terminal interface",
                "confidence": "fictional-interface",
                "canon": "Not canon.",
                "rating": 0,
                "series": "",
                "fields": [field("Status", "Fictional interface record", "fictional-interface")],
                "stub": False,
            }
        )

    # --- MTF hub + complete list ---
    mtf_pref: dict[str, str] = {}

    def add_mtf(designation: str, codename: str, scope: str, excerpt: str, verified: bool, source: str, url: str) -> str:
        base = norm_mtf_label(designation)
        if not base:
            return ""
        pref = mtf_pref.get(base)
        eid = "mtf:" + base
        if eid in g.entities and pref:
            # second use of the same number
            n = 2
            while f"{eid}#{n}" in g.entities:
                n += 1
            eid = f"{eid}#{n}"
        else:
            mtf_pref[base] = eid
        fields = [f for f in [
            field("Designation", designation, "documented"),
            field("Codename", codename, "documented"),
            field("Operational scope", clip(scope, 400) if scope else "", "documented" if scope else "unknown"),
            field("Verified on the hub list", "Yes" if verified else "Not marked verified", "documented"),
            field("Excerpt", clip(excerpt, 400) if excerpt else "", "excerpt" if excerpt else "unknown"),
        ] if f]
        g.add_entity(
            {
                "id": eid,
                "type": "mtf",
                "designation": designation.replace("MTF-", "MTF "),
                "title": codename or designation,
                "untitled": not bool(codename),
                "class": "Verified" if verified else "Listed",
                "summary": clip(excerpt or scope or "Mobile Task Force listed on the SCP Wiki.", 240),
                "excerpt": clip(excerpt, 400) if excerpt else "",
                "author": "",
                "tags": ["verified"] if verified else ["listed"],
                "url": url,
                "source": source,
                "confidence": "documented",
                "canon": "Task force names are reused. Two rows can share a designation.",
                "rating": 0,
                "series": "",
                "fields": fields,
                "stub": False,
            }
        )
        return eid

    tf_html = (SRC / "task-forces.html").read_text(errors="replace") if (SRC / "task-forces.html").exists() else ""
    for part in re.split(r"<h1[^>]*>", tf_html)[1:]:
        hm = re.match(r"(.*?)</h1>", part, re.S)
        if not hm:
            continue
        heading = strip_markup(hm.group(1))
        mm = re.search(r"(MTF\s+[A-Za-z]+-\d+)\s*[(\[“\"]+(.+?)[)”\"]+", heading)
        if not mm:
            mm = re.search(r"(MTF\s+[A-Za-z]+-\d+)", heading)
            if not mm:
                continue
            designation, codename = mm.group(1), ""
        else:
            designation, codename = mm.group(1), strip_markup(mm.group(2))
        paras = [strip_markup(p) for p in re.findall(r"<p>(.*?)</p>", part, re.S)]
        paras = [p for p in paras if len(p) > 40]
        excerpt = paras[0] if paras else ""
        add_mtf(
            designation,
            codename,
            "",
            excerpt,
            True,
            "scp-wiki.wikidot.com/task-forces",
            WIKI + "task-forces",
        )
        # SCPs named in the hub section
        eid = mtf_pref.get(norm_mtf_label(designation), "")
        if eid:
            for m in scp_re.finditer(part):
                token = f"SCP-{int(m.group(1))}{(m.group(2) or '').upper()}"
                tid = resolve_scp_token(token)
                if tid:
                    g.edge(eid, tid, "mentioned", "extracted", "Designation appears on the MTF hub section")

    mtf_html = (SRC / "mtf-list.html").read_text(errors="replace") if (SRC / "mtf-list.html").exists() else ""
    for table in re.findall(r"<table class=\"wiki-content-table\">(.*?)</table>", mtf_html, re.S):
        if "Codename" not in table and "Operational Scope" not in table:
            continue
        for row in re.findall(r"<tr>(.*?)</tr>", table, re.S):
            cells = re.findall(r"<t[dh]>(.*?)</t[dh]>", row, re.S)
            if len(cells) < 4:
                continue
            des_plain = strip_markup(cells[0])
            if des_plain.lower() in {"task force", "mobile task force"}:
                continue
            if "MTF" not in des_plain.upper() and not re.search(r"[A-Za-z]+-\d+", des_plain):
                continue
            verified = "•" in cells[0] or "•" in des_plain
            designation = des_plain.replace("•", "").strip()
            if not designation.upper().startswith("MTF"):
                designation = "MTF " + designation
            codename = strip_markup(cells[1])
            scope = strip_markup(cells[3])
            if scope.lower() in {"no description given.", "no description given"}:
                scope = ""
            # pages used
            page_slugs = re.findall(r'href="/([^"]+)"', cells[2])
            eid = ""
            base = norm_mtf_label(designation)
            existing = mtf_pref.get(base)
            if existing and g.entities[existing]["title"] and codename and g.entities[existing]["title"].lower() == codename.lower():
                eid = existing
                if scope and not any(f["label"] == "Operational scope" for f in g.entities[eid]["fields"]):
                    g.entities[eid]["fields"].append({"label": "Operational scope", "value": clip(scope, 400), "confidence": "documented"})
            else:
                eid = add_mtf(
                    designation,
                    codename,
                    scope,
                    "",
                    verified,
                    "scp-wiki.wikidot.com/task-forces-complete-list",
                    WIKI + "task-forces-complete-list",
                )
            if not eid:
                continue
            for slug in page_slugs:
                slug = slug_key(slug)
                if skip_slug(slug):
                    continue
                tid = g.slug_to_id.get(slug) or resolve_scp_token(slug.upper()) if slug.startswith("scp-") else ""
                if slug.startswith("scp-"):
                    tid = resolve_scp_token("SCP-" + slug[4:]) or g.slug_to_id.get(slug, "")
                if tid:
                    g.edge(eid, tid, "associated", "documented", "Pages-used column, task-forces-complete-list")

    # --- organisations ---
    orgs = organisations()
    for org in orgs:
        g.add_entity(org)
        g.alias(org["id"].split(":", 1)[1], org["id"])
    # attach GOI articles by tag
    tag_to_org = {}
    for org in orgs:
        for tag in org.get("_tags", []):
            tag_to_org[tag] = org["id"]
    for ent in list(g.entities.values()):
        if ent["type"] not in {"goi-article", "scp", "tale", "hub"}:
            continue
        for tag in ent.get("tags") or []:
            oid = tag_to_org.get(tag)
            if oid:
                g.edge(ent["id"], oid, "affiliated-with", "extracted", f"Wiki tag '{tag}'")

    # --- departments, fictional personnel, literature people ---
    for dept in departments():
        g.add_entity(dept)
    for person in personnel():
        g.add_entity(person)
        if person.get("_dept"):
            g.edge(person["id"], person["_dept"], "member-of", "fictional-interface", "Interface sample, not a wiki record")
        if person.get("_site"):
            sid = site_alias.get(person["_site"].lower()) or site_id(person["_site"])
            if sid in g.entities:
                g.edge(person["id"], sid, "assigned-to", "fictional-interface", "Interface sample, not a wiki record")
    for pid, name, _phrases in LITERATURE:
        if pid in g.entities:
            continue
        g.add_entity(
            {
                "id": pid,
                "type": "person",
                "designation": "LITERATURE",
                "title": name,
                "untitled": False,
                "class": "Literature",
                "summary": "A recurring fictional character in SCP Wiki tales. There is no single canonical personnel file, and this terminal does not invent one.",
                "excerpt": "",
                "author": "",
                "tags": ["literature"],
                "url": WIKI + "guide-hub",
                "source": "SCP Wiki fiction",
                "confidence": "literature",
                "canon": "Fictional character. Portrayal is not consistent across every story.",
                "rating": 0,
                "series": "",
                "fields": [
                    {"label": "Record kind", "value": "Literature — not a personnel file", "confidence": "literature"},
                    {"label": "Name", "value": name, "confidence": "literature"},
                ],
                "stub": False,
            }
        )

    # --- resolve queued mentions now that sites, MTFs, and people exist ---
    for slug, sources_ in pending_slugs.items():
        if slug.startswith("@site:"):
            label = slug.split(":", 1)[1]
            tid = site_alias.get(label.lower()) or site_id(label)
            if tid not in g.entities:
                continue
            for src_id in sources_:
                # don't downgrade a documented containment edge into a mere mention
                if (src_id, tid, "contained-at") in g.edges or (src_id, tid, "formerly-contained-at") in g.edges:
                    continue
                g.edge(src_id, tid, "mentioned", "inferred", "Facility designation appears in page text")
            continue
        if slug.startswith("@mtf:") or slug.startswith("@mtfalias:"):
            code = slug.split(":", 1)[1]
            tid = mtf_pref.get("mtf-" + code) or mtf_pref.get(code)
            if not tid:
                # alias stores epsilon-11; pref key is mtf-epsilon-11
                tid = mtf_pref.get("mtf-" + code) if not code.startswith("mtf-") else mtf_pref.get(code)
            if slug.startswith("@mtfalias:"):
                tid = mtf_pref.get("mtf-" + code, "")
            else:
                tid = mtf_pref.get(code, "")
            if not tid or tid not in g.entities:
                continue
            for src_id in sources_:
                if any((src_id, tid, t) in g.edges for t in ("associated", "mentioned", "references")):
                    continue
                kind = "inferred" if slug.startswith("@mtfalias:") else "inferred"
                evidence = "Codename appears in page text" if slug.startswith("@mtfalias:") else "MTF designation appears in page text"
                g.edge(src_id, tid, "mentioned", kind, evidence)
            continue
        if slug.startswith("@person:"):
            tid = slug.split(":", 1)[1]
            if tid not in g.entities:
                continue
            for src_id in sources_:
                g.edge(src_id, tid, "mentioned", "inferred", "Character name appears in page text")
            continue
        if skip_slug(slug):
            continue
        if "experiment-log" in slug or slug.startswith("incident"):
            supplement_slugs.add(slug)
        tid = g.slug_to_id.get(slug) or ""
        if not tid:
            tid = ensure_external(slug)
        for src_id in sources_:
            if tid:
                g.edge(src_id, tid, "references", "extracted", "Wikilink whose target was resolved after the content pass")

    # --- fetch a bounded set of supplement pages (experiment logs and incident pages) ---
    fetched = 0
    for slug in sorted(supplement_slugs):
        if fetched >= 80:
            break
        if slug in g.slug_to_id and not str(g.slug_to_id[slug]).startswith("doc:"):
            continue
        url = WIKI + slug
        print("fetch", slug, flush=True)
        try:
            req = urllib.request.Request(url, headers={"User-Agent": "FoundationTerminalCatalog/1.0"})
            with urllib.request.urlopen(req, timeout=25) as resp:
                page = resp.read().decode("utf-8", "replace")
        except Exception as exc:
            print("  fail", exc)
            continue
        fetched += 1
        tm = re.search(r"<title>([^<]+)</title>", page, re.I)
        title = strip_markup(tm.group(1)) if tm else slug
        title = re.sub(r"\s+-\s+SCP Foundation\s*$", "", title).strip() or slug
        eid = g.slug_to_id.get(slug) or ("doc:" + slug)
        if eid not in g.entities:
            g.add_entity(
                {
                    "id": eid,
                    "type": "document",
                    "designation": "LOG" if "log" in slug else "DOC",
                    "title": title,
                    "untitled": False,
                    "class": "",
                    "summary": "Supplement page fetched for its cross-references. Body text is not stored.",
                    "excerpt": "",
                    "author": "",
                    "tags": [],
                    "url": url,
                    "source": url,
                    "confidence": "extracted",
                    "canon": "",
                    "rating": 0,
                    "series": "",
                    "fields": [field("Page title", title, "extracted")],
                    "stub": False,
                }
            )
        else:
            g.entities[eid]["title"] = title
            g.entities[eid]["stub"] = False
            g.entities[eid]["summary"] = "Supplement page fetched for its cross-references. Body text is not stored."
        g.alias(slug, eid)
        linked = set()
        for href in re.findall(r'href="(?:https?://scp-wiki\.wikidot\.com)?/([^"#?]+)"', page):
            tid = g.slug_to_id.get(slug_key(href)) or ""
            if tid and tid != eid:
                linked.add(tid)
                g.edge(eid, tid, "references", "extracted", "Hyperlink on the supplement page")
        for m in scp_re.finditer(page):
            token = f"SCP-{int(m.group(1))}{(m.group(2) or '').upper()}"
            tid = resolve_scp_token(token)
            if tid and tid not in linked and tid != eid:
                g.edge(eid, tid, "mentioned", "inferred", "Designation appears on the supplement page")

    # Link every proposal to the SCP-001 slot if both exist
    if "scp:SCP-001" in g.entities:
        for ent in list(g.entities.values()):
            if ent["type"] == "proposal":
                g.edge("scp:SCP-001", ent["id"], "indexes", "documented", "SCP-001 proposal index")

    # drop empty field lists noise and internal keys
    for ent in g.entities.values():
        ent.pop("_tags", None)
        ent.pop("_dept", None)
        ent.pop("_site", None)
        ent["fields"] = [f for f in ent.get("fields", []) if f and f.get("value")]
        # de-dupe fields by label, keep first
        seen = set()
        uniq = []
        for f in ent["fields"]:
            if f["label"] in seen:
                continue
            seen.add(f["label"])
            uniq.append(f)
        ent["fields"] = uniq[:14]

    edges = list(g.edges.values())
    type_counts = defaultdict(int)
    etype_counts = defaultdict(int)
    for e in edges:
        type_counts[e["type"]] += 1
    for ent in g.entities.values():
        etype_counts[ent["type"]] += 1

    catalog = {
        "meta": {
            "name": "Foundation Terminal local archive",
            "retrieved": RETRIEVED,
            "license": LICENSE,
            "attribution": "SCP Wiki contributors, https://scp-wiki.wikidot.com/licensing-guide — text and metadata under CC BY-SA 3.0. Compiled via the SCP Data archive at https://scp-data.tedivm.com/ (https://github.com/scp-data/scp-api). This terminal is not affiliated with the SCP Wiki.",
            "sources": [
                WIKI,
                "https://scp-data.tedivm.com/",
                "https://scp-wiki.wikidot.com/secure-facilities-locations",
                "https://scp-wiki.wikidot.com/task-forces",
                "https://scp-wiki.wikidot.com/task-forces-complete-list",
                "https://scp-wiki.wikidot.com/groups-of-interest",
                "https://scp-wiki.wikidot.com/object-classes",
            ],
            "notes": [
                "Full article text is not stored. Excerpts are short quotations for indexing.",
                "Hyperlinks are confidence=extracted. Plain-text mentions are confidence=inferred.",
                "Facility containment rows and the MTF pages-used column are confidence=documented.",
                "Fictional personnel are confidence=fictional-interface and are not wiki characters.",
                "Relationships that could not be read from a source were not invented.",
            ],
            "entityCount": len(g.entities),
            "edgeCount": len(edges),
            "entityTypes": dict(etype_counts),
            "edgeTypes": dict(type_counts),
        },
        "entities": list(g.entities.values()),
        "edges": edges,
    }
    OUT.parent.mkdir(parents=True, exist_ok=True)
    raw = json.dumps(catalog, ensure_ascii=False, separators=(",", ":")).encode("utf-8")
    with gzip.open(OUT, "wb", compresslevel=6) as f:
        f.write(raw)
    stats = ROOT / "data" / "BUILD.txt"
    lines = [
        f"entities {len(g.entities)}",
        f"edges {len(edges)}",
        f"bytes {len(raw)} gz {OUT.stat().st_size}",
        "entity types: " + ", ".join(f"{k}={v}" for k, v in sorted(etype_counts.items())),
        "edge types: " + ", ".join(f"{k}={v}" for k, v in sorted(type_counts.items())),
    ]
    stats.write_text("\n".join(lines) + "\n")
    print("\n".join(lines))


def designation_from_heading(heading: str) -> str:
    m = re.search(r"\b((?:Site|Area)-[A-Za-z0-9θ\-]+)", heading)
    return m.group(1) if m else ""


def heading_designation(heading: str, fallback: str) -> str:
    return designation_from_heading(heading) or fallback


def organisations() -> list[dict]:
    rows = [
        ("chaos-insurgency", "Chaos Insurgency", ["chaos-insurgency"], "https://scp-wiki.wikidot.com/chaos-insurgency-hub",
         "A hostile splinter of the Foundation in SCP Wiki fiction. Articles disagree on its structure; this record does not pick one canon."),
        ("goc", "Global Occult Coalition", ["global-occult-coalition", "goc"], "https://scp-wiki.wikidot.com/goc-hub-page",
         "A paranormal coalition, often tied to the United Nations in Foundation fiction, which generally prefers destruction of anomalies over containment. Portrayals differ by canon."),
        ("serpents-hand", "Serpent's Hand", ["serpents-hand", "serpent-s-hand"], "https://scp-wiki.wikidot.com/serpent-s-hand-hub",
         "A Group of Interest opposed to the Foundation's secrecy, associated with the Wanderer's Library. Not a single organisation with one roster."),
        ("broken-god", "Church of the Broken God", ["church-of-the-broken-god", "broken-god", "mekhane"], "https://scp-wiki.wikidot.com/church-of-the-broken-god-hub",
         "A religious Group of Interest devoted to a broken mechanical god, Mekhane. Sects and canons differ; no single doctrine is treated as universal here."),
        ("mcd", "Marshall, Carter & Dark", ["marshall-carter-and-dark", "marshall-carter-dark"], "https://scp-wiki.wikidot.com/marshall-carter-and-dark-hub",
         "A commercial Group of Interest dealing in anomalous luxury. Individual stories add clubs, auctions, and clients that are not consistent across every canon."),
        ("awcy", "Are We Cool Yet?", ["are-we-cool-yet"], "https://scp-wiki.wikidot.com/are-we-cool-yet-hub",
         "An anomalous-art movement. Membership is diffuse. This record does not treat every anart article as one organisation's official act."),
        ("anderson", "Anderson Robotics", ["anderson-robotics", "anderson"], "https://scp-wiki.wikidot.com/anderson-robotics-hub",
         "A paratechnology firm in Foundation fiction, associated with androids and with the Portland area in several articles."),
        ("horizon", "Horizon Initiative", ["horizon-initiative"], "https://scp-wiki.wikidot.com/horizon-initiative-hub",
         "A coalition of Abrahamic religious groups in Foundation fiction. Internal factions differ by article."),
        ("uiu", "Unusual Incidents Unit", ["unusual-incidents-unit", "uiu"], "https://scp-wiki.wikidot.com/unusual-incidents-unit-hub",
         "The FBI's anomalous-crime unit as depicted on the SCP Wiki. It is a fictional depiction, not a description of a real FBI unit."),
        ("prometheus", "Prometheus Labs", ["prometheus-labs", "prometheus"], "https://scp-wiki.wikidot.com/prometheus-labs-hub",
         "A defunct paratechnology corporation in Foundation fiction. Later articles treat the company as collapsed; details vary."),
        ("wondertainment", "Doctor Wondertainment", ["dr-wondertainment", "wondertainment", "doctor-wondertainment"], "https://scp-wiki.wikidot.com/wondertainment-hub",
         "A toymaker Group of Interest. The Little Misters and related products are a recurring set, not one continuous canon."),
        ("fifth", "Fifthism / the Fifth Church", ["fifthism", "fifthist", "fifth-church"], "https://scp-wiki.wikidot.com/fifthist-hub",
         "A religious and memetic Group of Interest. Articles treat Fifthism as a system of ideas as much as an organisation."),
        ("sarkic", "Sarkicism", ["sarkic", "sarkicism"], "https://scp-wiki.wikidot.com/sarkicism-hub",
         "A religious and biological tradition in Foundation fiction, including the Nälkä faith and related cults. Sects are not interchangeable."),
        ("daeva", "Daevite Empire", ["daeva", "daevite"], "https://scp-wiki.wikidot.com/daevite-hub",
         "A historical civilisation in Foundation fiction. Sources inside the fiction contradict each other, and the wiki marks much of that material as in-universe scholarship."),
        ("manna", "Manna Charitable Foundation", ["manna-charitable-foundation", "manna"], "https://scp-wiki.wikidot.com/manna-charitable-foundation-hub",
         "An anomalous charity in Foundation fiction. Individual projects are article-specific."),
        ("wws", "Wilson's Wildlife Solutions", ["wilsons-wildlife", "wilson-s-wildlife"], "https://scp-wiki.wikidot.com/wilson-s-wildlife-solutions-hub",
         "A civilian wildlife organisation in Foundation fiction, associated with Boring, Oregon, and with several Safe biological anomalies."),
        ("alexylva", "Alexylva University", ["alexylva", "alexylva-university"], "https://scp-wiki.wikidot.com/alexylva-university-hub",
         "A university reached through anomalous means in Foundation fiction. Connected articles share a tag, not a single syllabus."),
        ("oneiroi", "Oneiroi Collective", ["oneiroi", "oneiroi-collective"], "https://scp-wiki.wikidot.com/oneiroi-collective-hub",
         "A dream-associated collective in Foundation fiction."),
        ("gaw", "Gamers Against Weed", ["gamers-against-weed"], "https://scp-wiki.wikidot.com/gamers-against-weed-hub",
         "An anomalous-prank collective in Foundation fiction. Tone is often comic. That tone is part of the source, not a gloss added here."),
        ("spc", "Shark Punching Center", ["shark-punching-center"], "https://scp-wiki.wikidot.com/shark-punching-center-hub",
         "A Group of Interest whose wiki articles are largely comic. Included because the wiki tags it as an organisation, not because this terminal treats it as solemn canon."),
        ("fuller", "Herman Fuller's Circus of the Disquieting", ["herman-fuller", "fullers-circus"], "https://scp-wiki.wikidot.com/herman-fuller-hub",
         "A circus Group of Interest in Foundation fiction."),
        ("factory", "The Factory", ["the-factory", "factory"], "https://scp-wiki.wikidot.com/the-factory-hub",
         "An anomalous industrial Group of Interest. Origin stories differ by canon."),
        ("three-moons", "Three Moons Initiative", ["three-moons", "three-moons-initiative"], "https://scp-wiki.wikidot.com/three-moons-initiative-hub",
         "An extra-universal orthodox initiative in Foundation fiction, associated with several later series."),
        ("parawatch", "Parawatch", ["parawatch"], "https://scp-wiki.wikidot.com/parawatch-hub",
         "An in-fiction conspiracy forum. Posts are written as forum posts, not as Foundation files."),
    ]
    out = []
    for oid, name, tags, url, summary in rows:
        out.append(
            {
                "id": "org:" + oid,
                "type": "org",
                "designation": "GOI",
                "title": name,
                "untitled": False,
                "class": "Group of Interest",
                "summary": summary,
                "excerpt": "",
                "author": "",
                "tags": tags,
                "_tags": tags,
                "url": url,
                "source": "scp-wiki.wikidot.com/groups-of-interest",
                "confidence": "documented",
                "canon": "Canon-dependent. Do not treat every tagged article as one continuous history.",
                "rating": 0,
                "series": "",
                "fields": [
                    {"label": "Name", "value": name, "confidence": "documented"},
                    {"label": "Orientation", "value": summary, "confidence": "orientation"},
                    {"label": "Wiki tags", "value": ", ".join(tags), "confidence": "extracted"},
                ],
                "stub": False,
            }
        )
    return out


def departments() -> list[dict]:
    rows = [
        ("research", "Scientific Department", "Research", "Documented Foundation department name. Scope varies by canon.", "https://scp-wiki.wikidot.com/secure-facilities-locations"),
        ("containment", "Containment", "Containment", "Interface grouping for containment staffing. Not a claim that one department chart is canonical.", ""),
        ("security", "Security Department", "Security", "Security detachments are documented across facility dossiers. A single global org chart is not.", ""),
        ("medical", "Medical Department", "Medical", "Medical and psychiatric staff are documented especially at humanoid sites such as Site-17.", "https://scp-wiki.wikidot.com/secure-facilities-locations"),
        ("admin", "Administration", "Administration", "Interface grouping for directors and clerks.", ""),
        ("ethics", "Ethics Committee", "Ethics", "The Ethics Committee is a documented Foundation body. Its power, relative to the O5 Council, is canon-dependent.", "https://scp-wiki.wikidot.com/ethics-committee-orientation"),
        ("raisa", "RAISA", "Archives", "Records, Archival, and Information Security Administration. Documented at Protected Site-7.", "https://scp-wiki.wikidot.com/secure-facilities-locations"),
        ("mtf", "Mobile Task Forces", "Task Forces", "Operational arm documented on the Task Forces hub. Individual teams are separate records.", "https://scp-wiki.wikidot.com/task-forces"),
        ("engineering", "Engineering and Technical Services", "Engineering", "Interface name for technical staff. Specific departments (AIAD, horology, and others) have their own records when a dossier names them.", ""),
        ("aiad", "Artificial Intelligence Applications Division", "AIAD", "Documented at Site-15 as an IT and artificial-intelligence division.", "https://scp-wiki.wikidot.com/secure-facilities-locations"),
        ("theology", "Department of Tactical Theology", "Theology", "Documented at Reliquary Area-27.", "https://scp-wiki.wikidot.com/secure-facilities-locations"),
        ("history", "Department of History", "History", "Documented at Site-12.", "https://scp-wiki.wikidot.com/secure-facilities-locations"),
        ("classifications", "Classifications Committee", "Classification", "Documented at Site-81.", "https://scp-wiki.wikidot.com/secure-facilities-locations"),
        ("antimemetics", "Antimemetics Division", "Antimemetics", "Documented at Site-41 in the Antimemetics canon. Marked canon-dependent because other articles do not assume the division exists.", "https://scp-wiki.wikidot.com/secure-facilities-locations"),
    ]
    out = []
    for did, title, short, summary, url in rows:
        conf = "documented" if url else "orientation"
        out.append(
            {
                "id": "dept:" + did,
                "type": "department",
                "designation": short.upper(),
                "title": title,
                "untitled": False,
                "class": "",
                "summary": summary,
                "excerpt": "",
                "author": "",
                "tags": [],
                "url": url,
                "source": url or "Foundation Terminal orientation",
                "confidence": conf,
                "canon": "Canon-dependent" if did == "antimemetics" else "",
                "rating": 0,
                "series": "",
                "fields": [
                    {"label": "Name", "value": title, "confidence": conf},
                    {"label": "Note", "value": summary, "confidence": conf},
                ],
                "stub": False,
            }
        )
    return out


def personnel() -> list[dict]:
    """Fictional interface directory. Not wiki characters and not real people."""
    rows = [
        ("at-19041", "M. Ellison", "Archivist", "dept:raisa", "Site-19", "4", "Active"),
        ("at-19042", "R. Okonkwo", "Containment technician", "dept:containment", "Site-19", "3", "Active"),
        ("at-17018", "S. Vargas", "Physician", "dept:medical", "Site-17", "3", "Active"),
        ("at-17019", "A. Petrova", "Psychiatrist", "dept:medical", "Site-17", "3", "Active"),
        ("at-15007", "J. Hale", "Systems clerk", "dept:aiad", "Site-15", "2", "Active"),
        ("at-12003", "C. Ibarra", "Historian", "dept:history", "Site-12", "3", "Active"),
        ("at-81002", "N. Cho", "Classification clerk", "dept:classifications", "Site-81", "3", "Active"),
        ("at-07011", "L. Moreau", "Records officer", "dept:raisa", "Site-7", "4", "Active"),
        ("at-14004", "P. Nasser", "Security liaison", "dept:security", "Area-14", "3", "Active"),
        ("at-02006", "D. Kwon", "Security officer", "dept:security", "Area-02", "3", "Active"),
        ("at-27002", "H. Berg", "Researcher", "dept:theology", "Area-27", "3", "Active"),
        ("at-41001", "F. Adeyemi", "Researcher", "dept:antimemetics", "Site-41", "4", "Active"),
        ("at-19088", "T. Novak", "Ethics liaison", "dept:ethics", "Site-19", "4", "Active"),
        ("at-64005", "E. Silveira", "Field archivist", "dept:raisa", "Site-64", "2", "Away"),
        ("at-43009", "Y. Abe", "Researcher", "dept:research", "Site-43", "3", "Active"),
        ("at-19002", "K. Dorsey", "Task force clerk", "dept:mtf", "Site-19", "2", "Active"),
        ("at-11014", "B. Larsen", "Administrator", "dept:admin", "Site-11", "3", "Active"),
        ("at-98003", "Q. Rahman", "Engineer", "dept:engineering", "Site-98", "3", "Active"),
    ]
    out = []
    for pid, name, position, dept, site, clearance, status in rows:
        out.append(
            {
                "id": "person:" + pid,
                "type": "person",
                "designation": pid.upper(),
                "title": name,
                "untitled": False,
                "class": "L" + clearance,
                "summary": "FICTIONAL INTERFACE RECORD. Not a wiki character, not a real person, and not evidence of a real organisation.",
                "excerpt": "",
                "author": "",
                "tags": ["fictional-interface"],
                "url": "",
                "source": "Foundation Terminal interface sample",
                "confidence": "fictional-interface",
                "canon": "Not canon.",
                "_dept": dept,
                "_site": site,
                "rating": 0,
                "series": "",
                "fields": [
                    {"label": "Record kind", "value": "Fictional interface sample", "confidence": "fictional-interface"},
                    {"label": "Personnel ID", "value": pid.upper(), "confidence": "fictional-interface"},
                    {"label": "Name", "value": name, "confidence": "fictional-interface"},
                    {"label": "Position", "value": position, "confidence": "fictional-interface"},
                    {"label": "Site", "value": site, "confidence": "fictional-interface"},
                    {"label": "Display clearance", "value": "Level " + clearance, "confidence": "fictional-interface"},
                    {"label": "Status", "value": status, "confidence": "fictional-interface"},
                ],
                "stub": False,
            }
        )
    return out


if __name__ == "__main__":
    main()
