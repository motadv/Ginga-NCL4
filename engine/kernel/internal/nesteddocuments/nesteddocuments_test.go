package nesteddocuments_test

import (
	"testing"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/kernel/internal/nesteddocuments"
	"ncl4/engine/ncl/document"
)

func media(id, path string) *document.Node {
	return &document.Node{ID: id, Path: path, Type: document.NodeMedia}
}

func TestComposeNamesTheDocumentsPathsUnderTheMedia(t *testing.T) {
	body := document.NewBody("main")
	body.Children = []*document.Node{
		media("video", "video"),
		{ID: "ctx", Path: "ctx", Type: document.NodeContext, Children: []*document.Node{media("image", "ctx/image")}},
	}
	s := nesteddocuments.Open(&document.Document{ID: "app", Body: body}, nil)
	for path, want := range map[string]string{
		"video":     "document/main/video",
		"ctx/image": "document/main/ctx/image",
		"main":      "document/main",
		"main/l":    "document/main/l",
		"RED":       "",
		"":          "",
	} {
		if got := s.Compose("document", path); got != want {
			t.Errorf("Compose(%q) = %q, want %q", path, got, want)
		}
	}
}

func TestComposeKeepsADocumentsOwnPathsOutOfItsNestedOnes(t *testing.T) {
	body := document.NewBody("childBody")
	body.Children = []*document.Node{media("green", "green"), media("sub", "sub")}
	nested := document.NewBody("subBody")
	nested.Children = []*document.Node{media("gray", "gray")}
	s := nesteddocuments.Open(&document.Document{ID: "child", Body: body}, []boundary.NestedDocument{
		{MediaPath: "sub", Document: &document.Document{ID: "grand", Body: nested}},
	})
	for path, want := range map[string]string{
		"green":                     "document/childBody/green",
		"childBody":                 "document/childBody",
		"childBody/l":               "document/childBody/l",
		"sub/subBody/gray":          "document/childBody/sub/subBody/gray",
		"sub/subBody":               "document/childBody/sub/subBody",
		"e2eNested/childBody/green": "",
	} {
		if got := s.Compose("document", path); got != want {
			t.Errorf("Compose(%q) = %q, want %q", path, got, want)
		}
	}
}
