import sys

from helpdrift.runner import run_help


def test_run_help_runs_real_process():
    result = run_help(f"{sys.executable} -c \"print('hello --help output')\"")
    assert result.ok is True
    assert "hello --help output" in result.stdout
    assert result.returncode == 0


def test_run_help_missing_executable():
    result = run_help("this-binary-does-not-exist-xyz --help")
    assert result.ok is False
    assert "not found" in result.error


def test_run_help_falls_back_to_stderr_when_stdout_empty():
    result = run_help(
        f'{sys.executable} -c "import sys; sys.stderr.write(\'from stderr\')"'
    )
    assert result.ok is True
    assert "from stderr" in result.stdout


def test_run_help_empty_command():
    result = run_help("   ")
    assert result.ok is False
    assert "empty" in result.error
