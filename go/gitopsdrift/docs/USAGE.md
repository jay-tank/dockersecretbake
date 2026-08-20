# Usage

## Producing the `--desired` directory

Whatever renders your GitOps source into plain Kubernetes YAML works:

```sh
# plain kustomize
kustomize build ./overlays/prod > desired/all.yaml

# ArgoCD (against a running Application, requires argocd CLI + auth)
argocd app manifests my-app > desired/all.yaml

# Flux (Kustomization build, no cluster access needed)
flux build kustomization my-app --path ./clusters/prod > desired/all.yaml

# helm
helm template my-release ./chart -f values-prod.yaml > desired/all.yaml
```

`gitopsdrift` reads every `.yaml`/`.yml` file under the directory
(recursively), splitting multi-document files on `---`, and ignores any
document without a top-level `kind` — so you don't need to filter out
kustomize control files or `# Source:` header comments.

## Producing the `--live` directory

Dump the resources you care about from the actual cluster:

```sh
mkdir -p live
for kind in deployment configmap service; do
  kubectl get "$kind" -n payments -o yaml >> live/dump.yaml
  echo "---" >> live/dump.yaml
done
```

Or more surgically, one resource per file, matching whatever your desired set
declares:

```sh
kubectl get deployment checkout -n payments -o yaml > live/checkout.yaml
```

## Running in CI

```sh
gitopsdrift --desired ./desired --live ./live --json > drift-report.json
if [ $? -ne 0 ]; then
  echo "drift detected — see drift-report.json" >&2
  exit 1
fi
```

## Interpreting `--strict`

Without `--strict`, `gitopsdrift` only ever tells you about resources Git
declares. Live resources it has never heard of (a legacy `Service` nobody
migrated into GitOps yet, a `ConfigMap` some other team's Helm chart owns)
are invisible — by design, since most clusters run plenty of things
intentionally outside a given GitOps root.

Pass `--strict` when you want a stronger claim: "every resource this
namespace/cluster is running is declared somewhere in Git." That's the right
bar for a fully GitOps-managed environment, and the wrong bar for a
partially-migrated one — pick it deliberately.

## Example

See [../examples/basic](../examples/basic) for a runnable pair of
desired/live directories and the exact command to reproduce the sample
output in the README.
