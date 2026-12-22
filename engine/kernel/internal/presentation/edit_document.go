package presentation

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/ncl/document"
)

func (c *Control) stopDocument(facts boundary.ActionContext) {
	c.documentStopping()
	c.fail(c.stopNode(facts, c.root))
	c.handleFor(c.root).PrePaused = nil
	c.publishScheduled(boundary.DocumentStopped{})
	c.releasePreparations()
}

func (c *Control) releasePreparations() {
	for _, n := range mediaNodes(c.root) {
		c.releasePreparation(n.Path)
	}
}

func (c *Control) startDocument(interfaceID string, startTime time.Time, bound *document.Document) error {
	if state := c.documentState(); state != document.StateSleeping {
		return fmt.Errorf("the document is %s", state.NCLName())
	}
	if interfaceID != "" && !slices.ContainsFunc(bound.Body.Ports, func(p document.Port) bool { return p.ID == interfaceID }) {
		return fmt.Errorf("the <body> has no port %q", interfaceID)
	}
	c.releasePreparations()
	c.present(bound)
	return c.askBodyStart(interfaceID, startTime)
}

func (c *Control) askBodyStart(interfaceID string, startTime time.Time) error {
	c.ask(boundary.HoldBodyStart{Interface: interfaceID, StartTime: startTime})
	return nil
}

func (c *Control) documentState() document.EventState {
	return c.readView().derivedState(c.root)
}

func (c *Control) pauseDocument(facts boundary.ActionContext) error {
	if state := c.documentState(); state != document.StateOccurring {
		return fmt.Errorf("the document is %s, not occurring", state.NCLName())
	}
	// The body's own Event may sleep while its children occur, so the document's state decides.
	return c.pauseContext(facts, c.root)
}

func (c *Control) resumeDocument(facts boundary.ActionContext) error {
	if c.handleFor(c.root).PrePaused == nil {
		return fmt.Errorf("the document is not paused")
	}
	return c.resumeNode(facts, c.root)
}

func (c *Control) present(bound *document.Document) {
	c.presentBound(bound)
	c.documentStarted()
}

// documentStarted is the one fact of a document starting, the first run's and a restart's alike (A.3.22.2 p.171).
func (c *Control) documentStarted() { c.publishScheduled(boundary.DocumentStarted{}) }

// documentStopping is the one fact of a document beginning to stop, by stopDocument or by clearing the app (A.3.22.2 p.172).
func (c *Control) documentStopping() { c.publishScheduled(boundary.DocumentStopping{}) }

func (c *Control) presentBound(bound *document.Document) {
	application := c.applicationGroup()
	c.publish(boundary.RuntimeChanged{All: true})
	c.state.switches = emptySwitchState()
	// The Addressing reads the Switch choices, not the tree, so it is dropped only because these are new choices.
	c.addressing = nil
	c.state.bound = bound
	c.rebound()
	c.state.nodes = make(map[string]*document.Node)
	c.state.model = runtimeModel{}
	indexNodes(c.root, c.state.nodes)
	c.recordSettings(application)
}

func indexNodes(n *document.Node, byPath map[string]*document.Node) {
	n.Walk(func(node *document.Node) {
		if node.Path != "" {
			byPath[node.Path] = node
		}
	})
}

func mediaNodes(n *document.Node) []*document.Node {
	var medias []*document.Node
	// A media is a leaf in the bound tree, so descending past one never adds another media.
	n.Walk(func(node *document.Node) {
		if node.Media != nil {
			medias = append(medias, node)
		}
	})
	return medias
}

func (c *Control) commandDocument(facts boundary.ActionContext, r boundary.DocumentCommanded) error {
	switch r.Command {
	case boundary.CommandStopDocument:
		c.stopDocument(facts)
		return nil
	case boundary.CommandStartDocument:
		err := c.startDocument(r.InterfaceID, r.StartTime, r.Bound)
		if err == nil {
			for _, d := range r.Warnings {
				c.raise(d)
			}
		}
		return err
	case boundary.CommandPauseDocument:
		return c.pauseDocument(facts)
	}
	return c.resumeDocument(facts)
}

func (c *Control) editProperty(facts boundary.ActionContext, r boundary.PropertyEdited) error {
	a, err := c.propertyAnchor(r.Path, r.Property)
	if err != nil {
		return err
	}
	return c.setRepeating(facts, a, r.Value, 0, 0)
}

func (c *Control) checkProperty(r boundary.PropertyChecked) error {
	a, err := c.propertyAnchor(r.Path, r.Property)
	if err != nil {
		return err
	}
	return c.ruleRefusal(a, r.Value)
}

func (c *Control) propertyAnchor(path, property string) (document.AddressedAnchor, error) {
	n := c.state.nodes[path]
	if n == nil {
		return document.AddressedAnchor{}, fmt.Errorf("no node is at %s", path)
	}
	return c.actingAddressing().Edited(n, property)
}

func (c *Control) applyRevision(facts boundary.ActionContext, r boundary.EditRevised) error {
	if r.Bound != nil {
		c.graft(facts, r)
	}
	for _, d := range r.Warnings {
		c.raise(d)
	}
	return nil
}

func (c *Control) recordSettings(application map[string]string) {
	if n := c.state.settingsNode(); n != nil {
		rt := c.handleFor(n)
		for name, value := range boundary.SettingDefaults {
			if c.readView().property(n, name) == "" {
				c.setProperty(rt, name, value)
			}
		}
		for _, name := range slices.Sorted(maps.Keys(application)) {
			c.setProperty(rt, name, application[name])
		}
	}
}

// applicationGroup is what a presented settings node holds of the application group, which outlives the document's presentation (A.3.5 p.112).
func (c *Control) applicationGroup() map[string]string {
	n := c.state.settingsNode()
	if n == nil {
		return nil
	}
	group := map[string]string{}
	for name, value := range c.readView().Values(n.Path) {
		if strings.HasPrefix(name, boundary.ApplicationGroup) {
			group[name] = value
		}
	}
	return group
}
