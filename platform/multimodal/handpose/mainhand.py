"""Main-hand selection: one recognition stream, and a rule for whose hand counts.

The demo runs among passers-by, so a hand in frame is not necessarily the
viewer's. Rank by palm span, refuse anything below a size floor,
keep the incumbent unless a challenger clearly beats it, and forget it only
after it has been missing for several frames.
"""

from . import geometry, poses


class Hand:
    """One detected hand in one frame: the pose it makes, and what ranks it."""

    def __init__(self, key, span, centroid):
        self.key = key
        self.span = span
        self.centroid = centroid

    @classmethod
    def from_landmarks(cls, landmarks, frame_height):
        """Read one hand: its wire key, its apparent size, where it is."""
        fingers = geometry.fingers_extended(landmarks)
        return cls(
            poses.key_for(fingers, geometry.thumb_is_up(landmarks)),
            geometry.palm_span(landmarks, frame_height),
            geometry.centroid(landmarks, frame_height),
        )


class MainHandSelector:
    def __init__(self, min_palm_span, challenger_margin, lost_frames, same_hand_radius):
        self.min_palm_span = min_palm_span
        self.challenger_margin = challenger_margin
        self.lost_frames = lost_frames
        self.same_hand_radius = same_hand_radius
        self._centroid = None
        self._missing = 0
        # Bumped whenever the role changes hands; the caller resets its dwell on
        # a change, so a handover is never mistaken for a held pose.
        self._tenure = 0

    @property
    def tenure(self):
        return self._tenure

    def select(self, hands):
        """The main hand this frame, or None (an ordinary "no pose" downstream)."""
        candidates = [h for h in hands if h.span >= self.min_palm_span]
        if not candidates:
            self._forget()
            return None

        if self._centroid is None:
            return self._take(max(candidates, key=lambda h: h.span))

        incumbent = self._reidentify(candidates)
        if incumbent is None:
            # No candidate is near enough to be the incumbent: it keeps the role
            # for `lost_frames` and this frame has no main hand.
            self._forget()
            return None

        challenger = max(candidates, key=lambda h: h.span)
        if challenger is not incumbent and challenger.span > incumbent.span * self.challenger_margin:
            return self._take(challenger)

        self._missing = 0
        self._centroid = incumbent.centroid
        return incumbent

    def _reidentify(self, candidates):
        """The candidate that is the incumbent, or None if none is near enough."""
        nearest = min(
            candidates, key=lambda h: geometry.distance(h.centroid, self._centroid)
        )
        if geometry.distance(nearest.centroid, self._centroid) > self.same_hand_radius:
            return None
        return nearest

    def _take(self, hand):
        self._tenure += 1
        self._missing = 0
        self._centroid = hand.centroid
        return hand

    def _forget(self):
        if self._centroid is None:
            return
        self._missing += 1
        if self._missing > self.lost_frames:
            self._centroid = None
            self._missing = 0
            self._tenure += 1
