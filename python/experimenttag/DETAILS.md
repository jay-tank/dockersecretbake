# DETAILS

## The gap

A training run's metrics/params get logged to MLflow or W&B. If nobody
captured which exact commit produced that run, the run becomes
un-reproducible and un-auditable as soon as the code changes: "which commit
got us 94% accuracy?" has no answer. `experimenttag` statically flags
experiment-tracking call sites with no git-commit-capture mechanism anywhere
in their scope.

This is deliberately narrower than a general reproducibility linter (this
workspace's `reprosage` concept: unseeded RNGs, non-determinism, unpinned
deps, out-of-order notebook execution). `experimenttag` checks exactly one
thing: is the logged run traceable back to a commit?

## Verified platform behavior — read this before trusting every ET001

Both platforms auto-capture git info under *some* circumstances. The exact
circumstances differ, and this materially affects when `experimenttag`'s
findings are real gaps versus false positives. Here is what was actually
verified (not assumed), and how the tool accounts for it.

### MLflow

MLflow ships a built-in `RunContextProvider` (the git context provider) that
tags **every** run started with `mlflow.start_run()` with:

- `mlflow.source.git.commit` — the commit hash
- `mlflow.source.git.branch` — the branch name
- `mlflow.source.git.repoURL` — the repo URL

This capture is **not gated behind `mlflow.autolog()`** — it is MLflow's
default run-context behavior for any run, whenever the process is executing
inside a real git working directory with the `git` executable reachable on
`PATH`. `mlflow.autolog()` layers *additional* automatic parameter/metric
logging for supported ML frameworks on top of this, but the git tag itself
is not an autolog-exclusive feature.

**Where this silently doesn't happen** (and where `experimenttag`'s value
for MLflow actually lives):

- The process is not running inside a `.git`-containing working tree — e.g.
  code deployed from a built wheel/sdist, a Docker image built by `COPY`ing
  only application files (no `.git` directory), or a CI job that extracts a
  source tarball artifact rather than checking out the repo.
- The `git` binary isn't installed in the runtime environment (common in
  slim/minimal container images) — the context provider fails to find it and
  no error is raised; the tag is simply absent.
- A custom or third-party `RunContextProvider` registered via the
  `mlflow.tracking.context` plugin system replaces or suppresses the default
  git provider.

All three of the above are **runtime/environment facts that are invisible to
static source analysis** — reading a `.py` file cannot tell you whether
`.git` will be present or `git` will be on `PATH` when that file actually
runs. Because of this, `experimenttag` cannot verify whether MLflow's
built-in capture will succeed for a given `mlflow.start_run()` block purely
from source. It intentionally still reports `ET001` for scopes with manual
`log_param`/`log_metric` calls and no `mlflow.autolog()` and no explicit
git-capture code, erring toward visibility — but a real git checkout with
`git` installed (the common case for local dev and most CI runners that use
`actions/checkout`) will, per MLflow's own default behavior, already have
the commit tagged even though `experimenttag` flags it. **Treat MLflow
`ET001` findings as "worth a quick check of your deployment/CI environment,"
not as an automatic proof of a gap** — this is the honest, documented
limitation of doing this via static analysis alone. `experimenttag` treats
an explicit `mlflow.autolog()` call in the file as an additional (not the
only) safe-harbor signal, since a project that already opted into autolog is
very unlikely to be running from a git-less artifact.

Source: MLflow's own git-context tagging documentation and source
(`mlflow.utils.mlflow_tags` / `mlflow.tracking.context.git_context`)
describes `mlflow.source.git.commit`/`.branch`/`.repoURL` as populated
automatically "if the run is executed from a Git repository" — independent
of autologging.

### Weights & Biases

`wandb.init()` **does** auto-capture git info by default: the commit SHA,
the repo remote URL, and (if enabled) a diff patch of uncommitted changes.
No extra code is required for this in a normal git checkout.

This is disabled when:

- `wandb.init(settings=wandb.Settings(disable_git=True))` is passed
  explicitly, or
- the `WANDB_DISABLE_CODE` environment variable is set to `true` (disables
  all code/git tracking), or
- there is no `.git` directory reachable from the working directory at
  `wandb.init()` time (same class of tarball/CI-artifact/Docker-without-git
  scenario as MLflow above).

`experimenttag` cannot see environment variables or the runtime `.git`
presence either, so — same as MLflow — it flags manual W&B blocks with no
attached git-capture as `ET001` by default. The one thing it *can* see
statically is an explicit `disable_git=True` in a `wandb.Settings(...)` call
at the `wandb.init()` site; when present alongside no other git-capture
call in scope, that is a strong, source-visible signal that the gap is real
(see `examples/wandb_no_git_capture.py`).

## Scope-grouping heuristic (exact, not idealized)

A "run scope" is defined by walking up the AST from each call site to the
**nearest** enclosing `FunctionDef`/`AsyncFunctionDef` or `With`/`AsyncWith`
node. If no such ancestor exists, the call belongs to a single
module-level scope for the whole file. This matches the two dominant
real-world patterns:

```python
with mlflow.start_run():      # scope = the with-block
    mlflow.log_param(...)

def train():                  # scope = the function body
    mlflow.log_param(...)
```

This is intentionally **not** cross-function or cross-file dataflow. A git
commit captured in one function and passed via a module-level global into a
different function's tracking calls will not be linked. Nested `with`
blocks each form their own separate scope from their immediately enclosing
scope. This keeps the analysis a single-pass, no-execution AST walk with
predictable, explainable results, at the cost of missing some
legitimately-wired-up call chains that cross function boundaries.

## Detection logic

For each run scope containing at least one tracking call
(`mlflow.start_run`, `mlflow.log_param`, `mlflow.log_metric`, `wandb.init`,
`wandb.log`):

1. **Directly attached git tag** — an `ATTACH_FUNCS` call
   (`mlflow.log_param`, `mlflow.log_metric`, `mlflow.set_tag`, `wandb.log`,
   `wandb.config.update`) whose literal string key (or, for the dict-based
   W&B calls, a literal dict key) contains `"git"` case-insensitively →
   clean.
2. **Git-shell call flowing into an attach call** — a recognizable
   `subprocess.check_output/run/call/check_call/getoutput(["git", ...])` or
   `os.popen("git ...")` call, either passed inline as an argument to an
   attach call, or assigned to a variable that is later referenced as an
   argument to an attach call in the same scope → clean.
3. Otherwise, if a git-shell call/variable exists in scope but never
   demonstrably flows into an attach call → `ET002` (warning).
4. Otherwise, if the scope's platform is `mlflow` and `mlflow.autolog()` is
   called anywhere in the file → clean (documented safe-harbor above); a
   `wandb` scope in the same file is still evaluated on its own.
5. Otherwise → `ET001` (blocker).

## Known false positives / negatives

- A commit captured in one function and passed as a parameter into another
  function's tracking call is not linked (cross-function dataflow is out of
  scope for v0.1).
- MLflow/W&B git auto-capture that happens outside of what's visible in the
  source (see the verified-behavior section above) is not modeled; ET001 for
  a healthy git checkout with git installed is a common expected false
  positive that the docs above call out honestly rather than silently.
- A git-shell command shape not matching the recognized `GIT_SHELL_FUNCS`
  list (e.g. a custom wrapper library, or `git.Repo(...).head.commit.hexsha`
  via GitPython) is not recognized as a capture mechanism and will be
  flagged as `ET001` even if it is, in fact, wired up correctly.
