// SPDX-License-Identifier: Unlicense OR MIT

package app

import (
	"syscall/js"
	"unicode"
	"unicode/utf8"

	"gioui.org/app/internal/physical"
	"gioui.org/io/key"
)

// keyOf is the key event of a DOM KeyboardEvent, without its state, and
// whether there is one.
func keyOf(e js.Value) (key.Event, bool) {
	k := e.Get("key").String()
	ev := key.Event{
		Physical:  physical.DOM(e.Get("code").String()),
		Modifiers: modifiersFor(e),
	}
	n, ok := translateKey(k)
	if shortcutModifiers(e, ev.Modifiers) {
		switch {
		case ok:
			n = shortcutName(n, ev.Physical)
		case k == "Dead" && ev.Physical != "":
			// An accent of the layout, which the shortcut does not type.
			n, ok = ev.Physical, true
		}
	}
	ev.Name = n
	return ev, ok
}

// shortcutModifiers reports whether the modifiers of e make a shortcut of a
// key instead of typing with it. AltGr types, and is Ctrl+Alt on Windows.
func shortcutModifiers(e js.Value, mods key.Modifiers) bool {
	return mods&(key.ModCtrl|key.ModCommand|key.ModSuper) != 0 && !altGraph(e)
}

func altGraph(e js.Value) bool {
	return e.Get("getModifierState").Type() == js.TypeFunction && e.Call("getModifierState", "AltGraph").Bool()
}

// shortcutName is the name of a key in a shortcut: a letter of a non-Latin
// layout is named by the place of its key, as on the other systems. Latin
// layouts keep their own letters, wherever they are.
func shortcutName(n, position key.Name) key.Name {
	r, size := utf8.DecodeRuneInString(string(n))
	if size != len(n) || r < utf8.RuneSelf || unicode.Is(unicode.Latin, r) || !unicode.IsLetter(r) && !unicode.IsMark(r) || len(position) != 1 {
		return n
	}
	return position
}

// pastes reports whether e is a combination that a browser pastes at.
func pastes(e key.Event) bool {
	switch e.Name {
	case "V":
		return e.Modifiers&(key.ModCtrl|key.ModCommand) != 0 && !e.Modifiers.Contain(key.ModAlt)
	case key.NameInsert:
		return e.Modifiers == key.ModShift
	}
	return false
}

// copies reports whether e is a combination that copies or cuts.
func copies(e key.Event) bool {
	return (e.Name == "C" || e.Name == "X") && e.Modifiers == key.ModShortcut
}

// takesKey reports whether the browser is to do nothing of its own at the
// key press e, told by the DOM event dom. wanted says that the program
// handles it.
func (w *window) takesKey(dom js.Value, e key.Event, wanted bool) bool {
	command := e.Modifiers &^ key.ModShift
	switch e.Name {
	case key.NameTab, key.NamePageUp, key.NamePageDown:
		if command == key.ModCtrl {
			return wanted // The browser's tabs.
		}
		return true
	case key.NameAlt, key.NameCommand, key.NameCtrl, key.NameShift, key.NameSuper,
		key.NameUpArrow, key.NameDownArrow, key.NameLeftArrow, key.NameRightArrow,
		key.NameHome, key.NameEnd, key.NameEscape, key.NameReturn, key.NameEnter,
		key.NameDeleteBackward, key.NameDeleteForward:
		// Gio moves the caret and edits the text itself.
		return true
	case key.NameF11:
		// The page cannot fill the screen by itself as well as the browser
		// does; a window of the page can fill the page.
		return wanted && w.host.Truthy() && !w.primary
	}
	switch {
	case !wanted || pastes(e):
		// The "paste" event follows the key only when it is let through.
		return false
	case altGraph(dom):
		return false
	case command != 0 || functionKey(e.Name):
		return true
	}
	// A plain key types where there is a text field.
	return !dom.Get("target").Equal(w.tarea)
}

func functionKey(n key.Name) bool {
	return len(n) > 1 && n[0] == 'F' && n[1] >= '1' && n[1] <= '9'
}
