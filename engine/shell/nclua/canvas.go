package nclua

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/url"
	"path"
	"slices"
	"strings"
	"time"

	"ncl4/engine/kernel/boundary"

	lua "github.com/yuin/gopher-lua"
)

type CanvasSize = boundary.CanvasSize

const canvasMethods = "ncl.canvas"

type canvasProxy struct {
	size     CanvasSize
	send     func(Out)
	read     func(boundary.CanvasRead) (<-chan CanvasReply, func())
	deadline time.Duration
	src      string
	pending  []boundary.CanvasOp
	applied  int
	count    int
}

type canvasFont struct {
	face  string
	size  float64
	style string
}

type canvasObject struct {
	proxy          *canvasProxy
	id             int
	w, h           float64
	color          [4]float64
	font           *canvasFont
	clip, crop     [4]float64
	flipH, flipV   bool
	opacity        float64
	rotation       float64
	scaleW, scaleH float64
}

func (p *Player) openCanvas(L *lua.LState) {
	if p.cfg.Canvas == nil {
		return
	}
	methods := L.SetFuncs(L.NewTable(), canvasFuncs)
	meta := L.NewTypeMetatable(canvasMethods)
	meta.RawSetString("__index", methods)
	meta.RawSetString("__metatable", lua.LFalse)
	proxy := &canvasProxy{size: *p.cfg.Canvas, send: p.cfg.Send, read: p.cfg.CanvasRead, deadline: p.cfg.Deadline, src: p.cfg.Src}
	L.SetGlobal("canvas", proxy.newCanvas(L, proxy.number(), float64(proxy.size.Width), float64(proxy.size.Height)))
}

func (c *canvasProxy) number() int {
	c.count++
	return c.count - 1
}

func (c *canvasProxy) newCanvas(L *lua.LState, id int, w, h float64) *lua.LUserData {
	obj := &canvasObject{proxy: c, id: id, w: w, h: h,
		color: [4]float64{0, 0, 0, 255}, clip: [4]float64{0, 0, w, h}, crop: [4]float64{0, 0, w, h},
		opacity: 255, scaleW: w, scaleH: h}
	ud := L.NewUserData()
	ud.Value = obj
	L.SetMetatable(ud, L.GetTypeMetatable(canvasMethods))
	return ud
}

var canvasFuncs = map[string]lua.LGFunction{
	"new":       canvasNew,
	"attrSize":  canvasAttrSize,
	"attrColor": canvasAttrColor,
	"attrFont":  canvasAttrFont,
	"attrClip": func(L *lua.LState) int {
		return canvasRegion(L, boundary.CanvasAttrClip, func(o *canvasObject) *[4]float64 { return &o.clip })
	},
	"attrCrop": func(L *lua.LState) int {
		return canvasRegion(L, boundary.CanvasAttrCrop, func(o *canvasObject) *[4]float64 { return &o.crop })
	},
	"attrFlip":      canvasAttrFlip,
	"attrOpacity":   canvasAttrOpacity,
	"attrRotation":  canvasAttrRotation,
	"attrScale":     canvasAttrScale,
	"drawLine":      canvasDrawLine,
	"drawRect":      func(L *lua.LState) int { return canvasDrawBox(L, boundary.CanvasDrawRect, 4) },
	"drawRoundRect": func(L *lua.LState) int { return canvasDrawBox(L, boundary.CanvasDrawRoundRect, 6) },
	"drawPolygon":   canvasDrawPolygon,
	"drawEllipse":   canvasDrawEllipse,
	"drawText":      canvasDrawText,
	"drawTextRect":  canvasDrawTextRect,
	"clear":         canvasClear,
	"flush":         canvasFlush,
	"compose":       canvasCompose,
	"pixel":         canvasPixel,
	"measureText":   canvasMeasureText,
	"dump":          canvasDump,
}

type CanvasReply struct {
	boundary.CanvasAnswer
	FromPlayer bool
}

func (c *canvasProxy) ask(L *lua.LState, canvas int, op string, args ...any) ([]any, error) {
	if c.read == nil {
		return nil, errors.New("no Canvas renderer to answer")
	}
	read := boundary.CanvasRead{Width: c.size.Width, Height: c.size.Height, Ops: append([]boundary.CanvasOp{}, c.pending[c.applied:]...), Canvas: canvas, Op: op, Args: args}
	// An unencodable read cannot get an answer from the renderer.
	if _, err := json.Marshal(read); err != nil {
		return nil, fmt.Errorf("the read was not sent: %w", err)
	}
	answers, done := c.read(read)
	defer done()
	var ended <-chan struct{}
	if ctx := L.Context(); ctx != nil {
		ended = ctx.Done()
	}
	select {
	case a := <-answers:
		if a.FromPlayer {
			c.applied = len(c.pending)
		}
		if a.Error != "" {
			return nil, errors.New(a.Error)
		}
		return a.Values, nil
	case <-time.After(c.deadline):
		c.applied = len(c.pending)
		return nil, fmt.Errorf("no answer from the Player within %v", c.deadline)
	case <-ended:
		return nil, errors.New("the script ended")
	}
}

func failed(L *lua.LState, fail lua.LValue, name string, err error) int {
	L.Push(fail)
	L.Push(lua.LString(fmt.Sprintf("canvas:%s: %v", name, err)))
	return 2
}

func pushAnswer(L *lua.LState, vs []any, n int) int {
	for i := range n {
		var v any
		if i < len(vs) {
			v = vs[i]
		}
		L.Push(toLua(L, v))
	}
	return n
}

func canvasMeasureText(L *lua.LState) int {
	o := checkCanvas(L)
	vs, err := o.proxy.ask(L, o.id, boundary.CanvasMeasureText, L.CheckString(2))
	if err != nil {
		return failed(L, lua.LNil, "measureText", err)
	}
	return pushAnswer(L, vs, 2)
}

var dumpFormats = []string{"jpeg", "png"}

func canvasDump(L *lua.LState) int {
	o := checkCanvas(L)
	name, ok := L.Get(2).(lua.LString)
	if !ok {
		L.Push(lua.LFalse)
		L.Push(lua.LString("invalid argument"))
		return 2
	}
	format := oneOf(L.OptString(3, "jpeg"), dumpFormats, "jpeg")
	quality := 0.75
	if q, ok := L.Get(4).(lua.LNumber); ok && format == "jpeg" && q >= 0 && q <= 1 {
		quality = float64(q)
	}
	force := L.ToBool(5)
	if b, ok := L.Get(4).(lua.LBool); ok {
		force = bool(b)
	}
	if _, err := o.proxy.ask(L, o.id, boundary.CanvasDump, fromRoot(string(name)), format, quality, force); err != nil {
		L.Push(lua.LFalse)
		L.Push(lua.LString(err.Error()))
		return 2
	}
	L.Push(lua.LTrue)
	return 1
}

func fromRoot(name string) string {
	return strings.TrimPrefix(path.Clean("/"+name), "/")
}

func relativeTo(src, ref string) string {
	base, err := url.Parse(src)
	r, err2 := url.Parse(ref)
	if err != nil || err2 != nil {
		return ref
	}
	resolved := base.ResolveReference(r)
	if resolved.IsAbs() {
		return resolved.String()
	}
	return strings.TrimPrefix(resolved.String(), "/")
}

func checkCanvas(L *lua.LState) *canvasObject {
	ud := L.CheckUserData(1)
	obj, ok := ud.Value.(*canvasObject)
	if !ok {
		L.ArgError(1, "canvas expected")
	}
	return obj
}

func isGetter(L *lua.LState) bool { return L.GetTop() <= 1 }

func (o *canvasObject) formatterControls() bool { return o.id == 0 }

func (o *canvasObject) send(op string, args ...any) {
	o.proxy.pending = append(o.proxy.pending, boundary.CanvasOp{Canvas: o.id, Op: op, Args: args})
}

func pushNumbers(L *lua.LState, ns ...float64) int {
	for _, n := range ns {
		L.Push(lua.LNumber(n))
	}
	return len(ns)
}

func canvasNew(L *lua.LState) int {
	o := checkCanvas(L)
	if image, isPath := L.Get(2).(lua.LString); isPath {
		id := o.proxy.number()
		vs, err := o.proxy.ask(L, id, boundary.CanvasNew, relativeTo(o.proxy.src, string(image)))
		if err != nil {
			return failed(L, lua.LNil, "new", err)
		}
		size := make([]float64, 2)
		for i := range size {
			size[i], _ = toNumber(vs, i)
		}
		L.Push(o.proxy.newCanvas(L, id, size[0], size[1]))
		return 1
	}
	w, h := max(float64(L.CheckNumber(2)), 0), max(float64(L.CheckNumber(3)), 0)
	ud := o.proxy.newCanvas(L, o.proxy.number(), w, h)
	ud.Value.(*canvasObject).send(boundary.CanvasNew, w, h)
	L.Push(ud)
	return 1
}

func canvasAttrSize(L *lua.LState) int {
	o := checkCanvas(L)
	return pushNumbers(L, o.w, o.h)
}

var nclColors = map[string][3]float64{
	"white": {255, 255, 255}, "aqua": {0, 255, 255}, "lime": {0, 255, 0}, "yellow": {255, 255, 0},
	"red": {255, 0, 0}, "fuchsia": {255, 0, 255}, "purple": {128, 0, 128}, "maroon": {128, 0, 0},
	"blue": {0, 0, 255}, "navy": {0, 0, 128}, "teal": {0, 128, 128}, "green": {0, 128, 0},
	"olive": {128, 128, 0}, "silver": {192, 192, 192}, "gray": {128, 128, 128}, "black": {0, 0, 0},
}

func clamp(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }

func canvasAttrColor(L *lua.LState) int {
	o := checkCanvas(L)
	if isGetter(L) {
		return pushNumbers(L, o.color[:]...)
	}
	if name, ok := L.Get(2).(lua.LString); ok {
		rgb := nclColors[strings.ToLower(string(name))]
		o.color = [4]float64{rgb[0], rgb[1], rgb[2], 255}
	} else {
		o.color = [4]float64{
			clamp(float64(L.CheckNumber(2)), 0, 255),
			clamp(float64(L.CheckNumber(3)), 0, 255),
			clamp(float64(L.CheckNumber(4)), 0, 255),
			clamp(float64(L.OptNumber(5, 255)), 0, 255),
		}
	}
	o.send(boundary.CanvasAttrColor, o.color[0], o.color[1], o.color[2], o.color[3])
	return 0
}

func canvasAttrFont(L *lua.LState) int {
	o := checkCanvas(L)
	if isGetter(L) {
		if o.font == nil {
			L.Push(lua.LNil)
			return 1
		}
		L.Push(lua.LString(o.font.face))
		L.Push(lua.LNumber(o.font.size))
		if o.font.style != "" {
			L.Push(lua.LString(o.font.style))
		} else {
			L.Push(lua.LNil)
		}
		return 3
	}
	o.font = &canvasFont{
		face:  L.OptString(2, ""),
		size:  max(float64(L.OptNumber(3, 0)), 0),
		style: oneOf(L.OptString(4, ""), []string{"bold", "italic", "bold-italic"}, ""),
	}
	o.send(boundary.CanvasAttrFont, o.font.face, o.font.size, o.font.style)
	return 0
}

func atLeastZero(r [4]float64) [4]float64 {
	return [4]float64{r[0], r[1], max(r[2], 0), max(r[3], 0)}
}

func clampRegion(r [4]float64, w, h float64) [4]float64 {
	x, y := clamp(r[0], 0, w), clamp(r[1], 0, h)
	return [4]float64{x, y, clamp(r[2], 0, w-x), clamp(r[3], 0, h-y)}
}

func checkFour(L *lua.LState, at int) [4]float64 {
	return [4]float64{float64(L.CheckNumber(at)), float64(L.CheckNumber(at + 1)), float64(L.CheckNumber(at + 2)), float64(L.CheckNumber(at + 3))}
}

func canvasRegion(L *lua.LState, op string, attr func(*canvasObject) *[4]float64) int {
	o := checkCanvas(L)
	r := attr(o)
	if isGetter(L) {
		return pushNumbers(L, r[:]...)
	}
	if op == boundary.CanvasAttrCrop && o.formatterControls() {
		return 0
	}
	*r = clampRegion(checkFour(L, 2), o.w, o.h)
	o.send(op, r[0], r[1], r[2], r[3])
	return 0
}

func canvasAttrFlip(L *lua.LState) int {
	o := checkCanvas(L)
	if isGetter(L) {
		L.Push(lua.LBool(o.flipH))
		L.Push(lua.LBool(o.flipV))
		return 2
	}
	if o.formatterControls() {
		return 0
	}
	o.flipH, o.flipV = L.ToBool(2), L.ToBool(3)
	o.send(boundary.CanvasAttrFlip, o.flipH, o.flipV)
	return 0
}

func canvasAttrOpacity(L *lua.LState) int {
	o := checkCanvas(L)
	if isGetter(L) {
		return pushNumbers(L, o.opacity)
	}
	if o.formatterControls() {
		return 0
	}
	o.opacity = clamp(float64(L.CheckNumber(2)), 0, 255)
	o.send(boundary.CanvasAttrOpacity, o.opacity)
	return 0
}

func canvasAttrRotation(L *lua.LState) int {
	o := checkCanvas(L)
	if isGetter(L) {
		return pushNumbers(L, o.rotation)
	}
	if o.formatterControls() {
		return 0
	}
	o.rotation = math.Mod(math.Mod(math.Round(float64(L.CheckNumber(2))/90)*90, 360)+360, 360)
	o.send(boundary.CanvasAttrRotation, o.rotation)
	return 0
}

func canvasAttrScale(L *lua.LState) int {
	o := checkCanvas(L)
	if isGetter(L) {
		return pushNumbers(L, o.scaleW, o.scaleH)
	}
	if o.formatterControls() {
		L.RaiseError("attrScale: the main canvas's scale is controlled by the NCL formatter (D.4.4 p.372)")
	}
	w, wProportional := scaleArg(L, 2, o.scaleW)
	h, hProportional := scaleArg(L, 3, o.scaleH)
	switch {
	case wProportional && hProportional:
		L.RaiseError("attrScale: only one of width and height can keep the proportion")
	case wProportional:
		w = proportional(h, o.w, o.h)
	case hProportional:
		h = proportional(w, o.h, o.w)
	}
	o.scaleW, o.scaleH = w, h
	o.send(boundary.CanvasAttrScale, w, h)
	return 0
}

func scaleArg(L *lua.LState, at int, current float64) (v float64, proportional bool) {
	if b, ok := L.Get(at).(lua.LBool); ok {
		return current, bool(b)
	}
	return max(float64(L.CheckNumber(at)), 0), false
}

func proportional(other, side, otherSide float64) float64 {
	if otherSide == 0 {
		return 0
	}
	return other * side / otherSide
}

func canvasDrawLine(L *lua.LState) int {
	o := checkCanvas(L)
	r := checkFour(L, 2)
	o.send(boundary.CanvasDrawLine, r[0], r[1], r[2], r[3])
	return 0
}

func drawMode(L *lua.LState, modes []string, fallback string) string {
	return oneOf(L.OptString(2, fallback), modes, fallback)
}

func oneOf(v string, allowed []string, fallback string) string {
	if slices.Contains(allowed, v) {
		return v
	}
	return fallback
}

func canvasDrawBox(L *lua.LState, op string, n int) int {
	o := checkCanvas(L)
	args := []any{drawMode(L, []string{"frame", "fill"}, "fill")}
	for i := range n {
		v := float64(L.CheckNumber(3 + i))
		if i >= 2 {
			v = max(v, 0)
		}
		args = append(args, v)
	}
	o.send(op, args...)
	return 0
}

func canvasDrawPolygon(L *lua.LState) int {
	o := checkCanvas(L)
	args := []any{drawMode(L, []string{"open", "close", "fill"}, "fill")}
	done := false
	var drawer *lua.LFunction
	drawer = L.NewFunction(func(L *lua.LState) int {
		if done {
			L.RaiseError("drawPolygon: the drawer already completed its polygon (D.4.5 p.374)")
		}
		if L.Get(1) == lua.LNil {
			done = true
			o.send(boundary.CanvasDrawPolygon, args...)
			return 0
		}
		args = append(args, float64(L.CheckNumber(1)), float64(L.CheckNumber(2)))
		L.Push(drawer)
		return 1
	})
	L.Push(drawer)
	return 1
}

func canvasDrawEllipse(L *lua.LState) int {
	o := checkCanvas(L)
	mode := drawMode(L, []string{"arc", "fill"}, "fill")
	if L.Get(7) == lua.LNil || L.Get(8) == lua.LNil {
		L.RaiseError("drawEllipse: ang_start and ang_end are required (D.4.5 p.375)")
	}
	xc, yc := float64(L.CheckNumber(3)), float64(L.CheckNumber(4))
	w, h := max(float64(L.CheckNumber(5)), 0), max(float64(L.CheckNumber(6)), 0)
	o.send(boundary.CanvasDrawEllipse, mode, xc, yc, w, h, float64(L.CheckNumber(7)), float64(L.CheckNumber(8)))
	return 0
}

func canvasDrawText(L *lua.LState) int {
	o := checkCanvas(L)
	o.send(boundary.CanvasDrawText, float64(L.CheckNumber(2)), float64(L.CheckNumber(3)), L.CheckString(4))
	return 0
}

func canvasDrawTextRect(L *lua.LState) int {
	o := checkCanvas(L)
	r := checkFour(L, 2)
	text := L.CheckString(6)
	align := oneOf(L.OptString(7, "left"), []string{"center", "right", "justify"}, "left")
	if r[2] < 1 || r[3] < 1 {
		return 0
	}
	o.send(boundary.CanvasDrawTextRect, r[0], r[1], r[2], r[3], text, align)
	return 0
}

func canvasClear(L *lua.LState) int {
	o := checkCanvas(L)
	r := [4]float64{0, 0, o.w, o.h}
	if !isGetter(L) {
		r = atLeastZero(checkFour(L, 2))
	}
	o.send(boundary.CanvasClear, r[0], r[1], r[2], r[3])
	return 0
}

func canvasFlush(L *lua.LState) int {
	c := checkCanvas(L).proxy
	if len(c.pending) == 0 {
		return 0
	}
	batch := &boundary.CanvasBatch{Width: c.size.Width, Height: c.size.Height, Ops: c.pending, Applied: c.applied}
	c.pending, c.applied = nil, 0
	c.send(Out{Canvas: batch})
	return 0
}

func canvasCompose(L *lua.LState) int {
	o := checkCanvas(L)
	x, y := float64(L.CheckNumber(2)), float64(L.CheckNumber(3))
	ud := L.CheckUserData(4)
	src, ok := ud.Value.(*canvasObject)
	if !ok || src.proxy != o.proxy {
		L.ArgError(4, "canvas expected")
	}
	r := src.crop
	if L.GetTop() >= 5 {
		r = atLeastZero(checkFour(L, 5))
	}
	o.send(boundary.CanvasCompose, x, y, src.id, r[0], r[1], r[2], r[3])
	return 0
}

func canvasPixel(L *lua.LState) int {
	o := checkCanvas(L)
	if L.GetTop() <= 3 {
		vs, err := o.proxy.ask(L, o.id, boundary.CanvasPixel, float64(L.CheckNumber(2)), float64(L.CheckNumber(3)))
		if err != nil {
			return failed(L, lua.LNil, "pixel", err)
		}
		return pushAnswer(L, vs, 4)
	}
	args := []any{float64(L.CheckNumber(2)), float64(L.CheckNumber(3))}
	for i := 4; i <= 7; i++ {
		args = append(args, clamp(float64(L.CheckNumber(i)), 0, 255))
	}
	o.send(boundary.CanvasPixel, args...)
	return 0
}

func toNumber(vs []any, i int) (float64, bool) {
	if i >= len(vs) {
		return 0, false
	}
	switch v := vs[i].(type) {
	case float64:
		return v, true
	case int:
		return float64(v), true
	}
	return 0, false
}
