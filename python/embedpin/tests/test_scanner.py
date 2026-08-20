from embedpin import Query, Record, check_records


def _rec(id_, model_id="text-embedding-3-small", dim=1536, model_version=None):
    return Record(id=id_, model_id=model_id, dim=dim, model_version=model_version)


# --- true positives ---------------------------------------------------


def test_dimension_mismatch_flags_emb001():
    records = [_rec("a", dim=1536), _rec("b", dim=1536), _rec("c", dim=768)]
    findings = check_records(records)
    codes = [f.code for f in findings]
    assert "EMB001" in codes
    finding = next(f for f in findings if f.code == "EMB001")
    assert finding.record_ids == ("c",)


def test_mixed_model_identity_flags_emb002():
    records = [
        _rec("a", model_id="text-embedding-3-small"),
        _rec("b", model_id="text-embedding-3-small"),
        _rec("c", model_id="text-embedding-ada-002"),
    ]
    findings = check_records(records)
    codes = [f.code for f in findings]
    assert "EMB002" in codes
    finding = next(f for f in findings if f.code == "EMB002")
    assert finding.record_ids == ("c",)


def test_mixed_model_version_same_model_id_flags_emb002():
    records = [
        _rec("a", model_version="2024-01"),
        _rec("b", model_version="2024-01"),
        _rec("c", model_version="2025-06"),
    ]
    findings = check_records(records)
    assert any(f.code == "EMB002" for f in findings)


def test_query_model_mismatch_flags_emb003():
    records = [_rec("a"), _rec("b"), _rec("c")]
    query = Query(model_id="text-embedding-ada-002", dim=1536)
    findings = check_records(records, query=query)
    codes = [f.code for f in findings]
    assert "EMB003" in codes
    finding = next(f for f in findings if f.code == "EMB003")
    assert "text-embedding-ada-002" in finding.message
    assert "text-embedding-3-small" in finding.message


def test_query_dimension_not_in_collection_flags_emb001():
    records = [_rec("a", dim=1536), _rec("b", dim=1536)]
    query = Query(model_id="text-embedding-3-small", dim=384)
    findings = check_records(records, query=query)
    assert any(f.code == "EMB001" for f in findings)


def test_query_version_mismatch_flags_emb003_even_with_same_model_id():
    records = [_rec("a", model_version="2024-01"), _rec("b", model_version="2024-01")]
    query = Query(model_id="text-embedding-3-small", dim=1536, model_version="2025-06")
    findings = check_records(records, query=query)
    assert any(f.code == "EMB003" for f in findings)


# --- false-positive avoidance ------------------------------------------


def test_consistent_collection_no_query_is_clean():
    records = [_rec("a"), _rec("b"), _rec("c")]
    assert check_records(records) == []


def test_consistent_collection_matching_query_is_clean():
    records = [_rec("a"), _rec("b"), _rec("c")]
    query = Query(model_id="text-embedding-3-small", dim=1536)
    assert check_records(records, query=query) == []


def test_matching_model_version_across_all_records_is_clean():
    records = [
        _rec("a", model_version="2024-01"),
        _rec("b", model_version="2024-01"),
    ]
    assert check_records(records) == []


def test_empty_collection_is_clean():
    assert check_records([]) == []


def test_dominant_model_picks_majority_not_first_seen():
    # 'b'-family is the majority (2 records); the lone outlier should be
    # the one reported, regardless of list order.
    records = [
        _rec("outlier", model_id="model-x"),
        _rec("a", model_id="model-y"),
        _rec("b", model_id="model-y"),
    ]
    findings = check_records(records)
    finding = next(f for f in findings if f.code == "EMB002")
    assert finding.record_ids == ("outlier",)
