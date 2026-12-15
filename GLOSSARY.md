# NCL-TV30

An NCL 4.0 execution engine for the Brazilian TV 3.0 / Ginga standard: it runs an interactive multimedia document's synchronization logic and drives a separate presentation player over an MQTT broker.

## Participants

**Engine**:
The process that interprets an NCL document's synchronization logic, owns presentation state, and issues Commands. It talks to the other participants only through the broker.
_Avoid_: formatter

**Parser**:
The Engine's component that turns an App bundle's documents into the document model the Engine runs, and reports every way they break the norm or the target profile. Validation is part of parsing, not a separate stage.
_Avoid_: validator, front-end

**Kernel**:
The Engine's part that runs NCL semantics. It takes one input at a time (an Autonomous event, an editing command, a due timer, an NCLua player's post), runs the whole reaction to it, and returns the outputs. It does no I/O and never reads the clock: time reaches it as an input.
_Avoid_: core, runtime, formatter

**Reaction**:
Everything the Kernel does for one input, a due timer included: the transitions, the Links that fire, the follow-ups, and the outputs it returns. The Engine sends a reaction's outputs together, then one Metric.
_Avoid_: step (a Scenario's input or check), tick, cycle

**Reaction session**:
Everything one Kernel call needs while it runs: its own copy of the State, the composer that runs the Reaction table, the views every module reads, Presentation control's control, the record of the Reaction it is running, and the Nested documents it has stepped. The call opens it over its copy, every Reaction in the call runs inside it, and it commits the new State when the call ends. Its composer, views and control are built once for the call and read the State live. It is never copied and never outlives the call.
_Avoid_: context, transaction, unit of work

**Kernel module**:
One part of the Kernel that owns one part of its state, such as Links or Content time. It reads the rest only through read-only views, never calls another Kernel module, and meets the others only through the Reaction.
_Avoid_: component, service, manager (unless naming the norm's own, e.g. Context Manager)

**Presentation control**:
The Kernel module that applies Table A.22: the only one that changes an Event's state. It holds the Event state machines, composite derivation, Switch resolution and addressing by acting, Reuse groups and the runtime model; every other Kernel module asks it for a transition and reads its state through its views, and a feature that is not A.22 belongs to one of them.
_Avoid_: the Engine, presentation engine

**control**:
One Kernel call's working object over Presentation control's `State`, named for the A.22 aggregate it steps through. The Reaction session holds it and hands it every request; it resets what belongs to one request at the start of each. It keeps the notes that carry a transition from its Apply to its Applied, such as whether the Presentation instance changed and a Reuse group's held reports, apart from the State, and publishes Settled only once no stepped Applied is still open, at which point those notes must be empty. It changes the State it is given in place, reaches each node and Reuse group through a short-lived handle it never keeps, and returns the requests one request raised. It is the only part of Presentation control that sends: a handle reads and changes its own record, never sends.
_Avoid_: step, engine, context

**Reaction table**:
The Kernel's list of which Kernel modules respond, and in what order, to each kind of input, request and Event transition during a Reaction. It is the only place the modules are wired together.
_Avoid_: routing table (routing is reserved), dispatch table, event bus

**Domain event**:
A request in which a Kernel module states a fact about what it owns, such as a transition it applied or a document it presented, without saying what any other module should do about it. Each module that hears it turns it into its own work. Contrast with a request to an owner, which asks the module that owns a job to do it.
_Avoid_: notification, message, signal

**Request to an owner**:
A request in which one Kernel module asks the module that owns a job to do it, named in the imperative like that job, such as *Complete preparation* or *Decide pending start*. The owner decides, and may reply with an Answer.
_Avoid_: command, call

**Answer**:
The reply of the module that owned a Request to an owner, addressed to the module that asked, such as the settlement of an edit. It is not a Domain event, since it is for the asker alone.
_Avoid_: response, callback, result

**Transitioned**:
The Domain event Presentation control raises for each Event transition it applies, and the only way the other Kernel modules learn of one. The Reaction table names who hears it and in what order.
_Avoid_: transition event, notification

**Shell**:
The Engine's part that does its I/O. It receives inputs from the broker, its timers and the NCLua players, gives them to the Kernel one at a time, and carries out the outputs the Kernel returns.
_Avoid_: host, runner, adapter (one of its pieces)

**Player**:
The browser-side presentation surface of the Base device, one per service: a thin renderer that obeys Commands and reports Autonomous events, whose reports the Engine takes as what the viewer sees. Its Display record marks that it is there. It is a static page that any file server can deliver, reads the Active app's media from the same Bundle location as the Engine, and uses the device's resident font. It holds no synchronization or navigation logic and exposes no native media controls.
_Avoid_: client, frontend, viewer, Player service, Main Player, Secondary Player

**Base device**:
The receiver's own presentation, where any node with no device placement is shown (A.3.4). The Player presents the Base device, never a Remote device.
_Avoid_: main device, TV, primary screen

**Remote device**:
A home-network device registered with TV 3.0 WebServices under a device class, which presents the copies of nodes placed on its class and reports their transitions (A.3.20). It is not a Player, and its reports alone move its copies' Events.
_Avoid_: second screen, secondary device, companion (the norm's Companion Applications are another participant)

**Placement**:
Where a node is presented: the Base device, a device class, or one device of a class. It is the node's `device` property, else the `<regionBase>` device of its descriptor's region. With a `<descriptorSwitch>` it is resolved at each start that reaches the node and stays fixed while the node itself is occurring or paused (A.3.4, A.3.10, A.3.20.4). A node placed on a class is presented by one copy per device, each keeping the descriptor chosen when it was made, and the authored node stays sleeping.
_Avoid_: device (the participant), location, target

**Scene**:
The Player's record of what it presents, one record per object path. Each Command sets a target for one record, and the Scene reconciles the record to it.
_Avoid_: core, stage (the DOM surface it draws on)

**Multimodal component**:
A source of Autonomous events that senses one interaction modality (hand pose, voice, face expression, gaze) and reports Recognitions. It renders nothing, never subscribes, and is scoped to the service rather than the app, because camera consent is granted per service. It stands in for the TV 3.0 Common Core's Interaction Modules; interpreting a Recognition stays in the Engine.
_Avoid_: sensor, recognizer (the detection step inside it), input device

**NCLua player**:
The part of the Engine that runs one NCLua object's script and exchanges its events with the document (A.4.5); the norm's imperative player, or Lua player, for NCLua (A.4.1, D.3.2). It holds one Lua state per Presentation instance, from when the Lambda anchor leaves sleeping until it sleeps again. It controls the Events of the object's areas and properties: the script ends what it starts. It is not a Player: it renders nothing, and is not on the broker.
_Avoid_: imperative player (except when mapping to the norm), Lua engine, script host

**Canvas renderer**:
The Player role that holds an NCLua object's canvases and draws what its script asks (D.4). The script's `canvas` is only a proxy: drawing travels to the renderer, and the reads whose answer depends on rendering (`measureText`, `pixel`, `dump`, `canvas:new` from an image) are answered by it; `attrSize` is answered in the Engine. The Player acts as one.
_Avoid_: canvas player, Lua renderer

**Display record**:
What the Player says about the display it renders on, starting with its screen size in pixels. It is kept while the Player is connected, so it also tells the Engine the Player is there. A canvas is sized from it.
_Avoid_: screen info, player capabilities

**Operating context**:
One of the two settings the system runs in: AoP mode, as Ginga-NCL's engine inside the TV 3.0 Application-oriented Platform, or standalone mode, with only the Engine, the Player and the broker.
_Avoid_: deployment, environment, profile

**Launcher**:
The stand-in for the AoP in standalone mode: it hosts the App bundles and says which app is current and where to fetch it, through the same topics the AoP would publish, so neither the Engine nor the Player knows which Operating context they run in.
_Avoid_: seed, bootstrap, app manager (the AoP's own component)

**Wire contract**:
The topic shapes, tokens, command verbs and retain rule every participant obeys to interoperate over the broker; the Engine is authoritative for it. Durable state is retained because it is still true; Commands and Recognitions are transient.
_Avoid_: protocol, wire format, the topic strings

**Projection**:
The document's state as the wire shows it, grouped by node: the node list, each node's values and interfaces, its Events' state and occurrences, preparation, and Focus. A full Projection holds every group; a batch's Projection holds only the groups it rebuilt against the last published one.
_Avoid_: snapshot, scene, state dump

**Net change**:
What the Engine publishes for one batch: the topics whose value differs from the last Projection published, and the actions left after reduction, such as a stop then a start of one instance sent as one start.
_Avoid_: diff, delta, update

**Command**:
A message from the Engine instructing the Player to perform a presentation action.
_Avoid_: action (the NCL connector concept), instruction

**Autonomous event**:
An Event the Engine cannot predict, reported by the Player (a natural end, a key press) or by a Multimodal component (a Recognition). Transitions the Engine commanded are never echoed back as one.
_Avoid_: notification, callback, feedback

## Apps

**App bundle**:
A self-contained NCL application: one folder holding the NCL document, media, Lua and other resources, laid out as its author chooses.
_Avoid_: project, package, document folder

**Bundle location**:
Where an App bundle is read from: a local folder or an `http(s)://` base URL. Every document of the bundle, including each Imported document, is read from inside it.
_Avoid_: bundle URL, app path, root

**In-memory bundle**:
An App bundle held as document paths mapped to their text. Tests read it in place of a Bundle location, so they load documents the way production does.
_Avoid_: fake bundle, mock bundle, fixture map

**Active app**:
The one App bundle currently running for a service, named by the service's current app on the broker; the Engine and the Player both follow it, so swapping it needs no restart.
_Avoid_: current document, loaded bundle, selection (reserved for user activation)

**TV use case**:
A real-world interactive TV application this project exists to support, such as a multi-device quiz or an interactive cooking show. Each one is backed by an Integration bundle.
_Avoid_: walkthrough, demo, showcase

**Canonical demo**:
The reference App bundle new demos are copied from. Consistency across demos is an authoring convention, not a runtime feature.
_Avoid_: template, boilerplate, starter

**Icon catalog**:
The curated set of Lucide icons that is the single source of the demos' shared visual identity. Bundles copy the icons they use and present them as ordinary NCL media, never as Player chrome.
_Avoid_: icon library, asset pack, sprite

## Parsing

**Bound document**:
The Parser's output for an App bundle: its Document graph, checked against the norm and the target profile, with every reference written as an id replaced by a pointer to the element it names. The Kernel runs it and builds each run's state from it; it holds no runtime state.
_Avoid_: resolved tree, AST, link (that is an NCL Link)

## Execution

**Event**:
An occurrence in the NCL state machine that a link's condition can react to: a presentation, selection or attribution of an object, each with a state (sleeping, occurring, paused).
_Avoid_: signal, trigger, message

**Legal transition**:
A (state, action) pair listed in Table A.22 of the norm. An action outside the table is a no-op: no state change, no Command, no Event.
_Avoid_: valid transition, allowed action

**Origin**:
Who effected an Event transition: **Commanded** (the Engine applied an instruction), **Timed** (the object's content time moved on its own), **Reported** (the Player, or an NCLua script by its posts, says it already happened), **Displayed** (the Player's display of a pending start began), **Followed** (another Reuse group member's attribution changed the shared Presentation instance) or **Invalidated** (a start of another anchor of the media aborted its Preparation, A.4.2.10 p.184). A derived composite transition carries the origin of the child transition that caused it.
_Avoid_: source, cause, trigger (that is what a link's condition reacts to)

**Edit scope**:
What an editing command (A.3.22.2) changes: **document**, the document itself, so the edit outlives a restart of its presentation; or **presentation**, the running presentation only, leaving the original document intact (D.5.6). Only the DTV service's transport makes document-scoped edits; one from an NCLua object or TV 3.0 WebServices is always presentation-scoped (C.6.4.10). The scope is therefore also what A.4.1's priority reads: a presentation-scoped `resumeDocument` cannot resume the document.
_Avoid_: edit origin, edit source (Origin is a transition's)

**Composition path**:
A node's name: the ids of the compositions that contain it, below `<body>`, then its own id, joined by `/` (`menu/icon`). An `id` is unique only within its composition (A.3.12 p.139), so the path is what tells two copies apart. A node directly in `<body>` has its plain id as its path. The `<body>` is named by its `id`; a `<body>` without one cannot be named (A.3.3 p.107). On the wire each composition takes its own topic level, below a first level for the `<body>` (the `<ncl>` id when the body has none). Actions, reports and canvas traffic all name their node in that topic path.
_Avoid_: full id, qualified id, node id

**Address**:
A node's Composition path and an interface name, before Addressing has followed it. An input carries an Address until the moment it is used, so it sees whatever the inputs before it have frozen or set.
_Avoid_: target, reference, Addressed anchor (what an Address reaches)

**Addressing**:
Following the `<port>` and `<switchPort>` elements an input names, from the node it names, to its Addressed anchor (A.3.6). Every input is addressed: binds, `$anyName` values, editing commands, scripts and the Engine's exported verbs. A start addresses by acting, which makes and freezes each Switch resolution on the path (A.3.10); every other input by reading the switches' current members; indexing a condition takes every mapping as a candidate.
_Avoid_: lookup, mapping, port resolution

**Addressed anchor**:
The node and anchor that Addressing reaches (A.3.6). A port is never an Addressed anchor; it only points to one. Only Addressing makes one, and the Engine's verbs take nothing else.
_Avoid_: target, mapped port, raw interface

**Void**:
What a reference reaches when it names a node or interface the document does not have, whether an edit removed it or the author never wrote it. It exists only in the Engine's reading of a document: never written in NCL, never shown to a Player, a script or an observer.
_Avoid_: null, Absent, dangling reference, dropped

**Target resolution**:
Turning an action's Addressed anchor into what it acts on. Start uses the node and the anchor; stop, pause, resume and abort use the node only (A.4.2.1–5), except on an imperative object, where all five act on the anchor (A.4.5 p.188).
_Avoid_: routing, lookup, dispatch (the step after resolution)

**Switch resolution**:
The choice a `<switch>` or `<descriptorSwitch>` makes among its members, frozen until the object's presentation ends (A.3.10). A rule change mid-presentation cannot re-route an object already presented.
_Avoid_: resolution (that is Target resolution), selection (reserved for user activation)

**RuntimeState**:
An object's authoritative per-run memory: its Event states and, through its Presentation instance, its property values and, for a media, its content time. It owns and drives that state rather than merely holding it.
_Avoid_: registry, cache, timeline

**Presented**:
An object whose presentation Event is occurring or paused. A paused media is presented: it still holds its region and shows a frame.
_Avoid_: visible, active, running, on screen

**Frozen**:
An object whose presentation ended on its own while its descriptor has `freeze` (A.3.11). Its presentation Event is sleeping, so it is not Presented, but its last frame stays on screen. It stays that way until the same object starts again or the presentation of its parent composition ends.
_Avoid_: paused (an Event state), held, stopped

**List property**:
A reserved property name of a media (`location`, `size`, `bounds`) that groups other properties in a fixed order and is assigned and read as one NCL list (A.3.6 p.119). Its members hold the values: assigning the list assigns them together, and reading it composes their current values. An effect's or a region's `location` is instead an NCL 3D location `x:y:z` (A.3.19 p.151).
_Avoid_: shorthand, compound property

**Initial value**:
The value a property takes when its node's presentation starts, before the sets made while it slept apply: its `<property>` value, else its `<descriptorParam>`, else the same-named attribute of the descriptor that start uses or of that descriptor's region, else the norm's default (A.3.6 p.119, A.3.7 p.123). It is the value as authored, never one worked out from other attributes or the screen.
_Avoid_: starting value, seed, default (only the last fallback)

**Start values**:
The values a Presentation instance takes when its presentation starts: its Initial values, then the latest set made on each property while it slept (A.4.2.6 p.182). A PREPARE forecasts them; a START carries them, each property present.
_Avoid_: forecast, initial properties

**Property rule**:
The norm's value rule for one property name on one kind of element (media, effect or region): the values it accepts and what they mean, its default and, for a List property, its members (A.3.4 p.109, A.3.7 pp.122–123). A property with no rule accepts any value. A value follows the rule of the element that wrote it, so a media's geometry taken from its region follows the region's rule (A.3.7 p.123); the runtime model holds it as a Ruled value.
_Avoid_: validator, property type, constraint

**Ruled value**:
A property value as the runtime model holds it: its text as written and the reading its Property rule gave it, made once when a Presentation instance holds the value (its Start values when it begins, or a set), so no reader parses it again. Text that breaks its writer's rule, which no stage checked, is held unruled, as text with no reading.
_Avoid_: typed value, typed property, parsed property

**Gradual attribution**:
A set whose `duration` spreads the change of one property's value over that period, linearly or in steps of `by`, while its attribution event is occurring (A.3.14 pp.141–142, A.4.2.6 p.182). Its value at any moment is worked out from that moment, never stored step by step, so only its start and its end are transitions. Only a property whose Property rule reads numbers, colours or a List property of them changes gradually; any other set is instant.
_Avoid_: animation, tween, transition, ramp

## Links

**Link**:
A relationship that runs actions on bound objects when its condition is satisfied. It belongs to the context that declares it.
_Avoid_: rule (that is a `<ruleBase>` test), handler, binding

**Trigger**:
An Event transition, with its key for a keyed Event, offered to the conditions of links.

**Link action**:
One due action of a fired link on one bound Event, with every parameter substituted, which the Engine applies. Not a Command: it may never reach the Player.
_Avoid_: Instruction, host call

**Link-level delay**:
An action's `delay` with only `<linkParam>` values substituted. It moves a `seq` forward and is the only delay of a `<compoundAction>`.
_Avoid_: action delay, compound delay

**Bind delay**:
An action's `delay` for one bind, with that bind's `<bindParam>` values replacing `<linkParam>` ones. It says when that bind's Link action is due, counted from the moment its action begins.
_Avoid_: per-bind offset, bind wait

**Link suspension**:
While a context is being stopped, aborted or paused, the links inside it do not react. Their pending actions and partial `and` progress are dropped, or held while the context is paused (A.4.3.4–7).
_Avoid_: muting, disabling, link pause

**Link under evaluation**:
A link whose condition is satisfied, or partly satisfied with a delay pending, and whose actions have not all run yet. A composite with one does not derive to sleeping (A.3.9 p.127).
_Avoid_: pending link, active link, running link

## Content time

**Lambda anchor**:
The implicit anchor spanning a node's whole content, which every node has (A.3.6). A start with no interface presents it; it is an anchor like any `<area>`, not a separate kind of Event. On a composite its Event is the derived presentation Event (A.4.3.2, A.4.4); on a switch, the Event that mirrors the selected member (A.3.9 p.127).
_Avoid_: whole-node event, whole content

**Main event**:
The presentation Event a start presents (A.4.2.1): the Lambda anchor by default, or the `<area>` the start targeted. When it ends the whole media ends (A.4.2.9).
_Avoid_: main anchor, cue

**Seek**:
A `set` on a continuous media's `currentTime`, which moves its playhead (A.4.2.11). It acts as a stop then a start of the media's anchors, sparing the events that stay occurring. A paused media stays paused: the areas the seek leaves stop at once, the ones it lands inside pause silently, and one beginning at the target starts only when the media resumes.
_Avoid_: jump, reposition, scrub

**Offset-time**:
How far into the Main event the content begins on the next start, set by a seek before presenting. With a nonzero offset-time the Main event's start is not notified.
_Avoid_: seek pending, start offset

**Preparation**:
Loading a media's content, or one temporal anchor's, into the Player's buffer ahead of its presentation (A.3.9 p.124, A.4.2.10). The Engine starts it when it sends the PREPARE; while the Player is there it completes on its report that the content is loaded. A start of an unprepared media runs it implicitly first.
_Avoid_: preload, prefetch, buffering

**Prepared**:
A media whose Preparation completed and has not been released. It stays prepared across its presentations, until its parent composition's presentation ends or a start of another of its anchors invalidates it; one prepared while its parent was not presented lasts until the body's presentation ends (A.3.9 p.126, A.4.2.10 p.184). A Reuse group's members share one buffer, which the Engine discards only when no member is preparing or prepared.
_Avoid_: loaded, buffered, cached

**Pending start**:
A media START sent while the Player is there, whose Event stays sleeping until the Player reports its display began (ADR main-player-timing). Its Presentation instance already holds the values the presentation starts with, which the START carries. Only the Engine sees it; a stop or abort drops it with no transition.
_Avoid_: deferred start, waiting start

**Display hold**:
The Player's Display records and which one is the Player, the body's start until an expected Player arrives, and every wait for the Player's report of the content shown while it is there: a Pending start, or a playhead held after a seek, resume or stall until the content moves again (ADR main-player-timing). A backstop ends a wait when no report comes.
_Avoid_: Main Player hold, display wait

**Monitored event**:
An Event of a media, other than its Main event, that is watched during a presentation (A.4.2.1): an `<area>` anchor, the Lambda anchor when an `<area>` is the Main event, or a monitored attribution.
_Avoid_: secondary anchor, sub-event

**Active end**:
The Content time at which a media's active duration is due to end, when the document fixes it in advance (an `explicitDur`, or the end of the `<area>` it started through). Otherwise the content's own end stands in for it.
_Avoid_: end time, duration

## Transition effects

**Transition effect**:
A visual effect a descriptor's `transIn` or `transOut` applies to one media as its presentation begins or ends, mixing the media with what is behind it (A.3.15).
_Avoid_: transition (alone, that is an Event transition), effect, animation (A.3.14's Gradual attribution is a different API)

**Transition tail**:
A transOut that plays after the active duration has ended, because the end could not be foreseen. It is display only: the presentation Event is already sleeping.
_Avoid_: late transOut, fade-out tail

## Reuse

**Referent**:
The element that a `refer` attribute names (A.3.12). It must directly declare all its attributes and children.
_Avoid_: original, source, reused element

**Referrer**:
An element with a `refer` attribute. It inherits every attribute and child of its Referent and keeps only its own `id`; a `<media>` Referrer can also add areas, properties and an `instance`.
_Avoid_: reuse, copy, alias

**Reuse group**:
A `<media>` Referent together with every `<media>` Referrer of it whose `instance` is `instSame` or `gradSame` (A.3.12). Starting one member schedules the others, and they all share one Presentation instance. A Referent in an Imported document is a template and not a member; the group is its Referrers (A.3.12 p.138).
_Avoid_: subset, set, reuse set

**Presentation instance**:
One playback of a media's content: its content time, its property values and the one object the Player renders. A Reuse group shares one; any other media has its own for each presentation.
_Avoid_: player object, rendering, instance (the attribute)

## Import

**Imported document**:
An NCL document that another document makes visible through `<importNCL>` or `<importBase>` (A.3.12 pp.137–138). It is identified by its resolved URI, so importing it again under another alias or by another route gives the same document. Its `<body>` is never presented; its nodes are presented only when reused. It must come from the Active app's App bundle.
_Avoid_: included document, child document, nested document (that is a Nested document)

**Nested document**:
An NCL document presented as one node of another document, through a `<media>` of type `application/x-ginga-NCL` (A.3.5 p.112). It runs whole, with its own ids, settings node, Focus and Key control, and lives as long as the document that embeds it. The embedding document reaches it only through that media's anchors and properties, which stand for the Nested document's ports.
_Avoid_: child document, embedded application, nested context (that is a `<context>`), Imported document

**Alias**:
The name a document gives an Imported document, written as the prefix in `alias#id` (A.3.12 p.137). It is an `id` of the importing document and means nothing to any other document, including documents that import that one. An `<importNCL>` Alias reaches every base of the Imported document and its `<body>`; an `<importBase>` Alias reaches only the children of the base it imports, plus the region, transition and rule bases a `<descriptorBase>` import brings along, even when the same document is imported elsewhere in full. A base's reach is transitive: the Alias also reaches what the Imported document imports into that same base, its own elements first and then its imports, nearest first, while that document's own Aliases mean nothing to the importer; `<body>` nodes are never reached transitively. Fonts are reached by fontFamily, never through an Alias.
_Avoid_: prefix, namespace, import name

**Document graph**:
An App bundle's main document and every Imported document it reaches, each appearing once however many documents import it. Its documents are validated together, because how one names another's elements decides which rules apply to them.
_Avoid_: import tree, import closure

## Interaction

**Settings node**:
A document's one `<media>` of type `application/x-ginga-settings`, declared anywhere in it or not at all (A.3.5 p.110). It renders nothing. Declaring it exposes the document's environment variables to Links, to scripts' `settings` table, and to observers; the formatter-managed `application` group (Focus index, Key control) exists whether it is declared or not.
_Avoid_: settings media, environment node, global properties

**Focus**:
The single focusable media currently eligible for Selection. A media is focusable when it declares a `focusIndex`. The Engine holds Focus and moves it; the Player only draws its highlight. Initial Focus goes to the lowest focusIndex once the body's Pending starts have all settled, or at the first key if one comes sooner (A.3.13 p.140).
_Avoid_: active element, highlight, selection (focus precedes it)

**Selection**:
The user activating the media in Focus with the activation key. The Engine decides it from its own Focus when the key arrives, and the document decides what it does. Every key, the cursor keys and the activation key included, is also a Selection, by that key, of every Presented media, focused or not; only a condition naming the key reacts to it, unless the activation key selected that media through Focus.
_Avoid_: click, tap, press

**Key control**:
Which consumer the user's keys go to: the Engine, which navigates Focus with them, or the one media named by `application.currentKeyMaster`, which follows its own navigation. A media takes it by Selection or through that property, and the Engine takes it back on BACK or when the media ends (A.3.13 p.141). Each document has its own: when the media holding it is a Nested document, that document's Key control decides next, and BACK returns one level up.
_Avoid_: key master (that is the media holding it), focus control, key capture

**Recognition**:
A Multimodal component's judgement that the user did a particular thing, carried as a single key (a pose name, a spoken word). It is the multimodal counterpart of a Selection, addressed to every Presented object bound to that modality. Most are instants; a modality with a beginning and an end, such as eye gaze, occurs for as long as it lasts (A.3.18).
_Avoid_: gesture, detection, pose event

## Verification

**Scenario**:
One behaviour checked end to end on a named App bundle through every participant: inputs as a viewer or the platform makes them (a key, a Recognition, an edit), and checks that wait on the document's state and the stage, never on broker messages or a fixed delay.
_Avoid_: test case, script, e2e test (the folder, not the unit)

**Scenario title**:
A Scenario's id and a one-line statement of what it checks, shown over the Player's page for as long as the Scenario runs, so a viewer or a screenshot tells which Scenario is on. It is not part of the App bundle.
_Avoid_: caption, label, banner

**Timeline**:
The record of one Scenario run, in stamp order: every broker message, input, change of the document's state, change on the Player's stage and Engine Metric, stamped on one clock, so the time each participant takes can be read off it.
_Avoid_: log, trace, wire record

**Feature bundle**:
An App bundle written for verification that exercises one NCL feature, with several Scenarios each checking one behaviour of it.
_Avoid_: fixture, test document, sample app

**Integration bundle**:
An App bundle written for verification in which many features interact as in a real application, run by Scenarios that follow a viewer through it.
_Avoid_: full demo, showcase, smoke bundle

**Metric**:
One stretch of work the Engine timed and counted, such as loading a document or one Reaction, tied to what caused it. A Reaction's Metric comes after all its outputs, so a reader knows when the Reaction is complete.
_Avoid_: span, sample, measurement

**Diagnostic**:
A report that the Parser or the Engine could not do what a document asked, or did what the norm says instead, named by one Code from a closed list with a fixed severity and a norm citation, and placed by its source position or Composition path. A Diagnostic never reaches the Player.
_Avoid_: error, warning, log line; Kind for its Code

**Assertion**:
A check the harness decides itself during a Scenario: what the document's state or the stage must come to hold within its timeout, optionally within a time after the previous step, or must not come to hold within a window. A failed Assertion fails the Scenario.
_Avoid_: expect, verdict, expectation

**Watch instruction**:
One plain line on a Scenario step telling a person what to see and when: what appears or disappears, by its on-screen name, for how long, and what happens at the same moment. Watch mode shows each as its step runs, while the document replays. Nobody judges it: the Scenario passes or fails on its Assertions alone. Watch mode runs the Scenarios of the Integration bundles behind the TV use cases unless others are selected.
_Avoid_: Watch list, expect, checklist, screenshot verdict

**Path**:
The chain from one input, or from a document's opening, to what the stage shows, measured as consecutive Segments on one clock.
_Avoid_: trace, flow, pipeline

**Segment**:
One link of a Path: the time between two stamps from the participants that handle the input, such as a key's trip from the Player through the broker to the Engine, or the Engine reacting to it.
_Avoid_: hop, step (a Scenario's input or check), Metric (the Engine's own timing)

**Baseline**:
The committed results and timings of a Scenario run, or the timings of a Benchmark run, that later runs are compared with, written only on request and tagged with the host and commit it was measured on.
_Avoid_: golden, previous run, reference run

**Benchmark**:
A run of the Kernel alone over a document shape built at a given size, such as 200 Links on one key, timing each Reaction and what it allocates.
_Avoid_: load test, perf test, stress test

**Conformance case**:
One behaviour of the norm checked without the Player or the broker: a minimalist App bundle, the inputs fed to the Engine one at a time with the time they arrive at, and the state and outputs the norm expects after them, citing every norm assertion it covers. A case whose expectation today's Engine misses is pending on the issue that records the divergence.
_Avoid_: unit test, conformance test (the suite), fixture

**Quiet Act**:
An action a Conformance case or a Benchmark performs on a node directly, as a Link would, whose Reaction publishes only what reaches the wire.
_Avoid_: silent action, direct set
