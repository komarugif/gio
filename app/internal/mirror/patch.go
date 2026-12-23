// SPDX-License-Identifier: Unlicense OR MIT

package mirror

import (
	"image"
	"slices"

	"gioui.org/io/input"
)

// Change is what of an element is new, the fields that are not nil. Its
// names are short: a patch crosses to the page as JSON.
type Change struct {
	Key         int     `json:"k"`
	Role        *string `json:"r,omitempty"`
	Name        *string `json:"n,omitempty"`
	Description *string `json:"d,omitempty"`
	On          *bool   `json:"o,omitempty"`
	Disabled    *bool   `json:"x,omitempty"`
	Click       *bool   `json:"c,omitempty"`
	// Bounds are left, top, width and height.
	Bounds *[4]int `json:"b,omitempty"`
}

// Patch turns the elements shown before into those of a new Tree. Remove is
// applied first, then Set, then Order.
type Patch struct {
	Remove []int    `json:"remove,omitempty"`
	Set    []Change `json:"set,omitempty"`
	// Order is the keys of all elements, when it is not what is left of the
	// old order.
	Order []int `json:"order,omitempty"`
	// Dialog is the key of the first element of a dialog, 0 for none.
	Dialog int `json:"dialog"`
	// Focus is the key of the element with the keyboard focus, 0 for none.
	Focus   int    `json:"focus"`
	Editing bool   `json:"editing"`
	Editor  string `json:"editor"`
	// Text is what is written in the editor when it gets the focus. What is
	// typed then a reader tells by itself, and the text of before is taken
	// back: it becomes empty.
	Text *string `json:"text,omitempty"`
	// Say is what the caret came to in the editor.
	Say *string `json:"say,omitempty"`
}

// Mirror keeps the elements shown.
type Mirror struct {
	shown []Element
	last  Patch
	// text is the editor's text the page has.
	text string
	key  int
}

// Reset forgets what is shown.
func (m *Mirror) Reset() { *m = Mirror{key: m.key} }

// Find returns the element of key.
func (m *Mirror) Find(key int) (Element, bool) {
	for _, e := range m.shown {
		if e.Key == key {
			return e, true
		}
	}
	return Element{}, false
}

type identity struct {
	id   input.SemanticID
	role string
}

type place struct {
	at   image.Point
	role string
}

// Update shows t, and returns what changed, or false if nothing did.
//
// A node of the semantic tree is another once its text is: a button "Mute"
// that says "Unmute" now. An element goes over to the new node of its role
// in its place, for a reader standing on it not to lose it.
func (m *Mirror) Update(t Tree) (Patch, bool) {
	old := make(map[identity]int, len(m.shown))
	for i, e := range m.shown {
		old[identity{e.ID, e.Role}] = i
	}
	from := make([]int, len(t.Elements))
	taken := make([]bool, len(m.shown))
	for i, e := range t.Elements {
		from[i] = -1
		if j, ok := old[identity{e.ID, e.Role}]; ok && !taken[j] {
			from[i], taken[j] = j, true
		}
	}
	free := map[place]int{}
	for j, e := range m.shown {
		if !taken[j] {
			free[place{e.Bounds.Min, e.Role}] = j
		}
	}
	next := slices.Clone(t.Elements)
	var p Patch
	var order []int
	for i := range next {
		e := &next[i]
		if from[i] < 0 {
			at := place{e.Bounds.Min, e.Role}
			if j, ok := free[at]; ok {
				from[i], taken[j] = j, true
				delete(free, at)
			}
		}
		var c Change
		if j := from[i]; j >= 0 {
			e.Key = m.shown[j].Key
			c = changes(&m.shown[j], e)
		} else {
			m.key++
			e.Key = m.key
			c = changes(nil, e)
		}
		if c != (Change{Key: e.Key}) {
			p.Set = append(p.Set, c)
		}
		order = append(order, e.Key)
	}
	var left []int
	for j, e := range m.shown {
		if taken[j] {
			left = append(left, e.Key)
		} else {
			p.Remove = append(p.Remove, e.Key)
		}
	}
	if !slices.Equal(left, order) {
		p.Order = order
	}
	if t.Focus >= 0 {
		p.Focus = next[t.Focus].Key
	}
	if t.Dialog >= 0 {
		p.Dialog = next[t.Dialog].Key
	}
	p.Editing, p.Editor = t.Editing, t.Editor
	text := m.text
	switch {
	case t.Editing && (!m.last.Editing || t.Editor != m.last.Editor):
		text = t.Text
	case !t.Editing || t.Text != m.text:
		text = ""
	}
	if text != m.text {
		m.text, p.Text = text, &text
	}
	changed := len(p.Remove)+len(p.Set)+len(p.Order) > 0 ||
		p.Focus != m.last.Focus || p.Dialog != m.last.Dialog || p.Text != nil || p.Editing != m.last.Editing || p.Editor != m.last.Editor
	m.shown = next
	m.last = Patch{Focus: p.Focus, Dialog: p.Dialog, Editing: p.Editing, Editor: p.Editor}
	return p, changed
}

// changes is what e has and old, nil for a new element, had not.
func changes(old, e *Element) Change {
	c := Change{Key: e.Key}
	if old == nil {
		old = &Element{}
		c.Role = &e.Role
	}
	if e.Name != old.Name {
		c.Name = &e.Name
	}
	if e.Description != old.Description {
		c.Description = &e.Description
	}
	if e.On != old.On {
		c.On = &e.On
	}
	if e.Disabled != old.Disabled {
		c.Disabled = &e.Disabled
	}
	if e.Click != old.Click {
		c.Click = &e.Click
	}
	if e.Bounds != old.Bounds {
		c.Bounds = &[4]int{e.Bounds.Min.X, e.Bounds.Min.Y, e.Bounds.Dx(), e.Bounds.Dy()}
	}
	return c
}
