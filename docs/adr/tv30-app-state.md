# The Engine and the Player follow the TV 3.0 stack's app-state topics, and the Launcher stands in for AoP when standalone

## Context

TV 3.0 broadcasts applications and lets the viewer switch between them at runtime. The Engine and the Player must follow the service, not bind one app at boot.

## Decision

They reuse the topics the TV 3.0 stack already has and add no launch channel of their own: `aop/<sid>/currentApp` names the active app, and `aop/<sid>/<appId>/path` says where to fetch its App bundle. AoP produces them and CCWS consumes them. The Engine fetches the bundle over HTTP, and the Player resolves media against the same `path`, so both show one bundle. A cleared `currentApp` tears the document down, and a different app replaces it in-process.

Standalone, the **Launcher** is the AoP's stand-in: it hosts the App bundles and is the only publisher of the retained `path` and `currentApp`. Every launch goes through it.

Multimodal recognitions are scoped to the service, not the app (`aop/<sid>/multimodal/…`), because camera and microphone consent is granted per service. They are never retained, so a gesture made before a document loads is never delivered to it.

## Options

- An Engine-specific launch topic. Rejected: it duplicates app state the middleware owns, and the two could disagree.
- A bundle host inside the Player. Rejected: the Player is a static page, and the Launcher serves the Engine too ([Choose the Player service's place](https://github.com/motadv/NCL4/issues/459)).

## Consequences

The Engine and the Player depend on the stack's topic names, so a change on the TV 3.0 side reaches them. The Launcher is the only part that knows how an app is chosen.
