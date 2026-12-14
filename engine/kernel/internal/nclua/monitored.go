package nclua

import (
	"slices"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/kernel/view"
	"ncl4/engine/ncl/document"
)

func monitored(v view.Presentation, path string) []boundary.MonitoredEvent {
	var events []boundary.MonitoredEvent
	node := scriptNode(v, path)
	if node == nil {
		return events
	}
	for _, a := range boundAnchors(node, v.Addressing()) {
		if area := a.Area(); area != nil {
			events = append(events, boundary.MonitoredEvent{Type: document.EventTypePresentation, Name: area.CodeLabel()})
		} else if v.Addressing().IsProperty(a) {
			events = append(events, boundary.MonitoredEvent{Type: document.EventTypeAttribution, Name: string(a.Anchor())})
		}
	}
	return events
}
func boundAnchors(node *document.Node, addressing document.Addressing) []document.AddressedAnchor {
	var compositions []*document.Node
	for c := node.Parent; c != nil; c = c.Parent {
		compositions = append([]*document.Node{c}, compositions...)
	}
	var anchors []document.AddressedAnchor
	for _, c := range compositions {
		for _, l := range c.Links {
			if l.Connector == nil {
				continue
			}
			for _, b := range l.Binds {
				for _, a := range addressing.Candidates(c.Component(b.Component), b.Interface) {
					if a.Node() == node && a.Anchor() != document.LambdaAnchor && !slices.Contains(anchors, a) {
						anchors = append(anchors, a)
					}
				}
			}
		}
	}
	return anchors
}
