# Examples

Three self-contained fixtures used by embedstale's integration tests and
useful as hands-on references:

- `clean/` -- a manifest whose recorded hashes match the current documents
  on disk exactly. Running `embedstale` here exits `0` with no findings.
- `stale/` -- a manifest generated against an earlier version of
  `docs/api.md`; the file was since edited without re-embedding. Running
  `embedstale` here reports an `ES001` blocker and exits `1`.
- `deleted/` -- a manifest that references `docs/faq.md` and `docs/old.md`,
  but `docs/old.md` no longer exists on disk. Running `embedstale` here
  reports an `ES002` warning and exits `0` (add `--strict` to fail on it).

Try it yourself:

```bash
embedstale examples/clean/manifest.json
embedstale examples/stale/manifest.json
embedstale examples/deleted/manifest.json --strict
```
