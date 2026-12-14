"""Entry point: `python -m handpose`."""

from .config import resolve
from .service import run


def main():
    run(resolve())


if __name__ == "__main__":
    main()
