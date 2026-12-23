// SPDX-License-Identifier: Unlicense OR MIT

package input

import (
	"image"
	"testing"

	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/io/semantic"
	"gioui.org/op"
	"gioui.org/op/clip"
)

// A row under another control's button, in a clip that scrolls: what a
// backend asks of the nodes, and what comes to them.
func TestSemanticStates(t *testing.T) {
	r := new(Router)
	ops := new(op.Ops)
	list, row, button := new(int), new(int), new(int)
	presses := pointer.Press | pointer.Release
	got := map[event.Tag][]pointer.Event{}
	read := func() {
		for _, f := range []pointer.Filter{
			{Target: list, Kinds: pointer.Scroll, ScrollY: pointer.ScrollRange{Min: 0, Max: 30}},
			{Target: row, Kinds: presses},
			{Target: button, Kinds: presses},
		} {
			for _, e := range events(r, -1, f) {
				if e, ok := e.(pointer.Event); ok && e.Kind != pointer.Cancel {
					got[f.Target] = append(got[f.Target], e)
				}
			}
		}
		events(r, -1, key.FocusFilter{Target: row})
	}
	frame := func() {
		read()
		ops.Reset()
		outer := clip.Rect(image.Rect(0, 0, 100, 50)).Push(ops)
		event.Op(ops, list)
		inner := clip.Rect(image.Rect(0, 20, 100, 80)).Push(ops)
		event.Op(ops, row)
		semantic.LabelOp("row").Add(ops)
		over := clip.Rect(image.Rect(40, 30, 60, 45)).Push(ops)
		event.Op(ops, button)
		semantic.LabelOp("button").Add(ops)
		over.Pop()
		inner.Pop()
		outer.Pop()
		r.Frame(ops)
	}
	frame()
	frame()

	ids := map[string]SemanticID{}
	for _, n := range r.AppendSemantics(nil) {
		if n.Desc.Gestures&ScrollGesture != 0 {
			ids["list"] = n.ID
		} else if n.Desc.Label != "" {
			ids[n.Desc.Label] = n.ID
		}
	}
	states := map[SemanticID]SemanticState{}
	r.SemanticStates(states)
	if s := states[ids["row"]]; s.Visible != image.Rect(0, 20, 100, 50) || !s.Opaque || !s.Focusable || s.Focused {
		t.Errorf("the row is %+v", s)
	}
	if s := states[ids["list"]]; s.ScrollY != (pointer.ScrollRange{Max: 30}) || s.Order >= states[ids["row"]].Order {
		t.Errorf("the list is %+v", s)
	}

	// The middle of the row is the button's: the row is clicked all the same,
	// and alone.
	if !r.ClickSemantic(ids["row"], 0) || !r.ScrollSemantic(ids["list"], image.Pt(0, 500)) || !r.FocusSemantic(ids["row"]) {
		t.Fatal("a node is not found")
	}
	frame()
	if len(got[row]) != 2 || len(got[button]) != 0 {
		t.Errorf("a click of the row gave it %v, and the button %v", got[row], got[button])
	}
	if e := got[list]; len(e) != 1 || e[0].Scroll.Y != 30 {
		t.Errorf("the list was scrolled by %v", e)
	}
	r.SemanticStates(states)
	if !states[ids["row"]].Focused {
		t.Error("the row has no focus")
	}
	clear(got)
	r.ClickSemantic(ids["button"], 0)
	frame()
	if len(got[button]) != 2 {
		t.Errorf("a click of the button gave it %v", got[button])
	}
	if r.ClickSemantic(1<<40, 0) {
		t.Error("a node that is not there was clicked")
	}
}
