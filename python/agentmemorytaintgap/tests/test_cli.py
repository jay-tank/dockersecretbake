import json
import textwrap

from agentmemorytaintgap.cli import main


def _write(tmp_path, name, content):
    p = tmp_path / name
    p.write_text(textwrap.dedent(content))
    return p


def test_cli_exits_zero_when_clean(tmp_path, capsys):
    _write(
        tmp_path,
        "clean.py",
        """
        def handle(agent_memory, llm, query):
            reply = llm.invoke(query)
            agent_memory.save_context({"input": query}, {"output": reply})
        """,
    )
    code = main([str(tmp_path)])
    assert code == 0
    out = capsys.readouterr().out
    assert out == ""


def test_cli_exits_one_on_blocker(tmp_path, capsys):
    _write(
        tmp_path,
        "unsafe.py",
        """
        def handle(agent_memory, search_tool, query):
            tool_result = search_tool.run(query)
            agent_memory.save_context({"input": query}, {"output": tool_result})
        """,
    )
    code = main([str(tmp_path)])
    assert code == 1
    out = capsys.readouterr().out
    assert "AT001" in out
    assert "unsafe.py" in out


def test_cli_warning_alone_exits_zero_without_strict(tmp_path, capsys):
    _write(
        tmp_path,
        "ambiguous.py",
        """
        def store_note(agent_memory, note):
            agent_memory.save_context({"input": "note"}, {"output": note})
        """,
    )
    code = main([str(tmp_path)])
    assert code == 0
    out = capsys.readouterr().out
    assert "AT002" in out


def test_cli_strict_fails_on_warning(tmp_path, capsys):
    _write(
        tmp_path,
        "ambiguous.py",
        """
        def store_note(agent_memory, note):
            agent_memory.save_context({"input": "note"}, {"output": note})
        """,
    )
    code = main([str(tmp_path), "--strict"])
    assert code == 1


def test_cli_json_output(tmp_path, capsys):
    _write(
        tmp_path,
        "unsafe.py",
        """
        def handle(agent_memory, search_tool, query):
            tool_result = search_tool.run(query)
            agent_memory.save_context({"input": query}, {"output": tool_result})
        """,
    )
    code = main([str(tmp_path), "--json"])
    assert code == 1
    payload = json.loads(capsys.readouterr().out)
    assert payload["blockers"] == 1
    assert payload["findings"][0]["rule"] == "AT001"


def test_cli_no_python_files_is_usage_error(tmp_path, capsys):
    code = main([str(tmp_path)])
    assert code == 2


def test_cli_syntax_error_is_usage_error(tmp_path, capsys):
    _write(tmp_path, "bad.py", "def broken(:\n")
    code = main([str(tmp_path)])
    assert code == 2
