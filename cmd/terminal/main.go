package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/png"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"foundation-terminal/internal/bundle"
	"foundation-terminal/internal/device"
	"foundation-terminal/internal/epub"
	"foundation-terminal/internal/memlimit"
	"foundation-terminal/internal/model"
	"foundation-terminal/internal/render"
	"foundation-terminal/internal/state"
	"foundation-terminal/internal/ui"
)

func main() {
	dump := flag.String("dump", "", "write review frames to this directory")
	addr := flag.String("preview", "", "serve the terminal framebuffer, for example :4179")
	onDevice := flag.Bool("device", false, "draw to the Kindle panel and read the touchscreen")
	panel := flag.String("panel", "", "panel to fit the interface to, for example 758x1024")
	stateDir := flag.String("state", "state", "directory for the local session file")
	demo := flag.Bool("demo", false, "start unlocked with the local archivist profile")
	ping := flag.Bool("ping", false, "exit immediately, to test that this binary can be executed")
	plate := flag.String("plate", "", "write the opening plate and exit")
	flag.Parse()

	if *ping {
		fmt.Println("ok")
		return
	}

	// Set the ceiling before anything unpacks a catalog or decodes an EPUB.
	// The Paperwhite has a small amount of RAM and the OOM killer is unforgiving.
	memlimit.Apply()
	// The shell already has the opening plate on the panel. Leave it there
	// while the archive loads. A status line here is what used to sit on
	// screen for the whole load and look like a freeze.
	db, err := model.Load()
	if err != nil {
		if *onDevice {
			device.Notice("ARCHIVE FAILED")
		}
		log.Fatal(err)
	}
	var st *state.State
	if *demo || *dump != "" {
		st = state.Demo()
	} else {
		st = state.Load(*stateDir)
	}
	epubUpdates := make(chan string, 1)
	paths := epub.LocateAll(*stateDir)
	if len(paths) > 0 {
		st.EPUB = paths[0]
		_ = os.WriteFile(filepath.Join(*stateDir, "epub.path"), []byte(paths[0]+"\n"), 0o644)
	}
	var stale []string
	for _, p := range paths {
		idxPath := epub.IndexPath(*stateDir, p)
		legacy := filepath.Join(*stateDir, "epub-index.json")
		if _, err := os.Stat(idxPath); os.IsNotExist(err) {
			if _, legacyErr := os.Stat(legacy); legacyErr == nil {
				idxPath = legacy
			}
		}
		if epub.Stale(p, idxPath) {
			stale = append(stale, p)
			continue
		}
		_, _ = db.ApplyEPUB(idxPath)
	}
	// Previews can index immediately. On the Kindle, runDevice waits until the
	// unlocked home page is visible so the PIN pad never competes with a book.
	if len(stale) > 0 && *dump == "" && *plate == "" && !*onDevice {
		go indexEPUBs(*stateDir, stale, epubUpdates)
	}
	if _, err := os.Stat(filepath.Join(*stateDir, "RESET_CONFIRMED")); err == nil {
		st.ClearAuth()
		st.SetupDone = false
		_ = os.Remove(filepath.Join(*stateDir, "RESET_CONFIRMED"))
		_ = st.Save(*stateDir)
	}
	// The panel decides how every frame is fitted and where a tap lands, so
	// it is read before the first one is drawn. -panel forces a size for a
	// preview or a device the probe read wrong.
	if *panel != "" {
		if p, ok := device.ParseSize(*panel); ok {
			device.SetPanel(p)
		} else {
			log.Printf("panel %q is not WxH, reading the device instead", *panel)
		}
	} else if *onDevice {
		device.Probe()
	}
	if p := device.Active(); !p.Fitted() {
		log.Printf("panel %s: frames are fitted from %dx%d, taps mapped back", p, render.W, render.H)
	}
	app := ui.New(db, st)
	app.Panel = device.Active()
	app.Now = time.Now()
	app.Battery = device.BatteryPercent()
	app.OnDevice = *onDevice
	if *onDevice {
		// Two lipc calls, before the first frame, so the rail shows the real
		// frontlight and a saved level is restored rather than forgotten.
		app.SeedLight()
	}
	if *demo || *dump != "" {
		app.Unlocked = true
		app.View = ui.View{Name: "home"}
	}

	if *plate != "" {
		app.Enter()
		app.Fast = true
		if err := writePNG(*plate, render.Gray16(app.Render())); err != nil {
			log.Fatal(err)
		}
		return
	}
	if *onDevice {
		// The multi-step boot is a full redraw per tap. On the panel that
		// reads as a launch that never arrives. Open the terminal itself.
		app.Enter()
		runDevice(app, *stateDir, epubUpdates, stale)
		return
	}
	if *dump != "" {
		if err := os.MkdirAll(*dump, 0o755); err != nil {
			log.Fatal(err)
		}
		writeFrames(app, *dump)
		return
	}
	if *addr == "" {
		*addr = ":4179"
	}
	if *demo {
		app.View = ui.View{Name: "boot"}
		app.Boot = 0
	}
	mux := http.NewServeMux()
	var appMu sync.Mutex
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(page))
	})
	mux.HandleFunc("/emblem.png", func(w http.ResponseWriter, r *http.Request) {
		b, err := bundle.Insignia.ReadFile("insignia/emblem.png")
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Cache-Control", "public, max-age=86400")
		_, _ = w.Write(b)
	})
	mux.HandleFunc("/frame.png", func(w http.ResponseWriter, r *http.Request) {
		appMu.Lock()
		defer appMu.Unlock()
		applyEPUBUpdates(db, epubUpdates)
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Cache-Control", "no-store")
		_ = png.Encode(w, app.Render())
	})
	mux.HandleFunc("/tap", func(w http.ResponseWriter, r *http.Request) {
		appMu.Lock()
		defer appMu.Unlock()
		var body struct {
			X int `json:"x"`
			Y int `json:"y"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		applyEPUBUpdates(db, epubUpdates)
		app.Now = time.Now()
		app.Tap(body.X, body.Y)
		if !*demo {
			_ = app.State.Save(*stateDir)
		}
		w.Header().Set("Content-Type", "application/json")
		mode := "none"
		if app.Busy {
			mode = "full"
		} else if app.Side {
			mode = "side"
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"wait": mode})
		app.Busy = false
		app.Side = false
	})
	log.Printf("foundation terminal on http://%s", listenHost(*addr))
	log.Fatal(http.ListenAndServe(*addr, mux))
}

func indexEPUBs(stateDir string, paths []string, updates chan<- string) {
	for _, p := range paths {
		idx, err := epub.Build(p)
		if err != nil {
			log.Printf("index %s: %v", p, err)
			continue
		}
		dest := epub.IndexPath(stateDir, p)
		if err := epub.Write(idx, dest); err != nil {
			log.Printf("index %s: %v", p, err)
			continue
		}
		log.Printf("indexed %d entries from %s", len(idx.Entries), p)
		updates <- dest
	}
	close(updates)
}

func applyEPUBUpdates(db *model.Archive, updates <-chan string) {
	for {
		select {
		case path, ok := <-updates:
			if !ok {
				return
			}
			if n, err := db.ApplyEPUB(path); err != nil {
				log.Printf("merge %s: %v", path, err)
			} else if n > 0 {
				ui.InvalidateArticleCache()
			}
		default:
			return
		}
	}
}

// canServiceEPUB keeps expensive index work out of authentication and image-
// heavy views. Sidecars are already durable, so a completed book can wait on
// the channel until the reader returns home instead of merging into a Back tap.
func canServiceEPUB(app *ui.App) bool {
	return app.Unlocked && app.State.SetupDone && app.View.Name == "home"
}

func runDevice(app *ui.App, stateDir string, epubUpdates chan string, pendingEPUBs []string) {
	first := true
	previous := ""
	dirty := true
	indexStarted := false
	for !app.Quit {
		if dirty {
			if canServiceEPUB(app) {
				applyEPUBUpdates(app.DB, epubUpdates)
			}
			app.Now = time.Now()
			app.Battery = device.BatteryPercent()
			// One centered emblem, and only while a case file, a photograph,
			// or the search index is opened from outside a file. A page turn
			// or a link inside the file never uses that plate. If that link
			// still has to be wrapped, the mark is a small one on the left.
			// A key never gets either mark.
			if app.State.Motion != "reduced" {
				if app.Busy {
					device.WaitMark()
				} else if app.SidePlate() {
					device.SideMark()
				}
			}
			app.Busy = false
			app.Side = false
			im := app.Render()
			// Plain gray, not a compressed PNG. Encoding the PNG on this
			// processor is what made each key feel like it never landed.
			path := "/tmp/foundation-terminal-frame.pgm"
			if err := writePGM(path, im); err != nil {
				log.Fatal(err)
			}
			if err := device.Present(path, app.FullRefresh(first, previous)); err != nil {
				log.Printf("present: %v", err)
				device.Notice("SCREEN", "NOT UPDATED")
			}
			previous = app.View.Name + "\n" + app.View.Arg + "\n" + strconv.Itoa(app.View.Tab)
			first = false
			dirty = false
			// Paint home once before the indexer takes any CPU. From here on,
			// completed sidecars are merged only when the reader is back home.
			if !indexStarted && canServiceEPUB(app) {
				indexStarted = true
				if len(pendingEPUBs) > 0 {
					go indexEPUBs(stateDir, pendingEPUBs, epubUpdates)
				}
			}
		}
		in, err := device.ReadInput(render.W, render.H)
		if err != nil {
			log.Printf("touch: %v", err)
			device.Notice("TOUCH", "UNAVAILABLE")
			time.Sleep(4 * time.Second)
			dirty = true
			continue
		}
		if in.Key {
			dirty = app.HardwareKey(in.Code, in.Value)
		} else {
			dirty = app.Tap(in.X, in.Y)
		}
		if dirty {
			_ = app.State.Save(stateDir)
		}
	}
}

func writePGM(path string, src *image.RGBA) error {
	b := src.Bounds()
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	// A row-at-a-time unbuffered write makes over sixteen hundred syscalls on
	// the Kindle. Batch them without retaining another panel-sized buffer.
	w := bufio.NewWriterSize(f, 64*1024)
	if _, err := fmt.Fprintf(w, "P5\n%d %d\n255\n", b.Dx(), b.Dy()); err != nil {
		return err
	}
	row := make([]byte, b.Dx())
	for y := 0; y < b.Dy(); y++ {
		off := (y - b.Min.Y) * src.Stride
		for x := 0; x < b.Dx(); x++ {
			i := off + x*4
			y8 := (19595*uint32(src.Pix[i]) + 38470*uint32(src.Pix[i+1]) + 7471*uint32(src.Pix[i+2]) + 1<<15) >> 16
			row[x] = uint8((y8 / 17) * 17)
		}
		if _, err := w.Write(row); err != nil {
			return err
		}
	}
	return w.Flush()
}

func writePNG(path string, im image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	return enc.Encode(f, im)
}

func listenHost(addr string) string {
	if addr == "" {
		return "127.0.0.1:4179"
	}
	if addr[0] == ':' {
		return "127.0.0.1" + addr
	}
	return addr
}

func writeFrames(app *ui.App, dir string) {
	shots := []struct {
		name string
		set  func()
	}{
		{"00-boot", func() { app.View = ui.View{Name: "boot"}; app.Boot = 0 }},
		{"01-boot-mid", func() { app.View = ui.View{Name: "boot"}; app.Boot = 2 }},
		{"02-boot-granted", func() { app.View = ui.View{Name: "boot"}; app.Boot = 4 }},
		{"02c-sleep", func() { app.View = ui.View{Name: "boot", Extra: "exit"} }},
		{"03-auth", func() {
			app.View = ui.View{Name: "auth"}
			app.State.SetPIN("0000", "RECOVERY")
			app.Unlocked = false
			app.Pin = ""
		}},
		{"04-home", func() {
			app.State = state.Demo()
			app.Unlocked = true
			app.View = ui.View{Name: "home"}
			app.Keys = false
		}},
		{"04a-scp-lookup", func() { app.View = ui.View{Name: "scp-lookup", Query: "7179"} }},
		{"04b-scp-7179", func() { app.View = ui.View{Name: "entity", Arg: "scp:SCP-7179"} }},
		{"05-database", func() { app.View = ui.View{Name: "browse", Kind: "scp"} }},
		{"06-database-keter", func() { app.View = ui.View{Name: "browse", Kind: "scp", Filter: "Keter"} }},
		{"07-scp-173", func() { app.View = ui.View{Name: "entity", Arg: "scp:SCP-173"} }},
		{"07b-scp-096", func() { app.View = ui.View{Name: "entity", Arg: "scp:SCP-096"} }},
		{"07b2-scp-096-p2", func() { app.View = ui.View{Name: "entity", Arg: "scp:SCP-096", Page: 1} }},
		{"07b3-scp-2769", func() { app.View = ui.View{Name: "entity", Arg: "scp:SCP-2769"} }},
		{"07b4-scp-4000", func() { app.View = ui.View{Name: "entity", Arg: "scp:SCP-4000"} }},
		{"07b5-scp-5000", func() { app.View = ui.View{Name: "entity", Arg: "scp:SCP-5000"} }},
		{"07c-scp-076", func() { app.View = ui.View{Name: "entity", Arg: "scp:SCP-076"} }},
		{"07d-scp-049", func() { app.Shown = nil; app.View = ui.View{Name: "entity", Arg: "scp:SCP-049"} }},
		{"07e-scp-049-shown", func() {
			app.Shown = map[string]bool{"scp:SCP-049": true}
			app.View = ui.View{Name: "entity", Arg: "scp:SCP-049"}
		}},
		{"08-scp-173-refs", func() { app.View = ui.View{Name: "entity", Arg: "scp:SCP-173", Tab: 1} }},
		{"09-scp-173-cited", func() { app.View = ui.View{Name: "entity", Arg: "scp:SCP-173", Tab: 2} }},
		{"10-scp-173-graph", func() { app.View = ui.View{Name: "entity", Arg: "scp:SCP-173", Tab: 3} }},
		{"11a-scp-682-file", func() { app.View = ui.View{Name: "entity", Arg: "scp:SCP-682"} }},
		{"11-scp-682", func() { app.View = ui.View{Name: "entity", Arg: "scp:SCP-682", Tab: 1} }},
		{"12-log-682", func() { app.View = ui.View{Name: "entity", Arg: "doc:experiment-log-t-98816-oc108-682", Tab: 1} }},
		{"13-site-19", func() { app.View = ui.View{Name: "entity", Arg: "site:site-19", Tab: 2} }},
		{"14-mtf", func() { app.View = ui.View{Name: "entity", Arg: "mtf:mtf-epsilon-11"} }},
		{"15-goc", func() { app.View = ui.View{Name: "entity", Arg: "org:goc", Tab: 1} }},
		{"16-sites", func() { app.View = ui.View{Name: "browse", Kind: "site"} }},
		{"17-mtfs", func() { app.View = ui.View{Name: "browse", Kind: "mtf"} }},
		{"18-personnel", func() { app.View = ui.View{Name: "browse", Kind: "person"} }},
		{"19-search", func() {
			app.View = ui.View{Name: "search", Query: "nine tailed fox"}
			app.Query = "nine tailed fox"
			app.Keys = false
		}},
		{"19b-search-numeric", func() {
			app.View = ui.View{Name: "search", Query: "7179"}
			app.Query = "7179"
			app.Keys = true
		}},
		{"20-search-site", func() { app.View = ui.View{Name: "search", Query: "site 19"}; app.Query = "site 19"; app.Keys = false }},
		{"21-classes", func() { app.View = ui.View{Name: "classes"} }},
		{"22-notices", func() { app.View = ui.View{Name: "notices"} }},
		{"23-settings", func() { app.View = ui.View{Name: "settings"} }},
		{"24-themes", func() { app.View = ui.View{Name: "themes"} }},
		{"25-archives", func() { app.View = ui.View{Name: "archives"} }},
		{"26-research", func() { app.View = ui.View{Name: "research"} }},
		{"27-archival-home", func() { app.State.Theme = "archival"; app.View = ui.View{Name: "home"} }},
		{"28-emergency-home", func() { app.State.Theme = "emergency"; app.View = ui.View{Name: "home"} }},
		{"29-o5-home", func() { app.State.Theme = "o5"; app.State.O5 = true; app.View = ui.View{Name: "home"} }},
		{"29b-o5-brief", func() { app.State.O5 = true; app.View = ui.View{Name: "council"} }},
		{"29c-o5-member", func() { app.State.O5 = true; app.View = ui.View{Name: "council-member", Arg: "1"} }},
		{"29d-fields", func() { app.State.O5 = false; app.State.Theme = "terminal"; app.View = ui.View{Name: "fields"} }},
		{"30-medical-entity", func() {
			app.State.Theme = "medical"
			app.State.O5 = false
			app.View = ui.View{Name: "entity", Arg: "scp:SCP-049"}
		}},
		{"31-restricted-site", func() {
			app.State.Theme = "restricted"
			app.View = ui.View{Name: "entity", Arg: "site:site-redacted"}
		}},
		{"32-scp-2521", func() { app.State.Theme = "terminal"; app.View = ui.View{Name: "entity", Arg: "scp:SCP-2521"} }},
		{"33-walls", func() { app.View = ui.View{Name: "walls"} }},
		{"34-wall-seal", func() { app.View = ui.View{Name: "wall", Arg: "seal"} }},
		{"35-wall-redact", func() { app.View = ui.View{Name: "wall", Arg: "redact"} }},
		{"36-wall-redact-b", func() { app.View = ui.View{Name: "wall", Arg: "redact-b"} }},
		{"37-wall-redact-c", func() { app.View = ui.View{Name: "wall", Arg: "redact-c"} }},
		{"37d-wall-ebook-complete", func() { app.View = ui.View{Name: "wall", Arg: "ebook-complete"} }},
		{"37e-wall-ebook-tomes", func() { app.View = ui.View{Name: "wall", Arg: "ebook-tomes"} }},
		{"37f-wall-ebook-monthly", func() { app.View = ui.View{Name: "wall", Arg: "ebook-monthly"} }},
		{"37g-wall-ebook-wanderers", func() { app.View = ui.View{Name: "wall", Arg: "ebook-wanderers"} }},
		{"38-photo", func() { app.View = ui.View{Name: "photo", Page: 0} }},
		{"38b-photo-sheet", func() { app.View = ui.View{Name: "photo", Tab: 1, Page: 0} }},
		{"38c-photo-mid", func() { app.View = ui.View{Name: "photo", Page: 40} }},
	}
	for _, s := range shots {
		s.set()
		app.Now = time.Date(2026, 11, 28, 20, 40, 0, 0, time.Local)
		im := app.Render()
		f, err := os.Create(filepath.Join(dir, s.name+".png"))
		if err != nil {
			log.Fatal(err)
		}
		if err := png.Encode(f, im); err != nil {
			log.Fatal(err)
		}
		_ = f.Close()
		if s.name == "04-home" {
			g, _ := os.Create(filepath.Join(dir, "04-home-eink.png"))
			_ = png.Encode(g, render.Gray16(im))
			_ = g.Close()
		}
		fmt.Println(s.name)
	}
}

const page = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Foundation Archival Terminal</title>
<style>
  html, body { margin: 0; height: 100%; background: #f3f1ec; color: #111; }
  body { display: flex; align-items: center; justify-content: center; }
  #stage { position: relative; height: 100vh; line-height: 0; }
  img.page { height: 100vh; width: auto; max-width: 100vw; display: block; cursor: pointer; background: #f3f1ec; }
  #mark {
    position: absolute;
    left: 50%;
    top: 50%;
    width: 28%;
    height: auto;
    transform: translate(-50%, -50%);
    display: none;
    pointer-events: none;
  }
  #side {
    position: absolute;
    left: 13%;
    top: 46%;
    width: 9%;
    height: auto;
    display: none;
    pointer-events: none;
  }
  #mark.on, #side.on { display: block; }
</style>
</head>
<body>
<div id="stage">
<img id="p" class="page" alt="Foundation Archival Terminal, Paperwhite frame">
<img id="mark" src="/emblem.png" alt="">
<img id="side" src="/emblem.png" alt="">
</div>
<script>
const img = document.getElementById("p");
const mark = document.getElementById("mark");
const side = document.getElementById("side");
let painting = false;
function clearMarks() {
  mark.classList.remove("on");
  side.classList.remove("on");
}
function arm(mode) {
  clearMarks();
  if (mode === "full") mark.classList.add("on");
  else if (mode === "side") side.classList.add("on");
}
function showFrame() {
  return new Promise((resolve) => {
    const next = new Image();
    next.onload = () => { img.src = next.src; clearMarks(); resolve(); };
    next.onerror = () => { clearMarks(); resolve(); };
    next.src = "/frame.png?t=" + Date.now();
  });
}
img.addEventListener("click", (e) => {
  if (painting) return;
  const r = img.getBoundingClientRect();
  if (r.width < 1 || r.height < 1) return;
  painting = true;
  const x = Math.round((e.clientX - r.left) / r.width * 1236);
  const y = Math.round((e.clientY - r.top) / r.height * 1648);
  fetch("/tap", {method: "POST", headers: {"Content-Type": "application/json"}, body: JSON.stringify({x, y})})
    .then((res) => res.json())
    .then((body) => {
      arm(body && body.wait);
      return showFrame();
    })
    .finally(() => { painting = false; clearMarks(); });
});
showFrame();
</script>
</body>
</html>`
