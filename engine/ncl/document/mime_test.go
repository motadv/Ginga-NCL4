package document_test

import (
	"testing"

	. "ncl4/engine/ncl/document"
)

func TestMedia_MIME_InferredFromTheExtension(t *testing.T) {
	cases := map[string]string{
		"clip.mp4":     "video/mp4",
		"clip.WEBM":    "video/webm",
		"pic.png":      "image/png",
		"pic.jpeg":     "image/jpeg",
		"icon.svg":     "image/svg+xml",
		"note.txt":     "text/plain",
		"page.htm":     "text/html",
		"sound.mp3":    "audio/mpeg",
		"sound.ogg":    "audio/ogg",
		"sound.wav":    "audio/wav",
		"app.lua":      "application/x-ginga-NCLua",
		"nested.ncl":   "application/x-ginga-NCL",
		"data.bin":     "application/octet-stream",
		"no-extension": "application/octet-stream",
		"":             "application/octet-stream",
	}
	for src, want := range cases {
		if got := (&Media{Src: src}).MIME(); got != want {
			t.Errorf("MIME(src %q) = %q, want %q", src, got, want)
		}
	}
}

func TestMedia_MIME_DeclaredTypeWinsOverTheExtension(t *testing.T) {
	m := &Media{Src: "page.txt", Type: "text/html"}
	if got := m.MIME(); got != "text/html" {
		t.Errorf("MIME = %q, want the declared text/html", got)
	}
}
