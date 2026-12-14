"""Configuration: file, then environment, then CLI. Nothing hard-coded.

Wire identity (`SERVICE_ID`, broker URL) comes from the environment and the
shared root `.env`; recognizer knobs come from `config.yaml`. Every
value is overridable by a CLI argument. `KNOBS` is the only place a knob is
declared — defaults, flags, override map and `Config` attributes all derive
from it.
"""

import argparse
import os

from . import poses


class Knob:
    """One configurable value: where it lives, what it defaults to, its flag."""

    def __init__(self, section, name, default, kind=str, attr=None, help=None):
        self.section = section
        self.name = name
        self.default = default
        self.kind = kind
        self.attr = attr or name  # also argparse's dest for the derived flag
        self.help = help

    @property
    def flag(self):
        return "--" + self.attr.replace("_", "-")


# Prose lives in `config.yaml`; these help strings are one-line `--help` reminders.
KNOBS = (
    Knob("broker", "url", "tcp://localhost:7856", attr="broker_url",
         help="e.g. tcp://broker:7856"),
    Knob("broker", "client_id", "ncl_handpose"),
    Knob("camera", "index", 0, int, attr="camera_index"),
    Knob("camera", "width", 640, int, attr="camera_width"),
    Knob("camera", "height", 480, int, attr="camera_height"),
    Knob("preview", "port", 7861, int, attr="preview_port",
         help="HTTP port for the --debug browser preview (MJPEG)"),
    Knob("recognizer", "dwell", 0.5, float,
         help="seconds a pose must be held continuously"),
    Knob("recognizer", "cooldown", 0.25, float,
         help="minimum seconds between publishes"),
    Knob("recognizer", "min_palm_span", 0.10, float,
         help="size floor: the defence against passers-by"),
    Knob("recognizer", "challenger_margin", 1.20, float,
         help="how much bigger a challenger must be to take the main-hand role"),
    Knob("recognizer", "lost_frames", 8, int,
         help="frames the main hand may be missing before the role is vacated"),
    Knob("recognizer", "same_hand_radius", 0.25, float,
         help="how far the main hand may move between frames and still be itself"),
    Knob("recognizer", "max_hands", 4, int),
    Knob("recognizer", "detection_confidence", 0.75, float),
    Knob("recognizer", "tracking_confidence", 0.5, float),
    Knob("recognizer", "trigger_pose", None,
         help="two-handed intent gate; off by default"),
)


def defaults():
    """The knob table as the nested mapping `config.yaml` mirrors."""
    values = {}
    for knob in KNOBS:
        values.setdefault(knob.section, {})[knob.name] = knob.default
    return values


class Config:
    def __init__(self, values, service_id, debug, quiet):
        for knob in KNOBS:
            setattr(self, knob.attr, values[knob.section][knob.name])
        self.service_id = service_id
        self.debug = debug
        self.quiet = quiet

    def broker_host_port(self):
        """Split `tcp://host:port` into the pair paho wants."""
        url = self.broker_url
        for scheme in ("tcp://", "mqtt://"):
            if url.startswith(scheme):
                url = url[len(scheme) :]
                break
        host, _, port = url.partition(":")
        return host, int(port) if port else 1883


def merge(base, override):
    """Deep-merge, ignoring None so an unset CLI argument overrides nothing."""
    out = {k: dict(v) for k, v in base.items()}
    for section, values in (override or {}).items():
        for key, value in (values or {}).items():
            if value is not None:
                out.setdefault(section, {})[key] = value
    return out


def load_dotenv(path):
    """Read the shared root `.env` — a fallback for running outside Compose.

    Compose already exports these, so its absence is ordinary, not an error.
    """
    values = {}
    try:
        with open(path, "r", encoding="utf-8") as f:
            for line in f:
                line = line.strip()
                if not line or line.startswith("#") or "=" not in line:
                    continue
                key, _, value = line.partition("=")
                values[key.strip()] = value.strip()
    except OSError:
        pass
    return values


def load_yaml(path, required):
    """Read a config file. A path someone asked for (`--config`) fails loudly if
    unreadable, so a typo cannot silently run a differently-configured service.
    """
    try:
        import yaml
    except ImportError:
        if required or os.path.exists(path):
            raise SystemExit(
                f"cannot read {path}: PyYAML is not installed. "
                "Install it (`pip install -r requirements.txt`), or pass every "
                "knob as a CLI flag."
            )
        return {}
    try:
        with open(path, "r", encoding="utf-8") as f:
            return yaml.safe_load(f) or {}
    except OSError as err:
        if required:
            raise SystemExit(f"cannot read config file {path}: {err}")
        return {}
    except yaml.YAMLError as err:
        raise SystemExit(f"{path} is not valid YAML: {err}")


def parser():
    p = argparse.ArgumentParser(
        prog="handpose",
        description="The stack's Multimodal component: publishes hand-pose "
        "recognitions on the wire contract's multimodal branch.",
    )
    p.add_argument("-c", "--config", default=None, help="path to config.yaml")
    p.add_argument("-d", "--debug", action="store_true", help="serve the annotated camera feed at http://localhost:<preview-port>/")
    p.add_argument("-q", "--quiet", action="store_true", help="do not log each publish")
    p.add_argument("--service-id", default=None, help="wire SERVICE_ID (overrides .env)")
    for knob in KNOBS:
        p.add_argument(knob.flag, type=knob.kind, default=None, help=knob.help)
    return p


def cli_overrides(args):
    """The knobs the CLI actually set, in the shape `merge` takes."""
    override = {}
    for knob in KNOBS:
        override.setdefault(knob.section, {})[knob.name] = getattr(args, knob.attr)
    return override


def check_trigger_pose(values):
    """Normalize and validate the trigger gate.

    An unrecognized name here would close the gate permanently and run the
    service mute, so it is a startup error instead.
    """
    key = values["recognizer"]["trigger_pose"]
    if key is None:
        return
    key = str(key).strip().upper()
    if not poses.is_key(key):
        raise SystemExit(
            f"unknown trigger pose {key!r}. It must be one this recognizer can "
            f"detect: {', '.join(sorted(poses.emitted_keys()))}."
        )
    values["recognizer"]["trigger_pose"] = key


def resolve(argv=None, environ=None, root=None):
    """Build a Config from config.yaml, the environment/`.env`, and the CLI."""
    environ = os.environ if environ is None else environ
    here = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
    root = root if root is not None else os.path.dirname(os.path.dirname(here))

    args = parser().parse_args(argv)
    path = args.config or os.path.join(here, "config.yaml")
    values = merge(defaults(), load_yaml(path, required=args.config is not None))
    values = merge(values, cli_overrides(args))
    check_trigger_pose(values)

    dotenv = load_dotenv(os.path.join(root, ".env"))

    def from_env(name):
        return environ.get(name) or dotenv.get(name)

    if args.broker_url is None and from_env("BROKER_URL"):
        values["broker"]["url"] = from_env("BROKER_URL")
    elif args.broker_url is None and from_env("BROKER_MQTT_PORT"):
        # Running from a clone against the published host port.
        values["broker"]["url"] = f"tcp://localhost:{from_env('BROKER_MQTT_PORT')}"

    service_id = args.service_id or from_env("SERVICE_ID")
    if not service_id:
        raise SystemExit(
            "no SERVICE_ID: set it in the shared root .env, in the environment, "
            "or pass --service-id. The recognizer publishes on a service-scoped "
            "topic and must not guess which service it speaks for."
        )

    return Config(values, service_id, args.debug, args.quiet)
