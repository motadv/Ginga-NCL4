package boundary

import "ncl4/engine/ncl/document"

// RemoteDevicesChanged asks the Remote devices module to reconcile its copies after a device class changed.
type RemoteDevicesChanged struct {
	Class   string
	Devices []RemoteDevice
}

// RouteRemoteAction asks the Remote devices module where an action on a placed node goes (A.3.20.4 p.160).
type RouteRemoteAction struct {
	Request ActionRequest
}

// RemoteTarget is one node and interface an action reaches.
type RemoteTarget struct {
	Path      string
	Interface string
}

// RemoteRouted says Remote devices owns the action and names where it goes; no Targets ignores it,
// as A.3.20.4 p.161 ignores Link actions on a node with no device.
type RemoteRouted struct {
	Request ActionRequest
	Targets []RemoteTarget
}

// RemoteCopyLink is one copied Link and the composition that owns it.
type RemoteCopyLink struct {
	Owner *document.Node
	Link  *document.Link
}

// RemoteCopyAdd asks Presentation control to graft a copy beside its authored node and index its copied Links.
type RemoteCopyAdd struct {
	AuthoredPath string
	Node         *document.Node
	Links        []RemoteCopyLink
}

// RemoteLinkRef names a copied Link by the composition that owns it and its id.
type RemoteLinkRef struct {
	OwnerPath string
	ID        string
}

// RemoteCopyRemove asks Presentation control to drop a copy and the Links copied for it.
type RemoteCopyRemove struct {
	AuthoredPath string
	Path         string
	Links        []RemoteLinkRef
	// Abort aborts the copy first, as a device that leaves does (Table A.34).
	Abort bool
}

// ReadingLink names an authored Link that reads a placed node, by its owner and its id, or its place when unnamed.
type ReadingLink struct {
	OwnerPath string
	ID        string
	Index     int
}

// ReadingLinkHeld holds a ReadingLink while the node's Placement is a class, as its copies read the node instead (A.3.20.4 p.160).
type ReadingLinkHeld struct{ Link ReadingLink }

// ReadingLinkUnheld lets a ReadingLink fire again once the node's Placement is the Base device.
type ReadingLinkUnheld struct{ Link ReadingLink }

func (RemoteDevicesChanged) kernelRequest() {}
func (RouteRemoteAction) kernelRequest()    {}
func (RemoteRouted) kernelRequest()         {}
func (RemoteCopyAdd) kernelRequest()        {}
func (RemoteCopyRemove) kernelRequest()     {}
func (ReadingLinkHeld) kernelRequest()      {}
func (ReadingLinkUnheld) kernelRequest()    {}

func (RemoteDevicesChanged) Name() string { return "remote-devices-changed" }
func (RouteRemoteAction) Name() string    { return "route-remote-action" }
func (RemoteRouted) Name() string         { return "remote-routed" }
func (RemoteCopyAdd) Name() string        { return "remote-copy-add" }
func (RemoteCopyRemove) Name() string     { return "remote-copy-remove" }
func (ReadingLinkHeld) Name() string      { return "reading-link-held" }
func (ReadingLinkUnheld) Name() string    { return "reading-link-unheld" }
