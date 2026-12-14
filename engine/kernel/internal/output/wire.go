package output

import (
	"maps"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/kernel/view"
	"ncl4/engine/ncl/document"
)

// route names where a transition's action goes: the Player, the Sensory Effect Renderer or the Persistent Media Player.
type route int

const (
	toPlayer route = iota
	toEffect
	toPersistentMedia
	toNobody
)

func routeOf(v view.Presentation, object string) route {
	n := v.Node(object)
	if n == nil {
		return toPlayer
	}
	switch {
	case n.Type == document.NodeEffect:
		return toEffect
	case n.Media != nil && n.Media.Persistent():
		return toPersistentMedia
	case playerRenders(v, object):
		return toPlayer
	}
	return toNobody
}

// wire turns one transition log entry into what the Shell carries out, in log order.
func (s *State) wire(v view.Presentation, w wireRoot, t boundary.Transition) ([]boundary.Message, []boundary.SensoryEffect, []boundary.PersistentMedia) {
	switch t.Ask {
	case "":
		return nil, nil, nil
	case boundary.ActionStart:
		return s.start(v, w, t)
	case boundary.ActionStop, boundary.ActionPause, boundary.ActionResume, boundary.ActionAbort:
		return s.present(v, w, t)
	case boundary.ActionSet:
		return s.set(v, w, t)
	case boundary.ActionSeek:
		return s.seek(v, w, t)
	case boundary.ActionPrepare:
		return s.prepare(v, w, t)
	case boundary.ActionDiscardPreparation, boundary.ActionPausePreparation, boundary.ActionResumePreparation:
		return s.preparation(v, w, t)
	}
	return nil, nil, nil
}

func (s *State) start(v view.Presentation, w wireRoot, t boundary.Transition) ([]boundary.Message, []boundary.SensoryEffect, []boundary.PersistentMedia) {
	switch routeOf(v, t.Object) {
	case toEffect:
		s.liveEffects[t.Object] = true
		return nil, []boundary.SensoryEffect{effectOf(v, t, boundary.ActionStart)}, nil
	case toPersistentMedia:
		return nil, nil, []boundary.PersistentMedia{persistentOf(v, t, boundary.ActionStart, t.Path)}
	case toPlayer:
		return startCommand(w, t), nil, nil
	}
	return nil, nil, nil
}

func (s *State) present(v view.Presentation, w wireRoot, t boundary.Transition) ([]boundary.Message, []boundary.SensoryEffect, []boundary.PersistentMedia) {
	// Output freezes the frame from the Transitioned; a stop here would let it go.
	if t.Action == document.Stop && t.Origin != boundary.TransitionCommanded && freezes(v, t.Object) {
		return nil, nil, nil
	}
	switch routeOf(v, t.Object) {
	case toEffect:
		switch t.Ask {
		case boundary.ActionStop, boundary.ActionAbort:
			delete(s.liveEffects, t.Object)
		default:
			s.liveEffects[t.Object] = true
		}
		return nil, []boundary.SensoryEffect{effectOf(v, t, t.Ask)}, nil
	case toPersistentMedia:
		return nil, nil, []boundary.PersistentMedia{persistentOf(v, t, t.Ask, t.Object)}
	case toPlayer:
		return objectCommand(w, t.Object, t.Ask), nil, nil
	}
	return nil, nil, nil
}

func (s *State) set(v view.Presentation, w wireRoot, t boundary.Transition) ([]boundary.Message, []boundary.SensoryEffect, []boundary.PersistentMedia) {
	changed := setProperties(v, t.Object, string(t.Event.Anchor))
	if len(changed) == 0 {
		return nil, nil, nil
	}
	switch routeOf(v, t.Object) {
	case toEffect:
		properties := maps.Clone(effectProperties(v, t.Object))
		if properties == nil {
			properties = boundary.Properties{}
		}
		maps.Copy(properties, changed)
		s.liveEffects[t.Object] = true
		effect := effectOf(v, t, boundary.ActionSet)
		effect.Properties = properties
		return nil, []boundary.SensoryEffect{effect}, nil
	case toPersistentMedia:
		return nil, nil, []boundary.PersistentMedia{{Path: t.Object, Action: boundary.ActionSet, Properties: changed}}
	case toPlayer:
		return command(boundary.ObjectCommand{Path: t.Object, Command: boundary.Command{
			Action:  boundary.ActionSet,
			Payload: boundary.SetPayload{Path: t.Object, Properties: changed},
		}}, w), nil, nil
	}
	return nil, nil, nil
}

func (s *State) seek(v view.Presentation, w wireRoot, t boundary.Transition) ([]boundary.Message, []boundary.SensoryEffect, []boundary.PersistentMedia) {
	switch routeOf(v, t.Object) {
	case toPersistentMedia:
		media := persistentOf(v, t, boundary.ActionSeek, t.Object)
		media.Time = t.From
		return nil, nil, []boundary.PersistentMedia{media}
	case toPlayer:
		return command(boundary.ObjectCommand{Path: t.Object, Command: boundary.Command{
			Action:  boundary.ActionSeek,
			Payload: boundary.SeekPayload{Path: t.Object, Time: t.From},
		}}, w), nil, nil
	}
	return nil, nil, nil
}

func (s *State) prepare(v view.Presentation, w wireRoot, t boundary.Transition) ([]boundary.Message, []boundary.SensoryEffect, []boundary.PersistentMedia) {
	switch routeOf(v, t.Object) {
	case toEffect:
		s.liveEffects[t.Object] = true
		return nil, []boundary.SensoryEffect{effectOf(v, t, boundary.ActionPrepare)}, nil
	case toPersistentMedia:
		return nil, nil, []boundary.PersistentMedia{persistentOf(v, t, boundary.ActionPrepare, t.Path)}
	case toPlayer:
		return command(boundary.ObjectCommand{Path: t.Object, Command: boundary.Command{
			Action:  boundary.ActionPrepare,
			Payload: mediaPayload(t),
		}}, w), nil, nil
	}
	return nil, nil, nil
}

func (s *State) preparation(v view.Presentation, w wireRoot, t boundary.Transition) ([]boundary.Message, []boundary.SensoryEffect, []boundary.PersistentMedia) {
	switch routeOf(v, t.Object) {
	case toEffect:
		// A discard destroys the instance its preparation created, and is silent once the effect ended.
		if t.Ask != boundary.ActionDiscardPreparation || !s.liveEffects[t.Object] {
			return nil, nil, nil
		}
		delete(s.liveEffects, t.Object)
		return nil, []boundary.SensoryEffect{effectOf(v, t, boundary.ActionAbort)}, nil
	case toPersistentMedia:
		return nil, nil, []boundary.PersistentMedia{persistentOf(v, t, t.Ask, t.Object)}
	case toPlayer:
		return objectCommand(w, t.Object, t.Ask), nil, nil
	}
	return nil, nil, nil
}

func startCommand(w wireRoot, t boundary.Transition) []boundary.Message {
	return command(boundary.ObjectCommand{Path: t.Object, Command: boundary.Command{
		Action:  boundary.ActionStart,
		Payload: mediaPayload(t),
	}}, w)
}

func objectCommand(w wireRoot, object, action string) []boundary.Message {
	return command(boundary.ObjectCommand{Path: object, Command: boundary.Command{
		Action:  action,
		Payload: boundary.ObjectPayload{Path: object},
	}}, w)
}

func mediaPayload(t boundary.Transition) boundary.MediaPayload {
	return boundary.MediaPayload{Anchor: string(t.StartAnchor), From: t.From}
}

func effectOf(v view.Presentation, t boundary.Transition, action string) boundary.SensoryEffect {
	return boundary.SensoryEffect{
		Path:       t.Object,
		Type:       effectType(v, t.Object),
		Action:     action,
		Anchor:     string(t.StartAnchor),
		Properties: effectProperties(v, t.Object),
	}
}

func effectType(v view.Presentation, object string) string {
	if n := v.Node(object); n != nil && n.Media != nil {
		return n.Media.EffectType
	}
	return ""
}

func persistentOf(v view.Presentation, t boundary.Transition, action, propertiesPath string) boundary.PersistentMedia {
	media := boundary.PersistentMedia{
		Path:       t.Object,
		Action:     action,
		Anchor:     string(t.StartAnchor),
		From:       t.From,
		Properties: PresentationProperties(v, propertiesPath),
	}
	if n := v.Node(t.Object); n != nil && n.Media != nil {
		media.MIME, media.Src = n.Media.MIME(), ResolveSrc(n.Media.Src)
	}
	return media
}
