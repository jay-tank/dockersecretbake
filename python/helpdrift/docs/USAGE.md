# Usage walkthrough

This walks through checking a real (tiny) project with helpdrift, using the
fixture in this repo's `examples/` directory.

## The example project

`examples/greetctl.py` is a small argparse-based CLI:

```python
parser = argparse.ArgumentParser(prog="greetctl", description="Greet someone, loudly or quietly.")
parser.add_argument("name", nargs="?", default="world", help="who to greet")
parser.add_argument("--loud", action="store_true", help="shout the greeting in capitals")
parser.add_argument("--times", type=int, default=1, help="how many times to repeat the greeting")
```

Its `--help` output is:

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

`examples/README.md` documents that exact text under a `## Usage` heading.

## Checking a match

```bash
cd examples
helpdrift check --cmd "python3 greetctl.py --help" --readme README.md
```

```
helpdrift: OK -- `python3 greetctl.py --help` --help output matches README.md
```

Exit code is `0`.

## Checking a drifted README

`examples/README_drifted.md` documents a stale `--shout` flag (renamed to
`--loud` in the real code) and is missing `--times` entirely:

```bash
helpdrift check --cmd "python3 greetctl.py --help" --readme README_drifted.md
```

```
HD001 [blocker] `python3 greetctl.py --help` --help output differs from the usage block documented in README_drifted.md
  (matched heading: 'Usage', lines 13-24)

--- documented (README_drifted.md)
+++ actual (python3 greetctl.py --help)
@@ -1,8 +1,9 @@
-usage: greetctl [-h] [--shout] [name]
+usage: greetctl [-h] [--loud] [--times TIMES] [name]

 Greet someone, loudly or quietly.

 positional arguments:
 name who to greet

 options:
 -h, --help show this help message and exit
-  --shout        shout the greeting in capitals
+  --loud         shout the greeting in capitals
+  --times TIMES  how many times to repeat the greeting
```

Exit code is `1`.

## Auto-detecting a project

If you run helpdrift against the package directory itself (rather than
`examples/`), it finds `pyproject.toml`'s `[project.scripts]` entry
(`helpdrift = "helpdrift.cli:main"`) and README.md automatically:

```bash
helpdrift check .
```

is equivalent to:

```bash
helpdrift check --cmd "helpdrift --help" --readme README.md
```

## JSON output

```bash
helpdrift check --cmd "python3 greetctl.py --help" --readme README_drifted.md --json
```

```json
{
  "status": "drift",
  "command": "python3 greetctl.py --help",
  "readme": "README_drifted.md",
  "heading": "Usage",
  "block_start_line": 13,
  "block_end_line": 24,
  "actual_help_text": "usage: greetctl ...",
  "documented_usage_text": "usage: greetctl [-h] [--shout] [name] ...",
  "diff": "--- documented (README_drifted.md)\n+++ actual (python3 greetctl.py --help)\n...",
  "findings": [
    {
      "code": "HD001",
      "severity": "blocker",
      "message": "--help output of `python3 greetctl.py --help` differs from the usage block documented in README_drifted.md"
    }
  ]
}
```

## Overriding block detection

If the heading heuristic (see [../DETAILS.md](../DETAILS.md)) picks the
wrong fenced block, point at the right one directly:

```bash
# Use the 2nd fenced code block in the README (0-based index 1)
helpdrift check --cmd "mytool --help" --readme README.md --block-index 1

# Or use a literal line range instead of fence detection
helpdrift check --cmd "mytool --help" --readme README.md --line-range 40:55
```

## CI usage

Run it right after installing/building your own tool, in the same job:

```yaml
- run: pip install -e .
- run: helpdrift check .
```

A non-zero exit fails the job on real documentation drift; a "skip" (no
usage block found) never fails the build.
