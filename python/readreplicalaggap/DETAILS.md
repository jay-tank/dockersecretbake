# Details

## The gap

Read-after-write replication lag is an extremely well documented
**architectural** gotcha:

- Django's own documentation on multi-database support explicitly warns that
  `.using("replica")` reads can return stale data shortly after a write to
  the default database, and third-party packages
  (`django_replicated`, `django-read-replicas`) exist to help route around
  it and to test with artificial delays.
- Rails' and most cloud providers' (AWS RDS, GCP Cloud SQL) documentation
  carries the same warning for their read-replica features.
- Countless engineering blog posts describe hitting this bug in production
  (e.g. "I just wrote a row and my very next read can't find it").

What we could **not** find, after searching, is a *static analysis tool*
that parses source code and flags the specific pattern -- a write to a
primary connection immediately followed by a same-target read from a
replica connection, in the same function. The existing tooling in this
space is either:

- **Routing/runtime tooling** (Django database routers, `django-read-replicas`'
  `db_wait` helper) that helps you *handle* replication lag at runtime, or
  test against artificial delay, but does not scan your code to find
  *unhandled* instances of the pattern; or
- **Generic static analyzers/linters** (pylint, flake8, bandit, DeepSource,
  etc.) with no rule specific to this database-replication shape.

`readreplicalaggap` fills that specific, narrow gap: a static, pre-emptive
check for the write-then-immediate-replica-read pattern, run in CI before
the bug has a chance to manifest intermittently in production.

## Detection heuristic (exact, and its limits)

This is **AST-based pattern matching**, not full dataflow or type analysis.
It never imports or executes the scanned code. The heuristic, in order:

### 1. Scope: same function only

All matching happens strictly within a single `def`/`async def` function
body. A write in one function and a read in another are never paired, even
if one calls the other -- `readreplicalaggap` does no interprocedural
analysis. This is a deliberate, disclosed limitation: a helper function that
does the write, called immediately before a helper function that does the
read, will not be flagged.

### 2. Linearization and the proximity window

The function body is flattened into a single ordered list of statements,
descending into `if`/`for`/`while`/`try`/`with` bodies (but never into
nested function/class definitions). A write is paired with the **nearest
subsequent** qualifying read that appears at most `_PROXIMITY_WINDOW` (5)
statements later in this flattened list.

**Documented trade-off:** because branches of an `if`/`else` are flattened
into the same sequential list, a write in one branch and a read in the
other branch can be paired even though they can never actually execute in
the same run. This is an intentional, accepted false-positive source in
exchange for a simple, fast, dependency-free heuristic -- see
`test_write_inside_if_read_inside_else_still_linearized` in
`tests/test_scanner.py`, which pins this exact behavior.

### 3. Recognizing a WRITE on the primary

- Django default-manager style: `Model.objects.create/save/update/delete/
  get_or_create/update_or_create/bulk_create/bulk_update(...)`, or the same
  methods qualified with `.using("default"|"primary"|"master"|"write")`.
  A `.using(...)` qualifier with any other string is treated as an explicit
  override and is **not** classified as a primary write (the write is going
  somewhere else on purpose).
- An instance method call `instance.save()` / `instance.delete()` on a bare
  local variable, with the variable name itself standing in for the model
  (low confidence, since the class of the instance can't be seen from the
  call site alone).
- SQLAlchemy-style `.add()/.add_all()/.commit()/.delete()/.flush()` on a
  variable/attribute whose base name contains `primary`, `write`, `master`,
  or `leader` (case-insensitive substring match).
- A raw `.execute("INSERT/UPDATE/DELETE ...")` call (string literal, checked
  by its leading SQL verb) on a variable/attribute with one of the same
  primary-sounding names.

### 4. Recognizing a READ on the replica

- Django queryset/manager methods (`get/filter/all/first/last/exists/count/
  values/values_list/get_object_or_404/aggregate/earliest/latest`) qualified
  with `.using("replica"|"read_replica"|"replica1"|"replica2"|"reader"|
  "read"|"slave"|"follower")`.
- SQLAlchemy-style `.query()/.execute()/.get()/.scalar()/.scalars()/.all()/
  .first()/.one()/.one_or_none()` on a variable/attribute whose base name
  contains `replica`, `read`, `reader`, `slave`, or `follower`.
- A raw `.execute("SELECT ...")` call (or a non-literal query argument,
  treated conservatively as a possible read) on a replica-named connection.

A read with **no** `.using(...)` qualifier at all, or one qualified for the
primary, is never treated as a replica read -- it's simply not part of this
pattern.

### 5. Same-target matching (and its real limits)

- **Django-shaped calls:** the "target" is the model class name, taken from
  the `Model` in `Model.objects....`. Two calls match at "high confidence"
  when the model names are identical (case-insensitive).
- **Raw-SQL-shaped calls:** the "target" is a best-effort table name pulled
  from a **string literal** query (the token following `FROM`/`INTO`/
  `UPDATE`, case-insensitive). This only works when the query text is a
  literal in the call -- if the SQL is built from a variable, an f-string,
  or a query builder, the target cannot be resolved and the match is
  demoted to low confidence (see RR002 below).
- Two targets that are equal (case-insensitive) are a **high-confidence**
  match (-> RR001, if otherwise unhandled). Two targets where one is `None`
  (unresolved) or where the names are similar-but-not-identical substrings
  of each other are a **low-confidence** match (-> RR002). Two clearly
  different names are **not** a match at all (nothing is reported).

This means: `readreplicalaggap` **cannot** confirm same-target identity when
table/model names are passed as non-literal variables on both sides, or
when a raw SQL string is constructed dynamically -- these are reported as
RR002 (or not at all, if the names look unrelated) rather than a confident
RR001, by design.

### 6. Lag-handling override

If, anywhere between the matched write and read, there is a call that looks
like deliberate lag-handling, the pair is treated as **safe** and nothing is
reported:

- Any call whose name contains `sleep` (covers `time.sleep(...)` and
  `await asyncio.sleep(...)`).
- Any call whose name contains one of: `wait_for_replica`,
  `wait_for_replication`, `check_replication_lag`, `ensure_replica`,
  `ensure_caught_up`, `replica_caught_up`, `wait_replica`, `poll_replica`,
  `replication_lag`, `lag_check`, `check_lag`.
- The read itself being explicitly re-routed to the primary (via
  `.using("default"|"primary"|...)`) is not even classified as a replica
  read in the first place, so it's automatically safe.

**Documented, accepted trade-off:** a write and a related-but-legitimately
eventually-consistent read, separated by an explicit, intentional design
decision that uses none of the recognized lag-handling names or a
`sleep`-shaped call (e.g. a custom retry decorator with an unrelated name,
or a comment explaining the team accepted eventual consistency, with no
code construct at all), will still be flagged as RR001. This is disclosed
and intentional: the check is about *visible* lag-handling in the code, not
about inferring intent from comments or prose.

## Findings

- **RR001** (blocker, exit 1): high-confidence write-then-replica-read of
  the same model/table, no lag-handling detected in between.
- **RR002** (warning, exit 0 by default / 1 with `--strict`): the same
  shape, but the same-target match is low-confidence.

## What this is not

- Not dataflow analysis: variable aliasing, indirection through helper
  functions, and dynamically-constructed queries/table names are out of
  scope.
- Not interprocedural: the write and the read must be textually in the same
  function body.
- Not a guarantee of correctness or completeness: this is a heuristic,
  naming-convention- and proximity-based static check meant to catch the
  common, straightforward cases in CI, not an exhaustive proof.
