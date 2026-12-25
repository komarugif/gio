// SPDX-License-Identifier: Unlicense OR MIT

//go:build ((linux && !android) || freebsd) && !nowayland

package app

import (
	"os"
	"testing"
)

// A display destroyed leaves nothing in the callbackMap: what stays there
// keeps the display's window, and all the program shows in it, for good.
// It needs a compositor, and opens no window.
func TestWaylandDisplayLeavesNoCallbacks(t *testing.T) {
	if os.Getenv("WAYLAND_DISPLAY") == "" {
		t.Skip("no Wayland compositor")
	}
	kept := func() (n int) {
		callbackMap.Range(func(_, _ any) bool { n++; return true })
		return n
	}
	before := kept()
	for range 3 {
		d, err := newWLDisplay()
		if err != nil {
			t.Fatal(err)
		}
		d.destroy()
	}
	if n := kept() - before; n != 0 {
		t.Errorf("%d callbacks left by three displays", n)
	}
}
