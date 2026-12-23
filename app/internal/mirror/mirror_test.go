// SPDX-License-Identifier: Unlicense OR MIT

package mirror

import (
	"image"
	"math/rand/v2"
	"slices"
	"testing"

	"gioui.org/io/event"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/io/semantic"
	"gioui.org/op"
	"gioui.org/op/clip"
)

// page draws frames into a router, as a program does.
type page struct {
	input.Router
	ops    op.Ops
	scroll pointer.ScrollRange
}

// area is a control in r: its handler, unless tag is nil, what it says, and
// what is in it.
func (p *page) area(r image.Rectangle, tag event.Tag, class semantic.ClassOp, label string, in ...func()) func() {
	return func() {
		defer clip.Rect(r).Push(&p.ops).Pop()
		if tag != nil {
			event.Op(&p.ops, tag)
			for _, f := range []event.Filter{
				pointer.Filter{Target: tag, Kinds: pointer.Press | pointer.Release},
				key.FocusFilter{Target: tag},
			} {
				for {
					if _, ok := p.Event(f); !ok {
						break
					}
				}
			}
		}
		if class != semantic.Unknown {
			class.Add(&p.ops)
		}
		if label != "" {
			semantic.LabelOp(label).Add(&p.ops)
		}
		for _, f := range in {
			f()
		}
	}
}

func (p *page) text(x, y int, s string) func() {
	return p.area(image.Rect(x, y, x+40, y+10), nil, semantic.Unknown, s)
}

func (p *page) list(r image.Rectangle, tag event.Tag, in ...func()) func() {
	return func() {
		defer clip.Rect(r).Push(&p.ops).Pop()
		event.Op(&p.ops, tag)
		for {
			if _, ok := p.Event(pointer.Filter{Target: tag, Kinds: pointer.Scroll, ScrollY: p.scroll}); !ok {
				break
			}
		}
		for _, f := range in {
			f()
		}
	}
}

func (p *page) frame(draw ...func()) Tree {
	// A handler is known to take events by the frame after its first.
	for range 2 {
		p.ops.Reset()
		for _, f := range draw {
			f()
		}
		p.Router.Frame(&p.ops)
		p.KeepSemantics()
	}
	states := map[input.SemanticID]input.SemanticState{}
	p.SemanticStates(states)
	return Flatten(p.AppendSemantics(nil)[0], states, Options{Viewport: image.Rect(0, 0, 400, 400), Scale: 2, Large: 100})
}

// said is the list as a reader would go over it.
func said(t Tree) []string {
	var s []string
	for _, e := range t.Elements {
		line := e.Role + ":" + e.Name
		if e.Description != "" {
			line += " (" + e.Description + ")"
		}
		s = append(s, line)
	}
	return s
}

func check(t *testing.T, what string, got Tree, want ...string) {
	t.Helper()
	if s := said(got); !slices.Equal(s, want) {
		t.Errorf("%s: %q, not %q", what, s, want)
	}
}

func TestFlatten(t *testing.T) {
	p := new(page)
	row, mute, message, bare, editor, list := new(int), new(int), new(int), new(int), new(int), new(int)
	full := image.Rect(0, 0, 400, 400)

	got := p.frame(
		// A control tells the texts in it, not the controls.
		p.area(image.Rect(0, 0, 200, 40), row, semantic.Button, "Ann",
			p.text(0, 0, "Ann"), p.text(50, 0, "12:30"), p.text(50, 20, "Hello"),
			p.area(image.Rect(100, 0, 140, 40), mute, semantic.Switch, "Mute")),
		p.area(image.Rect(0, 40, 200, 80), message, semantic.Unknown, "A message"),
		p.area(image.Rect(0, 80, 200, 90), bare, semantic.Unknown, "", p.text(0, 80, "Reply")),
		p.text(0, 500, "Out of the window"),
		p.text(0, 90, "…"),
		p.area(image.Rect(0, 100, 200, 120), editor, semantic.Editor, "Search"),
	)
	check(t, "a page", got, "button:Ann (12:30, Hello)", "switch:Mute", ":A message", "button:Reply", "textbox:Search")
	if e := got.Elements[2]; !e.Click || e.Bounds != image.Rect(0, 20, 100, 40) {
		t.Errorf("the message is %+v", e)
	}

	// Texts under a control laid over them are its own; those of the page
	// under a menu are not.
	over, plainOver, menu := new(int), new(int), new(int)
	got = p.frame(
		p.text(0, 0, "Under"), p.text(300, 300, "Else"),
		p.text(0, 100, "Bob"), p.text(50, 100, "Hi"),
		p.area(image.Rect(0, 100, 200, 120), over, semantic.Button, "Bob"),
		p.text(0, 130, "Reply"),
		p.area(image.Rect(0, 130, 80, 140), plainOver, semantic.Unknown, ""),
		p.area(image.Rect(0, 0, 80, 20), menu, semantic.Button, "Copy"),
	)
	check(t, "controls over texts", got, ":Under", ":Else", "button:Bob (Hi)", "button:Reply", "button:Copy")

	p.scroll = pointer.ScrollRange{Min: 0, Max: 50}
	check(t, "a list at its start", p.frame(p.list(full, list, p.text(0, 0, "a"))), ":a", "forward:")
	p.scroll.Min = -50
	check(t, "a list in its middle", p.frame(p.list(full, list, p.text(0, 0, "a"))), "back:", ":a", "forward:")
}

// A reader does not come to what a dialog covers, and an editor with the
// focus is the text input's to tell.
func TestFlattenDialog(t *testing.T) {
	p := new(page)
	button, scrim, ok, editor := new(int), new(int), new(int), new(int)
	under := p.area(image.Rect(0, 0, 100, 40), button, semantic.Button, "Under")
	dialog := []func(){
		under,
		p.area(image.Rect(0, 0, 400, 400), scrim, semantic.Unknown, ""),
		p.text(100, 100, "Sure?"),
		p.area(image.Rect(100, 120, 140, 140), ok, semantic.Button, "OK"),
		p.area(image.Rect(100, 150, 140, 170), editor, semantic.Editor, "Name"),
	}
	if got := p.frame(under); got.Dialog != -1 {
		t.Errorf("a dialog at %d of a page without one", got.Dialog)
	}
	got := p.frame(dialog...)
	check(t, "a dialog", got, ":Sure?", "button:OK", "textbox:Name")
	if got.Dialog != 0 || got.Focus != -1 {
		t.Errorf("the dialog starts at %d, the focus is at %d", got.Dialog, got.Focus)
	}
	p.FocusSemantic(got.Elements[1].ID)
	if got := p.frame(dialog...); got.Focus != 1 {
		t.Errorf("the focus is at %d", got.Focus)
	}
	p.FocusSemantic(got.Elements[2].ID)
	got = p.frame(dialog...)
	check(t, "an editor with the focus", got, ":Sure?", "button:OK")
	if !got.Editing || got.Editor != "Name" {
		t.Errorf("editing %v %q", got.Editing, got.Editor)
	}
}

// shown applies patches the way the page does.
type shown struct {
	order []int
	names map[int]string
}

func (s *shown) apply(p Patch) {
	for _, k := range p.Remove {
		s.order = slices.DeleteFunc(s.order, func(o int) bool { return o == k })
		delete(s.names, k)
	}
	for _, c := range p.Set {
		if _, ok := s.names[c.Key]; !ok {
			s.order = append(s.order, c.Key)
			s.names[c.Key] = ""
		}
		if c.Name != nil {
			s.names[c.Key] = *c.Name
		}
	}
	if p.Order != nil {
		s.order = p.Order
	}
}

func TestMirror(t *testing.T) {
	el := func(id int, name string, y int) Element {
		return Element{ID: input.SemanticID(id), Role: Button, Name: name, Bounds: image.Rect(0, y, 10, y+10)}
	}
	tree := func(e ...Element) Tree { return Tree{Elements: e, Focus: -1, Dialog: -1} }
	var m Mirror
	first, changed := m.Update(tree(el(1, "Mute", 0), el(2, "Call", 10)))
	if !changed || len(first.Set) != 2 {
		t.Fatalf("the first tree gave %+v", first)
	}
	if p, changed := m.Update(tree(el(1, "Mute", 0), el(2, "Call", 10))); changed {
		t.Errorf("the same tree gave %+v", p)
	}
	// The label is another, and so the node: the element is the same.
	p, _ := m.Update(tree(el(3, "Unmute", 0), el(2, "Call", 10)))
	if len(p.Remove)+len(p.Order) > 0 || len(p.Set) != 1 || p.Set[0].Key != first.Set[0].Key || *p.Set[0].Name != "Unmute" || p.Set[0].Bounds != nil {
		t.Errorf("a label changed gave %+v", p)
	}

	// Whatever changes, the page ends with what the tree has.
	m.Reset()
	s := shown{names: map[int]string{}}
	rnd := rand.New(rand.NewPCG(1, 2))
	for range 300 {
		var next []Element
		for _, id := range rnd.Perm(12)[:rnd.IntN(12)] {
			next = append(next, el(id+1, string(rune('a'+rnd.IntN(26))), 10*rnd.IntN(12)))
		}
		if p, ok := m.Update(tree(next...)); ok {
			s.apply(p)
		}
		if len(s.order) != len(next) {
			t.Fatalf("%d elements shown of %d", len(s.order), len(next))
		}
		for i, k := range s.order {
			if s.names[k] != next[i].Name {
				t.Fatalf("element %d is %q, not %q", i, s.names[k], next[i].Name)
			}
		}
	}
}

// An editor's text is told as it gets the focus, and taken back once it is
// another.
func TestMirrorEditor(t *testing.T) {
	var m Mirror
	for i, c := range []struct {
		tree Tree
		want string
		told bool
	}{
		{Tree{Editing: true, Editor: "Message", Text: "draft"}, "draft", true},
		{Tree{Editing: true, Editor: "Message", Text: "draft"}, "", false},
		{Tree{Editing: true, Editor: "Message", Text: "draft!"}, "", true},
		{Tree{Editing: true, Editor: "Message", Text: "draft!?"}, "", false},
		{Tree{Editing: true, Editor: "Search", Text: "ann"}, "ann", true},
		{Tree{}, "", true},
	} {
		c.tree.Focus, c.tree.Dialog = -1, -1
		p, _ := m.Update(c.tree)
		if (p.Text != nil) != c.told || c.told && *p.Text != c.want {
			t.Errorf("step %d gave %+v", i, p)
		}
	}
}

func TestMoved(t *testing.T) {
	const text = "один two\nthree"
	at := func(n int) key.Range { return key.Range{Start: n, End: n} }
	for _, c := range []struct {
		from, to key.Range
		want     string
	}{
		{at(0), at(1), "д"},
		{at(9), at(8), "\n"},
		{at(0), at(5), "two"},
		{at(0), at(8), "\n"},
		{at(13), at(14), ""},
		{at(5), key.Range{Start: 8, End: 5}, "two"},
		{at(5), key.Range{Start: 5, End: 99}, "two\nthree"},
	} {
		if got, ok := Moved(text, c.from, c.to); !ok || got != c.want {
			t.Errorf("from %v to %v: %q, not %q", c.from, c.to, got, c.want)
		}
	}
	if got, ok := Moved(text, at(3), at(3)); ok {
		t.Errorf("a caret that stands says %q", got)
	}
}
