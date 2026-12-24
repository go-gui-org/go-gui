//go:build linux

package atspi

import (
	"errors"
	"slices"
	"strconv"

	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/introspect"

	"github.com/go-gui-org/go-gui/gui"
)

// The D-Bus objects of the bridge. Each interface of at-spi2-core's xml/ files
// is one Go type, because their method names overlap. The handlers read the
// bridge's records under mu.

// obj is one object: a node, the frame or the application root.
type obj struct {
	b  *Bridge
	id int
}

type (
	accessible  struct{ obj }
	action      struct{ obj }
	component   struct{ obj }
	value       struct{ obj }
	application struct{ obj }
	properties  struct{ obj }
)

// relation and actionInfo are the element types of GetRelationSet and
// GetActions.
type relation struct {
	Type    uint32
	Targets []objRef
}

type actionInfo struct{ Name, Description, KeyBinding string }

// rect is GetExtents' (iiii).
type rect struct{ X, Y, Width, Height int32 }

const (
	layerWidget = 3 // ATSPI_LAYER_WIDGET
	layerWindow = 7 // ATSPI_LAYER_WINDOW
)

func objectPath(id int) dbus.ObjectPath {
	switch id {
	case idRoot:
		return rootPath
	case idFrame:
		return framePath
	case idNone:
		return nullPath
	}
	return dbus.ObjectPath("/org/gui/a11y/" + strconv.Itoa(id/roleSlots) +
		"_" + strconv.Itoa(id%roleSlots))
}

// ref is the reference to one of the bridge's objects. Called under mu.
func (b *Bridge) ref(id int) objRef {
	if id == idNone {
		return objRef{"", nullPath}
	}
	return objRef{b.busName, objectPath(id)}
}

// frameName is the window title, or the program name of a window without one.
// Called under mu.
func (b *Bridge) frameName() string {
	if b.title != "" {
		return b.title
	}
	return b.appName
}

// live reports whether the object is in the current tree. Called under mu.
func (b *Bridge) live(id int) bool {
	i := id / roleSlots
	return id >= 0 && i < len(b.tree.ids) && b.tree.ids[i] == id
}

// record returns what object id answers with. Called under mu.
func (b *Bridge) record(id int) object {
	switch id {
	case idRoot:
		return object{name: b.appName, state: atspiState(gui.AccessStateNone, false)}
	case idFrame:
		o := object{
			name: b.frameName(), parent: idRoot,
			state: atspiState(gui.AccessStateNone, false),
		}
		if b.active {
			setBit(&o.state, stateActive)
		}
		// The frame spans its children.
		for _, kid := range b.tree.children(len(b.tree.ids)) {
			k := b.objs[kid]
			o.w, o.h = max(o.w, k.x+k.w), max(o.h, k.y+k.h)
		}
		return o
	}
	return b.objs[id]
}

// childIDs returns the object numbers of id's children. Called under mu.
func (b *Bridge) childIDs(id int) []int {
	switch {
	case id == idRoot:
		return []int{idFrame}
	case id == idFrame:
		return b.tree.children(len(b.tree.ids))
	case b.live(id):
		return b.tree.children(id / roleSlots)
	}
	return nil
}

// read returns the record of the object.
func (o obj) read() object {
	o.b.mu.Lock()
	defer o.b.mu.Unlock()
	return o.b.record(o.id)
}

// atspiRoleOf returns the AT-SPI role number and name of the object.
func (o obj) atspiRoleOf() (uint32, string) {
	switch o.id {
	case idRoot:
		return roleApplication, "application"
	case idFrame:
		return roleFrame, "frame"
	}
	r := int(o.read().role)
	if r <= 0 || r >= len(atspiRole) {
		return roleInvalid, "unknown"
	}
	return atspiRole[r], atspiRoleName[r]
}

// interfaces lists the AT-SPI interfaces the object has.
func (o obj) interfaces() []string {
	switch o.id {
	case idRoot:
		return []string{ifaceAccessible, ifaceApplication}
	case idFrame:
		return []string{ifaceAccessible, ifaceComponent}
	}
	list := []string{ifaceAccessible, ifaceComponent}
	role := o.read().role
	if len(actions(role)) > 0 {
		list = append(list, ifaceAction)
	}
	if hasValue(role) {
		list = append(list, ifaceValue)
	}
	return list
}

func hasValue(r gui.AccessRole) bool {
	return r == gui.AccessRoleSlider || r == gui.AccessRoleProgressBar ||
		r == gui.AccessRoleScrollBar
}

type namedAction struct {
	name string
	id   int
}

var (
	sliderActions = []namedAction{
		{"press", gui.A11yActionPress}, {"increment", gui.A11yActionIncrement},
		{"decrement", gui.A11yActionDecrement}, {"confirm", gui.A11yActionConfirm},
		{"cancel", gui.A11yActionCancel},
	}
	widgetActions = []namedAction{
		{"press", gui.A11yActionPress}, {"confirm", gui.A11yActionConfirm},
		{"cancel", gui.A11yActionCancel},
	}
)

// actions lists what a widget of role r can be asked to do.
func actions(r gui.AccessRole) []namedAction {
	switch r {
	case gui.AccessRoleNone, gui.AccessRoleStaticText, gui.AccessRoleImage:
		return nil
	case gui.AccessRoleSlider:
		return sliderActions
	}
	return widgetActions
}

// --- Accessible ---

func (a accessible) GetChildAtIndex(index int32) (objRef, *dbus.Error) {
	a.b.mu.Lock()
	defer a.b.mu.Unlock()
	kids := a.b.childIDs(a.id)
	if index < 0 || int(index) >= len(kids) {
		return a.b.ref(idNone), nil
	}
	return a.b.ref(kids[index]), nil
}

func (a accessible) GetChildren() ([]objRef, *dbus.Error) {
	a.b.mu.Lock()
	defer a.b.mu.Unlock()
	refs := []objRef{}
	for _, id := range a.b.childIDs(a.id) {
		refs = append(refs, a.b.ref(id))
	}
	return refs, nil
}

func (a accessible) GetIndexInParent() (int32, *dbus.Error) {
	a.b.mu.Lock()
	defer a.b.mu.Unlock()
	switch {
	case a.id == idFrame:
		return 0, nil
	case a.b.live(a.id):
		return int32(a.b.tree.pos[a.id/roleSlots]), nil
	}
	return -1, nil
}

func (a accessible) GetRelationSet() ([]relation, *dbus.Error) { return []relation{}, nil }

func (a accessible) GetRole() (uint32, *dbus.Error) {
	role, _ := a.atspiRoleOf()
	return role, nil
}

func (a accessible) GetRoleName() (string, *dbus.Error) {
	_, name := a.atspiRoleOf()
	return name, nil
}

func (a accessible) GetLocalizedRoleName() (string, *dbus.Error) {
	_, name := a.atspiRoleOf()
	return name, nil
}

func (a accessible) GetState() ([]uint32, *dbus.Error) {
	bits := a.read().state
	return bits[:], nil
}

func (a accessible) GetAttributes() (map[string]string, *dbus.Error) {
	return map[string]string{"toolkit": "go-gui"}, nil
}

func (a accessible) GetApplication() (objRef, *dbus.Error) {
	a.b.mu.Lock()
	defer a.b.mu.Unlock()
	return a.b.ref(idRoot), nil
}

func (a accessible) GetInterfaces() ([]string, *dbus.Error) { return a.interfaces(), nil }

// --- Action ---

func (a action) at(index int32) (namedAction, bool) {
	list := actions(a.read().role)
	if index < 0 || int(index) >= len(list) {
		return namedAction{}, false
	}
	return list[index], true
}

func (a action) GetName(index int32) (string, *dbus.Error) {
	n, _ := a.at(index)
	return n.name, nil
}

func (a action) GetLocalizedName(index int32) (string, *dbus.Error) {
	return a.GetName(index)
}

func (a action) GetDescription(int32) (string, *dbus.Error) { return "", nil }

func (a action) GetKeyBinding(int32) (string, *dbus.Error) { return "", nil }

func (a action) GetActions() ([]actionInfo, *dbus.Error) {
	list := []actionInfo{}
	for _, n := range actions(a.read().role) {
		list = append(list, actionInfo{Name: n.name})
	}
	return list, nil
}

func (a action) DoAction(index int32) (bool, *dbus.Error) {
	n, ok := a.at(index)
	a.b.mu.Lock()
	callback, live := a.b.actionCallback, a.b.live(a.id)
	a.b.mu.Unlock()
	if !ok || !live || callback == nil {
		return false, nil
	}
	callback(n.id, a.id/roleSlots)
	return true, nil
}

// --- Component ---

// The coordinates are those of the window, in logical units, whatever
// coord_type a client asks for. Screen coordinates are not yet supported.

func (c component) GetExtents(uint32) (rect, *dbus.Error) {
	o := c.read()
	return rect{o.x, o.y, o.w, o.h}, nil
}

func (c component) GetPosition(uint32) (int32, int32, *dbus.Error) {
	o := c.read()
	return o.x, o.y, nil
}

func (c component) GetSize() (int32, int32, *dbus.Error) {
	o := c.read()
	return o.w, o.h, nil
}

func (c component) Contains(x, y int32, _ uint32) (bool, *dbus.Error) {
	o := c.read()
	return x >= o.x && y >= o.y && x < o.x+o.w && y < o.y+o.h, nil
}

func (c component) GetAccessibleAtPoint(x, y int32, _ uint32) (objRef, *dbus.Error) {
	c.b.mu.Lock()
	defer c.b.mu.Unlock()
	// Later children paint over earlier ones.
	for _, id := range slices.Backward(c.b.childIDs(c.id)) {
		o := c.b.record(id)
		if x >= o.x && y >= o.y && x < o.x+o.w && y < o.y+o.h {
			return c.b.ref(id), nil
		}
	}
	return c.b.ref(idNone), nil
}

func (c component) GetLayer() (uint32, *dbus.Error) {
	if c.id == idFrame {
		return layerWindow, nil
	}
	return layerWidget, nil
}

func (component) GetMDIZOrder() (int16, *dbus.Error) { return 0, nil }
func (component) GrabFocus() (bool, *dbus.Error)     { return false, nil }
func (component) GetAlpha() (float64, *dbus.Error)   { return 1, nil }
func (component) SetExtents(_, _, _, _ int32, _ uint32) (bool, *dbus.Error) {
	return false, nil
}
func (component) SetPosition(_, _ int32, _ uint32) (bool, *dbus.Error) { return false, nil }
func (component) SetSize(_, _ int32) (bool, *dbus.Error)               { return false, nil }
func (component) ScrollTo(uint32) (bool, *dbus.Error)                  { return false, nil }
func (component) ScrollToPoint(uint32, int32, int32) (bool, *dbus.Error) {
	return false, nil
}

// --- Application ---

func (application) GetLocale(uint32) (string, *dbus.Error) { return "", nil }

// GetApplicationBusAddress is empty: there is no peer-to-peer bus.
func (application) GetApplicationBusAddress() (string, *dbus.Error) { return "", nil }

// --- Cache ---

// cacheItem is one entry of the Cache interface, ((so)(so)(so)iiassusau).
type cacheItem struct {
	Object, Application, Parent objRef
	Index, ChildCount           int32
	Interfaces                  []string
	Name                        string
	Role                        uint32
	Description                 string
	States                      []uint32
}

const (
	cachePath  = "/org/a11y/atspi/cache"
	ifaceCache = "org.a11y.atspi.Cache"
)

type cache struct{}

// GetItems returns no items, so that libatspi asks each object instead. A
// client that gets an error here logs a warning for every application.
func (cache) GetItems() ([]cacheItem, *dbus.Error) { return []cacheItem{}, nil }

func exportCache(conn *dbus.Conn) {
	_ = conn.Export(cache{}, cachePath, ifaceCache)
}

// --- Properties ---

// propNames lists the properties of each interface.
var propNames = map[string][]string{
	ifaceAccessible: {
		"version", "Name", "Description", "Parent", "ChildCount", "Locale",
		"AccessibleId", "HelpText",
	},
	ifaceAction:    {"version", "NActions"},
	ifaceComponent: {"version"},
	ifaceValue: {
		"version", "MinimumValue", "MaximumValue", "MinimumIncrement",
		"CurrentValue", "Text",
	},
	ifaceApplication: {
		"ToolkitName", "Version", "ToolkitVersion", "AtspiVersion",
		"InterfaceVersion", "Id",
	},
}

// property returns one property of the object. Called under mu.
func (p properties) property(iface, name string) (any, bool) {
	if !slices.Contains(propNames[iface], name) {
		return nil, false
	}
	switch name {
	case "version", "InterfaceVersion":
		return uint32(1), true
	}
	b := p.b
	switch iface {
	case ifaceApplication:
		if p.id != idRoot {
			return nil, false
		}
		switch name {
		case "ToolkitName":
			return "go-gui", true
		case "AtspiVersion":
			return "2.1", true
		case "Id":
			return b.appID, true
		}
		return "", true
	case ifaceAccessible:
		o := b.record(p.id)
		switch name {
		case "Name":
			return o.name, true
		case "Description":
			return o.desc, true
		case "Parent":
			if p.id == idRoot {
				return b.desktop, true
			}
			return b.ref(o.parent), true
		case "ChildCount":
			return int32(len(b.childIDs(p.id))), true
		}
		return "", true
	case ifaceAction:
		return int32(len(actions(b.record(p.id).role))), true
	case ifaceValue:
		o := b.record(p.id)
		switch name {
		case "MinimumValue":
			return o.min, true
		case "MaximumValue":
			return o.max, true
		case "CurrentValue":
			return o.value, true
		case "Text":
			return "", true
		}
		return float64(0), true // MinimumIncrement is unspecified.
	}
	return nil, false
}

var (
	errUnknownProperty = dbus.NewError("org.freedesktop.DBus.Error.UnknownProperty", nil)
	errReadOnly        = dbus.NewError("org.freedesktop.DBus.Error.PropertyReadOnly", nil)
)

// Get implements org.freedesktop.DBus.Properties.Get.
func (p properties) Get(iface, name string) (dbus.Variant, *dbus.Error) {
	p.b.mu.Lock()
	defer p.b.mu.Unlock()
	v, ok := p.property(iface, name)
	if !ok {
		return dbus.Variant{}, errUnknownProperty
	}
	return dbus.MakeVariant(v), nil
}

// GetAll implements org.freedesktop.DBus.Properties.GetAll.
func (p properties) GetAll(iface string) (map[string]dbus.Variant, *dbus.Error) {
	p.b.mu.Lock()
	defer p.b.mu.Unlock()
	all := map[string]dbus.Variant{}
	for _, name := range propNames[iface] {
		if v, ok := p.property(iface, name); ok {
			all[name] = dbus.MakeVariant(v)
		}
	}
	return all, nil
}

// Set implements org.freedesktop.DBus.Properties.Set. The registry sets the
// application's Id; every other property is read-only.
func (p properties) Set(iface, name string, v dbus.Variant) *dbus.Error {
	id, ok := v.Value().(int32)
	if p.id != idRoot || iface != ifaceApplication || name != "Id" {
		return errReadOnly
	}
	if !ok {
		return dbus.MakeFailedError(errors.New("the Id property is an int32"))
	}
	p.b.mu.Lock()
	defer p.b.mu.Unlock()
	p.b.appID = id
	return nil
}

// --- Export ---

// export publishes object id and its introspection data. A node's object
// carries only the interfaces its role has; the role is part of its number, so
// it never changes.
func (b *Bridge) export(conn *dbus.Conn, id int) {
	if b.exported[id] {
		return
	}
	b.exported[id] = true
	path := objectPath(id)
	o := obj{b: b, id: id}

	handlers := map[string]any{ifaceAccessible: accessible{o}}
	switch id {
	case idRoot:
		handlers[ifaceApplication] = application{o}
	case idFrame:
		handlers[ifaceComponent] = component{o}
	default:
		handlers[ifaceComponent] = component{o}
		role := gui.AccessRole(id % roleSlots)
		if len(actions(role)) > 0 {
			handlers[ifaceAction] = action{o}
		}
		if hasValue(role) {
			handlers[ifaceValue] = value{o}
		}
	}

	intro := introspect.Node{
		Name:       string(path),
		Interfaces: []introspect.Interface{introspect.IntrospectData, propertiesData},
	}
	for iface, h := range handlers {
		_ = conn.Export(h, path, iface)
		intro.Interfaces = append(intro.Interfaces, introspect.Interface{
			Name:       iface,
			Methods:    introspect.Methods(h),
			Properties: propertyData(iface),
		})
	}
	_ = conn.Export(properties{o}, path, ifaceProperties)
	_ = conn.Export(introspect.NewIntrospectable(&intro), path,
		"org.freedesktop.DBus.Introspectable")
}

const ifaceProperties = "org.freedesktop.DBus.Properties"

var propertiesData = introspect.Interface{
	Name:    ifaceProperties,
	Methods: introspect.Methods(properties{}),
}

// propertyData describes the properties of iface for introspection.
func propertyData(iface string) []introspect.Property {
	var list []introspect.Property
	for _, name := range propNames[iface] {
		sig, access := "s", "read"
		switch name {
		case "version", "InterfaceVersion":
			sig = "u"
		case "Parent":
			sig = "(so)"
		case "ChildCount", "NActions":
			sig = "i"
		case "Id":
			sig, access = "i", "readwrite"
		case "MinimumValue", "MaximumValue", "MinimumIncrement", "CurrentValue":
			sig = "d"
		}
		list = append(list, introspect.Property{Name: name, Type: sig, Access: access})
	}
	return list
}

// exportNew exports the node objects of the current tree. Called under mu.
func (b *Bridge) exportNew(conn *dbus.Conn) {
	for _, id := range b.tree.ids {
		b.export(conn, id)
	}
}
