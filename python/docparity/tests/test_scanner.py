from docparity.scanner import scan_source


def test_no_findings_when_no_docstring():
    src = '''
def add(a, b):
    return a + b
'''
    assert scan_source(src) == []


def test_no_findings_when_docstring_has_no_params_section():
    src = '''
def add(a, b):
    """Add two numbers."""
    return a + b
'''
    assert scan_source(src) == []


def test_stale_param_detected_removed_from_signature():
    src = '''
def greet(name):
    """Greet someone.

    Args:
        name (str): the name
        title (str): the honorific
    """
    return name
'''
    findings = scan_source(src, filename="f.py")
    assert len(findings) == 1
    assert findings[0].kind == "stale"
    assert findings[0].param == "title"
    assert findings[0].function == "greet"


def test_missing_param_detected_added_to_signature():
    src = '''
def greet(name, title):
    """Greet someone.

    Args:
        name (str): the name
    """
    return name
'''
    findings = scan_source(src, filename="f.py")
    assert len(findings) == 1
    assert findings[0].kind == "missing"
    assert findings[0].param == "title"


def test_renamed_param_produces_both_stale_and_missing():
    src = '''
def greet(full_name):
    """Greet someone.

    Args:
        name (str): the name
    """
    return full_name
'''
    findings = scan_source(src, filename="f.py")
    kinds = sorted((f.kind, f.param) for f in findings)
    assert kinds == [("missing", "full_name"), ("stale", "name")]


def test_matching_params_produce_no_findings():
    src = '''
def greet(name, title):
    """Greet someone.

    Args:
        name (str): the name
        title (str): the honorific
    """
    return name
'''
    assert scan_source(src) == []


def test_self_and_cls_never_flagged():
    src = '''
class Greeter:
    def greet(self, name):
        """Greet someone.

        Args:
            name (str): the name
        """
        return name

    @classmethod
    def make(cls, name):
        """Make a greeter.

        Args:
            name (str): the name
        """
        return cls()
'''
    assert scan_source(src) == []


def test_async_function_supported():
    src = '''
async def greet(name):
    """Greet someone.

    Args:
        name (str): the name
        title (str): the honorific
    """
    return name
'''
    findings = scan_source(src)
    assert len(findings) == 1
    assert findings[0].kind == "stale"
    assert findings[0].param == "title"


def test_numpy_style_drift_detected():
    src = '''
def scale(x, factor):
    """Scale a value.

    Parameters
    ----------
    x : float
        value to scale
    """
    return x * factor
'''
    findings = scan_source(src)
    assert len(findings) == 1
    assert findings[0].kind == "missing"
    assert findings[0].param == "factor"


def test_sphinx_style_drift_detected():
    src = '''
def scale(x):
    """Scale a value.

    :param x: value to scale
    :param factor: unused now
    """
    return x
'''
    findings = scan_source(src)
    assert len(findings) == 1
    assert findings[0].kind == "stale"
    assert findings[0].param == "factor"


def test_varargs_and_kwargs_matched_by_name():
    src = '''
def run(*args, **kwargs):
    """Run something.

    Args:
        args: positional args
        kwargs: keyword args
    """
    pass
'''
    assert scan_source(src) == []


def test_findings_sorted_by_line_then_function():
    src = '''
def b(x):
    """B.

    Args:
        x: val
        y: stale
    """
    return x


def a(x):
    """A.

    Args:
        x: val
        z: stale
    """
    return x
'''
    findings = scan_source(src)
    assert [f.function for f in findings] == ["b", "a"]


def test_finding_str_format():
    src = '''
def greet(name):
    """Greet.

    Args:
        name: the name
        title: stale
    """
    return name
'''
    findings = scan_source(src, filename="pkg/mod.py")
    s = str(findings[0])
    assert "pkg/mod.py" in s
    assert "greet" in s
    assert "title" in s
