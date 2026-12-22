# 7. Deployment

This chapter maps Ginga-NCL's building blocks onto concrete Docker containers, networks, host ports, and continuous-integration (CI) jobs.

Ginga-NCL ships with two Docker Compose topologies matching its two **Operating contexts** ([3. Context](03-context.md)):

- **Standalone mode** (`docker-compose.yml`) — a self-contained single-host stack for authoring applications, running live demos, and executing automated end-to-end verification.
- **Application-oriented Platform (AoP) mode** (`docker-compose.tv30.yml`) — an override that runs this repository's Engine inside the **TV 3.0 testbed** (multisens/TV30), over its `ginga_net` Docker network, in place of the testbed's own `ncl-engine`.

Both topologies build and rebuild completely offline once a single online build has warmed Docker's layer cache ([ADR: offline-compose](../adr/offline-compose.md)).

> **Same images in both Operating contexts:** The `engine` and `player` container images are identical across standalone and AoP modes. Only the MQTT broker URL, the lifecycle (`NCL_LIFECYCLE`), the publisher of `currentApp`/`path`, and the Player's `config.json` change.

---

## Standalone mode

Standalone mode lets a developer run and test any **App bundle** (a self-contained folder of NCL documents, media assets, and Lua scripts) on one machine with only Docker installed. Start it with `make up` (optionally `APP=<name>`, `CAMERA=1`, or `CAMERA=debug`) and stop it with `make down`.

When the stack starts, the **Launcher** (`ncl-launch`) stands in for the TV 3.0 AoP: it clears any stale retained `currentApp` from a previous session and then publishes the configured `APP` (default `demo`) as the **Active app** (the single App bundle currently running for the service), so every startup begins cleanly from frame zero.

![Standalone mode — Docker Compose deployment](diagrams/deployment-standalone.svg)

### Services

Every host port below can be overridden in `.env` (for example `PLAYER_HTTP_PORT`, `BROKER_MQTT_PORT`, `LAUNCHER_HTTP_PORT`).

| Container | Role in the system | Image | Default ports |
|---|---|---|---|
| **`broker`** (`ncl4-broker`) | MQTT bus carrying all **Wire contract** topics between participants. | `eclipse-mosquitto` | `:7856` (TCP), `:7857` (WS) |
| **`engine`** (`ncl4-engine`) | Parses the Active app and runs NCL 4.0 semantics, timers, live edits, and NCLua scripts. | Go 1.25 static (`FROM scratch`) | `127.0.0.1:7859` → `:6060` (`pprof`) |
| **`launcher`** (`ncl4-launcher`) | Standalone AoP and Private Base Manager stand-in; serves App bundles and publishes Active app & edits. | Go 1.25 static (`FROM scratch`) | `:7858` (HTTP) |
| **`player`** (`ncl4-player`) | Serves the static **Player** page (`index.html`, `debug.html`) rendering the **Base device** (the TV screen, A.3.4). | Node 22 build → `nginx:alpine` | `:7855` → `:80` (HTTP) |
| **`multimodal`** / **`multimodal-debug`** *(opt-in)* | **Multimodal component** (standing in for Common Core Interaction Modules) publishing hand-pose **Recognitions** (A.3.18). | Python 3.11-slim (`ncl4-multimodal`) | `:7861` (MJPEG preview, debug only) |

### Key deployment wiring

- **Broker burst tuning (`platform/broker/mosquitto.conf`):** Sets `set_tcp_nodelay true` (avoids ~40 ms Nagle + delayed-ACK stalls on bursts) and `max_queued_messages 0` (Mosquitto's default of `1000` silently drops QoS 1 messages during large app-open bursts).
- **Display hold and Metrics on the Engine:** Standalone sets `NCL_LIFECYCLE=dynamic` (follows `currentApp`/`path`), `NCL_PLAYER=expected` (**Display hold** pauses `<body>` startup until a Player publishes its retained **Display record**; [ADR: main-player-timing](../adr/main-player-timing.md)), and `NCL_METRICS=1` (publishes per-**Reaction** **Metrics** on `aop/{service}/metrics` and enables local-only `/debug/pprof`).
- **Browser-side bundle URL rewriting (`bundle_origin`):** The Launcher writes `ENGINE_BASE_URL=http://launcher:7858/apps` into `path` so the Engine can fetch bundles over the Compose network. Because the host browser cannot resolve `launcher`, `player/config/standalone.json` sets `"bundle_origin": "http://localhost:7858"` so the Player rewrites the origin before loading media.
- **Opt-in camera profiles (`CAMERA=1` / `CAMERA=debug`):** Both `multimodal` (headless) and `multimodal-debug` (browser MJPEG preview on `:7861` with live source mounts) share one image behind opt-in Compose profiles so normal `make up` runs never grab the host camera. Both receive only `BROKER_URL` and `SERVICE_ID` (never the Active app, matching per-service camera consent).

<details>
<summary>Per-service configuration reference (environment variables, mounts, and overrides)</summary>

**`broker`** (`platform/broker/mosquitto.conf`)
- Mounted read-only at `/mosquitto/config/mosquitto.conf`.
- `allow_anonymous true`, `set_tcp_nodelay true`, `max_queued_messages 0`, listeners on `7856` (MQTT) and `7857` (WebSockets).

**`engine`** (`engine/Dockerfile`)
- `BROKER_URL`: `tcp://broker:7856`
- `SERVICE_ID`: defaults to `tv-service-01`
- `NCL_LIFECYCLE`: `dynamic` (subscribes to `currentApp`/`path`); `tv30` follows the running application of the TV 3.0 testbed instead (its `graphics-application` notice, then `session:current-app` in Redis) and publishes `currentApp`/`path` for the Player; it also keeps the `doc/nodes` inventory of the running application in the Redis hash `app:doc-nodes:{serviceContextId}`, by `appId`, cleared on boot
- `REDIS_URL`: the Redis of the TV 3.0 testbed, required with `NCL_LIFECYCLE=tv30`
- `NCL_PLAYER`: `expected` (holds `<body>` startup until a Display record exists)
- `NCL_METRICS`: `1` (publishes Metrics and exposes `/debug/pprof` on `:6060`, published locally on `127.0.0.1:7859`)
- `NCL_LOG_LEVEL`: defaults to `warn` (`debug`, `info`, `warn`, `error`)
- `NCL_SCRIPT_DEADLINE_MS`: synchronous NCLua property assessment deadline (default `500` ms)

**`launcher`** (`platform/launcher/Dockerfile`)
- Runs `ncl-launch serve` listening on `:7858`.
- `BROKER_URL`: `tcp://broker:7856`, `SERVICE_ID`: defaults to `tv-service-01`, `APP`: defaults to `demo`.
- `ENGINE_BASE_URL`: `http://launcher:7858/apps` (written into retained `path`).
- Mounts `./ncl-applications:/apps:ro` and `./e2e/bundles:/e2e-apps:ro` (`ncl-applications/` takes precedence on name collisions).

**`player`** (`player/Dockerfile`)
- Mounts `./player/config/standalone.json:/usr/share/nginx/html/config.json:ro` (`{"bundle_origin": "http://localhost:7858"}`).
- Because `broker_ws_url` and `service_id` are omitted in `standalone.json`, the Player defaults to `ws://<page-host>:7857` and `tv-service-01`.
- Any key in `config.json` (`service_id`, `app_id`, `broker_ws_url`, `bundle_origin`) can also be overridden via URL query parameters.
- `embedded: true`, read from `config.json` only, makes the Player a layer over a platform's video: it starts without the click overlay and its stage is transparent.

**`multimodal` / `multimodal-debug`** (`platform/multimodal/Dockerfile`)
- Runs as non-root `uid 10001` with host device `${CAMERA_DEVICE:-/dev/video0}` and numeric video group `${CAMERA_GID:-44}` (`44` on Ubuntu/Debian, `39` on Fedora).
- `BROKER_URL`: `tcp://broker:7856`, `SERVICE_ID`: defaults to `tv-service-01`, `DISPLAY`: `""` (prevents OpenCV from attempting an X11 connection).
- `multimodal-debug` adds `--debug`, publishes `:7861` (`MULTIMODAL_PREVIEW_PORT`), mounts `./platform/multimodal/handpose` and `./platform/multimodal/config.yaml` read-only for edit-and-restart iteration, and mounts `./platform/multimodal/calibration` writable for calibration captures.

</details>

---

## AoP mode (TV 3.0 testbed)

In AoP mode, Ginga-NCL runs as the NCL 4.0 presentation engine inside the **TV 3.0 testbed**, which builds the Engine and the Player from this repository and runs them as its own `ncl-engine` and `ncl-player` containers on the Docker network `ginga_net`. The testbed owns the MQTT broker (`mqtt-broker`), Redis, the application lifecycle and the application origins, so this repository's `broker` and `launcher` containers are never started, and its `player` neither: the testbed serves the Player on the origin of the running NCL application, embedded in its graphics layer.

To run this repository's Engine in place of the testbed's, start the testbed, stop its Engine, then attach this one via `docker-compose.tv30.yml`:

```bash
docker compose stop ncl-engine  # from the testbed root
make up TV30=1                  # from this repository: the engine on ginga_net
```

Under the hood, `make` sets `COMPOSE_FILE=docker-compose.yml:docker-compose.tv30.yml`; the override assigns `broker`, `launcher` and `player` to the inactive `standalone` Compose profile, clears `depends_on` on `engine`, and attaches it to `ginga_net`.

![AoP mode — deployment in the TV 3.0 testbed](diagrams/deployment-aop.svg)

### Differences from standalone mode

| Container | What changes in `docker-compose.tv30.yml` |
|---|---|
| **`broker`**, **`launcher`**, **`player`** | Moved to the `standalone` Compose profile and never started; the testbed provides `mqtt-broker`, the application lifecycle, the application origins and the Player. |
| **`engine`** | Joins `ginga_net` with `BROKER_URL=tcp://mqtt-broker:1883`, `NCL_LIFECYCLE=tv30` with `REDIS_URL=redis://redis:6379`, and `HTTP_PROXY=http://aop-cc:8081`, the testbed's object proxy, which serves each application origin by its `Host` (those origins resolve only in the browser). `NCL_METRICS` is off: the testbed's broker refuses topics without a declared schema, and `aop/{service}/metrics` has none. `NCL_PLAYER=expected` remains. |
| **`multimodal`** / **`multimodal-debug`** | Not part of AoP mode: the testbed's broker has no schema for the `multimodal` topics. |

---

## Offline builds & layer caching

Demos travel to venues without reliable internet, so the entire stack must build, run, and **rebuild after source edits** without network access ([ADR: offline-compose](../adr/offline-compose.md)). Each Dockerfile enforces this without vendoring `vendor/` or `node_modules/` into Git:

- **Manifest before source:** `engine/Dockerfile` and `platform/launcher/Dockerfile` copy `go.mod` / `go.sum` and run `go mod download` before copying Go sources; `player/Dockerfile` copies `package.json` / `package-lock.json` and runs `npm ci` before copying `src/`; `platform/multimodal/Dockerfile` copies `requirements.txt` and installs with a BuildKit cache mount (`--mount=type=cache,target=/root/.cache/pip`) before copying `handpose/`.
- **Minimal runtime images:** Both Go binaries compile statically (`CGO_ENABLED=0`) into `FROM scratch`, and the Player copies only its built static files into `nginx:alpine`. One online build warms the Docker layer cache; subsequent source edits rebuild offline from those cached layers.

---

## Verification & CI pipeline

Verification splits into fast offline checks (no containers, no browser) and live-stack **Scenarios** (automated end-to-end checks that drive a real App bundle through Launcher, broker, Engine, and headless Chrome and record a single-clock **Timeline**):

- **Stack lifecycle (`scripts/stack`):** `make up` runs `scripts/stack up`, which starts the Compose stack detached and waits up to 60 s until the Player (`:7855`) and Launcher (`:7858/apps.json`) it started answer; the e2e harness runs `scripts/stack up --build`, so a Scenario always runs the current code. `make down` runs `scripts/stack down`, which stops every service in every profile.
- **Tool containers:** Everything that builds, checks or generates runs in a container, so a clone needs only `git`, Docker and `make`; only `make e2e` runs on the host, with Node and Chrome. `scripts/in-container dev|tools` runs a command as the host user with the repository mounted at its host path. The `dev` image (`scripts/containers/dev`: Go 1.25, Node 24, d2) runs `make check`, `scripts/docs-gen`, `scripts/parse`, `scripts/bench` and the harness's `ncl-paths`, with the Go caches in the `go-cache` volume; the `tools` image (ffmpeg and fonts) runs `make media`. The `docs` service (nginx with Docsify baked in) serves `docs/` on `:7860`, and `multimodal-test` runs the recognizer's unit tests with no camera.
- **Fast local guardrail (`make check`):** Runs in the `dev` container; also run by `.githooks/pre-commit`. Checks Go formatting (`gofmt`), `go vet`, unit tests, uncached import-allowlist and doc-generator tests (`go test -count=1 ./structure`), and uncached **Conformance cases** (`go test -count=1 ./conformance` — norm behaviour tests run directly against the Kernel without broker or Player) in `engine/`; Player unit tests and bundle build (`npm test`, `npm run build`); Launcher formatting, `go vet`, and tests; Scenario schema validation without starting the stack (`scripts/e2e --check`); and harness unit tests (`e2e/`).
- **GitHub Actions CI:**
  1. **`check` job** (`.github/workflows/check.yml`, *every push and pull request*): Runs `make -s check`, the same containerised guardrail as a local run.
  2. **`scenarios` job** (`.github/workflows/check.yml`, *pull requests and pushes to `main`*): Installs `fonts-noto-core` (the device's resident font for deterministic text/canvas layout), runs the full `scripts/e2e` suite in headless Chrome against the live Compose stack, and uploads `e2e/runs/latest/` (Timelines and failure artifacts) as `scenario-run`.
  3. **`paced` job** (`.github/workflows/paced.yml`, *pull requests marked ready for review, plus manual `workflow_dispatch`*): Installs `fonts-noto-core` and runs `scripts/e2e --pace normal -s 'tv-*'` — normal-paced Scenarios for the Integration bundles whose documents time themselves with anchors and delays — uploading `e2e/runs/latest/` as `paced-run`.
- **Benchmarks (`scripts/bench`):** Diagnostic-only Kernel performance runs executed on demand and never part of `make check` or CI ([Measurement](measurement.md)).
