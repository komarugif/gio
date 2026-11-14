// SPDX-License-Identifier: Unlicense OR MIT

package app

import (
	"sync"
	"sync/atomic"
)

// GraphicsAPI is a graphics API windows can be drawn with where there is
// a choice of them: on Wayland, OpenGL through EGL or Vulkan.
type GraphicsAPI uint8

const (
	// GraphicsAuto leaves the API to Gio: Vulkan, OpenGL where Vulkan
	// fails or has failed (Graphics.VulkanFailed).
	GraphicsAuto GraphicsAPI = iota
	// GraphicsOpenGL draws with OpenGL, Vulkan where OpenGL fails.
	GraphicsOpenGL
	// GraphicsVulkan draws with Vulkan, OpenGL where Vulkan fails.
	GraphicsVulkan
)

// VulkanDeviceKind is the kind of a Vulkan device.
type VulkanDeviceKind uint8

const (
	VulkanDeviceOther VulkanDeviceKind = iota
	VulkanDeviceIntegrated
	VulkanDeviceDiscrete
	VulkanDeviceVirtual
)

// VulkanDevice is a Vulkan device and the driver that has it, as
// VulkanDevices lists them.
type VulkanDevice struct {
	// Driver is the file name of the driver's manifest, such as
	// intel_icd.x86_64.json. A device with a driver is drawn with that
	// driver alone loaded, which wakes no other GPU up. Empty is every
	// driver, where the loader cannot load one alone.
	Driver             string
	VendorID, DeviceID uint32
	Name               string
	Kind               VulkanDeviceKind
	// API is the version of Vulkan the device has, Version its driver's.
	API, Version string
}

// D3D11Adapter is a GPU windows can be drawn with by Direct3D 11, on
// Windows, as D3D11Adapters lists them.
type D3D11Adapter struct {
	VendorID, DeviceID uint32
	Name               string
	// Kind is VulkanDeviceIntegrated or VulkanDeviceDiscrete for the two
	// GPUs of a laptop, as Windows tells them apart; VulkanDeviceOther
	// where it does not, as for the one GPU of a desktop.
	Kind VulkanDeviceKind
	// Version is its driver's, such as 32.0.15.6109.
	Version string
}

// IsZero reports whether a is no adapter: the system's default.
func (a D3D11Adapter) IsZero() bool { return a.VendorID == 0 && a.DeviceID == 0 }

// Graphics is how windows are drawn where there is a choice.
type Graphics struct {
	API GraphicsAPI
	// Vulkan is the device windows are drawn with by Vulkan; the zero
	// value is the first device that can draw them, of any driver.
	Vulkan VulkanDevice
	// VulkanFailed is that Vulkan could not draw a window with any device
	// of any driver: windows are drawn with OpenGL without trying Vulkan,
	// which would load every driver again. Gio sets it when Vulkan fails
	// so; a program that keeps it across starts passes it back to
	// SetGraphics, and passes it false for Vulkan to be tried again.
	VulkanFailed bool
	// D3D11 is the adapter windows are drawn with by Direct3D 11, on
	// Windows, by its ids; the zero value is the system's default, the
	// first D3D11Adapters lists. Where the one chosen is not found, or
	// cannot draw, windows are drawn with the default.
	D3D11 D3D11Adapter
}

var graphics atomic.Pointer[Graphics]

// SetGraphics sets how windows are drawn, for the GPU each window makes
// from now on; ResetGPUs has the windows that have one make it anew. The
// windows drawn with Vulkan share an instance of it, made with the device
// chosen: windows that make their GPU after the device changed share a new
// one, and the old is destroyed once the last window on it has let it go.
// Another Direct3D 11 adapter is tried again where one could not draw.
func SetGraphics(g Graphics) {
	if old := graphics.Swap(&g); old == nil || old.D3D11.VendorID != g.D3D11.VendorID || old.D3D11.DeviceID != g.D3D11.DeviceID {
		d3d11Failed.Store(nil)
	}
}

// d3d11Failed is the ids of the Direct3D 11 adapter chosen that could not
// draw a window: windows are drawn with the default one until another is
// chosen. It is the ids rather than a flag so that a failure of the one
// chosen before, told late, does not stop the one chosen now.
var d3d11Failed atomic.Pointer[[2]uint32]

// failD3D11Adapter marks the adapter of the ids failed.
func failD3D11Adapter(vendorID, deviceID uint32) {
	d3d11Failed.Store(&[2]uint32{vendorID, deviceID})
}

// D3D11AdapterFailed reports whether the Direct3D 11 adapter chosen
// (Graphics.D3D11) could not draw a window, and the default one draws
// instead, until another is chosen.
func D3D11AdapterFailed() bool {
	want := CurrentGraphics().D3D11
	f := d3d11Failed.Load()
	return !want.IsZero() && f != nil && *f == [2]uint32{want.VendorID, want.DeviceID}
}

// gpuWindows is the windows that have a GPU.
var gpuWindows windowSet

type windowSet struct {
	sync.Mutex
	set map[*Window]struct{}
}

func (s *windowSet) add(w *Window) {
	s.Lock()
	defer s.Unlock()
	if s.set == nil {
		s.set = make(map[*Window]struct{})
	}
	s.set[w] = struct{}{}
}

func (s *windowSet) remove(w *Window) {
	s.Lock()
	defer s.Unlock()
	delete(s.set, w)
}

// ResetGPUs has every window that has a GPU drop it, with its context, and
// make it anew in its next frame, as SetGraphics set: another graphics API
// or device, without making the window anew. A window drops its GPU on its
// own goroutine, as it does when the device is lost; a minimized one when
// it draws again. The content's textures and buffers are made anew.
func ResetGPUs() {
	gpuWindows.Lock()
	windows := make([]*Window, 0, len(gpuWindows.set))
	for w := range gpuWindows.set {
		windows = append(windows, w)
	}
	gpuWindows.Unlock()
	for _, w := range windows {
		w.resetGPU.Store(true)
		w.Invalidate()
	}
}

// failVulkan sets Graphics.VulkanFailed, keeping what SetGraphics set.
func failVulkan() {
	for {
		old := graphics.Load()
		g := Graphics{}
		if old != nil {
			g = *old
		}
		if g.VulkanFailed {
			return
		}
		g.VulkanFailed = true
		if graphics.CompareAndSwap(old, &g) {
			return
		}
	}
}

// CurrentGraphics is what SetGraphics set last, with VulkanFailed set
// where Vulkan has failed since.
func CurrentGraphics() Graphics {
	if g := graphics.Load(); g != nil {
		return *g
	}
	return Graphics{}
}

// graphicsChoice, listVulkanDevices and currentVulkanDriver are set where
// there is a choice.
var (
	graphicsChoice      func() bool
	listVulkanDevices   func() ([]VulkanDevice, error)
	currentVulkanDriver func() string
)

// VulkanDriver is the file name of the manifest of the driver that the
// Vulkan instance windows draw with now was made with alone: the chosen
// device's or, with none chosen, that of the device the compositor draws
// with. A program may keep it with the device GPUInfo tells, to choose
// that device at the next start without listing the devices. It is empty
// where the instance was made with every driver, or there is none.
func VulkanDriver() string {
	if currentVulkanDriver == nil {
		return ""
	}
	return currentVulkanDriver()
}

// GraphicsChoice reports whether the API windows are drawn with can be
// chosen: they are drawn on Wayland, with OpenGL and Vulkan both built
// in. It is false until a window has been made.
func GraphicsChoice() bool {
	return graphicsChoice != nil && graphicsChoice()
}

// VulkanDevices lists the Vulkan devices windows can be drawn with, those
// of each driver with the driver loaded alone. It wakes up every GPU asleep,
// which a discrete one in a laptop takes seconds to: call it when the
// devices are to be shown. Devices that draw on the CPU are left out.
func VulkanDevices() ([]VulkanDevice, error) {
	if listVulkanDevices == nil {
		return nil, nil
	}
	return listVulkanDevices()
}

// listD3D11Adapters is set where windows are drawn with Direct3D 11.
var listD3D11Adapters func() ([]D3D11Adapter, error)

// D3D11AdapterChoice reports whether the Direct3D 11 adapter windows are
// drawn with can be chosen (Graphics.D3D11): on Windows.
func D3D11AdapterChoice() bool { return listD3D11Adapters != nil }

// D3D11Adapters lists the GPUs windows can be drawn with by Direct3D 11,
// the system's default first; adapters that draw on the CPU or only
// display are left out. Unlike VulkanDevices it loads no driver and wakes
// no GPU up.
func D3D11Adapters() ([]D3D11Adapter, error) {
	if listD3D11Adapters == nil {
		return nil, nil
	}
	return listD3D11Adapters()
}
