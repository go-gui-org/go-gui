//go:build windows

package gui

import "golang.org/x/sys/windows"

// fileBrowserDrives lists the drive roots from the logical drive mask.
// The mask needs no disk access, so a dead network drive cannot stall
// the browser as a Stat of each letter would.
func fileBrowserDrives() []string {
	mask, err := windows.GetLogicalDrives()
	if err != nil {
		return nil
	}
	var roots []string
	for i := range 26 {
		if mask&(1<<i) != 0 {
			roots = append(roots, string(rune('A'+i))+`:\`)
		}
	}
	return roots
}
