from migrationfork.alembic_parser import parse_alembic_file


def test_root_revision_has_no_parents():
    source = 'revision = "abc123"\ndown_revision = None\n'
    node = parse_alembic_file("versions/0001.py", source)
    assert node is not None
    assert node.node_id == "abc123"
    assert node.parents == ()
    assert node.kind == "alembic"


def test_linear_revision_has_one_parent():
    source = 'revision = "bbb"\ndown_revision = "aaa"\n'
    node = parse_alembic_file("versions/0002.py", source)
    assert node is not None
    assert node.parents == ("aaa",)


def test_tuple_down_revision_merge_migration():
    source = 'revision = "ccc"\ndown_revision = ("aaa", "bbb")\n'
    node = parse_alembic_file("versions/0003.py", source)
    assert node is not None
    assert set(node.parents) == {"aaa", "bbb"}


def test_list_down_revision_is_also_accepted():
    source = 'revision = "ccc"\ndown_revision = ["aaa", "bbb"]\n'
    node = parse_alembic_file("versions/0003.py", source)
    assert node is not None
    assert set(node.parents) == {"aaa", "bbb"}


def test_file_without_revision_assignment_is_not_alembic():
    source = "def upgrade():\n    pass\n"
    node = parse_alembic_file("env.py", source)
    assert node is None


def test_missing_down_revision_treated_as_no_parent():
    source = 'revision = "abc123"\n'
    node = parse_alembic_file("versions/0001.py", source)
    assert node is not None
    assert node.parents == ()


def test_syntax_error_returns_none():
    node = parse_alembic_file("broken.py", "def f(:\n")
    assert node is None


def test_non_string_revision_is_ignored():
    source = "revision = 123\n"
    node = parse_alembic_file("versions/x.py", source)
    assert node is None
