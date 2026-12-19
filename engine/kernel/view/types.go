package view

import "ncl4/engine/ncl/document"

// Font is one <fontFace> of a document's head; the alias lets the composer name it through this package.
type Font = document.Font

// Anchor and the event types let the composer name boundaries through this package.
type Anchor = document.Anchor

// AddressedAnchor lets the composer read a property a module addresses.
type AddressedAnchor = document.AddressedAnchor

// Node and EventKey let the Kernel answer runtime reads through this package, without importing ncl/document.
type Node = document.Node
type EventKey = document.EventKey

const (
	StateSleeping     = document.StateSleeping
	CurrentTimeAnchor = document.CurrentTimeAnchor
)

const (
	EventTypePresentation = document.EventTypePresentation
	EventTypeAttribution  = document.EventTypeAttribution
)

// OutputNode is one Nested document node the parent's Output publishes under its media's path.
type OutputNode struct {
	Path, Type, MIME, Src, Device, DeviceID string
}
