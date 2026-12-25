// SPDX-License-Identifier: Unlicense OR MIT

package gpu

import (
	"image"
	"image/color"
	"testing"

	"gioui.org/internal/f32"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
)

func BenchmarkEncodeQuadTo(b *testing.B) {
	var data [vertStride * 4]byte
	for i := 0; b.Loop(); i++ {
		v := float32(i)
		encodeQuadTo(data[:], 123,
			f32.Point{X: v, Y: v},
			f32.Point{X: v, Y: v},
			f32.Point{X: v, Y: v},
		)
	}
}

// Nothing is built for a path out of its clip or of the viewport: a long text
// partly in view had the vertices of all its lines made in every frame.
func TestPathOutOfClipHasNoVertices(t *testing.T) {
	built := func(at image.Point, inner image.Rectangle) int {
		var o op.Ops
		defer clip.Rect(inner).Push(&o).Pop()
		defer op.Offset(at).Push(&o).Pop()
		defer clip.Ellipse{Max: image.Pt(20, 20)}.Push(&o).Pop()
		paint.Fill(&o, color.NRGBA{A: 255})
		var d drawOps
		d.pathCache = newOpCache()
		d.reset(image.Pt(100, 100))
		d.collect(&o, image.Pt(100, 100))
		return len(d.vertCache)
	}
	all := image.Rect(-1000, -1000, 1000, 1000)
	if built(image.Pt(10, 10), all) == 0 || built(image.Pt(-10, 95), all) == 0 {
		t.Error("a path in view, or partly in it, has no vertices")
	}
	if n := built(image.Pt(10, 200), all); n != 0 {
		t.Errorf("a path under the viewport has %d bytes of vertices", n)
	}
	if n := built(image.Pt(10, 60), image.Rect(0, 0, 100, 50)); n != 0 {
		t.Errorf("a path out of its clip has %d bytes of vertices", n)
	}
}
