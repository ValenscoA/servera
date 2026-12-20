package server

import "testing"

func TestDeviceModelName(t *testing.T) {
	for model, want := range map[string]string{
		"iPhone18,1":             "iPhone 17 Pro",
		"iPad17,2":               "iPad Pro 11-inch (M5)",
		"Mac15,14":               "Mac Studio (2025)",
		"iPhone99,1":             "iPhone", // newer than the table
		"iPad99,1":               "iPad",
		"Mac99,1":                "Mac",
		"MacBookPro99,1":         "Mac",
		"Mac Studio (2025)":      "Mac Studio (2025)", // a Mac sends its product name
		"iPhone 17 Pro":          "iPhone 17 Pro",
		"iPhone19,4":             "iPhone Duo",
		"iPhone18,1 (Simulator)": "iPhone 17 Pro (Simulator)",
		"arm64":                  "arm64",
		"":                       "",
	} {
		if got := deviceModelName(model); got != want {
			t.Errorf("deviceModelName(%q) = %q, want %q", model, got, want)
		}
	}
}
