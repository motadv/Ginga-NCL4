package nclua

import (
	"slices"

	lua "github.com/yuin/gopher-lua"
)

type handler struct {
	fn      *lua.LFunction
	class   lua.LValue
	filters []lua.LValue
}

var filterFields = map[string][]string{
	"ncl":     {"type", "label", "action"},
	"key":     {"type", "key"},
	"pointer": {"type"},
}

var (
	nclTypes   = []string{"presentation", "attribution", "selection"}
	nclActions = []string{"start", "stop", "abort", "pause", "resume"}
)

func (p *Player) openEvent(L *lua.LState) {
	L.SetGlobal("event", L.SetFuncs(L.NewTable(), map[string]lua.LGFunction{
		"post":       p.post,
		"register":   p.register,
		"unregister": p.unregister,
		"timer":      p.timer,
		"uptime":     p.uptime,
	}))
}

func (p *Player) post(L *lua.LState) int {
	dst, at := "out", 1
	if s, ok := L.Get(1).(lua.LString); ok {
		dst, at = string(s), 2
	}
	tbl, ok := L.Get(at).(*lua.LTable)
	if !ok {
		return postFailed(L, "invalid type at event table field evt")
	}
	evt := toEvent(tbl)
	if msg := invalid(evt); msg != "" {
		return postFailed(L, msg)
	}
	if dst == "in" {
		p.instruct(evt)
	} else if !(evt["class"] == "ncl" && p.isEnding()) {
		p.cfg.Send(Out{Event: evt})
	}
	L.Push(lua.LTrue)
	return 1
}

func postFailed(L *lua.LState, msg string) int {
	L.Push(lua.LFalse)
	L.Push(lua.LString(msg))
	return 2
}

func invalid(evt Event) string {
	class, ok := evt["class"].(string)
	if !ok {
		return "invalid type at event table field class"
	}
	if class == "edit" {
		if _, ok := evt["command"].(string); !ok {
			return "invalid type at event table field command"
		}
		return ""
	}
	if class != "ncl" {
		return ""
	}
	if t, _ := evt["type"].(string); !slices.Contains(nclTypes, t) {
		return "invalid value at event table field type"
	}
	if a, _ := evt["action"].(string); !slices.Contains(nclActions, a) {
		return "invalid value at event table field action"
	}
	return ""
}

func (p *Player) register(L *lua.LState) int {
	pos, at := -1, 1
	if n, ok := L.Get(1).(lua.LNumber); ok {
		pos, at = int(n), 2
	}
	fn, ok := L.Get(at).(*lua.LFunction)
	if !ok {
		L.Push(lua.LFalse)
		L.Push(lua.LString("invalid type at argument f"))
		return 2
	}
	h := handler{fn: fn, class: L.Get(at + 1)}
	for i := at + 2; i <= L.GetTop(); i++ {
		h.filters = append(h.filters, L.Get(i))
	}
	if pos < 1 || pos > len(p.handlers) {
		p.handlers = append(p.handlers, h)
	} else {
		p.handlers = slices.Insert(p.handlers, pos-1, h)
	}
	L.Push(lua.LTrue)
	return 1
}

func (p *Player) unregister(L *lua.LState) int {
	fn := L.Get(1)
	p.handlers = slices.DeleteFunc(p.handlers, func(h handler) bool { return h.fn == fn })
	return 0
}

func (p *Player) timer(L *lua.LState) int {
	ms := float64(L.CheckNumber(1))
	fn := L.CheckFunction(2)
	cancel := p.cfg.Timers.After(ms, func(ready func() bool) {
		p.enqueue(func(L *lua.LState) {
			if ready() && !p.isEnding() {
				p.call(L, fn)
			}
		})
	})
	L.Push(L.NewFunction(func(L *lua.LState) int {
		cancel()
		return 0
	}))
	return 1
}

func (p *Player) uptime(L *lua.LState) int {
	L.Push(lua.LNumber(p.cfg.Timers.Uptime()))
	return 1
}

func (p *Player) dispatch(L *lua.LState, evt Event) {
	tbl := toTable(L, evt)
	for _, h := range slices.Clone(p.handlers) {
		if !h.matches(evt) {
			continue
		}
		if lua.LVAsBool(p.call(L, h.fn, tbl)) || p.Closed() {
			return
		}
	}
}

func (h handler) matches(evt Event) bool {
	if h.class == lua.LNil {
		return true
	}
	class := lua.LVAsString(h.class)
	if evt["class"] != class {
		return false
	}
	fields := filterFields[class]
	for i, f := range h.filters {
		if f == lua.LNil || i >= len(fields) {
			continue
		}
		if v, _ := evt[fields[i]].(string); v != lua.LVAsString(f) {
			return false
		}
	}
	return true
}

func toEvent(tbl *lua.LTable) Event {
	evt := Event{}
	tbl.ForEach(func(k, v lua.LValue) {
		if key, ok := k.(lua.LString); ok {
			evt[string(key)] = toGo(v)
		}
	})
	return evt
}

func toGo(v lua.LValue) any {
	switch v := v.(type) {
	case lua.LString:
		return string(v)
	case lua.LNumber:
		return float64(v)
	case lua.LBool:
		return bool(v)
	case *lua.LTable:
		if n := v.MaxN(); n > 0 {
			list := make([]any, 0, n)
			for i := 1; i <= n; i++ {
				list = append(list, toGo(v.RawGetInt(i)))
			}
			return list
		}
		return map[string]any(toEvent(v))
	}
	return nil
}

func toTable(L *lua.LState, evt map[string]any) *lua.LTable {
	tbl := L.NewTable()
	for k, v := range evt {
		tbl.RawSetString(k, toLua(L, v))
	}
	return tbl
}

func toLua(L *lua.LState, v any) lua.LValue {
	switch v := v.(type) {
	case string:
		return lua.LString(v)
	case float64:
		return lua.LNumber(v)
	case int:
		return lua.LNumber(v)
	case bool:
		return lua.LBool(v)
	case []any:
		tbl := L.NewTable()
		for _, item := range v {
			tbl.Append(toLua(L, item))
		}
		return tbl
	case map[string]any:
		return toTable(L, v)
	case Event:
		return toTable(L, v)
	}
	return lua.LNil
}
