from helpdrift.diff import compare, normalize, unified_diff_text


def test_normalize_collapses_internal_whitespace():
    assert normalize("a    b\tc") == ["a b c"]


def test_normalize_strips_trailing_whitespace():
    assert normalize("hello   \nworld\t\n") == ["hello", "world"]


def test_normalize_drops_leading_and_trailing_blank_lines_only():
    text = "\n\n  \nfirst\n\nsecond\n\n\n"
    assert normalize(text) == ["first", "", "second"]


def test_compare_matches_after_normalization():
    a = "Usage: tool [OPTIONS]\n\n  --help   show help"
    b = "Usage: tool [OPTIONS]\n\n  --help show help  "
    result = compare(a, b, actual_label="actual", documented_label="doc")
    assert result.matches is True
    assert result.unified_diff == ""


def test_compare_detects_real_drift():
    actual = "Usage: tool [OPTIONS]\n\n  --verbose   enable verbose output"
    documented = "Usage: tool [OPTIONS]\n\n  --debug   enable debug output"
    result = compare(actual, documented, actual_label="actual", documented_label="doc")
    assert result.matches is False
    assert "--verbose" in result.unified_diff
    assert "--debug" in result.unified_diff


def test_unified_diff_text_is_a_real_diff():
    diff = unified_diff_text(["a", "b"], ["a", "c"], a_label="left", b_label="right")
    assert "-b" in diff
    assert "+c" in diff
    assert "left" in diff
    assert "right" in diff
