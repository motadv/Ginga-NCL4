// Package presentation owns the A.22 Event states, derivation, Switch choices and runtime model.
//
// control.go: one request applies to the owned State, without calling another module.
// state.go, clone.go: copies isolate the caller's State from a reaction's mutations.
// action_*.go, addressing.go: A.22 actions resolve against the current Switch choice.
// pending_start.go: a Pending start keeps a media sleeping until displayed, or drops without a transition.
// transitioned.go, derivation.go: consequences finish before the parent derives its state.
// event.go: each EventKey keeps its own A.22 state machine, so a node's events transition independently.
// event_records.go: a node's Event records live in the State and a handle only borrows them, so copies and edits keep every Event's state.
// presentation_instance.go: Content time hears whether a member's start, pause or end changed the Presentation instance its Reuse group shares.
// main_event.go: a media chooses its Main event only while sleeping, and closes it after the presentation that began it.
// reuse_group.go: an action on one member carries to the members that follow it, and the group starts from its members' merged declarations.
// property_values.go: property values belong to the Presentation instance, so they outlive any one member's presentation.
// nodes.go: a path resolves to its media, its object and its current time the same way for Control and its readers.
// switch.go: choices remain frozen for the lifetime of the Event that selected them.
// edit_*.go: document replacements preserve surviving Event records.
// view.go: readers see runtime facts without acquiring mutation rights.
// clock.go: the application clock orders work scheduled at the same instant.
// messages.go: what a reaction sends or fails with is collected, not delivered, so the reaction finishes before another module acts on it.
package presentation
