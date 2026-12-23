// SPDX-License-Identifier: Unlicense OR MIT

package app

import (
	"encoding/json"
	"image"
	"syscall/js"
	"time"

	"gioui.org/app/internal/mirror"
	"gioui.org/f32"
	"gioui.org/io/event"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
)

// A page may install gioSemantics(view, canvas, textarea, act) beside
// gioCreateWindow, to show the semantic tree of a window to screen readers
// as elements of its own. It returns an object with
//
//	on         whether the page wants the tree now
//	update(p)  takes a mirror.Patch as JSON
//	close()    drops the elements
//
// and calls act(name, key, event) back: "on" and "off" when its wish
// changes, "press" and "release" with a keyboard event the elements got, and
// "click", "menu", "focus", "back" and "forward" with the key of an element.
//
// Nothing is built for a page that does not want it.
type pageSemantics struct {
	page   js.Value
	on     bool
	mirror mirror.Mirror
	states map[input.SemanticID]input.SemanticState
	// flush is called by the timer, set to go off at due.
	flush js.Func
	timer js.Value
	due   time.Time
	// caret and text are of the editor with the focus, as the page knows them.
	caret key.Range
	text  string
	// last is when the page was told the last time, and cost how long it
	// took.
	last time.Time
	cost time.Duration
}

const (
	// The page is told of a frame this long after the one before: at once
	// for what the user does, less often for what moves by itself.
	semanticsAfterInput = 40 * time.Millisecond
	semanticsIdle       = 150 * time.Millisecond
	// semanticsShare is the part of the time the tree may take, one in this
	// many, however slow the machine and large the tree.
	semanticsShare = 20
	// semanticsLarge is how large a part of the window without a name is
	// taken for the scrim of a dialog, in dp.
	semanticsLarge = 200
)

func (w *window) attachSemantics(root js.Value) {
	if !w.host.Truthy() || root.Get("gioSemantics").Type() != js.TypeFunction {
		return
	}
	s := &w.semantics
	s.states = make(map[input.SemanticID]input.SemanticState)
	s.flush = w.funcOf(func(js.Value, []js.Value) any {
		s.timer = js.Undefined()
		w.flushSemantics()
		return nil
	})
	act := w.funcOf(func(_ js.Value, args []js.Value) any {
		if !w.closing {
			w.semanticAction(args[0].String(), args[1], args[2])
		}
		return nil
	})
	s.page = root.Call("gioSemantics", w.host, w.cnv, w.tarea, act)
	s.on = s.page.Get("on").Bool()
	w.cleanfuncs = append(w.cleanfuncs, func() {
		s.on = false
		w.stopSemantics()
		s.page.Call("close")
	})
}

func (w *window) stopSemantics() {
	if s := &w.semantics; s.timer.Truthy() {
		w.window.Call("clearTimeout", s.timer)
		s.timer = js.Undefined()
	}
}

// frameSemantics sees that the page is told of the frame just drawn.
func (w *window) frameSemantics() {
	s := &w.semantics
	if !s.on || w.closing {
		return
	}
	w.w.w.queue.KeepSemantics()
	wait := semanticsIdle
	if w.w.w.lastInput.Load() > s.last.UnixNano() {
		wait = semanticsAfterInput
	}
	now := time.Now()
	due := s.last.Add(max(wait, semanticsShare*s.cost))
	if due.Before(now) {
		due = now
	}
	if s.timer.Truthy() {
		if !due.Before(s.due) {
			return
		}
		w.stopSemantics()
	}
	s.due = due
	s.timer = w.window.Call("setTimeout", s.flush, due.Sub(now).Milliseconds())
}

func (w *window) flushSemantics() {
	s := &w.semantics
	if !s.on || w.closing {
		return
	}
	start := time.Now()
	c := w.w.w
	c.updateSemantics()
	c.queue.SemanticStates(s.states)
	size := w.config.Size
	tree := mirror.Flatten(c.semantic.tree[0], s.states, mirror.Options{
		Viewport: image.Rectangle{Max: size},
		Scale:    w.scale,
		Large:    int(semanticsLarge * w.scale),
	})
	p, changed := s.mirror.Update(tree)
	caret := c.imeState.Selection.Range
	// A text that changed moves the caret as well: that is typing.
	if tree.Editing && p.Text == nil && tree.Text == s.text && w.composing == -1 {
		if say, ok := mirror.Moved(tree.Text, s.caret, caret); ok && tree.Text != "" {
			p.Say, changed = &say, true
		}
	}
	s.caret, s.text = caret, tree.Text
	if changed {
		// A patch is made of strings, numbers and booleans.
		data, _ := json.Marshal(p)
		s.page.Call("update", string(data))
	}
	s.last = time.Now()
	s.cost = s.last.Sub(start)
}

// semanticAction does what a screen reader asked for.
func (w *window) semanticAction(name string, element, e js.Value) {
	s := &w.semantics
	switch name {
	case "on":
		s.on, s.last = true, time.Time{}
		s.mirror.Reset()
		w.frameSemantics()
		return
	case "off":
		s.on = false
		w.stopSemantics()
		return
	case "press":
		w.keyEvent(e, key.Press)
		return
	case "release":
		w.keyEvent(e, key.Release)
		return
	}
	el, ok := s.mirror.Find(element.Int())
	if !ok {
		return
	}
	c := w.w.w
	q := &c.queue
	switch {
	case name == "menu":
		w.semanticMenu(el)
	case el.Role == mirror.Back:
		w.scrollSemantic(el, -1)
	case el.Role == mirror.Forward:
		w.scrollSemantic(el, +1)
	case name == "focus" || el.Role == mirror.Editor:
		// A click in an editor would move its caret.
		q.FocusSemantic(el.ID)
	case name == "click" && !el.Disabled:
		q.ClickSemantic(el.ID, w.eventTime())
	}
	c.lastInput.Store(time.Now().UnixNano())
	w.w.Invalidate()
}

// eventTime is now on the clock of the page's events, for a click after one
// of a pointer not to be taken for a double one, or the other way round.
func (w *window) eventTime() time.Duration {
	return time.Duration(w.window.Get("performance").Call("now").Float() * float64(time.Millisecond))
}

// scrollSemantic scrolls what el is a button of by most of what it shows.
func (w *window) scrollSemantic(el mirror.Element, dir int) {
	c := w.w.w
	c.queue.SemanticStates(w.semantics.states)
	s, ok := w.semantics.states[el.ID]
	if !ok {
		return
	}
	var dist image.Point
	if s.ScrollY.Min < 0 || s.ScrollY.Max > 0 {
		dist.Y = dir * s.Visible.Dy() * 4 / 5
	} else {
		dist.X = dir * s.Visible.Dx() * 4 / 5
	}
	c.queue.ScrollSemantic(el.ID, dist)
}

// semanticMenu presses the secondary button in the middle of el.
func (w *window) semanticMenu(el mirror.Element) {
	c := w.w.w
	c.queue.SemanticStates(w.semantics.states)
	s, ok := w.semantics.states[el.ID]
	if !ok || s.Visible.Empty() {
		return
	}
	e := pointer.Event{
		Kind:      pointer.Press,
		Source:    pointer.Mouse,
		Buttons:   pointer.ButtonSecondary,
		PointerID: input.SemanticPointer,
		Position:  f32.Pt(float32(s.Visible.Min.X+s.Visible.Max.X)/2, float32(s.Visible.Min.Y+s.Visible.Max.Y)/2),
		Time:      w.eventTime(),
	}
	events := []event.Event{e}
	e.Buttons = 0
	for _, kind := range []pointer.Kind{pointer.Release, pointer.Leave} {
		e.Kind = kind
		events = append(events, e)
	}
	c.queue.Queue(events...)
}
