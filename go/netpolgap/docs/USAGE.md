# Usage

## CLI

```sh
netpolgap check <manifest.yaml> [--json]
```

`<manifest.yaml>` is a single file containing one or more `---`-separated
Kubernetes YAML documents. Generate it from your usual rendering pipeline:

```sh
# Helm
helm template ./chart -f values.yaml > /tmp/rendered.yaml
netpolgap check /tmp/rendered.yaml

# Kustomize
kubectl kustomize overlays/prod > /tmp/rendered.yaml
netpolgap check /tmp/rendered.yaml

# Plain manifests directory
cat k8s/*.yaml > /tmp/rendered.yaml
netpolgap check /tmp/rendered.yaml
```

## Exit codes

| Code | Meaning                                              |
|------|-------------------------------------------------------|
| 0    | No findings, or warnings only (NG003)                 |
| 1    | At least one blocker finding (NG001 and/or NG002)     |
| 2    | Usage error, unreadable file, or invalid YAML          |

## CI wiring (GitHub Actions)

```yaml
- name: Render manifests
  run: helm template ./chart -f values.yaml > rendered.yaml

- name: Check NetworkPolicy coverage
  run: |
    go install github.com/jay-tank/netpolgap@latest
    netpolgap check rendered.yaml
```

A non-zero exit fails the job on any blocker finding, while warnings (dead
policies) print but don't block — surface them in review instead by keeping
`--json` output as a build artifact.

## Interpreting findings

- **NG001** — add a NetworkPolicy to the namespace. Even a minimal
  `podSelector: {}` with `policyTypes: [Ingress]` and no `ingress` rules
  establishes default-deny, which is the usual fix before layering in
  specific allow rules.
- **NG002** — either the Service's backing pods need their own
  NetworkPolicy, or an existing policy's `podSelector` needs correcting to
  actually match them.
- **NG003** — check whether the policy's `podSelector` labels drifted from
  the workload's actual labels (a rename is the most common cause), or
  delete the policy if it's genuinely obsolete.

## Known limitation: matchExpressions

netpolgap's v0.1 selector matching only understands `matchLabels`. A
NetworkPolicy or Service that selects pods using only `matchExpressions`
will be treated by netpolgap as if it selects nothing, which can produce a
false NG001/NG002/NG003 finding. Workaround: pair `matchExpressions` with an
equivalent `matchLabels` entry until a future release supports expressions
natively, or treat findings on such objects as needing manual confirmation.
