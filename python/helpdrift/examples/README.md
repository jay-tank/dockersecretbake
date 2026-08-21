# greetctl

A tiny example CLI, used only as a fixture for helpdrift's integration tests.

## Installation

```bash
pip install greetctl
```

## Usage

```
usage: greetctl [-h] [--loud] [--times TIMES] [name]

Greet someone, loudly or quietly.

positional arguments:
  name           who to greet

options:
  -h, --help     show this help message and exit
  --loud         shout the greeting in capitals
  --times TIMES  how many times to repeat the greeting
```

Run `helpdrift check --cmd "python3 greetctl.py --help" --readme README.md`
from this directory to see it match. Edit the `--times` line above (or the
script) to see helpdrift flag the drift with HD001.
