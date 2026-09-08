from sqlalchemy import create_engine

# DP001: no pool_recycle set anywhere nearby.
engine = create_engine("postgresql://user:pass@localhost/db", pool_size=10)
