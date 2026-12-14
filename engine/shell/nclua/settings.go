package nclua

import (
	"fmt"
	"strings"

	lua "github.com/yuin/gopher-lua"
)

func (p *Player) openSettings(L *lua.LState) {
	L.SetGlobal("settings", p.settingsGroup(L, ""))
}

func (p *Player) settingsGroup(L *lua.LState, prefix string) *lua.LUserData {
	meta := L.NewTable()
	meta.RawSetString("__index", L.NewFunction(func(L *lua.LState) int {
		L.Push(p.readSetting(L, settingName(prefix, L.Get(2))))
		return 1
	}))
	meta.RawSetString("__newindex", L.NewFunction(func(L *lua.LState) int {
		name := settingName(prefix, L.Get(2))
		err := fmt.Errorf("settings.%s cannot be set: the settings node changes only through links (D.6 p.416)", name)
		if name == "system" || strings.HasPrefix(name, "system.") {
			p.abort(err)
		}
		L.RaiseError("%s", err.Error())
		return 0
	}))
	meta.RawSetString("__metatable", lua.LFalse)
	ud := L.NewUserData()
	ud.Metatable = meta
	return ud
}

func settingName(prefix string, key lua.LValue) string {
	if strings.HasSuffix(prefix, "(") {
		return prefix + key.String() + ")"
	}
	return prefix + key.String()
}

func (p *Player) readSetting(L *lua.LState, name string) lua.LValue {
	values := p.cfg.Settings()
	if v, ok := values[name]; ok {
		return lua.LString(v)
	}
	for variable := range values {
		switch {
		case strings.HasPrefix(variable, name+"."):
			return p.settingsGroup(L, name+".")
		case strings.HasPrefix(variable, name+"("):
			return p.settingsGroup(L, name+"(")
		}
	}
	return lua.LNil
}
