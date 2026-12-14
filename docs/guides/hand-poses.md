# Hand pose vocabulary

The `key` values an `onHandPoseRecognition` condition can be written against, and the
five-bit strings they correspond to.

**This file is orientation, not the source of truth.** The table lives in
`engine/kernel/internal/links/handpose.go`, beside `matchHandPoseKey`, so code and behaviour
cannot drift. `platform/multimodal/handpose/poses.py` is the recognizer's half of the same table.

**This file is not normative.** ABNT NBR 25608:2025 A.3.18 names eleven poses and
publishes exactly one name-to-bits equivalence (`"01000"` ≡ `POINTING_UP`). Everything
else below — the other sixteen bit strings, six additional names, three synonyms — is
this implementation's decision, taken in
[issue #38](https://github.com/motadv/NCL4/issues/38). For what the norm actually says,
read [`A.3.18-ncl-multimodal-interaction-api.md`](../norm/A.3.18-ncl-multimodal-interaction-api.md).

## Why the engine owns a vocabulary at all

The alternative was an engine that treats `key` as an opaque string and compares it
literally. That was overruled: the shared name↔bits table *is* the integration contract
for a swappable recognizer. Two recognizers that both obey this table can be exchanged
without touching a document.

It also has a normative floor. The norm states that `"01000"` and `POINTING_UP` are the
same thing, so an implementation must treat a name and its bit string as matching the same
recognition — which is impossible without knowing the mapping.

## The table

18 poses, 17 bit strings. Polarity is the norm's, fixed by its worked example:
**`1` = extended, `0` = folded, read thumb → pinky.**

| bits | names | provenance |
|---|---|---|
| `00000` | `CLOSED_FIST` | norm |
| `10000` | `THUMBS_UP` | norm — split from `THUMBS_DOWN` by orientation, not by bits |
| `10000` | `THUMBS_DOWN` | norm — same |
| `01000` | `POINTING_UP`, `ONE` | norm + ours |
| `00100` | *(none)* | bits-only, deliberate |
| `00010` | `RING` | ours |
| `00001` | `PINKY` | ours |
| `11000` | `L` | ours |
| `01100` | `VICTORY`, `TWO` | norm + ours |
| `01001` | `HORNS` | norm |
| `10001` | `HANG_LOOSE` | norm |
| `11001` | `LOVE` | norm |
| `11100` | `THUMB_THREE` | ours |
| `01110` | `THREE` | norm name, bits ours |
| `00111` | `PINKY_THREE` | ours |
| `11110` | `THUMB_FOUR` | ours |
| `01111` | `FOUR` | norm name, bits ours |
| `11111` | `OPEN_PALM`, `FIVE` | norm + ours |

The remaining 15 of the 32 combinations are not detected by the recognizer, so they are
never reported; authoring one matches nothing.

### How the rows were settled

- **Nine of the norm's eleven names needed no decision.** They already coincided with
  poses the prototype detected.
- **`THREE` and `FOUR` are positional, not count-based.** The norm names them without
  saying which fingers. The count-based reading ("any three extended fingers") was
  rejected: it makes names → bits one-to-many and collapses `THUMB_THREE` into `THREE`.
  A document wanting the loose behaviour binds several `<simpleCondition>`s.
- **`ONE` / `TWO` / `FIVE` are ours**, as synonyms. Legitimate rather than a divergence:
  the norm introduces its list with "such as", so it is open by construction.
- **Six poses are named by us** (`RING`, `PINKY`, `L`, `THUMB_THREE`, `PINKY_THREE`,
  `THUMB_FOUR`) so an author can react to a pose the recognizer already detects. A
  detected-but-nameless pose is a trap.
- **`00100` stays bits-only by choice.** It is the middle finger; it is detected
  regardless, but it is not a blessed word in the vocabulary of a demo.
- **`THUMBS_UP` / `THUMBS_DOWN` are the one pair bits cannot separate.** They differ by
  hand orientation, which five finger-extension bits cannot encode. The recognizer tells
  them apart from landmark geometry, which is why the wire carries a name where one exists.

### A caution on polarity

The norm's prose says each bit represents "if a finger is **closed** or not", which read
literally makes `1` mean *folded* — the opposite of its own worked example. The example is
followed here, but the passage is self-inconsistent and the norm never resolves it. An
implementation that followed the prose instead would mirror every pose, and nothing in the
norm would catch it. See [`A.3.18-ncl-multimodal-interaction-api.md`](../norm/A.3.18-ncl-multimodal-interaction-api.md).

## Matching

One rule: reduce both the authored `key` and the reported one to the set of poses they
denote, and match if those sets intersect.

| authored `key` | reported `key` | matches | why |
|---|---|---|---|
| `OPEN_PALM` | `OPEN_PALM` | yes | same pose |
| `ONE` | `POINTING_UP` | yes | synonyms are one pose |
| `POINTING_UP` | `01000` | yes | the norm's own equivalence |
| `10000` | `THUMBS_UP` | yes | the bit string denotes both thumb poses |
| `10000` | `THUMBS_DOWN` | yes | — and the author wrote the lossy form |
| `THUMBS_UP` | `THUMBS_DOWN` | no | the name is specific where the bits are not |
| *(empty)* | anything | yes | an absent `key` means "any recognition" |
| `OPEN_PALMS` | `OPEN_PALM` | no | an unknown name denotes no pose |

An unknown or misspelled `key` therefore matches nothing, **silently** — there is no
warning at parse time or at runtime. That is a known gap, in the same family as an
unrecognized condition role.

## What goes on the wire

The recognizer publishes **one `key` string**: the name where the pose has one, the bit
string where it does not (`"00100"`). Not a name-and-bits pair — that would let a
plugged-in recognizer assert the equivalence, which is the design this table exists to
replace, and a buggy one could send an inconsistent pair the engine has no way to reject.

`engine/wire` carries the string and never interprets it: pose taxonomy is domain
knowledge, not topic grammar.

## Authoring

```xml
<causalConnector id="onHandPosePause">
  <connectorParam name="key"/>
  <simpleCondition role="onHandPoseRecognition" key="$key"/>
  <simpleAction role="pause"/>
</causalConnector>
...
<link xconnector="onHandPosePause">
  <bind role="onHandPoseRecognition" component="videoMain">
    <bindParam name="key" value="OPEN_PALM"/>
  </bind>
  <bind role="pause" component="videoMain"/>
</link>
```

Two things about that `component` are worth knowing before writing one:

- It is **not** the object that made the gesture — a recognition names no component at
  all. It is the object the gesture is *scoped to*: the condition only fires while that
  object is being presented (not `SLEEPING`; `PAUSED` counts).
- Consequently a gesture bound to a hidden object can never wake it. Bind to something
  that is on screen.

`$`-substitution into a condition `key` is **not implemented yet** — a condition written
`key="$key"` currently receives the literal string. Write the value on the
`<simpleCondition>` directly until that lands.
