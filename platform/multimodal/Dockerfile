# syntax=docker/dockerfile:1

# The Multimodal component. Runs headless by default; the same image serves the
# opt-in browser preview (an MJPEG stream over HTTP) under `--debug` — no display
# needed, just a published port (see docker-compose.yml).
ARG PYTHON_VERSION=3.11
FROM python:${PYTHON_VERSION}-slim

ENV PYTHONDONTWRITEBYTECODE=1
ENV PYTHONUNBUFFERED=1

WORKDIR /app

# OpenCV's runtime libraries: GL and GLib are needed even headless (on import).
# The X11 window libs are gone — the preview is a browser MJPEG stream now, not a
# native window, so nothing here opens one.
RUN apt-get update && apt-get install -y --no-install-recommends \
    libgl1 \
    libglib2.0-0 \
    && apt-get clean \
    && rm -rf /var/lib/apt/lists/*

# Manifest before source, so an offline source edit never re-triggers a
# download (docs/guides/pipeline.md, "the online warm-up").
#
# The cache mount is what makes the offline guarantee hold when this layer *is*
# invalidated — editing requirements.txt then rebuilds from the warmed pip
# cache rather than from PyPI. `--no-cache-dir` would switch that cache off
# again, which is the pairing this originally shipped with.
COPY requirements.txt .
RUN --mount=type=cache,target=/root/.cache/pip \
    python -m pip install -r requirements.txt

COPY config.yaml .
COPY handpose ./handpose

# The camera device is passed in from the host; the container needs the video
# group to read it. Run as root is avoided, and the gid is overridable because
# it differs across distributions.
ARG VIDEO_GID=44
RUN groupadd -g ${VIDEO_GID} -o video-host \
    && useradd -m -u 10001 -G video-host recognizer \
    && chown -R recognizer /app
USER recognizer

# The --debug browser preview; harmless when the service runs headless.
EXPOSE 7861

ENTRYPOINT ["python", "-m", "handpose"]
