# The rare jobs: e2e/generate-media, with ffmpeg and fonts fixed by the image.
FROM debian:trixie-slim

RUN apt-get update && apt-get install -y --no-install-recommends ffmpeg fontconfig fonts-dejavu-core \
	&& rm -rf /var/lib/apt/lists/*

ENV HOME=/tmp NCL4_CONTAINER=tools
