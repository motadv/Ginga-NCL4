package presentation

import (
	"slices"
	"strings"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/ncl/document"
)

// graft takes the newly bound node, interface or link into the running tree, so every node it already had keeps its runtime state.
func (c *Control) graft(facts boundary.ActionContext, r boundary.EditRevised) {
	c.publish(boundary.RuntimeChanged{All: true})
	switch r.Edit.Command {
	case boundary.CommandRemoveInterface:
		c.removeInterface(facts, c.treeNode(r.Path), r.Edit.InterfaceID)
	case boundary.CommandRemoveLink:
		c.unlink(c.treeNode(r.Path), r.Removed.Index)
	case boundary.CommandAddLink:
		if r.Replaced != nil {
			c.unlink(c.treeNode(r.Replaced.Composite), r.Replaced.Index)
		}
	}
	c.rebindTree(facts, r.Bound.Body)
}

func (c *Control) rebindTree(facts boundary.ActionContext, bound *document.Node) {
	for _, n := range missingNodes(c.root, bound) {
		c.step(boundary.ActionRequest{Address: boundary.Address{Path: n.Path}, Action: document.Abort,
			EventType: document.EventTypePresentation, ActionContext: boundary.ActionContext{Origin: facts.Origin, Mirrored: facts.Mirrored}})
	}
	c.step(boundary.NodesRemoved{Bound: bound})
}

func (c *Control) nodesRemoved(r boundary.NodesRemoved) {
	removed := missingNodes(c.root, r.Bound)
	for _, n := range removed {
		c.detachNode(n)
	}
	added := c.takeTree(r.Bound)
	c.structureRevised(boundary.StructureRevised{AddedNodes: added, RemovedNodes: removed, Rebound: true})
}

func missingNodes(root, bound *document.Node) []*document.Node {
	var removed []*document.Node
	var findMissing func(*document.Node)
	findMissing = func(n *document.Node) {
		for _, c := range slices.Clone(n.Children) {
			if boundAt(bound, c.Path) == nil {
				removed = append(removed, c)
			} else {
				findMissing(c)
			}
		}
	}
	findMissing(root)
	return removed
}

// takeTree retains surviving node identities so their RuntimeState and frozen Switch resolutions survive an edit.
func (c *Control) takeTree(bound *document.Node) []*document.Node {
	nodes := map[*document.Node]*document.Node{}
	var added []*document.Node
	var take func(*document.Node, *document.Node, bool) *document.Node
	take = func(b, parent *document.Node, inAdded bool) *document.Node {
		n := c.treeNode(b.Path)
		if n == nil {
			n = b
			if !inAdded {
				added = append(added, n)
				inAdded = true
			}
		} else {
			n.Ports, n.Links, n.BindRules, n.DefaultComponent, n.SwitchPorts = b.Ports, b.Links, b.BindRules, b.DefaultComponent, b.SwitchPorts
			n.Properties = b.Properties
			if n.Media != nil && b.Media != nil {
				n.Media.Areas, n.Media.Properties = b.Media.Areas, b.Media.Properties
			}
		}
		nodes[b] = n
		n.Parent = parent
		children := make([]*document.Node, 0, len(b.Children))
		for _, child := range b.Children {
			children = append(children, take(child, n, inAdded))
		}
		n.Children = children
		return n
	}
	c.reindexed(take(bound, nil, false))
	for b, n := range nodes {
		for i := range n.Ports {
			n.Ports[i].Target = nodes[b.Ports[i].Target]
		}
		for i := range n.BindRules {
			n.BindRules[i].Constituent = nodes[b.BindRules[i].Constituent]
		}
		n.DefaultComponent = nodes[b.DefaultComponent]
		for i := range n.SwitchPorts {
			for j := range n.SwitchPorts[i].Mappings {
				m := &n.SwitchPorts[i].Mappings[j]
				m.Member = nodes[m.Member]
			}
		}
	}
	groups := map[*document.ReuseGroup]bool{}
	for _, n := range nodes {
		if g := n.Group; g != nil && !groups[g] {
			groups[g] = true
			if member, ok := nodes[g.Referent]; ok {
				g.Referent = member
			}
			for i, member := range g.Members {
				if own, ok := nodes[member]; ok {
					g.Members[i] = own
				}
			}
		}
	}
	c.state.nodes = map[string]*document.Node{}
	indexNodes(c.root, c.state.nodes)
	return added
}

func boundAt(n *document.Node, path string) *document.Node {
	if n == nil || n.Path == path {
		return n
	}
	for _, c := range n.Children {
		if c.Path == path || strings.HasPrefix(path, c.Path+"/") {
			return boundAt(c, path)
		}
	}
	return nil
}

func (c *Control) treeNode(path string) *document.Node {
	if path == c.root.Path {
		return c.root
	}
	return c.state.nodes[path]
}

func (c *Control) detachNode(node *document.Node) {
	for _, m := range mediaNodes(node) {
		c.releasePreparation(m.Path)
	}
	node.Parent.Children = slices.DeleteFunc(slices.Clone(node.Parent.Children), func(c *document.Node) bool { return c == node })
	node.Walk(func(n *document.Node) {
		delete(c.state.nodes, n.Path)
		c.state.forgetNode(n)
		c.notes.forget(n)
	})
}

func (c *Control) removeNode(node *document.Node) {
	c.detachNode(node)
	c.structureRevised(boundary.StructureRevised{RemovedNodes: []*document.Node{node}})
}

func (c *Control) unlink(owner *document.Node, i int) {
	if link := removeLinkAt(owner, i); link != nil {
		c.structureRevised(boundary.StructureRevised{RemovedLinks: []boundary.OwnedLink{{Owner: owner, Link: link}}})
	}
}

// structureRevised reserves a clock token for every structural revision so concurrent timers stay ordered (ADR editing).
func (c *Control) structureRevised(r boundary.StructureRevised) { c.publishScheduled(r) }

// removeInterface aborts an area before dropping it, so the abort's transition reaches Links first.
func (c *Control) removeInterface(facts boundary.ActionContext, node *document.Node, id string) {
	if node == nil {
		return
	}
	key := presentationKey(document.Anchor(id))
	if node.HasArea(document.Anchor(id)) {
		c.apply(facts, node.Path, key, document.Abort, Commanded)
		c.step(boundary.DropInterface{Path: node.Path, ID: id})
		return
	}
	dropInterface(node, id)
}

func (c *Control) dropInterfaceAt(path, id string) {
	if node := c.state.nodes[path]; node != nil {
		dropInterface(node, id)
	}
}

func dropInterface(n *document.Node, id string) {
	if n.Media != nil {
		n.Media.Areas = slices.DeleteFunc(slices.Clone(n.Media.Areas), func(a document.Area) bool { return a.ID == id })
		n.Media.Properties = slices.DeleteFunc(slices.Clone(n.Media.Properties), func(p document.Property) bool { return p.Name == id })
		return
	}
	n.Ports = slices.DeleteFunc(slices.Clone(n.Ports), func(p document.Port) bool { return p.ID == id })
	n.Properties = slices.DeleteFunc(slices.Clone(n.Properties), func(p document.Property) bool { return p.Name == id })
	n.SwitchPorts = slices.DeleteFunc(slices.Clone(n.SwitchPorts), func(p document.SwitchPort) bool { return p.ID == id })
}

func removeLinkAt(n *document.Node, i int) *document.Link {
	if n == nil || i < 0 || i >= len(n.Links) {
		return nil
	}
	link := n.Links[i]
	n.Links = slices.Delete(slices.Clone(n.Links), i, i+1)
	return link
}

func (c *Control) addRemoteCopy(r boundary.RemoteCopyAdd) {
	authored := c.state.nodes[r.AuthoredPath]
	if authored == nil || authored.Parent == nil || r.Node == nil {
		return
	}
	c.publish(boundary.RuntimeChanged{All: true})
	node := r.Node
	node.Parent = authored.Parent
	authored.Parent.Children = append(slices.Clone(authored.Parent.Children), node)
	indexNodes(node, c.state.nodes)
	var addedLinks []boundary.OwnedLink
	for _, l := range r.Links {
		if l.Owner == nil || l.Link == nil {
			continue
		}
		if owner := c.treeNode(l.Owner.Path); owner != nil {
			owner.Links = append(owner.Links[:len(owner.Links):len(owner.Links)], l.Link)
			addedLinks = append(addedLinks, boundary.OwnedLink{Owner: owner, Link: l.Link})
		}
	}
	c.structureRevised(boundary.StructureRevised{AddedNodes: []*document.Node{node}, AddedLinks: addedLinks})
}

func (c *Control) removeRemoteCopy(facts boundary.ActionContext, r boundary.RemoteCopyRemove) {
	c.publish(boundary.RuntimeChanged{All: true})
	var removedLinks []boundary.OwnedLink
	for _, ref := range r.Links {
		owner := c.treeNode(ref.OwnerPath)
		if owner == nil {
			continue
		}
		for i, link := range owner.Links {
			if link.ID != "" && link.ID == ref.ID {
				if removed := removeLinkAt(owner, i); removed != nil {
					removedLinks = append(removedLinks, boundary.OwnedLink{Owner: owner, Link: removed})
				}
				break
			}
		}
	}
	if len(removedLinks) > 0 {
		c.structureRevised(boundary.StructureRevised{RemovedLinks: removedLinks})
	}
	if r.Abort {
		c.step(routed(boundary.ActionRequest{
			Address: boundary.Address{Path: r.Path}, Action: document.Abort,
			EventType: document.EventTypePresentation, ActionContext: boundary.ActionContext{Origin: facts.Origin, Mirrored: facts.Mirrored},
		}))
	}
	c.step(boundary.RemoveNode{Path: r.Path})
}
