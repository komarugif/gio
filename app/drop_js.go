// SPDX-License-Identifier: Unlicense OR MIT

package app

import (
	"errors"
	"syscall/js"

	"gioui.org/f32"
)

// pageDrag is a drag of files from outside the page over the window. The
// browser tells the types of the files at most, until they are dropped.
type pageDrag struct {
	over  bool
	at    f32.Point
	types []string
}

// addDropListeners makes DropEvents of the files dragged over the window.
// What is dropped beside the windows is the page's to refuse.
func (w *window) addDropListeners() {
	area := w.cnv
	if w.host.Truthy() {
		// With the elements the page lays over the canvas.
		area = w.host
	}
	d := &w.drag
	over := func(this js.Value, args []js.Value) any {
		e := args[0]
		data := e.Get("dataTransfer")
		if !carriesFiles(data) {
			return nil
		}
		// Without it the browser takes the drop, and opens the file.
		e.Call("preventDefault")
		data.Set("dropEffect", "copy")
		kind, at := DropMove, w.position(e, w.cnv.Call("getBoundingClientRect"))
		if !d.over {
			kind = DropEnter
			d.over, d.types = true, draggedTypes(data)
		} else if at == d.at {
			// Told again and again while the pointer rests.
			return nil
		}
		d.at = at
		w.processEvent(DropEvent{Kind: kind, Position: at, Types: d.types})
		return nil
	}
	w.addEventListener(area, "dragenter", over)
	w.addEventListener(area, "dragover", over)
	w.addEventListener(area, "dragleave", func(this js.Value, args []js.Value) any {
		// Between two elements of the window it stays.
		to := args[0].Get("relatedTarget")
		if !d.over || to.Truthy() && area.Call("contains", to).Bool() {
			return nil
		}
		*d = pageDrag{}
		w.processEvent(DropEvent{Kind: DropLeave})
		return nil
	})
	w.addEventListener(area, "drop", func(this js.Value, args []js.Value) any {
		e := args[0]
		data := e.Get("dataTransfer")
		if !carriesFiles(data) {
			return nil
		}
		e.Call("preventDefault")
		at := w.position(e, w.cnv.Call("getBoundingClientRect"))
		*d = pageDrag{}
		// The files are the event's: taken now, copied after it.
		files, err := droppedFiles(data)
		go func() {
			var paths []string
			if err == nil {
				paths, err = copyPageFiles(files)
			}
			if err != nil {
				warn("drop", err)
			}
			if !w.closing {
				w.processEvent(DropEvent{Kind: Drop, Position: at, Paths: paths})
			}
		}()
		return nil
	})
}

func carriesFiles(data js.Value) bool {
	return data.Truthy() && js.Global().Get("Array").Call("from", data.Get("types")).Call("includes", "Files").Bool()
}

// draggedTypes are the MIME types of the files dragged, as far as the
// browser tells them: Firefox names none, and Safari not even their number.
func draggedTypes(data js.Value) []string {
	var types []string
	if items := data.Get("items"); items.Truthy() {
		for i := range items.Length() {
			item := items.Index(i)
			if item.Get("kind").String() != "file" {
				continue
			}
			t := item.Get("type").String()
			if t == "application/x-moz-file" {
				t = ""
			}
			types = append(types, t)
		}
	}
	if types == nil {
		types = []string{""}
	}
	return types
}

// droppedFiles are the files of a drop. A folder among them refuses it all:
// the browser gives it as a file that cannot be read.
func droppedFiles(data js.Value) ([]js.Value, error) {
	if items := data.Get("items"); items.Truthy() {
		for i := range items.Length() {
			item := items.Index(i)
			if item.Get("webkitGetAsEntry").Type() != js.TypeFunction {
				break
			}
			if entry := item.Call("webkitGetAsEntry"); entry.Truthy() && entry.Get("isDirectory").Bool() {
				return nil, errors.New("folders are not taken")
			}
		}
	}
	list := data.Get("files")
	files := make([]js.Value, list.Length())
	for i := range files {
		files[i] = list.Index(i)
	}
	return files, nil
}
