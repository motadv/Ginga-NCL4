# platform

Local stand-ins for the TV 3.0 receiver platform that Ginga-NCL runs inside. In AoP mode the real platform provides each of them, and the Engine and Player run unchanged ([3. Context](../docs/architecture/03-context.md)).

| Directory | Stands in for |
|---|---|
| [`broker/`](broker/README.md) | The platform's MQTT broker |
| `launcher/` | The AoP services and Private Base Manager: hosts App bundles and announces the Active app ([5. Building Blocks](../docs/architecture/05-building-blocks.md)) |
| `multimodal/` | The Common Core's Interaction Modules: publishes Recognitions ([hand poses](../docs/guides/hand-poses.md)) |
