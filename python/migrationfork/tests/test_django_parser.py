from migrationfork.django_parser import parse_django_file

INITIAL = """
from django.db import migrations

class Migration(migrations.Migration):
    initial = True
    dependencies = []
    operations = []
"""

DEPENDENT = """
from django.db import migrations

class Migration(migrations.Migration):
    dependencies = [
        ("blog", "0001_initial"),
    ]
    operations = []
"""

CROSS_APP = """
from django.db import migrations

class Migration(migrations.Migration):
    dependencies = [
        ("blog", "0002_add_body"),
        ("accounts", "0001_initial"),
    ]
    operations = []
"""

SWAPPABLE = """
from django.db import migrations
from django.conf import settings

class Migration(migrations.Migration):
    dependencies = [
        migrations.swappable_dependency(settings.AUTH_USER_MODEL),
        ("blog", "0001_initial"),
    ]
    operations = []
"""


def test_initial_migration_has_no_parents():
    node = parse_django_file("proj/blog/migrations/0001_initial.py", INITIAL)
    assert node is not None
    assert node.node_id == "blog.0001_initial"
    assert node.parents == ()
    assert node.kind == "django"


def test_dependent_migration_has_one_parent():
    node = parse_django_file("proj/blog/migrations/0002_add_body.py", DEPENDENT)
    assert node is not None
    assert node.node_id == "blog.0002_add_body"
    assert node.parents == ("blog.0001_initial",)


def test_cross_app_dependencies_are_captured():
    node = parse_django_file("proj/blog/migrations/0003_link_author.py", CROSS_APP)
    assert node is not None
    assert set(node.parents) == {"blog.0002_add_body", "accounts.0001_initial"}


def test_swappable_dependency_call_is_skipped_but_tuple_entries_kept():
    node = parse_django_file("proj/blog/migrations/0004_author_fk.py", SWAPPABLE)
    assert node is not None
    assert node.parents == ("blog.0001_initial",)


def test_file_not_under_migrations_dir_is_ignored():
    node = parse_django_file("proj/blog/models.py", DEPENDENT)
    assert node is None


def test_init_file_is_ignored():
    node = parse_django_file("proj/blog/migrations/__init__.py", "")
    assert node is None


def test_file_without_migration_class_is_ignored():
    node = parse_django_file("proj/blog/migrations/0001_initial.py", "x = 1\n")
    assert node is None
