// SPDX-License-Identifier: Unlicense OR MIT

package app

import (
	"bytes"
	"errors"
	"io"
	"slices"
	"syscall/js"
	"time"

	"gioui.org/io/clipboard"
	"gioui.org/io/key"
	"gioui.org/io/transfer"
)

// pageClipboard is the clipboard as a page has it. What the user pastes
// comes with the "paste" event, in every browser and with no permission; it
// comes right after the key, before the frame in which the program handles
// the key and asks to read. So it waits here for the read. Only a read with
// no such event, from a menu or a shortcut of the user's own, asks
// navigator.clipboard, which may ask the user or refuse.
type pageClipboard struct {
	// api is navigator.clipboard, undefined outside a secure context.
	api js.Value
	// keyed is set from the press of a paste key that the program handles
	// to the paste event it makes.
	keyed bool
	// pasted waits for reads, nil for nothing.
	pasted *pastedContent
	// read numbers the reads; waiting is set while the last has no answer,
	// and types is what it wants.
	read    int
	waiting bool
	types   []string
}

// pastedContent is what a paste event brought.
type pastedContent struct {
	text  string
	files []js.Value
	// expire ends its use: a later read is of another paste.
	expire *time.Timer
}

// pasteLife is how long what was pasted answers reads. A program may read
// again after an answer it has no use for, and a slow frame comes late.
const pasteLife = 5 * time.Second

func (w *window) onPaste(e js.Value) {
	// The textarea is not to take the text as typed too.
	e.Call("preventDefault")
	c := &w.clipboard
	keyed := c.keyed
	c.keyed = false
	data := e.Get("clipboardData")
	if !data.Truthy() {
		return // The read asks navigator.clipboard.
	}
	p := &pastedContent{text: data.Call("getData", "text/plain").String()}
	if files := data.Get("files"); files.Truthy() {
		for i := range files.Length() {
			p.files = append(p.files, files.Index(i))
		}
	}
	w.keepPasted(p)
	switch {
	case c.waiting:
		w.startRead(c.types)
	case !keyed:
		// From the browser's menu, a phone's keyboard or a combination the
		// program does not know: it pastes at its own.
		ev := key.Event{Name: "V", Physical: "V", Modifiers: key.ModShortcut, State: key.Press}
		w.processEvent(ev)
		ev.State = key.Release
		w.processEvent(ev)
	}
}

// keepPasted makes p, or nothing if nil, what reads are answered with.
func (w *window) keepPasted(p *pastedContent) {
	c := &w.clipboard
	if c.pasted != nil {
		c.pasted.expire.Stop()
	}
	c.pasted = p
	if p != nil {
		p.expire = time.AfterFunc(pasteLife, func() {
			if c.pasted == p {
				c.pasted = nil
			}
		})
	}
}

func (w *window) ReadClipboard(types []string) {
	w.startRead(slices.Clone(types))
}

// startRead reads the first of types there is. Every read ends with an
// event, of no type when there is nothing or the browser refuses.
func (w *window) startRead(types []string) {
	c := &w.clipboard
	c.read++
	c.waiting, c.types = true, types
	read, pasted := c.read, c.pasted
	go func() {
		var typ string
		var content []byte
		var err error
		if pasted != nil {
			typ, content, err = pasted.content(types)
		} else {
			typ, content, err = readPageClipboard(c.api, types)
		}
		if err != nil {
			warn("read the clipboard", err)
		}
		if w.closing || read != c.read {
			return // A later read answers for this one too.
		}
		c.waiting = false
		if pasted != nil && c.pasted == pasted {
			pasted.expire.Reset(pasteLife)
		}
		w.processEvent(transfer.DataEvent{
			Type: typ,
			Open: func() io.ReadCloser {
				return io.NopCloser(bytes.NewReader(content))
			},
		})
	}()
}

// content is the first of types that p has. The error is of what could not
// be read before it.
func (p *pastedContent) content(types []string) (typ string, content []byte, failed error) {
	for _, t := range types {
		switch t {
		case clipboard.TypeURIList:
			if len(p.files) == 0 {
				continue
			}
			paths, err := copyPageFiles(p.files)
			if err == nil {
				return t, fileURIs(paths), failed
			}
			failed = errors.Join(failed, err)
		case clipboard.TypePNG:
			for _, f := range p.files {
				if f.Get("type").String() != t {
					continue
				}
				b, err := blobBytes(f)
				if err == nil {
					return t, b, failed
				}
				failed = errors.Join(failed, err)
			}
		case clipboard.TypeText:
			if p.text != "" {
				return t, []byte(p.text), failed
			}
		}
	}
	return "", nil, failed
}

// readPageClipboard asks the browser for the first of types. It tells
// nothing of files copied in a file manager.
func readPageClipboard(api js.Value, types []string) (typ string, content []byte, err error) {
	defer catch(&err)
	has := func(method string) bool {
		return api.Truthy() && api.Get(method).Type() == js.TypeFunction
	}
	text := slices.Contains(types, clipboard.TypeText)
	switch {
	case slices.Contains(types, clipboard.TypePNG) && has("read"):
		items, err := await(api.Call("read"))
		if err != nil {
			return "", nil, err
		}
		for _, t := range types {
			mime := t
			switch t {
			case clipboard.TypePNG:
			case clipboard.TypeText:
				mime = "text/plain"
			default:
				continue
			}
			for i := range items.Length() {
				item := items.Index(i)
				if !item.Get("types").Call("includes", mime).Bool() {
					continue
				}
				blob, err := await(item.Call("getType", mime))
				if err != nil {
					return "", nil, err
				}
				b, err := blobBytes(blob)
				if err != nil {
					return "", nil, err
				}
				return t, b, nil
			}
		}
	case text && has("readText"):
		s, err := await(api.Call("readText"))
		if err != nil {
			return "", nil, err
		}
		if s := s.String(); s != "" {
			return clipboard.TypeText, []byte(s), nil
		}
	}
	return "", nil, nil
}

func (w *window) WriteClipboard(mime string, s []byte) {
	if mime == clipboard.TypePNG {
		w.writeClipboard(map[string][]byte{mime: s}, nil)
		return
	}
	w.writeClipboard(nil, s)
}

func (w *window) WriteClipboardHTML(text, html []byte) {
	w.writeClipboard(map[string][]byte{"text/plain": text, clipboard.TypeHTML: html}, text)
}

// writeClipboard puts content, by its MIME types, on the clipboard, or text
// alone when there is no content or the browser does not take it. It asks
// the browser at once: a browser lets a page write only shortly after a
// click or a key.
func (w *window) writeClipboard(content map[string][]byte, text []byte) {
	// What was pasted is not on the clipboard any more.
	w.keepPasted(nil)
	api := w.clipboard.api
	if !api.Truthy() {
		if text == nil {
			warn("copy", errors.New("the page is not in a secure context"))
			return
		}
		w.copyByCommand(string(text), string(content[clipboard.TypeHTML]))
		return
	}
	var written js.Value
	err := func() (err error) {
		defer catch(&err)
		item := js.Global().Get("ClipboardItem")
		if content != nil && item.Truthy() && api.Get("write").Type() == js.TypeFunction {
			blobs := make(map[string]any, len(content))
			for mime, b := range content {
				blobs[mime] = newBlob(b, mime)
			}
			written = api.Call("write", []any{item.New(blobs)})
			return nil
		}
		if text == nil {
			return errors.New("the browser takes no pictures")
		}
		content = nil
		written = api.Call("writeText", string(text))
		return nil
	}()
	if err != nil {
		warn("copy", err)
		return
	}
	go func() {
		_, err := await(written)
		if err != nil && content != nil && text != nil {
			err = func() (err error) {
				defer catch(&err)
				_, err = await(api.Call("writeText", string(text)))
				return err
			}()
		}
		if err != nil {
			warn("copy", err)
		}
	}()
}

// copyByCommand copies text the old way, the only one of a page that is not
// in a secure context.
func (w *window) copyByCommand(text, html string) {
	copied := js.FuncOf(func(this js.Value, args []js.Value) any {
		args[0].Call("preventDefault")
		args[0].Call("stopImmediatePropagation")
		data := args[0].Get("clipboardData")
		data.Call("setData", "text/plain", text)
		if html != "" {
			data.Call("setData", clipboard.TypeHTML, html)
		}
		return nil
	})
	defer copied.Release()
	// Prevented, it says that there is something to copy: a page with
	// nothing selected has nothing otherwise.
	enabled := js.FuncOf(func(this js.Value, args []js.Value) any {
		args[0].Call("preventDefault")
		return nil
	})
	defer enabled.Release()
	for event, f := range map[string]js.Func{"beforecopy": enabled, "copy": copied} {
		w.document.Call("addEventListener", event, f, true)
		defer w.document.Call("removeEventListener", event, f, true)
	}
	if !w.document.Call("execCommand", "copy").Bool() {
		warn("copy", errors.New("the browser refused"))
	}
}
