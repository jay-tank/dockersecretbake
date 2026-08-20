# Examples

- `clean_manifest.jsonl` / `clean_example.py` — a fully consistent
  collection: single model, single version, single dimension. No
  findings.
- `mismatched_manifest.jsonl` / `mismatched_example.py` — a collection
  that was partially re-embedded with a new model without a full
  re-index, plus a query still using the old model. Produces EMB002 and
  EMB003 findings.

Run either example script directly:

```bash
python examples/clean_example.py
python examples/mismatched_example.py
```

Or run the CLI against the manifests:

```bash
embedpin check examples/clean_manifest.jsonl
embedpin check examples/mismatched_manifest.jsonl --query-model-id text-embedding-ada-002 --query-dim 1536
```
