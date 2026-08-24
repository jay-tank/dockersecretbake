from logtemplatedrift.checker import check_statements
from logtemplatedrift.store import TemplateStore
from logtemplatedrift.templater import extract_log_statements


def _store(templates):
    return TemplateStore(templates=templates, format="plain-list")


def test_exact_match_produces_no_finding():
    source = 'logger.info(f"User {user_id} logged in from {ip}")'
    statements = extract_log_statements(source)
    store = _store(["User <*> logged in from <*>"])
    findings = check_statements(statements, store)
    assert findings == []


def test_completely_new_template_is_lt001():
    source = 'logger.info(f"User {user_id} authenticated via SSO token {token}")'
    statements = extract_log_statements(source)
    store = _store(["User <*> logged in from <*>"])
    findings = check_statements(statements, store)
    assert len(findings) == 1
    assert findings[0].code == "LT001"


def test_close_wording_drift_is_lt002():
    # "logged in" -> "authenticated": one token substitution out of five.
    source = 'logger.info(f"User {user_id} authenticated from {ip}")'
    statements = extract_log_statements(source)
    store = _store(["User <*> logged in from <*>"])
    findings = check_statements(statements, store)
    assert len(findings) == 1
    assert findings[0].code == "LT002"
    assert findings[0].closest == "User <*> logged in from <*>"


def test_fixed_literal_with_no_interpolation_matches_exactly_or_is_new():
    store = _store(["Service starting up"])

    matching = extract_log_statements('logger.info("Service starting up")')
    assert check_statements(matching, store) == []

    novel = extract_log_statements('logger.info("Service shutting down completely")')
    findings = check_statements(novel, store)
    assert len(findings) == 1
    assert findings[0].code == "LT001"


def test_empty_store_means_everything_is_new():
    source = 'logger.info("Anything at all")'
    statements = extract_log_statements(source)
    findings = check_statements(statements, _store([]))
    assert len(findings) == 1
    assert findings[0].code == "LT001"
