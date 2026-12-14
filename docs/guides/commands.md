# Commands Reference

Everything runs in containers except `make e2e`, which drives the Chrome on your machine. A fresh clone needs only `git`, Docker with Compose v2, and `make`; `make e2e` also needs Node 24 and Google Chrome.

Run `make` with no arguments at any time to see the targets.

---

## Make targets

### `make up` / `make down` — Start and stop the stack

```sh
make up                         # Standalone: broker + engine + player + launcher, detached; waits until it answers
make up APP=cook                # Launch a specific app from ncl-applications/
make up CAMERA=1                # Include the headless hand-pose recognizer
make up CAMERA=debug            # Include hand-pose recognizer + MJPEG preview (:7861)
make up TV30=1                  # Integrated mode: engine only on TV30's ginga_net broker
make up TV30=1 PLAYER=1         # Integrated mode: engine + player
make up TV30=1 CAMERA=1         # Integrated mode: engine + multimodal
make down                       # Stop everything: the stack, the camera, the docs
```

`make up` builds only images that don't exist yet; `make build` rebuilds them. In standalone mode, the Player is served at `http://localhost:7855/` (debug shell: `/debug.html`) and the Launcher at `http://localhost:7858/`.

### `make logs` / `make status` / `make app`

```sh
make logs                       # Follow every service's logs
make logs SVC=engine            # Follow one service
make status                     # List the running containers
make app APP=cook               # Switch the running stack to another app
```

### `make check` — Fast guardrail

Runs in the `dev` container, the same as `.githooks/pre-commit` and CI:
- `engine`: `gofmt`, `go vet`, `go test ./...`, `./structure`, `./conformance`
- `player`: `npm test`, `npm run build`
- `launcher`: `gofmt`, `go vet`, `go test ./...`
- `e2e`: `scripts/e2e --check` and `e2e` unit tests

### `make e2e` — End-to-end scenarios

```sh
make e2e                        # Rebuild the stack, then run all enabled scenarios (fast pace)
make e2e WATCH=1                # Open interactive watch mode in Chrome
make e2e ONLY=tv-poll           # Run a single bundle or scenario id
make e2e PACE=normal ONLY=tv-poll
```

For advanced flags (`--trace`, `--save-baseline`, `--check`, multiple `-s` selectors), invoke `scripts/e2e` directly.

### `make docs` — Local documentation viewer

```sh
make docs                       # Serve docs/ with Docsify at http://localhost:7860/
```

### `make media` / `make multimodal-test`

```sh
make media                      # Rebuild the synthetic E2E MP4/PNG assets with ffmpeg, in the tools container
make multimodal-test            # The hand-pose recognizer's unit tests (no camera needed)
```

### Cleaning up

```sh
docker compose --profile '*' down --rmi local -v   # Remove the stack, its images and the cache volumes
```

---

## Scripts

Each runs in its container when called from the host, in your current directory, so relative paths work. A file outside the repository isn't visible to it.

| Command | What it does |
|---|---|
| `scripts/parse <file.ncl...>` | Validate NCL documents without a broker (`--log-level debug\|info\|warn\|error`) |
| `scripts/e2e [flags]` | Full Playwright/Chrome E2E runner, on the host (`-s`, `-w`, `--pace`, `--check`, `--trace`, `--save-baseline`) |
| `scripts/bench [flags]` | Kernel micro-benchmarks compared against `engine/bench/baseline.txt` (`--shape`, `--save-baseline`) |
| `scripts/docs-gen` | Regenerate `05-building-blocks.md` tables, `docs/ncl-rules.md` and the D2 diagrams (run automatically by pre-commit) |
| `scripts/stack up [--build] [service...] \| down` | The stack lifecycle behind `make up` and `make down` |
| `scripts/in-container dev\|tools <command...>` | Run any command in the `dev` (Go, Node, d2) or `tools` (ffmpeg) container |
| `scripts/in-container dev env GOWORK=off go run scripts/strip-comments/main.go [-n] [files...]` | Strip non-directive comments from Go/JS files |
| `docker compose exec launcher /ncl-launch <app \| --clear \| edit <doc> <file>>` | Control the running Launcher from the terminal |
