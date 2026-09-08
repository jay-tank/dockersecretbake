# sigverifygap

A static, zero-config CLI that scans GitHub Actions workflows, GitLab CI
pipelines, and Kubernetes manifests for container images that get
pushed/run/deployed with **no cryptographic signature verification step
anywhere in the pipeline** — nothing calling `cosign verify`, no Kyverno
`ClusterImagePolicy`/`ImageVerificationPolicy`, no Connaisseur `ImagePolicy`.

## The problem

Sigstore/cosign signing has become the mainstream way to prove a container
image actually came from your build pipeline and hasn't been tampered with.
Admission-time enforcers like Kyverno and Connaisseur can *block* unsigned
images at the cluster level — but that's a runtime safety net, not a
pre-merge check. Nothing greps a pull request's CI workflows and manifests
and says "this pipeline builds and deploys this image, and never once
verifies a signature anywhere along the way." `sigverifygap` is that check.
See [DETAILS.md](DETAILS.md) for the prior-art research behind this.

## Install

```bash
go install github.com/jay-tank/sigverifygap@latest
```

Or build from source:

```bash
git clone https://github.com/jay-tank/sigverifygap
cd sigverifygap
CGO_ENABLED=0 go build -o sigverifygap .
```

## Usage

```bash
sigverifygap check <dir> [--json] [--strict]
```

```bash
$ sigverifygap check examples/unsigned-ci
Found 3 signature-verification gap(s) (2 blocker, 1 warning):

  [SV001] (blocker) .github/workflows/deploy.yml:19: step invokes "docker push" with no `cosign verify`/`cosign verify-attestation` step anywhere in this pipeline file ...
  [SV001] (blocker) .github/workflows/deploy.yml:23: step invokes "kubectl apply" with no `cosign verify`/`cosign verify-attestation` step anywhere in this pipeline file ...
  [SV002] (warning) k8s/deployment.yaml: Deployment "checkout-service" references image "registry.example.com/checkout-service:1.4.2" with no Kyverno ClusterImagePolicy/ImageVerificationPolicy or Connaisseur ImagePolicy found anywhere in this directory tree ...
```

See [docs/USAGE.md](docs/USAGE.md) for the full CLI reference, the ignore
mechanism, and CI integration examples.

## Findings

| Code  | Severity | Meaning |
| ----- | -------- | ------- |
| SV001 | blocker  | A GitHub Actions workflow or GitLab CI file has a step invoking `docker push`, `docker run`, `kubectl apply`, `helm install`, or `helm upgrade` and **zero** `cosign verify`/`cosign verify-attestation` steps anywhere in the same file. |
| SV002 | warning  | A Kubernetes Deployment/Pod/DaemonSet/StatefulSet manifest's `image:` field has no Kyverno `ClusterImagePolicy`/`ImageVerificationPolicy`, Connaisseur `ImagePolicy`, or Kyverno `ClusterPolicy` with a `verifyImages` rule found anywhere in the scanned directory tree. Lower confidence: the admission policy may legitimately live in a separate cluster-config repo. |

## Exit codes

- `0` — clean, or only SV002 findings without `--strict`
- `1` — an SV001 finding exists, or `--strict` was passed and an SV002 finding exists
- `2` — usage error (directory not found, bad arguments)

## License

MIT — see [LICENSE](LICENSE).
