"""Landmark geometry: pure arithmetic over a MediaPipe landmark list.

A landmark list is `[[id, x, y], ...]` in pixels, as `tracking.findPosition`
returns it.
"""

import math

# A finger is straight when its PIP-joint interior angle is at least this.
FINGER_STRAIGHT_DEG = 150.0

# The thumb is extended when it splays this far from the pinky side of the palm
# (angle THUMB_TIP -> THUMB_CMC -> PINKY_MCP). Folded thumbs read <= 63.4 and
# extended ones >= 76.7 on the captured set, so 70 sits between the classes.
THUMB_SPLAY_DEG = 70.0

# MediaPipe's fixed 21-point topology; test_geometry pins the ones we name.
WRIST = 0
THUMB_CMC = 1
THUMB_MCP = 2
THUMB_TIP = 4
INDEX_MCP = 5
MIDDLE_MCP = 9
PINKY_MCP = 17


def distance(a, b):
    """Euclidean distance between two `(x, y)` points."""
    return ((b[0] - a[0]) ** 2 + (b[1] - a[1]) ** 2) ** 0.5


def _point(landmark):
    return (landmark[1], landmark[2])


def _tip(finger):
    return finger * 4


def _pip(finger):
    return finger * 4 - 2


def _mcp(finger):
    return finger * 4 - 3


def angle_at(vertex, a, b):
    """Interior angle a-vertex-b in degrees, over the `(x, y)` pairs.

    A ratio of vectors, so it is invariant to position, size and rotation. A
    degenerate zero-length arm reads as straight (180) rather than dividing by
    zero.
    """
    va = (a[0] - vertex[0], a[1] - vertex[1])
    vb = (b[0] - vertex[0], b[1] - vertex[1])
    na = (va[0] ** 2 + va[1] ** 2) ** 0.5
    nb = (vb[0] ** 2 + vb[1] ** 2) ** 0.5
    if na == 0 or nb == 0:
        return 180.0
    cos = max(-1.0, min(1.0, (va[0] * vb[0] + va[1] * vb[1]) / (na * nb)))
    return math.degrees(math.acos(cos))


def is_extended(finger, lm):
    """Is finger `n` (1 = thumb .. 5 = pinky) extended?

    Four fingers read the straightness at their own PIP joint; the thumb reads
    how far it splays from the pinky knuckle, since it folds flat rather than
    curling. Both are rotation- and mirror-invariant, so one threshold serves
    either hand.
    """
    if finger == 1:
        splay = angle_at(
            _point(lm[THUMB_CMC]), _point(lm[THUMB_TIP]), _point(lm[PINKY_MCP])
        )
        return splay >= THUMB_SPLAY_DEG
    bend = angle_at(
        _point(lm[_pip(finger)]), _point(lm[_mcp(finger)]), _point(lm[_tip(finger)])
    )
    return bend >= FINGER_STRAIGHT_DEG


def fingers_extended(lm):
    """The five extension booleans, thumb -> pinky."""
    return [is_extended(finger, lm) for finger in range(1, 6)]


def thumb_is_up(lm):
    """Orientation of a thumb-only pose: the one thing five bits cannot encode."""
    return lm[THUMB_TIP][2] <= lm[THUMB_MCP][2]


def palm_span(lm, frame_height):
    """Wrist-to-middle-knuckle distance, normalized to frame height.

    A pose-invariant proxy for how close the hand is to the camera.
    """
    if frame_height <= 0:
        return 0.0
    return distance(_point(lm[WRIST]), _point(lm[MIDDLE_MCP])) / frame_height


def centroid(lm, frame_height):
    """Mean landmark position, used to re-identify the main hand between frames.

    Normalized by frame height on both axes so the unit matches `palm_span` and
    `same_hand_radius` regardless of camera resolution.
    """
    if frame_height <= 0:
        return (0.0, 0.0)
    return (
        sum(p[1] for p in lm) / len(lm) / frame_height,
        sum(p[2] for p in lm) / len(lm) / frame_height,
    )
