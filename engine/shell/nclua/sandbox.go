package nclua

import (
	"bytes"
	"fmt"
	"log/slog"
	"path"
	"strings"

	lua "github.com/yuin/gopher-lua"
)

func newState(p *Player) *lua.LState {
	L := lua.NewState(lua.Options{SkipOpenLibs: true})
	for _, lib := range []struct {
		name string
		open lua.LGFunction
	}{
		{lua.LoadLibName, lua.OpenPackage},
		{lua.BaseLibName, lua.OpenBase},
		{lua.TabLibName, lua.OpenTable},
		{lua.StringLibName, lua.OpenString},
		{lua.MathLibName, lua.OpenMath},
		{lua.OsLibName, lua.OpenOs},
		{lua.CoroutineLibName, lua.OpenCoroutine},
	} {
		L.Push(L.NewFunction(lib.open))
		L.Push(lua.LString(lib.name))
		L.Call(1, 0)
	}
	L.SetGlobal("_printregs", lua.LNil)
	clear(L, "package", "loadlib")
	clear(L, "string", "dump")
	clear(L, "os", "clock", "execute", "exit", "getenv", "remove", "rename", "tmpname", "setlocale")
	p.openLoaders(L)
	p.openEvent(L)
	p.openSettings(L)
	p.openCanvas(L)
	L.SetGlobal("print", L.NewFunction(p.print))
	return L
}

func clear(L *lua.LState, module string, names ...string) {
	tbl := L.GetGlobal(module).(*lua.LTable)
	for _, name := range names {
		tbl.RawSetString(name, lua.LNil)
	}
}

func (p *Player) openLoaders(L *lua.LState) {
	pkg := L.GetGlobal("package").(*lua.LTable)
	pkg.RawSetString("path", lua.LString("?.lua"))
	pkg.RawSetString("cpath", lua.LString(""))
	loaders := pkg.RawGetString("loaders").(*lua.LTable)
	loaders.RawSetInt(2, L.NewFunction(func(L *lua.LState) int {
		name := L.CheckString(1)
		file := strings.ReplaceAll(name, ".", "/") + ".lua"
		fn, err := p.loadFile(L, file)
		if err != nil {
			L.Push(lua.LString(fmt.Sprintf("no file '%s' in the App bundle: %v", file, err)))
			return 1
		}
		L.Push(fn)
		return 1
	}))
	L.SetGlobal("loadfile", L.NewFunction(func(L *lua.LState) int {
		fn, err := p.loadFile(L, L.CheckString(1))
		if err != nil {
			L.Push(lua.LNil)
			L.Push(lua.LString(err.Error()))
			return 2
		}
		L.Push(fn)
		return 1
	}))
	L.SetGlobal("dofile", L.NewFunction(func(L *lua.LState) int {
		fn, err := p.loadFile(L, L.CheckString(1))
		if err != nil {
			L.RaiseError("%s", err.Error())
		}
		top := L.GetTop()
		L.Push(fn)
		L.Call(0, lua.MultRet)
		return L.GetTop() - top
	}))
}

func (p *Player) loadFile(L *lua.LState, name string) (*lua.LFunction, error) {
	if path.IsAbs(name) {
		return nil, fmt.Errorf("%s: outside the App bundle", name)
	}
	file := path.Join(path.Dir(p.cfg.Src), name)
	code, err := p.cfg.Read(file)
	if err != nil {
		return nil, err
	}
	return L.Load(bytes.NewReader(code), file)
}

func (p *Player) print(L *lua.LState) int {
	parts := make([]string, L.GetTop())
	for i := range parts {
		parts[i] = L.ToStringMeta(L.Get(i + 1)).String()
	}
	p.log(slog.LevelInfo, strings.Join(parts, "\t"))
	return 0
}
