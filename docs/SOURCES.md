# Sources

Retrieved 28 Nov 2026.

The catalog is built by `tools/build_catalog.py`. It reads a local copy of the SCP Data archive (items, tale index, hub index, GOI articles, and per-series page source) and these wiki pages:

- https://scp-wiki.wikidot.com/scp-series and series 2–10, plus the joke and archived lists
- https://scp-wiki.wikidot.com/scp-001 (proposal index)
- https://scp-wiki.wikidot.com/secure-facilities-locations
- https://scp-wiki.wikidot.com/task-forces
- https://scp-wiki.wikidot.com/task-forces-complete-list
- Up to 80 supplement pages that articles actually link, including Experiment Log T-98816-OC108/682

SCP Wiki text is CC BY-SA 3.0. The data dump is published at https://scp-data.tedivm.com/ and https://github.com/scp-data/scp-api. This terminal is not affiliated with the SCP Wiki.

## How a relationship is labeled

- Documented: a row on the facility page (contained / formerly contained) or the task-force “pages used” column, or the proposal index.
- Extracted: a wikilink (`[[[...]]]`) or an HTML hyperlink.
- Inferred: a designation, site, task-force codename, or literature name appears in the text and is not a link.
- Fictional interface: the eighteen personnel cards and Site-██. They are labeled in the record and are not mixed into documented containment.
- Literature: Dr. Gears, Dr. Alto Clef, Dr. Simon Glass, Dr. Sophia Light, Dr. Benjamin Kondraki, Dr. Kain Pathos Crow. The record says there is no single personnel file.

Object-class sentences in the classification screen are a paraphrase of the wiki’s Object Classes guide. Esoteric classes are counted and are not given a definition.

## Full-article EPUB library

The optional offline article library uses the owner's Complete Collection EPUB plus the SCP-001 proposals and Series I–VI volumes published at https://github.com/lselden/scp-to-epub/releases/tag/v15-books, downloaded and ZIP-verified on 7 Dec 2026. These books are read locally and are never modified. No runtime retrieval is used. Article text remains CC BY-SA 3.0; individual author attribution and source links remain in the EPUB chapters.

The validated 14-book library supplies 6,327 unique non-001 SCP designations with nonempty article text. Numeric coverage is complete from SCP-002 through SCP-5999 except SCP-3529 and SCP-4053: their designations and titles occur only in contents-list pages, and neither supplied library contains an article file. SCP-2769 is indexed at its wiki address although its in-universe Item heading is SCP-61231. SCP-4000's redacted 4000-Eshu heading resolves to its Taboo chapter.

## Ebook covers and council dossier

The `ebook-complete`, `ebook-tomes`, `ebook-monthly`, and `ebook-wanderers` plates use SunnyClockwork's original 1400×2240 cover artwork extracted from the official EPUB downloads linked at https://scp-wiki.wikidot.com/ebooks. The complete cover is preserved and fitted to the 1236×1648 panel with black side margins, not upscaled from the website's 200×320 thumbnails. The ebooks and cover artwork are CC BY-SA 3.0; the source page credits SunnyClockwork.

The O5 seat labels and short descriptions are static paraphrases of https://scp-wiki.wikidot.com/o5-command-dossier, retrieved 7 Dec 2026. The interface explicitly warns that its reports are contradictory and canon-dependent. The council artwork is the existing SunnyClockwork plate; O5-7 is intentionally absent from that image.

Group-of-interest orientations are short original sentences. They say when a portrayal is canon-dependent. Article counts come from wiki tags.

## What was not copied

Full articles, full tale bodies, and images from the wiki are not in the catalog. Excerpts are clipped. The owner’s EPUB is never modified.
