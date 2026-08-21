"""migrationfork: static analyzer for forked/cyclic/dangling migration histories.

Supports Alembic (SQLAlchemy) and Django migration file layouts. Pure AST
parsing only -- migration files are never imported or executed.
"""

__version__ = "0.1.0"
