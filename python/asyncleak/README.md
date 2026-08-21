# asyncleak

A static analyzer that flags fire-and-forget `asyncio.create_task()` /
`asyncio.ensure_future()` calls whose returned `Task` is never kept alive.

This is Python's own officially-documented footgun. From the
[`asyncio.create_task` docs](https://docs.python.org/3/library/asyncio-task.html#asyncio.create_task):

> **Important:** Save a reference to the result of this function, to avoid a
> task disappearing mid-execution. The event loop only keeps weak references
> to tasks. A task that isn't referenced elsewhere may get garbage collected
> at any time, even before it's done.

The result is the notorious `Task was destroyed but it is pending!` warning
(or, worse, complete silence) -- a background task just never runs to
completion, and nothing tells you why.

`asyncleak` scans your code with Python's `ast` module (it never imports or
executes the code it scans) and reports every task-creation call site that
looks unsafe.

## Install

```bash
pip install asyncleak
```

## Usage

```bash
asyncleak src/
asyncleak --json src/
asyncleak --strict src/   # also fail on AL002 warnings
```

Exit codes: `0` clean, `1` findings present (AL001 always; AL002 only with
`--strict`), `2` usage error (no files found, syntax error).

## What it detects

- **AL001** (blocker) -- the call's return value is completely discarded
  (a bare expression statement, or a comprehension whose result is
  discarded). Guaranteed to be garbage-collection-eligible immediately.
- **AL002** (warning) -- the return value is assigned to a local variable
  (or comprehension result), but that variable is never referenced again
  anywhere later in the same function body. Lower confidence than AL001,
  since a whole-program analysis might find it referenced elsewhere through
  a mechanism this tool can't see (see [DETAILS.md](DETAILS.md)).

Recognized safe patterns: awaiting the task, returning it, storing it as
`self.x` / an attribute, storing it in a dict/list index, passing it as an
argument (e.g. `tasks.add(...)`), and chaining `.add_done_callback(...)`
directly onto the call.

See [DETAILS.md](DETAILS.md) for the full gap analysis (including an honest
comparison against ruff's `RUF006`) and [docs/USAGE.md](docs/USAGE.md) for
CLI details.

## License

MIT
