"""Unit tests for everything the recognizer decides — no camera, no MediaPipe.

The camera-facing shell is one module (`handpose.tracking`); nothing imported
here touches it, which is the point of the split. Run from `platform/multimodal/`:

    python -m unittest discover -s tests
"""

import json
import math
import os
import re
import sys
import tempfile
import unittest

sys.path.insert(0, os.path.dirname(os.path.dirname(os.path.abspath(__file__))))

from handpose import config, geometry, poses, wire  # noqa: E402
from handpose.calibration import Calibration  # noqa: E402
from handpose.confirm import Confirmer  # noqa: E402
from handpose.mainhand import Hand, MainHandSelector  # noqa: E402


def synthetic_hand(fingers, thumb):
    """A full 21-landmark right hand, upright, with the requested pose.

    `fingers` is the four booleans index->pinky; `thumb` is one boolean. An
    extended finger stands straight up from its knuckle (a near-180 PIP angle);
    a folded one curls its tip back down onto the knuckle (a sharp PIP angle),
    which is what the curl-based `is_extended` reads. The thumb is placed out to
    the side when extended and tucked against the index when not — enough for
    the splay-angle rule that judges it (out to the side reads ~112 from the
    pinky knuckle, tucked ~50, either side of the 70 cut). Wrist-to-middle-MCP is 96px so the
    palm span lands on 0.2 at a 480px frame, as the older fixture had it.
    """
    lm = [[i, 0.0, 0.0] for i in range(21)]
    lm[0] = [0, 120.0, 396.0]  # wrist, 96px below the middle knuckle
    columns = {2: 100.0, 3: 120.0, 4: 140.0, 5: 160.0}
    for finger, x in columns.items():
        lm[finger * 4 - 3] = [finger * 4 - 3, x, 300.0]  # MCP knuckle
        if fingers[finger - 2]:
            lm[finger * 4 - 2] = [finger * 4 - 2, x, 250.0]  # PIP, straight up
            lm[finger * 4 - 1] = [finger * 4 - 1, x, 220.0]  # DIP
            lm[finger * 4] = [finger * 4, x, 190.0]  # tip, up
        else:
            lm[finger * 4 - 2] = [finger * 4 - 2, x, 270.0]  # PIP, barely raised
            lm[finger * 4 - 1] = [finger * 4 - 1, x - 3, 295.0]  # DIP, curling in
            lm[finger * 4] = [finger * 4, x - 5, 305.0]  # tip, curled onto the knuckle
    lm[1] = [1, 95.0, 340.0]  # thumb CMC
    lm[2] = [2, 90.0, 320.0]  # thumb MCP
    if thumb:
        lm[3] = [3, 60.0, 305.0]  # IP, reaching out
        lm[4] = [4, 40.0, 300.0]  # tip, out past the index knuckle
    else:
        lm[3] = [3, 98.0, 285.0]  # IP, drawn in
        lm[4] = [4, 105.0, 270.0]  # tip, tucked against the index
    return lm


def rotate(lm, degrees, centre=(120.0, 300.0)):
    """Spin a landmark list about `centre`, as a hand tilted or turned over.

    A rigid rotation preserves every joint angle, so a curl-based reader must
    classify the turned hand exactly as the upright one — the invariance the
    old distance-from-wrist rule lacked.
    """
    r = math.radians(degrees)
    cos, sin = math.cos(r), math.sin(r)
    cx, cy = centre
    out = []
    for i, x, y in lm:
        dx, dy = x - cx, y - cy
        out.append([i, cx + dx * cos - dy * sin, cy + dx * sin + dy * cos])
    return out


class TestPoses(unittest.TestCase):
    def test_norm_worked_example_fixes_polarity(self):
        # "01000 is the same as POINTING_UP" is the norm's only worked example,
        # and it is what fixes 1 = extended.
        self.assertEqual(poses.bits([False, True, False, False, False]), "01000")
        self.assertEqual(poses.key_for([False, True, False, False, False], True), "POINTING_UP")

    def test_thumb_bits_are_split_by_orientation(self):
        up = [True, False, False, False, False]
        self.assertEqual(poses.key_for(up, True), "THUMBS_UP")
        self.assertEqual(poses.key_for(up, False), "THUMBS_DOWN")

    def test_nameless_pose_reports_bits(self):
        # 00100 is detected but deliberately unnamed, so the wire carries bits.
        self.assertEqual(poses.key_for([False, False, True, False, False], True), "00100")

    def test_unlisted_combination_is_not_a_pose(self):
        # 10100 is not in the table: not recognized, so nothing is reported.
        self.assertIsNone(poses.key_for([True, False, True, False, False], True))

    def test_demo_poses(self):
        self.assertEqual(poses.key_for([True] * 5, True), "OPEN_PALM")
        self.assertEqual(poses.key_for([False] * 5, True), "CLOSED_FIST")

    def test_aliases_are_never_emitted(self):
        emitted = {poses.POSE_NAMES[b] for b in poses.POSE_NAMES if poses.POSE_NAMES[b]}
        self.assertTrue(emitted.isdisjoint(poses.ALIASES))

    def test_table_matches_the_agreed_vocabulary(self):
        # 17 bit strings, 18 poses (the thumbs pair shares one string).
        self.assertEqual(len(poses.POSE_NAMES), 17)


class TestGeometry(unittest.TestCase):
    def _hand(self, spread):
        # A synthetic hand: landmark 0 at the origin, 9 at `spread` pixels up.
        lm = [[i, 0, 0] for i in range(21)]
        lm[9] = [9, 0, spread]
        return lm

    def test_palm_span_is_normalized_to_frame_height(self):
        self.assertAlmostEqual(geometry.palm_span(self._hand(48), 480), 0.1)

    def test_palm_span_of_a_distant_hand_is_smaller(self):
        near = geometry.palm_span(self._hand(96), 480)
        far = geometry.palm_span(self._hand(24), 480)
        self.assertGreater(near, far)

    def test_thumb_orientation(self):
        lm = [[i, 0, 0] for i in range(21)]
        lm[2], lm[4] = [2, 0, 100], [4, 0, 40]  # tip above the knuckle: y grows down
        self.assertTrue(geometry.thumb_is_up(lm))
        lm[4] = [4, 0, 160]
        self.assertFalse(geometry.thumb_is_up(lm))

    def test_named_landmark_indices_match_the_mediapipe_topology(self):
        # The mislabel this guards: INDEX_MCP was 13 (the ring knuckle), which
        # biased every thumb read. These indices are fixed by the model.
        self.assertEqual(geometry.WRIST, 0)
        self.assertEqual(geometry.THUMB_MCP, 2)
        self.assertEqual(geometry.THUMB_TIP, 4)
        self.assertEqual(geometry.INDEX_MCP, 5)
        self.assertEqual(geometry.MIDDLE_MCP, 9)

    def test_angle_at_is_a_straight_or_bent_reading(self):
        self.assertAlmostEqual(geometry.angle_at((0, 0), (1, 0), (-1, 0)), 180.0)
        self.assertAlmostEqual(geometry.angle_at((0, 0), (1, 0), (0, 1)), 90.0)
        self.assertEqual(geometry.angle_at((0, 0), (0, 0), (1, 0)), 180.0)  # degenerate arm

    def test_a_curled_finger_reads_folded_however_the_hand_is_turned(self):
        # image 3: a curled pinky read as extended because its tip sat further
        # from the wrist than its PIP once the hand tilted. Curl is local, so it
        # survives rotation where the distance-from-wrist rule did not.
        curled = synthetic_hand([False, False, False, False], thumb=False)
        straight = synthetic_hand([True, True, True, True], thumb=False)
        for degrees in (0, 45, 90, 150, 210):
            for finger in range(2, 6):
                self.assertFalse(geometry.is_extended(finger, rotate(curled, degrees)))
                self.assertTrue(geometry.is_extended(finger, rotate(straight, degrees)))


# Real captured hands from platform/multimodal/calibration, trimmed to 2D [id, x, y].
# The thumb rule's job is the folded/extended split, so these are picked for the
# cases it used to miss: two hard folded thumbs (POINTING_UP tucks alongside the
# index, FOUR wraps it under four raised fingers — the two closest-to-the-cut
# folded poses in the set) and clean extended ones, including the THUMBS_UP /
# THUMBS_DOWN orientation pair, which share bits and differ only by which way up.
CAPTURED = {
    "POINTING_UP": [[0, 207, 332], [1, 223, 320], [2, 234, 301], [3, 229, 284], [4, 215, 277], [5, 223, 274], [6, 225, 248], [7, 225, 232], [8, 223, 219], [9, 208, 277], [10, 212, 265], [11, 216, 288], [12, 216, 297], [13, 195, 283], [14, 200, 275], [15, 206, 296], [16, 206, 304], [17, 183, 292], [18, 188, 285], [19, 195, 298], [20, 196, 304]],
    "FOUR": [[0, 296, 333], [1, 279, 312], [2, 277, 289], [3, 285, 272], [4, 295, 262], [5, 276, 281], [6, 274, 251], [7, 275, 233], [8, 276, 219], [9, 290, 283], [10, 296, 248], [11, 300, 228], [12, 303, 213], [13, 306, 287], [14, 315, 256], [15, 321, 237], [16, 325, 224], [17, 321, 293], [18, 334, 273], [19, 344, 261], [20, 351, 251]],
    "THUMBS_UP": [[0, 265, 316], [1, 271, 288], [2, 286, 264], [3, 294, 245], [4, 290, 229], [5, 314, 266], [6, 333, 273], [7, 325, 280], [8, 315, 281], [9, 321, 284], [10, 337, 288], [11, 329, 294], [12, 318, 295], [13, 324, 302], [14, 335, 304], [15, 327, 308], [16, 317, 309], [17, 325, 319], [18, 333, 319], [19, 324, 321], [20, 315, 321]],
    "THUMBS_DOWN": [[0, 353, 234], [1, 360, 256], [2, 375, 274], [3, 387, 288], [4, 393, 301], [5, 402, 261], [6, 417, 268], [7, 402, 265], [8, 391, 260], [9, 404, 248], [10, 419, 254], [11, 398, 252], [12, 388, 248], [13, 403, 234], [14, 419, 239], [15, 399, 240], [16, 388, 238], [17, 400, 219], [18, 413, 226], [19, 399, 228], [20, 389, 227]],
    "OPEN_PALM": [[0, 260, 348], [1, 286, 341], [2, 306, 324], [3, 319, 308], [4, 332, 300], [5, 291, 289], [6, 301, 266], [7, 305, 252], [8, 308, 239], [9, 275, 285], [10, 279, 258], [11, 280, 242], [12, 281, 229], [13, 260, 287], [14, 261, 263], [15, 262, 247], [16, 264, 233], [17, 245, 295], [18, 240, 276], [19, 238, 264], [20, 238, 252]],
    "L": [[0, 251, 320], [1, 277, 314], [2, 301, 301], [3, 322, 292], [4, 340, 289], [5, 290, 267], [6, 297, 239], [7, 299, 223], [8, 301, 207], [9, 275, 265], [10, 277, 254], [11, 275, 277], [12, 273, 289], [13, 260, 267], [14, 261, 260], [15, 262, 282], [16, 263, 291], [17, 245, 272], [18, 246, 265], [19, 249, 281], [20, 252, 288]],
}


class TestThumbExtension(unittest.TestCase):
    """The thumb splay rule, against real captured hands (platform/multimodal/calibration).

    The four-finger curl rule has its own coverage in TestGeometry; this is the
    thumb branch of `is_extended`, whose distance-based predecessor misread
    folded and palm-wrapped thumbs. Fixtures are trimmed to 2D [id, x, y]: the
    live path is 2D, and z was not needed — the splay angle separates the classes
    on its own.
    """

    def thumb(self, pose):
        return geometry.is_extended(1, CAPTURED[pose])

    def test_a_thumb_tucked_alongside_the_index_reads_folded(self):
        # POINTING_UP: the hardest folded case, the thumb lying beside the raised
        # index where the old distance-to-index-MCP rule could not tell it apart.
        self.assertFalse(self.thumb("POINTING_UP"))

    def test_a_thumb_wrapped_under_four_fingers_reads_folded(self):
        self.assertFalse(self.thumb("FOUR"))

    def test_a_clean_extended_thumb_reads_extended(self):
        self.assertTrue(self.thumb("OPEN_PALM"))
        self.assertTrue(self.thumb("L"))

    def test_both_thumbs_orientations_read_extended(self):
        # THUMBS_UP and THUMBS_DOWN share bits and differ only by orientation, so
        # the extension bit must be true for both — the split is thumb_is_up's job.
        self.assertTrue(self.thumb("THUMBS_UP"))
        self.assertTrue(self.thumb("THUMBS_DOWN"))

    def test_the_rule_survives_rotation_and_mirroring(self):
        # The splay angle is anchored to the hand, so a folded thumb stays folded
        # and an extended one extended however the hand is turned or flipped.
        for degrees in (0, 90, 180, 270):
            self.assertFalse(geometry.is_extended(1, rotate(CAPTURED["POINTING_UP"], degrees)))
            self.assertTrue(geometry.is_extended(1, rotate(CAPTURED["OPEN_PALM"], degrees)))
        mirrored = [[i, -x, y] for i, x, y in CAPTURED["POINTING_UP"]]
        self.assertFalse(geometry.is_extended(1, mirrored))

    def test_full_hand_bits_read_from_captured_landmarks(self):
        # The whole read, thumb bit included, against poses.key_for: a folded
        # thumb must not leak a 1 into the bit string, and an extended one must.
        def key(pose):
            lm = CAPTURED[pose]
            return poses.key_for(geometry.fingers_extended(lm), geometry.thumb_is_up(lm))
        self.assertEqual(key("POINTING_UP"), "POINTING_UP")  # 01000
        self.assertEqual(key("THUMBS_UP"), "THUMBS_UP")      # 10000, up
        self.assertEqual(key("THUMBS_DOWN"), "THUMBS_DOWN")  # 10000, down
        self.assertEqual(key("L"), "L")                      # 11000
        self.assertEqual(key("OPEN_PALM"), "OPEN_PALM")      # 11111


class TestMainHand(unittest.TestCase):
    # Centroids are normalized to frame height, so (0.02, 0.02) is a hand near
    # the top-left corner and (0.8, 0.8) is one well away from it.
    def selector(self, **kw):
        args = {
            "min_palm_span": 0.1,
            "challenger_margin": 1.2,
            "lost_frames": 2,
            "same_hand_radius": 0.25,
        }
        args.update(kw)
        return MainHandSelector(**args)

    def hand(self, key, span, centre):
        return Hand(key, span, centre)

    def test_a_hand_below_the_floor_is_not_a_candidate(self):
        s = self.selector()
        self.assertIsNone(s.select([self.hand("A", 0.05, (0.02, 0.02))]))

    def test_biggest_hand_wins_when_there_is_no_incumbent(self):
        s = self.selector()
        main = s.select([self.hand("A", 0.15, (0.02, 0.02)), self.hand("B", 0.30, (0.4, 0.4))])
        self.assertEqual(main.key, "B")

    def test_incumbent_is_sticky_against_a_marginally_bigger_challenger(self):
        s = self.selector()
        s.select([self.hand("A", 0.20, (0.02, 0.02))])
        tenure = s.tenure
        main = s.select([self.hand("A", 0.20, (0.03, 0.03)), self.hand("B", 0.22, (0.6, 0.6))])
        self.assertEqual(main.key, "A")
        self.assertEqual(s.tenure, tenure, "a sticky incumbent is not a handover")

    def test_a_clearly_bigger_challenger_takes_the_role_and_bumps_the_tenure(self):
        s = self.selector()
        s.select([self.hand("A", 0.20, (0.02, 0.02))])
        tenure = s.tenure
        main = s.select([self.hand("A", 0.20, (0.03, 0.03)), self.hand("B", 0.40, (0.6, 0.6))])
        self.assertEqual(main.key, "B")
        self.assertNotEqual(s.tenure, tenure)

    def test_incumbent_is_re_identified_by_position_not_by_slot(self):
        # MediaPipe slots are per-frame; the same physical hand may arrive at a
        # different index next frame, which is why per-slot latches were refused.
        s = self.selector()
        s.select([self.hand("A", 0.20, (0.02, 0.02))])
        main = s.select([self.hand("B", 0.20, (0.8, 0.8)), self.hand("A", 0.20, (0.04, 0.04))])
        self.assertEqual(main.key, "A")

    def test_a_distant_hand_does_not_inherit_the_role_silently(self):
        # The bug this guards: nearest-centroid with no bound. The incumbent
        # leaves, another qualifying hand is in frame, `min()` returns it, and
        # it took the role with no tenure bump — so the dwell never reset and a
        # handover read as a held pose.
        s = self.selector()
        s.select([self.hand("A", 0.20, (0.02, 0.02))])
        tenure = s.tenure
        self.assertIsNone(s.select([self.hand("B", 0.20, (0.8, 0.8))]))
        self.assertEqual(s.tenure, tenure, "the incumbent is missing, not replaced")

    def test_a_distant_hand_takes_the_vacated_role_with_a_tenure_bump(self):
        s = self.selector(lost_frames=1)
        s.select([self.hand("A", 0.20, (0.02, 0.02))])
        tenure = s.tenure
        far = [self.hand("B", 0.20, (0.8, 0.8))]
        s.select(far)
        s.select(far)  # now past lost_frames: the role is vacated
        main = s.select(far)
        self.assertEqual(main.key, "B")
        self.assertNotEqual(s.tenure, tenure, "taking a vacated role is a handover")

    def test_an_incumbent_dropping_below_the_floor_is_not_replaced_in_place(self):
        s = self.selector()
        s.select([self.hand("A", 0.20, (0.02, 0.02))])
        tenure = s.tenure
        # A shrinks out of contention while B is in frame but elsewhere.
        self.assertIsNone(s.select([self.hand("A", 0.05, (0.02, 0.02)),
                                    self.hand("B", 0.30, (0.9, 0.9))]))
        self.assertEqual(s.tenure, tenure)

    def test_the_role_survives_a_brief_disappearance(self):
        s = self.selector(lost_frames=2)
        s.select([self.hand("A", 0.20, (0.02, 0.02))])
        tenure = s.tenure
        s.select([])
        s.select([])
        self.assertEqual(s.tenure, tenure)
        s.select([])  # now past lost_frames
        self.assertNotEqual(s.tenure, tenure)


class FakeClock:
    def __init__(self):
        self.now = 1000.0

    def __call__(self):
        return self.now

    def advance(self, seconds):
        self.now += seconds


class TestConfirmer(unittest.TestCase):
    def setUp(self):
        self.clock = FakeClock()
        self.c = Confirmer(dwell=0.5, cooldown=0.25, clock=self.clock)

    def hold(self, key, seconds, tenure=1, step=0.1):
        published = []
        elapsed = 0.0
        while elapsed < seconds:
            out = self.c.observe(key, tenure)
            if out is not None:
                published.append(out)
            self.clock.advance(step)
            elapsed += step
        return published

    def test_a_pose_must_dwell_before_it_publishes(self):
        self.assertEqual(self.hold("OPEN_PALM", 0.3), [])

    def test_a_held_pose_publishes_exactly_once(self):
        self.assertEqual(self.hold("OPEN_PALM", 10.0), ["OPEN_PALM"])

    def test_transition_smear_never_dwells(self):
        # fist -> palm physically sweeps through the finger-count poses.
        for smear in ("THUMB_THREE", "THUMB_FOUR"):
            self.assertEqual(self.hold(smear, 0.2), [])
        self.assertEqual(self.hold("OPEN_PALM", 1.0), ["OPEN_PALM"])

    def test_no_pose_is_an_ordinary_value_so_the_same_pose_fires_twice(self):
        # The prototype's stuck latch: palm, hand down, palm again published
        # nothing because `undefined` was filtered out before the comparison.
        published = self.hold("OPEN_PALM", 1.0)
        published += self.hold(None, 1.0)
        published += self.hold("OPEN_PALM", 1.0)
        self.assertEqual(published, ["OPEN_PALM", "OPEN_PALM"])

    def test_no_pose_never_publishes_itself(self):
        self.assertEqual(self.hold(None, 5.0), [])

    def test_a_main_hand_handover_resets_the_dwell(self):
        self.assertEqual(self.hold("OPEN_PALM", 0.4, tenure=1), [])
        self.assertEqual(self.hold("OPEN_PALM", 0.4, tenure=2), [])

    def test_the_cooldown_floors_the_publish_rate(self):
        c = Confirmer(dwell=0.0, cooldown=5.0, clock=self.clock)
        self.assertEqual(c.observe("OPEN_PALM", 1), None)  # first frame starts the dwell
        self.clock.advance(0.1)
        self.assertEqual(c.observe("OPEN_PALM", 1), "OPEN_PALM")
        self.clock.advance(0.1)
        c.observe(None, 1)
        self.clock.advance(0.1)
        c.observe(None, 1)
        self.clock.advance(0.1)
        c.observe("THUMBS_UP", 1)
        self.clock.advance(0.1)
        self.assertIsNone(c.observe("THUMBS_UP", 1), "suppressed by the cooldown")

    def test_a_cooldown_delays_a_publish_but_never_loses_it(self):
        # The cooldown is a floor on the gap between publishes,
        # so a pose held across it must still fire. Moving the latch while
        # suppressing swallowed it outright: any cooldown longer than the dwell
        # silently dropped poses however long the viewer held them.
        c = Confirmer(dwell=0.5, cooldown=5.0, clock=self.clock)

        def hold(key, seconds, step=0.1):
            out = []
            for _ in range(int(seconds / step)):
                published = c.observe(key, 1)
                if published is not None:
                    out.append(published)
                self.clock.advance(step)
            return out

        self.assertEqual(hold("OPEN_PALM", 1.0), ["OPEN_PALM"])
        self.assertEqual(hold(None, 1.0), [])
        self.assertEqual(hold("THUMBS_UP", 2.0), [], "still inside the cooldown")
        self.assertEqual(hold("THUMBS_UP", 4.0), ["THUMBS_UP"], "fires once the floor clears")

    def test_the_cooldown_does_not_queue_a_pose_the_viewer_stopped_making(self):
        # The other half: delaying is not queueing. `observe` re-checks the
        # dwell every frame, so a pose dropped during the cooldown never fires.
        c = Confirmer(dwell=0.5, cooldown=5.0, clock=self.clock)
        published = []
        for key, seconds in (("OPEN_PALM", 1.0), ("THUMBS_UP", 1.0), (None, 10.0)):
            for _ in range(int(seconds / 0.1)):
                out = c.observe(key, 1)
                if out is not None:
                    published.append(out)
                self.clock.advance(0.1)
        self.assertEqual(published, ["OPEN_PALM"])


class TestReadingAHand(unittest.TestCase):
    """`Hand.from_landmarks` — the geometry-plus-vocabulary read, off the loop."""

    def _fist(self):
        """A synthetic closed hand — every finger curled, thumb tucked. `00000`."""
        return synthetic_hand([False, False, False, False], thumb=False)

    def test_a_hand_carries_its_own_key_span_and_position(self):
        hand = Hand.from_landmarks(self._fist(), 480)
        self.assertEqual(hand.key, "CLOSED_FIST")
        self.assertAlmostEqual(hand.span, 0.2)
        self.assertEqual(len(hand.centroid), 2)

    def test_the_centroid_is_normalized_to_frame_height(self):
        lm = self._fist()
        near = Hand.from_landmarks(lm, 480).centroid
        far = Hand.from_landmarks(lm, 960).centroid
        self.assertGreater(near[1], far[1])

    def _key(self, lm):
        return poses.key_for(geometry.fingers_extended(lm), geometry.thumb_is_up(lm))

    def test_finger_count_poses_read_straight_up(self):
        self.assertEqual(self._key(synthetic_hand([True, True, True, False], thumb=False)), "THREE")
        self.assertEqual(self._key(synthetic_hand([True, True, True, True], thumb=False)), "FOUR")
        self.assertEqual(self._key(synthetic_hand([True, False, False, False], thumb=False)), "POINTING_UP")

    def test_a_turned_hand_keeps_its_finger_count(self):
        # image 3: a THREE held with the hand tilted/backward read as FOUR
        # because the pinky's extension flipped. Curl is rotation-invariant, so
        # the count must hold at any angle.
        three = synthetic_hand([True, True, True, False], thumb=False)
        for degrees in (30, 90, 160, 200, 300):
            self.assertEqual(self._key(rotate(three, degrees)), "THREE")


class TestConfig(unittest.TestCase):
    def resolve(self, argv):
        return config.resolve(argv, environ={"SERVICE_ID": "tv-service-01"}, root="/nonexistent")

    def test_every_knob_is_a_cli_flag_and_a_config_attribute(self):
        # The point of the single knob table: these cannot drift apart, because
        # both are generated from it.
        cfg = self.resolve([])
        flags = {action.dest for action in config.parser()._actions}
        for knob in config.KNOBS:
            self.assertIn(knob.attr, flags, knob.name)
            self.assertTrue(hasattr(cfg, knob.attr), knob.name)

    def test_the_config_file_supplies_the_defaults(self):
        cfg = self.resolve([])
        self.assertEqual(cfg.dwell, 0.5)
        self.assertEqual(cfg.same_hand_radius, 0.25)

    def test_a_cli_flag_overrides_the_file(self):
        self.assertEqual(self.resolve(["--dwell", "0.9"]).dwell, 0.9)

    def test_no_service_id_is_refused_rather_than_guessed(self):
        with self.assertRaises(SystemExit):
            config.resolve([], environ={}, root="/nonexistent")

    def test_an_unknown_trigger_pose_is_refused_at_startup(self):
        # Otherwise the gate never opens and the service runs mute with nothing
        # in the log to say why.
        with self.assertRaises(SystemExit):
            self.resolve(["--trigger-pose", "SPOCK"])

    def test_a_known_trigger_pose_is_accepted_and_normalized(self):
        self.assertEqual(self.resolve(["--trigger-pose", "open_palm"]).trigger_pose, "OPEN_PALM")

    def test_an_unreadable_config_path_is_an_error_not_a_shrug(self):
        with self.assertRaises(SystemExit):
            self.resolve(["--config", "/nonexistent/config.yaml"])

    def test_a_bits_only_pose_is_a_usable_key(self):
        self.assertTrue(poses.is_key("00100"))
        self.assertTrue(poses.is_key("THUMBS_DOWN"))
        self.assertFalse(poses.is_key("10000"), "the thumbs string is never emitted raw")
        self.assertFalse(poses.is_key("ONE"), "an alias is resolved engine-side")


class TestTableAgreesWithTheEngine(unittest.TestCase):
    """The shared name<->bits table *is* the integration contract.

    `engine/kernel/internal/links/handpose.go` is the source of truth; this module
    is the recognizer's half. Drift between them means a pose that is published
    and never matched, which nothing else would catch — so it is read out of the
    Go source and compared here rather than trusted to stay in step.
    """

    GO_TABLE = os.path.join(
        os.path.dirname(os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))),
        "engine",
        "kernel",
        "internal",
        "links",
        "handpose.go",
    )

    def engine_table(self):
        """Read the Go table as {bits: set(names)}.

        Only the source tree has it; the service image ships without
        `engine/`, so the test skips there rather than failing.
        """
        if not os.path.exists(self.GO_TABLE):
            self.skipTest("engine/ not present (running outside the source tree)")
        with open(self.GO_TABLE, encoding="utf-8") as f:
            source = f.read()
        body = re.search(r"var handPoses = \[\]handPose\{(.*?)\n\}", source, re.S)
        self.assertIsNotNone(body, "handPoses table not found in the Go source")
        table = {}
        for row in re.finditer(
            r'\{bits: "([01]{5})"(?:, names: \[\]string\{([^}]*)\})?\}', body.group(1)
        ):
            names = set(re.findall(r'"([^"]+)"', row.group(2) or ""))
            table.setdefault(row.group(1), set()).update(names)
        return table

    def test_bit_strings_are_the_same_set(self):
        self.assertEqual(set(self.engine_table()), set(poses.POSE_NAMES))

    def test_every_published_key_is_a_name_the_engine_knows(self):
        engine_names = {n for names in self.engine_table().values() for n in names}
        # Bits-only poses are published as their bit string, which the engine
        # matches through the table rather than through a name.
        for key in poses.emitted_keys():
            if key in poses.POSE_NAMES:
                continue
            self.assertIn(key, engine_names, f"{key} is published but unknown to the engine")

    def test_aliases_resolve_to_the_primary_name_the_recognizer_publishes(self):
        table = self.engine_table()
        for alias, primary in poses.ALIASES.items():
            bits = next(b for b, names in table.items() if alias in names)
            self.assertIn(
                primary,
                table[bits],
                f"{alias} and {primary} must be the same pose on both sides",
            )

    def test_named_poses_agree_row_by_row(self):
        table = self.engine_table()
        for bits, name in poses.POSE_NAMES.items():
            if name is None:
                continue
            self.assertIn(name, table[bits], f"{name} is not {bits} to the engine")


class TestWire(unittest.TestCase):
    GOLDENS = os.path.join(
        os.path.dirname(os.path.abspath(__file__)), "..", "..", "..", "engine", "wire", "testdata"
    )

    def golden(self, name):
        path = os.path.join(self.GOLDENS, name)
        if not os.path.exists(path):
            self.skipTest("engine/ not present (running outside the source tree)")
        with open(path, encoding="utf-8") as f:
            return json.load(f)

    def test_topic_is_the_recognition_example(self):
        topics = self.golden("report-topics.json")
        self.assertEqual(wire.recognition_topic(topics["service"]), topics["recognition"])

    def test_topic_is_service_scoped_and_names_no_app(self):
        self.assertNotIn("doc", wire.recognition_topic("tv-service-01").split("/"))

    def test_payload_is_the_recognition_example(self):
        self.assertEqual(json.loads(wire.recognition_payload("wave")), self.golden("recognition.json"))

    def test_a_recognition_is_never_retained(self):
        self.assertFalse(wire.RETAIN)


class TestCalibration(unittest.TestCase):
    """The capture walk — pure state and JSONL, no camera, no preview."""

    def setUp(self):
        self.dir = tempfile.mkdtemp()
        self.path = os.path.join(self.dir, "sub", "landmarks.jsonl")
        # A short two-pose plan keeps the walk quick to exhaust in a test.
        self.plan = (("A", "01000", False), ("B", "10000", True))
        self.cal = Calibration(self.path, plan=self.plan, samples=2)

    def _hand(self):
        return [[i, float(i), float(i), 0.01 * i] for i in range(21)]

    def _lines(self):
        with open(self.path, encoding="utf-8") as f:
            return [json.loads(line) for line in f]

    def test_it_is_inactive_and_writes_nothing_until_started(self):
        self.assertFalse(self.cal.active)
        self.assertIsNone(self.cal.capture(self._hand(), 480))
        self.assertFalse(os.path.exists(self.path))

    def test_a_capture_writes_a_labelled_record(self):
        self.cal.start()
        self.cal.capture(self._hand(), 480)
        (record,) = self._lines()
        self.assertEqual(record["pose"], "A")
        self.assertEqual(record["bits"], "01000")
        self.assertFalse(record["thumb_extended"])
        self.assertEqual(record["frame_height"], 480)
        self.assertEqual(len(record["landmarks"]), 21)
        self.assertEqual(record["landmarks"][4], [4, 4.0, 4.0, 0.04])  # z is kept

    def test_it_advances_to_the_next_pose_after_the_sample_count(self):
        self.cal.start()
        self.cal.capture(self._hand(), 480)
        self.cal.capture(self._hand(), 480)  # second sample of A
        self.assertIn("hold B", self.cal.prompt())

    def test_an_empty_hand_records_nothing_and_does_not_advance(self):
        self.cal.start()
        before = self.cal.prompt()
        status = self.cal.capture([], 480)
        self.assertIn("no hand", status)
        self.assertFalse(os.path.exists(self.path))
        self.assertEqual(self.cal.prompt(), before)

    def test_the_walk_completes_and_deactivates(self):
        self.cal.start()
        for _ in range(4):  # two poses, two samples each
            self.cal.capture(self._hand(), 480)
        self.assertTrue(self.cal.done)
        self.assertFalse(self.cal.active)
        self.assertEqual(len(self._lines()), 4)
        self.assertIsNone(self.cal.capture(self._hand(), 480), "no capture past the end")

    def test_a_capture_to_an_unwritable_path_survives_and_surfaces_it(self):
        # A file where a directory is expected makes every write fail with an
        # OSError, standing in for the host-owned mount the container cannot
        # write. The walk must report it, not raise, and must not advance so the
        # sample can be retaken once the path is fixed.
        blocker = os.path.join(self.dir, "blocker")
        with open(blocker, "w") as f:
            f.write("")
        cal = Calibration(os.path.join(blocker, "landmarks.jsonl"),
                          plan=self.plan, samples=2)
        cal.start()
        before = cal.prompt()
        status = cal.capture(self._hand(), 480)  # must not raise
        self.assertIn("could not write", status)
        self.assertIsNotNone(cal.write_error)
        self.assertEqual(cal.prompt(), before, "a failed write must not advance")
        self.assertTrue(cal.active)

    def test_the_default_plan_covers_both_thumb_states(self):
        from handpose import calibration
        thumb_states = {thumb for _, _, thumb in calibration.PLAN}
        self.assertEqual(thumb_states, {True, False})
        self.assertGreaterEqual(calibration.SAMPLES_PER_POSE, 4)

    def test_the_default_plan_covers_the_whole_recognized_vocabulary(self):
        # Every bit combination the recognizer names must be in the walk, or the
        # capture silently misses a pose. Pinned to POSE_NAMES so the two cannot
        # drift; the thumbs pair is one bit string under two orientations.
        from handpose import calibration, poses
        plan_bits = {bits for _, bits, _ in calibration.PLAN}
        self.assertEqual(plan_bits, set(poses.POSE_NAMES))

    def test_the_default_plan_thumb_label_matches_the_bits(self):
        # thumb_extended is the ground truth the tuning trusts; it must agree with
        # bit 0 (thumb->pinky) of every entry, or a mislabel would poison it.
        from handpose import calibration
        for name, bits, thumb in calibration.PLAN:
            self.assertEqual(thumb, bits[0] == "1", name)


if __name__ == "__main__":
    unittest.main()
