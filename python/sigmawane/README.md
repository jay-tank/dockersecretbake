# sigmawane

Coverage-gap and staleness analysis for Sigma detection rules against
MITRE ATT&CK.

`sigmawane` reads a directory of [Sigma](https://github.com/SigmaHQ/sigma)
detection rules, pulls the ATT&CK technique IDs out of each rule's `tags:`
block, and answers two questions a detection-engineering team needs to
revisit periodically:

1. **Coverage gap** — given a target list of techniques (a threat actor's
   known TTPs, a ransomware playbook, a compliance-mandated technique
   set), which ones have zero Sigma rules tagged against them?
2. **Stale references** — which rules are tagged with an ATT&CK technique
   ID that MITRE has since deprecated and folded into a more specific
   technique, so the rule silently drops out of current ATT&CK Navigator
   layers and coverage dashboards?

This is a detection-engineering / SOC workflow tool. It operates on
detection *rules* and a threat-coverage taxonomy — not on application
source code — so it's a different mechanism from source-code linters.

## Install

```bash
pip install sigmawane
```

## Usage

```bash
# Coverage against a built-in profile
sigmawane coverage ./sigma-rules --profile ransomware-core

# Coverage against your own target technique list
sigmawane coverage ./sigma-rules --target my-techniques.json --json

# Find rules tagged with deprecated ATT&CK technique IDs
sigmawane stale ./sigma-rules
```

Exit code is `1` when gaps/stale references are found, `0` otherwise —
safe to wire into CI.

See [docs/USAGE.md](docs/USAGE.md) for the full CLI and Python API
reference, and [examples/](examples/) for runnable fixtures.

## License

MIT
