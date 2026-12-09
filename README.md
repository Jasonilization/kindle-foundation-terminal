# SCP Archive

<h3 align="center">
  <img src="docs/readme/logo.png" alt="The SCP Foundation mark" width="34" valign="middle">
  an interface for all your scp reading needs on kindle
</h3>

<p align="center">
  <a href="https://github.com/Jasonilization/kindle-scp-archive/releases/latest"><img src="https://img.shields.io/badge/release-v1.2.0-1a1a1a?style=flat-square" alt="Release v1.2.0"></a>
  <a href="#-what-you-need"><img src="https://img.shields.io/badge/kindle-any%20touch%20Kindle-333333?style=flat-square&logo=amazon&logoColor=white" alt="Any jailbroken Kindle with a touchscreen"></a>
  <img src="https://img.shields.io/badge/Go-1.22-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go 1.22">
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-000000?style=flat-square" alt="MIT"></a>
  <img src="https://img.shields.io/badge/content-CC%20BY--SA%203.0-555555?style=flat-square" alt="SCP Wiki content CC BY-SA 3.0">
  <img src="https://img.shields.io/badge/network-none-34C759?style=flat-square" alt="No network">
</p>

<p align="center"><em>Unzip one file onto your Kindle, open KUAL, tap Launch. That is the whole install.</em></p>

<p align="center">
  <img src="docs/readme/o5-banner.png" alt="The O5 council plate: thirteen seated figures in a row, with the eye of O5-2 beside them" width="100%">
</p>

---

A dossier interface for the Kindle, not a skin on the home screen. It draws the Foundation's own record layout — seal, designation, object class, containment procedures and description in two columns, nested addenda in their original order, page totals, references and cited-by — as one frame per tap, the way an e-ink panel wants to be driven.

Drop SCP EPUBs into `documents/` and case files switch from the bundled snapshot to the book's **complete** chapter: subchapters, logs and supplements included, opened read-only and never modified. Everything is local — the catalog, the articles, the artwork and the EPUBs — so an airplane-mode Kindle is the target, not a fallback.

The interface is drawn once, at the Paperwhite 11's 1236×1648, and fitted to whatever panel the device reports. A Paperwhite 12 or a Scribe gets the same frame resampled to its own pixels, with taps mapped back the other way, so the layout does not care which Kindle it landed on.

## What it does

- **Full EPUB articles** — the complete chapter, its nested addenda and logs, the title and object class from the same book. Never a shortened extract.
- **Numeric lookup** — `7179` → ENTER opens that record; `96` resolves to SCP-096, because canonical designations keep their digits.
- **Offline** — no account, no network, no cloud. The catalog, the article text and the images are all on the device.
- **O5 council** — the complete uncropped council plate, thirteen picturable seats that open to a dossier.
- **Cross-references** — outbound and inbound counts with the confidence kind (DOC on a source page, EXT in a link, INF inferred) on every record.
- **Article photographs** — drawn inside the case file rather than jumping to a gallery, cached at 720px.
- **Frontlight sliders** — the left and right margins of a case file are two sliders, intensity and amber warmth, in powerd's own steps. No button, no menu.
- **Real device status** — the Kindle's own battery capacity and local clock.
- **Any touch Kindle** — 600×800 through 1860×2480, fitted from the panel the device reports.
- **Bounded memory** — a 144 MB soft ceiling, framebuffer reuse, and indexing that never interrupts a read.

<p align="center"><img src="docs/readme/class-safe.png" alt="SAFE" width="52"></p>

## Screenshots

Every plate is one of the interface's own frames, dumped from its framebuffer and written black and white — the panel has no colour either.

<p align="center">
  <img src="docs/readme/shots/home.png" alt="The home screen: record, relation and clearance counts, the eight applications, and open references" width="560">
</p>

<p align="center">
  <img src="docs/readme/shots/case.png" alt="SCP-173 as a case file: designation, object class, containment procedures and description in two columns, with the frontlight and warmth sliders in the margins" width="560">
</p>

<p align="center"><img src="docs/readme/class-euclid.png" alt="EUCLID" width="52"></p>

<p align="center">
  <img src="docs/readme/shots/council.png" alt="The O5 council screen: the full plate, thirteen seats, and the seat index beneath it" width="560">
</p>

<p align="center">
  <img src="docs/readme/shots/classes.png" alt="The classification view: every object class with its real definition" width="560">
</p>

<p align="center"><img src="docs/readme/class-keter.png" alt="KETER" width="52"></p>

<p align="center">
  <img src="docs/readme/shots/database.png" alt="The SCP database: object-class tabs, a numeric-order list, and per-record outbound and inbound counts" width="560">
</p>

<p align="center">
  <img src="docs/readme/shots/lookup.png" alt="Direct designation: SCP-7179 typed on the numeric keypad, one ENTER away from the article" width="560">
</p>

<p align="center"><img src="docs/readme/class-thaumiel.png" alt="THAUMIEL" width="52"></p>

<p align="center">
  <img src="docs/readme/shots/photo.png" alt="An article photograph drawn inside the case file rather than jumping to a gallery" width="560">
</p>

## 📦 What you need

| | |
| --- | --- |
| **Device** | Any jailbroken Kindle with a touchscreen: Touch, Paperwhite 2–12, Voyage, Oasis 1–3, Kindle 8–11, Colorsoft, Scribe. The Paperwhite 11 is the design unit |
| **Panel** | Drawn at 1236×1648 and fitted to the device's own panel, which is read from sysfs or the framebuffer driver at start-up |
| **Jailbreak** | LanguageBreak, WinterBreak, or the equivalent for your model. KUAL (coplate booklet) is the menu |
| **Firmware** | Whatever your model's jailbreak supports. Where KUAL will not open, the bundled scriptlet in `documents/` is the launcher |
| **Frontlight** | Intensity always. Amber warmth on warmth models — the rail detects it and stays cold on devices without it |
| **Storage** | About 400 MB free: 88 MB core, 335 MB optional artwork, plus your EPUBs |
| **Nothing else** | No account, no repo, no network, no cloud. The core runs on a Kindle that has never seen Wi-Fi |

<p align="center"><img src="docs/readme/class-apollyon.png" alt="APOLLYON" width="52"></p>

## 🚀 Installation

Three steps. No compilation, no cross-toolchain, no terminal.

**1.** Download the release and unzip it.

**2.** Plug the Kindle in over USB, then drag the two folders from the zip onto the Kindle drive:

```
extensions/scp_archive/     ← the binary, FBInk, KUAL menu, state
documents/SCP Archive.sh    ← the library launcher, for firmware where KUAL won't open
```

**3.** Eject, then on the Kindle: **KUAL → SCP Archive → SCP Archive**. First boot asks for a name and a 4-digit access code. That's it.

The release also carries an optional **artwork archive** (`SCP-Archive-Artwork.zip`) with the article photographs. Unzip it into `extensions/scp_archive/bin/` if you want images in the case files; without it the archive is complete and simply shows no photographs.

Adding books is a copy: drop any SCP `.epub` into `documents/`, then run **KUAL → Index SCP EPUB**. The terminal indexes every book it finds there (including one nested folder) in the background, without blocking reading.

<p align="center"><img src="docs/readme/class-esoteric.png" alt="ESOTERIC" width="52"></p>

## ⌨️ Using it

| Doing this | Gets you |
| --- | --- |
| Tap the panel | Advance the boot sequence |
| **SCP #** → number → ENTER | Jump straight to that record |
| `96` | Resolves to SCP-096 — no leading zeros needed |
| Tap the left margin of any case file | Frontlight intensity, one step of 0–24 |
| Tap the right margin | Amber warmth, one step of 0–24 |
| Power button | Sleep and wake; each sleep cycles the artwork |

The database, archives, site directory, personnel, classification, incidents and research views all browse the same graph. A panel the probe reads wrong can be forced: `SCP_ARCHIVE_PANEL=758x1024` in the launch script fits that panel instead.

<p align="center"><img src="docs/readme/class-archon.png" alt="ARCHON" width="52"></p>

## 🔧 Building it yourself

```sh
git clone https://github.com/Jasonilization/kindle-scp-archive.git
cd kindle-scp-archive
tools/build.sh          # → kindle/extensions/scp_archive/bin, two ARMv7 binaries
tools/package.sh        # → dist/SCP-Archive-Kindle-<version>.zip
```

Both binaries are static ARMv7, so they need no KUAL-side toolchain and no runtime on the device:

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7 go build -trimpath -ldflags='-s -w' \
  -o kindle/extensions/scp_archive/bin/scp-archive ./cmd/terminal
CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7 go build -trimpath -ldflags='-s -w' \
  -o kindle/extensions/scp_archive/bin/index-epub ./cmd/index-epub
```

Or run the whole interface on your desktop — it is the same framebuffer, served:

```sh
go run ./cmd/terminal -preview :4179 -demo
```

<p align="center"><img src="docs/readme/class-uncontained.png" alt="UNCONTAINED" width="52"></p>

`go test ./...` covers extraction, source-priority merging, the 14-book integration pass, the rails, the touch mapping and the panel fit. The 14-book integration test is opt-in and needs the books on disk:

```sh
SCP_ARCHIVE_TEST_EPUB=... SCP_ARCHIVE_TEST_EPUB_LIBRARY=... go test ./internal/model -run LocalEPUBLibrary -v
```

<p align="center"><img src="docs/readme/class-neutralized.png" alt="NEUTRALIZED" width="52"></p>

## 🧱 How it fits together

```
internal/
├── bundle/     the offline archive: catalog, documents, article text, insignia, walls
├── epub/       EPUB 2 NCX + EPUB 3 nav extraction, sidecar index, format 4
├── model/      the graph: records, relations, source-priority merging
├── render/     the panel: themes, fonts, marks, wallpapers, 16-level grayscale
├── device/     FBInk, panel probe and fit, touch, power keys, battery, frontlight
└── ui/         the screens, one frame per tap
cmd/terminal    the device process (also serves the preview)
cmd/index-epub  the background indexer KUAL calls
kindle/         the package that lands on the device
tools/          build, package, artwork and README-art scripts
docs/           design, hardware, sources, recovery, development log
```

Each EPUB gets its own sidecar under `state/epub-index/`, keyed by a content hash, so a changed book is re-indexed and an unchanged one is not. Sidecar format 4 rebuilds older indexes automatically. The largest collection supplies duplicate chapters first; the Series volumes fill gaps without replacing the Complete Collection's text or metadata. Legacy `state/epub-index.json` still reads.

<p align="center"><img src="docs/readme/class-decommissioned.png" alt="DECOMMISSIONED" width="52"></p>

## ✅ What's verified

- **Extraction** — 6,327 unique non-001 designations with readable full text across 14 books, every selected nested chapter checked to be present in its parent body, SCP-173 / 096 / 2769 / 4000 / 5000 read end to end.
- **Device behaviour** — a previous optimized build ran on the owner's Paperwhite 11. This revision's new EPUB reader paths, council hit targets, frontlight rails, status probes and waveform timing still need an on-device pass on that unit; the assumptions are documented in [docs/HARDWARE.md](docs/HARDWARE.md), and the first thing to correct there is the touch axis maximum.
- **Panel fit** — the probe, the resample and the touch mapping are unit-tested end to end against three panel sizes, but only on a desktop. Other Kindles are fitted by that code path, not yet run on their own hardware.

<p align="center"><img src="docs/readme/class-pending.png" alt="PENDING" width="52"></p>

## 🤝 Contributing

PRs welcome — open an issue first for anything non-trivial. Run `go test ./...` and `go vet ./...` before submitting. The insignia in `internal/bundle/insignia` are interface readings of the public marks, not official art files; regenerate them with `tools/` rather than committing a redraw.

## 📜 License

[MIT](LICENSE) for the code, free in the plain sense. SCP Wiki text, titles and excerpts are **CC BY-SA 3.0** by SCP Wiki contributors — attribution and per-file provenance are in [docs/SOURCES.md](docs/SOURCES.md). Fonts are SIL OFL: Public Sans, Liberation Serif, Liberation Mono.

<p align="center"><img src="docs/readme/class-explained.png" alt="EXPLAINED" width="52"></p>

## ⚠️ Disclaimer

An independent, clean-room project. Not affiliated with, endorsed by, or connected to the SCP Wiki or its contributors. All article content is the wiki's, under its own license; this is a local reader for it.