// SPDX-License-Identifier: Unlicense OR MIT

package rendertest

import (
	"image"
	"image/color"
	"math"
	"runtime"
	"testing"

	"golang.org/x/image/colornames"

	"gioui.org/internal/f32"
	"gioui.org/internal/f32color"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
)

func TestTransformMacro(t *testing.T) {
	// testcase resulting from original bug when rendering layout.Stacked

	// Build clip-path.
	c := constSqPath()

	run(t, func(o *op.Ops) {
		// render the first Stacked item
		m1 := op.Record(o)
		dr := image.Rect(0, 0, 128, 50)
		paint.FillShape(o, black, clip.Rect(dr).Op())
		c1 := m1.Stop()

		// Render the second stacked item
		m2 := op.Record(o)
		paint.ColorOp{Color: red}.Add(o)
		// Simulate a draw text call
		t := op.Offset(image.Pt(0, 10)).Push(o)

		// Apply the clip-path.
		cl := c.Push(o)

		paint.PaintOp{}.Add(o)
		cl.Pop()
		t.Pop()

		c2 := m2.Stop()

		// Call each of them in a transform
		t = op.Offset(image.Pt(0, 0)).Push(o)
		c1.Add(o)
		t.Pop()
		t = op.Offset(image.Pt(0, 0)).Push(o)
		c2.Add(o)
		t.Pop()
	}, func(r result) {
		r.expect(5, 15, colornames.Red)
		r.expect(15, 15, colornames.Black)
		r.expect(11, 51, transparent)
	})
}

func TestRepeatedPaintsZ(t *testing.T) {
	run(t, func(o *op.Ops) {
		// Draw a rectangle
		paint.FillShape(o, black, clip.Rect(image.Rect(0, 0, 128, 50)).Op())

		builder := clip.Path{}
		builder.Begin(o)
		builder.Move(f32.Pt(0, 0))
		builder.Line(f32.Pt(10, 0))
		builder.Line(f32.Pt(0, 10))
		builder.Line(f32.Pt(-10, 0))
		builder.Line(f32.Pt(0, -10))
		p := builder.End()
		defer clip.Outline{
			Path: p,
		}.Op().Push(o).Pop()
		paint.Fill(o, red)
	}, func(r result) {
		r.expect(5, 5, colornames.Red)
		r.expect(11, 15, colornames.Black)
		r.expect(11, 51, transparent)
	})
}

func TestNoClipFromPaint(t *testing.T) {
	// ensure that a paint operation does not pollute the state
	// by leaving any clip paths in place.
	run(t, func(o *op.Ops) {
		a := f32.AffineId().Rotate(f32.Pt(20, 20), math.Pi/4)
		defer op.Affine(a).Push(o).Pop()
		paint.FillShape(o, red, clip.Rect(image.Rect(10, 10, 30, 30)).Op())
		a = f32.AffineId().Rotate(f32.Pt(20, 20), -math.Pi/4)
		defer op.Affine(a).Push(o).Pop()

		paint.FillShape(o, black, clip.Rect(image.Rect(0, 0, 50, 50)).Op())
	}, func(r result) {
		r.expect(1, 1, colornames.Black)
		r.expect(20, 20, colornames.Black)
		r.expect(49, 49, colornames.Black)
		r.expect(51, 51, transparent)
	})
}

func TestDeferredPaint(t *testing.T) {
	run(t, func(o *op.Ops) {
		cl := clip.Rect(image.Rect(0, 0, 80, 80)).Op().Push(o)
		paint.ColorOp{Color: color.NRGBA{A: 0x60, G: 0xff}}.Add(o)
		paint.PaintOp{}.Add(o)
		cl.Pop()

		t := op.Affine(f32.AffineId().Offset(f32.Pt(20, 20))).Push(o)
		m := op.Record(o)
		cl2 := clip.Rect(image.Rect(0, 0, 80, 80)).Op().Push(o)
		paint.ColorOp{Color: color.NRGBA{A: 0x60, R: 0xff, G: 0xff}}.Add(o)
		paint.PaintOp{}.Add(o)
		cl2.Pop()
		paintMacro := m.Stop()
		op.Defer(o, paintMacro)
		t.Pop()

		defer op.Affine(f32.AffineId().Offset(f32.Pt(10, 10))).Push(o).Pop()
		defer clip.Rect(image.Rect(0, 0, 80, 80)).Op().Push(o).Pop()
		paint.ColorOp{Color: color.NRGBA{A: 0x60, B: 0xff}}.Add(o)
		paint.PaintOp{}.Add(o)
	}, nil)
}

func constSqPath() clip.Op {
	innerOps := new(op.Ops)
	builder := clip.Path{}
	builder.Begin(innerOps)
	builder.Move(f32.Pt(0, 0))
	builder.Line(f32.Pt(10, 0))
	builder.Line(f32.Pt(0, 10))
	builder.Line(f32.Pt(-10, 0))
	builder.Line(f32.Pt(0, -10))
	p := builder.End()
	return clip.Outline{Path: p}.Op()
}

func constSqCirc() clip.Op {
	innerOps := new(op.Ops)
	return clip.RRect{
		Rect: image.Rect(0, 0, 40, 40),
		NW:   20, NE: 20, SW: 20, SE: 20,
	}.Op(innerOps)
}

func drawChild(ops *op.Ops, text clip.Op) op.CallOp {
	r1 := op.Record(ops)
	cl := text.Push(ops)
	paint.PaintOp{}.Add(ops)
	cl.Pop()
	return r1.Stop()
}

func TestReuseStencil(t *testing.T) {
	txt := constSqPath()
	run(t, func(ops *op.Ops) {
		c1 := drawChild(ops, txt)
		c2 := drawChild(ops, txt)

		// lay out the children
		c1.Add(ops)

		defer op.Offset(image.Pt(0, 50)).Push(ops).Pop()
		c2.Add(ops)
	}, func(r result) {
		r.expect(5, 5, colornames.Black)
		r.expect(5, 55, colornames.Black)
	})
}

func TestBuildOffscreen(t *testing.T) {
	// Check that something we in one frame build outside the screen
	// still is rendered correctly if moved into the screen in a later
	// frame.

	txt := constSqCirc()
	draw := func(off int, o *op.Ops) {
		defer op.Offset(image.Pt(0, off)).Push(o).Pop()
		defer txt.Push(o).Pop()
		paint.PaintOp{}.Add(o)
	}

	multiRun(t,
		frame(
			func(ops *op.Ops) {
				draw(-100, ops)
			}, func(r result) {
				r.expect(5, 5, transparent)
				r.expect(20, 20, transparent)
			}),
		frame(
			func(ops *op.Ops) {
				draw(0, ops)
			}, func(r result) {
				r.expect(2, 2, transparent)
				r.expect(20, 20, colornames.Black)
				r.expect(38, 38, transparent)
			}))
}

// TestPathKeptOverFrames draws a path of ops kept over frames, which goes
// from the shared buffer of its first frame to a buffer of its own in the
// next, after a path recorded anew in every frame. Its first frame is the
// one the shared buffer shrinks in, after a first frame that needed a
// large one.
func TestPathKeptOverFrames(t *testing.T) {
	sz := image.Point{X: 128, Y: 128}
	w := newWindow(t, sz.X, sz.Y)
	defer w.Release()
	kept := new(op.Ops)
	m := op.Record(kept)
	rr := clip.RRect{Rect: image.Rect(64, 64, 120, 120), SE: 16, SW: 16, NW: 16, NE: 16}
	paint.FillShape(kept, red, rr.Op(kept))
	call := m.Stop()
	ops := new(op.Ops)
	// The shared buffer may shrink in every 600th frame (sharedVertsFrames),
	// to the most the 600 frames before needed: the 1200th is the first
	// after the large first frame.
	const shrinks = 1199
	for i := range shrinks + 4 {
		ops.Reset()
		x := 8 + i%8*8
		paint.FillShape(ops, black, clip.Ellipse(image.Rect(x, 8, x+40, 48)).Op(ops))
		if i == 0 {
			for j := range 1000 {
				x, y := j%50, 64+j/50
				paint.FillShape(ops, black, clip.Ellipse(image.Rect(x, y, x+8, y+8)).Op(ops))
			}
		}
		if i > shrinks {
			// New vertices where the kept path's were in the frame before,
			// for it not to be drawn from what the GPU's buffer kept.
			paint.FillShape(ops, black, clip.Ellipse(image.Rect(4, 80, 44, 120)).Op(ops))
		}
		if i >= shrinks {
			call.Add(ops)
		}
		if err := w.Frame(ops); err != nil {
			t.Fatalf("frame %d: %v", i, err)
		}
		if i > 2 && i < shrinks-2 {
			continue
		}
		img := image.NewRGBA(image.Rectangle{Max: sz})
		if err := w.Screenshot(img); err != nil {
			t.Fatalf("frame %d: %v", i, err)
		}
		r := result{t: t, img: img}
		r.expect(x+20, 28, colornames.Black)
		r.expect(x+2, 10, transparent)
		r.expect(66, 66, transparent)
		if i < shrinks {
			r.expect(92, 92, transparent)
			continue
		}
		r.expect(92, 92, colornames.Red)
		r.expect(66, 92, colornames.Red)
	}
}

// TestLargeFramesNowAndThen draws frames of new paths with a large one
// every 100 frames, as scrolling makes: the shared buffer of paths and the
// vertices behind it keep their size between them, instead of shrinking
// and growing anew in copies after each.
func TestLargeFramesNowAndThen(t *testing.T) {
	w := newWindow(t, 128, 128)
	defer w.Release()
	ops := new(op.Ops)
	frame := func(i int) {
		ops.Reset()
		n := 100
		if i%100 == 0 {
			n = 2000
		}
		for j := range n {
			x, y := j%16*8, j/16*4%128
			paint.FillShape(ops, black, clip.RRect{Rect: image.Rect(x, y, x+7, y+3), NE: 1, NW: 1, SE: 1, SW: 1}.Op(ops))
		}
		if err := w.Frame(ops); err != nil {
			t.Fatalf("frame %d: %v", i, err)
		}
	}
	for i := range 200 {
		frame(i)
	}
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	const frames = 400
	for i := range frames {
		frame(200 + i)
	}
	runtime.ReadMemStats(&after)
	// The ops and the frame make a few kB of their own.
	if perFrame := (after.TotalAlloc - before.TotalAlloc) / frames; perFrame > 32<<10 {
		t.Errorf("%d bytes allocated a frame", perFrame)
	}
}

func TestNegativeOverlaps(t *testing.T) {
	t.Skip("test broken; see issue 479")

	run(t, func(ops *op.Ops) {
		defer clip.RRect{Rect: image.Rect(50, 50, 100, 100)}.Push(ops).Pop()
		clip.Rect(image.Rect(0, 120, 100, 122)).Push(ops).Pop()
		paint.PaintOp{}.Add(ops)
	}, func(r result) {
		r.expect(60, 60, transparent)
		r.expect(60, 110, transparent)
		r.expect(60, 120, transparent)
		r.expect(60, 122, transparent)
	})
}

func TestDepthOverlap(t *testing.T) {
	run(t, func(ops *op.Ops) {
		paint.FillShape(ops, red, clip.Rect{Max: image.Pt(128, 64)}.Op())
		paint.FillShape(ops, green, clip.Rect{Max: image.Pt(64, 128)}.Op())
	}, func(r result) {
		r.expect(96, 32, colornames.Red)
		r.expect(32, 96, colornames.Green)
		r.expect(32, 32, colornames.Green)
	})
}

type Gradient struct {
	From, To color.NRGBA
}

var gradients = []Gradient{
	{From: color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: 0xFF}, To: color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF}},
	{From: color.NRGBA{R: 0x19, G: 0xFF, B: 0x19, A: 0xFF}, To: color.NRGBA{R: 0xFF, G: 0x19, B: 0x19, A: 0xFF}},
	{From: color.NRGBA{R: 0xFF, G: 0x19, B: 0x19, A: 0xFF}, To: color.NRGBA{R: 0x19, G: 0x19, B: 0xFF, A: 0xFF}},
	{From: color.NRGBA{R: 0x19, G: 0x19, B: 0xFF, A: 0xFF}, To: color.NRGBA{R: 0x19, G: 0xFF, B: 0x19, A: 0xFF}},
	{From: color.NRGBA{R: 0x19, G: 0xFF, B: 0xFF, A: 0xFF}, To: color.NRGBA{R: 0xFF, G: 0x19, B: 0x19, A: 0xFF}},
	{From: color.NRGBA{R: 0xFF, G: 0xFF, B: 0x19, A: 0xFF}, To: color.NRGBA{R: 0x19, G: 0x19, B: 0xFF, A: 0xFF}},
}

func TestLinearGradient(t *testing.T) {
	t.Skip("linear gradients don't support transformations")

	const gradienth = 8
	// 0.5 offset from ends to ensure that the center of the pixel
	// aligns with gradient from and to colors.
	pixelAligned := f32.Rect(0.5, 0, 127.5, gradienth)
	samples := []int{0, 12, 32, 64, 96, 115, 127}

	run(t, func(ops *op.Ops) {
		gr := f32.Rect(0, 0, 128, gradienth)
		for _, g := range gradients {
			paint.LinearGradientOp{
				Stop1:  f32.Pt(gr.Min.X, gr.Min.Y),
				Color1: g.From,
				Stop2:  f32.Pt(gr.Max.X, gr.Min.Y),
				Color2: g.To,
			}.Add(ops)
			cl := clip.RRect{Rect: gr.Round()}.Push(ops)
			t1 := op.Affine(f32.AffineId().Offset(pixelAligned.Min)).Push(ops)
			t2 := scale(pixelAligned.Dx()/128, 1).Push(ops)
			paint.PaintOp{}.Add(ops)
			t2.Pop()
			t1.Pop()
			cl.Pop()
			gr = gr.Add(f32.Pt(0, gradienth))
		}
	}, func(r result) {
		gr := pixelAligned
		for _, g := range gradients {
			from := f32color.LinearFromSRGB(g.From)
			to := f32color.LinearFromSRGB(g.To)
			for _, p := range samples {
				exp := lerp(from, to, float32(p)/float32(r.img.Bounds().Dx()-1))
				r.expect(p, int(gr.Min.Y+gradienth/2), f32color.NRGBAToRGBA(exp.SRGB()))
			}
			gr = gr.Add(f32.Pt(0, gradienth))
		}
	})
}

func TestLinearGradientAngled(t *testing.T) {
	run(t, func(ops *op.Ops) {
		paint.LinearGradientOp{
			Stop1:  f32.Pt(64, 64),
			Color1: black,
			Stop2:  f32.Pt(0, 0),
			Color2: red,
		}.Add(ops)
		cl := clip.Rect(image.Rect(0, 0, 64, 64)).Push(ops)
		paint.PaintOp{}.Add(ops)
		cl.Pop()

		paint.LinearGradientOp{
			Stop1:  f32.Pt(64, 64),
			Color1: white,
			Stop2:  f32.Pt(128, 0),
			Color2: green,
		}.Add(ops)
		cl = clip.Rect(image.Rect(64, 0, 128, 64)).Push(ops)
		paint.PaintOp{}.Add(ops)
		cl.Pop()

		paint.LinearGradientOp{
			Stop1:  f32.Pt(64, 64),
			Color1: black,
			Stop2:  f32.Pt(128, 128),
			Color2: blue,
		}.Add(ops)
		cl = clip.Rect(image.Rect(64, 64, 128, 128)).Push(ops)
		paint.PaintOp{}.Add(ops)
		cl.Pop()

		paint.LinearGradientOp{
			Stop1:  f32.Pt(64, 64),
			Color1: white,
			Stop2:  f32.Pt(0, 128),
			Color2: magenta,
		}.Add(ops)
		cl = clip.Rect(image.Rect(0, 64, 64, 128)).Push(ops)
		paint.PaintOp{}.Add(ops)
		cl.Pop()
	}, nil)
}

func TestZeroImage(t *testing.T) {
	ops := new(op.Ops)
	w := newWindow(t, 10, 10)
	paint.ImageOp{}.Add(ops)
	paint.PaintOp{}.Add(ops)
	if err := w.Frame(ops); err != nil {
		t.Error(err)
	}
}

func TestImageRGBA(t *testing.T) {
	run(t, func(o *op.Ops) {
		w := newWindow(t, 10, 10)

		im := image.NewRGBA(image.Rect(0, 0, 5, 5))
		im.Set(3, 3, colornames.Red)
		im.Set(4, 3, colornames.Red)
		im.Set(3, 4, colornames.Red)
		im.Set(4, 4, colornames.Red)
		im = im.SubImage(image.Rect(2, 2, 5, 5)).(*image.RGBA)
		paint.NewImageOp(im).Add(o)
		paint.PaintOp{}.Add(o)
		if err := w.Frame(o); err != nil {
			t.Error(err)
		}
	}, func(r result) {
		r.expect(1, 1, colornames.Red)
		r.expect(2, 1, colornames.Red)
		r.expect(1, 2, colornames.Red)
		r.expect(2, 2, colornames.Red)
	})
}

func TestImageRGBA_ScaleLinear(t *testing.T) {
	run(t, func(o *op.Ops) {
		w := newWindow(t, 128, 128)
		defer clip.Rect{Max: image.Pt(128, 128)}.Push(o).Pop()
		op.Affine(f32.AffineId().Scale(f32.Point{}, f32.Pt(64, 64))).Add(o)

		im := image.NewRGBA(image.Rect(0, 0, 2, 2))
		im.Set(0, 0, colornames.Red)
		im.Set(1, 0, colornames.Green)
		im.Set(0, 1, colornames.White)
		im.Set(1, 1, colornames.Black)

		op := paint.NewImageOp(im)
		op.Filter = paint.FilterLinear
		op.Add(o)

		paint.PaintOp{}.Add(o)

		if err := w.Frame(o); err != nil {
			t.Error(err)
		}
	}, func(r result) {
		r.expect(0, 0, colornames.Red)
		r.expect(8, 8, colornames.Red)

		// TODO: this currently seems to do srgb scaling
		// instead of linear rgb scaling,
		r.expect(64-4, 0, color.RGBA{R: 197, G: 87, B: 0, A: 255})
		r.expect(64+4, 0, color.RGBA{R: 175, G: 98, B: 0, A: 255})

		r.expect(127, 0, colornames.Green)
		r.expect(127-8, 8, colornames.Green)
	})
}

func TestImageRGBA_ScaleNearest(t *testing.T) {
	run(t, func(o *op.Ops) {
		w := newWindow(t, 128, 128)
		op.Affine(f32.AffineId().Scale(f32.Point{}, f32.Pt(64, 64))).Add(o)

		im := image.NewRGBA(image.Rect(0, 0, 2, 2))
		im.Set(0, 0, colornames.Red)
		im.Set(1, 0, colornames.Green)
		im.Set(0, 1, colornames.White)
		im.Set(1, 1, colornames.Black)

		op := paint.NewImageOp(im)
		op.Filter = paint.FilterNearest
		op.Add(o)

		paint.PaintOp{}.Add(o)

		if err := w.Frame(o); err != nil {
			t.Error(err)
		}
	}, func(r result) {
		r.expect(0, 0, colornames.Red)
		r.expect(8, 8, colornames.Red)

		r.expect(64-4, 0, colornames.Red)
		r.expect(64+4, 0, colornames.Green)

		r.expect(127, 0, colornames.Green)
		r.expect(127-8, 8, colornames.Green)
	})
}

func TestGapsInPath(t *testing.T) {
	ops := new(op.Ops)
	var p clip.Path
	p.Begin(ops)
	// Unclosed square 1
	p.MoveTo(f32.Point{X: 10})
	p.LineTo(f32.Point{X: 40})
	p.LineTo(f32.Point{X: 40, Y: 30})
	p.LineTo(f32.Point{X: 10, Y: 30})

	// Unclosed square 2
	p.MoveTo(f32.Point{X: 50})
	p.LineTo(f32.Point{X: 80})
	p.LineTo(f32.Point{X: 80, Y: 30})
	p.LineTo(f32.Point{X: 50, Y: 30})

	spec := p.End()

	t.Run("Stroke", func(t *testing.T) {
		run(t,
			func(ops *op.Ops) {
				stack := clip.Stroke{
					Path:  spec,
					Width: 2,
				}.Op().Push(ops)
				paint.ColorOp{Color: color.NRGBA{R: 255, A: 255}}.Add(ops)
				paint.PaintOp{}.Add(ops)
				stack.Pop()
			},
			func(r result) {
				r.expect(10, 20, color.RGBA{})
				r.expect(50, 20, color.RGBA{})
			},
		)
	})

	t.Run("Outline", func(t *testing.T) {
		run(t,
			func(ops *op.Ops) {
				stack := clip.Outline{Path: spec}.Op().Push(ops)
				paint.ColorOp{Color: color.NRGBA{R: 255, A: 255}}.Add(ops)
				paint.PaintOp{}.Add(ops)
				stack.Pop()
			},
			func(r result) {
				r.expect(10, 20, colornames.Red)
				r.expect(20, 20, colornames.Red)
				r.expect(50, 20, colornames.Red)
				r.expect(60, 20, colornames.Red)
			},
		)
	})
}

func TestOpacity(t *testing.T) {
	run(t, func(ops *op.Ops) {
		opc1 := paint.PushOpacity(ops, .3)
		// Fill screen to exercise the glClear optimization.
		paint.FillShape(ops, color.NRGBA{R: 255, A: 255}, clip.Rect{Max: image.Pt(1024, 1024)}.Op())
		opc2 := paint.PushOpacity(ops, .6)
		paint.FillShape(ops, color.NRGBA{G: 255, A: 255}, clip.Rect{Min: image.Pt(20, 10), Max: image.Pt(64, 128)}.Op())
		opc2.Pop()
		opc1.Pop()
		opc3 := paint.PushOpacity(ops, .6)
		paint.FillShape(ops, color.NRGBA{B: 255, A: 255}, clip.Ellipse(image.Rectangle{Min: image.Pt(20+20, 10), Max: image.Pt(50+64, 128)}).Op(ops))
		opc3.Pop()
	}, nil)
}

// lerp calculates linear interpolation with color b and p.
func lerp(a, b f32color.RGBA, p float32) f32color.RGBA {
	return f32color.RGBA{
		R: a.R*(1-p) + b.R*p,
		G: a.G*(1-p) + b.G*p,
		B: a.B*(1-p) + b.B*p,
		A: a.A*(1-p) + b.A*p,
	}
}

func TestBlur(t *testing.T) {
	red, blue := color.NRGBA{R: 255, A: 255}, color.NRGBA{B: 255, A: 255}
	halves := func(ops *op.Ops, r image.Rectangle) {
		paint.FillShape(ops, red, clip.Rect{Min: r.Min, Max: image.Pt(64, r.Max.Y)}.Op())
		paint.FillShape(ops, blue, clip.Rect{Min: image.Pt(64, r.Min.Y), Max: r.Max}.Op())
	}
	run(t, func(ops *op.Ops) {
		halves(ops, image.Rect(0, 0, 128, 128))
		// The blurred copy shows through a rounded rectangle only.
		defer clip.UniformRRect(image.Rect(32, 32, 96, 96), 16).Push(ops).Pop()
		blur := paint.PushBlur(ops, 8)
		halves(ops, image.Rect(0, 16, 128, 112))
		blur.Pop()
	}, func(r result) {
		// Outside the clip and in its corners: the sharp halves.
		r.expect(20, 64, colornames.Red)
		r.expect(100, 64, colornames.Blue)
		r.expect(33, 33, colornames.Red)
		r.expect(94, 94, colornames.Blue)
		// Inside, far from the edge: the colors as they are.
		r.expect(36, 64, colornames.Red)
		r.expect(92, 64, colornames.Blue)
		// Across the edge, a gradient instead of a step.
		for _, x := range []int{61, 66} {
			c := r.img.RGBAAt(x, 64)
			if c.R < 40 || c.B < 40 {
				t.Errorf("at (%d, 64) got %v, want red and blue mixed", x, c)
			}
		}
	})
}

func TestMask(t *testing.T) {
	white := color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	blue := color.NRGBA{B: 255, A: 255}
	run(t, func(ops *op.Ops) {
		paint.FillShape(ops, white, clip.Rect{Max: image.Pt(128, 128)}.Op())
		// Outside a layer, a mask does nothing.
		m := paint.PushMask(ops)
		paint.FillShape(ops, color.NRGBA{}, clip.Rect{Max: image.Pt(128, 128)}.Op())
		m.Pop()
		layer := paint.PushOpacity(ops, 1)
		paint.FillShape(ops, blue, clip.Rect{Max: image.Pt(128, 128)}.Op())
		m = paint.PushMask(ops)
		// The top half fades in from the left, the brush's color unused.
		paint.LinearGradientOp{
			Stop1:  f32.Pt(0, 0),
			Color1: color.NRGBA{R: 255},
			Stop2:  f32.Pt(64, 0),
			Color2: color.NRGBA{R: 255, A: 255},
		}.Add(ops)
		func() {
			defer clip.Rect{Max: image.Pt(64, 64)}.Push(ops).Pop()
			paint.PaintOp{}.Add(ops)
		}()
		// A clear circle in the bottom half leaves the corners of its bounds.
		paint.FillShape(ops, color.NRGBA{}, clip.Ellipse{Min: image.Pt(64, 64), Max: image.Pt(128, 128)}.Op(ops))
		m.Pop()
		// Drawn after the mask, unmasked.
		paint.FillShape(ops, blue, clip.Rect{Min: image.Pt(0, 112), Max: image.Pt(16, 128)}.Op())
		layer.Pop()
	}, func(r result) {
		r.expect(0, 0, colornames.White)
		r.expect(100, 10, colornames.Blue)
		r.expect(10, 100, colornames.Blue)
		r.expect(96, 96, colornames.White)
		r.expect(65, 65, colornames.Blue)
		r.expect(127, 127, colornames.Blue)
		r.expect(4, 120, colornames.Blue)
		// Across the fade, the light of white falls a little with every
		// pixel; blending is linear, so measure it in linear light.
		prev := float32(1)
		for x := range 64 {
			c := r.img.RGBAAt(x, 32)
			red := f32color.LinearFromSRGB(color.NRGBA{R: c.R, A: 255}).R
			if want := 1 - (float32(x)+.5)/64; red > prev || math.Abs(float64(red-want)) > .03 {
				t.Errorf("at (%d, 32) got %v, want a smooth fade", x, c)
			}
			prev = red
		}
	})
}

// A mask of the window clears what the window drew, and only where it is
// not in a layer.
func TestWindowMask(t *testing.T) {
	blue := color.NRGBA{B: 255, A: 255}
	run(t, func(ops *op.Ops) {
		paint.FillShape(ops, blue, clip.Rect{Max: image.Pt(128, 128)}.Op())
		m := paint.PushWindowMask(ops)
		paint.FillShape(ops, color.NRGBA{}, clip.Rect{Max: image.Pt(64, 64)}.Op())
		paint.FillShape(ops, color.NRGBA{}, clip.Ellipse{Min: image.Pt(64, 64), Max: image.Pt(128, 128)}.Op(ops))
		m.Pop()
		// Drawn after the mask, unmasked.
		paint.FillShape(ops, red, clip.Rect{Max: image.Pt(16, 16)}.Op())
		layer := paint.PushOpacity(ops, 1)
		paint.FillShape(ops, blue, clip.Rect{Min: image.Pt(0, 96), Max: image.Pt(32, 128)}.Op())
		m = paint.PushWindowMask(ops)
		paint.FillShape(ops, color.NRGBA{}, clip.Rect{Max: image.Pt(128, 128)}.Op())
		m.Pop()
		layer.Pop()
	}, func(r result) {
		r.expect(8, 8, colornames.Red)
		r.expect(40, 40, color.RGBA{})
		r.expect(96, 96, color.RGBA{})
		r.expect(65, 65, colornames.Blue)
		r.expect(100, 10, colornames.Blue)
		r.expect(8, 120, colornames.Blue)
	})
}

// holeProbe opens a hole or not, and keeps where it was asked for.
type holeProbe struct {
	open     bool
	min, max f32.Point
	visible  image.Rectangle
	asked    int
}

func (h *holeProbe) OpenHole(min, max f32.Point, visible image.Rectangle) bool {
	h.min, h.max, h.visible = min, max, visible
	h.asked++
	return h.open
}

func TestWindowHole(t *testing.T) {
	blue := color.NRGBA{B: 255, A: 255}
	opened, closed, layered := &holeProbe{open: true}, &holeProbe{}, &holeProbe{open: true}
	hole := func(ops *op.Ops, at image.Point, h *holeProbe) {
		defer op.Offset(at).Push(ops).Pop()
		m := paint.PushWindowHole(ops, image.Pt(40, 40), h)
		paint.FillShape(ops, color.NRGBA{}, clip.Rect{Max: image.Pt(40, 40)}.Op())
		m.Pop()
	}
	run(t, func(ops *op.Ops) {
		paint.FillShape(ops, blue, clip.Rect{Max: image.Pt(128, 128)}.Op())
		area := clip.Rect{Max: image.Pt(128, 30)}.Push(ops)
		hole(ops, image.Pt(10, 10), opened)
		area.Pop()
		hole(ops, image.Pt(70, 10), closed)
		layer := paint.PushOpacity(ops, 1)
		paint.FillShape(ops, red, clip.Rect{Min: image.Pt(0, 64), Max: image.Pt(128, 128)}.Op())
		hole(ops, image.Pt(10, 80), layered)
		layer.Pop()
	}, func(r result) {
		r.expect(20, 20, color.RGBA{})
		r.expect(20, 40, colornames.Blue)
		r.expect(80, 20, colornames.Blue)
		r.expect(20, 90, colornames.Red)
	})
	if opened.min != f32.Pt(10, 10) || opened.max != f32.Pt(50, 50) || opened.visible != image.Rect(10, 10, 50, 30) {
		t.Errorf("the hole lies at %v…%v, seen in %v", opened.min, opened.max, opened.visible)
	}
	if layered.asked != 0 {
		t.Error("a hole in a layer was asked")
	}
}
