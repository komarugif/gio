// SPDX-License-Identifier: Unlicense OR MIT

package text

import (
	"testing"

	"gioui.org/font/gofont"
)

func TestDetachLeavesNothingBehind(t *testing.T) {
	l := NewShaper(NoSystemFonts(), WithCollection(gofont.Regular()))
	params := Parameters{PxPerEm: 16 << 6, MaxWidth: 1000}
	width := func(l *Shaper) (w Glyph) {
		l.LayoutString(params, "detached")
		var gs []Glyph
		for g, ok := l.NextGlyph(); ok; g, ok = l.NextGlyph() {
			gs = append(gs, g)
		}
		l.Shape(gs)
		return gs[len(gs)-1]
	}
	last := width(l)
	moved := l.Detach()
	if l.initialized || l.pathCache.cache.m != nil || l.layoutCache.m != nil || l.shaper.faces != nil {
		t.Error("the shaper detached keeps its fonts or its caches")
	}
	if len(moved.layoutCache.m) != 1 || len(moved.shaper.faces) != 1 {
		t.Error("the shaper made does not have them")
	}
	if got := width(moved); got != last {
		t.Errorf("moved, the text is laid out as %+v, want %+v", got, last)
	}
	if got := width(l); got != last {
		t.Errorf("used again, the shaper lays the text out as %+v, want %+v", got, last)
	}
}
