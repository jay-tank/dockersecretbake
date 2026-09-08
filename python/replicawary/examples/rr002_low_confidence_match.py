"""RR002: a write and a replica read that are plausibly related, but the
same-target match is low confidence -- here because the read is issued
through a raw SQLAlchemy-style session using a variable-held query name
rather than a literal table name, and only the connection-variable naming
convention ties it to the earlier write.
"""


def write_then_read_raw(primary_db, replica_db, user_id, query):
    primary_db.execute("UPDATE users SET status = 'active' WHERE id = %s", user_id)
    row = replica_db.execute(query, user_id)
    return row
