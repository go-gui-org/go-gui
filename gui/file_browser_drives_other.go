//go:build !windows

package gui

// fileBrowserDrives returns nil: only Windows has drive letters.
func fileBrowserDrives() []string { return nil }
