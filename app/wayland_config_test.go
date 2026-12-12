// SPDX-License-Identifier: Unlicense OR MIT

package app

import (
	"image"
	"testing"
)

// A server-side title bar changes the mode without any Gio Option call.
// Only the final configure of a batch determines the mode and size.
func TestWaylandServerMaximizeAndRestore(t *testing.T) {
	var top wlToplevel
	var c Config
	initial, large := image.Pt(698, 788), image.Pt(1920, 1080)
	top.stage(initial, false, false, false)
	top.stage(large, true, false, false)
	if c.Mode != Windowed {
		t.Fatal("mode changed before the surface configure")
	}
	size := top.apply(&c, initial)
	if size != large || c.Mode != Maximized {
		t.Fatalf("system maximize: %v, %v", size, c.Mode)
	}
	// A decoration-only configure cannot acknowledge an unmaximize.
	if top.apply(&c, size) != large || c.Mode != Maximized {
		t.Fatal("lost maximized mode")
	}
	top.stage(image.Point{}, false, false, false)
	if size = top.apply(&c, size); size != initial || c.Mode != Windowed {
		t.Fatalf("restore without size hint: %v, %v", size, c.Mode)
	}
}

func TestWaylandFullscreenOverMaximized(t *testing.T) {
	var top wlToplevel
	var c Config
	normal, large, full := image.Pt(650, 560), image.Pt(1920, 1040), image.Pt(1920, 1080)
	top.stage(large, true, false, false)
	size := top.apply(&c, normal)
	top.stage(full, true, true, false)
	if size = top.apply(&c, size); size != full || c.Mode != Fullscreen {
		t.Fatal("fullscreen did not take precedence")
	}
	compact := image.Pt(420, 760)
	top.requested = compact
	top.stage(large, true, false, false)
	if size = top.apply(&c, size); size != large || c.Mode != Maximized {
		t.Fatal("resized a still-maximized surface")
	}
	top.stage(normal, false, false, false)
	if size = top.apply(&c, size); size != compact || c.Mode != Windowed {
		t.Fatalf("compact restore: %v, %v", size, c.Mode)
	}
	top.stage(normal, false, false, false)
	if size = top.apply(&c, size); size != normal {
		t.Fatal("stale client size overrode later resize")
	}
}

func TestWaylandMinimizedUntilResumed(t *testing.T) {
	var top wlToplevel
	c := Config{Mode: Minimized}
	size := image.Pt(620, 520)
	top.stage(size, true, false, true)
	top.apply(&c, size)
	if !c.Suspended || c.Mode != Minimized {
		t.Fatal("a suspended configure brought the window back")
	}
	top.stage(size, true, false, false)
	top.apply(&c, size)
	if c.Suspended || c.Mode != Maximized {
		t.Fatal("lost the restored compositor mode")
	}
}
