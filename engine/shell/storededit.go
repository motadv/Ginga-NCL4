package shell

import (
	"time"

	"ncl4/engine/kernel"
	"ncl4/engine/kernel/boundary"
	"ncl4/engine/shell/broker"
	"ncl4/engine/shell/bundle"
	"ncl4/engine/shell/edit"
)

// EditStored gives the message of the result of an edit on StoredEditTopic.
func EditStored(app App, payload []byte) (broker.Publication, error) {
	command, err := broker.DecodeStoredEdit(payload)
	if err != nil {
		return broker.Publication{}, err
	}
	return broker.ForApp(app.Service, app.ID).Encode(editStored(app, command))
}

// editStored applies an editing command to the document of an App without presenting it (A.3.22.2): the App is read and edited apart from the one that runs, and only the result leaves, with the document revised.
func editStored(app App, command boundary.Edit) boundary.EditResult {
	refused := func(reason string) boundary.EditResult {
		return boundary.EditResult{ID: command.ID, Scope: boundary.ScopeDocument, Command: command.Command, Outcome: boundary.OutcomeIgnored, Reason: reason}
	}
	if command.Time != nil || command.Scope == boundary.ScopePresentation {
		return refused("a document that is not presented takes only document-scoped edits, at once")
	}
	switch command.Command {
	case boundary.CommandStartDocument, boundary.CommandStopDocument, boundary.CommandPauseDocument, boundary.CommandResumeDocument:
		return refused(command.Command + " needs a presentation")
	}
	read, err := bundle.LoadApp(app.Location, app.Files, app.Main)
	if err != nil {
		return refused(err.Error())
	}
	loaded := read.TakeLoaded()
	loaded.App, loaded.Epoch = boundary.AppID{Service: app.Service, ID: app.ID}, time.Now()
	state, err := kernel.Open(loaded)
	if err != nil {
		return refused(err.Error())
	}
	_, out := kernel.Handle(state, boundary.Input{At: loaded.Epoch, Body: read.PrepareEdit(edit.Check(command))})
	if out.Err != nil {
		return refused(out.Err.Error())
	}
	for _, batch := range out.Batches {
		for _, message := range batch.Messages {
			if result, ok := message.(boundary.EditResult); ok {
				return result
			}
		}
	}
	return refused("the edit had no result")
}
