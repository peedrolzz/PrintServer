package main

import "testing"

func TestStatusSummary(t *testing.T) {
	for _, tc := range []struct {
		name                  string
		ip, printer, internet bool
		label, detail, level  string
	}{
		{"ready", true, true, true, "Ready", "", "ok"},
		{"no internet", true, true, false, "Ready", "No internet. Local printing still works.", "warn"},
		{"no printer", true, false, true, "No printer", "Connect a USB printer and use Detect USB.", "warn"},
		{"no network", false, true, true, "No network", "Plug in the cable or set up Wi-Fi.", "err"},
		{"nothing", false, false, false, "No network or printer", "Plug in the cable or set up Wi-Fi, and connect a USB printer.", "err"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			label, detail, level := statusSummary(tc.ip, tc.printer, tc.internet)
			if label != tc.label || detail != tc.detail || level != tc.level {
				t.Fatalf("got (%q, %q, %q), want (%q, %q, %q)",
					label, detail, level, tc.label, tc.detail, tc.level)
			}
		})
	}
}
