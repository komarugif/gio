// SPDX-License-Identifier: Unlicense OR MIT

package gl

import (
	"bytes"
	"syscall/js"
	"testing"
)

func TestByteArrayOfReusesUploadBuffer(t *testing.T) {
	f := Functions{uint8Array: js.Global().Get("Uint8Array")}
	upload := func(data []byte) js.Value {
		t.Helper()
		view := f.byteArrayOf(data)
		got := make([]byte, view.Length())
		js.CopyBytesToGo(got, view)
		if !bytes.Equal(got, data) {
			t.Fatalf("upload contains %v, want %v", got, data)
		}
		return view.Get("buffer")
	}
	first := upload([]byte{1, 2, 3})
	if !upload([]byte{4, 5}).Equal(first) || !upload([]byte{6, 7, 8}).Equal(first) {
		t.Fatal("allocated another buffer for an upload that fit")
	}
	upload([]byte{9, 10, 11, 12})
}
