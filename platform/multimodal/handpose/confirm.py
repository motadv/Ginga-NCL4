"""Dwell confirmation and the change-latch: this service's rate policy.

The engine never debounces, so all confirmation lives here.
Two rules: a pose must win continuously for `dwell` seconds to be confirmed,
and the confirmed pose publishes only when it changes. "No pose" is an ordinary
value, not an absence to detect.
"""

import time

NO_POSE = None


class Confirmer:
    def __init__(self, dwell, cooldown, clock=time.monotonic):
        self.dwell = dwell
        self.cooldown = cooldown
        self._clock = clock
        self._candidate = NO_POSE
        self._candidate_tenure = None
        self._since = None
        self._latched = NO_POSE
        self._last_publish = None

    @property
    def latched(self):
        """The last confirmed pose — what a fresh subscriber would believe."""
        return self._latched

    @property
    def candidate(self):
        """The pose currently accruing dwell, before it is confirmed."""
        return self._candidate

    def dwell_fraction(self):
        """How far the candidate is toward confirmation, in [0, 1]. Preview only."""
        if self._since is None or self.dwell <= 0:
            return 0.0
        return min(1.0, (self._clock() - self._since) / self.dwell)

    def observe(self, key, tenure):
        """Feed one frame's pose. Returns the key to publish, or None.

        `tenure` identifies the current main hand; a change resets the dwell.
        """
        now = self._clock()
        if key != self._candidate or tenure != self._candidate_tenure:
            self._candidate = key
            self._candidate_tenure = tenure
            self._since = now
            return None

        if now - self._since < self.dwell:
            return None

        if key == self._latched:
            return None

        if key is NO_POSE:
            self._latched = key
            return None

        if self._last_publish is not None and now - self._last_publish < self.cooldown:
            # A floor on the gap between publishes. The latch does
            # not move: `observe` re-checks the dwell every frame, so this fires
            # once the floor clears if the pose is still held, and never for one
            # already stopped.
            return None

        self._latched = key
        self._last_publish = now
        return key
