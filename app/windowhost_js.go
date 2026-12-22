// SPDX-License-Identifier: Unlicense OR MIT

package app

import (
	"syscall/js"

	"gioui.org/io/key"
	"gioui.org/io/system"
	"gioui.org/unit"
)

// A page may install gioCreateWindow on #giowindow. Each call returns
// a distinct content element, positioned and decorated by the page.
// The host sizes it in CSS pixels and sends giochange after a user action.
// Without a host, keep the traditional viewport-sized canvas.
func (w *window) attachHost(root js.Value) {
	if root.Get("gioCreateWindow").Type() != js.TypeFunction {
		return
	}
	w.host = root.Call("gioCreateWindow")
	w.primary = w.host.Get("gioPrimary").Bool()
	w.cnv.Get("style").Set("position", "absolute")
	w.cleanfuncs = append(w.cleanfuncs, func() { w.host.Call("gioDispose") })
	// Outside text editing the hidden textarea is blurred. Route keys
	// to the active view only, leaving native controls their own keys.
	for name, state := range map[string]key.State{"keydown": key.Press, "keyup": key.Release} {
		w.addEventListener(w.window, name, func(_ js.Value, args []js.Value) any {
			e := args[0]
			if !w.host.Get("gioFocused").Bool() || e.Get("defaultPrevented").Bool() {
				return nil
			}
			target := e.Get("target")
			if target.Equal(w.document.Get("body")) || target.Equal(w.cnv) ||
				(target.Get("tagName").String() == "BUTTON" && e.Get("key").String() == "Escape") {
				w.keyEvent(e, state)
			}
			return nil
		})
	}
	w.addEventListener(w.host, "gioclose", func(js.Value, []js.Value) any {
		w.Perform(system.ActionClose)
		return nil
	})
	w.addEventListener(w.host, "giochange", func(js.Value, []js.Value) any {
		prev := w.config
		w.readHost()
		w.resize()
		if prev != w.config && prev.Size == w.config.Size {
			w.processEvent(ConfigEvent{Config: w.config})
		}
		if prev.Size != w.config.Size || prev.Mode != w.config.Mode {
			w.draw(true)
		}
		return nil
	})
}

func (w *window) readHost() {
	switch w.host.Get("gioMode").String() {
	case "maximized":
		w.config.Mode = Maximized
	case "minimized":
		w.config.Mode = Minimized
	case "fullscreen":
		w.config.Mode = Fullscreen
	default:
		w.config.Mode = Windowed
	}
	w.config.Focused = w.host.Get("gioFocused").Bool()
}

func (w *window) configureHost(options []Option) {
	scale := w.window.Get("devicePixelRatio").Float()
	c := w.config
	c.apply(unit.Metric{PxPerDp: float32(scale), PxPerSp: float32(scale)}, options)
	c.Decorated = true
	c.icon = nil
	if w.primary {
		if c.Title != w.config.Title {
			w.document.Set("title", c.Title)
		}
		if c.NavigationColor != w.config.NavigationColor {
			w.navigationColor(c.NavigationColor)
		}
		if c.Orientation != w.config.Orientation {
			w.orientation(c.Orientation)
		}
	}
	opts := map[string]any{
		"title": c.Title, "mode": c.Mode.String(), "topMost": c.TopMost,
		"minWidth": float64(c.MinSize.X) / scale, "minHeight": float64(c.MinSize.Y) / scale,
		"maxWidth": float64(c.MaxSize.X) / scale, "maxHeight": float64(c.MaxSize.Y) / scale,
		"transparent": c.Transparent, "blur": c.Transparent && c.BlurBehind,
	}
	if c.Size != w.config.Size {
		opts["width"], opts["height"] = float64(c.Size.X)/scale, float64(c.Size.Y)/scale
	}
	w.host.Call("gioConfigure", opts)
	// A host that cannot blur says so.
	if blurs := w.host.Get("gioBlurs"); blurs.Type() == js.TypeBoolean && !blurs.Bool() {
		c.BlurBehind = false
	}
	c.Size = w.config.Size
	w.config = c
	w.readHost()
	// The host will notify us of the actual size after layout.
	w.processEvent(ConfigEvent{Config: w.config})
}

func (w *window) Perform(actions system.Action) {
	if actions&system.ActionClose != 0 {
		// A button can request closure in the middle of a frame. Finish
		// the frame before invalidating the view and releasing the GPU.
		w.closing = true
		select {
		case w.wakeups <- struct{}{}:
		default:
		}
		return
	}
	if !w.host.Truthy() {
		return
	}
	if actions&system.ActionCenter != 0 {
		w.host.Call("gioPerform", "center")
	}
	if actions&system.ActionRaise != 0 {
		w.host.Call("gioPerform", "raise")
	}
	if actions&system.ActionMove != 0 {
		w.host.Call("gioPerform", "move")
	}
}
