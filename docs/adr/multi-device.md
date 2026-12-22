# A node placed on a Remote device class is copied per device, and its copies are ordinary nodes on the wire

## Context

A.3.20 lets a document present nodes on home-network devices registered with TV 3.0 WebServices under a device class. The system had to decide what a Player is, which nodes are copied, when copies are made, and how a copy's Events move. A.3.20.4 copies while parsing, but A.3.10 chooses a `<descriptorSwitch>` during presentation, and the chosen descriptor's region decides the device (A.3.4 p.108), so a media's device can change from one presentation to the next.

## Decision

- **The Player is the Base device.** It presents the receiver's own display, where every node with no device placement goes (A.3.4 p.108). A Remote device is another participant, never a Player.
- **A node's Placement is resolved with its descriptor.** It is the node's `device` property, else the `<regionBase>` device of its descriptor's region. With a `<descriptorSwitch>` it is resolved at each start that reaches the authored node, and A.3.10 holds it only while the authored node itself is occurring or paused.
- **Only a node placed on a class is copied**, at most one copy per device of the class. A copy sits in the authored node's composition, as if written beside it, with fresh ids for it and its areas. It takes the descriptor chosen when it was made as a plain descriptor, so its Placement never changes. A node placed on `class(i)` gets at most one copy, none while device `i` is not registered (A.3.20.4 p.161). Each Link where the node is a condition, or whose assessment or `$` value reads its property, is copied per copy with the copy in the node's place, and a Link naming a user profile is then copied per matching user (A.3.17.2, A.3.20.4–5). The authored Link that reads the node fires only while the node's Placement is the Base device.
- **Copies live only in the presented document.** The kept document never holds them, and a `startDocument` makes them again from the current device list, since devices can change between starts.
- **The authored node stays, sleeping.** Links, NCLua and edits still name it, and each of their actions on it is routed as A.3.20.4's copied Links would route it. A start goes to the copies for the Placement it resolves, making one for each device that has none, or to the authored node itself when that Placement is the Base device. Every other action goes to each copy it has, and to the authored node while it is occurring or paused. An action with nothing to reach is ignored.
- **Copies follow their inputs.** The device list and the user list changing enter the Kernel as inputs, and a Placement changes at a start. Remote devices and the Context Manager add and drop copies in that Reaction, and `{doc}/nodes` then goes out again. A device that joins gets a sleeping copy for a Placement on its class. A device that leaves aborts its copy (Table A.34), which is then dropped. A copy whose class is no longer the Placement takes no new start, keeps presenting, and is dropped once it is sleeping, whether it ended, was stopped or was aborted.
- **A copy is an ordinary node on the per-node wire** ([per-node-topics](per-node-topics.md)). The Engine accepts its reports only from its device, and only those move its Events: stand-by pauses it, and a disconnection aborts it.
- **State is per device, not per user.** The norm offers per-user state only through WebServices.

## Options

- Players as Remote devices: one name would carry two contracts.
- Secondary Players presenting the same scene: no place in the norm.
- Copies fixed at load, as A.3.20.4's "while parsing" reads: a `<descriptorSwitch>` choosing another device (A.3.10), devices and users that arrive later, and nodes a live edit adds would get no copies.
- Copies in the kept document: they would outlive the devices they were made for, across starts.
- Replacing the authored node with its copies, as A.3.20.4's example does: a switch media may also be placed on the Base device, so only some nodes could be replaced, and there would be two models.
- The authored node mirroring its copies' Events: its own Links would fire again beside each copy's.
- A read of a copied node giving the authored node's own value: it sleeps and every `set` goes to its copies, so it would hold its authored value forever.
- A read of a copied node as a value that cannot be obtained (A.3.9 p.133): an app that reads a copied node would not work at all.
- A read combining the copies' values: no place in the norm, and the mirroring rejected above.
- Holding a switch media's Placement while any copy is occurring or paused: one paused copy would hold every device's next start.
- Aborting a copy whose class a start no longer chooses: a copy is a node of its own and ends on its own.
- The RDM speaking A.31–A.33 over WebServices' WebSocket itself: a second transport beside MQTT.

## Consequences

The Kernel changes the presented document on its own when copies are added or dropped. While a copy of an earlier Placement is still presenting, the authored node presents in two places. The device list of each class enters from the RDM on `{doc}/devices/{class}`, only the devices that present a node's type receive its copy, and the settings node gets the class's `<class_id>` group (A.3.5 Table A.19); with no RDM, no node is copied. Stand-by, how a device and the platform's lists reach the broker, and Links scoped to a user wait on [#640](https://github.com/motadv/NCL4/issues/640). How NCLua or an edit names one device's copy, and how a Link reading two copied nodes is copied, are open ([norm-notes](../reference/norm-notes.md#the-id-of-a-media-once-it-is-copied)).

Decided in [Choose how the norm's multi-device model maps onto the system](https://github.com/motadv/NCL4/issues/460), revised in [A media placed through a descriptorSwitch publishes no device on doc/nodes](https://github.com/motadv/NCL4/issues/568) and while planning [P11.2](https://github.com/motadv/NCL4/issues/537). Norm: A.3.4 p.108, A.3.10, A.3.17.2 pp.146–148, A.3.20 pp.152–163.
