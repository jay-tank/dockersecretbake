import json
import textwrap

from llmfallbackgap.cli import main


def _write(tmp_path, name, content):
    p = tmp_path / name
    p.write_text(textwrap.dedent(content))
    return p


def test_cli_exits_zero_when_clean(tmp_path, capsys):
    _write(
        tmp_path,
        "clean.py",
        """
        import anthropic
        from openai import OpenAI

        openai_client = OpenAI()
        anthropic_client = anthropic.Anthropic()

        def go(text):
            try:
                return openai_client.chat.completions.create(
                    model="gpt-4o-mini",
                    messages=[{"role": "user", "content": text}],
                )
            except Exception:
                return anthropic_client.messages.create(
                    model="claude-3-5-sonnet-latest",
                    messages=[{"role": "user", "content": text}],
                )
        """,
    )
    code = main([str(tmp_path)])
    assert code == 0
    out = capsys.readouterr().out
    assert out == ""


def test_cli_exits_one_on_lf001(tmp_path, capsys):
    _write(
        tmp_path,
        "bare.py",
        """
        from openai import OpenAI
        client = OpenAI()

        def go(text):
            return client.chat.completions.create(
                model="gpt-4o-mini",
                messages=[{"role": "user", "content": text}],
            )
        """,
    )
    code = main([str(tmp_path)])
    assert code == 1
    out = capsys.readouterr().out
    assert "LF001" in out
    assert "bare.py" in out


def test_cli_lf002_alone_exits_zero_without_strict(tmp_path, capsys):
    _write(
        tmp_path,
        "retry_only.py",
        """
        def go(text):
            try:
                return client.chat.completions.create(
                    model="gpt-4o-mini",
                    messages=[{"role": "user", "content": text}],
                )
            except Exception:
                raise
        """,
    )
    code = main([str(tmp_path)])
    assert code == 0
    out = capsys.readouterr().out
    assert "LF002" in out


def test_cli_lf002_fails_with_strict(tmp_path, capsys):
    _write(
        tmp_path,
        "retry_only.py",
        """
        def go(text):
            try:
                return client.chat.completions.create(
                    model="gpt-4o-mini",
                    messages=[{"role": "user", "content": text}],
                )
            except Exception:
                raise
        """,
    )
    code = main([str(tmp_path), "--strict"])
    assert code == 1


def test_cli_json_output(tmp_path, capsys):
    _write(
        tmp_path,
        "bare.py",
        """
        client.chat.completions.create(
            model="gpt-4o-mini",
            messages=[{"role": "user", "content": "hi"}],
        )
        """,
    )
    code = main([str(tmp_path), "--json"])
    assert code == 1
    out = capsys.readouterr().out
    data = json.loads(out)
    assert len(data) == 1
    assert data[0]["rule"] == "LF001"
    assert data[0]["severity"] == "blocker"


def test_cli_no_python_files_found(tmp_path, capsys):
    code = main([str(tmp_path)])
    assert code == 2
    err = capsys.readouterr().err
    assert "no Python files found" in err


def test_cli_syntax_error_reported(tmp_path, capsys):
    _write(tmp_path, "bad.py", "def f(:\n")
    code = main([str(tmp_path)])
    assert code == 2
    err = capsys.readouterr().err
    assert "syntax error" in err


def test_cli_litellm_router_fixture_clean(tmp_path, capsys):
    _write(
        tmp_path,
        "router.py",
        """
        from litellm import Router

        router = Router(
            model_list=[{"model_name": "p", "litellm_params": {"model": "gpt-4o-mini"}}],
            fallbacks=[{"p": ["backup"]}],
        )

        def go(text):
            return router.completion(model="p", messages=[{"role": "user", "content": text}])
        """,
    )
    code = main([str(tmp_path)])
    assert code == 0
    out = capsys.readouterr().out
    assert out == ""
