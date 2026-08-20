"""A collection partially re-embedded with a new model, plus a query
still using the old model -- embedpin flags both EMB002 and EMB003.
"""

from embedpin import Query, Record, check_records

records = [
    Record(id="doc-1", model_id="text-embedding-3-small", dim=1536, model_version="2024-01"),
    Record(id="doc-2", model_id="text-embedding-3-small", dim=1536, model_version="2024-01"),
    # doc-3 was re-embedded with a new model, but the rest of the
    # collection was never re-indexed:
    Record(id="doc-3", model_id="text-embedding-ada-002", dim=1536, model_version=None),
]

# The application's query path still embeds with the old model:
query = Query(model_id="text-embedding-ada-002", dim=1536, model_version=None)

findings = check_records(records, query=query)
for f in findings:
    print(f.message)
print()
print(f"embedpin: {len(findings)} finding(s).")
