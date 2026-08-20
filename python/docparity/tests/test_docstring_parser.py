from docparity.docstring_parser import parse_docstring


def test_no_docstring():
    result = parse_docstring(None)
    assert result.has_params_section is False
    assert result.documented_params == []


def test_docstring_with_no_params_section():
    result = parse_docstring("Just a summary line.\n\nNo params documented here.")
    assert result.has_params_section is False


def test_google_style_args():
    doc = """Do a thing.

    Args:
        name (str): the name
        count (int): how many

    Returns:
        bool: success
    """
    result = parse_docstring(doc)
    assert result.has_params_section is True
    assert result.documented_params == ["name", "count"]


def test_google_style_arguments_header_and_star_args():
    doc = """Do a thing.

    Arguments:
        *args: positional
        **kwargs: keyword
    """
    result = parse_docstring(doc)
    assert result.documented_params == ["args", "kwargs"]


def test_numpy_style():
    doc = """Do a thing.

    Parameters
    ----------
    name : str
        the name
    count : int
        how many

    Returns
    -------
    bool
        success
    """
    result = parse_docstring(doc)
    assert result.has_params_section is True
    assert result.documented_params == ["name", "count"]


def test_numpy_style_combined_names():
    doc = """Summary.

    Parameters
    ----------
    x, y : int
        coordinates
    """
    result = parse_docstring(doc)
    assert result.documented_params == ["x", "y"]


def test_sphinx_style():
    doc = """Do a thing.

    :param name: the name
    :param int count: how many
    :returns: success
    """
    result = parse_docstring(doc)
    assert result.has_params_section is True
    assert result.documented_params == ["name", "count"]
