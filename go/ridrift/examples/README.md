# ridrift examples

`commitments.csv` is a sample commitment-utilization export with four rows,
each illustrating a different case:

- `ri-web-m5-use1` — healthy: high utilization, high coverage. No finding.
- `sp-batch-c6i-usw2` — underused (38% utilization): RD001 only, no
  on-demand spend so no RD002.
- `ri-cache-r6g-euw1` — well-utilized (95%) but poorly covered (55%) *and*
  $900/month still going to on-demand for matching usage: RD002 only.
- `sp-legacy-m4-use1` — underused (20%) with low coverage but zero on-demand
  spend: RD001 only.

Run it:

```bash
ridrift check examples/commitments.csv
```
