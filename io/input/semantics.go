// SPDX-License-Identifier: Unlicense OR MIT

package input

import (
	"image"
	"time"

	"gioui.org/f32"
	"gioui.org/io/pointer"
)

// SemanticState is what a backend that mirrors the semantic tree in
// controls of the system needs of a node besides its description.
type SemanticState struct {
	// Order grows in the order the nodes were drawn: a node covers those
	// of a lower Order.
	Order int
	// Visible is the part of the node's bounds that its clips leave.
	Visible image.Rectangle
	// Opaque is set for a node whose handler keeps pointer events from
	// what was drawn under it: one not in a [pointer.PassOp].
	Opaque bool
	// ScrollX and ScrollY are how far the node's handlers scroll now.
	ScrollX, ScrollY pointer.ScrollRange
	// Focusable is set for a node with a handler that takes the keyboard
	// focus, and Focused while it has it.
	Focusable, Focused bool
}

// KeepSemantics keeps the IDs of the semantic nodes for the next frame. A node
// whose ID nobody asked for in a frame gets another later, so a backend that
// looks at the tree less often than frames are drawn calls it after each.
func (q *Router) KeepSemantics() { q.pointer.queue.assignSemIDs() }

// SemanticStates fills states with the state of each node of the semantic
// tree, dropping what it held.
func (q *Router) SemanticStates(states map[SemanticID]SemanticState) {
	clear(states)
	pq := &q.pointer.queue
	pq.assignSemIDs()
	// A parent is before its children, so what its clips leave is known.
	visible := make([]image.Rectangle, len(pq.areas))
	for i := range pq.areas {
		a := &pq.areas[i]
		visible[i] = a.bounds()
		if a.parent != -1 {
			visible[i] = visible[i].Intersect(visible[a.parent])
		}
		if id := a.semantic.id; id != 0 {
			states[id] = SemanticState{Order: i, Visible: visible[i]}
		}
	}
	change := func(area int, f func(*SemanticState)) {
		id := pq.areas[area].semantic.id
		if id == 0 {
			return
		}
		s := states[id]
		f(&s)
		states[id] = s
	}
	for _, n := range pq.hitTree {
		if n.tag != nil && !n.pass {
			change(n.area, func(s *SemanticState) { s.Opaque = true })
		}
	}
	focus := q.lastState().focus
	for tag, h := range q.handlers {
		if h.pointer.areaPlusOne == 0 {
			continue
		}
		change(h.pointer.areaPlusOne-1, func(s *SemanticState) {
			if h.filter.pointer.kinds&pointer.Scroll != 0 {
				s.ScrollX = s.ScrollX.Union(h.filter.pointer.scrollX)
				s.ScrollY = s.ScrollY.Union(h.filter.pointer.scrollY)
			}
			if h.filter.focusable {
				s.Focusable = true
				s.Focused = s.Focused || tag == focus
			}
		})
	}
}

// semanticArea returns the area of the node id.
func (q *Router) semanticArea(id SemanticID) (int, bool) {
	pq := &q.pointer.queue
	pq.assignSemIDs()
	for i := range pq.areas {
		if id != 0 && pq.areas[i].semantic.id == id {
			return i, true
		}
	}
	return 0, false
}

// FocusSemantic moves the keyboard focus to the node id, and reports
// whether the node takes it.
func (q *Router) FocusSemantic(id SemanticID) bool {
	area, ok := q.semanticArea(id)
	if !ok {
		return false
	}
	for tag, h := range q.handlers {
		if h.filter.focusable && h.key.visible && h.pointer.areaPlusOne == area+1 {
			state := q.lastState()
			kstate, evts := q.key.queue.Focus(q.handlers, state.keyState, tag)
			state.keyState = kstate
			q.changeState(nil, state, evts)
			return true
		}
	}
	return false
}

// SemanticPointer is the pointer of clicks that come from accessibility,
// apart from the pointers and touches of the system.
const SemanticPointer pointer.ID = 1<<16 - 1

// ClickSemantic presses and releases the pointer in the middle of the node
// id at t, and reports whether there is such a node. Where the middle is
// another control's, as in a row with a button, the node gets the events
// alone.
func (q *Router) ClickSemantic(id SemanticID, t time.Duration) bool {
	area, ok := q.semanticArea(id)
	if !ok {
		return false
	}
	pq := &q.pointer.queue
	bounds := pq.areas[area].bounds()
	if v := pq.ClipFor(area, bounds); !v.Empty() {
		bounds = v
	}
	e := pointer.Event{
		Kind:      pointer.Press,
		Source:    pointer.Touch,
		PointerID: SemanticPointer,
		Position:  f32.Pt(float32(bounds.Min.X+bounds.Max.X)/2, float32(bounds.Min.Y+bounds.Max.Y)/2),
		Time:      t,
	}
	release := e
	release.Kind = pointer.Release
	if q.pressReaches(area, e) {
		q.Queue(e, release)
		return true
	}
	for _, e := range []pointer.Event{e, release} {
		q.changeState(nil, q.lastState(), pq.Deliver(q.handlers, area, e))
	}
	return true
}

// pressReaches reports whether area takes the press e before any other
// control does.
func (q *Router) pressReaches(area int, e pointer.Event) bool {
	reached := false
	q.pointer.queue.hitTest(e.Position, func(n *hitNode) bool {
		if n.area == area {
			reached = true
			return false
		}
		h, ok := handlerOf(q.handlers, n.tag)
		// What lets events through, as a menu's watch for clicks beside it,
		// is no control.
		return !ok || n.pass || !h.filter.pointer.Matches(e)
	})
	return reached
}

// ScrollSemantic scrolls the node id by dist, and reports whether there is
// such a node.
func (q *Router) ScrollSemantic(id SemanticID, dist image.Point) bool {
	area, ok := q.semanticArea(id)
	if !ok {
		return false
	}
	q.changeState(nil, q.lastState(), q.pointer.queue.Deliver(q.handlers, area, pointer.Event{
		Kind:   pointer.Scroll,
		Source: pointer.Touch,
		Scroll: f32.Pt(float32(dist.X), float32(dist.Y)),
	}))
	return true
}
