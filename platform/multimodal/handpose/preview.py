"""Browser preview: the annotated camera feed as an MJPEG stream over HTTP.

Camera-side (imports cv2, draws on frames), so it sits beside `service.py` and
is never imported by the logic modules the tests cover. It is a thin renderer
over values decided elsewhere and computes nothing about the recognition itself.
"""

import threading
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

import cv2

# BGR, the space camera frames live in.
_GREEN = (0, 255, 0)      # the selected main hand
_CYAN = (255, 255, 0)     # another hand, above the size floor
_GREY = (150, 150, 150)   # a hand below the floor: a likely passer-by
_WHITE = (255, 255, 255)
_BLACK = (0, 0, 0)
_FONT = cv2.FONT_HERSHEY_PLAIN

_PAGE = b"""<!doctype html>
<html><head><meta charset="utf-8"><title>Multimodal preview</title>
<style>
  body { margin: 0; background: #111; color: #eee;
         font: 14px system-ui, sans-serif; text-align: center; }
  h1 { font-size: 15px; font-weight: 600; padding: 10px; margin: 0; color: #9f9; }
  p.hint { color: #9ab; margin: 6px; }
  img { max-width: 100%; height: auto; }
</style></head>
<body>
  <h1>Multimodal &mdash; hand pose recognition</h1>
  <p class="hint">Press <b>c</b> to start calibration, then <b>c</b> again to capture each sample.</p>
  <img src="/stream.mjpg" alt="camera preview">
<script>
  // Relay the keypress to the service, which owns the calibration walk.
  document.addEventListener('keydown', function (e) {
    if (e.key === 'c' || e.key === 'C') {
      fetch('/calibrate', { method: 'POST' });
    }
  });
</script>
</body></html>
"""


class _Latest:
    """The most recent encoded frame, with a version bump streams wait on."""

    def __init__(self):
        self._cond = threading.Condition()
        self._jpeg = None
        self._version = 0

    def put(self, jpeg):
        with self._cond:
            self._jpeg = jpeg
            self._version += 1
            self._cond.notify_all()

    def wait(self, seen, timeout=5.0):
        """Block until a frame newer than `seen` exists, or timeout. -> (jpeg, version)."""
        with self._cond:
            if self._version == seen:
                self._cond.wait(timeout)
            return self._jpeg, self._version


class _Pending:
    """Count of calibration key presses the service loop has yet to consume.

    A counter, not a flag, so two quick presses are two captures.
    """

    def __init__(self):
        self._lock = threading.Lock()
        self._count = 0

    def press(self):
        with self._lock:
            self._count += 1

    def take(self):
        with self._lock:
            if self._count > 0:
                self._count -= 1
                return True
            return False


class _Handler(BaseHTTPRequestHandler):
    def log_message(self, *args):
        pass  # keep access spam out of the service's own log

    def do_GET(self):
        if self.path in ("/", "/index.html"):
            self._send_page()
        elif self.path == "/stream.mjpg":
            self._send_stream()
        else:
            self.send_error(404)

    def do_POST(self):
        if self.path == "/calibrate":
            self.server.pending.press()
            self.send_response(204)
            self.end_headers()
        else:
            self.send_error(404)

    def _send_page(self):
        self.send_response(200)
        self.send_header("Content-Type", "text/html; charset=utf-8")
        self.send_header("Content-Length", str(len(_PAGE)))
        self.end_headers()
        self.wfile.write(_PAGE)

    def _send_stream(self):
        self.send_response(200)
        self.send_header("Cache-Control", "no-cache, private")
        self.send_header("Pragma", "no-cache")
        self.send_header(
            "Content-Type", "multipart/x-mixed-replace; boundary=FRAME"
        )
        self.end_headers()
        seen = 0
        try:
            while True:
                jpeg, seen = self.server.latest.wait(seen)
                if jpeg is None:
                    continue
                self.wfile.write(b"--FRAME\r\n")
                self.wfile.write(b"Content-Type: image/jpeg\r\n")
                self.wfile.write(f"Content-Length: {len(jpeg)}\r\n\r\n".encode())
                self.wfile.write(jpeg)
                self.wfile.write(b"\r\n")
        except (BrokenPipeError, ConnectionResetError):
            pass  # the browser tab closed


class _Server(ThreadingHTTPServer):
    daemon_threads = True
    allow_reuse_address = True

    def __init__(self, address, latest, pending):
        self.latest = latest
        self.pending = pending
        super().__init__(address, _Handler)


class PreviewServer:
    """A background HTTP server streaming whatever `update` was last handed."""

    def __init__(self, port, quality=80):
        self._latest = _Latest()
        self._pending = _Pending()
        self._quality = int(quality)
        self._server = _Server(("0.0.0.0", int(port)), self._latest, self._pending)
        self._thread = threading.Thread(
            target=self._server.serve_forever, daemon=True
        )
        self._thread.start()

    def update(self, frame):
        ok, buf = cv2.imencode(
            ".jpg", frame, [cv2.IMWRITE_JPEG_QUALITY, self._quality]
        )
        if ok:
            self._latest.put(buf.tobytes())

    def take_calibration_press(self):
        """True once per unconsumed `c` press from the browser."""
        return self._pending.take()

    def close(self):
        self._server.shutdown()
        self._server.server_close()


def _text(img, pos, text, color, scale=1.4):
    """A label with a dark backing, legible over both hand and background."""
    cv2.putText(img, text, pos, _FONT, scale, _BLACK, 4, cv2.LINE_AA)
    cv2.putText(img, text, pos, _FONT, scale, color, 1, cv2.LINE_AA)


def render(img, detector, detected, main, trigger, confirmer, last_published,
           config, calibration=None):
    """Return a mirrored, annotated copy of `img` for the preview stream."""
    img = detector.draw(img)
    # Flip first (a front camera mirrors), then draw labels so text reads forwards.
    img = cv2.flip(img, 1)
    h, w = img.shape[0], img.shape[1]

    for hand in detected:
        # Centroids are normalized by frame height on both axes; scale back to
        # pixels, then mirror x to match the flipped frame.
        cx, cy = hand.centroid
        px, py = int(w - cx * h), int(cy * h)
        if hand is main:
            color, tag = _GREEN, "MAIN "
        elif hand is trigger:
            color, tag = _CYAN, "GATE "
        elif hand.span >= config.min_palm_span:
            color, tag = _CYAN, ""
        else:
            color, tag = _GREY, ""
        cv2.circle(img, (px, py), 10, color, 2)
        _text(img, (px + 14, py), f"{tag}{hand.key or '-'}  {hand.span:.2f}", color)

    _hud(img, config, confirmer, last_published, trigger)
    if calibration is not None and calibration.status:
        _calibration_banner(img, calibration)
    return img


def _calibration_banner(img, calibration):
    """A bar across the bottom with the current capture instruction."""
    h, w = img.shape[0], img.shape[1]
    color = _GREEN if calibration.active else _CYAN
    cv2.rectangle(img, (0, h - 34), (w, h), _BLACK, -1)
    _text(img, (12, h - 12), calibration.status, color, 1.4)


def _hud(img, config, confirmer, last_published, trigger):
    """The top-left status panel: confirmed pose, dwell, publish, gate."""
    x, y = 12, 26
    _text(img, (x, y), f"latched: {confirmer.latched or '-'}", _WHITE, 1.6)
    _text(img, (x, y + 26), f"published: {last_published or '-'}", _WHITE, 1.6)

    pending = confirmer.candidate
    frac = confirmer.dwell_fraction()
    bar_y = y + 44
    _text(img, (x, bar_y + 12), f"holding: {pending or '-'}", _WHITE, 1.4)
    bx, bw = x + 150, 120
    cv2.rectangle(img, (bx, bar_y), (bx + bw, bar_y + 12), _WHITE, 1)
    if pending is not None and frac > 0:
        cv2.rectangle(
            img, (bx, bar_y), (bx + int(bw * frac), bar_y + 12), _GREEN, -1
        )

    if config.trigger_pose:
        state = "OPEN" if trigger is not None else "CLOSED"
        color = _GREEN if trigger is not None else _GREY
        _text(img, (x, y + 84), f"gate ({config.trigger_pose}): {state}", color, 1.6)
