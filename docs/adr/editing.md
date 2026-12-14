# An editing command is the D.5.6 table on the document's edit topic, and the Kernel applies it as new kept and presented documents

## Context

Editing commands (A.3.22.2) reach a running document from a DTV service on the broker and from an NCLua object's `edit` events (D.5.6). Both need one path, and a running document must survive an edit and stay restartable.

## Decision

- **One topic per document**, `{doc}/edit`, not retained, with a `{doc}/edit/result` answering every command. The payload is the D.5.6 table as JSON, the same for the broker and for a script. The A.3.22 command string never enters the Engine.
- **The entry point decides the scope.** A script's edit is presentation-scoped, and a broker edit is document-scoped unless it says otherwise. The original document is kept for a restart.
- **The Shell parses, the Kernel applies.** The Shell parses the fragment without context. The Kernel checks it in context against a copy of the presented document, applies it, and re-checks the whole result ([parser-pipeline](parser-pipeline.md)). Any error rejects the whole command and leaves every value unchanged.
- **An edit makes new values.** A document-scoped edit makes a new kept and presented document, and a presentation-scoped one only a new presented document. The running state is carried over, so a start's RuntimeState survives. A restart builds again from the kept document.
- **What an edit causes is Commanded**, since the Player has done nothing yet. Edits apply in arrival order.
- **A removal removes only what it names.** What named the removed node or interface stays written and reaches Void, and `{doc}/edit/result` lists it as `voided` ([void](void.md)).
- **A removed node is aborted first**, with each presented Referrer of it, so Links react to the `aborts` of everything occurring under them, and only then is the node removed.
- **Structure revised is published as each part leaves**, carrying the parts that were added or removed, for each listener to update its own state. It is published for an edit and for a Remote devices copy alike. Links that leave are published before any abort, so they never fire on it, and removed nodes after their aborts. A removed part is valid only during that Reaction, and no module keeps it.
- **A time reference is wall time**, scheduled by the Shell. Presentation time is for Links.

## Options

- Per-node edit topics: MQTT orders per topic only, and a head edit has no node.
- Stopping a removed node: it counts an occurrence and fires `onEnd` as if the node ended naturally.
- Rebuilding the running tree from the revised document: it loses RuntimeState.
- Removing with a node what binds it: it drops working binds of a link along with the broken one ([void](void.md)).
- Reloading the App bundle for a restart: it loses document-scoped edits.

## Consequences

Whole-document re-checking costs time proportional to the document, measured before any incremental check is considered. The Engine trusts whatever reaches the edit topic, since the broker's ACL decides who may publish.

Decided in [Choose the Engine's internal structure](https://github.com/motadv/NCL4/issues/429) and [Choose the Parser's layering](https://github.com/motadv/NCL4/issues/430); what a removal leaves in [#588](https://github.com/motadv/NCL4/issues/588). Norm: A.3.22.2 pp.168–175 (Table A.38), A.4.1 p.178; NBR 25608 D.5.6.
