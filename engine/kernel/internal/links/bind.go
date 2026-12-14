package links

import (
	"ncl4/engine/kernel/boundary"
	"ncl4/engine/ncl/document"
)

func (pl preparedLink) addressedAnchor(i int, addressing document.Addressing) (document.AddressedAnchor, bool) {
	if pl.Binds[i].Void {
		return document.AddressedAnchor{}, false
	}
	return addressing.Reading(pl.BindNodes[i], pl.Binds[i].Interface)
}

func (pl preparedLink) candidateEvents(i int, addressing document.Addressing) []boundary.TriggerEvent {
	if pl.Binds[i].Void {
		return nil
	}
	var keys []boundary.TriggerEvent
	for _, a := range addressing.Candidates(pl.BindNodes[i], pl.Binds[i].Interface) {
		keys = append(keys, boundary.TriggerEvent{ComponentPath: a.Node().Path, Anchor: a.Anchor()})
	}
	return keys
}
