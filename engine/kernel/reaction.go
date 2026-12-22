package kernel

import (
	"context"
	"slices"

	"ncl4/engine/kernel/boundary"
)

// reactionTable's row order is the order modules hear a message in; Emit and Failed have no row, as they are for the Shell.
var reactionTable = []ReactionRow{
	{"nodes-published", []string{"output"}},
	{"start-released", []string{"displayhold"}},
	{"playhead-released", []string{"contenttime"}},
	{"cause-reached", []string{"composer"}},
	{"run", []string{"presentation"}},
	{"act", []string{"presentation"}},
	{"player-input", []string{"presentation"}},
	{"reserve-work", []string{"presentation"}},
	{"key-input", []string{"interaction"}},
	{"edit-input", []string{"editing"}},
	{"display-input", []string{"displayhold"}},
	{"display-timing", []string{"displayhold"}},
	{"recognition-input", []string{"interaction"}},
	{"script-input", []string{"nclua"}},
	{"preparation-input", []string{"preparation"}},
	{"runtime-changed", []string{"output"}},
	{"transition-recorded", []string{"composer", "output"}},

	{"advance", []string{"presentation"}},
	{"clear", []string{"composer", "presentation"}},
	{"devices-changed", []string{"remotedevices", "settings"}},
	{"users-changed", []string{"contextmanager"}},
	{"sealed", []string{"output"}},
	{"withdraw", []string{"output"}},

	// Content time updates repetitions ahead of Links; Presentation control derives parent composites last (one-ordered-reaction).
	// Editing only notes that a presentation began, which nothing else in the Reaction reads, so its place does not matter.
	{"transitioned", []string{"preparation", "contenttime", "links", "nclua", "nesteddocuments", "remotedevices", "displayhold", "output", "editing", "presentation"}},
	{"settled", []string{"interaction", "settings"}},
	// Content time handles pending restarts and held descendant delays ahead of Links' suspension; Interaction holds Focus on body start (A.4.3).
	{"action-instructed", []string{"contenttime", "links", "interaction"}},
	{"cascade-ended", []string{"contenttime", "links", "interaction"}},
	{"action-derived", []string{"contenttime", "links"}},
	// The lifetimes of the application and of its document (A.3.5 p.112, A.3.22.2 p.172). On a start, Content time,
	// Interaction, NCLua and Links forget the last presentation before Remote devices copies into the new one, whose Links
	// must hear the copies; Settings sends its snapshot after NCLua closed the last scripts. The other listeners touch
	// nothing another one reads, so their order does not matter.
	{"application-started", []string{"settings"}},
	{"document-started", []string{"output", "contenttime", "interaction", "nclua", "settings", "links", "preparation", "displayhold", "remotedevices", "nesteddocuments", "editing", "gradualattributions"}},
	{"document-stopping", []string{"displayhold", "editing", "interaction"}},
	{"document-stopped", []string{"output", "contenttime", "interaction"}},
	{"application-finished", []string{"displayhold"}},
	// A structural edit or Remote devices copy change (ADR editing). Links refreshes its index before Remote devices
	// reconciles, so copy additions avoid reindexing and copy-drop aborts see the updated index; the first three update
	// only local state, so their relative order does not matter.
	// NCLua comes last, so a script's monitored anchors follow a rebound tree after Remote devices reconciled its copies.
	{"structure-revised", []string{"links", "contenttime", "preparation", "remotedevices", "nesteddocuments", "nclua", "gradualattributions"}},

	// Nested documents: the media's transitions step the child inside the parent's Reaction, and the child's changes mirror back.
	{"nested-changed", []string{"nesteddocuments"}},
	{"nested-keyed", []string{"nesteddocuments"}},
	// The module places an added media's document before the composer opens its Kernel state.
	{"nested-added", []string{"nesteddocuments", "composer"}},
	// The composer itself steps a child Kernel State, which no module can reach.
	{"nested-step", []string{"composer"}},
	{"nested-key-step", []string{"composer"}},
	{"nested-input", []string{"composer"}},
	{"set-nested-property", []string{"composer"}},
	{"nested-due", []string{"composer"}},

	// Presentation control's own steps: every transition is applied by one request, runs its
	// consequences in a second, and closes in a third, so no step calls the composer (one-ordered-reaction).
	{"apply", []string{"presentation"}},
	{"applied", []string{"composer", "presentation"}},
	{"transition-done", []string{"composer", "presentation"}},
	{"present", []string{"presentation"}},
	{"present-member", []string{"presentation"}},
	{"start-area", []string{"presentation"}},
	{"take-start", []string{"presentation"}},
	{"settle-shown", []string{"presentation"}},
	{"derive", []string{"presentation"}},
	{"children-commanded", []string{"presentation"}},
	{"remove-node", []string{"presentation"}},
	{"drop-interface", []string{"presentation"}},
	{"nodes-removed", []string{"presentation"}},

	{"triggered", []string{"links"}},
	{"recognized", []string{"links"}},
	{"reading-link-held", []string{"links"}},
	{"reading-link-unheld", []string{"links"}},
	{"diagnosed", []string{"composer"}},
	{"action", []string{"presentation"}},
	{"link-delayed", []string{"links"}},
	{"link-delay-elapsed", []string{"links"}},
	{"link-work", []string{"composer"}},

	// Presentation instance facts come while the transition is applied, before Applied, so Presentation control reads a current playhead (one-ordered-reaction).
	{"instance-started", []string{"contenttime"}},
	{"instance-paused", []string{"contenttime"}},
	{"instance-resumed", []string{"contenttime"}},
	{"instance-ended", []string{"contenttime"}},
	{"main-event-chosen", []string{"contenttime"}},
	{"instance-start-settled", []string{"contenttime"}},
	{"seek-content", []string{"contenttime"}},
	{"content-seek-taken", []string{"presentation"}},
	// Interaction moves Focus on a set of application.currentFocus; Content time's clock does not read Focus, so the order does not matter.
	{"property-changed", []string{"contenttime", "interaction"}},
	{"content-elapsed", []string{"contenttime"}},
	{"content-transition", []string{"presentation"}},
	{"content-outlasted", []string{"presentation"}},

	// Presentation control owns a Gradual attribution's value and the Gradual attributions module its end, which it asks the owner to apply (ADR gradual-attribution).
	{"gradual-attribution-started", []string{"gradualattributions"}},
	{"gradual-attribution-paused", []string{"gradualattributions"}},
	{"gradual-attribution-resumed", []string{"gradualattributions"}},
	{"gradual-attribution-ended", []string{"gradualattributions"}},
	{"gradual-attribution-elapsed", []string{"gradualattributions"}},
	{"end-gradual-attribution", []string{"presentation"}},

	{"set-content-repetitions", []string{"contenttime"}},
	{"content-restart", []string{"presentation"}},

	// Remote devices adds and drops copies beside their authored node, and holds the Links that read it while its Placement is a class.
	{"remote-copy-add", []string{"presentation"}},
	{"remote-copy-remove", []string{"presentation"}},
	{"remote-routed", []string{"presentation"}},
	{"remote-devices-changed", []string{"remotedevices"}},
	{"route-remote-action", []string{"remotedevices"}},

	// Preparation decides an action and asks the transition owner for what it makes, then follows each transition into the buffer.
	{"act-on-preparation", []string{"preparation"}},
	{"preparation-release-asked", []string{"preparation"}},
	{"release-preparations", []string{"preparation"}},
	{"preparation-transition", []string{"presentation"}},
	{"preparation-buffer", []string{"presentation"}},
	{"preparation-command", []string{"output"}},
	{"preparation-choice-released", []string{"output", "presentation"}},
	{"preparation-discarded", []string{"output"}},
	{"preparation-reported", []string{"preparation"}},
	{"preparation-load-failed", []string{"presentation"}},
	{"complete-preparation", []string{"preparation"}},
	{"preparation-elapsed", []string{"preparation"}},
	{"preparation-follow-up", []string{"preparation"}},
	{"preparation-completed", []string{"presentation"}},
	// A follow-up waits in the composer's queue until the Reaction's other work is done, then calls Preparation back.
	{"follow-up", []string{"composer"}},
	{"follow-up-due", []string{"composer"}},

	// Display hold keeps every wait on the Player: its Display records, the body's start, Pending starts and held playheads.
	{"display-recorded", []string{"displayhold"}},
	{"display-removed", []string{"displayhold"}},
	{"renderer-changed", []string{"output"}},
	{"hold-body-start", []string{"displayhold"}},
	{"body-start-released", []string{"presentation"}},
	// A document that started in the past runs to the present in one Reaction. A Nested document reaches the present before its
	// parent, whose playheads Display hold then holds before Output reads them.
	{"run-catch-up", []string{"composer"}},
	{"catch-up-began", []string{"presentation", "displayhold", "output", "composer"}},
	{"catch-up-ended", []string{"composer", "displayhold", "output"}},
	{"decide-pending-start", []string{"displayhold"}},
	{"pending-start-held", []string{"displayhold", "presentation"}},
	{"note-pending-start-occurrence", []string{"displayhold"}},
	{"pending-start-instructed", []string{"output"}},
	{"join-pending-start-area", []string{"displayhold"}},
	{"pending-start-reported", []string{"displayhold"}},
	{"pending-start-released", []string{"displayhold"}},
	{"pending-start-dropped", []string{"displayhold", "preparation", "interaction", "output"}},
	{"start-shown", []string{"contenttime"}},
	{"shown-awaited", []string{"displayhold"}},
	{"shown-held", []string{"contenttime"}},
	{"shown-reported", []string{"displayhold"}},
	{"shown-released", []string{"displayhold"}},
	{"shown-dropped", []string{"displayhold"}},
	{"display-elapsed", []string{"displayhold"}},
	// With no Player left, Preparation completes what waited on its report and Interaction forgets the keys it held; neither reads the other.
	{"player-left", []string{"preparation", "interaction"}},

	// Interaction decides what a key or a Recognition does, and Presentation control applies the Selection it asks for.
	{"key-pressed", []string{"interaction"}},
	{"key-released", []string{"interaction"}},
	{"recognition-arrived", []string{"interaction"}},
	{"initial-focus-awaited", []string{"interaction"}},
	{"initial-focus-settled", []string{"interaction"}},
	{"focus-moved", []string{"output"}},
	{"key-selected", []string{"composer", "presentation"}},
	{"key-control-offered", []string{"interaction"}},
	{"script-ended", []string{"interaction"}},
	{"nested-document-ended", []string{"interaction"}},
	{"setting-set", []string{"settings"}},
	{"script-keyed", []string{"nclua"}},

	{"post-script-attribution", []string{"nclua"}},
	{"script-post-arrived", []string{"nclua"}},
	{"vet-script-edit", []string{"interaction"}},
	{"script-instructed", []string{"output"}},
	{"script-published", []string{"output"}},

	// Settings holds the application group either way, and asks Presentation control to set a settings node's value, which Links hear.
	{"setting-attributed", []string{"presentation"}},
	{"settings-snapshot", []string{"output"}},

	// Editing checks an edit in context and holds its delay, then asks Presentation control to apply it and settles on the answer.
	{"edit-arrived", []string{"editing"}},
	{"edit-elapsed", []string{"editing"}},
	{"document-commanded", []string{"presentation"}},
	{"property-edited", []string{"presentation"}},
	{"property-checked", []string{"presentation"}},
	{"edit-revised", []string{"nclua", "presentation"}},
	{"edit-settled", []string{"editing"}},
	{"edit-answered", []string{"output"}},
}

type ReactionRow struct {
	Message string
	Modules []string
}

var modulesFor = byMessage(reactionTable)

func byMessage(rows []ReactionRow) map[string][]string {
	table := make(map[string][]string, len(rows))
	for _, r := range rows {
		table[r.Message] = r.Modules
	}
	return table
}

// ReactionTable copies, so the architecture's generated map can read the table without a way to change it.
func ReactionTable() []ReactionRow {
	rows := make([]ReactionRow, len(reactionTable))
	for i, r := range reactionTable {
		rows[i] = ReactionRow{r.Message, slices.Clone(r.Modules)}
	}
	return rows
}

// DeliverRows lends the table's black-box test the composer's loop, so it holds that everything a module raises runs to the end before the next module in the row hears the request.
func DeliverRows(first boundary.Request, rows []ReactionRow, handle func(module string, req boundary.Request) []boundary.Request) {
	c := composer{
		rows: byMessage(rows),
		handler: func(name string) (moduleCall, bool) {
			return func(_ context.Context, req boundary.Request) []boundary.Request { return handle(name, req) }, true
		},
	}
	c.deliver(context.Background(), []boundary.Request{first})
}

// ReactionOwner names one place that runs a Reaction-table module.
type ReactionOwner struct {
	Module string
	Owner  string
}

// ReactionOwners serves the table's black-box test: the composer is the only caller of a Kernel module.
func ReactionOwners() []ReactionOwner {
	var owners []ReactionOwner
	for _, name := range append(slices.Clone(ReactionModules), "presentation", "composer") {
		owners = append(owners, ReactionOwner{Module: name, Owner: "composer"})
	}
	return owners
}

// HandBacks is empty: a module's request comes back through the composer, like any other.
func HandBacks() map[string][]string { return nil }

// ReactionModules names every module the Reaction table reaches, in no particular order.
var ReactionModules = []string{
	"links", "contenttime", "nesteddocuments", "contextmanager", "output", "preparation",
	"displayhold", "interaction", "settings", "nclua", "remotedevices", "editing", "gradualattributions",
}
