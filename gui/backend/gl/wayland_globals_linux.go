//go:build linux && !js && !android && (amd64 || arm64)

package gl

// destroyOptionalGlobals frees the optional globals, with the destructor
// request each has, so the compositor frees its side too.
func (d *wlDisplay) destroyOptionalGlobals() {
	if d.shm.Valid() {
		if d.shm.Version() >= 2 {
			d.shm.Release()
		} else {
			d.shm.DestroyProxy()
		}
	}
	if d.cursorShape.Valid() {
		d.cursorShape.Destroy()
	}
	if d.dataMgr.Valid() {
		d.dataMgr.DestroyProxy() // the interface has no destructor
	}
	if d.primaryMgr.Valid() {
		d.primaryMgr.Destroy()
	}
	if d.decoMgr.Valid() {
		d.decoMgr.Destroy()
	}
	if d.viewporter.Valid() {
		d.viewporter.Destroy()
	}
	if d.fracMgr.Valid() {
		d.fracMgr.Destroy()
	}
	if d.textInputMgr.Valid() {
		d.textInputMgr.Destroy()
	}
	if d.activation.Valid() {
		d.activation.Destroy()
	}
	if d.xdgOutputMgr.Valid() {
		d.xdgOutputMgr.Destroy()
	}
	d.keepAwake.destroy()
}
