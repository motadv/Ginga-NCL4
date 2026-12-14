# A Nested document runs as a Kernel state nested in its parent's, and presents inside the NCL media's region

A `<media>` of type `application/x-ginga-NCL` embeds a whole NCL document in another (A.3.5 p.112). It has no `instance` or `refer` (p.117), and its descriptor names no `player`, because "a specific NCL formatter for each display device is defined by the TV 3.0 Ginga Common Core" (A.3.7 p.120). The norm says nothing more about how it runs. Ginga-NCL 0.13.6 plays such a media with a child formatter, because its formatter is a player. The parent sees one temporal chain per `<port>` of the child (DECL §4; [ginga-engines.md](../research/arch/ginga-engines.md)). The Kernel is `Step(state, input) → (state, outputs)` over plain-data state ([Choose the Engine's internal structure](https://github.com/motadv/NCL4/issues/429)).

**The child is a nested Kernel state.** Its kept document, presented document and runtime model are held inside the parent's state. The composer steps it synchronously within the parent's Reaction and names its outputs and script instances on the wire; the Nested documents Kernel module holds where the child sits and what the boundary is. Every other Kernel module runs on a nested state as it does on the top-level one and never checks depth. Only the composer and the Nested documents module know the boundary: the module applies the media's actions to the child's `<body>`, turns transitions on the child's ports into transitions on the media's anchors in the same Reaction, maps a property the media declares to the child interface it names, and folds the child's next due time into the parent's; the composer merges the child's fonts into the parent's `head` and runs the child's own Editing and NCLua state. The Shell sees one Kernel.

**The child is parsed at load.** It is part of the Document graph, and the Parser checks it like the main document: any error in it fails the load. A document that embeds itself, directly or through other NCL media, is a load error.

**The child lives as long as its parent.** Like a `<context>`, it keeps its property values across stops and starts of the media. A start replays its body's start, and the document is not rebuilt.

**On the wire, the child's nodes are ordinary nodes under the media's path** (`…/<nclMedia>/<childBody>/…`). The Player renders them as it renders any node. The media's region is the child's screen: the child's regions are laid out inside it, so the descriptor that places the media places the whole child.

**Each document keeps its own `application` group and its own key control.** `currentFocus` is a `focusIndex` and `currentKeyMaster` is an `id`, so both mean something only within one document. The parent focuses and selects the NCL media like any media with its own navigation. From then on, the child navigates its own Focus, and arrows never leave it. BACK returns control one level up, and so does the media ending. The virtual keyboard follows the document that holds the keys. The `default`, `system`, `user` and device-class groups are one environment that every document shares.

**Edits reach the child only through its parent.** A transport edit names a document in the private base, and the child is not one. It reaches the child only as the NCL media's node. An NCLua object edits only its own document, and edits to the child are checked against the child's kept document.

Rejected:
- A child Kernel behind the Shell, played like any player (Ginga-NCL 0.13.6). A transition crossing the boundary would take several Reactions through the Shell, so the parent and child would never change together.
- Grafting the child's `<body>` into the parent's runtime model. The two documents' ids, connector bases, regions and settings nodes would mix.
- A single `application` group shared with the parent. Its `focusIndex` and `id` values would need a qualified syntax the norm does not define.

Consequences: key control becomes a chain with one level per document, a change to the Engine-owned key control in [per-node-topics](per-node-topics.md). How the media's anchors and properties map to the child's ports is a reading of the norm, held by Conformance cases.

Status: decided in [Choose how the Engine hosts a nested NCL document](https://github.com/motadv/NCL4/issues/462); built in [P11.1 Host Nested documents in their own Kernel module](https://github.com/motadv/NCL4/issues/536).

Norm: A.3.5 pp.112, 117; A.3.7 p.120; A.3.13 pp.140–141; Table A.17 p.112; Table A.19 p.114; A.4.3; A.4.4.
