//go:build darwin && arm64

package mtldraw

import (
	"fmt"
	"strings"
	"testing"
)

// TestTriangleEdgesAntialiased guards #823. SVG fills reach the GPU
// as bare triangles whose fragment shader returns full alpha, so the
// only source of edge antialiasing is multisampling in the main
// pass. With a single-sample pass every pixel on a diagonal edge is
// either fully in or fully out, and a large-viewBox icon scaled to
// 25 px renders as hard pixel stairs with borders snapped to whole
// pixels.
//
// The probe draws a right triangle across a 16x16 target; its
// hypotenuse crosses about 16 pixels. 4x MSAA gives those pixels
// 25%, 50% or 75% coverage.
//
// edgeVerdict decides the outcome, so a device with no 4x MSAA skips
// instead of failing as a code regression (#1564).
func TestTriangleEdgesAntialiased(t *testing.T) {
	r := testEdgeCoverage()
	skip, fail := edgeVerdict(r)
	switch {
	case skip != "":
		t.Skip(skip)
	case fail != "":
		t.Fatal(fail)
	}
}

// edgeVerdict turns a probe result into a skip reason, a failure
// message, or neither (pass). Only one of the two strings is set.
//
// The test must fail only when go-gui stops multisampling a device
// that supports it. A virtual GPU that answers no to 4x MSAA (a
// GitHub macOS runner is a VM) is a limit of the host, not a
// regression, so it skips. A real GPU that answers no fails. Every failure message names the device and the sample
// count, so a CI log tells a wrong sample count from a bad readback.
func edgeVerdict(r edgeProbeResult) (skip, fail string) {
	switch {
	case r.Partial == -1:
		return "no Metal device (headless or virtualized runner)", ""
	case r.Partial < 0:
		return "", fmt.Sprintf("edge coverage probe setup failed (rc=%d, device %q)",
			r.Partial, r.Device)
	case !r.DeviceMSAA4 && isVirtualGPU(r.Device):
		return fmt.Sprintf("virtual device %q does not support 4x MSAA", r.Device), ""
	case !r.DeviceMSAA4:
		// Every real Mac GPU supports 4x. A "no" here most likely means the
		// query itself broke (selector or BOOL read), and newMetalCtx makes
		// the same query, so a skip would hide that regression on every Mac.
		return "", fmt.Sprintf("device %q answered no to 4x MSAA; every Mac "+
			"GPU supports it, so the supportsTextureSampleCount: query is "+
			"suspect", r.Device)
	case r.SampleCount != 4:
		return "", fmt.Sprintf("main pass uses sampleCount %d on device %q, "+
			"which supports 4x MSAA: want 4", r.SampleCount, r.Device)
	case r.Partial < 8:
		return "", fmt.Sprintf("diagonal triangle edge has %d partly covered "+
			"pixels, want >= 8 (sampleCount %d, device %q)",
			r.Partial, r.SampleCount, r.Device)
	}
	return "", ""
}

// isVirtualGPU reports whether name is a VM's Metal device, such as
// "Apple Paravirtual device" on a macOS guest.
func isVirtualGPU(name string) bool {
	return strings.Contains(strings.ToLower(name), "virtual")
}

// TestEdgeVerdict pins the outcome of each kind of probe result. The
// CI failure in #1564 read 0 partial pixels and reported "the main pass
// is not multisampled" without saying whether the device could
// multisample at all.
func TestEdgeVerdict(t *testing.T) {
	const dev = "Apple Paravirtual device"
	cases := []struct {
		name       string
		r          edgeProbeResult
		skip, fail bool
	}{
		{"no device", edgeProbeResult{Partial: -1}, true, false},
		{"setup failed", edgeProbeResult{Partial: -2, Device: dev}, false, true},
		// The #1564 case if the VM refused 4x MSAA: a host limit, so skip.
		{"virtual device without 4x MSAA", edgeProbeResult{Partial: 0, SampleCount: 1,
			DeviceMSAA4: false, Device: dev}, true, false},
		// A real GPU that says no: the query broke, which must not skip.
		{"real device without 4x MSAA", edgeProbeResult{Partial: 0, SampleCount: 1,
			DeviceMSAA4: false, Device: "Apple M5"}, false, true},
		// The device supports 4x but the pass is single-sampled: a regression.
		{"context ignored 4x MSAA", edgeProbeResult{Partial: 0, SampleCount: 1,
			DeviceMSAA4: true, Device: dev}, false, true},
		// 4x everywhere but no partial pixels: a readback or resolve fault.
		{"multisampled, no coverage", edgeProbeResult{Partial: 0, SampleCount: 4,
			DeviceMSAA4: true, Device: dev}, false, true},
		{"multisampled, too little coverage", edgeProbeResult{Partial: 7,
			SampleCount: 4, DeviceMSAA4: true, Device: dev}, false, true},
		{"pass", edgeProbeResult{Partial: 16, SampleCount: 4,
			DeviceMSAA4: true, Device: dev}, false, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			skip, fail := edgeVerdict(tc.r)
			if (skip != "") != tc.skip || (fail != "") != tc.fail {
				t.Fatalf("edgeVerdict(%+v) = skip %q, fail %q; want skip=%v fail=%v",
					tc.r, skip, fail, tc.skip, tc.fail)
			}
			if skip != "" && fail != "" {
				t.Fatalf("both skip and fail set: %q / %q", skip, fail)
			}
			// Every failure past setup names the device, for the CI log.
			if fail != "" && tc.r.Device != "" {
				if want := fmt.Sprintf("%q", tc.r.Device); !strings.Contains(fail, want) {
					t.Fatalf("failure %q does not name the device %s", fail, want)
				}
			}
		})
	}
}
