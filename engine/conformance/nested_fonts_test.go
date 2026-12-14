package conformance_test

import (
	"testing"

	"ncl4/engine/kernel"
	"ncl4/engine/kernel/boundary"
	"ncl4/engine/shell/bundle"
)

// A.3.5 p.112: the child document's head joins the parent's, so a font it declares reaches the Player once per URL.
func TestANestedDocumentsFontsJoinTheParentsHead(t *testing.T) {
	result, err := bundle.LoadApp("", map[string]string{
		"main.ncl": `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head><fontBase><font fontFamily="Parent" src="fonts/parent.ttf"/></fontBase></head>
  <body id="main"><media id="document" src="child.ncl"/></body>
</ncl>`,
		"child.ncl": `<ncl id="child" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head><fontBase>
    <font fontFamily="Child" src="fonts/child.ttf"/>
    <font fontFamily="Shared" src="./fonts/parent.ttf"/>
  </fontBase></head>
  <body id="childBody"><media id="video" src="video.png"/></body>
</ncl>`,
	}, "")
	if err != nil {
		t.Fatal(err)
	}
	loaded := result.TakeLoaded()
	loaded.Epoch = contractEpoch
	state, err := kernel.Open(loaded)
	if err != nil {
		t.Fatal(err)
	}
	head := publishedProjection(t, state)[boundary.Projected{Leaf: boundary.LeafHead}]
	faces, ok := head.([]boundary.FontFace)
	if !ok {
		t.Fatalf("head = %#v, want font faces", head)
	}
	seen := map[string]int{}
	for _, f := range faces {
		seen[f.Src]++
	}
	for _, src := range []string{"fonts/parent.ttf", "fonts/child.ttf"} {
		if seen[src] != 1 {
			t.Errorf("font %q appears %d times, want once: %#v", src, seen[src], faces)
		}
	}
	if len(faces) != 2 {
		t.Errorf("head = %#v, want the parent's and the child's font", faces)
	}
}
