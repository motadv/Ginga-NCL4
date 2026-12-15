.DEFAULT_GOAL := help
.PHONY: help build up down logs status app check e2e e2e-tv docs media multimodal-test

# A fresh clone's setup, on the first make run: its own .env, and the repo's git hooks.
$(shell [ -f .env ] || { cp .env.example .env && echo 'make: created .env from .env.example' >&2; })
$(shell [ "$$(git config core.hooksPath)" = .githooks ] || { git config core.hooksPath .githooks && echo 'make: enabled the git hooks in .githooks' >&2; })

ifdef TV30
export COMPOSE_FILE := docker-compose.tv30.yml
endif
ifeq ($(CAMERA),debug)
export COMPOSE_PROFILES := multimodal-debug
else ifdef CAMERA
export COMPOSE_PROFILES := multimodal
endif
# TV 3.0 runs the Engine alone on the platform's broker; the Player and the camera are asked for.
UP_SVCS := $(if $(TV30),engine $(if $(PLAYER),player) $(if $(CAMERA),$(COMPOSE_PROFILES)))
E2E_ARGS := $(if $(WATCH),-w) $(if $(PACE),--pace $(PACE)) $(if $(ONLY),-s $(ONLY)) $(if $(ALL),--all) $(if $(JOBS),-j $(JOBS))

help: ## List the targets
	@awk 'BEGIN { FS = ":.*## " } /^[a-z0-9-]+:.*## / { printf "  make %-17s %s\n", $$1, $$2 }' $(MAKEFILE_LIST)
	@printf '%s\n' '' \
		'Scripts: scripts/parse <file.ncl>, scripts/bench, scripts/docs-gen (docs/guides/commands.md)' \
		"Clean up images and caches: docker compose --profile '*' down --rmi local -v"

build: ## Build the stack's images; the running stack is untouched (TV30=1)
	docker compose build $(UP_SVCS)

up: ## Start the stack and wait until it answers (APP=demo, CAMERA=1|debug, TV30=1, PLAYER=1)
	scripts/stack up $(UP_SVCS)

down: ## Stop everything: the stack, the camera, the docs (TV30=1)
	scripts/stack down

logs: ## Follow the stack's logs (SVC=engine for one service)
	docker compose logs -f $(SVC)

status: ## List the running containers
	docker compose ps

app: ## Switch the running stack to an app (APP=<name>)
	@test -n "$(APP)" || { echo 'make app: name the app, e.g. make app APP=demo' >&2; exit 2; }
	docker compose exec launcher /ncl-launch $(APP)

check: ## Run the guardrail: Go, Player, Launcher, Conformance, Scenario files
	scripts/check

e2e: ## Rebuild the stack and run the Scenarios in Chrome (WATCH=1, ONLY=<id>, ALL=1, PACE=normal, JOBS=<n>)
	scripts/e2e $(E2E_ARGS)

e2e-tv: ## Rebuild the stack and run the tv-* Scenarios in Chrome (WATCH=1, PACE=normal)
	scripts/e2e -s 'tv-*' $(if $(WATCH),-w) $(if $(PACE),--pace $(PACE))

docs: ## Serve the docs at http://localhost:7860/
	docker compose up -d docs
	@echo "Docs at http://localhost:$$(docker compose port docs 80 | cut -d: -f2)/"

media: ## Regenerate the e2e test media in e2e/bundles/media
	e2e/generate-media

multimodal-test: ## Run the camera recognizer's unit tests
	docker compose run --rm multimodal-test
