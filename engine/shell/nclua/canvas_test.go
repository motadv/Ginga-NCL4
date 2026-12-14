package nclua_test

import (
	"encoding/json"
	. "ncl4/engine/shell/nclua"
	"testing"

	"ncl4/engine/kernel/boundary"
)

func startWithCanvas(t *testing.T, size *CanvasSize, code string) *harness {
	t.Helper()
	return launch(t, Config{Src: "main.lua", Code: []byte(code), Canvas: size}, nil)
}

func batches(outs []Out) []boundary.CanvasBatch {
	var bs []boundary.CanvasBatch
	for _, o := range outs {
		if o.Canvas != nil {
			bs = append(bs, *o.Canvas)
		}
	}
	return bs
}

func opsJSON(t *testing.T, b boundary.CanvasBatch) string {
	t.Helper()
	got, err := json.Marshal(b.Ops)
	if err != nil {
		t.Fatal(err)
	}
	return string(got)
}

func TestAnObjectWithNoRegionHasNoCanvas(t *testing.T) {
	h := startWithCanvas(t, nil, `event.post('out', {class='user', none=(canvas == nil)})`)
	if p := posts(h.settled()); len(p) != 1 || p[0]["none"] != true {
		t.Fatalf("posts = %v, want canvas == nil (D.4.2 p.364)", p)
	}
}

func TestAttrSizeAnswersTheRegionsSize(t *testing.T) {
	h := startWithCanvas(t, &CanvasSize{Width: 300, Height: 100}, `
		local w, h = canvas:attrSize()
		event.post('out', {class='user', w=w, h=h})
	`)
	if p := posts(h.settled()); len(p) != 1 || p[0]["w"] != 300.0 || p[0]["h"] != 100.0 {
		t.Fatalf("posts = %v, want 300 x 100 with no round trip (D.4.4 p.366, ADR nclua)", p)
	}
}

func TestDrawingGoesOutAsOneBatchOnFlush(t *testing.T) {
	h := startWithCanvas(t, &CanvasSize{Width: 300, Height: 100}, `
		canvas:attrColor('red')
		canvas:drawRect('fill', 0, 0, 300, 100)
		canvas:drawLine(0, 0, 10, 10)
		canvas:flush()
	`)
	bs := batches(h.settled())
	if len(bs) != 1 {
		t.Fatalf("batches = %v, want one, sent on flush (ADR nclua)", bs)
	}
	if bs[0].Width != 300 || bs[0].Height != 100 {
		t.Errorf("batch size = %d x %d, want the main canvas's 300 x 100", bs[0].Width, bs[0].Height)
	}
	want := `[{"canvas":0,"op":"attrColor","args":[255,0,0,255]},` +
		`{"canvas":0,"op":"drawRect","args":["fill",0,0,300,100]},` +
		`{"canvas":0,"op":"drawLine","args":[0,0,10,10]}]`
	if got := opsJSON(t, bs[0]); got != want {
		t.Errorf("ops = %s\nwant %s", got, want)
	}
}

func TestNothingGoesOutBeforeAFlushOrForAnEmptyOne(t *testing.T) {
	h := startWithCanvas(t, &CanvasSize{Width: 10, Height: 10}, `
		canvas:flush()
		canvas:drawRect('fill', 0, 0, 1, 1)
	`)
	if bs := batches(h.settled()); len(bs) != 0 {
		t.Fatalf("batches = %v, want none: the flush had nothing to send and the rect is not flushed", bs)
	}
}

func TestArgumentsFollowTheNormsRules(t *testing.T) {
	h := startWithCanvas(t, &CanvasSize{Width: 100, Height: 50}, `
		canvas:attrColor(300, -4, 10, 999)       -- clamped to 0..255 (D.4.4 p.367)
		canvas:attrColor('chartreuse')            -- not an NCL colour: black (D.4.4 p.367)
		canvas:attrFont('Tiresias', -3, 'oblique') -- size 0, style nil (D.4.4 p.368)
		canvas:attrClip(-5, 10, 500, 100)          -- inside the canvas (D.4.4 p.369)
		canvas:drawRect('hollow', 1, 2, -3, 4)     -- fill, width 0 (D.4.5 p.373)
		canvas:drawEllipse('pie', 5, 5, 4, 4, 0, 90) -- fill (D.4.5 p.375)
		canvas:flush()
	`)
	bs := batches(h.settled())
	if len(bs) != 1 {
		t.Fatalf("batches = %v, want one", bs)
	}
	want := `[{"canvas":0,"op":"attrColor","args":[255,0,10,255]},` +
		`{"canvas":0,"op":"attrColor","args":[0,0,0,255]},` +
		`{"canvas":0,"op":"attrFont","args":["Tiresias",0,""]},` +
		`{"canvas":0,"op":"attrClip","args":[0,10,100,40]},` +
		`{"canvas":0,"op":"drawRect","args":["fill",1,2,0,4]},` +
		`{"canvas":0,"op":"drawEllipse","args":["fill",5,5,4,4,0,90]}]`
	if got := opsJSON(t, bs[0]); got != want {
		t.Errorf("ops = %s\nwant %s", got, want)
	}
}

func TestAColorNameIgnoresCase(t *testing.T) {
	h := startWithCanvas(t, &CanvasSize{Width: 10, Height: 10}, `
		canvas:attrColor('WHITE')  -- one of the 16 NCL colors (D.4.4 p.367), whose names follow CSS2 and ignore case (A.3.2.2 p.107)
		canvas:attrColor('Navy')
		canvas:attrColor('ORANGE') -- not an NCL color in any case: black (D.4.4 p.367)
		canvas:flush()
	`)
	bs := batches(h.settled())
	if len(bs) != 1 {
		t.Fatalf("batches = %v, want one", bs)
	}
	want := `[{"canvas":0,"op":"attrColor","args":[255,255,255,255]},` +
		`{"canvas":0,"op":"attrColor","args":[0,0,128,255]},` +
		`{"canvas":0,"op":"attrColor","args":[0,0,0,255]}]`
	if got := opsJSON(t, bs[0]); got != want {
		t.Errorf("ops = %s\nwant %s", got, want)
	}
}

func TestAttributeGettersAnswerWhatWasSet(t *testing.T) {
	h := startWithCanvas(t, &CanvasSize{Width: 100, Height: 50}, `
		canvas:attrColor('navy')
		local r, g, b, a = canvas:attrColor()
		canvas:attrFont('Tiresias', 20, 'bold')
		local face, size, style = canvas:attrFont()
		local x, y, w, h = canvas:attrClip()
		event.post('out', {class='user', color={r, g, b, a}, font={face, size, style}, clip={x, y, w, h}})
	`)
	p := posts(h.settled())
	if len(p) != 1 {
		t.Fatalf("posts = %v, want one", p)
	}
	got, _ := json.Marshal(map[string]any{"color": p[0]["color"], "font": p[0]["font"], "clip": p[0]["clip"]})
	if want := `{"clip":[0,0,100,50],"color":[0,0,128,255],"font":["Tiresias",20,"bold"]}`; string(got) != want {
		t.Errorf("attributes = %s, want %s: the clip starts as the whole canvas (D.4.4)", got, want)
	}
}

func TestOffscreenCanvasesAreNumberedAndComposed(t *testing.T) {
	h := startWithCanvas(t, &CanvasSize{Width: 100, Height: 50}, `
		local off = canvas:new(-4, 20)
		local w, h = off:attrSize()
		off:attrColor('lime')
		off:drawRect('fill', 0, 0, 10, 10)
		canvas:compose(5, 6, off)
		canvas:compose(1, 2, off, 3, 4, 5, -6)
		canvas:flush()
		event.post('out', {class='user', w=w, h=h})
	`)
	outs := h.settled()
	if p := posts(outs); len(p) != 1 || p[0]["w"] != 0.0 || p[0]["h"] != 20.0 {
		t.Fatalf("posts = %v, want the offscreen canvas 0 x 20, a negative width taken as 0 (D.4.3 p.365)", p)
	}
	bs := batches(outs)
	if len(bs) != 1 {
		t.Fatalf("batches = %v, want one", bs)
	}
	want := `[{"canvas":1,"op":"new","args":[0,20]},` +
		`{"canvas":1,"op":"attrColor","args":[0,255,0,255]},` +
		`{"canvas":1,"op":"drawRect","args":["fill",0,0,10,10]},` +
		`{"canvas":0,"op":"compose","args":[5,6,1,0,0,0,20]},` +
		`{"canvas":0,"op":"compose","args":[1,2,1,3,4,5,0]}]`
	if got := opsJSON(t, bs[0]); got != want {
		t.Errorf("ops = %s\nwant %s: compose takes the src's crop, the whole canvas, when no region is given (D.4.6 p.379)", got, want)
	}
}

func TestAPolygonIsDrawnWhenItsDrawerGetsNil(t *testing.T) {
	h := startWithCanvas(t, &CanvasSize{Width: 100, Height: 50}, `
		canvas:drawPolygon('close')(1, 1)(10, 1)(10, 10)()
		local drawer = canvas:drawPolygon('star')
		drawer(0, 0)
		drawer()
		local ok = pcall(drawer)
		canvas:flush()
		event.post('out', {class='user', again=ok})
	`)
	outs := h.settled()
	if p := posts(outs); len(p) != 1 || p[0]["again"] != false {
		t.Fatalf("posts = %v, want a second nil to the drawer to raise an error (D.4.5 p.374)", p)
	}
	bs := batches(outs)
	want := `[{"canvas":0,"op":"drawPolygon","args":["close",1,1,10,1,10,10]},` +
		`{"canvas":0,"op":"drawPolygon","args":["fill",0,0]}]`
	if len(bs) != 1 || opsJSON(t, bs[0]) != want {
		t.Fatalf("batches = %v, want ops %s", bs, want)
	}
}

func TestTheMainCanvasKeepsWhatTheFormatterControls(t *testing.T) {
	h := startWithCanvas(t, &CanvasSize{Width: 100, Height: 50}, `
		canvas:attrOpacity(10)
		canvas:attrRotation(90)
		local scaled = pcall(canvas.attrScale, canvas, 10, 10)
		local ellipse = pcall(canvas.drawEllipse, canvas, 'arc', 1, 1, 2, 2, nil, 90)
		canvas:flush()
		event.post('out', {class='user', opacity=canvas:attrOpacity(), rotation=canvas:attrRotation(), scaled=scaled, ellipse=ellipse})
	`)
	outs := h.settled()
	p := posts(outs)
	if len(p) != 1 || p[0]["opacity"] != 255.0 || p[0]["rotation"] != 0.0 || p[0]["scaled"] != false || p[0]["ellipse"] != false {
		t.Fatalf("posts = %v, want opacity 255 and rotation 0 kept, attrScale on the main canvas an error, and a nil angle an error (D.4.5 p.375)", p)
	}
	if bs := batches(outs); len(bs) != 0 {
		t.Errorf("batches = %v, want none: nothing was drawn", bs)
	}
}

func TestAnOffscreenScaleKeepsItsProportionOnTrue(t *testing.T) {
	h := startWithCanvas(t, &CanvasSize{Width: 100, Height: 50}, `
		local off = canvas:new(40, 20)
		off:attrScale(80, true)
		local w, h = off:attrScale()
		off:attrScale(false, 5)
		local w2, h2 = off:attrScale()
		event.post('out', {class='user', scale={w, h, w2, h2}})
	`)
	p := posts(h.settled())
	got, _ := json.Marshal(p[0]["scale"])
	if want := `[80,40,80,5]`; string(got) != want {
		t.Errorf("scale = %s, want %s: true keeps the proportion, false the current value (D.4.4 p.372)", got, want)
	}
}

func TestAReadWithNoAnswerFailsWithAMessage(t *testing.T) {
	h := startWithCanvas(t, &CanvasSize{Width: 100, Height: 50}, `
		local dx, err = canvas:measureText('hi')
		local img, err2 = canvas:new('logo.png')
		event.post('out', {class='user', dx=dx == nil, err=type(err), img=img == nil, err2=type(err2)})
	`)
	p := posts(h.settled())
	if len(p) != 1 || p[0]["dx"] != true || p[0]["err"] != "string" || p[0]["img"] != true || p[0]["err2"] != "string" {
		t.Fatalf("posts = %v, want nil and an error message from each read (ADR nclua)", p)
	}
}
