// SPDX-License-Identifier: Unlicense OR MIT

package app

import (
	"testing"

	"gioui.org/io/key"
)

// Shortcuts go by the place of the key where the layout has no Latin letters
// and by the letter where it has, wherever the layout puts it.
func TestShortcutName(t *testing.T) {
	for _, c := range []struct{ name, position, want key.Name }{
		{"М", "V", "V"}, // Russian
		{"Ж", ";", ";"}, // Russian
		{"Ω", "V", "V"}, // Greek
		{"ิ", "B", "B"}, // Thai, a mark
		{"A", "Q", "A"}, // AZERTY
		{"K", "V", "K"}, // Dvorak
		{"É", "2", "É"}, // AZERTY
		{"²", "`", "²"}, // AZERTY
		{"М", "", "М"},  // a keyboard on the screen
		{key.NameLeftArrow, key.NameLeftArrow, key.NameLeftArrow},
	} {
		if got := shortcutName(c.name, c.position); got != c.want {
			t.Errorf("%q at %q is %q, want %q", c.name, c.position, got, c.want)
		}
	}
}
