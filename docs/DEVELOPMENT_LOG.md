# Development log

28 Nov 2026, Asia/Bangkok evening.

- Read PW5 geometry from FBInk’s device table and from yb-reader’s on-device notes: 1236×1648, MediaTek, armhf userspace, KUAL plus a Winterbreak scriptlet, FBInk waveforms.
- Downloaded SCP item metadata, series title lists, facility dossiers, both task-force lists, GOI articles, and per-series page source. Did not keep the raw article bodies in the repository.
- Built `data/catalog.json.gz`: 27,860 entities, 150,083 edges. Experiment Log T-98816-OC108/682 contributes 322 outbound references, including SCP-173.
- Drew the terminal at native panel size. First pass put stub records at the top of the numeric list and drew the seal as a crossed mark. The list now leads with SCP-001 and skips unresolved stubs. The seal is three filled inward arrows inside a ring.
- Added the KUAL menu, the scriptlet, backup, two-step PIN reset, and the EPUB indexer. The indexer was checked against a synthetic EPUB; the file size was unchanged.
- Did not run the binary on a Paperwhite. That limit is stated in the README and in HARDWARE.md.

7 Dec 2026.

- Added digit keys and exact offline SCP-number navigation while retaining ordinary text search and records absent from the owner's EPUB.
- EPUB index version 2 aggregates nested NCX/EPUB 3 navigation chapters in book order and supplements partial tables of contents from the spine. The real 33 MB Complete Collection produced 4,056 records, including 179 with nested subchapters, in about four seconds on the development Mac.
- Extracted four official 1400×2240 SunnyClockwork ebook covers from the wiki-linked EPUB downloads and aspect-fitted them to the Kindle panel without using website thumbnails.
- Rebuilt the O5 council around the complete uncropped 1024px plate, with twelve pictured member targets plus an explicit O5-7 dossier entry and individual portrait views.
- Added real sysfs/LIPC battery probes, local-time refreshes, bounded-cache and render regression coverage, deterministic review frames, and static ARMv7 builds. All Go tests and `go vet ./...` pass.
- Updated the existing optimized deployment package in place, retaining its FBInk tools, image archives, opening plate, scripts, and configuration. This revision remains to be installed and validated on the PW5.
- After the first device install, delayed automatic EPUB indexing until the unlocked home screen and restricted merges to that view. This keeps index work out of PIN entry and council Back navigation. Lowered the default soft memory target to 144 MB, removed decorative paper processing from keyboard frames, and scale council artwork directly into the reused canvas without temporary portrait panels.
- Added a dedicated SCP # numeric keypad on Home and in the SCP database. ENTER opens 7179 directly, including when that designation is absent from the owner's EPUB and must use its preserved local record. EPUB merges now add book-only ordinary SCP chapters and unhide catalog stubs instead of retaining only proposals and known records. Case files identify EPUB versus local sources and show current/total pages. Real-book validation reads every extracted SCP chapter and verifies every nested log is present in its parent body.

8 Dec 2026.

- Added the 13 local full-article EPUBs from the `scp-to-epub` v15-books release to the existing Complete Collection. Source priority keeps a duplicate's article, title, class, and excerpt together: the Complete Collection wins duplicates such as SCP-173 and SCP-2769, while Series I–VI fill later gaps.
- Advanced the sidecar format to version 4. Canonical designations now retain at least three digits, TOC author/rating metadata is excluded, unrelated quoted Item headings are rejected, SCP-4000's redacted Eshu heading resolves to Taboo, and SCP-2769 remains reachable despite its SCP-61231 in-universe designation. Older sidecars are rebuilt automatically.
- The 14-book integration test read all 6,327 unique non-001 SCP designations and every selected nested chapter. Every numeric SCP from 002 through 5999 resolves to full EPUB text except 3529 and 4053. Raw EPUB inspection confirmed that those two designations occur only in contents lists and have no article file. SCP-7179 remains a labeled local record.
- All Go tests and `go vet ./...` pass. Native-panel review frames cover the numeric keypad, local fallback, database, full articles and page turns, SCP-2769, SCP-4000, SCP-5000, and O5 navigation. The expanded opening-screen run took about 2.5 seconds on the development Mac and measured about 156 MB peak process memory footprint, versus about 151 MB with the Complete Collection alone. The 144 MB setting is a soft Go heap target; Kindle RSS still requires hardware measurement.
- Rebuilt stripped static ARMv7 binaries and synchronized the optimized deployment package without removing its FBInk tools, scripts, configuration, image archives, or artwork. The PW5 was not mounted during this revision, so installation and the final touch/page-turn/council hardware pass remain pending.
