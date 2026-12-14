"""Landmark calibration capture: real data to tune thumb detection against.

Debug-only and press-driven from the preview, but pure by construction — it
takes landmark lists and writes JSONL, importing no camera stack, so it is
unit-testable. It records real landmarks (z kept, which the recognizer discards)
for a fixed set of poses whose true thumb state is known, so a rule can be
checked against numbers rather than guessed.
"""

import json
import os

SAMPLES_PER_POSE = 5

# The poses to capture, each tagged with its known thumb state (the ground truth
# tuning compares against). bits are thumb->pinky. This walks the whole
# vocabulary; test_recognizer.py pins it against poses.POSE_NAMES so they cannot
# drift.
PLAN = (
    # Thumb folded (bits[0] == 0).
    ("CLOSED_FIST", "00000", False),
    ("POINTING_UP", "01000", False),   # thumb tucked alongside the index
    ("MIDDLE_FINGER", "00100", False), # detected but unnamed on the wire
    ("RING", "00010", False),
    ("PINKY", "00001", False),
    ("VICTORY", "01100", False),
    ("HORNS", "01001", False),
    ("THREE", "01110", False),
    ("PINKY_THREE", "00111", False),
    ("FOUR", "01111", False),          # thumb wrapped across the palm
    # Thumb extended (bits[0] == 1).
    ("THUMBS_UP", "10000", True),
    ("THUMBS_DOWN", "10000", True),    # same bits as THUMBS_UP, split by orientation
    ("L", "11000", True),
    ("HANG_LOOSE", "10001", True),
    ("LOVE", "11001", True),
    ("THUMB_THREE", "11100", True),
    ("THUMB_FOUR", "11110", True),
    ("OPEN_PALM", "11111", True),
)


class Calibration:
    """A press-driven walk through `plan`, writing one JSONL line per sample.

    Inactive until `start`. Each `capture` records the given hand under the
    current target pose and advances; after the last pose it deactivates.
    """

    def __init__(self, out_path, plan=PLAN, samples=SAMPLES_PER_POSE):
        self.out_path = out_path
        self.plan = plan
        self.samples = samples
        self._pose_i = 0
        self._sample = 0
        self._written = 0
        self._active = False
        self.status = ""
        self.write_error = None  # last write failure, surfaced in status and log

    @property
    def active(self):
        return self._active

    @property
    def done(self):
        return self._pose_i >= len(self.plan)

    def start(self):
        """Arm the walk from the first pose. A second press then captures."""
        self._pose_i = 0
        self._sample = 0
        self._written = 0
        self._active = True
        self.status = "calibration started - " + self.prompt()
        return self.status

    def prompt(self):
        """The HUD/log line for whatever the walk is waiting on."""
        if self.done:
            return f"calibration complete - {self._written} samples in {self.out_path}"
        pose, bits, thumb = self.plan[self._pose_i]
        state = "thumb OUT" if thumb else "thumb FOLDED"
        return (
            f"[{self._pose_i + 1}/{len(self.plan)}] hold {pose} ({bits}, {state}) "
            f"- sample {self._sample + 1}/{self.samples} - press c"
        )

    def capture(self, landmarks, frame_height):
        """Record one sample of the current pose, or explain why it could not.

        Empty `landmarks` means no hand in frame — a no-op press, not a failure.
        """
        if not self._active or self.done:
            return None
        if not landmarks:
            self.status = "no hand in view - hold the pose and press c again"
            return self.status
        pose, bits, thumb = self.plan[self._pose_i]
        if not self._write(
            {
                "pose": pose,
                "bits": bits,
                "thumb_extended": thumb,
                "sample": self._sample,
                "frame_height": frame_height,
                "landmarks": landmarks,
            }
        ):
            # Stay put and armed: fix the path and press c to retake this sample.
            self.status = (
                f"could not write {self.out_path}: {self.write_error} "
                f"- fix it and press c to retry"
            )
            return self.status
        self._written += 1
        self._sample += 1
        if self._sample >= self.samples:
            self._pose_i += 1
            self._sample = 0
        if self.done:
            self._active = False
        self.status = self.prompt()
        return self.status

    def _write(self, record):
        """Append one JSON line, creating the directory on first write.

        Flushed line-at-a-time so a run stopped partway keeps its samples. An
        OSError (a denied/unwritable mounted path) is caught and reported as
        False rather than crashing the capture loop.
        """
        try:
            os.makedirs(os.path.dirname(self.out_path) or ".", exist_ok=True)
            with open(self.out_path, "a", encoding="utf-8") as f:
                f.write(json.dumps(record) + "\n")
        except OSError as exc:
            self.write_error = str(exc)
            return False
        self.write_error = None
        return True
