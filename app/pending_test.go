// SPDX-License-Identifier: Unlicense OR MIT

package app

import (
	"testing"

	"gioui.org/widget"
)

// still is the driver of a window that nothing is drawn in.
type still struct{ driver }

func (still) SetAnimating(bool) {}

// A driver asks before it blocks for the next event: a window minimized
// was told of it only once it was shown again.
func TestConfigEventIsPending(t *testing.T) {
	w := &Window{driver: still{}}
	w.decorations.Decorations = new(widget.Decorations)
	c := &callbacks{w}
	if c.pending() {
		t.Fatal("an event is pending in a new window")
	}
	c.ProcessEvent(ConfigEvent{Config: Config{Suspended: true}})
	if !c.pending() {
		t.Fatal("the window being hidden is not pending")
	}
	if e, ok := w.nextEvent(); !ok || !e.(ConfigEvent).Config.Suspended {
		t.Fatalf("delivered %v, %t", e, ok)
	}
	if c.pending() {
		t.Fatal("an event delivered is still pending")
	}
}
