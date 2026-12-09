package ui

import "gioui.org/io/key"

// In the browser the window hears the keyboard only while one of its text
// fields has the focus; the rest of the time the page gets the keys, and
// the browser does what they do there (Ctrl+S saves the page). The page
// hands its keys to Shortcut, which runs the app's own.

// Shortcut tells whether letter (upper case) with mods is one of the app's
// shortcuts: Ctrl+S, Ctrl+Z, Ctrl+Shift+Z, Ctrl+Y (Cmd on a Mac), Alt+V (the
// change history) and the windows' Alt+letter. With run it also does it,
// at the next frame.
func (a *App) Shortcut(letter string, mods key.Modifiers, run bool) bool {
	ctrl := mods.Contain(key.ModCtrl) || mods.Contain(key.ModCommand)
	alt := mods.Contain(key.ModAlt)
	var do func()
	switch {
	case ctrl && !alt && letter == "S":
		do = func() { a.saveBuild(false) }
	case ctrl && !alt && (letter == "Z" || letter == "Y"):
		do = func() {
			if a.modal != nil {
				return
			}
			if letter == "Y" || mods.Contain(key.ModShift) {
				a.Redo()
			} else {
				a.Undo()
			}
		}
	case alt && !ctrl && letter == "V":
		do = a.toggleHistory
	case alt && !ctrl:
		for _, w := range a.Desk.Windows {
			if w.Hotkey == letter {
				do = func() { a.Desk.Toggle(w) }
				break
			}
		}
	}
	if do == nil {
		return false
	}
	if run {
		a.later(do)
	}
	return true
}
