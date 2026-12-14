package boundary

import "ncl4/engine/ncl/document"

// ApplicationStarted comes when the Engine runs the app, where the application group's lifetime begins (A.3.5 p.112).
type ApplicationStarted struct{}

// DocumentStarted comes on the first run and on every startDocument, once the document is presented and before its body starts.
type DocumentStarted struct{}

// DocumentStopping comes when the document is told to stop, before any of its events stops (A.3.22.2 p.172).
type DocumentStopping struct{}

// DocumentStopped comes once every event of a stopped document has stopped; the application goes on (A.3.22.2 p.172).
type DocumentStopped struct{}

// ApplicationFinished comes when the Engine clears the app, once its media have stopped.
type ApplicationFinished struct{}

// OwnedLink is one Link and the composition that owns it, carried by StructureRevised.
type OwnedLink struct {
	Owner *document.Node
	Link  *document.Link
}

// StructureRevised comes as each part joins or leaves the running tree, from an edit or from Remote devices' copies (ADR editing).
type StructureRevised struct {
	AddedNodes   []*document.Node
	RemovedNodes []*document.Node
	AddedLinks   []OwnedLink
	RemovedLinks []OwnedLink
	// Rebound says the running tree was rebound from an edited document, so existing Links may address different anchors.
	Rebound bool
}

func (ApplicationStarted) kernelRequest()  {}
func (DocumentStarted) kernelRequest()     {}
func (DocumentStopping) kernelRequest()    {}
func (DocumentStopped) kernelRequest()     {}
func (ApplicationFinished) kernelRequest() {}
func (StructureRevised) kernelRequest()    {}

func (ApplicationStarted) Name() string  { return "application-started" }
func (DocumentStarted) Name() string     { return "document-started" }
func (DocumentStopping) Name() string    { return "document-stopping" }
func (DocumentStopped) Name() string     { return "document-stopped" }
func (ApplicationFinished) Name() string { return "application-finished" }
func (StructureRevised) Name() string    { return "structure-revised" }
