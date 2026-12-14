"""The MediaPipe shell: the only module that imports mediapipe or cv2."""

import cv2
import mediapipe as mp


class HandDetector:
    def __init__(self, max_hands, detection_confidence, tracking_confidence):
        self._hands = mp.solutions.hands.Hands(
            static_image_mode=False,
            max_num_hands=max_hands,
            model_complexity=0,
            min_detection_confidence=detection_confidence,
            min_tracking_confidence=tracking_confidence,
        )
        self._draw = mp.solutions.drawing_utils
        self._connections = mp.solutions.hands.HAND_CONNECTIONS
        self._last = None
        self._w = 0
        self._h = 0

    def find_hands(self, img):
        """Landmark lists, one per detected hand, in `[[id, x, y], ...]` pixels."""
        self._last = self._hands.process(cv2.cvtColor(img, cv2.COLOR_BGR2RGB))
        if not self._last.multi_hand_landmarks:
            return []
        height, width = img.shape[0], img.shape[1]
        self._h, self._w = height, width
        hands = []
        for hand in self._last.multi_hand_landmarks:
            hands.append(
                [
                    [i, int(lm.x * width), int(lm.y * height)]
                    for i, lm in enumerate(hand.landmark)
                ]
            )
        return hands

    def landmarks_3d(self):
        """The most recent hands as `[[id, x, y, z], ...]`, for calibration only.

        Reuses the result `find_hands` already processed. z is MediaPipe's
        relative depth scaled by frame width; order matches `find_hands`.
        """
        if not self._last or not self._last.multi_hand_landmarks:
            return []
        hands = []
        for hand in self._last.multi_hand_landmarks:
            hands.append(
                [
                    [i, int(lm.x * self._w), int(lm.y * self._h), lm.z * self._w]
                    for i, lm in enumerate(hand.landmark)
                ]
            )
        return hands

    def draw(self, img):
        """Overlay the skeletons on the debug preview."""
        if self._last and self._last.multi_hand_landmarks:
            for hand in self._last.multi_hand_landmarks:
                self._draw.draw_landmarks(img, hand, self._connections)
        return img
