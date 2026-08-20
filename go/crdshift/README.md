# crdshift

[![CI](https://github.com/jay-tank/crdshift/actions/workflows/ci.yml/badge.svg)](https://github.com/jay-tank/crdshift/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/jay-tank/crdshift.svg)](https://pkg.go.dev/github.com/jay-tank/crdshift)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

Statically checks a Kubernetes CRD manifest's declared schema versions for
unsafe migrations — **before** a version bump ships and breaks objects
already persisted in etcd.

No dedicated open-source tool does this today: schema-validation tools
(kubeconform, chart-testing) and operator scaffolding (operator-sdk,
kubebuilder) don't check *this* — whether a CRD's own version-to-version
schema evolution is safe for already-stored objects.

## Quick start

```bash
go install github.com/jay-tank/crdshift@latest
crdshift check examples/sample-crd.yaml
```

```
Found 3 unsafe migration(s):

  [CS001] (v1 -> v2) Field 'spec.color' removed in version 'v2' — objects already stored under version 'v1' will be missing this field.
  [CS002] (v1 -> v2) Field 'spec.replicas' is newly required in version 'v2' with no default — existing objects stored under version 'v1' lack it and will fail validation.
  [CS003] (v1 -> v2) Field 'spec.size' changed type from 'integer' to 'string' between version 'v1' and 'v2' — existing stored values won't parse under the new type.
```

Exit code `1` on any finding — wire it into CI right before a CRD manifest
gets applied.

## v0.1 scope

- Three deterministic checks: field removed, newly-required field with no
  default, field type changed — all treated as blockers.
- Reads CRD manifest YAML only — no live cluster, no etcd, no Go
  conversion-webhook source parsing.
- Not yet covered: fuzzy field-rename detection (v0.2).

See [DETAILS.md](DETAILS.md) for the full design and
[docs/USAGE.md](docs/USAGE.md) for the complete CLI/exit-code reference.

## License

MIT
