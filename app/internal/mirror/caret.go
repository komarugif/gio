// SPDX-License-Identifier: Unlicense OR MIT

package mirror

import (
	"slices"

	"gioui.org/io/key"
)

// maxSaid is how much of a text a move of the caret tells, in runes.
const maxSaid = 200

// Moved is what a reader tells when the selection of text goes from one
// range to another, as it does in an editor of the system: the character
// the caret came to, all from it to the end of the line when it went
// further, or what is selected. Empty is the end of the text. It returns
// false when there is nothing to tell. Ranges are in runes.
func Moved(text string, from, to key.Range) (string, bool) {
	if from == to || to.Start < 0 {
		return "", false
	}
	runes := []rune(text)
	caret := min(to.Start, len(runes))
	if to.Start != to.End {
		low, high := min(caret, to.End), min(max(caret, to.End), len(runes))
		return string(runes[low:min(high, low+maxSaid)]), true
	}
	rest := runes[caret:]
	if d := caret - from.Start; -1 <= d && d <= 1 {
		return string(rest[:min(1, len(rest))]), true
	}
	if end := slices.Index(rest, '\n'); end >= 0 {
		// The end of a line is told as such, not as the end of the text.
		rest = rest[:max(end, 1)]
	}
	return string(rest[:min(maxSaid, len(rest))]), true
}
