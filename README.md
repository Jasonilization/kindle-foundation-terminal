# Foundation Archival Terminal

<h3 align="center">The SCP Foundation archive on a jailbroken Kindle Paperwhite — full articles, nested logs, O5 council, and no network.</h3>

<p align="center">
  <img src="docs/readme/o5-banner.png" alt="The O5 council: thirteen seated figures in a row, with the eye of O5-2 beside them" width="620">
</p>

<p align="center">
  <a href="https://github.com/Jasonilization/kindle-foundation-terminal/releases/latest"><img src="https://img.shields.io/badge/release-v1.0.0-1a1a1a?style=flat-square" alt="Release v1.0.0"></a>
  <a href="https://github.com/Jasonilization/kindle-foundation-terminal/releases/latest"><img src="https://img.shields.io/badge/kindle-Paperwhite%2011-333333?style=flat-square&logo=amazon&logoColor=white" alt="Kindle Paperwhite 11"></a>
  <img src="https://img.shields.io/badge/Go-1.22-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go 1.22">
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-000000?style=flat-square" alt="MIT"></a>
  <img src="https://img.shields.io/badge/content-CC%20BY--SA%203.0-555555?style=flat-square" alt="SCP Wiki content CC BY-SA 3.0">
  <img src="https://img.shields.io/badge/network-none-34C759?style=flat-square" alt="No network">
</p>

<p align="center"><em>Unzip one file onto your Kindle, open KUAL, tap Launch. That is the whole install.</em></p>

---

A dossier interface for the Kindle, not a skin on the home screen. It draws the Foundation's own record layout at the panel's native 1236×1648 pixels: seal, designation, object-class stamp, procedures and description in two columns, nested addenda in their original order, page totals, references and cited-by. 10,723 SCP records, 6,837 tales, 90 facilities and the links between them are bundled on the device.

Drop SCP EPUBs into `documents/` and case files switch from the bundled snapshot to the book's **complete** chapter — subchapters, logs and supplements included. Books are opened read-only and never modified. Everything runs offline: the catalog, the articles, the artwork and the EPUBs are all local, so an airplane-mode Kindle is the intended target.

## ✦ Features

- **Complete EPUB articles** — the full chapter, its nested addenda and logs, the title and object class from the same book. Never a shortened extract.
- **Numeric lookup** — `7179` → ENTER opens that record. `96` resolves to **SCP-096**, because canonical designations keep their digits.
- **6,327 designations with readable full text** across the Complete Collection, the SCP-001 proposals and all twelve Series I–VI volumes. Every slot from **SCP-002 to SCP-5999** is present except **SCP-3529** and **SCP-4053**, which appear only as contents-list rows in the supplied books — those stay labeled local records, and no article is invented to fill a gap.
- **Special cases recovered** — **SCP-4000** is found as **Taboo** behind its redacted heading, and **SCP-2769** stays findable as 2769 even though its article calls itself SCP-61231.
- **O5 council** — the full uncropped council plate, thirteen picturable seats that open to a dossier, O5-7 explicitly marked absent from the source artwork.
- **Article photographs** — about 1,500 wiki images, decoded at 720px and cached, drawn inside the case file rather than jumping to a gallery.
- **Frontlight rails** — slide along the left and right margins of any case file for intensity and amber warmth. No button, no menu: the dead space beside the text is the control, and it writes straight to powerd so the panel changes under your thumb.
- **Real device status** — the Kindle's own battery capacity and local time, `--%` when no reading is available.
- **Sleep artwork** — the supplied banner, redaction plates, and the official Complete Collection, Foundation Tomes, Monthly Digest and Wanderers' Library covers at full 1400×2240, fitted without cropping.
- **Bounded memory** — a 144 MB soft ceiling, framebuffer reuse, and a 1-thread cap. Indexing new books starts only after the home screen is visible, and merges only at home, never mid-read.

<p align="center">
  <img src="docs/readme/stamp-safe.png" alt="SAFE" width="82">
  <img src="docs/readme/stamp-euclid.png" alt="EUCLID" width="82">
  <img src="docs/readme/stamp-keter.png" alt="KETER" width="82">
  <img src="docs/readme/stamp-thaumiel.png" alt="THAUMIEL" width="82">
  <img src="docs/readme/stamp-apollyon.png" alt="APOLLYON" width="82">
  <img src="docs/readme/stamp-archon.png" alt="ARCHON" width="82">
  <img src="docs/readme/stamp-esoteric.png" alt="ESOTERIC" width="82">
  <img src="docs/readme/stamp-explained.png" alt="EXPLAINED" width="82">
  <img src="docs/readme/stamp-neutralized.png" alt="NEUTRALIZED" width="82">
  <img src="docs/readme/stamp-unclassified.png" alt="UNCLASSIFIED" width="82">
</p>

## 📦 What you need

| | |
| --- | --- |
| **Device** | Kindle Paperwhite 11th generation, 2021 (codename *Malbec*, device id 0x690). Signature, basic, 8/16/32 GB — all the same panel |
| **Panel** | 1236×1648 at 300 ppi. Every pixel is drawn at that size; nothing is scaled or letterboxed |
| **Firmware** | 5.16 through 5.19.x. KUAL fails to open for some people on later 5.19 builds — see the launcher fallback below |
| **Jailbreak** | LanguageBreak or WinterBreak. KUAL (coplate booklet) is the menu |
| **Frontlight** | Intensity always. Amber warmth on the Signature Edition — the rail detects it and stays cold on devices without it |
| **Storage** | About 400 MB free: 88 MB binary, 335 MB optional artwork, plus your EPUBs |
| **Nothing else** | No account, no repo, no network, no cloud. The core runs on a Kindle that has never seen Wi-Fi |

## 🚀 Installation

Three steps. No compilation, no cross-toolchain, no terminal.

**1.** Download the release and unzip it.

**2.** Plug the Kindle in over USB, then drag the two folders from the zip onto the Kindle drive:

```
extensions/foundation_terminal/     ← the binary, FBInk, KUAL menu, state
documents/Foundation Terminal.sh    ← the library launcher, for firmware where KUAL won't open
```

**3.** Eject, then on the Kindle: **KUAL → Foundation Terminal → Foundation Terminal**. First boot asks for a name and a 4-digit access code. That's it.

The release also carries an optional **artwork archive** (`Foundation-Terminal-Artwork.zip`) with the article photographs. Unzip it into `extensions/foundation_terminal/bin/` if you want images in the case files; without it the archive is complete and simply shows no photographs.

Adding books is just a copy: drop any SCP `.epub` into `documents/`, then run **KUAL → Index SCP EPUB**. The terminal indexes every book it finds there (including one nested folder), in the background, without blocking reading.

## ⌨️ Using it

| Doing this | Gets you |
| --- | --- |
| Tap the panel | Advance the boot sequence |
| **SCP #** → number → ENTER | Jump straight to that record |
| `96` | Resolves to SCP-096 — no leading zeros needed |
| Drag the left margin of any case file | Frontlight intensity, 0–24 |
| Drag the right margin | Amber warmth, 0–24 |
| Power button | Sleep and wake; each sleep cycles the artwork |

The database, archives, site directory, personnel, classification, incidents and research views all browse the same graph, and each record prints its outbound and inbound counts with the confidence kind (DOC on a source page, EXT in a link, INF inferred) rather than hiding them behind a tab.

## 🔧 Building it yourself

```sh
git clone https://github.com/Jasonilization/kindle-foundation-terminal.git
cd kindle-foundation-terminal
tools/build.sh          # → kindle/extensions/foundation_terminal/bin, two ARMv7 binaries
tools/package.sh        # → dist/Foundation-Terminal-Kindle-<version>.zip
```

Both binaries are static ARMv7, so they need no KUAL-side toolchain and no runtime on the device:

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7 go build -trimpath -ldflags='-s -w' \
  -o kindle/extensions/foundation_terminal/bin/foundation-terminal ./cmd/terminal
CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7 go build -trimpath -ldflags='-s -w' \
  -o kindle/extensions/foundation_terminal/bin/index-epub ./cmd/index-epub
```

Or run the whole interface on your desktop — it is the same framebuffer, served:

```sh
go run ./cmd/terminal -preview :4179 -demo
```

`go test ./...` covers extraction, source-priority merging, the 14-book integration pass, the rails and the device probes. The 14-book integration test is opt-in and needs the books on disk:

```sh
FOUNDATION_TEST_EPUB=... FOUNDATION_TEST_EPUB_LIBRARY=... go test ./internal/model -run LocalEPUBLibrary -v
```

## 🧱 How it fits together

```
internal/
├── bundle/     the offline archive: catalog, documents, article text, insignia, walls
├── epub/       EPUB 2 NCX + EPUB 3 nav extraction, sidecar index, format 4
├── model/      the graph: records, relations, source-priority merging
├── render/     the panel: themes, fonts, marks, wallpapers, 16-level grayscale
├── device/     FBInk, touch, power keys, battery, frontlight over powerd
└── ui/         the screens, one frame per tap
cmd/terminal    the device process (also serves the preview)
cmd/index-epub  the background indexer KUAL calls
kindle/         the package that lands on the device
tools/          build, package, artwork and README-plate scripts
docs/           design, hardware, sources, recovery, development log
```

Each EPUB gets its own sidecar under `state/epub-index/`, keyed by a content hash, so a changed book is re-indexed and an unchanged one is not. Sidecar format 4 rebuilds older indexes automatically. The largest collection supplies duplicate chapters first; the Series volumes fill gaps without replacing the Complete Collection's text or metadata. Legacy `state/epub-index.json` still reads.

## ✅ What's verified

- **Extraction** — 6,327 unique non-001 designations with readable full text across 14 books, every selected nested chapter checked to be present in its parent body, SCP-173 / 096 / 2769 / 4000 / 5000 read end to end.
- **Device behaviour** — a previous optimized build ran on the owner's Paperwhite. The current revision's new EPUB reader paths, council hit targets, frontlight rails, status probes and waveform timing still need an on-device pass on your unit; the assumptions are documented in [docs/HARDWARE.md](docs/HARDWARE.md), and the first thing to correct there is the touch axis maximum.
- **Memory** — about 156 MB peak on macOS with all 14 books loaded, against a 144 MB soft heap target. Measure it on your own Kindle before trusting it.

## 🤝 Contributing

PRs welcome — open an issue first for anything non-trivial. Run `go test ./...` and `go vet ./...` before submitting. The insignia in `internal/bundle/insignia` are interface readings of the public marks, not official art files; regenerate them with `tools/` rather than committing a redraw.

## 📜 License

[MIT](LICENSE) for the code, free in the plain sense. SCP Wiki text, titles and excerpts are **CC BY-SA 3.0** by SCP Wiki contributors — attribution and per-file provenance are in [docs/SOURCES.md](docs/SOURCES.md). Fonts are SIL OFL: Public Sans, Liberation Serif, Liberation Mono.

## ⚠️ Disclaimer

An independent, clean-room project. Not affiliated with, endorsed by, or connected to the SCP Wiki or its contributors. All article content is the wiki's, under its own license; this is a local reader for it.