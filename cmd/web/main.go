//go:build js

// web is Ragnarok of Building in the browser: the same Gio window as the
// desktop program, compiled to WebAssembly and served as a static site
// (index.html, wasm_exec.js, app.wasm, catalog.gob.gz; see `make web`).
//
// Differences from the desktop: the game data is the catalog served next
// to the page (no client import), the window state and saved builds live
// in this browser's localStorage, files are opened with the browser's
// picker and saved as downloads.
package main

import (
	"fmt"
	"log/slog"
	"os"
	"regexp"
	"runtime/debug"
	"strings"
	"sync"
	"syscall/js"
	"time"

	"gioui.org/app"
	"gioui.org/io/key"
	"gioui.org/op"
	"gioui.org/unit"

	"ragnarok-of-building/internal/gamedata"
	"ragnarok-of-building/internal/icons"
	"ragnarok-of-building/internal/sprite"
	"ragnarok-of-building/internal/store"
	"ragnarok-of-building/internal/ui"
	"ragnarok-of-building/internal/view"
)

const appTitle = "Ragnarok of Building"

// version is the release the window shows: index.html's robVersion (make
// web stamps it there, not in app.wasm, so the program's bytes and hash
// change only with its code). The files' URLs carry their own hashes
// (see hashedURL).
var version = "dev"

// startupGC is the GC target while the catalog is decoded and the views
// are built: the page has one thread, so every collection stops the
// work, and these steps allocate a lot that stays. The default comes
// back once the views are ready.
const startupGC = 400

func main() {
	defaultGC := debug.SetGCPercent(startupGC)
	if v := js.Global().Get("robVersion"); v.Type() == js.TypeString && v.String() != "" {
		version = v.String()
	}
	log := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})) // the browser console
	files := store.Browser()
	ui.UseSavedTheme(files) // before the startup screen
	th := ui.NewTheme()
	w := new(app.Window)
	w.Option(app.Title(appTitle), app.MinSize(unit.Dp(640), unit.Dp(480)))

	st := &status{invalidate: w.Invalidate}
	start := &ui.Startup{Th: th, Status: st.get, Invalidate: w.Invalidate}
	var simulator *ui.App
	ready := make(chan *ui.App, 1)
	descs := make(chan itemDescs, len(gamedata.Langs))
	askedDescs := map[string]bool{} // the frame goroutine's

	go func() {
		v, err := load(st, log)
		debug.SetGCPercent(defaultGC)
		if err != nil {
			log.Error("startup", "err", err)
			st.fail(err)
			return
		}
		a := ui.NewApp(v, th, files)
		a.Invalidate = w.Invalidate
		a.Icons = ui.NewIcons(icons.NewServed(getIcon).Get, w.Invalidate)
		a.Sprites = sprite.NewServed(getSprite)
		a.Icons.Mob = a.Sprites.Monster
		a.OpenFile = openFile
		a.SaveFile = saveFile
		a.ShareURL = shareURL
		a.OpenURL = openURL
		a.Version = version
		a.PasteURL = pasteURL
		saveOnHide(a)
		askBeforeClose(a)
		pageShortcuts(a)
		openLinkedBuild(a)
		ready <- a
		w.Invalidate()
	}()

	go func() {
		var ops op.Ops
		shown, drawn := false, false
		for {
			switch e := w.Event().(type) {
			case app.DestroyEvent:
				if simulator != nil {
					simulator.SaveNow()
				}
				return // the page stays; nothing to exit
			case app.FrameEvent:
				if !shown {
					shown = true
					hideLoading()
				}
				select {
				case simulator = <-ready:
				default:
				}
				gtx := app.NewContext(&ops, e)
				if simulator != nil {
					select {
					case d := <-descs:
						simulator.V.PutItemDescs(d.lang, d.descs)
						timing("item descriptions in place (" + d.lang + ")")
					default:
					}
					simulator.Frame(gtx)
					if !drawn {
						drawn = true
						timing("first simulator frame")
					}
					// The item descriptions come once the window is up,
					// in its language (again when the language changes).
					if l := simulator.Lang; !askedDescs[l] {
						askedDescs[l] = true
						go loadItemDescs(l, descs, w.Invalidate, log)
					}
				} else {
					start.Frame(gtx)
				}
				e.Frame(gtx.Ops)
			}
		}
	}()
	app.Main()
}

// timing prints a start-up step in the console, in ms since the page
// began loading the program (index.html's robT0).
func timing(step string) {
	t0 := js.Global().Get("robT0")
	if t0.Type() != js.TypeNumber {
		return
	}
	now := js.Global().Get("performance").Call("now").Float()
	js.Global().Get("console").Call("log", "rob timing:", step, int(now-t0.Float()), "ms")
}

// load downloads the catalog served next to the page and prepares the
// views.
func load(st *status, log *slog.Logger) (*view.Views, error) {
	timing("program started")
	st.say("Baixando os dados do jogo…")
	// index.html started this download along with the program's.
	b, err := awaitBytes(js.Global().Get("robCatalog"))
	if err == errNoPromise {
		b, err = fetch(hashedURL("catalog.gob.gz"))
	}
	if err != nil {
		return nil, fmt.Errorf("não deu para baixar os dados do jogo: %w", err)
	}
	timing("game data downloaded")
	st.say("Preparando os dados do jogo…")
	// One thread: let the browser draw that line before decoding takes it.
	time.Sleep(100 * time.Millisecond)
	cat, err := gamedata.ReadGob(bytesReader(b))
	if err != nil {
		return nil, fmt.Errorf("catálogo do jogo: %w", err)
	}
	timing("game data decoded")
	v, err := view.New(view.Options{Log: log, Catalog: cat})
	timing("views ready")
	return v, err
}

// status is what the startup screen shows.
type status struct {
	mu         sync.Mutex
	lines      []string
	err        string
	invalidate func()
}

func (s *status) get() ui.StartupStatus {
	s.mu.Lock()
	defer s.mu.Unlock()
	return ui.StartupStatus{Lines: append([]string(nil), s.lines...), Error: s.err}
}

func (s *status) say(line string) {
	s.mu.Lock()
	s.lines = append(s.lines, line)
	s.mu.Unlock()
	s.invalidate()
}

func (s *status) fail(err error) {
	s.mu.Lock()
	s.err = err.Error()
	s.mu.Unlock()
	s.invalidate()
}

// saveOnHide writes a pending state when the tab is hidden or closed: the
// state is written 400 ms after the last change, by a frame, and a hidden
// tab gets no frames (a closed one never will). Gio sends no DestroyEvent
// for a closing tab. Calling SaveNow from a JS event is safe here: the
// page has one thread and JS events run only while every goroutine waits,
// so no frame is halfway through.
func saveOnHide(a *ui.App) {
	doc := js.Global().Get("document")
	save := js.FuncOf(func(js.Value, []js.Value) any {
		if doc.Get("visibilityState").String() == "hidden" {
			a.SaveNow()
		}
		return nil
	})
	doc.Call("addEventListener", "visibilitychange", save) // for the page's lifetime
	js.Global().Call("addEventListener", "pagehide", js.FuncOf(func(js.Value, []js.Value) any {
		a.SaveNow()
		return nil
	}))
}

// askBeforeClose has the browser ask before the tab closes or reloads
// while the build has changes left out of the saved builds (the browser
// writes the question itself). a.Unsaved is an atomic the frames keep up.
func askBeforeClose(a *ui.App) {
	js.Global().Call("addEventListener", "beforeunload", js.FuncOf(func(_ js.Value, args []js.Value) any {
		if a.Unsaved() {
			args[0].Call("preventDefault")
			args[0].Set("returnValue", "")
		}
		return nil
	}))
}

// pageShortcuts keeps the app's shortcuts (Ctrl+S, Ctrl+Z, Alt+letter...)
// from the browser, which would save the page or open its menus. Gio hears
// keys only through its hidden text area, which has the focus only while a
// text field of the window does: then Gio runs the shortcut itself; any
// other time the page hands it to the app. The letter comes from the key's
// position (code "KeyS"), so it is the same on any keyboard layout and
// with Alt on a Mac.
func pageShortcuts(a *ui.App) {
	js.Global().Call("addEventListener", "keydown", js.FuncOf(func(_ js.Value, args []js.Value) any {
		e := args[0]
		code := e.Get("code").String()
		if !strings.HasPrefix(code, "Key") || len(code) != 4 {
			return nil
		}
		var mods key.Modifiers
		for name, m := range map[string]key.Modifiers{"ctrlKey": key.ModCtrl, "metaKey": key.ModCommand, "altKey": key.ModAlt, "shiftKey": key.ModShift} {
			if e.Get(name).Bool() {
				mods |= m
			}
		}
		gio := e.Get("target").Get("tagName").String() == "TEXTAREA" // Gio's own
		if a.Shortcut(code[3:], mods, !gio) {
			e.Call("preventDefault")
		}
		return nil
	}), true) // capture: before the text area's own listener
}

// shareURL is this page's address with the build after "#b=": the part
// after # never reaches a server and has no practical length limit.
func shareURL(code string) string { return pageBase() + "#b=" + code }

// pasteURL is the short link: this page's address with a dpaste.com
// paste's ID after "#p=". The page reads the build from the paste.
func pasteURL(id string) string { return pageBase() + "#p=" + id }

// openURL opens a link in a new tab; false when the browser blocked it
// (window.open gives null). The new tab gets no handle on this page.
func openURL(u string) bool {
	w := js.Global().Call("open", u, "_blank")
	if w.IsNull() || w.IsUndefined() {
		return false
	}
	w.Set("opener", js.Null())
	return true
}

// pageBase is the page's address without query or fragment.
func pageBase() string {
	loc := js.Global().Get("location")
	return loc.Get("origin").String() + loc.Get("pathname").String()
}

var (
	linkCode  = regexp.MustCompile(`[?&#]b=([A-Za-z0-9_-]+)`)
	linkPaste = regexp.MustCompile(`#p=([A-Za-z0-9]{1,32})$`)
)

// openLinkedBuild opens the build in the page's link (#b=..., ?b= from
// older links, or a short link's paste, #p=ID), now and whenever the link
// changes while the page is open.
// The code then leaves the address bar, so a reload keeps the player's
// edits instead of reopening the linked build.
func openLinkedBuild(a *ui.App) {
	open := func() {
		href := js.Global().Get("location").Get("href").String()
		if m := linkPaste.FindStringSubmatch(href); m != nil {
			a.OpenSharedPaste(m[1])
			js.Global().Get("history").Call("replaceState", nil, "", pageBase())
			return
		}
		m := linkCode.FindStringSubmatch(href)
		if m == nil {
			return
		}
		a.OpenShared(m[1])
		js.Global().Get("history").Call("replaceState", nil, "", pageBase())
	}
	open()
	js.Global().Call("addEventListener", "hashchange", js.FuncOf(func(js.Value, []js.Value) any {
		open()
		return nil
	}))
}

// hideLoading removes index.html's loading message once the window draws.
func hideLoading() {
	if el := js.Global().Get("document").Call("getElementById", "loading"); el.Truthy() {
		el.Call("remove")
	}
}
