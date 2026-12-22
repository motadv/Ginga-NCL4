package kernel

import (
	"context"
	"runtime/trace"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/kernel/internal/contenttime"
	"ncl4/engine/kernel/internal/contextmanager"
	"ncl4/engine/kernel/internal/displayhold"
	"ncl4/engine/kernel/internal/editing"
	"ncl4/engine/kernel/internal/gradualattributions"
	"ncl4/engine/kernel/internal/interaction"
	"ncl4/engine/kernel/internal/links"
	"ncl4/engine/kernel/internal/nclua"
	"ncl4/engine/kernel/internal/nesteddocuments"
	"ncl4/engine/kernel/internal/output"
	"ncl4/engine/kernel/internal/preparation"
	"ncl4/engine/kernel/internal/remotedevices"
	"ncl4/engine/kernel/internal/settings"
	"ncl4/engine/kernel/view"
)

// A State lends the views an outer request's modules read.
func (s *State) PresentationView() view.Presentation {
	return s.presentation.View(s.kernel())
}

// preparationDisplay reads Display hold for Preparation, which needs the Player's presence with the presented tree.
type preparationDisplay struct {
	own *displayhold.State
	v   view.Presentation
}

func (p preparationDisplay) StartWaits(object string) bool {
	_, ok := p.own.Pending(object)
	return ok
}

func (p preparationDisplay) PlayerLoads(path string) bool {
	return p.own.PlayerLoads(p.v, path)
}

// ncluaRendering keeps the canvas on the same screen and geometry as the published scene.
type ncluaRendering struct {
	own *displayhold.State
	v   view.Presentation
}

func (p ncluaRendering) Screen() (width, height int, ok bool) {
	screen, ok := p.own.Screen()
	return screen.Width, screen.Height, ok
}

// interactionSettings reads the application group from the module that holds it and the settings node from Presentation control.
type interactionSettings struct {
	own      *settings.State
	settings view.Presentation
}

func (p interactionSettings) Setting(name string) string { return p.own.Setting(p.settings, name) }

// sessionViews is every view and peer the modules read, built over the session's State once and kept for the call.
type sessionViews struct {
	presentation view.Presentation
	kernel       view.Kernel
	links        links.Reader
	views        view.Views
	output       output.Peers
	interaction  interaction.Peers
	preparation  preparationDisplay
	nclua        ncluaRendering
}

// reads builds the session's views on first use and keeps them, so every later read shares one view of the State.
func (call *session) reads() *sessionViews {
	if call.views == nil {
		call.views = buildViews(&call.state)
	}
	return call.views
}

// buildViews holds pointers into s, so every read sees the State as the call has stepped it.
func buildViews(s *State) *sessionViews {
	kernel, presentation, linksView := s.readings()
	return &sessionViews{
		presentation: presentation,
		kernel:       kernel,
		links:        nestedLinksView{Reader: linksView, s: s},
		views:        s.views(presentation, linksView),
		output: output.Peers{
			Kernel:   kernel,
			Prepared: preparationReader{own: &s.preparation},
			Focus:    interactionReader{own: &s.interaction},
			Nested:   s.nestedOutput,
		},
		interaction: interaction.Peers{
			Settings: interactionSettings{own: &s.settings, settings: presentation},
			NCLua:    ncluaReader{own: &s.nclua, display: &s.display},
			Nested:   nestedReader{s: s},
		},
		preparation: preparationDisplay{own: &s.display, v: presentation},
		nclua:       ncluaRendering{own: &s.display, v: presentation},
	}
}

// handler hands each module the session's views, so no module call builds its own.
func (call *session) handler(name string) (moduleCall, bool) {
	v := call.reads()
	switch name {
	case "composer":
		return call.composerRequest, true
	case "presentation":
		return func(_ context.Context, req boundary.Request) []boundary.Request {
			return call.presentationControl().Handle(req)
		}, true
	case "links":
		return func(_ context.Context, req boundary.Request) []boundary.Request {
			return links.Handle(v.links, &call.state.links, req)
		}, true
	case "contenttime":
		return func(_ context.Context, req boundary.Request) []boundary.Request {
			return contenttime.Handle(v.presentation, &call.state.content, req)
		}, true
	case "gradualattributions":
		return func(_ context.Context, req boundary.Request) []boundary.Request {
			return gradualattributions.Handle(v.presentation, &call.state.gradual, req)
		}, true
	case "nesteddocuments":
		return func(_ context.Context, req boundary.Request) []boundary.Request {
			return nesteddocuments.Handle(v.presentation, &call.state.nested, req)
		}, true
	case "contextmanager":
		return func(_ context.Context, req boundary.Request) []boundary.Request {
			return contextmanager.Handle(v.views, &call.state.context, req)
		}, true
	case "output":
		return func(ctx context.Context, req boundary.Request) []boundary.Request {
			var raised []boundary.Request
			trace.WithRegion(ctx, "output", func() {
				raised = output.Handle(v.presentation, v.output, &call.state.output, req)
			})
			return raised
		}, true
	case "preparation":
		return func(_ context.Context, req boundary.Request) []boundary.Request {
			return preparation.Handle(v.presentation, v.preparation, &call.state.preparation, req)
		}, true
	case "displayhold":
		return func(_ context.Context, req boundary.Request) []boundary.Request {
			return displayhold.Handle(v.presentation, v.kernel, &call.state.display, req)
		}, true
	case "interaction":
		return func(_ context.Context, req boundary.Request) []boundary.Request {
			return interaction.Handle(v.presentation, v.interaction, &call.state.interaction, req)
		}, true
	case "settings":
		return func(_ context.Context, req boundary.Request) []boundary.Request {
			return settings.Handle(v.presentation, &call.state.settings, req)
		}, true
	case "nclua":
		return func(_ context.Context, req boundary.Request) []boundary.Request {
			return nclua.Handle(v.presentation, v.nclua, &call.state.nclua, req)
		}, true
	case "remotedevices":
		return func(_ context.Context, req boundary.Request) []boundary.Request {
			return remotedevices.Handle(v.presentation, &call.state.remote, req)
		}, true
	case "editing":
		return func(_ context.Context, req boundary.Request) []boundary.Request {
			return editing.Handle(v.presentation, &call.state.editing, req)
		}, true
	}
	return nil, false
}

func (p ncluaRendering) PresentationProperties(path string) boundary.Properties {
	return output.PresentationProperties(p.v, path)
}
