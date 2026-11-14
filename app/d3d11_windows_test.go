// SPDX-License-Identifier: Unlicense OR MIT

package app

import (
	"testing"
	"unsafe"

	"gioui.org/internal/d3d11"
)

// The adapters listed are the GPUs of the machine, and a device made with
// one chosen is a device of that GPU. On a machine without a GPU's driver
// nothing is listed, and nothing is checked.
func TestD3D11ChosenAdapter(t *testing.T) {
	adapters, err := D3D11Adapters()
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range adapters {
		t.Logf("%04x:%04x %q kind %d driver %s", a.VendorID, a.DeviceID, a.Name, a.Kind, a.Version)
		if a.IsZero() || a.Name == "" {
			t.Errorf("listed %+v", a)
		}
	}
	defer SetGraphics(Graphics{})
	for _, a := range adapters {
		SetGraphics(Graphics{D3D11: a})
		dev, ctx, chosen := createChosenD3D11Device(0)
		if dev == nil || chosen != a {
			t.Fatalf("no device of %q", a.Name)
		}
		_, _, vendorID, deviceID := d3d11.DeviceName(dev)
		d3d11.IUnknownRelease(unsafe.Pointer(ctx), ctx.Vtbl.Release)
		d3d11.IUnknownRelease(unsafe.Pointer(dev), dev.Vtbl.Release)
		if vendorID != a.VendorID || deviceID != a.DeviceID {
			t.Errorf("chose %04x:%04x, made a device of %04x:%04x", a.VendorID, a.DeviceID, vendorID, deviceID)
		}
	}
	// One not found is left to the default adapter, without failing.
	SetGraphics(Graphics{D3D11: D3D11Adapter{VendorID: 0xffff, DeviceID: 0xffff}})
	if dev, _, _ := createChosenD3D11Device(0); dev != nil {
		t.Error("made a device of an adapter not found")
	}
	if D3D11AdapterFailed() {
		t.Error("an adapter not found was marked failed")
	}
	// An adapter that failed is not tried again.
	if len(adapters) > 0 {
		a := adapters[0]
		SetGraphics(Graphics{D3D11: a})
		failD3D11Adapter(a.VendorID, a.DeviceID)
		if dev, _, _ := createChosenD3D11Device(0); dev != nil {
			t.Error("made a device of an adapter that failed")
		}
	}
}

// Choosing another adapter tries it again where the one before failed, and
// a failure of the one before, told late, does not stop the one chosen now.
func TestD3D11AdapterFailedReset(t *testing.T) {
	defer SetGraphics(Graphics{})
	intel := D3D11Adapter{VendorID: 0x8086, DeviceID: 0x4626}
	nvidia := D3D11Adapter{VendorID: 0x10de, DeviceID: 0x25a5}
	SetGraphics(Graphics{D3D11: intel})
	failD3D11Adapter(intel.VendorID, intel.DeviceID)
	SetGraphics(Graphics{D3D11: intel, API: GraphicsAuto})
	if !D3D11AdapterFailed() {
		t.Fatal("the same adapter set again was tried again")
	}
	SetGraphics(Graphics{D3D11: nvidia})
	if D3D11AdapterFailed() {
		t.Fatal("another adapter chosen was not tried")
	}
	failD3D11Adapter(intel.VendorID, intel.DeviceID)
	if D3D11AdapterFailed() {
		t.Fatal("a late failure of the adapter before stopped the one chosen")
	}
	SetGraphics(Graphics{})
	failD3D11Adapter(intel.VendorID, intel.DeviceID)
	if D3D11AdapterFailed() {
		t.Fatal("the default adapter is told failed")
	}
}
