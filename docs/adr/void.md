# A reference to a node or interface the document does not have reaches Void, and a removal removes only what it names

`removeNode` and `removeInterface` remove one node or interface (Table A.38 p.174), and the norm does not say what happens to the links, ports and switch entries that still name it. An author can also name a node that was never written. Before this decision, a removal dropped every link with a bind naming the removed node, every port naming it and the switch entries naming it. A link `onBegin x start a, b, removed` was dropped whole, so `a` and `b` stopped starting. The editing code also kept its own copy of the binder's rules for what a removal breaks (#588).

**Void is what a reference reaches when it names a node or interface the document does not have.** It applies to a bind's `component` and `interface`, a port's, a `switchPort` mapping's, a `bindRule`'s `constituent`, a `defaultComponent` and a `refer`. A path that ends nowhere also reaches Void: a path through a switch with no member, or a `switchPort` with no mapping for the member (A.3.9 p.133). Void exists only in the bound document and the Kernel. It is not NCL syntax, it is never a node of the tree, and no Player, script or observer ever sees it.

**A removal removes only what it names.** The links, ports and switch entries that named a removed node or interface stay as written, and now reach Void. The Referrers of a removed node reach Void too, because their `refer` names nothing: whoever removes a node takes the consequences. The removed node, and each Referrer of it that is presented, is aborted first, so Links react to their `aborts` ([editing](editing.md)). Adding a node or interface with the same `id` again makes every reference that names it reach it again, because the document text never stopped naming it.

**Void does nothing and has no value.**
- An action on Void does nothing, and a condition on Void never fires. A `set` whose `$anyName` value reads Void assigns nothing (A.3.9 p.133). In a `seq`, an action on Void still waits its `delay`.
- A read of Void gives no value: no Event state, no property value, no `occurrences`.
- An `<assessmentStatement>` that reads no value is unknown. A `<compoundStatement>` (A.3.9 p.134) is three-valued: `isNegated` keeps unknown unknown; `and` is false if any child is false, otherwise unknown if any is unknown; `or` is true if any child is true, otherwise unknown if any is unknown. A condition holds only when it is true, so `Void.p == "v"` and its negation both leave the link unfired.
- A `bindRule` whose constituent is Void is skipped, so the switch tries its next rule. A `defaultComponent` on Void means the switch has no default, and a mapping on Void counts as not written (A.3.10 pp.134–136).

**A reference that names nothing is a warning at load.** It raises a Warn Code ([diagnostics](diagnostics.md)), so the kept document of a document-scoped removal still restarts, and an author sees the warning when validating. References to connectors, descriptors, regions, rules and transitions stay Errors. Void does not cover them (#590).

**The edit result lists what the edit left at Void.** `{doc}/edit/result` carries `voided`: each bind (named by its link), port, `bindRule`, `defaultComponent` and mapping whose reference reached something before the edit and reaches Void after it. An unnamed link is labelled `composite/link[N]`, as a label only, since nothing is removed by position.

Rejected:
- Dropping every link, port and switch entry that names what was removed. It drops the working binds of a link along with the broken one, and puts a second copy of the binder's rules in the editing code.
- Dropping only the broken bind, and the link when a role falls below its `min`. Each place a reference sits needs its own rule for what to drop.
- Reading an untouched node's defaults from Void for a path that ends nowhere. A statement would read a value from a node that does not exist, and `Void.state == sleeping` would hold.
- Refusing a `removeNode` while a `refer` reuses the node. Moving the Referent's definition into a Referrer was also rejected, because the edit would rewrite more than it names.
- Keeping a reference that names nothing an Error, which stops a document-scoped removal from restarting. Also rejected: marking in the kept document which references an edit left at Void, which records something NCL text cannot express.
- A `null` or Void written in NCL, which would extend the norm.

Consequences: a typo in a `component` no longer refuses the document. The document runs, the misnamed bind does nothing, and only the warning shows the mistake. The norm's statements are two-valued, and the third value lives only in the Kernel.

Decided in [Grill: report an edit's dropped links and ports from the bound document, or from the syntax-tree cascade](https://github.com/motadv/NCL4/issues/588). Built by [P10.2b](https://github.com/motadv/NCL4/issues/591): a removal aborts the removed node and its presented Referrers, removes only the named element, rebinds the rest, and answers with the references retained at Void.

Norm: A.3.9 pp.133–134, A.3.10 pp.134–136, A.3.12 pp.138–139, A.3.22.2 p.174 (Table A.38), A.4.2.8 p.182.
