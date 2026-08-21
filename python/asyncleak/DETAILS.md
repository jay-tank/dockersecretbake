# DETAILS: gap analysis and design rationale

## The bug

`asyncio.create_task()` / `asyncio.ensure_future()` return a `Task` that the
event loop holds only a **weak** reference to. If nothing else holds a
strong reference to that `Task`, it can be garbage collected before it
finishes running -- silently in some cases, or with the well-known
`Task was destroyed but it is pending!` warning in others. This is
explicitly called out as a footgun in the Python standard library's own
`asyncio.create_task` documentation. It is a real, common, hard-to-notice
bug class: a background task (send a webhook, write an audit log, publish a
metric) just quietly never completes.

## Does a dedicated linter already exist for this exact pattern?

**Partially, yes** -- and being honest about this is the point of this
section. Ruff ships `RUF006` ("Store a reference to the return value of
`asyncio.create_task`"), which we verified hands-on (ruff 0.16.4) rather
than assuming from documentation alone.

### What RUF006 actually catches (verified by testing)

We wrote a battery of `asyncio.create_task`/`ensure_future` usage patterns
and ran `ruff check --select RUF006` against them. RUF006 correctly flags:

- A bare `asyncio.create_task(foo())` expression statement.
- `t = asyncio.create_task(foo())` followed by no further use of `t`
  anywhere in the function -- i.e. RUF006 **does** already do a same-function
  "is this name ever loaded again" check, not just a syntactic
  bare-statement check. This is more sophisticated than the task
  description initially assumed, and we report it plainly.
- Reassignment before use (`t = asyncio.create_task(...); t = None`).
- Both `create_task` and `ensure_future`.

RUF006 correctly does **not** flag (i.e. treats as safe, correctly):
awaiting the task, returning it, storing it as `self.x`, passing it as an
argument (`tasks.add(...)`), and chaining `.add_done_callback(...)`.

### What RUF006 verifiably misses (the genuine gap)

Two patterns, confirmed by direct testing against ruff 0.16.4, that RUF006
does **not** flag even though the `Task` is just as unreferenced as in the
cases it does catch:

1. **Comprehension-nested creation.**
   ```python
   tasks = [asyncio.create_task(foo(x)) for x in items]
   # `tasks` never used again -- RUF006 does not flag this.
   ```
   RUF006's check only matches a `Call` that is directly the value of a
   simple `Assign`/expression statement; it does not look inside
   `ListComp`/`SetComp`/`DictComp`/`GeneratorExp` elements. `asyncleak`
   walks into comprehensions explicitly and applies the same
   name-used-later analysis to the comprehension's own assignment target.

2. **Chained/multiple assignment targets.**
   ```python
   a = b = asyncio.create_task(foo())
   # neither `a` nor `b` is used again -- RUF006 does not flag this.
   ```
   RUF006's `Assign` handling appears to key off a single target shape;
   `asyncleak` walks *all* targets of a chained assignment and only treats
   the finding as safe if *any* target name is used later.

These are not hypothetical: both were confirmed by writing the exact code
above and running `ruff check --select RUF006` against it, producing zero
findings, with `asyncleak` in this package correctly flagging both as
AL002.

### `asyncleak`'s differentiation, honestly summarized

- A **standalone, single-purpose CLI**: usable in CI without a full ruff
  configuration, with exit codes and severities dedicated to exactly this
  bug class (`AL001` blocker vs. `AL002` warning, with `--strict` to
  escalate). Many codebases run ruff with a curated subset of rules and may
  never opt into `RUF006` specifically; asyncleak needs zero configuration.
- Two verified detection gaps in RUF006 (comprehensions, chained
  assignment) that asyncleak covers.
- `--json` output shaped specifically around this finding type
  (`code`, `severity`, `function`, `line`, `col`).

We are **not** claiming asyncleak catches everything RUF006 misses in some
absolute sense, nor that RUF006 is unsophisticated -- it already does more
same-scope, cross-statement analysis than we initially expected. The
honest claim is: two concrete, verified gaps, plus a standalone-tool
convenience angle for teams not running ruff with `RUF006` enabled.

## Detection design (v0.1)

`asyncleak` is a pure `ast`-based static analyzer. It never imports or
executes scanned code.

For every `asyncio.create_task(...)` / `asyncio.ensure_future(...)` call
site (recognized via `import asyncio` + `asyncio.create_task(...)`,
`import asyncio as X` + `X.create_task(...)`, and
`from asyncio import create_task [as X]` + bare `X(...)`), the call site's
immediate syntactic context is classified as follows:

**Safe (no finding):**

- `await <call>`
- `return <call>` / `yield <call>`
- `<call>.add_done_callback(...)` chained directly
- Assigned to an attribute (`self.x = <call>`) or subscript (`d[k] = <call>`)
- Assigned to a `Name` (or one of several chained `Name` targets, or the
  target of a comprehension assignment) where that name is loaded
  (referenced) anywhere else in the **same enclosing function's AST
  subtree**, including inside nested closures defined in that function
- Passed as an argument to another call (e.g. `tasks.add(<call>)`) --
  asyncleak cannot prove what the callee does with it, so this is treated
  as safe by default (see "Known false negatives" below)

**AL001 (blocker):**

- A bare expression statement: `asyncio.create_task(foo())` with the return
  value used nowhere
- A comprehension whose entire result (containing the call) is itself a
  bare, discarded expression statement

**AL002 (warning):**

- Assigned to a `Name` (directly, via chained assignment, or as a
  comprehension's target) that is never loaded again anywhere in the
  enclosing function's AST subtree

### Scope boundary for AL002 (read this before trusting a clean report)

The "is this variable used again" check for AL002 looks at the **entire
AST subtree of the one enclosing function** in which the call appears --
including nested function/closure bodies defined inside it -- but
**nothing outside that function**. Concretely:

- If a name is used in a decorator applied to the function, in a sibling
  function, in a different method of the same class, or via any dynamic
  mechanism (e.g. `getattr`, `locals()`, metaprogramming) asyncleak cannot
  see, it will **not** be counted as a use, and asyncleak may report a
  false-positive AL002. This is why AL002 is a warning, not a blocker.
- The check is presence-based, not order-based: a `Name` load anywhere in
  the function subtree counts as "used", even if it textually precedes the
  assignment. This trades a small amount of precision for a much simpler,
  more predictable model, and avoids most false positives from reordering.

### Known false negatives (documented, not solved in v0.1)

- **Escape analysis is not performed.** If a `Task` is added to a `set()`
  or `list` that is itself a local variable never returned, stored, or
  otherwise kept alive beyond the function, asyncleak will still treat the
  call as safe (because the call is "used" as an argument to `.add()`/
  `.append()`). Proving that the *container* itself escapes the function
  would require real data-flow/escape analysis across the whole call
  graph, which is out of scope for v0.1's single-file, single-function AST
  analysis. This is the same fundamental limitation ruff's RUF006 has.
- Tasks passed to arbitrary functions/constructors are always assumed
  retained by the callee; asyncleak does not attempt any interprocedural
  analysis.
- Cross-function and cross-file "is this name used" analysis is not
  attempted at all -- see the AL002 scope boundary above.

These limitations are consistent with `docparity`/`attackgap`'s existing
pattern in this workspace: pure AST/lexical analysis, no execution, no
whole-program data-flow, with false-negative/false-positive scope
documented rather than silently assumed away.
