# Docker pipeline

How to build, run, and modify the NCL-TV30 stack. The whole system runs as
Docker Compose services — no pm2, no host Go, Node or Python toolchain required
to run it. Three services are always on; a fourth, the Multimodal component, is
opt-in.

- **`broker`** — Eclipse Mosquitto, the only channel between the engine and the
  player. It speaks MQTT to the engine and WebSockets to the browser.
- **`engine`** — the compiled Go Engine. It reads the Active app's document
  from the mounted bundle and drives the presentation over the broker alone; it
  serves no HTTP.
- **`player`** — the browser-facing HTTP tier. It serves the player app, the
  Active bundle's media, and the `/config.json` the player boots from. It never
  talks to the engine; the browser-side player reaches the broker's WebSocket
  directly.
- **`multimodal`** — the Multimodal component: a Python recognizer that watches a
  camera and publishes hand-pose recognitions on the wire's multimodal branch.
  **Opt-in** — it is not in the
  default `up` set, because a service that grabs the camera on every
  `docker compose up` is unwelcome when you are only working on the engine. It
  renders nothing and knows nothing about the running document.

The Active app and the wire-contract identifiers come from one shared `.env`, so
the engine and player cannot disagree about which app is live.

## Prerequisites

- Docker Engine with the Compose plugin (`docker compose version`).
- Network access **once**, for the first build (see [Warm-up](#the-online-warm-up-and-offline-guarantee)).

Nothing else. Go and Node run only inside build stages; you do not install them
to run the stack.

## Build

```bash
docker compose build
```

This produces four images from cached layers:

- **engine** — a multi-stage Go build (`engine/Dockerfile`) compiling a
  static binary onto `scratch`.
- **player** — a two-stage build (`player/Dockerfile`): esbuild bundles the
  player app, and stock nginx serves the static page with the mounted
  `player/config/standalone.json` as its `config.json`.
- **launcher** — `ncl-launch serve` (`platform/launcher/Dockerfile`), a static Go binary on
  `scratch`: it hosts the App bundles over HTTP, for the engine and for the player's
  media, and publishes which app is current.

## Run

```bash
docker compose up          # add -d to detach
```

Then open the player at **http://localhost:7855/** (or `http://<this-host>:7855/`
from a LAN device — a TV, tablet, or second laptop). The browser player derives
the broker host from where the page loaded (issue #24). Media come from the app's
`path`, whose host the browser reaches through `bundle_origin`, `http://localhost:7858`
in `standalone.json`; a LAN device adds `?bundle_origin=http://<this-host>:7858`.
The Noto Sans font must be installed where the browser runs: it is the device's
resident font, and the Player ships none.

`/` is the **barebones** shell — a full-screen stage, what ships to a TV. For the
instrumented view (broker monitor, scene inspector, event tap)
open **http://localhost:7855/debug.html**. Both shells run the *same* player core on
the same stage; the debug view is the real app playing, with tooling
around it.

Stop with `Ctrl-C`, or `docker compose down` if detached.

The published host ports come from `.env` (`PLAYER_HTTP_PORT`, `LAUNCHER_HTTP_PORT`,
`BROKER_MQTT_PORT`, `BROKER_WS_PORT`, `ENGINE_DEBUG_PORT`); the container-side listeners are fixed. Change a host port
there if it collides with something already running.

## Run the Multimodal component (hand pose)

The recognizer is an opt-in profile, so it starts only when you ask for it:

```bash
docker compose --profile multimodal up          # headless
docker compose --profile multimodal-debug up    # plus the OpenCV preview window
```

To have it come up with every `docker compose up`, set `COMPOSE_PROFILES` in
`.env` instead of passing `--profile`.

The two profiles are the same image and the same camera; `multimodal-debug` adds
`--debug`, an X11 socket mount and `DISPLAY`, and draws the landmark skeleton,
the selected main hand and its palm span. The preview is a developer affordance
only — the service is headless by default and never needs a display. On a Linux
host `xhost +local:` may be needed once per session for the container to reach
your X server.

It publishes on
`aop/{SERVICE_ID}/multimodal/handPoseRecognitionEvent/eventNotification`, one
message per confirmed pose, payload `{"transition": "starts", "key": "OPEN_PALM"}`,
never retained. Watch
it without the engine:

```bash
docker compose exec broker mosquitto_sub -p 7856 -t 'aop/#' -v
```

**No camera is not a crash.** If the device is missing, in use, or not passed
into the container, the service logs what is wrong and retries every few seconds,
so a camera plugged in late still works and the container never crash-loops.

### Tuning it for the room

Everything is configurable, in `platform/multimodal/config.yaml` or as a CLI flag of the
same name — no rebuild, no code change:

| Knob                 | Default | What it does                                             |
| -------------------- | ------- | -------------------------------------------------------- |
| `dwell`              | `0.5`   | Seconds a pose must be held continuously to be confirmed. |
| `cooldown`           | `0.25`  | Floor on the gap between publishes.                       |
| `min_palm_span`      | `0.10`  | Size floor: how close a hand must be to count at all.     |
| `challenger_margin`  | `1.20`  | How much bigger a rival hand must be to take over.        |
| `lost_frames`        | `8`     | Frames the main hand may vanish before the role is freed. |
| `same_hand_radius`   | `0.25`  | How far the main hand may move between frames and still be recognized as itself, as a fraction of frame height. |
| `max_hands`          | `4`     | How many hands MediaPipe detects before *we* choose one.  |
| `trigger_pose`       | *(off)* | Optional two-handed intent gate.                          |

`min_palm_span` is the one to reach for in a crowded room: raise it and only a
hand close to the camera is heard.

```bash
docker compose --profile multimodal run --rm multimodal --min-palm-span 0.15 --dwell 0.8
```

## The hand-pose demo end-to-end

The `handpose` bundle is the multimodal destination: a webcam sees a pose and the
running document pauses or resumes, with no keyboard. It is the `demo` bundle plus
the pose paths; `demo` stays as the selection-only comparison. Bring up the stack
**with the recognizer** and make `handpose` the Active app:

```bash
APP=handpose docker compose --profile multimodal up --build
```

Open the player at **http://localhost:7855/**, then at the camera:

- **OPEN_PALM** (open hand, all five fingers) pauses the video.
- **THUMBS_UP** resumes it.
- **POINTING_UP** (index finger up) toggles the bottom-right pose legend.

Hold each pose still for ~0.5 s (the `dwell`); the pause/play button top-left
follows the video's own state, so it flips whichever input caused the change. If
the room is busy, raise `min_palm_span` so only the nearest hand is heard (see
[Tuning it for the room](#tuning-it-for-the-room)).

**Camera prerequisite and fallback.** The demo needs a camera passed into the
Multimodal component (`CAMERA_DEVICE`, default `/dev/video0`). If no camera is
present, the recognizer just retries and publishes nothing — so the demo falls
back to the **keyboard**: the focused top-left button pauses/resumes on ENTER,
exactly as the `demo` bundle does. Both input paths converge on the same video,
so the button reflects the result either way.

## Configure: the shared `.env`

`.env` at the repo root is the single source of truth for both the engine and the
player:

| Variable           | Default          | Meaning                                        |
| ------------------ | ---------------- | ---------------------------------------------- |
| `APP`              | `demo`           | The app the Launcher launches at start: a bundle directory under `ncl-applications/` or `e2e/bundles/`. |
| `SERVICE_ID`       | `tv-service-01`  | Wire-contract service identifier. The player's static page cannot read `.env`: open it with `?service_id=` to match. |
| `PLAYER_HTTP_PORT` | `7855`           | Host port the player is published on.          |
| `LAUNCHER_HTTP_PORT`| `7858`          | Host port of the Launcher's page and the bundles it hosts; change `bundle_origin` with it. |
| `BROKER_MQTT_PORT` | `7856`           | Host port for the broker's MQTT listener.      |
| `BROKER_WS_PORT`   | `7857`           | Host port for the broker's WebSocket listener. |
| `ENGINE_DEBUG_PORT`| `7859`           | Host port of the Engine's `/debug/pprof/trace` endpoint, served only with `NCL_METRICS=1`. |
| `COMPOSE_PROFILES` | *(empty)*        | Set to `multimodal` or `multimodal-debug` to bring the recognizer up with the stack. |
| `CAMERA_DEVICE`    | `/dev/video0`    | Host camera passed into the Multimodal component. |

The Multimodal component reads only `SERVICE_ID` from here: its
topic branch is service-scoped, because camera permission is granted per service,
so the consent boundary and the topic boundary must coincide.

## Swap the Active app

The Launcher hosts every bundle under `ncl-applications/` and `e2e/bundles/` (an app
in `ncl-applications/` wins a shared name); only which one is live changes. On a
running stack, open its page at **http://localhost:7858/** and press Launch or Clear,
or from `platform/launcher/`:

```bash
go run ./cmd/ncl-launch hello     # any bundle directory that has a main.ncl
go run ./cmd/ncl-launch --clear   # no current app
```

Every launch goes through the Launcher's server (`POST /launch/{app}`, `POST /clear`),
the only publisher of the app's `path` and the `currentApp` launch signal, both
retained. The engine's dynamic lifecycle tears the old document down and starts the
new one while the player resets to a barebones stage and retargets. No container is
recreated and no image is rebuilt. `APP` in `.env` is the app the Launcher launches
when it starts, always from the beginning: it clears `currentApp` first, as a retained
`currentApp` may already name the app. `APP=<app> docker compose up --build` therefore
starts a different app at once; for the same app, add `--force-recreate launcher`. In a real TV3.0 deployment the AoP owns `currentApp`/`path`, and the
Launcher stays down.

## Modify a component

### The engine (Go)

Edit under `engine/`, then rebuild and restart just the engine:

```bash
docker compose up -d --build engine
```

The `go mod download` layer is cached until `go.mod`/`go.sum` change, so an
offline source edit only recompiles.

### The player app (JS)

Edit under `player/src/`, then rebuild and restart just the player:

```bash
docker compose up -d --build player
```

esbuild re-bundles inside the image; the `npm ci` layer is cached until
`package.json`/`package-lock.json` change.

### The Multimodal component (Python)

Edit under `platform/multimodal/`, then rebuild and restart it:

```bash
docker compose --profile multimodal up -d --build multimodal
```

Its logic is unit-tested without a camera or a MediaPipe import — pose table,
main-hand selection, dwell, and the wire strings:

```bash
make multimodal-test
```

### An app bundle (NCL + media)

Edit files under `ncl-applications/<app>/`. The tree is mounted read-only, so
**no rebuild is needed** — restart the app containers to reload the document:

```bash
docker compose restart engine player
```

Validate an NCL document before running it (no broker needed):

```bash
cd engine
go run cmd/ncl-parse/main.go ../ncl-applications/<app>/main.ncl
```

## The online warm-up and offline guarantee

The first `docker compose build` needs network: it pulls the base images
(`golang`, `node`, `eclipse-mosquitto`, `python`) and downloads Go modules, npm
packages, the Multimodal component's Debian runtime libraries and its Python
wheels. These land in early, content-addressed layers.

The Multimodal component is behind a profile, so its share of the warm-up only
happens if you ask for it. Warm it at the same time as the rest:

```bash
docker compose --profile multimodal build
```

Its wheels are large — MediaPipe and OpenCV are most of the image — so this is
the one to do deliberately while you still have a network, rather than
discovering it on the day of the demo.

After that one-time warm-up, the stack runs and rebuilds **fully offline**:

- `docker compose up` needs no network — the images are built and every bundle
  is already mounted from disk.
- Rebuilding after a source edit reuses the cached dependency layers and only
  re-bundles or recompiles; the manifests (`go.mod`/`go.sum`, `package*.json`,
  `platform/multimodal/requirements.txt`) are copied before source precisely so editing
  code never re-triggers a download.
- Editing a manifest is the one case that *does* invalidate a dependency layer.
  For Python that is survivable offline anyway: the pip layer mounts a build
  cache (`/root/.cache/pip`), so a warmed wheel is reused rather than
  re-fetched. `--no-cache-dir` must not be added back — it switches that cache
  off, which is exactly the guarantee this section makes.
- `mediapipe` is pinned `>= 0.10.14, < 0.10.30` (see `platform/multimodal/requirements.txt`):
  1.0.0 removed the legacy `solutions` API the service uses, and the Tasks API
  that replaces it needs a model blob downloaded at *runtime*, which the offline
  guarantee would not survive.

To verify the offline guarantee, build once online, then disconnect the network
and run `docker compose up` — a demo plays with no outbound request.
