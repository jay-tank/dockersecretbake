# Design notes

## The gap

Docstring-vs-signature drift is distinct from every existing docstring
tool:

- `pydocstyle` / `flake8-docstrings` / `pydoclint` check *presence and
  formatting conventions* (is there a docstring, does it start with a
  capital letter, blank line rules). Some (pydoclint, darglint) do check
  parameter lists against docstrings -- but they require adopting a full
  docstring-linting workflow and tend to also demand full coverage
  (every function must be fully documented), which produces high friction
  and gets disabled. docparity does one narrow thing: catch *drift* in
  code that already chose to document its parameters, with zero
  configuration and zero opinion about which functions should have docs.
- Type checkers (mypy/pyright) validate the type *signature*, never the
  prose in a docstring.
- `interrogate` measures docstring *coverage* (percentage of functions
  documented), not correctness of what's already there.

The genuinely tedious, currently-manual work this replaces: a reviewer
(or nobody) has to notice, function by function, that a docstring's
`Args:` block still lists a parameter that was renamed three refactors
ago, or is missing one that was added last week. In a large codebase this
is invisible until someone reading the docs gets misled, or an LLM
coding assistant trusts the stale docstring and generates code calling
the wrong parameter name.

## Scope boundaries (v0.1)

- Only two checks: stale documented parameter, missing documentation for
  a real parameter that already has a params section.
- Only triggers on functions that already document at least one
  parameter -- never nags about undocumented functions. This is the
  single biggest false-positive-avoidance decision: a tool that also
  flags "no docstring at all" gets disabled on first run in any real
  codebase.
- No type-annotation cross-checking (documented type vs. real
  annotation) in v0.1 -- name drift is the highest-value, lowest-noise
  check to start with.
- No return-value or raises-section checking in v0.1.
- `self` and `cls` are always excluded from comparison.
- `*args` / `**kwargs` are compared by their own names (`args`, `kwargs`),
  matching how both Google and reST style documents them in practice.

## Docstring styles supported

Google, NumPy, and Sphinx/reST (`:param:`) -- detected independently per
docstring, not configured globally, since large codebases often mix
styles across modules.

## Non-goals

- Not a docstring-coverage tool (see `interrogate` for that).
- Not a docstring-formatting linter (see `pydocstyle` for that).
- Not a type-checker.
