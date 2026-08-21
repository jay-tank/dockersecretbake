# greetctl

A tiny example CLI, used only as a fixture for helpdrift's integration tests.
This copy of the README has a deliberately stale usage block: it still
documents a `--shout` flag that was renamed to `--loud` in the real code, and
is missing the `--times` flag entirely.

## Installation

```bash
pip install greetctl
```

## Usage

```
usage: greetctl [-h] [--shout] [name]

Greet someone, loudly or quietly.

positional arguments:
  name           who to greet

options:
  -h, --help     show this help message and exit
  --shout        shout the greeting in capitals
```
