"""The hand-pose vocabulary: five extension bits to the name that goes on the wire.

The engine owns this table; the source of truth is
`engine/engine/links/handpose.go`, and `tests/test_recognizer.py` asserts
the two agree so drift fails the suite. Polarity is the norm's: 1 = extended,
read thumb -> pinky.
"""

# Bit string -> wire name, or None where the pose is detected but not named.
# A combination absent from this table is not a recognized pose.
POSE_NAMES = {
    "00000": "CLOSED_FIST",
    "10000": None,  # THUMBS_UP / THUMBS_DOWN, split by orientation below
    "01000": "POINTING_UP",
    "00100": None,  # middle finger: detected, deliberately not named
    "00010": "RING",
    "00001": "PINKY",
    "11000": "L",
    "01100": "VICTORY",
    "01001": "HORNS",
    "10001": "HANG_LOOSE",
    "11001": "LOVE",
    "11100": "THUMB_THREE",
    "01110": "THREE",
    "00111": "PINKY_THREE",
    "11110": "THUMB_FOUR",
    "01111": "FOUR",
    "11111": "OPEN_PALM",
}

THUMB_BITS = "10000"

# Authoring synonyms the engine resolves; nothing here ever emits them.
ALIASES = {"ONE": "POINTING_UP", "TWO": "VICTORY", "FIVE": "OPEN_PALM"}


def is_key(key):
    """Could `key` ever be published? Used to reject a misconfigured pose name."""
    return key in emitted_keys()


def emitted_keys():
    """Every `key` this recognizer can put on the wire."""
    named = {name for name in POSE_NAMES.values() if name}
    bits_only = {b for b, name in POSE_NAMES.items() if not name and b != THUMB_BITS}
    return named | bits_only | {"THUMBS_UP", "THUMBS_DOWN"}


def bits(fingers):
    """Render five extension booleans (thumb -> pinky) as the norm's bit string."""
    return "".join("1" if extended else "0" for extended in fingers)


def key_for(fingers, thumb_up):
    """The wire `key` for this hand, or None when the pose is not recognized.

    A name when the pose has one, the bit string when it does not.
    """
    b = bits(fingers)
    if b == THUMB_BITS:
        return "THUMBS_UP" if thumb_up else "THUMBS_DOWN"
    if b not in POSE_NAMES:
        return None
    return POSE_NAMES[b] or b
