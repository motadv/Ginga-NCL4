"""The service loop: camera in, one recognition stream out.

A missing or lost camera logs what is wrong and retries rather than exiting, so
the container is not a crash-loop and a camera plugged in late still works.
"""

import os
import time

import cv2
import paho.mqtt.client as mqtt

from . import preview as preview_module
from . import wire
from .calibration import Calibration
from .confirm import Confirmer
from .mainhand import Hand, MainHandSelector
from .tracking import HandDetector

CAMERA_RETRY_SECONDS = 5.0


def log(message):
    print(f"[handpose] {message}", flush=True)


class Publisher:
    """The MQTT half. Fire-and-forget, never retained: a recognition is a momentary input, not state."""

    def __init__(self, config):
        self.topic = wire.recognition_topic(config.service_id)
        self.quiet = config.quiet
        self._closing = False
        host, port = config.broker_host_port()
        self._client = mqtt.Client(
            mqtt.CallbackAPIVersion.VERSION2, client_id=config.client_id
        )
        self._client.on_connect = self._on_connect
        self._client.on_disconnect = self._on_disconnect
        # Async so a broker that is not up yet delays nothing.
        self._client.connect_async(host, port, keepalive=60)
        log(f"connecting to broker {host}:{port}")
        self._client.loop_start()

    def _on_connect(self, client, userdata, flags, reason_code, properties=None):
        if reason_code == 0:
            log(f"connected; publishing on {self.topic}")
        else:
            log(f"broker refused the connection: {reason_code}")

    def _on_disconnect(self, client, userdata, *args):
        if not self._closing:
            log("disconnected from broker; retrying")

    def publish(self, key):
        self._client.publish(
            self.topic, wire.recognition_payload(key), qos=wire.QOS, retain=wire.RETAIN
        )
        if not self.quiet:
            log(f"-> {key}")

    def close(self):
        self._closing = True
        self._client.loop_stop()
        self._client.disconnect()


def open_camera(config):
    """Open the camera, retrying forever with a clear diagnostic."""
    while True:
        cap = cv2.VideoCapture(config.camera_index)
        if cap.isOpened():
            cap.set(cv2.CAP_PROP_FRAME_WIDTH, config.camera_width)
            cap.set(cv2.CAP_PROP_FRAME_HEIGHT, config.camera_height)
            log(f"camera {config.camera_index} open")
            return cap
        cap.release()
        log(
            f"no camera at index {config.camera_index}: it is missing, in use by "
            f"another process, or not passed into this container. "
            f"Retrying in {CAMERA_RETRY_SECONDS:.0f}s."
        )
        time.sleep(CAMERA_RETRY_SECONDS)


def _largest_hand_landmarks(detector, detected, config):
    """The 3D landmarks of the biggest in-frame hand above the size floor, or [].

    Calibration reads the largest hand directly, bypassing the main-hand
    selector's stickiness. `detected` and `landmarks_3d()` share MediaPipe's
    per-frame order, so the index into one indexes the other.
    """
    above_floor = [
        i for i, hand in enumerate(detected) if hand.span >= config.min_palm_span
    ]
    if not above_floor:
        return []
    landmarks = detector.landmarks_3d()
    if not landmarks:
        return []
    biggest = max(above_floor, key=lambda i: detected[i].span)
    return landmarks[biggest]


def run(config):
    detector = HandDetector(
        config.max_hands, config.detection_confidence, config.tracking_confidence
    )
    selector = MainHandSelector(
        config.min_palm_span,
        config.challenger_margin,
        config.lost_frames,
        config.same_hand_radius,
    )
    confirmer = Confirmer(config.dwell, config.cooldown)
    publisher = Publisher(config)

    if config.trigger_pose:
        log(f"trigger-pose gate on: publishes require a second hand holding {config.trigger_pose}")

    preview = None
    calibration = None
    if config.debug:
        preview = preview_module.PreviewServer(config.preview_port)
        log(f"preview at http://localhost:{config.preview_port}/")
        multimodal_dir = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
        out_path = os.path.join(
            multimodal_dir, "calibration", f"landmarks-{int(time.time())}.jsonl"
        )
        calibration = Calibration(out_path)
        log(f"calibration ready: press c in the preview to capture -> {out_path}")
    last_published = None

    cap = open_camera(config)
    try:
        while True:
            ok, img = cap.read()
            if not ok:
                log("camera read failed; reopening")
                cap.release()
                cap = open_camera(config)
                continue

            frame_height = img.shape[0]
            detected = [
                Hand.from_landmarks(landmarks, frame_height)
                for landmarks in detector.find_hands(img)
            ]

            # Optional two-handed intent gate: one hand holds the trigger pose and
            # is itself excluded from the main-hand contest.
            trigger = None
            contest = detected
            if config.trigger_pose:
                trigger = next(
                    (h for h in detected if h.key == config.trigger_pose), None
                )
                if trigger is not None:
                    contest = [h for h in detected if h is not trigger]
            gate_open = not config.trigger_pose or trigger is not None

            main = selector.select(contest)
            key = main.key if main is not None else None
            # A closed gate reads as "no pose", so the pose must dwell again once
            # the gate opens rather than latching unseen.
            to_publish = confirmer.observe(key if gate_open else None, selector.tenure)
            if to_publish is not None:
                publisher.publish(to_publish)
                last_published = to_publish

            if calibration is not None and preview.take_calibration_press():
                if not calibration.active and not calibration.done:
                    log(calibration.start())
                else:
                    landmarks = _largest_hand_landmarks(detector, detected, config)
                    log(calibration.capture(landmarks, frame_height))

            if preview is not None:
                preview.update(
                    preview_module.render(
                        img, detector, detected, main, trigger,
                        confirmer, last_published, config, calibration,
                    )
                )
    except KeyboardInterrupt:
        log("stopping")
    finally:
        cap.release()
        if preview is not None:
            preview.close()
        publisher.close()
