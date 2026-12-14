"""This service's half of the wire contract.

`engine/wire` is authoritative; this mirrors only what a recognizer needs
and must not drift from `engine/wire/topics.go`. The branch is
service-scoped: `APP_ID` must never appear here.
"""

import json

HAND_POSE_RECOGNITION_EVENT = "handPoseRecognitionEvent"
EVENT_NOTIFICATION = "eventNotification"

# A pose is one-shot: it sends only `starts`, which the Engine takes as instantaneous.
STARTS = "starts"

# Never retained: a retained pose would redeliver at subscribe time and fire a
# recognition the viewer never made.
RETAIN = False

QOS = 0


def multimodal_prefix(service_id):
    return f"aop/{service_id}/multimodal"


def recognition_topic(service_id):
    return (
        f"{multimodal_prefix(service_id)}/"
        f"{HAND_POSE_RECOGNITION_EVENT}/{EVENT_NOTIFICATION}"
    )


def recognition_payload(key):
    """The transition and `key`, a pose name or a five-bit string."""
    return json.dumps({"transition": STARTS, "key": key})
