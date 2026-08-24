import json

import pytest

from logtemplatedrift.store import TemplateStoreError, load_template_store


def _write(tmp_path, name, content):
    p = tmp_path / name
    p.write_text(content)
    return p


def test_load_plain_list_bare_array(tmp_path):
    p = _write(tmp_path, "store.json", json.dumps(["User <*> logged in from <*>", "Shutting down"]))
    store = load_template_store(p)
    assert store.format == "plain-list"
    assert "Shutting down" in store.templates


def test_load_plain_list_with_templates_key(tmp_path):
    p = _write(
        tmp_path,
        "store.json",
        json.dumps({"templates": ["User <*> logged in from <*>"]}),
    )
    store = load_template_store(p)
    assert store.format == "plain-list"
    assert store.templates == ["User <*> logged in from <*>"]


def test_load_drain3_shaped_snapshot(tmp_path):
    # Approximates the shape of Drain3's cluster records without depending
    # on jsonpickle's exact class-tagged output.
    snapshot = {
        "clusters": [
            {"cluster_id": 1, "template_mined": "User <*> logged in from <*>"},
            {"cluster_id": 2, "template_mined": "Shutting down"},
        ]
    }
    p = _write(tmp_path, "drain3_state.json", json.dumps(snapshot))
    store = load_template_store(p)
    assert store.format == "drain3-snapshot"
    assert set(store.templates) == {"User <*> logged in from <*>", "Shutting down"}


def test_load_drain3_shaped_snapshot_with_tokens(tmp_path):
    snapshot = {
        "clusters": [
            {"cluster_id": 1, "log_template_tokens": ["User", "<*>", "logged", "in"]},
        ]
    }
    p = _write(tmp_path, "drain3_state.json", json.dumps(snapshot))
    store = load_template_store(p)
    assert store.format == "drain3-snapshot"
    assert store.templates == ["User <*> logged in"]


def test_unparseable_store_raises(tmp_path):
    p = _write(tmp_path, "bad.json", "{not json")
    with pytest.raises(TemplateStoreError):
        load_template_store(p)


def test_unrecognized_shape_raises(tmp_path):
    p = _write(tmp_path, "weird.json", json.dumps({"unrelated": 1}))
    with pytest.raises(TemplateStoreError):
        load_template_store(p)
