// SPDX-License-Identifier: Unlicense OR MIT

package app

import "sync"

// night is whether the system's dark theme is on, as the views were told
// last, and who hears of a change.
var night struct {
	mu        sync.Mutex
	known, on bool
	watchers  map[*func()]struct{}
}

// NightMode reports whether Android's dark theme is on; known is false until
// the first window is on the screen.
func NightMode() (on, known bool) {
	night.mu.Lock()
	defer night.mu.Unlock()
	return night.on, night.known
}

// WatchNightMode calls changed after NightMode changes, until stop is called.
// It is called on Android's main thread and must not wait for a window.
func WatchNightMode(changed func()) (stop func()) {
	night.mu.Lock()
	defer night.mu.Unlock()
	if night.watchers == nil {
		night.watchers = make(map[*func()]struct{})
	}
	w := &changed
	night.watchers[w] = struct{}{}
	return func() {
		night.mu.Lock()
		defer night.mu.Unlock()
		delete(night.watchers, w)
	}
}

func setNightMode(on bool) {
	night.mu.Lock()
	var tell []func()
	if !night.known || night.on != on {
		for w := range night.watchers {
			tell = append(tell, *w)
		}
	}
	night.known, night.on = true, on
	night.mu.Unlock()
	for _, changed := range tell {
		changed()
	}
}
