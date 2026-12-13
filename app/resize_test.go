// SPDX-License-Identifier: Unlicense OR MIT

package app

import (
	"image"
	"testing"

	"gioui.org/op"
)

type resizeContext struct {
	lostContext
	refreshes int
}

func (c *resizeContext) Refresh() error { c.refreshes++; return nil }
func (c *resizeContext) Present() error { return nil }

// On Wayland a programmatic Size can first reach the renderer in an
// animation frame, without a corresponding compositor configure event.
func TestResizeOnAnimationFrame(t *testing.T) {
	ctx := new(resizeContext)
	w := Window{ctx: ctx, gpu: nopGPU{}}
	draw := func(size image.Point, sync bool, want int) {
		t.Helper()
		if err := w.validateAndProcess(size, sync, new(op.Ops), nil); err != nil {
			t.Fatal(err)
		}
		if ctx.refreshes != want {
			t.Fatalf("size %v, sync %t: got %d surface refreshes, want %d", size, sync, ctx.refreshes, want)
		}
	}
	large, small := image.Pt(698, 788), image.Pt(420, 760)
	draw(large, true, 1)
	draw(small, false, 2)
	draw(small, false, 2)
	draw(small, true, 3)
	draw(large, false, 4)
}
