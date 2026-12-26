"""Reflow the Release Please insertion, preserving the base changelog verbatim."""

import subprocess
import sys
from pathlib import Path


def format_release(base: Path, changelog: Path) -> None:
    header = b"# Changelog\n\n"
    previous = base.read_bytes()
    generated = changelog.read_bytes()
    if not previous.startswith(header) or not generated.startswith(header):
        raise ValueError("Unexpected changelog header")
    history = previous[len(header):]
    if not history or not generated.endswith(history):
        raise ValueError("Generated changelog does not preserve the previous releases")
    insertion = generated[len(header):-len(history)]
    if not insertion:
        return
    result = subprocess.run(
        ["rumdl", "fmt", "--stdin", "--enable", "MD013", "--config", "MD013.reflow = true"],
        input=header + insertion,
        stdout=subprocess.PIPE,
        check=True,
    )
    changelog.write_bytes(result.stdout + history)


if __name__ == "__main__":
    format_release(Path(sys.argv[1]), Path(sys.argv[2]))
