// SPDX-License-Identifier: Unlicense OR MIT

// Package mirror turns the semantic tree of a frame into a flat list of
// controls and texts, for a backend that shows them to accessibility as
// elements of its system, and tells what changed since the last one.
//
// The list is flat because the tree says little by its shape: it follows
// the clips, has no groups or lists, and a control may hold others, which
// no system reads out of a button.
package mirror

import (
	"image"
	"math"
	"strings"

	"gioui.org/io/input"
	"gioui.org/io/semantic"
)

// The roles of elements. The names are ARIA's, but for a text's and those
// of the controls that scroll.
const (
	Text     = ""
	Button   = "button"
	CheckBox = "checkbox"
	Radio    = "radio"
	Switch   = "switch"
	Editor   = "textbox"
	// Back and Forward scroll what lies between them in the list.
	Back    = "back"
	Forward = "forward"
)

// Element is a control or a text.
type Element struct {
	// Key names the element for as long as it is there. Set by Mirror.
	Key  int
	ID   input.SemanticID
	Role string
	// Name is what the element is called, or the text itself.
	Name string
	// Description is what more it says, as the texts in a button that has
	// a name besides. An editor's is what is written in it.
	Description string
	// On is set for a box checked, a switch on, and for the button of what
	// is shown, as a tab's.
	On       bool
	Disabled bool
	// Click is set for what takes clicks.
	Click bool
	// Bounds is the part to be seen, in the units of Options.Scale.
	Bounds image.Rectangle
}

// Tree is what a frame shows, in the order to read it.
type Tree struct {
	Elements []Element
	// Focus is the index of the element with the keyboard focus, -1 for none.
	Focus int
	// Editing tells that an editor has the focus: the system's text input
	// speaks for it, so it is not among the elements. Editor is its name,
	// and Text what is written in it, unless it is masked.
	Editing      bool
	Editor, Text string
	// Dialog is the index of the first element over a scrim, -1 when nothing
	// is covered by one.
	Dialog int
}

// Options are how Flatten sees the window.
type Options struct {
	Viewport image.Rectangle
	// Scale is how many pixels a unit of Element.Bounds is.
	Scale float32
	// Large is how wide and high, in pixels, an area without a name must be
	// to be the scrim of a dialog, or a page over another, and no control.
	Large int
}

// A clickable area without a name is called by the texts in it, unless it
// holds more than a control would: then it is only their background.
const (
	maxTexts   = 4
	maxNameLen = 200
)

type item struct {
	Element
	// order is when the node was drawn; first and last are the range of
	// the nodes in it, in the order walked.
	order, first, last int
	visible            image.Rectangle
	focused            bool
}

type cover struct {
	order, at int
	visible   image.Rectangle
	scrolls   bool
}

type walker struct {
	Options
	states map[input.SemanticID]input.SemanticState
	items  []item
	covers []cover
	count  int
	// under are the texts drawn right under a control, which tells them, and
	// taken the nodes they are of.
	under map[input.SemanticID][]string
	taken map[input.SemanticID]bool
}

// Flatten lists the elements of the tree under root.
func Flatten(root input.SemanticNode, states map[input.SemanticID]input.SemanticState, o Options) Tree {
	w := walker{Options: o, states: states, under: map[input.SemanticID][]string{}, taken: map[input.SemanticID]bool{}}
	if w.Scale <= 0 {
		w.Scale = 1
	}
	// Whatever listens on the whole window is no control.
	w.children(root, false, false)
	return w.tree()
}

// plain reports whether n is no control: a text or an area around others.
func plain(n input.SemanticNode) bool {
	return n.Desc.Class == semantic.Unknown && n.Desc.Gestures == 0
}

func words(s string) string {
	s = strings.TrimSpace(s)
	if s == "…" {
		// What a line cut short ends with.
		return ""
	}
	return s
}

func named(d input.SemanticDesc) (name, description string) {
	name, description = words(d.Label), words(d.Description)
	if name == "" {
		name, description = description, ""
	}
	return name, description
}

// texts appends what n's own texts say, not those of controls in it.
func (w *walker) texts(to []string, n input.SemanticNode) []string {
	for _, c := range n.Children {
		if plain(c) {
			to = w.textsOf(to, c)
		}
	}
	return to
}

// textsOf appends what the text n says, and the texts in it.
func (w *walker) textsOf(to []string, n input.SemanticNode) []string {
	if w.visible(n).Empty() {
		return to
	}
	name, desc := named(n.Desc)
	for _, s := range []string{name, desc} {
		if s != "" && (len(to) == 0 || to[len(to)-1] != s) {
			to = append(to, s)
		}
	}
	return w.texts(to, n)
}

// children lists what is in n.
func (w *walker) children(n input.SemanticNode, told, scrolled bool) {
	for i := range n.Children {
		w.gather(n.Children[:i+1])
	}
	for _, c := range n.Children {
		w.walk(c, told, scrolled)
	}
}

// gather finds the texts of the last of nodes, if it is a control, that were
// drawn before it: a control may be an area laid over its content, for the
// content to reach out of it. They are what comes right before it and lies
// under it. What only happens to be there, as the page under a menu, was drawn
// with other things in between.
func (w *walker) gather(nodes []input.SemanticNode) {
	last := len(nodes) - 1
	n := nodes[last]
	unnamed := n.Desc.Class == semantic.Unknown
	area := w.visible(n)
	if n.Desc.Class == semantic.Editor || unnamed && n.Desc.Gestures != input.ClickGesture || !w.states[n.ID].Opaque || area.Empty() {
		return
	}
	var found []input.SemanticNode
	for i := last - 1; i >= 0; i-- {
		c := nodes[i]
		v := w.visible(c)
		if v.Empty() {
			continue
		}
		if !v.Min.Add(v.Max).Div(2).In(area) {
			break
		}
		if plain(c) && !w.taken[c.ID] {
			found = append(found, c)
		} else if unnamed {
			// It lies over controls or their texts, and is none itself.
			return
		}
	}
	var texts []string
	for i := len(found) - 1; i >= 0; i-- {
		texts = w.textsOf(texts, found[i])
	}
	if unnamed && (words(n.Desc.Label) != "" || !fits(texts)) {
		return
	}
	w.under[n.ID] = texts
	for _, c := range found {
		w.taken[c.ID] = true
	}
}

// fits reports whether texts can be the name of a control without one.
func fits(texts []string) bool {
	return len(texts) > 0 && len(texts) <= maxTexts && len(strings.Join(texts, ", ")) <= maxNameLen
}

func (w *walker) visible(n input.SemanticNode) image.Rectangle {
	return w.states[n.ID].Visible.Intersect(w.Viewport)
}

// walk lists n and what is in it. told is set inside a control that tells
// the texts in it, and scrolled inside what scrolls.
func (w *walker) walk(n input.SemanticNode, told, scrolled bool) {
	w.count++
	at := w.count
	st, visible := w.states[n.ID], w.visible(n)
	if visible.Empty() {
		return
	}
	// What its control tells is not told again, but there may be controls in it.
	told = told || w.taken[n.ID]
	d := n.Desc
	name, desc := named(d)
	click := d.Gestures&input.ClickGesture != 0
	scrolls := d.Gestures&input.ScrollGesture != 0 && st.Opaque && d.Class != semantic.Editor
	from := len(w.items)
	add := func(role string) {
		w.items = append(w.items, item{
			Element: Element{
				ID: n.ID, Role: role, Name: name, Description: desc,
				On: d.Selected, Disabled: d.Disabled, Click: click,
				Bounds: w.scaled(visible),
			},
			order: st.Order, first: at, visible: visible, focused: st.Focused,
		})
	}
	switch {
	case d.Class == semantic.Editor:
		// named would call an editor without a label by what is written in it.
		name, desc = words(d.Label), d.Description
		add(Editor)
		told = true
	case d.Class != semantic.Unknown:
		var more []string
		if desc != "" {
			more = append(more, desc)
		}
		for _, s := range w.texts(w.under[n.ID], n) {
			if name == "" {
				name = s
			} else if !strings.Contains(name, s) {
				more = append(more, s)
			}
		}
		desc = strings.Join(more, ", ")
		add(roles[d.Class])
		told = true
	case name != "":
		// A text that takes clicks is a text still: a message's is
		// selected by them.
		if !told || click {
			add(Text)
		}
		if click {
			told = false
		}
	case st.Opaque && !scrolled && visible.Dx() >= w.Large && visible.Dy() >= w.Large:
		w.covers = append(w.covers, cover{order: st.Order, at: at, visible: visible, scrolls: scrolls})
	case click && !scrolls:
		if texts := w.texts(w.under[n.ID], n); fits(texts) {
			name = strings.Join(texts, ", ")
			add(Button)
			told = true
		}
	}
	back, forward := false, false
	if scrolls {
		back = st.ScrollX.Min < 0 || st.ScrollY.Min < 0
		forward = st.ScrollX.Max > 0 || st.ScrollY.Max > 0
		name, desc, click = "", "", true
		d.Selected, d.Disabled, st.Focused = false, false, false
	}
	if back {
		add(Back)
	}
	w.children(n, told, scrolled || scrolls)
	if forward {
		add(Forward)
	}
	for i := range w.items[from:] {
		if it := &w.items[from+i]; it.first == at {
			it.last = w.count
		}
	}
}

var roles = [...]string{
	semantic.Button:      Button,
	semantic.CheckBox:    CheckBox,
	semantic.RadioButton: Radio,
	semantic.Switch:      Switch,
}

func (w *walker) scaled(r image.Rectangle) image.Rectangle {
	s := func(v int) int { return int(math.Round(float64(v) / float64(w.Scale))) }
	return image.Rect(s(r.Min.X), s(r.Min.Y), s(r.Max.X), s(r.Max.Y))
}

// tree leaves out what is covered: what was drawn before an area that takes
// the pointer, within it. That is what a scrim does to the page under a
// dialog, which no one can see well or click.
func (w *walker) tree() Tree {
	t := Tree{Focus: -1, Dialog: -1}
	scrim := -1
	hidden := make([]bool, len(w.items))
	for _, c := range w.covers {
		for i, it := range w.items {
			around := it.first < c.at && c.at <= it.last
			if it.order < c.order && !around && it.visible.In(c.visible) {
				hidden[i] = true
				if !c.scrolls {
					scrim = max(scrim, c.order)
				}
			}
		}
	}
	for i, it := range w.items {
		if hidden[i] {
			continue
		}
		if it.focused && it.Role == Editor {
			t.Editing, t.Editor, t.Text = true, it.Name, it.Description
			continue
		}
		if it.focused {
			t.Focus = len(t.Elements)
		}
		if scrim >= 0 && t.Dialog < 0 && it.order > scrim {
			t.Dialog = len(t.Elements)
		}
		t.Elements = append(t.Elements, it.Element)
	}
	return t
}
