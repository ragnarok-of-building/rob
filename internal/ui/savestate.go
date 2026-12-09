package ui

import (
	"image"
	"image/color"

	"gioui.org/layout"
	"gioui.org/unit"

	"ragnarok-of-building/internal/view"
)

// Whether the build is saved: the build as it was when last opened or
// saved (the baseline) against the build now, both as their compute
// normalized them, so undoing back to the saved build reads as saved again.

type saveState int

const (
	stateUnsaved saveState = iota // not in the saved builds
	stateSaved                    // saved, unchanged since
	stateChanged                  // saved, changed since
)

// baseline is the build last opened or saved.
type baseline struct {
	rev  int    // the build's rev then
	code string // its code once computed ("" = not yet)
	// lost: a newer change landed before its compute; it then reads as
	// changed.
	lost bool
	// The current build's code, by the rev it was computed at.
	enc    string
	encRev int
}

// markBase makes the build now the baseline: call it right after opening
// or saving a build.
func (a *App) markBase() {
	a.mu.Lock()
	a.base = baseline{rev: a.rev}
	a.mu.Unlock()
}

// buildState is the build against its baseline; changed also tells a build
// never saved that was edited since it was opened.
func (a *App) buildState() (st saveState, changed bool) {
	a.mu.Lock()
	bs, rev := &a.base, a.bRev
	if bs.code == "" && !bs.lost {
		switch {
		case rev == bs.rev:
			bs.code = view.EncodeBuild(a.b)
		case rev > bs.rev:
			bs.lost = true
		}
	}
	if bs.enc == "" || bs.encRev != rev {
		bs.enc, bs.encRev = view.EncodeBuild(a.b), rev
	}
	changed = bs.lost || bs.code != "" && bs.enc != bs.code
	a.mu.Unlock()
	switch {
	case a.savedID == "":
		st = stateUnsaved
	case changed:
		st = stateChanged
	default:
		st = stateSaved
	}
	a.unsaved.Store(st == stateChanged || st == stateUnsaved && changed)
	return st, changed
}

// Unsaved tells whether closing now would leave changes out of the saved
// builds: the page asks before it closes (updated every frame).
func (a *App) Unsaved() bool { return a.unsaved.Load() }

// savedName is the name of the saved build being edited ("" = none).
func (a *App) savedName() string {
	if a.savedID == "" {
		return ""
	}
	if a.nameID != a.savedID {
		a.nameID, a.name = a.savedID, ""
		if e := a.currentSaved(); e != nil {
			a.name = e.Name
		}
	}
	return a.name
}

// stateText is what the footer and the character's strip say.
func (a *App) stateText(st saveState) string {
	switch st {
	case stateSaved:
		return a.T("Build salvo")
	case stateChanged:
		return a.T("Alterações não salvas")
	}
	return a.T("Build não salvo")
}

// stateColor is the state's color (amber with something to save, green
// when saved) and the background it sits on.
func stateColor(st saveState) (ink, bg color.NRGBA) {
	if st == stateSaved {
		return ColUp, ColUpBg
	}
	return ColCompare, ColCompareBg
}

// dot is a small filled circle.
func dot(c color.NRGBA, size unit.Dp) layout.Widget {
	return func(gtx C) D {
		s := gtx.Dp(size)
		FillRound(gtx, image.Rectangle{Max: image.Pt(s, s)}, c, s/2, s/2, s/2, s/2)
		return D{Size: image.Pt(s, s)}
	}
}

// fillButton is a button filled with c (ColFill*), its text bold in
// ColOnFill.
func fillButton(label string, c color.NRGBA) Button {
	return Button{Label: label, Bold: true, Tint: c, Ink: ColOnFill}
}

// badge is a small label on a filled tag ("MELHOR").
func badge(th *Theme, text string, c color.NRGBA) layout.Widget {
	return func(gtx C) D {
		return Box{Bg: c, Radius: 3, Pad: Inset(1, 5, 1, 5)}.Layout(gtx, B(th, text).Sz(SmallText).C(ColOnFill).W())
	}
}
