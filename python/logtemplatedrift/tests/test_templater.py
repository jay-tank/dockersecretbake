from logtemplatedrift.templater import extract_log_statements


def test_fstring_template_extraction():
    source = '''
import logging
logger = logging.getLogger(__name__)

def handler(user_id, ip):
    logger.info(f"User {user_id} logged in from {ip}")
'''
    statements = extract_log_statements(source)
    assert len(statements) == 1
    stmt = statements[0]
    assert stmt.method == "info"
    assert stmt.template == "User <*> logged in from <*>"
    assert stmt.kind == "fstring"


def test_percent_style_template_extraction():
    source = '''
def handler(user_id):
    logger.warning("User %s failed to authenticate" % user_id)
'''
    statements = extract_log_statements(source)
    assert len(statements) == 1
    assert statements[0].template == "User <*> failed to authenticate"
    assert statements[0].kind == "percent"


def test_format_method_template_extraction():
    source = '''
def handler(user_id):
    logger.error("User {} not found".format(user_id))
'''
    statements = extract_log_statements(source)
    assert len(statements) == 1
    assert statements[0].template == "User <*> not found"
    assert statements[0].kind == "format"


def test_literal_message_no_interpolation():
    source = '''
def handler():
    logger.info("Service starting up")
'''
    statements = extract_log_statements(source)
    assert len(statements) == 1
    assert statements[0].template == "Service starting up"
    assert statements[0].kind == "literal"


def test_non_logger_receiver_ignored():
    source = '''
def handler(user_id):
    tracker.info(f"User {user_id} did something")
'''
    statements = extract_log_statements(source)
    assert statements == []


def test_multiple_statements_sorted_by_line():
    source = '''
def handler(a, b):
    logger.info(f"first {a}")
    logger.debug(f"second {b}")
'''
    statements = extract_log_statements(source)
    assert [s.line for s in statements] == sorted(s.line for s in statements)
    assert len(statements) == 2


def test_adjacent_interpolations_collapse_to_single_wildcard():
    source = '''
def handler(a, b):
    logger.info(f"{a}{b} occurred")
'''
    statements = extract_log_statements(source)
    assert statements[0].template == "<*> occurred"
