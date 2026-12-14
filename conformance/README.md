# Conformance cases

Each case checks one behaviour of the norm without the Player or the broker ([10-quality.md §Norm conformance](../docs/architecture/10-quality.md#norm-conformance)). `make check` runs them all through `engine/conformance`, on today's Engine until the Kernel replaces it.

## Layout

`conformance/<norm-section>/<area>/<NN>-<behaviour>/` holds `case.json` and a minimalist App bundle: `main.ncl`, and any media, Lua or Imported document it names, by bundle path.

Cases run in sequence order: folders compare by their numbers, so `A.3.4` runs before `A.3.12`, and `01` before `02`. Number a case after the ones it depends on. The runner stops at the first failure, naming the case's folder and step.

## case.json

```json
{
  "behaviour": "ENTER selects the media in Focus …",
  "norm": [{"clause": "A.3.13", "page": "141", "assertion": "ENTER selects the media in Focus"}],
  "pending": "https://github.com/motadv/NCL4/issues/N",
  "player": true,
  "steps": [
    {"input": {"run": true}, "focus": {"path": "b1", "state": "focused"}},
    {"at": 2.5, "input": {"key": "ENTER"}, "state": {"b1Selected": {"state": "occurring"}}}
  ]
}
```

- **`norm`**: every assertion the case covers, each with its clause and printed page. A reading the project chose, where the norm is silent, says so in the assertion ("the project reads …"), naming the issue that decided it (`#N`) where there is one. The case is where that reading is written down.
- **`pending`**: only while today's implementation diverges from the norm, naming the issue that records it. A pending case that passes fails until the mark is removed.
- **`player`**: a Player is expected, so the body waits for its Display record (ADR main-player-timing).
- **`at`**: the step's virtual time in seconds; the time of the step before when absent. Time moves only here: timers fall due as it moves, before the step's input.

### Inputs

One per step; a step without one only moves time.

| Input | Meaning |
|---|---|
| `{"run": true}` | Start the document's body |
| `{"start": "path", "interface": "a1"}` | Also `stop`, `pause`, `resume`, `abort`; `interface` is optional |
| `{"set": "path", "interface": "left", "value": "10%"}` | Set a property |
| `{"report": "path", "state": "sleeping"}` | A Player's transition report; `event` (`presentation` when absent, `selection`, `preparation`, `attribution`), `interface` and `transition` (`aborts`) are optional |
| `{"key": "ENTER", "type": "press"}` | A key; `type` is `press`, `release`, or absent for a press |
| `{"recognize": {"modality": "handPose", "key": "OPEN_PALM"}}` | A Recognition the multimodal interaction module sends (A.3.18 pp.148–149); `handPose` is today's modality |
| `{"shown": "path"}` | The Player begins displaying the object's last start |
| `{"display": "player-1", "width": 1280, "height": 720}` | The Player's Display record: the Player is present |
| `{"leave": "player-1"}` | The Player's Last Will clears its Display record |
| `{"edit": {"command": "setPropertyValue", "nodeId": "m", "propertyId": "left", "value": "10%"}}` | An editing command on the document's edit topic: the D.5.6 table as JSON, document-scoped unless it carries `"scope": "presentation"` ([editing](../adr/editing.md)) |
| `{"devices": {"class": "class_id", "devices": ["class_id(1)"]}}` | The RDM's device list for one class, in connection order, as the Remote devices module hears it (A.3.20.4 p.160) |
| `{"users": ["anonymous"]}` | The Context Manager's user list, as its stand-in reports it at load |

`report`, `key` and `shown` come from the Player; `recognize` comes from the multimodal interaction module.

### Expectations

After the step's input and every follow-up it causes, the step checks what it names, and nothing else:

- **`state`**: by node path, `state` (its presentation), `events` and `occurrences` by Event, and `properties` by name. An Event is written `type`, `type:interface` or `type[key]`: `presentation`, `presentation:a1`, `attribution:left`, `selection[ENTER]`.
- **`focus`**: the media in Focus, its `state` (`focused` or `selected`) and its highlight; `null` for none.
- **`outputs`**: by object path, the step's net output: `action` (`start`, `stop`, `pause`, `resume`, `abort`, `freeze`, or `restart` for a stop then a start), the `anchor` a start names, `preparation`, `src`, `mime`, `seek`, and the `properties` sent. A length is written as NCL writes it: `"10%"`, `"20px"`, `"100%-130px"`, `"0"`. `null` means no output.
- **`diagnostics`**: a list of Diagnostics the step's input raised, each by `code`, the Composition `path` it is placed by, and `interface` ([diagnostics](../docs/adr/diagnostics.md)). Each must match one raised; others may be raised too.
- **`editResults`**: a list of edit results the step answered, each by `command`, `scope`, `outcome` (`scheduled`, `applied`, `ignored`) and `reason`, for an edit from the `edit` input or a script alike. Each must match one answered; others may be answered too.

An object matches on the keys it names. A key given as `null` must be absent.

## Changing a case

A case expects the norm, not today's output. Its expectation changes only in a commit that names the decision allowing it (CODING_STANDARDS.md "Tests").
