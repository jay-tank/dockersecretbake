import textwrap

from helpdrift.extractor import extract_usage_block


def test_extracts_block_after_usage_heading():
    readme = textwrap.dedent(
        """
        # My Tool

        Some intro text.

        ## Usage

        ```
        usage: mytool [-h] [--version]
        ```

        ## License

        MIT
        """
    )
    result = extract_usage_block(readme)
    assert result.text is not None
    assert "usage: mytool" in result.text
    assert result.heading == "Usage"


def test_extracts_block_after_cli_heading_case_insensitive():
    readme = textwrap.dedent(
        """
        # thing

        ## cli reference

        ```console
        thing --flag
        ```
        """
    )
    result = extract_usage_block(readme)
    assert result.text is not None
    assert "thing --flag" in result.text


def test_ignores_unrelated_heading_blocks_and_prefers_matching_one():
    readme = textwrap.dedent(
        """
        # thing

        ## Installation

        ```
        pip install thing
        ```

        ## Usage

        ```
        thing --help
        ```
        """
    )
    result = extract_usage_block(readme)
    assert result.text is not None
    assert "thing --help" in result.text
    assert "pip install" not in result.text


def test_no_match_returns_none_with_reason():
    readme = "# Nothing here\n\nJust text, no headings or code.\n"
    result = extract_usage_block(readme)
    assert result.text is None
    assert result.reason


def test_block_index_override():
    readme = textwrap.dedent(
        """
        ```
        first block
        ```

        ```
        second block
        ```
        """
    )
    result = extract_usage_block(readme, block_index=1)
    assert result.text is not None
    assert "second block" in result.text


def test_block_index_out_of_range():
    readme = "```\nonly block\n```\n"
    result = extract_usage_block(readme, block_index=5)
    assert result.text is None
    assert "out of range" in result.reason


def test_line_range_override():
    readme = "line1\nline2\nline3\nline4\n"
    result = extract_usage_block(readme, line_range=(2, 3))
    assert result.text == "line2\nline3"


def test_line_range_out_of_bounds():
    readme = "line1\nline2\n"
    result = extract_usage_block(readme, line_range=(1, 10))
    assert result.text is None
    assert "out of bounds" in result.reason


def test_far_away_block_after_heading_is_not_matched():
    padding = "x" * 600
    filler_headings = "\n".join(f"## Section {i}\n\nfiller text {padding}\n" for i in range(5))
    readme = f"## Usage\n\nSome long lead-in text.\n\n{filler_headings}\n```\nfar away block\n```\n"
    result = extract_usage_block(readme)
    # more than 3 headings and 500 chars away -> should not match this heading's block
    assert result.text is None or "far away block" not in (result.text or "")
