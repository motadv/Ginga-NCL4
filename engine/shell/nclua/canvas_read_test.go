package nclua_test

import (
	"encoding/json"
	. "ncl4/engine/shell/nclua"
	"sync"
	"testing"

	"ncl4/engine/kernel/boundary"
)

type renderer struct {
	mu     sync.Mutex
	reads  []boundary.CanvasRead
	done   int
	answer func(boundary.CanvasRead) CanvasReply
}

func (r *renderer) read(read boundary.CanvasRead) (<-chan CanvasReply, func()) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.reads = append(r.reads, read)
	answers := make(chan CanvasReply, 1)
	if r.answer != nil {
		answers <- r.answer(read)
	}
	return answers, func() {
		r.mu.Lock()
		r.done++
		r.mu.Unlock()
	}
}

func (r *renderer) sent() []boundary.CanvasRead {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]boundary.CanvasRead(nil), r.reads...)
}

func startRendered(t *testing.T, r *renderer, src, code string) *harness {
	t.Helper()
	return launch(t, Config{Src: src, Code: []byte(code), Canvas: &CanvasSize{Width: 300, Height: 100}, CanvasRead: r.read}, nil)
}

func values(vs ...any) func(boundary.CanvasRead) CanvasReply {
	return func(r boundary.CanvasRead) CanvasReply {
		return CanvasReply{boundary.CanvasAnswer{ID: r.ID, Values: vs}, true}
	}
}

func asJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestMeasureTextIsAnsweredByTheRenderer(t *testing.T) {
	r := &renderer{answer: values(48, 23)}
	h := startRendered(t, r, "main.lua", `
		canvas:attrFont('Tiresias', 20)
		local dx, dy = canvas:measureText('Hello')
		event.post('out', {class='user', dx=dx, dy=dy})
	`)
	if p := posts(h.settled()); len(p) != 1 || p[0]["dx"] != 48.0 || p[0]["dy"] != 23.0 {
		t.Fatalf("posts = %v, want the renderer's 48, 23 (D.4.6 p.381, ADR nclua)", p)
	}
	reads := r.sent()
	if len(reads) != 1 {
		t.Fatalf("reads = %+v, want one", reads)
	}
	want := `{"id":"","width":300,"height":100,"ops":[{"canvas":0,"op":"attrFont","args":["Tiresias",20,""]}],"canvas":0,"op":"measureText","args":["Hello"]}`
	if got := asJSON(t, reads[0]); got != want {
		t.Errorf("read = %s\nwant %s: the font it measures with goes first (ADR nclua)", got, want)
	}
	if r.done != 1 {
		t.Errorf("done called %d times, want once the answer came", r.done)
	}
}

func TestAReadSendsWhatIsPendingWithoutShowingIt(t *testing.T) {
	r := &renderer{answer: values(0, 0, 255, 255)}
	h := startRendered(t, r, "main.lua", `
		canvas:attrColor('blue')
		canvas:drawRect('fill', 0, 0, 10, 10)
		local cr, cg, cb, ca = canvas:pixel(5, 5)
		event.post('out', {class='user', b=cb})
		canvas:flush()
		canvas:flush()
	`)
	outs := h.settled()
	if p := posts(outs); len(p) != 1 || p[0]["b"] != 255.0 {
		t.Fatalf("posts = %v, want the pixel's blue 255", p)
	}
	reads := r.sent()
	if len(reads) != 1 || len(reads[0].Ops) != 2 || reads[0].Op != boundary.CanvasPixel || asJSON(t, reads[0].Args) != `[5,5]` {
		t.Fatalf("reads = %+v, want pixel(5, 5) after the colour and the rect (ADR nclua)", reads)
	}
	bs := batches(outs)
	if len(bs) != 1 || len(bs[0].Ops) != 2 || bs[0].Applied != 2 {
		t.Errorf("batches = %+v, want one flush with the frame as drawn, its 2 ops already applied by the read", bs)
	}
}

func TestDrawingARefusedReadCarriedIsFlushed(t *testing.T) {
	r := &renderer{answer: func(read boundary.CanvasRead) CanvasReply {
		return CanvasReply{CanvasAnswer: boundary.CanvasAnswer{ID: read.ID, Error: "no Player to answer"}}
	}}
	h := startRendered(t, r, "main.lua", `
		canvas:drawRect('fill', 0, 0, 10, 10)
		canvas:measureText('hi')
		canvas:drawLine(0, 0, 1, 1)
		canvas:measureText('hi')
		canvas:flush()
	`)
	bs := batches(h.settled())
	if len(bs) != 1 || len(bs[0].Ops) != 2 || bs[0].Applied != 0 {
		t.Fatalf("batches = %+v, want both ops, none applied: no renderer got them (ADR nclua)", bs)
	}
	if reads := r.sent(); len(reads) != 2 || len(reads[1].Ops) != 2 {
		t.Errorf("reads = %+v, want the second read to carry both ops again", reads)
	}
}

func TestAFailedOrLateReadReturnsNilAndAMessage(t *testing.T) {
	cases := map[string]*renderer{
		"no Player": {answer: func(r boundary.CanvasRead) CanvasReply {
			return CanvasReply{CanvasAnswer: boundary.CanvasAnswer{Error: "no Player"}}
		}},
		"past the deadline": {},
	}
	for name, r := range cases {
		t.Run(name, func(t *testing.T) {
			h := startRendered(t, r, "main.lua", `
				local ok, dx, err = pcall(canvas.measureText, canvas, 'hi')
				event.post('out', {class='user', ok=ok, dx=dx == nil, err=err})
			`)
			p := posts(h.settled())
			if len(p) != 1 || p[0]["ok"] != true || p[0]["dx"] != true {
				t.Fatalf("posts = %v, want nil and the script going on (D.3.2 p.361, ADR nclua)", p)
			}
			if err, _ := p[0]["err"].(string); err == "" {
				t.Errorf("err = %v, want a message", p[0]["err"])
			}
			if r.done != 1 {
				t.Errorf("done called %d times, want once", r.done)
			}
		})
	}
}

func TestNewFromAnImageIsResolvedAgainstTheScriptsSrc(t *testing.T) {
	r := &renderer{answer: values(64, 32)}
	h := startRendered(t, r, "scripts/main.lua", `
		local img = canvas:new('../shared/image-1.png')
		local w, h = img:attrSize()
		img:attrOpacity(128)
		canvas:compose(0, 0, img)
		canvas:flush()
		event.post('out', {class='user', size=w..'x'..h})
	`)
	outs := h.settled()
	if p := posts(outs); len(p) != 1 || p[0]["size"] != "64x32" {
		t.Fatalf("posts = %v, want the image's 64 x 32 (D.4.3 p.365)", p)
	}
	reads := r.sent()
	if len(reads) != 1 || reads[0].Op != boundary.CanvasNew || reads[0].Canvas != 1 || asJSON(t, reads[0].Args) != `["shared/image-1.png"]` {
		t.Fatalf("reads = %+v, want new canvas 1 from shared/image-1.png (ADR nclua)", reads)
	}
	bs := batches(outs)
	if len(bs) != 1 || asJSON(t, bs[0].Ops) != `[{"canvas":1,"op":"attrOpacity","args":[128]},{"canvas":0,"op":"compose","args":[0,0,1,0,0,64,32]}]` {
		t.Errorf("batches = %+v, want the new canvas used as canvas 1, its crop the image", bs)
	}
}

func TestAnImageThatCannotBeReadGivesNilAndAMessage(t *testing.T) {
	r := &renderer{answer: func(read boundary.CanvasRead) CanvasReply {
		return CanvasReply{boundary.CanvasAnswer{ID: read.ID, Error: "shared/missing.png could not be decoded"}, true}
	}}
	h := startRendered(t, r, "main.lua", `
		local img, err = canvas:new('shared/missing.png')
		event.post('out', {class='user', img=img == nil, err=err})
	`)
	if p := posts(h.settled()); len(p) != 1 || p[0]["img"] != true || p[0]["err"] == nil {
		t.Fatalf("posts = %v, want nil and the message (D.4.3 p.365)", p)
	}
}

func TestDumpSavesRelativeToTheApplicationsRoot(t *testing.T) {
	r := &renderer{answer: values(true)}
	h := startRendered(t, r, "scripts/main.lua", `
		local ok = canvas:dump('/shots/a.png', 'jpeg', 0.5, true)
		local nopath, err = canvas:dump(nil)
		event.post('out', {class='user', ok=ok, nopath=nopath, err=err})
	`)
	if p := posts(h.settled()); len(p) != 1 || p[0]["ok"] != true || p[0]["nopath"] != false || p[0]["err"] != "invalid argument" {
		t.Fatalf("posts = %v, want true, then false and invalid argument for a nil path (D.4.5 p.377)", p)
	}
	reads := r.sent()
	if len(reads) != 1 || reads[0].Op != boundary.CanvasDump || asJSON(t, reads[0].Args) != `["shots/a.png","jpeg",0.5,true]` {
		t.Fatalf("reads = %+v, want one dump of shots/a.png (D.4.5 p.377)", reads)
	}
}

func TestDumpDefaultsItsFormatQualityAndForce(t *testing.T) {
	r := &renderer{answer: func(read boundary.CanvasRead) CanvasReply {
		return CanvasReply{boundary.CanvasAnswer{ID: read.ID, Error: "file already exists"}, true}
	}}
	h := startRendered(t, r, "main.lua", `
		local ok, err = canvas:dump('a.jpg', 'gif', 7)
		event.post('out', {class='user', ok=ok, err=err})
	`)
	if p := posts(h.settled()); len(p) != 1 || p[0]["ok"] != false || p[0]["err"] != "file already exists" {
		t.Fatalf("posts = %v, want false and the renderer's message (D.4.5 p.377)", p)
	}
	if reads := r.sent(); len(reads) != 1 || asJSON(t, reads[0].Args) != `["a.jpg","jpeg",0.75,false]` {
		t.Fatalf("reads = %+v, want jpeg, 0.75 and no force (D.4.5 p.377)", reads)
	}
}
