// SPDX-License-Identifier: Unlicense OR MIT

package app

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"syscall/js"
)

// pageFileChunk is how much of a file is in Go's memory at a time.
const pageFileChunk = 4 << 20

// copyPageFiles copies files of the page (DOM File objects), pasted or
// dropped, which have no path a page may know, to the temporary directory of
// Go's file system, and returns their paths there. Each is in a directory of
// its own, so that the program can remove one without the others. All are
// copied, or none.
func copyPageFiles(files []js.Value) (paths []string, err error) {
	defer func() {
		if err != nil {
			for _, p := range paths {
				os.RemoveAll(filepath.Dir(p))
			}
			paths = nil
		}
	}()
	if err := os.MkdirAll(os.TempDir(), 0o700); err != nil {
		return nil, err
	}
	for i, f := range files {
		dir, err := os.MkdirTemp("", "page-file-")
		if err != nil {
			return paths, err
		}
		path := filepath.Join(dir, pageFileName(f.Get("name").String(), i))
		paths = append(paths, path)
		if err := copyPageFile(f, path); err != nil {
			return paths, fmt.Errorf("%s: %w", filepath.Base(path), err)
		}
	}
	return paths, nil
}

// pageFileName is the name of the i-th file, never a path.
func pageFileName(name string, i int) string {
	name = strings.NewReplacer("/", "_", "\\", "_", "\x00", "_").Replace(name)
	if name == "" || name == "." || name == ".." {
		return fmt.Sprintf("file-%d", i+1)
	}
	return name
}

func copyPageFile(file js.Value, path string) (err error) {
	defer catch(&err)
	out, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, out.Close()) }()
	size := int64(file.Get("size").Float())
	// Its size at once: a file in the page's memory that grows is copied
	// over and over.
	if err := out.Truncate(size); err != nil {
		return err
	}
	for at := int64(0); at < size; {
		end := min(at+pageFileChunk, size)
		b, err := blobBytes(file.Call("slice", at, end))
		if err != nil {
			return err
		}
		if int64(len(b)) != end-at {
			return errors.New("the file changed while it was read")
		}
		if _, err := out.Write(b); err != nil {
			return err
		}
		at = end
	}
	return nil
}

// fileURIs writes the paths of Go's file system as a text/uri-list.
func fileURIs(paths []string) []byte {
	var b strings.Builder
	for _, p := range paths {
		b.WriteString((&url.URL{Scheme: "file", Path: p}).String() + "\r\n")
	}
	return []byte(b.String())
}

// blobBytes reads a DOM Blob. It must not be called from a callback of
// JavaScript's.
func blobBytes(blob js.Value) (b []byte, err error) {
	defer catch(&err)
	buffer, err := await(blob.Call("arrayBuffer"))
	if err != nil {
		return nil, err
	}
	array := js.Global().Get("Uint8Array").New(buffer)
	b = make([]byte, array.Get("length").Int())
	js.CopyBytesToGo(b, array)
	return b, nil
}

func newBlob(b []byte, mime string) js.Value {
	array := js.Global().Get("Uint8Array").New(len(b))
	js.CopyBytesToJS(array, b)
	return js.Global().Get("Blob").New([]any{array}, map[string]any{"type": mime})
}

// await waits for a promise. It must not be called from a callback of
// JavaScript's: the promise would never settle.
func await(promise js.Value) (js.Value, error) {
	type result struct {
		value js.Value
		err   error
	}
	settled := make(chan result, 1)
	done := js.FuncOf(func(this js.Value, args []js.Value) any {
		settled <- result{value: args[0]}
		return nil
	})
	defer done.Release()
	fail := js.FuncOf(func(this js.Value, args []js.Value) any {
		settled <- result{err: errors.New(js.Global().Call("String", args[0]).String())}
		return nil
	})
	defer fail.Release()
	promise.Call("then", done, fail)
	r := <-settled
	return r.value, r.err
}

// catch, deferred, makes an exception of JavaScript's an error.
func catch(err *error) {
	switch r := recover().(type) {
	case nil:
	case js.Error:
		*err = r
	default:
		panic(r)
	}
}

func warn(what string, err error) {
	js.Global().Get("console").Call("warn", "gio: "+what+": "+err.Error())
}
