// SPDX-License-Identifier: Unlicense OR MIT

package app

import "image"

// wlToplevel buffers the last xdg_toplevel.configure until the accompanying
// xdg_surface.configure. All sizes here are in surface-local coordinates.
type wlToplevel struct {
	pending   bool
	mode      WindowMode
	suspended bool
	size      image.Point
	// A zero-size configure leaves the restored size up to the client.
	windowed image.Point
	// An explicit Size while leaving an expanded mode overrides the hint.
	requested image.Point
}

func (t *wlToplevel) stage(size image.Point, maximized, fullscreen, suspended bool) {
	t.pending = true
	t.size, t.suspended = size, suspended
	switch {
	case fullscreen:
		t.mode = Fullscreen
	case maximized:
		t.mode = Maximized
	default:
		t.mode = Windowed
	}
}

// Do not predict the new mode when sending a request. The compositor can
// change it through its own title bar, or decline the request altogether.
func (t *wlToplevel) apply(c *Config, current image.Point) image.Point {
	if !t.pending {
		return current
	}
	t.pending = false
	if c.Mode == Windowed && t.mode != Windowed && current != (image.Point{}) {
		t.windowed = current
	}
	size := t.size
	if t.mode == Windowed && (c.Mode == Fullscreen || c.Mode == Maximized) {
		if t.requested != (image.Point{}) {
			size = t.requested
		} else if size.X == 0 || size.Y == 0 {
			size = t.windowed
		}
		t.requested = image.Point{}
	}
	// xdg-shell has no minimized flag. Keep the local state until the
	// surface re-enters an output or the compositor resumes it.
	if c.Mode != Minimized || (c.Suspended && !t.suspended) {
		c.Mode = t.mode
	}
	c.Suspended = t.suspended
	if size.X == 0 || size.Y == 0 {
		return current
	}
	return size
}
