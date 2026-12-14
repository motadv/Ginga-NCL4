# The everyday toolchain: make check, scripts/docs-gen, scripts/parse, scripts/bench and the e2e harness's ncl-paths.
FROM node:24-bookworm-slim AS node

FROM golang:1.25-bookworm
ARG D2_VERSION=0.10.1
ARG TARGETARCH

COPY --from=node /usr/local/bin/node /usr/local/bin/node
COPY --from=node /usr/local/lib/node_modules/npm /usr/local/lib/node_modules/npm
RUN ln -s ../lib/node_modules/npm/bin/npm-cli.js /usr/local/bin/npm \
	&& ln -s ../lib/node_modules/npm/bin/npx-cli.js /usr/local/bin/npx

RUN curl -fsSL "https://github.com/d2lang/d2/releases/download/v${D2_VERSION}/d2-v${D2_VERSION}-linux-${TARGETARCH}.tar.gz" \
	| tar -xz -C /usr/local/bin --strip-components=2 "d2-v${D2_VERSION}/bin/d2"

# Whichever host user runs the image owns what it writes, so a fresh cache volume must be writable by any user.
RUN mkdir -p /cache && chmod 1777 /cache
ENV GOMODCACHE=/cache/go/mod GOCACHE=/cache/go/build npm_config_cache=/cache/npm npm_config_update_notifier=false \
	HOME=/tmp GOTOOLCHAIN=local NCL4_CONTAINER=dev
