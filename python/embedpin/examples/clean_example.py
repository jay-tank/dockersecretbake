"""A fully consistent collection -- embedpin reports no findings."""

from embedpin import Query, Record, check_records

records = [
    Record(id="doc-1", model_id="text-embedding-3-small", dim=1536, model_version="2024-01"),
    Record(id="doc-2", model_id="text-embedding-3-small", dim=1536, model_version="2024-01"),
    Record(id="doc-3", model_id="text-embedding-3-small", dim=1536, model_version="2024-01"),
]

query = Query(model_id="text-embedding-3-small", dim=1536, model_version="2024-01")

findings = check_records(records, query=query)
if not findings:
    print("embedpin: no findings -- collection and query are consistent.")
else:
    for f in findings:
        print(f.message)
